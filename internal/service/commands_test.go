//go:build unix

package service

import (
	"bytes"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/barthjs/photopi/internal/apitest"
)

func TestExecRunner_Start(t *testing.T) {
	t.Parallel()

	t.Run("starts without waiting", func(t *testing.T) {
		t.Parallel()

		runner := NewExecRunner(zerolog.Nop())

		err := runner.Start("true")

		require.NoError(t, err)
	})

	t.Run("logs a program that fails later", func(t *testing.T) {
		t.Parallel()

		var logs syncBuffer
		message := apitest.Faker(t).LetterN(12)
		runner := NewExecRunner(zerolog.New(&logs))

		err := runner.Start("sh", "-c", "echo "+message+"; exit 2")

		require.NoError(t, err)
		assert.Eventually(t, func() bool { return strings.Contains(logs.String(), message) }, 5*time.Second, 10*time.Millisecond)
	})

	t.Run("rejects an unknown program", func(t *testing.T) {
		t.Parallel()

		runner := NewExecRunner(zerolog.Nop())

		err := runner.Start("photopi-command-that-does-not-exist")

		assert.Error(t, err)
	})
}

// syncBuffer is a bytes.Buffer that is safe for a writer and a reader in different goroutines.
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

// Write appends p to the buffer.
func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

// String returns the content written so far.
func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}
