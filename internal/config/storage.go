// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package config

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"

	"git.sr.ht/~jamesponddotco/acopw-go"
	"go.cipher.host/cmdkit"
	"go.pagina394.com/librario/internal/meta"
)

const (
	// ErrStorageMissingPath is the error returned when the path is missing from
	// the storage configuration.
	ErrStorageMissingPath cmdkit.Error = "missing storage path"

	// ErrStoragePathNotFound is the error returned when the storage path cannot
	// be found.
	ErrStoragePathNotFound cmdkit.Error = "storage path does not exist"

	// ErrStoragePathWriteable is the error returned when the storage path is
	// not writeable.
	ErrStoragePathWriteable cmdkit.Error = "storage path does not seem to be writeable; set permissions to at least 700"

	// ErrStoragePathReadable is the error returned when the storage path is
	// not readable.
	ErrStoragePathReadable cmdkit.Error = "storage path does not seem to be readable; set permissions to at least 700"

	// ErrStoragePathContentMismatch is the error returned when the temporary
	// file created in the storage path does not match the expected content.
	ErrStoragePathContentMismatch cmdkit.Error = "read verification failed; content mismatch"

	// ErrStoragePathRemoveTempFile is the error returned when the temporary
	// file created in the storage path cannot be removed.
	ErrStoragePathRemoveTempFile cmdkit.Error = "unable to remove temporary file"
)

// Default storage configuration values.
const (
	defaultStoragePath string = "/srv/" + meta.Name + "/data"
)

// Storage represents the basic storage configuration.
type Storage struct {
	// Path is the path to the data directory.
	Path string `json:"path"`
}

// validate validates the storage configuration.
func (s *Storage) validate() error {
	if s.Path == "" {
		return ErrStorageMissingPath
	}

	path := filepath.Clean(s.Path)

	dir, err := os.OpenRoot(path)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("%w: %q", ErrStoragePathNotFound, path)
		}

		return fmt.Errorf("opening directory %q: %w", path, err)
	}

	defer func() {
		_ = dir.Close()
	}()

	var (
		random = &acopw.Random{
			Length:     8,
			UseLower:   true,
			UseUpper:   true,
			UseNumbers: true,
		}
		tmpFilename = random.Generate() + "-tmp"
		testContent = []byte("librario-access-test")
	)

	if err = dir.WriteFile(tmpFilename, testContent, 0o600); err != nil {
		return fmt.Errorf("%w: %q", ErrStoragePathWriteable, path)
	}

	content, err := dir.ReadFile(tmpFilename)
	if err != nil {
		return fmt.Errorf("%w: %q", ErrStoragePathReadable, path)
	}

	if !bytes.Equal(content, testContent) {
		return ErrStoragePathContentMismatch
	}

	if err = dir.Remove(tmpFilename); err != nil {
		return fmt.Errorf("%w: %q", ErrStoragePathRemoveTempFile, path+"/"+tmpFilename)
	}

	return nil
}

// setDefaults sets the default values for the storage configuration.
func (s *Storage) setDefaults() {
	if s.Path == "" {
		s.Path = defaultStoragePath
	}
}
