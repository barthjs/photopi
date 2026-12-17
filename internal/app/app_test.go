package app_test

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/barthjs/photopi/internal/app"
	"github.com/barthjs/photopi/internal/config"
	"github.com/barthjs/photopi/internal/media"
	"github.com/barthjs/photopi/internal/sdnotify"
)

// stillCamera never touches a device.
type stillCamera struct{}

// StreamPreview writes nothing.
func (stillCamera) StreamPreview(context.Context, io.Writer, string) error { return nil }

// Capture returns the smallest byte sequence framed like a JPEG.
func (stillCamera) Capture(context.Context) ([]byte, error) {
	data := []byte{0xFF, 0xD8, 0xFF, 0xD9}
	return data, nil
}

// noCommands refuses to run programs, so the test can never start a real one.
type noCommands struct{}

// Start refuses to run the program.
func (noCommands) Start(string, ...string) error { return os.ErrPermission }

// Output refuses to run the program.
func (noCommands) Output(context.Context, []string, string, ...string) ([]byte, error) {
	return nil, os.ErrPermission
}

// CombinedOutput refuses to run the program.
func (noCommands) CombinedOutput(context.Context, []string, string, ...string) ([]byte, error) {
	return nil, os.ErrPermission
}

func TestNew(t *testing.T) {
	t.Parallel()

	t.Run("builds the application", func(t *testing.T) {
		t.Parallel()

		cfg := testConfig(t)

		application, err := app.New(t.Context(), zerolog.Nop(), cfg, testDeps(t))

		require.NoError(t, err)
		t.Cleanup(func() { require.NoError(t, application.Close()) })
		assert.Equal(t, http.StatusOK, serve(t, application.Handler(), "/api/ping").Code)
		assert.Equal(t, http.StatusOK, serve(t, application.Handler(), "/healthz").Code)
		assert.Equal(t, http.StatusOK, serve(t, application.Handler(), "/readyz").Code, "the camera is optional")
		layouts, err := os.ReadDir(filepath.Join(cfg.Storage.Path, "layouts"))
		require.NoError(t, err)
		assert.NotEmpty(t, layouts, "the default print layouts are seeded")
	})

	t.Run("uses the given storage", func(t *testing.T) {
		t.Parallel()

		storage, err := media.New(media.Options{
			Driver:    media.DriverLocal,
			LocalPath: t.TempDir(),
		})
		require.NoError(t, err)
		cfg := testConfig(t)
		cfg.Storage = unusableStorage()
		deps := testDeps(t)
		deps.Storage = storage

		application, err := app.New(t.Context(), zerolog.Nop(), cfg, deps)

		require.NoError(t, err, "the storage of the configuration is not built")
		t.Cleanup(func() { _ = application.Close() })
		paths, err := storage.List(t.Context(), "layouts/")
		require.NoError(t, err)
		assert.NotEmpty(t, paths, "the layouts end up in the given storage")
	})

	t.Run("rejects an unusable storage", func(t *testing.T) {
		t.Parallel()

		cfg := testConfig(t)
		cfg.Storage = unusableStorage()

		_, err := app.New(t.Context(), zerolog.Nop(), cfg, testDeps(t))

		require.Error(t, err)
	})

	t.Run("rejects a missing stop function", func(t *testing.T) {
		t.Parallel()

		deps := testDeps(t)
		deps.Stop = nil

		_, err := app.New(t.Context(), zerolog.Nop(), testConfig(t), deps)

		assert.ErrorContains(t, err, "Deps.Stop is required")
	})
}

// serve sends a GET request for path to handler and returns the recorded response.
func serve(t *testing.T, handler http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))
	return recorder
}

// unusableStorage returns storage settings that New cannot build a storage from.
func unusableStorage() config.StorageConfig {
	return config.StorageConfig{
		Driver: media.DriverS3,
		S3: config.S3Config{
			Endpoint:  "not a url",
			Bucket:    "b",
			AccessKey: "a",
			SecretKey: "s",
		},
	}
}

func TestApp_URL(t *testing.T) {
	t.Parallel()

	t.Run("returns nothing without a server", func(t *testing.T) {
		t.Parallel()

		application, err := app.New(t.Context(), zerolog.Nop(), testConfig(t), testDeps(t))
		require.NoError(t, err)
		t.Cleanup(func() { require.NoError(t, application.Close()) })

		assert.Empty(t, application.URL())
	})
}

func TestApp_Run(t *testing.T) {
	t.Parallel()

	t.Run("runs until the context ends", func(t *testing.T) {
		t.Parallel()

		application, err := app.New(t.Context(), zerolog.Nop(), testConfig(t), testDeps(t))
		require.NoError(t, err)
		t.Cleanup(func() { require.NoError(t, application.Close()) })
		ctx, cancel := context.WithCancel(t.Context())
		t.Cleanup(cancel)
		stopped := make(chan error, 1)

		go func() { stopped <- application.Run(ctx) }()

		select {
		case err := <-stopped:
			require.FailNow(t, "Run returned while the context was still running", err)
		case <-time.After(200 * time.Millisecond):
		}
		cancel()
		select {
		case err := <-stopped:
			assert.NoError(t, err)
		case <-time.After(5 * time.Second):
			require.FailNow(t, "Run did not return after the context ended")
		}
	})

	t.Run("tells systemd that it is ready once the server accepts connections", func(t *testing.T) {
		t.Parallel()

		var listenConfig net.ListenConfig
		taken, err := listenConfig.Listen(t.Context(), "tcp", "127.0.0.1:0")
		require.NoError(t, err)
		addr, ok := taken.Addr().(*net.TCPAddr)
		require.True(t, ok)
		require.NoError(t, taken.Close())
		socketPath := filepath.Join(t.TempDir(), "notify")
		socket, err := net.ListenUnixgram("unixgram", &net.UnixAddr{
			Name: socketPath,
			Net:  "unixgram",
		})
		require.NoError(t, err)
		t.Cleanup(func() { _ = socket.Close() })
		cfg := testConfig(t)
		cfg.Server.Host = "127.0.0.1"
		cfg.Server.Port = addr.Port
		deps := testDeps(t)
		deps.NoServer = false
		deps.Notifier = sdnotify.New(zerolog.Nop(), sdnotify.Options{
			Socket: socketPath,
		})
		application, err := app.New(t.Context(), zerolog.Nop(), cfg, deps)
		require.NoError(t, err)
		t.Cleanup(func() { require.NoError(t, application.Close()) })
		ctx, cancel := context.WithCancel(t.Context())
		stopped := make(chan error, 1)

		go func() { stopped <- application.Run(ctx) }()

		require.NoError(t, socket.SetReadDeadline(time.Now().Add(10*time.Second)))
		message := make([]byte, 64)
		n, err := socket.Read(message)
		require.NoError(t, err)
		assert.Equal(t, "READY=1", string(message[:n]))
		conn, err := (&net.Dialer{}).DialContext(t.Context(), "tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(addr.Port)))
		require.NoError(t, err, "the server accepts connections once systemd learns that it is ready")
		_ = conn.Close()
		cancel()
		require.NoError(t, <-stopped)
	})

	t.Run("ends every part once one of them fails", func(t *testing.T) {
		t.Parallel()

		var listenConfig net.ListenConfig
		taken, err := listenConfig.Listen(t.Context(), "tcp", "127.0.0.1:0")
		require.NoError(t, err)
		t.Cleanup(func() { _ = taken.Close() })
		addr, ok := taken.Addr().(*net.TCPAddr)
		require.True(t, ok)
		cfg := testConfig(t)
		cfg.Server.Host = "127.0.0.1"
		cfg.Server.Port = addr.Port
		deps := testDeps(t)
		deps.NoServer = false
		application, err := app.New(t.Context(), zerolog.Nop(), cfg, deps)
		require.NoError(t, err)
		t.Cleanup(func() { require.NoError(t, application.Close()) })

		err = application.Run(t.Context())

		assert.Error(t, err, "the server cannot listen on a port in use")
	})
}

// testDeps returns dependencies that replace the camera and external programs.
func testDeps(t *testing.T) app.Deps {
	t.Helper()

	return app.Deps{
		NoServer:       true,
		Stop:           func() {},
		Version:        "test",
		ConfigFilePath: filepath.Join(t.TempDir(), "config.yaml"),
		Camera:         stillCamera{},
		Commands:       noCommands{},
		PrintRunner:    noCommands{},
	}
}
