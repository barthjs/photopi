package scheduler_test

import (
	"testing"
	"time"
	_ "time/tzdata" // the zones of the tests, independent of the zone files of the system

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/barthjs/photopi/internal/scheduler"
)

func TestEvery(t *testing.T) {
	t.Parallel()

	t.Run("ticks at the multiples of the interval on the clock", func(t *testing.T) {
		t.Parallel()

		schedule := scheduler.Every(15 * time.Minute)
		after := time.Date(2030, 5, 4, 10, 7, 30, 0, time.UTC)

		next := schedule.Next(after)
		following := schedule.Next(next)

		assert.Equal(t, time.Date(2030, 5, 4, 10, 15, 0, 0, time.UTC), next)
		assert.Equal(t, time.Date(2030, 5, 4, 10, 30, 0, 0, time.UTC), following, "a tick is not its own next tick")
		assert.Equal(t, "every 15m0s", schedule.String())
	})
}

func TestDaily(t *testing.T) {
	t.Parallel()

	berlin, err := time.LoadLocation("Europe/Berlin")
	require.NoError(t, err)

	tests := []struct {
		name  string
		after time.Time
		want  time.Time
	}{
		{
			name:  "ticks later the same day",
			after: time.Date(2030, 1, 10, 1, 0, 0, 0, berlin),
			want:  time.Date(2030, 1, 10, 2, 30, 0, 0, berlin),
		},
		{
			name:  "ticks the next day once the time passed",
			after: time.Date(2030, 1, 10, 2, 30, 0, 0, berlin),
			want:  time.Date(2030, 1, 11, 2, 30, 0, 0, berlin),
		},
		{
			name:  "ticks at the first valid time after a time the switch to daylight saving time skips",
			after: time.Date(2030, 3, 31, 0, 0, 0, 0, berlin),
			want:  time.Date(2030, 3, 31, 1, 30, 0, 0, time.UTC),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			next := scheduler.Daily(2, 30, berlin).Next(tt.after)

			assert.True(t, tt.want.Equal(next), "want %s, got %s", tt.want, next)
		})
	}

	t.Run("describes the time and the zone", func(t *testing.T) {
		t.Parallel()

		assert.Equal(t, "daily 02:30 Europe/Berlin", scheduler.Daily(2, 30, berlin).String())
	})
}

func TestWeekly(t *testing.T) {
	t.Parallel()

	t.Run("ticks on the day of the week", func(t *testing.T) {
		t.Parallel()

		schedule := scheduler.Weekly(time.Monday, 6, 0, time.UTC)
		wednesday := time.Date(2030, 1, 9, 12, 0, 0, 0, time.UTC)

		next := schedule.Next(wednesday)
		following := schedule.Next(next)

		assert.Equal(t, time.Date(2030, 1, 14, 6, 0, 0, 0, time.UTC), next)
		assert.Equal(t, time.Date(2030, 1, 21, 6, 0, 0, 0, time.UTC), following)
		assert.Equal(t, "weekly Monday 06:00 UTC", schedule.String())
	})
}
