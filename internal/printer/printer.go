// Package printer prints documents on the queues of a print system and reports the state of the queues and their jobs,
// behind a driver-agnostic interface, with interchangeable CUPS and log backends.
package printer

import (
	"context"
	"errors"
	"fmt"

	"github.com/rs/zerolog"
)

// Driver selects the print system.
type Driver string

const (
	// DriverCUPS prints through the CUPS commands of the host.
	DriverCUPS Driver = "cups"
	// DriverLog only logs every job and offers a single idle queue, for a computer without a printer.
	DriverLog Driver = "log"
)

// ErrQueueNotFound means the print system does not know the queue.
var ErrQueueNotFound = errors.New("printer: queue not found")

// Printer is a print system with its queues. A queue is addressed by its name, and a job may name an instance
// of a queue after a slash, which the other methods ignore.
type Printer interface {
	// ListQueues returns every queue. No queue gives an empty list, not an error.
	ListQueues(ctx context.Context) ([]Queue, error)
	// GetQueue returns the state of a queue, or ErrQueueNotFound.
	GetQueue(ctx context.Context, name string) (QueueState, error)
	// ListPaperSizes returns the page sizes the driver of a queue offers in its order, or ErrQueueNotFound.
	ListPaperSizes(ctx context.Context, name string) ([]PaperSize, error)
	// ListJobs returns the IDs of the jobs a queue has not completed, canceled, or aborted yet.
	ListJobs(ctx context.Context, name string) ([]string, error)
	// Submit prints a PDF document on a queue and returns the ID of its job, empty if the print system names none.
	Submit(ctx context.Context, name string, document []byte, options SubmitOptions) (string, error)
	// Resume lets a queue accept new jobs, enables it again, and releases its held jobs, or returns ErrQueueNotFound.
	Resume(ctx context.Context, name string) error
	// Cancel cancels every job of a queue, or returns ErrQueueNotFound.
	Cancel(ctx context.Context, name string) error
}

// Runner runs the programs of the print system with env appended to the environment of the process.
// A program that ran but exited non-zero returns its output together with an *exec.ExitError.
type Runner interface {
	// Output runs a program and returns its standard output.
	Output(ctx context.Context, env []string, name string, args ...string) ([]byte, error)
	// CombinedOutput runs a program and returns its standard output and standard error together.
	CombinedOutput(ctx context.Context, env []string, name string, args ...string) ([]byte, error)
}

// Options holds the settings of a Printer.
type Options struct {
	Driver Driver
}

// Option configures the Printer that New creates.
type Option func(*settings)

// settings holds the values that the Option values set.
type settings struct {
	runner Runner
}

// WithRunner runs the programs of DriverCUPS through runner instead of on the host. A nil runner is ignored.
func WithRunner(runner Runner) Option {
	return func(s *settings) {
		if runner != nil {
			s.runner = runner
		}
	}
}

// New creates a Printer for the configured Driver.
func New(logger zerolog.Logger, options Options, opts ...Option) (Printer, error) {
	s := settings{
		runner: execRunner{},
	}
	for _, opt := range opts {
		opt(&s)
	}

	switch options.Driver {
	case DriverCUPS:
		return newCUPSPrinter(s.runner), nil
	case DriverLog:
		return newLogPrinter(logger), nil
	default:
		return nil, fmt.Errorf("printer: unknown driver %q", options.Driver)
	}
}
