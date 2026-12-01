package printer

import (
	"bytes"
	"testing"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLogPrinter_ListQueues(t *testing.T) {
	t.Parallel()

	t.Run("returns the single idle queue", func(t *testing.T) {
		t.Parallel()

		queues, err := newLogPrinter(zerolog.Nop()).ListQueues(t.Context())

		require.NoError(t, err)
		assert.Equal(t, []Queue{
			{
				Name:   LogQueue,
				Status: QueueIdle,
			},
		}, queues)
	})
}

func TestLogPrinter_GetQueue(t *testing.T) {
	t.Parallel()

	t.Run("returns a queue that prints", func(t *testing.T) {
		t.Parallel()

		state, err := newLogPrinter(zerolog.Nop()).GetQueue(t.Context(), LogQueue)

		require.NoError(t, err)
		assert.True(t, state.Ready())
	})

	t.Run("returns not found for another queue", func(t *testing.T) {
		t.Parallel()

		_, err := newLogPrinter(zerolog.Nop()).GetQueue(t.Context(), "office")

		assert.ErrorIs(t, err, ErrQueueNotFound)
	})
}

func TestLogPrinter_ListPaperSizes(t *testing.T) {
	t.Parallel()

	t.Run("offers the sizes of a photo printer with 4 x 6 inches as the default", func(t *testing.T) {
		t.Parallel()

		sizes, err := newLogPrinter(zerolog.Nop()).ListPaperSizes(t.Context(), LogQueue)

		require.NoError(t, err)
		require.NotEmpty(t, sizes)
		assert.Equal(t, "w288h432", sizes[0].Name)
		assert.True(t, sizes[0].Default)
	})
}

func TestLogPrinter_ListJobs(t *testing.T) {
	t.Parallel()

	t.Run("returns no job", func(t *testing.T) {
		t.Parallel()

		jobs, err := newLogPrinter(zerolog.Nop()).ListJobs(t.Context(), LogQueue)

		require.NoError(t, err)
		assert.Empty(t, jobs)
	})
}

func TestLogPrinter_Submit(t *testing.T) {
	t.Parallel()

	t.Run("logs the job and numbers it", func(t *testing.T) {
		t.Parallel()

		var logs bytes.Buffer
		p := newLogPrinter(zerolog.New(&logs))
		_, err := p.Submit(t.Context(), LogQueue, []byte("%PDF"), SubmitOptions{})
		require.NoError(t, err)

		jobID, err := p.Submit(t.Context(), LogQueue, []byte("%PDF"), SubmitOptions{
			PaperSize: "w288h432",
		})

		require.NoError(t, err)
		assert.Equal(t, "log-2", jobID)
		assert.Contains(t, logs.String(), `"paperSize":"w288h432"`)
	})

	t.Run("returns not found for another queue", func(t *testing.T) {
		t.Parallel()

		_, err := newLogPrinter(zerolog.Nop()).Submit(t.Context(), "office", nil, SubmitOptions{})

		assert.ErrorIs(t, err, ErrQueueNotFound)
	})
}

func TestLogPrinter_Resume(t *testing.T) {
	t.Parallel()

	t.Run("succeeds for the single queue", func(t *testing.T) {
		t.Parallel()

		err := newLogPrinter(zerolog.Nop()).Resume(t.Context(), LogQueue)

		assert.NoError(t, err)
	})

	t.Run("returns not found for another queue", func(t *testing.T) {
		t.Parallel()

		err := newLogPrinter(zerolog.Nop()).Resume(t.Context(), "office")

		assert.ErrorIs(t, err, ErrQueueNotFound)
	})
}

func TestLogPrinter_Cancel(t *testing.T) {
	t.Parallel()

	t.Run("succeeds for the single queue", func(t *testing.T) {
		t.Parallel()

		err := newLogPrinter(zerolog.Nop()).Cancel(t.Context(), LogQueue)

		assert.NoError(t, err)
	})

	t.Run("returns not found for another queue", func(t *testing.T) {
		t.Parallel()

		err := newLogPrinter(zerolog.Nop()).Cancel(t.Context(), "office")

		assert.ErrorIs(t, err, ErrQueueNotFound)
	})
}
