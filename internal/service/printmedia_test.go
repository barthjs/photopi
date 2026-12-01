package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/barthjs/photopi/internal/apitest"
	"github.com/barthjs/photopi/internal/apperr"
	"github.com/barthjs/photopi/internal/printer"
)

func TestPrintService_Status(t *testing.T) {
	t.Parallel()

	queue := apitest.Faker(t).LetterN(8)

	t.Run("returns the state of the queue and the count of the roll", func(t *testing.T) {
		t.Parallel()

		f := newPrintFixture(t, PrintOptions{
			Enabled:       true,
			PrinterName:   queue,
			MediaCapacity: mediaLowRemaining + 1,
		}, twoSlotLayout(1), 2)
		require.NoError(t, f.svc.Print(t.Context(), 1))

		status, err := f.svc.Status(t.Context())

		require.NoError(t, err)
		assert.Equal(t, PrintStatus{
			Available: true,
			Printer:   f.printer.state,
			Media: PrintMediaState{
				Capacity:  mediaLowRemaining + 1,
				Printed:   1,
				Remaining: mediaLowRemaining,
				Low:       true,
			},
		}, status)
	})

	t.Run("reports a queue the print system does not know as unavailable", func(t *testing.T) {
		t.Parallel()

		f := newPrintFixture(t, PrintOptions{
			Enabled:     true,
			PrinterName: queue,
		}, twoSlotLayout(1), 0)
		f.printer.queue = "other"

		status, err := f.svc.Status(t.Context())

		require.NoError(t, err)
		assert.False(t, status.Available)
	})

	t.Run("returns not found while printing is off", func(t *testing.T) {
		t.Parallel()

		f := newPrintFixture(t, PrintOptions{
			PrinterName: queue,
		}, twoSlotLayout(1), 0)

		_, err := f.svc.Status(t.Context())

		assert.ErrorIs(t, err, apperr.ErrNotFound)
	})
}

func TestPrintService_RunMonitor(t *testing.T) {
	t.Parallel()

	queue := apitest.Faker(t).LetterN(8)

	t.Run("alerts the admin once the queue stops", func(t *testing.T) {
		t.Parallel()

		f := newPrintFixture(t, PrintOptions{
			Enabled:     true,
			PrinterName: queue,
			AdminEmail:  apitest.Faker(t).Email(),
		}, twoSlotLayout(1), 0)
		f.printer.state = printer.QueueState{
			Status:  printer.QueueStopped,
			Reasons: []string{"media-empty-error"},
		}
		ctx, cancel := context.WithCancel(t.Context())
		f.transport.onSend = cancel

		f.svc.RunMonitor(ctx)

		require.Len(t, f.transport.sent(), 1)
		assert.Contains(t, f.transport.sent()[0].PlainBody, "media-empty-error")
	})

	t.Run("returns right away while printing is off", func(t *testing.T) {
		t.Parallel()

		f := newPrintFixture(t, PrintOptions{
			PrinterName: queue,
		}, twoSlotLayout(1), 0)
		reads := 0
		f.printer.onQueue = func() { reads++ }

		f.svc.RunMonitor(t.Context())

		assert.Zero(t, reads)
	})
}
