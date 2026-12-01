package service

import (
	"bytes"
	"os/exec"
	"strings"

	"github.com/rs/zerolog"
)

// CommandRunner starts external programs. ExecRunner implements it,
// and tests replace it, since the programs act on the host.
type CommandRunner interface {
	// Start starts a program without waiting for it to finish. It only reports whether starting failed.
	// Whether the program went on to succeed is logged once it exits.
	Start(name string, args ...string) error
}

// ExecRunner runs programs on the host through os/exec.
type ExecRunner struct {
	logger zerolog.Logger
}

// NewExecRunner creates an ExecRunner that logs the failures of started programs to logger.
func NewExecRunner(logger zerolog.Logger) ExecRunner {
	return ExecRunner{
		logger: logger,
	}
}

// Start starts the program without waiting for it to finish. A goroutine reaps the exited program
// and logs a failure with its output, since nobody else learns about it.
func (r ExecRunner) Start(name string, args ...string) error {
	var output bytes.Buffer
	cmd := exec.Command(name, args...) //nolint:noctx // The program may outlive the request that started it, so no context ends it.
	cmd.Stdout = &output
	cmd.Stderr = &output

	if err := cmd.Start(); err != nil {
		return err
	}

	go func() {
		if err := cmd.Wait(); err != nil {
			r.logger.Warn().
				Err(err).
				Str("command", name).
				Strs("args", args).
				Str("output", strings.TrimSpace(output.String())).
				Msg("started command failed")
		}
	}()

	return nil
}
