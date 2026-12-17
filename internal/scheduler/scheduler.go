// Package scheduler runs tasks on a schedule, once per tick, and records their ticks in the memory of the process.
package scheduler

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/rs/zerolog"
)

// defaultTimeout bounds one run of a task without a timeout of its own.
const defaultTimeout = 5 * time.Minute

const (
	// maxWait bounds how long the runner sleeps, so it notices a tick that passed while the system was suspended,
	// since a timer follows the monotonic clock, which stands still during a suspend.
	maxWait = time.Minute
	// refreshInterval is how often the runner records again that it knows its tasks and removes the forgotten ones.
	refreshInterval = time.Hour
	// finishTimeout bounds the write that records the end of a run.
	finishTimeout = 10 * time.Second
)

// Runner runs its tasks on their schedules.
type Runner struct {
	logger zerolog.Logger
	ledger *memoryLedger
	tasks  []Task
}

// New creates a Runner without tasks.
func New(logger zerolog.Logger) *Runner {
	return &Runner{
		logger: logger,
		ledger: newMemoryLedger(),
	}
}

// WithoutTick adapts work that does not need its tick to Task.Run.
func WithoutTick(run func(ctx context.Context) error) func(ctx context.Context, tick time.Time) error {
	return func(ctx context.Context, _ time.Time) error {
		return run(ctx)
	}
}

// Add registers tasks to run once Run starts.
func (r *Runner) Add(tasks ...Task) {
	r.tasks = append(r.tasks, tasks...)
}

// Tasks returns the registered tasks.
func (r *Runner) Tasks() []Task {
	return slices.Clone(r.tasks)
}

// States returns the recorded state of every task, ordered by name.
func (r *Runner) States(ctx context.Context) ([]State, error) {
	states, err := r.ledger.States(ctx)
	if err != nil {
		return nil, err
	}
	slices.SortFunc(states, func(a, b State) int { return strings.Compare(a.Name, b.Name) })
	return states, nil
}

// Run runs every due tick of the tasks until ctx is canceled and returns once the runs in flight ended.
// It rejects a task without a name, a schedule, or work.
func (r *Runner) Run(ctx context.Context) error {
	for _, task := range r.tasks {
		if task.Name == "" || task.Schedule == nil || task.Run == nil {
			return fmt.Errorf("scheduler: task %q needs a name, a schedule, and work", task.Name)
		}
	}
	if err := r.ledger.Register(ctx, r.tasks, time.Now()); err != nil {
		if ctx.Err() != nil {
			//nolint:nilerr // a shutdown before the start ends the runner without a failure
			return nil
		}
		return fmt.Errorf("scheduler: registering the tasks: %w", err)
	}

	var runs sync.WaitGroup
	defer runs.Wait()
	refreshed := time.Now()

	for {
		now := time.Now()
		if now.Sub(refreshed) >= refreshInterval {
			if err := r.ledger.Register(ctx, r.tasks, now); err != nil && ctx.Err() == nil {
				r.logger.Error().Err(err).Msg("failed to register the scheduled tasks")
			}
			refreshed = now
		}

		wait := maxWait
		for _, task := range r.tasks {
			r.start(ctx, &runs, task, now)
			wait = min(wait, task.Schedule.Next(now).Sub(now))
		}

		timer := time.NewTimer(max(wait, time.Millisecond))
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil
		case <-timer.C:
		}
	}
}

// start claims the due tick of the task and runs it on a goroutine of runs.
func (r *Runner) start(ctx context.Context, runs *sync.WaitGroup, task Task, now time.Time) {
	tick, claimed, err := r.ledger.Claim(ctx, task, now)
	if err != nil {
		if ctx.Err() == nil {
			r.logger.Error().Err(err).Str("task", task.Name).Msg("failed to claim the tick of a scheduled task")
		}
		return
	}
	if !claimed {
		return
	}
	runs.Go(func() { r.run(ctx, task, tick) })
}

// run performs one tick of the task with its timeout and records its end. A panic is logged as the error of the run,
// so it neither crashes the process nor keeps the task from running again.
func (r *Runner) run(ctx context.Context, task Task, tick time.Time) {
	runCtx, cancel := context.WithTimeout(ctx, timeout(task))
	defer cancel()

	err := runTask(runCtx, task, tick)
	switch {
	case err == nil:
	case ctx.Err() != nil:
		// A run cut short by the shutdown is the expected end of a clean shutdown, not a fault
	default:
		r.logger.Error().Err(err).Str("task", task.Name).Msg("scheduled task failed")
	}

	finishCtx, cancelFinish := context.WithTimeout(context.WithoutCancel(ctx), finishTimeout)
	defer cancelFinish()
	if err := r.ledger.Finish(finishCtx, task, time.Now(), err); err != nil {
		r.logger.Error().Err(err).Str("task", task.Name).Msg("failed to record the end of a scheduled task")
	}
}

// runTask runs the work of a task and turns a panic into an error.
func runTask(ctx context.Context, task Task, tick time.Time) (err error) {
	defer func() {
		if rec := recover(); rec != nil {
			err = fmt.Errorf("scheduled task panicked: %v", rec)
		}
	}()
	return task.Run(ctx, tick)
}

// timeout returns how long one run of the task may take.
func timeout(task Task) time.Duration {
	if task.Timeout > 0 {
		return task.Timeout
	}
	return defaultTimeout
}
