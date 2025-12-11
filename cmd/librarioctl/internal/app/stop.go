// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package app

import (
	"fmt"
	"os"
	"strconv"
	"syscall"

	"go.cipher.host/cmdkit"
	"go.pagina394.com/librario/cmd/librarioctl/internal/ierrors"
	"go.pagina394.com/librario/internal/config"
)

const (
	// ErrStopServer is the error message returned when the server cannot be
	// stopped.
	ErrStopServer cmdkit.Error = "failed to stop server"

	// ErrReadPIDFile is the error message returned when the PID file cannot be
	// read.
	ErrReadPIDFile cmdkit.Error = "cannot read PID file"

	// ErrParsePIDFile is the error message returned when the PID file cannot be
	// parsed.
	ErrParsePIDFile cmdkit.Error = "cannot parse PID file"

	// ErrRemovePIDFile is the error message returned when the PID file cannot be
	// removed.
	ErrRemovePIDFile cmdkit.Error = "cannot remove PID file"

	// ErrServerProcess is the error message returned when the server process
	// cannot be found.
	ErrServerProcess cmdkit.Error = "server process not found"

	// ErrStopSignal is the error message returned when the stop signal cannot be
	// sent to the server.
	ErrStopSignal cmdkit.Error = "cannot send stop signal to server"
)

// stopCommand represents the "stop" command.
type stopCommand struct {
	config string
}

// NewStopCommand returns the "stop" command, which is responsible for stopping
// the server.
func NewStopCommand() *cmdkit.Command {
	var (
		stop = &stopCommand{}
		cmd  = cmdkit.NewCommand("stop", "stop the server", "[flags]")
	)

	cmd.Flags.StringVar(&stop.config, "config", config.DefaultConfigLocation, "path to the configuration file")
	cmd.AddShorthand("config", "c")

	cmd.RunE = stop.Action

	return cmd
}

// Action is the action for the "stop" command.
func (c *stopCommand) Action(_ []string) error {
	cfg, err := config.Load(c.config)
	if err != nil {
		return cmdkit.NewExitError(
			fmt.Errorf("%w: %w", ErrStopServer, err),
			ierrors.ErrCodeConfiguration,
		)
	}

	pidBytes, err := os.ReadFile(cfg.Server.PID)
	if err != nil {
		return cmdkit.NewExitError(
			fmt.Errorf("%w: %w: %w", ErrStopServer, ErrReadPIDFile, err),
			ierrors.ErrCodeFilesystem,
		)
	}

	pid, err := strconv.Atoi(string(pidBytes))
	if err != nil {
		return cmdkit.NewExitError(
			fmt.Errorf("%w: %w: %w", ErrStopServer, ErrParsePIDFile, err),
			ierrors.ErrCodeFilesystem,
		)
	}

	process, err := os.FindProcess(pid)
	if err != nil {
		return cmdkit.NewExitError(
			fmt.Errorf("%w: %w: %w", ErrStopServer, ErrServerProcess, err),
			ierrors.ErrCodeServer,
		)
	}

	if err = process.Signal(syscall.SIGTERM); err != nil {
		return cmdkit.NewExitError(
			fmt.Errorf("%w: %w: %w", ErrStopServer, ErrStopSignal, err),
			ierrors.ErrCodeServer,
		)
	}

	if err = os.Remove(cfg.Server.PID); err != nil && !os.IsNotExist(err) {
		return cmdkit.NewExitError(
			fmt.Errorf("%w: %w: %w", ErrStopServer, ErrRemovePIDFile, err),
			ierrors.ErrCodeFilesystem,
		)
	}

	return nil
}
