package scheduler

import (
	"context"
	"time"
)

// Task is a unit of periodic work. The Runner owns everything around the work,
// so Run only performs the work of one tick and returns its error for the Runner to log.
type Task struct {
	// Name identifies the task in the logs and in the records of the ticks.
	Name     string
	Schedule Schedule
	// Timeout bounds one run, zero or less uses five minutes.
	Timeout time.Duration
	// Run performs the work of the tick.
	Run func(ctx context.Context, tick time.Time) error
}

// State is the recorded state of a task.
type State struct {
	Name     string
	Schedule string
	NextRun  time.Time
	// LastStartedAt and LastFinishedAt are zero before the first run.
	LastStartedAt  time.Time
	LastFinishedAt time.Time
	// LastError is the error of the last run, empty after a success.
	LastError string
}
