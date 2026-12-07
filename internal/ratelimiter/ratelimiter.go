// Package ratelimiter provides fixed-window rate limiting.
package ratelimiter

import (
	"context"
	"net/netip"
	"strings"
	"time"
)

// ipv6NetworkBits is the prefix length of the IPv6 network that AddressKey counts as one client.
const ipv6NetworkBits = 64

// Limiter counts attempts per key within a fixed time window, every attempt with Allow,
// or only the failures with TooManyAttempts before, Hit after a failure, and Reset after a success.
type Limiter interface {
	// Allow atomically counts an attempt for a key and reports whether it is still within the limit for the current window,
	// plus the seconds until reset when it is not.
	Allow(ctx context.Context, key string, limit int, window time.Duration) (allowed bool, retryAfter int64, err error)
	// TooManyAttempts reports whether a key has already reached the limit, without counting a hit.
	TooManyAttempts(ctx context.Context, key string, limit int) (bool, error)
	// Hit counts a single attempt for a key and (re)sets its window.
	Hit(ctx context.Context, key string, window time.Duration) error

	// Remaining returns the number of allowed attempts left in the current window.
	// It returns 0 if the limit has been reached or exceeded.
	Remaining(ctx context.Context, key string, limit int) (int, error)
	// AvailableIn returns the seconds until the key's window resets, or 0 when no window is open.
	AvailableIn(ctx context.Context, key string) (retryAfter int64, err error)

	// Reset removes all recorded attempts for a key.
	Reset(ctx context.Context, key string) error
}

// Prunable is implemented by the drivers whose expired entries a periodic job has to remove.
type Prunable interface {
	// ClearExpired removes all entries that have expired.
	ClearExpired(ctx context.Context) error
}

// Option configures the Limiter that New creates.
type Option func(*settings)

// settings holds the values that the Option values set.
type settings struct {
	now func() time.Time
}

// WithClock sets the time source the windows are measured with. A nil clock is ignored.
func WithClock(now func() time.Time) Option {
	return func(s *settings) {
		if now != nil {
			s.now = now
		}
	}
}

// New creates a Limiter that keeps its counters in process memory.
func New(opts ...Option) (Limiter, error) {
	s := settings{
		now: time.Now,
	}
	for _, opt := range opts {
		opt(&s)
	}
	return newMemoryLimiter(s.now), nil
}

// AddressKey returns the part of a client address that a limit per address counts, an IPv4 address as it is
// and an IPv6 address as its /64 network, since a single connection usually owns a whole /64
// and could otherwise spread its attempts over countless addresses. A value that is no address is returned unchanged.
func AddressKey(address string) string {
	addr, err := netip.ParseAddr(address)
	if err != nil {
		return address
	}
	addr = addr.Unmap()
	if addr.Is4() {
		return addr.String()
	}
	return netip.PrefixFrom(addr, ipv6NetworkBits).Masked().String()
}

// MailboxKey returns the part of an email address that a limit per mailbox counts, in lowercase and without
// a subaddress after a plus sign, since every such variant of an address reaches the same mailbox.
// A value without an at sign is returned in lowercase.
func MailboxKey(email string) string {
	email = strings.ToLower(strings.TrimSpace(email))
	at := strings.LastIndex(email, "@")
	if at < 0 {
		return email
	}
	local, _, _ := strings.Cut(email[:at], "+")
	return local + email[at:]
}
