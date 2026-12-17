package app

import (
	"context"
	"time"

	"github.com/barthjs/photopi/internal/scheduler"
)

// prunable is the Prunable interface of the driver packages, whose stores need a periodic job
// to remove their expired entries.
type prunable interface {
	ClearExpired(ctx context.Context) error
}

// memoryTasks returns the cleanups of the stores in the memory of the process.
func memoryTasks(in infra) []scheduler.Task {
	var tasks []scheduler.Task
	add := func(name string, interval time.Duration, store any) {
		if target, ok := store.(prunable); ok {
			tasks = append(tasks, scheduler.Task{
				Name:     name,
				Schedule: scheduler.Every(interval),
				Run:      scheduler.WithoutTick(target.ClearExpired),
			})
		}
	}

	add("ratelimit-cleanup", rateLimitCleanupInterval, in.RateLimiter)
	add("session-cleanup", sessionCleanupInterval, in.Session.Store)
	return tasks
}
