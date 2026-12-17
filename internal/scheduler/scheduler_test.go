package scheduler_test

import (
	"bytes"
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/barthjs/photopi/internal/scheduler"
)

func TestWithoutTick(t *testing.T) {
	t.Parallel()

	t.Run("runs the work without its tick", func(t *testing.T) {
		t.Parallel()

		var ran bool

		err := scheduler.WithoutTick(func(context.Context) error {
			ran = true
			return assert.AnError
		})(t.Context(), time.Now())

		require.ErrorIs(t, err, assert.AnError)
		assert.True(t, ran)
	})
}

func TestRunner_Tasks(t *testing.T) {
	t.Parallel()

	t.Run("returns the added tasks", func(t *testing.T) {
		t.Parallel()

		runner := newRunner(t, zerolog.Nop())
		runner.Add(countingTask("first", new(atomic.Int32)), countingTask("second", new(atomic.Int32)))

		tasks := runner.Tasks()

		require.Len(t, tasks, 2)
		assert.Equal(t, "first", tasks[0].Name)
		assert.Equal(t, "second", tasks[1].Name)
	})
}

func TestRunner_States(t *testing.T) {
	t.Parallel()

	t.Run("returns the recorded runs ordered by name", func(t *testing.T) {
		t.Parallel()

		synctest.Test(t, func(t *testing.T) {
			runner := newRunner(t, zerolog.Nop())
			runner.Add(
				failingTask("second", errors.New("smtp down")),
				countingTask("first", new(atomic.Int32)),
			)
			stop := run(t, runner)
			time.Sleep(time.Minute)
			synctest.Wait()
			stop()

			states, err := runner.States(t.Context())

			require.NoError(t, err)
			require.Len(t, states, 2)
			assert.Equal(t, "first", states[0].Name)
			assert.Equal(t, "every 1m0s", states[0].Schedule)
			assert.Empty(t, states[0].LastError)
			assert.Equal(t, "second", states[1].Name)
			assert.Equal(t, "smtp down", states[1].LastError)
			assert.False(t, states[1].LastStartedAt.IsZero())
			assert.Equal(t, time.Now().Truncate(time.Minute).Add(time.Minute), states[1].NextRun)
		})
	})
}

func TestRunner_Run(t *testing.T) {
	t.Parallel()

	t.Run("runs a task on every tick of its schedule", func(t *testing.T) {
		t.Parallel()

		synctest.Test(t, func(t *testing.T) {
			var runs atomic.Int32
			runner := newRunner(t, zerolog.Nop())
			runner.Add(countingTask("count", &runs))
			stop := run(t, runner)

			time.Sleep(3*time.Minute + time.Second)
			synctest.Wait()
			stop()

			assert.Equal(t, int32(3), runs.Load(), "the first run waits for the first tick")
		})
	})

	t.Run("hands the tick to the task", func(t *testing.T) {
		t.Parallel()

		synctest.Test(t, func(t *testing.T) {
			var ticks []time.Time
			runner := newRunner(t, zerolog.Nop())
			runner.Add(scheduler.Task{
				Name:     "ticks",
				Schedule: scheduler.Every(time.Hour),
				Run: func(_ context.Context, tick time.Time) error {
					ticks = append(ticks, tick)
					return nil
				},
			})
			start := time.Now()
			stop := run(t, runner)

			time.Sleep(time.Hour + time.Minute)
			synctest.Wait()
			stop()

			assert.Equal(t, []time.Time{
				start.Truncate(time.Hour).Add(time.Hour),
			}, ticks)
		})
	})

	t.Run("skips the ticks a run outlasts", func(t *testing.T) {
		t.Parallel()

		synctest.Test(t, func(t *testing.T) {
			var runs atomic.Int32
			runner := newRunner(t, zerolog.Nop())
			runner.Add(scheduler.Task{
				Name:     "slow",
				Schedule: scheduler.Every(time.Minute),
				Timeout:  time.Hour,
				Run: func(context.Context, time.Time) error {
					runs.Add(1)
					time.Sleep(150 * time.Second)
					return nil
				},
			})
			stop := run(t, runner)

			time.Sleep(4*time.Minute + time.Second)
			synctest.Wait()
			stop()

			assert.Equal(t, int32(2), runs.Load(), "the run from minute one to three.5 skips minute two and three")
		})
	})

	t.Run("keeps running a task that fails or panics", func(t *testing.T) {
		t.Parallel()

		synctest.Test(t, func(t *testing.T) {
			logs := &syncBuffer{}
			var panics atomic.Int32
			runner := newRunner(t, zerolog.New(logs))
			runner.Add(
				failingTask("failing", errors.New("smtp down")),
				scheduler.Task{
					Name:     "panicking",
					Schedule: scheduler.Every(time.Minute),
					Run: func(context.Context, time.Time) error {
						panics.Add(1)
						panic("boom")
					},
				},
			)
			stop := run(t, runner)

			time.Sleep(2*time.Minute + time.Second)
			synctest.Wait()
			stop()

			assert.Equal(t, int32(2), panics.Load())
			assert.True(t, logs.contains("smtp down"))
			assert.True(t, logs.contains("scheduled task panicked: boom"))
		})
	})

	t.Run("bounds a run by the timeout of its task", func(t *testing.T) {
		t.Parallel()

		synctest.Test(t, func(t *testing.T) {
			var ended atomic.Bool
			runner := newRunner(t, zerolog.Nop())
			runner.Add(scheduler.Task{
				Name:     "slow",
				Schedule: scheduler.Every(time.Hour),
				Timeout:  time.Second,
				Run: func(ctx context.Context, _ time.Time) error {
					<-ctx.Done()
					ended.Store(true)
					return ctx.Err()
				},
			})
			stop := run(t, runner)

			time.Sleep(time.Hour + 2*time.Second)
			synctest.Wait()

			assert.True(t, ended.Load())
			stop()
		})
	})

	t.Run("waits for the runs in flight once canceled", func(t *testing.T) {
		t.Parallel()

		synctest.Test(t, func(t *testing.T) {
			var finished atomic.Bool
			runner := newRunner(t, zerolog.Nop())
			runner.Add(scheduler.Task{
				Name:     "draining",
				Schedule: scheduler.Every(time.Minute),
				Run: func(ctx context.Context, _ time.Time) error {
					<-ctx.Done()
					time.Sleep(time.Second)
					finished.Store(true)
					return nil
				},
			})
			stop := run(t, runner)
			time.Sleep(time.Minute + time.Second)

			stop()

			assert.True(t, finished.Load())
		})
	})

	t.Run("logs no failure for a run the shutdown cuts short", func(t *testing.T) {
		t.Parallel()

		synctest.Test(t, func(t *testing.T) {
			logs := &syncBuffer{}
			runner := newRunner(t, zerolog.New(logs))
			runner.Add(scheduler.Task{
				Name:     "long",
				Schedule: scheduler.Every(time.Minute),
				Run: func(ctx context.Context, _ time.Time) error {
					<-ctx.Done()
					return ctx.Err()
				},
			})
			stop := run(t, runner)
			time.Sleep(time.Minute + time.Second)

			stop()

			assert.False(t, logs.contains("scheduled task failed"))
		})
	})

	t.Run("rejects a task without a schedule", func(t *testing.T) {
		t.Parallel()

		runner := newRunner(t, zerolog.Nop())
		runner.Add(scheduler.Task{
			Name: "broken",
			Run:  scheduler.WithoutTick(func(context.Context) error { return nil }),
		})

		err := runner.Run(t.Context())

		require.Error(t, err)
	})
}

// newRunner returns a runner on the memory driver.
func newRunner(t *testing.T, logger zerolog.Logger) *scheduler.Runner {
	t.Helper()

	return scheduler.New(logger)
}

// run runs the runner until the returned stop function cancels it and waits for its return.
func run(t *testing.T, runner *scheduler.Runner) func() {
	t.Helper()

	ctx, cancel := context.WithCancel(t.Context())
	var wg sync.WaitGroup
	wg.Go(func() { assert.NoError(t, runner.Run(ctx)) })
	return func() {
		cancel()
		wg.Wait()
	}
}

// countingTask returns a task that counts its runs every minute.
func countingTask(name string, runs *atomic.Int32) scheduler.Task {
	return scheduler.Task{
		Name:     name,
		Schedule: scheduler.Every(time.Minute),
		Run: func(context.Context, time.Time) error {
			runs.Add(1)
			return nil
		},
	}
}

// failingTask returns a task that fails with the error every minute.
func failingTask(name string, err error) scheduler.Task {
	return scheduler.Task{
		Name:     name,
		Schedule: scheduler.Every(time.Minute),
		Run: func(context.Context, time.Time) error {
			return err
		},
	}
}

// syncBuffer collects log output written from several goroutines.
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

// Write appends to the buffer.
func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

// contains reports whether the collected output contains the text.
func (b *syncBuffer) contains(text string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return bytes.Contains(b.buf.Bytes(), []byte(text))
}
