package printer

import (
	"context"
	"fmt"
	"sync/atomic"

	"github.com/rs/zerolog"
)

// LogQueue is the name of the only queue of DriverLog.
const LogQueue = "log"

// logPrinter logs every job instead of printing it. Its single queue is always idle, and a job leaves it at once.
type logPrinter struct {
	logger zerolog.Logger
	jobs   atomic.Int64
}

// newLogPrinter creates a logPrinter that logs to logger.
func newLogPrinter(logger zerolog.Logger) *logPrinter {
	return &logPrinter{
		logger: logger,
	}
}

// ListQueues implements Printer. It returns the single idle queue.
func (p *logPrinter) ListQueues(context.Context) ([]Queue, error) {
	return []Queue{
		{
			Name:   LogQueue,
			Status: QueueIdle,
		},
	}, nil
}

// GetQueue implements Printer. It returns the idle state of the single queue.
func (p *logPrinter) GetQueue(_ context.Context, name string) (QueueState, error) {
	if err := checkLogQueue(name); err != nil {
		return QueueState{}, err
	}
	return QueueState{
		Status:    QueueIdle,
		Accepting: true,
	}, nil
}

// ListPaperSizes implements Printer. It returns the sizes of a photo printer, with 4 × 6 inches as the default.
func (p *logPrinter) ListPaperSizes(_ context.Context, name string) ([]PaperSize, error) {
	if err := checkLogQueue(name); err != nil {
		return nil, err
	}
	return []PaperSize{
		{
			Name:     "w288h432",
			WidthMM:  101.6,
			HeightMM: 152.4,
			Default:  true,
		},
		{
			Name:     "w288h288",
			WidthMM:  101.6,
			HeightMM: 101.6,
		},
	}, nil
}

// ListJobs implements Printer. It returns no job, since every job leaves the queue at once.
func (p *logPrinter) ListJobs(context.Context, string) ([]string, error) {
	return nil, nil
}

// Submit implements Printer. It logs the job and returns a new job ID.
func (p *logPrinter) Submit(_ context.Context, name string, document []byte, options SubmitOptions) (string, error) {
	if err := checkLogQueue(name); err != nil {
		return "", err
	}

	jobID := fmt.Sprintf("%s-%d", LogQueue, p.jobs.Add(1))
	p.logger.Info().
		Str("queue", name).
		Str("job", jobID).
		Int("bytes", len(document)).
		Str("paperSize", options.PaperSize).
		Bool("fill", options.Fill).
		Msg("print job logged instead of printed")
	return jobID, nil
}

// Resume implements Printer. It does nothing, since the queue never stops.
func (p *logPrinter) Resume(_ context.Context, name string) error {
	return checkLogQueue(name)
}

// Cancel implements Printer. It does nothing, since the queue holds no job.
func (p *logPrinter) Cancel(_ context.Context, name string) error {
	return checkLogQueue(name)
}

// checkLogQueue returns ErrQueueNotFound for any other queue than the single one.
func checkLogQueue(name string) error {
	if queueName(name) != LogQueue {
		return ErrQueueNotFound
	}
	return nil
}
