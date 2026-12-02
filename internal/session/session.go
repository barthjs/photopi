// Package session configures the HTTP session manager, which keeps the sessions in memory.
package session

import (
	"context"
	"net/http"
	"time"

	"github.com/alexedwards/scs/v2"
)

// DefaultLifetime is how long a session lasts at most when New gets no WithLifetime.
const DefaultLifetime = 168 * time.Hour

// hostCookiePrefix is the prefix of a secure session cookie.
const hostCookiePrefix = "__Host-"

// Prunable is implemented by the drivers whose expired entries a periodic job has to remove.
type Prunable interface {
	// ClearExpired removes all entries that have expired.
	ClearExpired(ctx context.Context) error
}

// Options holds the settings of a session manager.
type Options struct {
	CookieName string
	// SecureCookie sends the cookie over HTTPS only and adds the prefix __Host- to its name.
	SecureCookie bool
}

// Option configures the session manager that New creates.
type Option func(*settings)

// settings holds the values that the Option values set.
type settings struct {
	lifetime   time.Duration
	rememberMe bool
}

// WithLifetime sets the absolute lifetime of a session: it ends this long after it was created,
// however active the user is. A non-positive duration is ignored.
func WithLifetime(lifetime time.Duration) Option {
	return func(s *settings) {
		if lifetime > 0 {
			s.lifetime = lifetime
		}
	}
}

// WithRememberMe makes the session cookie end with the browser session unless the login asks to be remembered,
// see Remember. Without it, every session cookie lasts for the whole lifetime.
func WithRememberMe() Option {
	return func(s *settings) {
		s.rememberMe = true
	}
}

// New creates a session manager that keeps the sessions in memory.
func New(options Options, opts ...Option) (*scs.SessionManager, error) {
	s := settings{
		lifetime: DefaultLifetime,
	}
	for _, opt := range opts {
		opt(&s)
	}

	sm := scs.New()
	sm.Lifetime = s.lifetime
	sm.HashTokenInStore = true
	sm.Cookie.HttpOnly = true
	sm.Cookie.Persist = !s.rememberMe
	// Lax (not Strict) so the session cookie is sent on top-level navigations from other sites into the app,
	// such as a redirect back from a login provider. Lax still withholds the cookie from cross-site POST, PUT, and DELETE requests,
	// which keeps the session safe from CSRF.
	sm.Cookie.SameSite = http.SameSiteLaxMode
	sm.Cookie.Secure = options.SecureCookie
	sm.Cookie.Name = options.CookieName
	if options.SecureCookie {
		sm.Cookie.Name = hostCookiePrefix + options.CookieName
	}

	sm.Store = newMemoryStore()

	return sm, nil
}

// Remember decides at login whether the cookie outlives the browser session, on a manager built with WithRememberMe
// and after the session token was renewed.
func Remember(ctx context.Context, sm *scs.SessionManager, remember bool) {
	sm.RememberMe(ctx, remember)
}
