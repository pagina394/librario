// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package server

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/jedisct1/go-sieve-cache/pkg/sievecache"
	"go.cipher.host/x/xcrypto/xtls"
	"go.cipher.host/x/xerrors"
	"go.cipher.host/x/xnet/xhttp/xmiddleware"
	"go.pagina394.com/librario/internal/config"
	"go.pagina394.com/librario/internal/database"
	"go.pagina394.com/librario/internal/meta"
	"go.pagina394.com/librario/internal/server/handler"
	"go.pagina394.com/librario/internal/server/middleware"
	"go.pagina394.com/librario/internal/storage"
)

const (
	// ErrTLSCertificates is the error message returned when the TLS
	// certificates can't be loaded.
	ErrTLSCertificates xerrors.Error = "failed to load TLS certificate; ensure certificate and key files exist and are valid"

	// ErrForcedServerShutdown is the error message returned when the server
	// instance can't be stopped by force.
	ErrForcedServerShutdown xerrors.Error = "emergency server shutdown failed; server may need manual intervention"
)

// Instance represents a server instance.
type Instance struct {
	logger     *slog.Logger
	cfg        *config.Config
	db         *database.DB
	httpServer *http.Server
}

// NewInstance creates a new server Instance. The responseCache parameter can be
// nil to disable response caching.
func NewInstance(logger *slog.Logger, cfg *config.Config, db *database.DB, services *Services, storageProvider storage.Provider, responseCache *sievecache.SyncSieveCache[string, []byte]) (*Instance, error) {
	cert, err := tls.X509KeyPair(cfg.Server.TLS.Certificate, cfg.Server.TLS.Key)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrTLSCertificates, err)
	}

	tlsConfig := xtls.ModernConfig()
	tlsConfig.Certificates = []tls.Certificate{cert}

	middlewares := []func(http.Handler) http.Handler{
		func(h http.Handler) http.Handler { return xmiddleware.PanicRecovery(logger, h) },
		func(h http.Handler) http.Handler { return middleware.Authorization(logger, h, cfg.Secrets.ServiceKey) },
		xmiddleware.UserAgent,
	}

	var (
		notFoundHandler = handler.NewNotFoundHandler(logger)
		bookHandler     = handler.NewBookHandler(logger, services.Book, responseCache)
		coverHandler    = handler.NewCoverHandler(logger, storageProvider)
		healthHandler   = handler.NewHealthHandler(logger, services.Health)
	)

	mux := http.NewServeMux()
	mux.Handle("GET /", xmiddleware.Chain(notFoundHandler, middlewares...))
	mux.Handle("GET /v1/book/", xmiddleware.Chain(bookHandler, middlewares...))
	mux.Handle("GET /v1/book/{identifier}/cover", xmiddleware.Chain(coverHandler, middlewares...))
	mux.Handle("GET /v1/meta/health", xmiddleware.Chain(healthHandler, middlewares...))

	httpServer := &http.Server{
		Addr:         cfg.Server.Address,
		Handler:      mux,
		TLSConfig:    tlsConfig,
		ReadTimeout:  time.Duration(cfg.Server.ReadTimeout),
		WriteTimeout: time.Duration(cfg.Server.WriteTimeout),
		IdleTimeout:  time.Duration(cfg.Server.IdleTimeout),
		ErrorLog:     slog.NewLogLogger(logger.Handler(), slog.LevelError),
	}

	return &Instance{
		logger:     logger,
		cfg:        cfg,
		db:         db,
		httpServer: httpServer,
	}, nil
}

// Start starts the server instance.
func (i *Instance) Start() error {
	var (
		key   string
		cache string
	)

	if i.cfg.Secrets.IsServiceKeyGenerated() {
		key = i.cfg.Secrets.ServiceKey
	} else {
		key = "REDACTED"
	}

	if !i.cfg.Server.Cache.Enabled || meta.IsCacheDisabled() {
		cache = "disabled"
	} else {
		cache = "enabled"
	}

	i.logger.Info("initializing server instance",
		slog.String("address", i.cfg.Server.Address),
		slog.String("version", meta.Version),
		slog.String("cache", cache),
		slog.String("key", key),
	)

	if err := i.httpServer.ListenAndServeTLS("", ""); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("%w", err)
	}

	return nil
}

// Stop gracefully stops the server instance.
func (i *Instance) Stop(ctx context.Context) error {
	i.logger.Info("initiating server shutdown")

	if err := i.httpServer.Shutdown(ctx); err != nil {
		i.logger.Error("graceful shutdown failed",
			slog.Any("error", err),
		)

		if err = i.httpServer.Close(); err != nil {
			return fmt.Errorf("%w: %w", ErrForcedServerShutdown, err)
		}
	}

	i.db.Close()

	i.logger.Info("server shutdown completed successfully")

	return nil
}
