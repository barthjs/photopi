// Package sdnotify reports the state of the process to systemd over the notify protocol of sd_notify.
//
// A unit with Type=notify starts its dependents only after READY=1, and one with WatchdogSec= restarts a process
// that stops sending WATCHDOG=1, so it catches a process that hangs as well as one that crashed.
// Without a socket in NOTIFY_SOCKET every call does nothing.
package sdnotify

import (
	"context"
	"net"
	"strconv"
	"time"

	"github.com/rs/zerolog"
)

// The messages of the notify protocol.
const (
	ready    = "READY=1"
	stopping = "STOPPING=1"
	watchdog = "WATCHDOG=1"
)

// writeTimeout bounds one message, so a stuck socket never blocks the process.
const writeTimeout = time.Second

// Options holds what systemd passes to the process in its environment.
type Options struct {
	// Socket is the path of the notify socket, empty outside systemd. A leading @ names an abstract socket.
	Socket string
	// Watchdog is the time within which systemd expects WATCHDOG=1, zero without a watchdog.
	Watchdog time.Duration
}

// OptionsFromEnv returns the options of the variables NOTIFY_SOCKET, WATCHDOG_USEC, and WATCHDOG_PID.
// A watchdog meant for another process, as WATCHDOG_PID names it, is left out.
func OptionsFromEnv(getenv func(string) string, pid int) Options {
	options := Options{
		Socket: getenv("NOTIFY_SOCKET"),
	}

	usec, err := strconv.ParseInt(getenv("WATCHDOG_USEC"), 10, 64)
	if err != nil || usec <= 0 {
		return options
	}
	if watchdogPID := getenv("WATCHDOG_PID"); watchdogPID != "" && watchdogPID != strconv.Itoa(pid) {
		return options
	}
	options.Watchdog = time.Duration(usec) * time.Microsecond
	return options
}

// Notifier sends the state of the process to systemd.
type Notifier struct {
	logger  zerolog.Logger
	options Options
}

// New creates a Notifier for the options.
func New(logger zerolog.Logger, options Options) *Notifier {
	return &Notifier{
		logger:  logger,
		options: options,
	}
}

// Ready tells systemd that the process started. A message that cannot be sent is logged,
// since the process runs regardless and systemd notices a missing message on its own.
func (n *Notifier) Ready() {
	n.send(ready)
}

// Run sends WATCHDOG=1 at half the watchdog time until ctx is canceled, then STOPPING=1, and returns nil.
// Without a watchdog it only waits for ctx.
func (n *Notifier) Run(ctx context.Context) error {
	if n.options.Watchdog <= 0 {
		<-ctx.Done()
		n.send(stopping)
		return nil
	}

	// Half the watchdog time leaves room for a late tick, as the documentation of sd_notify recommends
	ticker := time.NewTicker(n.options.Watchdog / 2)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			n.send(stopping)
			return nil
		case <-ticker.C:
			n.send(watchdog)
		}
	}
}

// send writes the message to the socket and logs a failure.
func (n *Notifier) send(message string) {
	if n.options.Socket == "" {
		return
	}
	if err := write(n.options.Socket, message); err != nil {
		n.logger.Warn().Err(err).Str("message", message).Msg("failed to notify systemd")
	}
}

// write sends one datagram to the socket at the path, where a leading @ names an abstract socket.
func write(path, message string) error {
	name := path
	if name[0] == '@' {
		name = "\x00" + name[1:]
	}
	conn, err := net.DialUnix("unixgram", nil, &net.UnixAddr{
		Name: name,
		Net:  "unixgram",
	})
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()

	if err := conn.SetWriteDeadline(time.Now().Add(writeTimeout)); err != nil {
		return err
	}
	_, err = conn.Write([]byte(message))
	return err
}
