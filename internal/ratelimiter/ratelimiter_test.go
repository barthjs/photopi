package ratelimiter_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/barthjs/photopi/internal/ratelimiter"
)

func TestWithClock(t *testing.T) {
	t.Parallel()

	t.Run("ignores a nil clock", func(t *testing.T) {
		t.Parallel()

		limiter := newLimiter(t, ratelimiter.WithClock(nil))

		allowed, _, err := limiter.Allow(t.Context(), "client", 1, time.Minute)

		require.NoError(t, err)
		assert.True(t, allowed)
	})
}

func TestNew(t *testing.T) {
	t.Parallel()

	t.Run("returns a prunable memory limiter", func(t *testing.T) {
		t.Parallel()

		limiter := newLimiter(t)

		_, ok := limiter.(ratelimiter.Prunable)
		assert.True(t, ok, "the in-memory limiter needs the periodic cleanup")
	})
}
