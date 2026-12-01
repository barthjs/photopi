package service

import (
	"context"
	"fmt"
	"sync"

	"github.com/barthjs/photopi/internal/mailer"
	"github.com/barthjs/photopi/internal/printer"
)

// fakeTransport records sent mails instead of delivering them.
type fakeTransport struct {
	mu       sync.Mutex
	messages []mailer.Message
	err      error
	// onSend is called after a message is recorded, nil for nothing.
	onSend func()
}

// Send records the message and returns the prepared error.
func (r *fakeTransport) Send(_ context.Context, msg mailer.Message) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.messages = append(r.messages, msg)
	if r.onSend != nil {
		r.onSend()
	}
	return r.err
}

// sent returns a copy of the recorded messages.
func (r *fakeTransport) sent() []mailer.Message {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]mailer.Message(nil), r.messages...)
}

// fakeJob is one job a fakePrinter received.
type fakeJob struct {
	Queue    string
	Document []byte
	Options  printer.SubmitOptions
}

// fakePrinter is a print system in memory with a single queue. It records the submitted jobs,
// and its queue keeps the jobs listed in jobs.
type fakePrinter struct {
	mu        sync.Mutex
	queue     string
	state     printer.QueueState
	stateErr  error
	jobs      []string
	sizes     []printer.PaperSize
	submitted []fakeJob
	submitErr error
	// onQueue is called whenever the state of the queue is read, nil for nothing.
	onQueue func()
}

// newFakePrinter creates a fakePrinter with an idle queue of the name.
func newFakePrinter(queue string) *fakePrinter {
	return &fakePrinter{
		queue: queue,
		state: printer.QueueState{
			Status:    printer.QueueIdle,
			Accepting: true,
		},
	}
}

// ListQueues returns the single queue.
func (f *fakePrinter) ListQueues(context.Context) ([]printer.Queue, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return []printer.Queue{
		{
			Name:   f.queue,
			Status: f.state.Status,
		},
	}, nil
}

// GetQueue returns the state of the single queue and calls onQueue.
func (f *fakePrinter) GetQueue(_ context.Context, name string) (printer.QueueState, error) {
	f.mu.Lock()
	state, err, onQueue := f.state, f.stateErr, f.onQueue
	known := name == f.queue
	f.mu.Unlock()

	if !known {
		return printer.QueueState{}, printer.ErrQueueNotFound
	}
	if onQueue != nil {
		onQueue()
	}
	return state, err
}

// ListPaperSizes returns sizes for the single queue.
func (f *fakePrinter) ListPaperSizes(_ context.Context, name string) ([]printer.PaperSize, error) {
	if err := f.check(name); err != nil {
		return nil, err
	}
	return f.sizes, nil
}

// ListJobs returns the jobs the queue keeps.
func (f *fakePrinter) ListJobs(context.Context, string) ([]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.jobs...), nil
}

// Submit records the job and returns an ID numbered after the jobs so far, so the first job is "<queue>-1".
func (f *fakePrinter) Submit(_ context.Context, name string, document []byte, options printer.SubmitOptions) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	if f.submitErr != nil {
		return "", f.submitErr
	}
	f.submitted = append(f.submitted, fakeJob{
		Queue:    name,
		Document: document,
		Options:  options,
	})
	return fmt.Sprintf("%s-%d", f.queue, len(f.submitted)), nil
}

// Resume succeeds for the single queue.
func (f *fakePrinter) Resume(_ context.Context, name string) error {
	return f.check(name)
}

// Cancel succeeds for the single queue.
func (f *fakePrinter) Cancel(_ context.Context, name string) error {
	return f.check(name)
}

// Submitted returns a copy of the submitted jobs.
func (f *fakePrinter) Submitted() []fakeJob {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]fakeJob(nil), f.submitted...)
}

// check returns printer.ErrQueueNotFound for any other queue than the single one.
func (f *fakePrinter) check(name string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if name != f.queue {
		return printer.ErrQueueNotFound
	}
	return nil
}
