package session_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/alexedwards/scs/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/barthjs/photopi/internal/apitest"
	"github.com/barthjs/photopi/internal/session"
)

const cookieName = "app_session"

func TestWithLifetime(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		lifetime     time.Duration
		wantLifetime time.Duration
	}{
		{
			name:         "sets the lifetime",
			lifetime:     24 * time.Hour,
			wantLifetime: 24 * time.Hour,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			sm, err := session.New(session.Options{
				CookieName: cookieName,
			}, session.WithLifetime(tt.lifetime))

			require.NoError(t, err)
			assert.Equal(t, tt.wantLifetime, sm.Lifetime)
		})
	}
}

func TestWithRememberMe(t *testing.T) {
	t.Parallel()

	t.Run("keeps the cookie of a remembered login", func(t *testing.T) {
		t.Parallel()

		sm, err := session.New(session.Options{
			CookieName: cookieName,
		}, session.WithRememberMe(), session.WithLifetime(48*time.Hour))
		require.NoError(t, err)

		cookie := loginCookie(t, sm, true)

		assert.WithinDuration(t, time.Now().Add(48*time.Hour), cookie.Expires, time.Minute)
	})

	t.Run("ends a login that is not remembered with the browser session", func(t *testing.T) {
		t.Parallel()

		sm, err := session.New(session.Options{
			CookieName: cookieName,
		}, session.WithRememberMe())
		require.NoError(t, err)

		cookie := loginCookie(t, sm, false)

		assert.True(t, cookie.Expires.IsZero(), "no Expires attribute makes it a browser session cookie")
		assert.Zero(t, cookie.MaxAge)
	})
}

// loginCookie logs in on a fresh session with the given remember choice and returns the session cookie.
func loginCookie(t *testing.T, sm *scs.SessionManager, remember bool) *http.Cookie {
	t.Helper()

	handler := sm.LoadAndSave(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.NoError(t, sm.RenewToken(r.Context()))
		sm.Put(r.Context(), "user", "id")
		session.Remember(r.Context(), sm, remember)
	}))

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/login", nil))
	cookies := rec.Result().Cookies()
	require.Len(t, cookies, 1)
	return cookies[0]
}

func TestNew(t *testing.T) {
	t.Parallel()

	t.Run("configures the cookie", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name       string
			secure     bool
			cookieName string
		}{
			{
				name:       "configures the cookie for development",
				secure:     false,
				cookieName: cookieName,
			},
			{
				name:       "configures the cookie for production with the host prefix",
				secure:     true,
				cookieName: "__Host-" + cookieName,
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				sm, err := session.New(session.Options{
					CookieName:   cookieName,
					SecureCookie: tt.secure,
				})

				require.NoError(t, err)
				assert.True(t, sm.HashTokenInStore)
				assert.True(t, sm.Cookie.HttpOnly)
				assert.Equal(t, http.SameSiteLaxMode, sm.Cookie.SameSite)
				assert.Equal(t, tt.secure, sm.Cookie.Secure)
				assert.Equal(t, tt.cookieName, sm.Cookie.Name)
				assert.Equal(t, "/", sm.Cookie.Path)
				assert.Empty(t, sm.Cookie.Domain)
			})
		}
	})

	t.Run("keeps memory sessions between requests", func(t *testing.T) {
		t.Parallel()

		sm, err := session.New(session.Options{
			CookieName: cookieName,
		})

		require.NoError(t, err)
		roundTrip(t, sm)
	})
}

// roundTrip stores a value in the session on one request and reads it back on the next one with the returned cookie,
// so it checks that the store keeps sessions between requests.
func roundTrip(t *testing.T, sm *scs.SessionManager) {
	t.Helper()

	value := apitest.Faker(t).Word()
	mux := http.NewServeMux()
	mux.HandleFunc("/put", func(w http.ResponseWriter, r *http.Request) { sm.Put(r.Context(), "name", value) })
	mux.HandleFunc("/get", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(sm.GetString(r.Context(), "name")))
	})
	handler := sm.LoadAndSave(mux)

	put := httptest.NewRecorder()
	handler.ServeHTTP(put, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/put", nil))
	cookies := put.Result().Cookies()
	require.Len(t, cookies, 1)

	get := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/get", nil)
	get.AddCookie(cookies[0])
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, get)

	assert.Equal(t, value, rec.Body.String())
}
