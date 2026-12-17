package scheduler

import (
	"fmt"
	"time"
)

// Schedule says when a task runs.
type Schedule interface {
	// Next returns the first tick after the time.
	Next(after time.Time) time.Time
	// String describes the schedule. A changed description makes a stored next tick count as outdated.
	String() string
}

// every runs a task at the multiples of an interval.
type every struct {
	interval time.Duration
}

// Every returns the schedule that ticks at the multiples of the interval on the clock in UTC,
// so every process ticks at the same moments.
func Every(interval time.Duration) Schedule {
	return every{
		interval: interval,
	}
}

// Next returns the next multiple of the interval after the time.
func (e every) Next(after time.Time) time.Time {
	return after.Truncate(e.interval).Add(e.interval)
}

// String describes the interval.
func (e every) String() string {
	return "every " + e.interval.String()
}

// wallClock runs a task at a time of day, on every day or on one day of the week.
type wallClock struct {
	weekly bool
	day    time.Weekday
	hour   int
	minute int
	loc    *time.Location
}

// Daily returns the schedule that ticks every day at the time in the zone.
// A time the switch to daylight saving time skips ticks at the first valid time after it.
func Daily(hour, minute int, loc *time.Location) Schedule {
	return wallClock{
		hour:   hour,
		minute: minute,
		loc:    loc,
	}
}

// Weekly returns the schedule that ticks every week on the day at the time in the zone, like Daily.
func Weekly(day time.Weekday, hour, minute int, loc *time.Location) Schedule {
	return wallClock{
		weekly: true,
		day:    day,
		hour:   hour,
		minute: minute,
		loc:    loc,
	}
}

// Next returns the next time of day after the time, on the day of the week for a weekly schedule.
func (w wallClock) Next(after time.Time) time.Time {
	local := after.In(w.loc)
	// time.Date moves a skipped time of day to the first valid time after it,
	// and a week holds every day of the week once, so eight days always reach the next tick.
	for offset := range 8 {
		candidate := time.Date(local.Year(), local.Month(), local.Day()+offset, w.hour, w.minute, 0, 0, w.loc)
		if !candidate.After(after) {
			continue
		}
		if w.weekly && candidate.Weekday() != w.day {
			continue
		}
		return candidate
	}
	return time.Time{}
}

// String describes the time of day, the day of the week, and the zone.
func (w wallClock) String() string {
	if w.weekly {
		return fmt.Sprintf("weekly %s %02d:%02d %s", w.day, w.hour, w.minute, w.loc)
	}
	return fmt.Sprintf("daily %02d:%02d %s", w.hour, w.minute, w.loc)
}
