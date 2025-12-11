// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package ierrors

// Common error codes for the application.
const (
	_ = iota
	ErrCodeUnknown
	ErrCodeOutput
	ErrCodeUsage
	ErrCodeInterrupted
	ErrCodeConfiguration
	ErrCodeDatabase
	ErrCodeServer
	ErrCodeFilesystem
	ErrCodeNetwork
	ErrCodeAuth
	ErrCodeValidation
)
