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

func TestAddressKey(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		address string
		want    string
	}{
		{
			name:    "keeps an ipv4 address",
			address: "203.0.113.9",
			want:    "203.0.113.9",
		},
		{
			name:    "counts an ipv6 address as its /64 network",
			address: "2001:db8:1:2:aaaa:bbbb:cccc:dddd",
			want:    "2001:db8:1:2::/64",
		},
		{
			name:    "unmaps an ipv4-mapped ipv6 address",
			address: "::ffff:203.0.113.9",
			want:    "203.0.113.9",
		},
		{
			name:    "keeps a value that is no address",
			address: "pipe",
			want:    "pipe",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := ratelimiter.AddressKey(tt.address)

			assert.Equal(t, tt.want, got)
		})
	}
}

func TestMailboxKey(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		email string
		want  string
	}{
		{
			name:  "lowercases the address",
			email: " Someone@Example.COM ",
			want:  "someone@example.com",
		},
		{
			name:  "drops the subaddress",
			email: "someone+news@example.com",
			want:  "someone@example.com",
		},
		{
			name:  "keeps a value without an at sign",
			email: "Someone",
			want:  "someone",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := ratelimiter.MailboxKey(tt.email)

			assert.Equal(t, tt.want, got)
		})
	}
}
