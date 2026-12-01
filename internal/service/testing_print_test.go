package service

import (
	"fmt"
	"image/color"
	"testing"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/require"

	"github.com/barthjs/photopi/internal/domain"
	"github.com/barthjs/photopi/internal/media"
	"github.com/barthjs/photopi/internal/store"
)

// printFixture is a print service with a fake print system, a stored layout, and a run with captures.
type printFixture struct {
	svc        *PrintService
	storage    media.Storage
	layouts    *store.LayoutStore
	printMedia *store.PrintMediaStore
	printer    *fakePrinter
	transport  *fakeTransport
}

// fixtureEventName is the event of the print fixture, its collages are stored below its slug.
const fixtureEventName = "Summer Party"

// newPrintFixture builds a print service with the layout stored and a run with the given number of colored captures.
func newPrintFixture(t *testing.T, cfg PrintOptions, layout domain.Layout, captures int) printFixture {
	t.Helper()

	storage := newTestStorage(t)
	fakePrint := newFakePrinter(cfg.PrinterName)
	transport := &fakeTransport{}
	layouts := store.NewLayoutStore(storage)
	printMedia := store.NewPrintMediaStore(storage)
	require.NoError(t, layouts.Save(t.Context(), layout.Name, layout))

	colors := []color.Color{
		color.RGBA{
			R: 255,
			A: 255,
		},
		color.RGBA{
			G: 255,
			A: 255,
		},
		color.RGBA{
			B: 255,
			A: 255,
		},
	}
	for i := range captures {
		putCapture(t, storage, 1, i+1, testJPEG(t, 40, 40, colors[i%len(colors)]))
	}

	if cfg.Layout == "" {
		cfg.Layout = layout.Name
	}
	cfg.EventName = fixtureEventName
	cfg.FilePrefix = "x"
	cfg.AppName = "PhotoPi"
	cfg.Language = "en"
	runs, captureStore := newTestStores(storage)
	return printFixture{
		svc: NewPrintService(
			zerolog.Nop(),
			cfg,
			fakePrint,
			newTestMailer(t, transport),
			runs,
			captureStore,
			store.NewCollageStore(storage),
			layouts,
			printMedia,
		),
		storage:    storage,
		layouts:    layouts,
		printMedia: printMedia,
		printer:    fakePrint,
		transport:  transport,
	}
}

// putCapture stores data as a capture of run in the folder of the fixture event.
func putCapture(t *testing.T, storage media.Storage, run, index int, data []byte) {
	t.Helper()

	putFile(t, storage, fmt.Sprintf("captures/summer-party/x_%06d-%02d_20261014-120000.jpg", run, index), data)
}
