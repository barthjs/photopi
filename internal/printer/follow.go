package printer

import (
	"context"
	"errors"
	"slices"
	"time"
)

// JobStatus is the state of a job the print system holds.
type JobStatus string

const (
	// JobPrinting is a job of a queue that prints, or is about to.
	JobPrinting JobStatus = "printing"
	// JobWaiting is a job of a queue that does not print until it is resumed.
	JobWaiting JobStatus = "waiting"
	// JobDone is a job that left the queue.
	JobDone JobStatus = "done"
)

// Follow reads the job of a queue every interval and calls onJob with its state and the state of its queue,
// until the job left the queue or ctx ends. The print system lists a job until it is completed, canceled,
// or aborted and cannot tell these apart, so a job that left the queue counts as done.
// A job without an ID cannot be followed and counts as done at once. The end of ctx returns nil.
func Follow(ctx context.Context, p Printer, name, jobID string, interval time.Duration, onJob func(JobStatus, QueueState)) error {
	for jobID != "" {
		jobs, err := p.ListJobs(ctx, name)
		if err != nil {
			return stopped(ctx, err)
		}
		if !slices.Contains(jobs, jobID) {
			break
		}

		state, err := p.GetQueue(ctx, name)
		if err != nil {
			return stopped(ctx, err)
		}

		status := JobPrinting
		if !state.Ready() {
			status = JobWaiting
		}
		onJob(status, state)

		select {
		case <-ctx.Done():
			return nil
		case <-time.After(interval):
		}
	}

	onJob(JobDone, QueueState{})
	return nil
}

// Watch reads the state of a queue at once and then every interval, and calls onState with each one until ctx ends.
// A queue the print system does not know is reported as stopped and not accepting.
// Any other failed read goes to onError.
func Watch(ctx context.Context, p Printer, name string, interval time.Duration, onState func(QueueState), onError func(error)) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		state, err := p.GetQueue(ctx, name)
		switch {
		case ctx.Err() != nil:
			return
		case errors.Is(err, ErrQueueNotFound):
			onState(QueueState{
				Status: QueueStopped,
			})
		case err != nil:
			onError(err)
		default:
			onState(state)
		}

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// stopped returns nil once ctx ended, since the command failed because of it, and err otherwise.
func stopped(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return nil //nolint:nilerr // The command failed because ctx ended, which ends following the job without an error.
	}
	return err
}
