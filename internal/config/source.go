// SPDX-FileCopyrightText: 2026 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package config

import "git.sr.ht/~jamesponddotco/credential-go"

// Source represents a source of book metadata.
type Source struct {
	// Hardcover is the Hardcover.app source.
	Hardcover *Hardcover `json:"hardcover"`

	// ISBNDB is the ISBNDB source.
	ISBNDB *ISBNDB `json:"isbndb"`

	// GoogleBooks is the Google Books source.
	GoogleBooks *GoogleBooks `json:"googlebooks"`

	// Goodreads is the Goodreads source.
	Goodreads *Goodreads `json:"goodreads"`
}

// validate validates the source configuration.
func (s *Source) validate() error {
	if s.Hardcover != nil {
		if err := s.Hardcover.validate(); err != nil {
			return err
		}
	}

	if s.ISBNDB != nil {
		if err := s.ISBNDB.validate(); err != nil {
			return err
		}
	}

	if s.GoogleBooks != nil {
		if err := s.GoogleBooks.validate(); err != nil {
			return err
		}
	}

	if s.Goodreads != nil {
		if err := s.Goodreads.validate(); err != nil {
			return err
		}
	}

	return nil
}

// setSecrets populates the sources with the necessary secrets.
func (s *Source) setSecrets(store credential.Store) error {
	if s.Hardcover != nil {
		if err := s.Hardcover.setSecrets(store); err != nil {
			return err
		}
	}

	if s.ISBNDB != nil {
		if err := s.ISBNDB.setSecrets(store); err != nil {
			return err
		}
	}

	if s.GoogleBooks != nil {
		if err := s.GoogleBooks.setSecrets(store); err != nil {
			return err
		}
	}

	return nil
}

// setDefaults sets the default values for all sources.
func (s *Source) setDefaults() {
	if s.Hardcover != nil {
		s.Hardcover.setDefaults()
	}

	if s.ISBNDB != nil {
		s.ISBNDB.setDefaults()
	}

	if s.GoogleBooks != nil {
		s.GoogleBooks.setDefaults()
	}

	if s.Goodreads != nil {
		s.Goodreads.setDefaults()
	}
}
