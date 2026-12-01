package printer

import (
	"context"
	"os"
	"sync"
)

// runnerCall is one recorded call of fakeRunner.
type runnerCall struct {
	Name string
	Args []string
	Env  []string
	// File holds the content of the last argument if it named a readable file at the time of the call,
	// since Submit deletes its temporary file right after the call.
	File []byte
}

// fakeRunner records calls instead of running programs and answers with scripted results.
type fakeRunner struct {
	mu    sync.Mutex
	calls []runnerCall
	// respond answers every call. Nil answers with empty output.
	respond func(call runnerCall) ([]byte, error)
}

// Output records the call and answers through respond.
func (f *fakeRunner) Output(_ context.Context, env []string, name string, args ...string) ([]byte, error) {
	return f.answer(env, name, args)
}

// CombinedOutput records the call and answers through respond.
func (f *fakeRunner) CombinedOutput(_ context.Context, env []string, name string, args ...string) ([]byte, error) {
	return f.answer(env, name, args)
}

// answer records the call with the file its last argument names and returns the scripted result.
func (f *fakeRunner) answer(env []string, name string, args []string) ([]byte, error) {
	call := runnerCall{
		Name: name,
		Args: args,
		Env:  env,
	}
	if len(args) > 0 {
		if data, err := os.ReadFile(args[len(args)-1]); err == nil {
			call.File = data
		}
	}

	f.mu.Lock()
	f.calls = append(f.calls, call)
	respond := f.respond
	f.mu.Unlock()

	if respond == nil {
		return nil, nil
	}
	return respond(call)
}

// Calls returns a copy of the recorded calls.
func (f *fakeRunner) Calls() []runnerCall {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]runnerCall(nil), f.calls...)
}

// fakePrinter answers ListJobs and GetQueue with scripted results and records how often they were called.
// Every other method of Printer is left to the embedded nil interface, so calling one panics.
type fakePrinter struct {
	Printer

	mu sync.Mutex
	// jobs answers ListJobs with the call number, starting at 1.
	jobs     func(call int) ([]string, error)
	jobCalls int
	// queue answers GetQueue with the call number, starting at 1.
	queue      func(call int) (QueueState, error)
	queueCalls int
}

// ListJobs answers through jobs.
func (f *fakePrinter) ListJobs(context.Context, string) ([]string, error) {
	f.mu.Lock()
	f.jobCalls++
	call := f.jobCalls
	f.mu.Unlock()
	return f.jobs(call)
}

// GetQueue answers through queue.
func (f *fakePrinter) GetQueue(context.Context, string) (QueueState, error) {
	f.mu.Lock()
	f.queueCalls++
	call := f.queueCalls
	f.mu.Unlock()
	return f.queue(call)
}
