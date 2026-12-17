package sdnotify_test

import (
	"bytes"
	"context"
	"net"
	"path/filepath"
	"runtime"
	"strconv"
	"testing"
	"time"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/barthjs/photopi/internal/sdnotify"
)

func TestOptionsFromEnv(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		env  map[string]string
		want sdnotify.Options
	}{
		{
			name: "reads the socket and the watchdog",
			env: map[string]string{
				"NOTIFY_SOCKET": "/run/systemd/notify",
				"WATCHDOG_USEC": "30000000",
				"WATCHDOG_PID":  "42",
			},
			want: sdnotify.Options{
				Socket:   "/run/systemd/notify",
				Watchdog: 30 * time.Second,
			},
		},
		{
			name: "reads nothing outside systemd",
			env:  map[string]string{},
			want: sdnotify.Options{},
		},
		{
			name: "leaves out the watchdog of another process",
			env: map[string]string{
				"NOTIFY_SOCKET": "/run/systemd/notify",
				"WATCHDOG_USEC": "30000000",
				"WATCHDOG_PID":  "7",
			},
			want: sdnotify.Options{
				Socket: "/run/systemd/notify",
			},
		},
		{
			name: "leaves out a watchdog that is no number",
			env: map[string]string{
				"WATCHDOG_USEC": "soon",
			},
			want: sdnotify.Options{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := sdnotify.OptionsFromEnv(func(key string) string { return tt.env[key] }, 42)

			assert.Equal(t, tt.want, got)
		})
	}
}

func TestNotifier_Ready(t *testing.T) {
	t.Parallel()

	t.Run("tells systemd that the process started", func(t *testing.T) {
		t.Parallel()

		socket := listen(t, filepath.Join(t.TempDir(), "notify"))

		sdnotify.New(zerolog.Nop(), sdnotify.Options{
			Socket: socket.path,
		}).Ready()

		assert.Equal(t, "READY=1", socket.next(t))
	})

	t.Run("sends to an abstract socket", func(t *testing.T) {
		t.Parallel()
		if runtime.GOOS != "linux" {
			t.Skip("abstract sockets exist only on Linux")
		}

		socket := listen(t, "@sdnotify-test-"+strconv.FormatInt(time.Now().UnixNano(), 10))

		sdnotify.New(zerolog.Nop(), sdnotify.Options{
			Socket: socket.path,
		}).Ready()

		assert.Equal(t, "READY=1", socket.next(t))
	})

	t.Run("does nothing without a socket", func(t *testing.T) {
		t.Parallel()

		sdnotify.New(zerolog.Nop(), sdnotify.Options{}).Ready()
	})

	t.Run("logs a message it cannot send", func(t *testing.T) {
		t.Parallel()

		var logs bytes.Buffer

		sdnotify.New(zerolog.New(&logs), sdnotify.Options{
			Socket: filepath.Join(t.TempDir(), "missing"),
		}).Ready()

		assert.Contains(t, logs.String(), "failed to notify systemd")
	})
}

func TestNotifier_Run(t *testing.T) {
	t.Parallel()

	t.Run("feeds the watchdog until the context ends", func(t *testing.T) {
		t.Parallel()

		socket := listen(t, filepath.Join(t.TempDir(), "notify"))
		notifier := sdnotify.New(zerolog.Nop(), sdnotify.Options{
			Socket:   socket.path,
			Watchdog: 20 * time.Millisecond,
		})
		ctx, cancel := context.WithCancel(t.Context())
		stopped := make(chan error, 1)

		go func() { stopped <- notifier.Run(ctx) }()

		assert.Equal(t, "WATCHDOG=1", socket.next(t))
		assert.Equal(t, "WATCHDOG=1", socket.next(t))
		cancel()
		require.NoError(t, <-stopped)
		assert.Equal(t, "STOPPING=1", socket.skipTo(t, "STOPPING=1"))
	})

	t.Run("only reports the stop without a watchdog", func(t *testing.T) {
		t.Parallel()

		socket := listen(t, filepath.Join(t.TempDir(), "notify"))
		notifier := sdnotify.New(zerolog.Nop(), sdnotify.Options{
			Socket: socket.path,
		})
		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		err := notifier.Run(ctx)

		require.NoError(t, err)
		assert.Equal(t, "STOPPING=1", socket.next(t))
	})
}

// notifySocket is a datagram socket that receives the messages like systemd does.
type notifySocket struct {
	path string
	conn *net.UnixConn
}

// listen opens a notify socket at the path until the test ends.
func listen(t *testing.T, path string) notifySocket {
	t.Helper()

	name := path
	if name[0] == '@' {
		name = "\x00" + name[1:]
	}
	conn, err := net.ListenUnixgram("unixgram", &net.UnixAddr{
		Name: name,
		Net:  "unixgram",
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })
	return notifySocket{
		path: path,
		conn: conn,
	}
}

// skipTo returns the message once it arrives, skipping every other one before it.
func (s notifySocket) skipTo(t *testing.T, message string) string {
	t.Helper()

	for {
		if got := s.next(t); got == message {
			return got
		}
	}
}

// next returns the next message, failing the test if none arrives.
func (s notifySocket) next(t *testing.T) string {
	t.Helper()

	require.NoError(t, s.conn.SetReadDeadline(time.Now().Add(5*time.Second)))
	buf := make([]byte, 256)
	n, err := s.conn.Read(buf)
	require.NoError(t, err)
	return string(buf[:n])
}
