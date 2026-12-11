package service

import (
	"fmt"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"testing"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/font/gofont/goregular"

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
	fontDir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(fontDir, "GoRegular.ttf"), goregular.TTF, 0o600))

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
			store.NewFontStore(storage, nil, []string{fontDir}),
			store.NewAssetStore(storage),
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

// testFont is the font of the operating system of the print fixture, its default font.
const testFont = "system:GoRegular"

// textElement returns a black text in the default font, centered on a blue background in the box relative to the page.
func textElement(template string, x, y, w, h float64) domain.LayoutElement {
	return domain.LayoutElement{
		ID:   "text",
		Kind: domain.LayoutElementText,
		X:    x,
		Y:    y,
		W:    w,
		H:    h,
		Text: &domain.LayoutText{
			Template:   template,
			Font:       testFont,
			FontSizePt: 10,
			Color:      "#000000",
			AlignX:     domain.LayoutTextAlignCenter,
			AlignY:     domain.LayoutTextAlignMiddle,
			LineHeight: 1.2,
			Background: domain.LayoutBackground{
				Enabled: true,
				Color:   "#0000ff",
				Opacity: 1,
			},
		},
	}
}

// darkest returns the brightest channel of the darkest pixel of img within rect,
// which is low only for black and dark gray, not for a saturated color.
func darkest(img image.Image, rect image.Rectangle) uint8 {
	result := uint8(255)
	for y := rect.Min.Y; y < rect.Max.Y; y++ {
		for x := rect.Min.X; x < rect.Max.X; x++ {
			c := pixel(img, x, y)
			result = min(result, max(c.R, c.G, c.B))
		}
	}
	return result
}

// squareLayout has one page of 1 x 1 inch with a slot that fills it.
func squareLayout() domain.Layout {
	return domain.Layout{
		Name: "square",
		Paper: domain.LayoutPaper{
			WidthMM:  25.4,
			HeightMM: 25.4,
		},
		Pages: []domain.LayoutPage{
			{
				Elements: []domain.LayoutElement{
					slotElement(1, 0, 0, 1, 1),
				},
			},
		},
	}
}
