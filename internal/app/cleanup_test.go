package app

import (
	"bytes"
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRunCleanup(t *testing.T) {
	t.Parallel()

	t.Run("clears expired entries periodically until canceled", func(t *testing.T) {
		t.Parallel()

		target := &countingPrunable{
			cleared: make(chan struct{}, 1),
		}
		ctx, cancel := context.WithCancel(t.Context())
		done := make(chan struct{})

		go func() {
			runCleanup(ctx, zerolog.Nop(), "store", time.Millisecond, target)
			close(done)
		}()

		waitForClear(t, target)
		cancel()
		select {
		case <-done:
		case <-time.After(time.Second):
			require.FailNow(t, "runCleanup did not return after cancel")
		}
	})

	t.Run("logs a failed run under its name", func(t *testing.T) {
		t.Parallel()

		target := &countingPrunable{
			cleared: make(chan struct{}, 1),
			err:     errors.New("store unavailable"),
		}
		var logs lockedBuffer
		ctx, cancel := context.WithCancel(t.Context())
		done := make(chan struct{})

		go func() {
			runCleanup(ctx, zerolog.New(&logs), "store", time.Millisecond, target)
			close(done)
		}()

		waitForClear(t, target)
		cancel()
		<-done
		assert.Contains(t, logs.String(), `"cleanup":"store"`)
		assert.Contains(t, logs.String(), "store unavailable")
	})
}

// waitForClear waits until target was cleared once and fails the test after a second.
func waitForClear(t *testing.T, target *countingPrunable) {
	t.Helper()

	select {
	case <-target.cleared:
	case <-time.After(time.Second):
		require.FailNow(t, "ClearExpired was not called")
	}
}

// countingPrunable signals every call of ClearExpired and fails with err if it is set.
type countingPrunable struct {
	cleared chan struct{}
	err     error
}

// ClearExpired signals the call on the cleared channel without blocking and returns err.
func (c *countingPrunable) ClearExpired(context.Context) error {
	select {
	case c.cleared <- struct{}{}:
	default:
	}
	return c.err
}

// lockedBuffer is a buffer that the cleanup goroutine writes to while the test reads it.
type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

// Write appends p to the buffer.
func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

// String returns the content of the buffer.
func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}
