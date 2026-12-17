package scheduler

import (
	"context"
	"sync"
	"time"
)

// memoryLedger records the ticks of the tasks in the memory of the process.
type memoryLedger struct {
	mu     sync.Mutex
	states map[string]*memoryState
}

// memoryState is the recorded state of one task.
type memoryState struct {
	State
	running bool
}

// newMemoryLedger creates an empty memoryLedger.
func newMemoryLedger() *memoryLedger {
	return &memoryLedger{
		states: make(map[string]*memoryState),
	}
}

// Register records the tasks with their next tick. A tick that passed before the process started is not caught up.
func (l *memoryLedger) Register(_ context.Context, tasks []Task, now time.Time) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	for _, task := range tasks {
		state, ok := l.states[task.Name]
		if ok && state.Schedule == task.Schedule.String() {
			continue
		}
		if !ok {
			state = &memoryState{}
			l.states[task.Name] = state
		}
		state.Name = task.Name
		state.Schedule = task.Schedule.String()
		state.NextRun = task.Schedule.Next(now)
	}
	return nil
}

// Claim starts the tick of the task that is due at now and returns it, or false when no tick is due
// or a run still holds the task. The next tick of the task moves to the first one after the claim.
func (l *memoryLedger) Claim(_ context.Context, task Task, now time.Time) (time.Time, bool, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	state, ok := l.states[task.Name]
	if !ok || state.running || state.NextRun.After(now) {
		return time.Time{}, false, nil
	}
	tick := state.NextRun
	state.running = true
	state.NextRun = task.Schedule.Next(now)
	state.LastStartedAt = now
	return tick, true, nil
}

// Finish records the end of a run at now with its error, nil after a success. A next tick that passed
// during the run moves to the first one after the end, so a run that outlasts its tick skips it.
func (l *memoryLedger) Finish(_ context.Context, task Task, now time.Time, runErr error) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	state, ok := l.states[task.Name]
	if !ok {
		return nil
	}
	state.running = false
	state.LastFinishedAt = now
	state.LastError = ""
	if runErr != nil {
		state.LastError = runErr.Error()
	}
	if !state.NextRun.After(now) {
		state.NextRun = task.Schedule.Next(now)
	}
	return nil
}

// States returns the recorded state of every task.
func (l *memoryLedger) States(_ context.Context) ([]State, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	states := make([]State, 0, len(l.states))
	for _, state := range l.states {
		states = append(states, state.State)
	}
	return states, nil
}
