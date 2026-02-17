// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package app

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"git.sr.ht/~jamesponddotco/imgdiet-go"
	"github.com/golang-cz/devslog"
	"github.com/jedisct1/go-sieve-cache/pkg/sievecache"
	"go.cipher.host/cmdkit"
	"go.pagina394.com/librario/cmd/librarioctl/internal/ierrors"
	"go.pagina394.com/librario/internal/config"
	"go.pagina394.com/librario/internal/cover"
	"go.pagina394.com/librario/internal/database"
	"go.pagina394.com/librario/internal/meta"
	"go.pagina394.com/librario/internal/server"
	"go.pagina394.com/librario/internal/service"
	"go.pagina394.com/librario/internal/source"
	"go.pagina394.com/librario/internal/source/extractors/goodreads"
	"go.pagina394.com/librario/internal/source/extractors/googlebooks"
	"go.pagina394.com/librario/internal/source/extractors/hardcover"
	"go.pagina394.com/librario/internal/source/extractors/isbndb"
	"go.pagina394.com/librario/internal/source/mergers/fusion"
	"go.pagina394.com/librario/internal/storage/providers/local"
	"go.pagina394.com/librario/internal/xhttp"
)

const (
	// ErrStartServer is the error message returned when the server cannot be
	// started.
	ErrStartServer cmdkit.Error = "failed to start server"

	// ErrServerRunning is the error message returned when the server is already
	// running.
	ErrServerRunning cmdkit.Error = "server already running; PID file exists"

	// ErrCreatePIDFile is the error message returned when the PID file cannot be
	// created.
	ErrCreatePIDFile cmdkit.Error = "cannot create PID file"

	// ErrWritePIDFile is the error message returned when the PID file cannot be
	// written to.
	ErrWritePIDFile cmdkit.Error = "cannot write PID file"
)

// startCommand represents the "start" command.
type startCommand struct {
	config string
}

// NewStartCommand returns the "start" command, which is responsible for
// starting the server.
func NewStartCommand() *cmdkit.Command {
	var (
		start = &startCommand{}
		cmd   = cmdkit.NewCommand("start", "start the server", "[flags]")
	)

	cmd.Flags.StringVar(&start.config, "config", config.DefaultConfigLocation, "path to the configuration file")
	cmd.AddShorthand("config", "c")

	cmd.RunE = start.Action

	return cmd
}

// Action is the action for the "start" command.
func (c *startCommand) Action(_ []string) error {
	cfg, err := config.Load(c.config)
	if err != nil {
		return cmdkit.NewExitError(
			fmt.Errorf("%w: %w", ErrStartServer, err),
			ierrors.ErrCodeConfiguration,
		)
	}

	var logger *slog.Logger

	if meta.IsDevelopment() {
		logger = slog.New(devslog.NewHandler(os.Stderr, nil))
	} else {
		logger = slog.New(slog.NewJSONHandler(os.Stderr, nil))
	}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	pidFile, err := os.OpenFile(cfg.Server.PID, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		if os.IsExist(err) {
			return cmdkit.NewExitError(
				fmt.Errorf("%w: %w: %w", ErrStartServer, ErrServerRunning, err),
				ierrors.ErrCodeServer,
			)
		}

		return cmdkit.NewExitError(
			fmt.Errorf("%w: %w: %w", ErrStartServer, ErrCreatePIDFile, err),
			ierrors.ErrCodeFilesystem,
		)
	}

	defer func() {
		if err = pidFile.Close(); err != nil {
			logger.Error(
				"cannot close PID file",
				slog.Any("error", err),
			)
		}
	}()

	if _, err = pidFile.WriteString(strconv.Itoa(os.Getpid())); err != nil {
		return cmdkit.NewExitError(
			fmt.Errorf("%w: %w: %w", ErrStartServer, ErrWritePIDFile, err),
			ierrors.ErrCodeFilesystem,
		)
	}

	defer func() {
		if err = os.Remove(cfg.Server.PID); err != nil && !os.IsNotExist(err) {
			logger.Error(
				"cannot remove PID file",
				slog.Any("error", err),
			)
		}
	}()

	db, err := database.Open(ctx, logger, cfg)
	if err != nil {
		return cmdkit.NewExitError(
			fmt.Errorf("%w: %w", ErrStartServer, err),
			ierrors.ErrCodeDatabase,
		)
	}

	imgdiet.Start(nil)
	defer imgdiet.Stop() //nolint:wsl_v5 // come on, they should be together

	var (
		httpClient      = xhttp.NewClient("", "")
		coverFetcher    = cover.NewRemoteFetcher(logger, httpClient)
		storageProvider = local.NewProvider(logger, cfg.Storage.Path)
		merger          = fusion.NewMerger(logger, coverFetcher, storageProvider, cfg.Service.BaseURL)
		extractors      []source.Extractor
	)

	if cfg.Sources.Hardcover.Enabled {
		extractors = append(extractors, newHardcoverExtractor(logger, cfg.Sources.Hardcover.Key))
	}

	if cfg.Sources.ISBNDB.Enabled {
		extractors = append(extractors, newISBNDBExtractor(logger, cfg.Sources.ISBNDB.Key, cfg.Sources.ISBNDB.BaseURL))
	}

	if cfg.Sources.GoogleBooks.Enabled {
		extractors = append(extractors, newGoogleBooksExtractor(logger, cfg.Sources.GoogleBooks.Key))
	}

	if cfg.Sources.Goodreads.Enabled {
		extractors = append(extractors, newGoodreadsExtractor(logger, cfg.Sources.Goodreads.Proxy))
	}

	var (
		bookService   = service.NewBook(logger, db, merger, extractors...)
		healthService = service.NewHealthService(logger, db)
		services      = &server.Services{
			Book:   bookService,
			Health: healthService,
		}
	)

	var responseCache *sievecache.SyncSieveCache[string, []byte]

	if cfg.Server.Cache != nil && cfg.Server.Cache.Enabled && !meta.IsCacheDisabled() {
		responseCache, err = sievecache.NewSync[string, []byte](cfg.Server.Cache.Capacity)
		if err != nil {
			return cmdkit.NewExitError(
				fmt.Errorf("%w: %w", ErrStartServer, err),
				ierrors.ErrCodeConfiguration,
			)
		}
	}

	srv, err := server.NewInstance(logger, cfg, db, services, storageProvider, responseCache)
	if err != nil {
		return cmdkit.NewExitError(
			fmt.Errorf("%w: %w", ErrStartServer, err),
			ierrors.ErrCodeServer,
		)
	}

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan

		if err = srv.Stop(ctx); err != nil {
			logger.Error(
				"failed to stop server",
				slog.Any("error", err),
			)
		}
	}()

	if err = srv.Start(); err != nil {
		return cmdkit.NewExitError(
			fmt.Errorf("%w: %w", ErrStartServer, err),
			ierrors.ErrCodeServer,
		)
	}

	return nil
}

// newISBNDBExtractor returns a new isbndb.Extractor instance.
func newISBNDBExtractor(logger *slog.Logger, key, baseURL string) *isbndb.Extractor {
	var (
		httpClient = xhttp.NewClient(key, "")
		client     = isbndb.NewClient(httpClient, baseURL)
		extractor  = isbndb.NewExtractor(logger, client)
	)

	return extractor
}

// newGoogleBooksExtractor returns a new googlebooks.Extractor instance.
func newGoogleBooksExtractor(logger *slog.Logger, key string) *googlebooks.Extractor {
	var (
		httpClient = xhttp.NewClient("", "")
		client     = googlebooks.NewClient(httpClient, key)
		extractor  = googlebooks.NewExtractor(logger, client)
	)

	return extractor
}

// newHardcoverExtractor returns a new hardcover.Extractor instance.
func newHardcoverExtractor(logger *slog.Logger, key string) *hardcover.Extractor {
	var (
		httpClient = xhttp.NewClient(key, "")
		client     = hardcover.NewClient(httpClient)
		extractor  = hardcover.NewExtractor(logger, client)
	)

	return extractor
}

// newGoodreadsExtractor returns a new goodreads.Extractor instance.
func newGoodreadsExtractor(logger *slog.Logger, proxy string) *goodreads.Extractor {
	const userAgent string = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.10 Safari/605.1.1"

	var (
		httpClient = xhttp.NewClientForScraper(userAgent, proxy)
		client     = goodreads.NewClient(httpClient)
		extractor  = goodreads.NewExtractor(logger, client)
	)

	return extractor
}
