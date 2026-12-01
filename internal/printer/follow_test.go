package printer

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/barthjs/photopi/internal/apitest"
)

func TestFollow(t *testing.T) {
	t.Parallel()

	queue := apitest.Faker(t).LetterN(8)
	jobID := queue + "-7"

	stopped := QueueState{
		Status:    QueueStopped,
		Accepting: true,
	}

	t.Run("reports the job until it leaves the queue", func(t *testing.T) {
		t.Parallel()

		p := &fakePrinter{
			jobs: func(call int) ([]string, error) {
				if call == 1 {
					return []string{queue + "-1", jobID}, nil
				}
				return nil, nil
			},
			queue: func(int) (QueueState, error) { return stopped, nil },
		}
		var statuses []JobStatus

		err := Follow(t.Context(), p, queue, jobID, time.Millisecond, func(status JobStatus, _ QueueState) {
			statuses = append(statuses, status)
		})

		require.NoError(t, err)
		assert.Equal(t, []JobStatus{JobWaiting, JobDone}, statuses, "a stopped queue keeps the job waiting")
	})

	t.Run("reports a job of a ready queue as printing", func(t *testing.T) {
		t.Parallel()

		ctx, cancel := context.WithCancel(t.Context())
		p := &fakePrinter{
			jobs: func(int) ([]string, error) { return []string{jobID}, nil },
			queue: func(int) (QueueState, error) {
				return QueueState{
					Status:    QueueIdle,
					Accepting: true,
				}, nil
			},
		}
		var statuses []JobStatus

		err := Follow(ctx, p, queue, jobID, time.Hour, func(status JobStatus, _ QueueState) {
			statuses = append(statuses, status)
			cancel()
		})

		require.NoError(t, err, "the end of ctx is no error")
		assert.Equal(t, []JobStatus{JobPrinting}, statuses)
	})

	t.Run("reports a job without an ID as done at once", func(t *testing.T) {
		t.Parallel()

		var statuses []JobStatus

		err := Follow(t.Context(), &fakePrinter{}, queue, "", time.Hour, func(status JobStatus, _ QueueState) {
			statuses = append(statuses, status)
		})

		require.NoError(t, err)
		assert.Equal(t, []JobStatus{JobDone}, statuses)
	})

	t.Run("reports a failed read of the queue", func(t *testing.T) {
		t.Parallel()

		p := &fakePrinter{
			jobs: func(int) ([]string, error) { return nil, errors.New("scheduler not running") },
		}

		err := Follow(t.Context(), p, queue, jobID, time.Hour, func(JobStatus, QueueState) {})

		assert.ErrorContains(t, err, "scheduler not running")
	})
}

func TestWatch(t *testing.T) {
	t.Parallel()

	queue := apitest.Faker(t).LetterN(8)

	t.Run("reports every state until ctx ends", func(t *testing.T) {
		t.Parallel()

		ctx, cancel := context.WithCancel(t.Context())
		p := &fakePrinter{
			queue: func(call int) (QueueState, error) {
				switch call {
				case 1:
					return QueueState{
						Status:    QueueIdle,
						Accepting: true,
					}, nil
				case 2:
					return QueueState{}, ErrQueueNotFound
				default:
					return QueueState{}, errors.New("scheduler not running")
				}
			},
		}
		var states []QueueState
		var errs []error

		Watch(ctx, p, queue, time.Millisecond, func(state QueueState) {
			states = append(states, state)
		}, func(err error) {
			errs = append(errs, err)
			cancel()
		})

		assert.Equal(t, []QueueState{
			{
				Status:    QueueIdle,
				Accepting: true,
			},
			{
				Status: QueueStopped,
			},
		}, states, "an unknown queue counts as stopped")
		require.Len(t, errs, 1)
		assert.ErrorContains(t, errs[0], "scheduler not running")
	})
}
