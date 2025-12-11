// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package app

import (
	"fmt"
	"os"

	"go.cipher.host/cmdkit"
	"go.pagina394.com/librario/cmd/librarioctl/internal/ierrors"
	"go.pagina394.com/librario/internal/key"
)

// ErrGenerateKey is the error message returned when the key cannot be written
// to the output.
const ErrGenerateKey cmdkit.Error = "failed to generate service key"

// NewGenerateKeyCommand returns the "generate-key" command, which is
// responsible for generating a valid API key.
func NewGenerateKeyCommand() *cmdkit.Command {
	cmd := cmdkit.NewCommand("generate-key", "generate a valid API key", "")

	cmd.RunE = GenerateKeyAction

	return cmd
}

// GenerateKeyAction is the action for the "generate-key" command.
func GenerateKeyAction(_ []string) error {
	secret := key.Generate()

	if _, err := fmt.Fprintf(os.Stdout, "%s\n", secret); err != nil {
		return cmdkit.NewExitError(
			fmt.Errorf("%w: %w", ErrGenerateKey, err),
			ierrors.ErrCodeOutput,
		)
	}

	return nil
}
