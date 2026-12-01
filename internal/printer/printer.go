// Package printer prints documents on the queues of a print system and reports the state of the queues and their jobs.
package printer

import (
	"context"
	"errors"
	"fmt"

	"github.com/rs/zerolog"
)

// ErrQueueNotFound means the print system does not know the queue.
var ErrQueueNotFound = errors.New("printer: queue not found")

// Driver selects the print system.
type Driver string

const (
	// DriverCUPS prints through the CUPS commands of the host.
	DriverCUPS Driver = "cups"
	// DriverLog only logs every job and offers a single idle queue, for a computer without a printer.
	DriverLog Driver = "log"
)

// Runner runs the programs of the print system with env appended to the environment of the process.
// A program that ran but exited non-zero returns its output together with an *exec.ExitError.
type Runner interface {
	Output(ctx context.Context, env []string, name string, args ...string) ([]byte, error)
	CombinedOutput(ctx context.Context, env []string, name string, args ...string) ([]byte, error)
}

// Options holds the settings of a Printer.
type Options struct {
	Driver Driver
	// Runner replaces the runner of the programs of DriverCUPS, nil runs them on the host.
	Runner Runner
}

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

// New creates the Printer of the driver.
func New(logger zerolog.Logger, options Options) (Printer, error) {
	switch options.Driver {
	case DriverCUPS:
		runner := options.Runner
		if runner == nil {
			runner = execRunner{}
		}
		return newCUPSPrinter(runner), nil
	case DriverLog:
		return newLogPrinter(logger), nil
	default:
		return nil, fmt.Errorf("printer: unknown driver %q", options.Driver)
	}
}

// Queue is one queue of the print system.
type Queue struct {
	Name   string
	Status QueueStatus
}

// QueueStatus is the state of a queue.
type QueueStatus string

const (
	QueueIdle     QueueStatus = "idle"
	QueuePrinting QueueStatus = "printing"
	// QueueStopped is a queue that keeps its jobs until it is resumed.
	QueueStopped QueueStatus = "stopped"
	// QueueHolding is an enabled queue that holds new jobs instead of printing them.
	QueueHolding QueueStatus = "holding"
)

// QueueState is the state of a queue with what its driver reports about the printer.
type QueueState struct {
	Status QueueStatus
	// Accepting is false while the queue rejects new jobs.
	Accepting bool
	// Reasons are the IPP printer-state-reasons, such as media-empty-error.
	Reasons []string
	Markers []Marker
}

// Ready reports whether the queue prints new jobs.
func (s QueueState) Ready() bool {
	return s.Accepting && (s.Status == QueueIdle || s.Status == QueuePrinting)
}

// Marker is a supply of the printer with the share left of it.
type Marker struct {
	Name string
	// Level is the share left in percent, negative if the printer does not report it.
	Level int
}

// PaperSize is one page size the driver of a queue offers.
type PaperSize struct {
	// Name is the page size the driver expects, such as w288h432.
	Name string
	// WidthMM and HeightMM are 0 if the name does not reveal the size.
	WidthMM  float64
	HeightMM float64
	// Default marks the size the queue prints on without a paper size.
	Default bool
}

// SubmitOptions are the settings of one job.
type SubmitOptions struct {
	// PaperSize is a page size the driver offers, empty for the default of the queue.
	PaperSize string
	// Fill scales the document until it covers the paper, cutting off what reaches beyond it.
	Fill bool
}
