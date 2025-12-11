// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"os"

	"go.cipher.host/cmdkit"
	"go.pagina394.com/librario/cmd/librarioctl/internal/app"
	"go.pagina394.com/librario/internal/meta"
)

func main() {
	cli := cmdkit.New(meta.CLI, meta.Description, meta.Version)

	cli.AddCommand(app.NewStartCommand())
	cli.AddCommand(app.NewStopCommand())
	cli.AddCommand((app.NewGenerateKeyCommand()))

	cli.Examples = []string{
		meta.CLI + " start --config '/etc/librario/config.json'",
		meta.CLI + " stop --config '/etc/librario/config.json'",
		meta.CLI + " generate-key > '/etc/librario/credential/librario-key'",
	}

	if err := cli.Run(os.Args[1:]); err != nil {
		cli.Errorf("error: %v\n", err)

		cmdkit.Exit(err)
	}
}
