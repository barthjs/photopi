// Package api_test holds the feature tests of the HTTP API. Every test builds the whole application through app.New
// with its own temporary storage and fakes for everything outside the process,
// then drives it over HTTP like the web interface does.
package api_test

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"testing/fstest"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"

	"github.com/barthjs/photopi/internal/api"
	"github.com/barthjs/photopi/internal/apitest"
	"github.com/barthjs/photopi/internal/app"
	"github.com/barthjs/photopi/internal/config"
	"github.com/barthjs/photopi/internal/config/structconf"
	"github.com/barthjs/photopi/internal/media"
	"github.com/barthjs/photopi/internal/service"
	"github.com/barthjs/photopi/internal/share"
)

// eventually bounds how long a test waits for background work.
const (
	eventuallyTimeout = 10 * time.Second
	eventuallyTick    = 10 * time.Millisecond
)

// harnessVersion is the version the application runs as.
const harnessVersion = "v1.0.0"

// harness is a fresh instance of the application for one test, which shares no state with other tests.
type harness struct {
	t          *testing.T
	Faker      *gofakeit.Faker
	Config     config.Config
	Deps       app.Deps
	Storage    media.Storage
	Camera     *fakeCamera
	Mail       *fakeMailTransport
	Commands   *fakeCommands
	ConfigPath string

	// Client is a guest. asAdmin and newClient return clients with their own session.
	Client *apitest.Client

	// latestRelease is the version the fake GitHub API reports as the latest release.
	latestRelease string
	handler       http.Handler
	stopRequested atomic.Bool
}

// option changes the harness before the application is built.
type option func(*harness)

// withConfig changes the configuration before the application is built.
func withConfig(change func(*config.Config)) option {
	return func(h *harness) { change(&h.Config) }
}

// withConfigSources sets where the settings were loaded from, by JSON path.
func withConfigSources(sources map[string]structconf.Source) option {
	return func(h *harness) { h.Deps.ConfigSources = sources }
}

// withLatestRelease sets the version of the latest release the fake GitHub API reports.
func withLatestRelease(version string) option {
	return func(h *harness) { h.latestRelease = version }
}

// withUpdater replaces the updater, which otherwise asks a fake GitHub API and cannot install a release.
func withUpdater(updater service.Updater) option {
	return func(h *harness) { h.Deps.Updater = updater }
}

// accessRoute is one route of an access table with the status and error code each kind of client receives,
// and arrange stores the data a route needs and returns the path and body to send instead.
type accessRoute struct {
	method   string
	path     string
	body     any
	arrange  func(h *harness) (path string, body any)
	statuses map[*clientKind]int
	codes    map[*clientKind]string
}

// clientKind is a kind of client of the access tables with a function that returns a new client of the kind.
type clientKind struct {
	name   string
	client func(h *harness) *apitest.Client
}

// testAccess runs every route in its own harness built with options.
// It sends the request as each kind of client the route lists, in the order of clientKinds,
// and checks the status and the error code each of them receives.
func testAccess(t *testing.T, routes []accessRoute, opts ...option) {
	t.Helper()

	for _, route := range routes {
		t.Run(route.method+" "+route.path, func(t *testing.T) {
			t.Parallel()
			h := newHarness(t, opts...)
			for kind := range route.codes {
				require.Contains(t, route.statuses, kind, "the %s with an error code has a status", kind.name)
			}
			path, body := route.path, route.body
			if route.arrange != nil {
				path, body = route.arrange(h)
			}

			responses := make(map[*clientKind]*apitest.Response, len(route.statuses))
			for _, kind := range clientKinds {
				if _, listed := route.statuses[kind]; listed {
					responses[kind] = kind.client(h).Do(route.method, path, body)
				}
			}

			require.Len(t, responses, len(route.statuses), "every kind of client of the route is in clientKinds")
			for _, kind := range clientKinds {
				status, listed := route.statuses[kind]
				if !listed {
					continue
				}
				response := responses[kind]
				assert.Equal(t, status, response.Status, "status for the %s", kind.name)
				if code := route.codes[kind]; code != "" {
					response.AssertJSONPath("code", code)
				}
			}
		})
	}
}

// clientKinds are the kinds of clients of the access tables in the order testAccess sends their requests.
var clientKinds = []*clientKind{
	clientOtherGuest,
	clientGuest,
	clientAdmin,
}

// clientOtherGuest is a guest with its own session, which reaches no run of the guest of the harness.
var clientOtherGuest = &clientKind{
	name:   "other guest",
	client: (*harness).newClient,
}

// clientGuest is the guest client of the harness, which owns the runs the harness starts.
var clientGuest = &clientKind{
	name:   "guest",
	client: func(h *harness) *apitest.Client { return h.Client },
}

var clientAdmin = &clientKind{
	name:   "admin",
	client: (*harness).asAdmin,
}

// harnessFont is the regular font among the fonts of the operating system of the harness, its default font.
const harnessFont = "system:GoRegular"

// newHarness builds and starts the application. Everything it starts stops when the test ends.
func newHarness(t *testing.T, opts ...option) *harness {
	t.Helper()

	f := apitest.Faker(t)
	dir := t.TempDir()

	cfg, err := config.Defaults()
	require.NoError(t, err)
	cfg.App.Secret = f.Password(true, true, true, false, false, 16)
	cfg.Storage.Path = filepath.Join(dir, "data")

	h := &harness{
		t:          t,
		Faker:      f,
		Config:     cfg,
		Camera:     newFakeCamera(t, f),
		Mail:       &fakeMailTransport{},
		Commands:   newFakeCommands(),
		ConfigPath: filepath.Join(dir, "config.yaml"),

		latestRelease: harnessVersion,
	}
	fontDir := filepath.Join(dir, "fonts")
	require.NoError(t, os.MkdirAll(fontDir, 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(fontDir, "GoRegular.ttf"), goregular.TTF, 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(fontDir, "GoBold.ttf"), gobold.TTF, 0o600))

	h.Deps = app.Deps{
		Version:        harnessVersion,
		BundledFonts:   fstest.MapFS{},
		SystemFontDirs: []string{fontDir},
		ConfigFilePath: h.ConfigPath,
		Stop:           func() { h.stopRequested.Store(true) },
		Camera:         h.Camera,
		MailTransport:  h.Mail,
		Commands:       h.Commands,
		PrintRunner:    h.Commands,
	}

	for _, opt := range opts {
		opt(h)
	}
	if h.Deps.Updater == nil {
		h.Deps.Updater = newFakeUpdater(t, h.latestRelease)
	}
	require.NoError(t, config.Validate(&h.Config))

	h.Storage, err = media.New(media.Options{
		Driver:        media.DriverLocal,
		LocalPath:     h.Config.Storage.Path,
		SignedURLBase: api.MediaPath,
	})
	require.NoError(t, err)
	h.Deps.Storage = h.Storage

	h.Deps.NoServer = true
	application, err := app.New(t.Context(), zerolog.Nop(), h.Config, h.Deps)
	require.NoError(t, err)
	ctx, cancel := context.WithCancel(t.Context())
	stopped := make(chan error, 1)
	go func() { stopped <- application.Run(ctx) }()
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-stopped)
		require.NoError(t, application.Close())
	})

	h.handler = application.Handler()
	h.Client = apitest.NewClient(t, h.handler)
	return h
}

// asAdmin returns a new client with an admin session.
func (h *harness) asAdmin() *apitest.Client {
	h.t.Helper()

	client := h.newClient()
	client.POST("/api/auth/login", api.AuthLoginRequest{
		Password: h.Config.App.Secret,
	}).AssertNoContent()
	return client
}

// newClient returns a client with its own session, like a second browser.
func (h *harness) newClient() *apitest.Client {
	return apitest.NewClient(h.t, h.handler)
}

// assertFieldError checks that a 422 response reports a validation error with the tag on the field.
// Field names can be dotted paths, so the body is decoded instead of read with AssertJSONPath.
func assertFieldError(t *testing.T, response *apitest.Response, field, tag string) {
	t.Helper()

	body := response.AssertUnprocessable().AssertJSONPath("code", "validation_failed").Decode[api.ValidationErrorResponse]()
	require.Contains(t, body.Errors, field, "validation errors in %s", response.Body)
	tags := make([]string, 0, len(body.Errors[field]))
	for _, fieldErr := range body.Errors[field] {
		tags = append(tags, fieldErr.Tag)
	}
	assert.Contains(t, tags, tag, "validation errors of %q", field)
}

// withCloud enables cloud sharing through a fake provider.
func withCloud(provider share.Provider) option {
	return func(h *harness) { h.Deps.CloudProvider = provider }
}

// stopped reports whether the application asked to be stopped.
func (h *harness) stopped() bool {
	return h.stopRequested.Load()
}

// parallelStatuses sends n requests at the same time through send and counts the returned status codes.
func parallelStatuses(n int, send func(i int) int) map[int]int {
	statuses := make(chan int, n)
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() {
			statuses <- send(i)
		})
	}
	wg.Wait()
	close(statuses)

	counts := make(map[int]int)
	for status := range statuses {
		counts[status]++
	}
	return counts
}
