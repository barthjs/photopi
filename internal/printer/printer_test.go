package printer

import (
	"testing"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	t.Parallel()

	t.Run("creates the printer of the driver", func(t *testing.T) {
		t.Parallel()

		runner := &fakeRunner{}

		cups, err := New(zerolog.Nop(), Options{
			Driver: DriverCUPS,
			Runner: runner,
		})
		require.NoError(t, err)
		log, err := New(zerolog.Nop(), Options{
			Driver: DriverLog,
		})
		require.NoError(t, err)

		assert.Equal(t, newCUPSPrinter(runner), cups)
		assert.IsType(t, &logPrinter{}, log)
	})

	t.Run("runs the CUPS commands on the host without a runner", func(t *testing.T) {
		t.Parallel()

		p, err := New(zerolog.Nop(), Options{
			Driver: DriverCUPS,
		})

		require.NoError(t, err)
		assert.Equal(t, newCUPSPrinter(execRunner{}), p)
	})

	t.Run("rejects an unknown driver", func(t *testing.T) {
		t.Parallel()

		_, err := New(zerolog.Nop(), Options{
			Driver: "fax",
		})

		assert.ErrorContains(t, err, "unknown driver")
	})
}

func TestQueueState_Ready(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		state QueueState
		want  bool
	}{
		{
			name: "prints while idle and accepting",
			state: QueueState{
				Status:    QueueIdle,
				Accepting: true,
			},
			want: true,
		},
		{
			name: "prints while printing and accepting",
			state: QueueState{
				Status:    QueuePrinting,
				Accepting: true,
			},
			want: true,
		},
		{
			name: "waits while stopped",
			state: QueueState{
				Status:    QueueStopped,
				Accepting: true,
			},
		},
		{
			name: "waits while holding new jobs",
			state: QueueState{
				Status:    QueueHolding,
				Accepting: true,
			},
		},
		{
			name: "refuses while rejecting jobs",
			state: QueueState{
				Status: QueueIdle,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, tt.state.Ready())
		})
	}
}
