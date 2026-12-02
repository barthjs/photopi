package printer

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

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
