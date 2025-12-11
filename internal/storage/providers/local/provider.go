// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package local

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"go.cipher.host/x/xerrors"
	"go.pagina394.com/librario/internal/storage"
)

const (
	// ErrStoreFile is returned when a file cannot be stored on the local
	// filesystem.
	ErrStoreFile xerrors.Error = "cannot store file"

	// ErrRetrieveFile is returned when a file cannot be retrieved from the
	// local filesystem.
	ErrRetrieveFile xerrors.Error = "cannot retrieve file"

	// ErrDeleteFile is returned when a file cannot be deleted from the local
	// filesystem.
	ErrDeleteFile xerrors.Error = "cannot delete file"

	// ErrCreateFile is returned when a file cannot be created.
	ErrCreateFile xerrors.Error = "cannot create file to store"

	// ErrWriteFile is returned when a file cannot be written to.
	ErrWriteFile xerrors.Error = "cannot write file to store"

	// ErrReadFile is returned when a file cannot be read.
	ErrReadFile xerrors.Error = "cannot read file"

	// ErrStatFile is returned when a file cannot be stat'ed.
	ErrStatFile xerrors.Error = "cannot stat file"
)

// Provider implements the storage.Provider interface to store, retrieve and
// remove files from the local filesystem.
type Provider struct {
	// Logger is the logger to use.
	logger *slog.Logger

	// root is the root directory to store files in.
	root string
}

// Compile-time check to ensure Provider implements the storage.Provider
// interface.
var _ storage.Provider = (*Provider)(nil)

// NewProvider returns a new Provider instance.
func NewProvider(logger *slog.Logger, root string) *Provider {
	return &Provider{
		logger: logger,
		root:   root,
	}
}

// Name returns the name of the provider.
func (*Provider) Name() string {
	return "local"
}

// Store saves the file under the given path and name.
func (p *Provider) Store(_ context.Context, path, name string, data []byte) error {
	fullPath := filepath.Join(p.root, path, name)

	root, err := os.OpenRoot(p.root)
	if err != nil {
		return fmt.Errorf("%w %q: %w", ErrStoreFile, fullPath, err)
	}

	defer func() {
		if err = root.Close(); err != nil {
			p.logger.Warn(
				"failed to close root directory",
				slog.String("path", path),
				slog.Any("error", err),
			)
		}
	}()

	if err = root.MkdirAll(path, 0o755); err != nil {
		return fmt.Errorf("%w %q: %w", ErrStoreFile, fullPath, err)
	}

	f, err := root.OpenFile(filepath.Join(path, name), os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return fmt.Errorf("%w %q: %w: %w", ErrStoreFile, fullPath, ErrCreateFile, err)
	}

	defer func() {
		if err = f.Close(); err != nil {
			p.logger.Warn(
				"failed to close file",
				slog.String("path", path+"/"+name),
				slog.Any("error", err),
			)
		}
	}()

	if _, err = f.Write(data); err != nil {
		return fmt.Errorf("%w %q: %w: %w", ErrStoreFile, fullPath, ErrWriteFile, err)
	}

	return nil
}

// Retrieve returns the file stored under the given path and name.
func (p *Provider) Retrieve(_ context.Context, path, name string) (*storage.Object, error) {
	path = filepath.Join(p.root, path)

	root, err := os.OpenRoot(path)
	if err != nil {
		return nil, fmt.Errorf("%w %q: %w", ErrRetrieveFile, path+"/"+name, err)
	}

	defer func() {
		if err = root.Close(); err != nil {
			p.logger.Warn(
				"failed to close root directory",
				slog.String("path", path),
				slog.Any("error", err),
			)
		}
	}()

	file, err := root.ReadFile(name)
	if err != nil {
		return nil, fmt.Errorf("%w %q: %w: %w", ErrRetrieveFile, path+"/"+name, ErrReadFile, err)
	}

	info, err := root.Stat(name)
	if err != nil {
		return nil, fmt.Errorf("%w %q: %w: %w", ErrRetrieveFile, path+"/"+name, ErrStatFile, err)
	}

	var (
		extension = filepath.Ext(info.Name())
		format    = strings.ToLower(strings.TrimPrefix(extension, "."))
	)

	return &storage.Object{
		Name:         info.Name(),
		Path:         path,
		Format:       format,
		Data:         file,
		LastModified: info.ModTime(),
	}, nil
}

// Delete removes the file stored under the given path and name.
func (p *Provider) Delete(_ context.Context, path, name string) error {
	path = filepath.Join(p.root, path)

	root, err := os.OpenRoot(path)
	if err != nil {
		return fmt.Errorf("%w %q: %w", ErrDeleteFile, path+"/"+name, err)
	}

	defer func() {
		if err = root.Close(); err != nil {
			p.logger.Warn(
				"failed to close root directory",
				slog.String("path", path),
				slog.Any("error", err),
			)
		}
	}()

	if err = root.Remove(name); err != nil {
		return fmt.Errorf("%w %q: %w", ErrDeleteFile, path+"/"+name, err)
	}

	return nil
}
