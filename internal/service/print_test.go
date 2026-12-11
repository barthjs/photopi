package service

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"path"
	"sync"
	"testing"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/barthjs/photopi/internal/apitest"
	"github.com/barthjs/photopi/internal/apperr"
	"github.com/barthjs/photopi/internal/domain"
	"github.com/barthjs/photopi/internal/printer"
)

func TestPrintService_Get(t *testing.T) {
	t.Parallel()

	t.Run("returns not found for an unknown run", func(t *testing.T) {
		t.Parallel()

		f := newPrintFixture(t, PrintOptions{}, twoSlotLayout(1), 0)

		_, found := f.svc.Get(1)

		assert.False(t, found)
	})
}

func TestPrintService_Enabled(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		enabled bool
	}{
		{
			name:    "reports printing as enabled",
			enabled: true,
		},
		{
			name:    "reports printing as disabled",
			enabled: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			svc := NewPrintService(zerolog.Nop(), PrintOptions{
				Enabled: tt.enabled,
			}, nil, nil, nil, nil, nil, nil, nil, nil, nil)

			enabled := svc.Enabled()

			assert.Equal(t, tt.enabled, enabled)
		})
	}
}

func TestPrintService_RenderCollage(t *testing.T) {
	t.Parallel()

	t.Run("places the captures in the slots at print resolution", func(t *testing.T) {
		t.Parallel()

		f := newPrintFixture(t, PrintOptions{}, twoSlotLayout(1), 2)

		paths, err := f.svc.RenderCollage(t.Context(), 1)

		require.NoError(t, err)
		require.Len(t, paths, 1)
		assert.Equal(t, "prints/summer-party", path.Dir(paths[0]), "collages are stored per event")
		assert.Regexp(t, `^x_000001-collage-1_[0-9a-f]{8}\.jpg$`, path.Base(paths[0]))
		img := decodeJPEG(t, readFile(t, f.storage, paths[0]))
		assert.Equal(t, image.Rect(0, 0, 600, 300), img.Bounds(), "2 x 1 inch at 300 dpi")
		left, right := pixel(img, 150, 150), pixel(img, 450, 150)
		assert.Greater(t, left.R, uint8(200), "the first capture fills the left slot")
		assert.Greater(t, right.G, uint8(200), "the second capture fills the right slot")
	})

	t.Run("continues on the next page and leaves missing slots blank", func(t *testing.T) {
		t.Parallel()

		f := newPrintFixture(t, PrintOptions{}, twoSlotLayout(2), 3)

		paths, err := f.svc.RenderCollage(t.Context(), 1)

		require.NoError(t, err)
		require.Len(t, paths, 2)
		assert.Contains(t, paths[1], "-collage-2_")
		second := decodeJPEG(t, readFile(t, f.storage, paths[1]))
		assert.Greater(t, pixel(second, 150, 150).B, uint8(200), "the third capture starts the second page")
		blank := pixel(second, 450, 150)
		assert.Greater(t, blank.R, uint8(240))
		assert.Greater(t, blank.G, uint8(240), "an unused slot stays white")
	})

	t.Run("leaves out pages no capture reaches", func(t *testing.T) {
		t.Parallel()

		f := newPrintFixture(t, PrintOptions{}, twoSlotLayout(3), 2)

		paths, err := f.svc.RenderCollage(t.Context(), 1)

		require.NoError(t, err)
		assert.Len(t, paths, 1)
		assert.Len(t, listFiles(t, f.storage, "prints/"), 1)
	})

	t.Run("fills the slots by their photo index instead of their order", func(t *testing.T) {
		t.Parallel()

		layout := twoSlotLayout(1)
		layout.Pages[0].Elements[0].Slot.PhotoIndex = 2
		layout.Pages[0].Elements[1].Slot.PhotoIndex = 1
		f := newPrintFixture(t, PrintOptions{}, layout, 2)

		paths, err := f.svc.RenderCollage(t.Context(), 1)

		require.NoError(t, err)
		img := decodeJPEG(t, readFile(t, f.storage, paths[0]))
		assert.Greater(t, pixel(img, 150, 150).G, uint8(200), "the second capture fills the left slot")
		assert.Greater(t, pixel(img, 450, 150).R, uint8(200), "the first capture fills the right slot")
	})

	t.Run("draws a text with its placeholders on its background", func(t *testing.T) {
		t.Parallel()

		layout := twoSlotLayout(1)
		layout.Pages[0].Elements = []domain.LayoutElement{
			slotElement(1, 0, 0, 0.05, 0.1),
		}
		layout.Master.Elements = []domain.LayoutElement{
			textElement("{{eventName}} {{page}}/{{pages}}", 0.25, 0.25, 0.5, 0.5),
		}
		f := newPrintFixture(t, PrintOptions{}, layout, 1)

		paths, err := f.svc.RenderCollage(t.Context(), 1)

		require.NoError(t, err)
		img := decodeJPEG(t, readFile(t, f.storage, paths[0]))
		assert.Less(t, darkest(img, image.Rect(150, 75, 450, 225)), uint8(100), "the text is drawn in its box")
		background := pixel(img, 155, 80)
		assert.Greater(t, background.B, uint8(200), "the background fills the box")
		assert.Less(t, background.R, uint8(100), "the background fills the box")
		assert.Greater(t, pixel(img, 590, 290).R, uint8(240), "the rest of the page stays white")
	})

	t.Run("draws a text whose font is missing in the default font", func(t *testing.T) {
		t.Parallel()

		layout := twoSlotLayout(1)
		text := textElement("{{eventName}}", 0.25, 0.25, 0.5, 0.5)
		text.Text.Font = "system:" + apitest.Faker(t).LetterN(8)
		layout.Pages[0].Elements = []domain.LayoutElement{
			slotElement(1, 0, 0, 0.05, 0.1),
			text,
		}
		f := newPrintFixture(t, PrintOptions{}, layout, 1)

		paths, err := f.svc.RenderCollage(t.Context(), 1)

		require.NoError(t, err)
		img := decodeJPEG(t, readFile(t, f.storage, paths[0]))
		assert.Less(t, darkest(img, image.Rect(150, 75, 450, 225)), uint8(100), "the text is drawn in its box")
	})

	t.Run("draws an image of an asset with its opacity", func(t *testing.T) {
		t.Parallel()

		layout := twoSlotLayout(1)
		layout.Pages[0].Elements = []domain.LayoutElement{
			slotElement(1, 0, 0, 0.05, 0.1),
			{
				ID:   "logo",
				Kind: domain.LayoutElementImage,
				X:    0.5,
				Y:    0,
				W:    0.5,
				H:    1,
				Image: &domain.LayoutImage{
					Asset:   "logo.png",
					Fit:     domain.LayoutImageCover,
					Opacity: 0.5,
				},
			},
		}
		f := newPrintFixture(t, PrintOptions{}, layout, 1)
		putFile(t, f.storage, "assets/logo.png", testPNG(t, solidImage(10, 10, color.Black)))

		paths, err := f.svc.RenderCollage(t.Context(), 1)

		require.NoError(t, err)
		img := decodeJPEG(t, readFile(t, f.storage, paths[0]))
		half := pixel(img, 450, 150)
		assert.InDelta(t, 128, int(half.R), 20, "half opaque black over white is gray")
		assert.Greater(t, pixel(img, 150, 150).R, uint8(240), "the left half stays white")
	})

	t.Run("draws the children of a group and the master above the page", func(t *testing.T) {
		t.Parallel()

		layout := twoSlotLayout(1)
		layout.Pages[0].Elements = []domain.LayoutElement{
			{
				ID:   "group",
				Kind: domain.LayoutElementGroup,
				Group: &domain.LayoutGroup{
					Children: []domain.LayoutElement{
						slotElement(1, 0, 0, 1, 1),
					},
				},
			},
		}
		cover := textElement("", 0.5, 0, 0.5, 1)
		layout.Master.Elements = []domain.LayoutElement{
			cover,
		}
		f := newPrintFixture(t, PrintOptions{}, layout, 1)

		paths, err := f.svc.RenderCollage(t.Context(), 1)

		require.NoError(t, err)
		img := decodeJPEG(t, readFile(t, f.storage, paths[0]))
		assert.Greater(t, pixel(img, 150, 150).R, uint8(200), "the slot in the group shows the capture")
		assert.Greater(t, pixel(img, 450, 150).B, uint8(200), "the background of the master text covers the capture")
	})

	t.Run("renders new pages for a changed asset", func(t *testing.T) {
		t.Parallel()

		layout := squareLayout()
		layout.Master.Elements = []domain.LayoutElement{
			{
				ID:   "logo",
				Kind: domain.LayoutElementImage,
				W:    0.5,
				H:    0.5,
				Image: &domain.LayoutImage{
					Asset:   "logo.png",
					Fit:     domain.LayoutImageContain,
					Opacity: 1,
				},
			},
		}
		f := newPrintFixture(t, PrintOptions{}, layout, 1)
		putFile(t, f.storage, "assets/logo.png", testPNG(t, solidImage(10, 10, color.Black)))
		old, err := f.svc.RenderCollage(t.Context(), 1)
		require.NoError(t, err)
		putFile(t, f.storage, "assets/logo.png", testPNG(t, solidImage(10, 20, color.Black)))

		paths, err := f.svc.RenderCollage(t.Context(), 1)

		require.NoError(t, err)
		assert.NotEqual(t, old, paths, "the hash covers the files of the assets")
	})

	t.Run("reuses rendered pages", func(t *testing.T) {
		t.Parallel()

		f := newPrintFixture(t, PrintOptions{}, twoSlotLayout(1), 2)
		first, err := f.svc.RenderCollage(t.Context(), 1)
		require.NoError(t, err)
		putFile(t, f.storage, first[0], []byte("cached"))

		paths, err := f.svc.RenderCollage(t.Context(), 1)

		require.NoError(t, err)
		assert.Equal(t, first, paths)
		assert.Equal(t, []byte("cached"), readFile(t, f.storage, paths[0]), "the cached page is returned unchanged")
	})

	t.Run("renders every page again when one is missing", func(t *testing.T) {
		t.Parallel()

		f := newPrintFixture(t, PrintOptions{}, twoSlotLayout(2), 4)
		paths, err := f.svc.RenderCollage(t.Context(), 1)
		require.NoError(t, err)
		require.NoError(t, f.storage.Delete(t.Context(), paths[1]))
		putFile(t, f.storage, paths[0], []byte("stale"))

		_, err = f.svc.RenderCollage(t.Context(), 1)

		require.NoError(t, err)
		decodeJPEG(t, readFile(t, f.storage, paths[0]))
		decodeJPEG(t, readFile(t, f.storage, paths[1]))
	})

	t.Run("renders new pages for a changed layout and removes the old ones", func(t *testing.T) {
		t.Parallel()

		f := newPrintFixture(t, PrintOptions{}, twoSlotLayout(1), 2)
		old, err := f.svc.RenderCollage(t.Context(), 1)
		require.NoError(t, err)
		changed := twoSlotLayout(1)
		changed.Pages[0].Elements[1].W = 0.4
		err = f.layouts.Save(t.Context(), changed.Name, changed)
		require.NoError(t, err)

		paths, err := f.svc.RenderCollage(t.Context(), 1)

		require.NoError(t, err)
		assert.NotEqual(t, old, paths, "the file name carries the hash of the layout")
		assert.Equal(t, paths, listFiles(t, f.storage, "prints/"), "the collage of the old layout is removed")
	})

	t.Run("keeps the collages of other runs", func(t *testing.T) {
		t.Parallel()

		f := newPrintFixture(t, PrintOptions{}, twoSlotLayout(1), 2)
		other := "prints/summer-party/x_000002-collage-1_00000000.jpg"
		putFile(t, f.storage, other, []byte("other run"))

		_, err := f.svc.RenderCollage(t.Context(), 1)

		require.NoError(t, err)
		assert.Equal(t, []byte("other run"), readFile(t, f.storage, other))
	})

	t.Run("renders once for concurrent callers", func(t *testing.T) {
		t.Parallel()

		f := newPrintFixture(t, PrintOptions{}, twoSlotLayout(2), 4)
		const callers = 4
		results := make([][]string, callers)
		var wg sync.WaitGroup

		for i := range callers {
			wg.Go(func() {
				paths, err := f.svc.RenderCollage(t.Context(), 1)
				assert.NoError(t, err)
				results[i] = paths
			})
		}
		wg.Wait()

		for _, paths := range results {
			assert.Equal(t, results[0], paths)
		}
		assert.Len(t, listFiles(t, f.storage, "prints/"), 2)
	})

	t.Run("rejects a capture that is not a JPEG", func(t *testing.T) {
		t.Parallel()

		f := newPrintFixture(t, PrintOptions{}, twoSlotLayout(1), 0)
		putCapture(t, f.storage, 1, 1, []byte("not a jpeg"))

		_, err := f.svc.RenderCollage(t.Context(), 1)

		assert.ErrorContains(t, err, "decoding")
	})

	t.Run("returns not found for an unknown layout", func(t *testing.T) {
		t.Parallel()

		f := newPrintFixture(t, PrintOptions{
			Layout: "missing",
		}, twoSlotLayout(1), 1)

		_, err := f.svc.RenderCollage(t.Context(), 1)

		assert.ErrorIs(t, err, apperr.ErrNotFound)
	})

	t.Run("returns not found without captures", func(t *testing.T) {
		t.Parallel()

		f := newPrintFixture(t, PrintOptions{}, twoSlotLayout(1), 0)

		_, err := f.svc.RenderCollage(t.Context(), 1)

		assert.ErrorIs(t, err, apperr.ErrNotFound)
	})

	t.Run("rejects a layout without slots", func(t *testing.T) {
		t.Parallel()

		layout := twoSlotLayout(1)
		layout.Pages[0].Elements = nil
		f := newPrintFixture(t, PrintOptions{}, layout, 1)

		_, err := f.svc.RenderCollage(t.Context(), 1)

		assert.ErrorContains(t, err, "no slot to fill")
		assert.Empty(t, listFiles(t, f.storage, "prints/"), "no page is rendered")
	})
}

func TestPrintService_CountPreviewPages(t *testing.T) {
	t.Parallel()

	t.Run("counts the pages the captures reach", func(t *testing.T) {
		t.Parallel()

		f := newPrintFixture(t, PrintOptions{}, twoSlotLayout(3), 3)

		pages, err := f.svc.CountPreviewPages(t.Context(), 1)

		require.NoError(t, err)
		assert.Equal(t, 2, pages, "the third page stays empty and is left out")
	})
}

func TestPrintService_GetPreview(t *testing.T) {
	t.Parallel()

	t.Run("returns a later page", func(t *testing.T) {
		t.Parallel()

		f := newPrintFixture(t, PrintOptions{}, twoSlotLayout(2), 3)

		data, err := f.svc.GetPreview(t.Context(), 1, 2)

		require.NoError(t, err)
		assert.Equal(t, []byte{0xFF, 0xD8}, data[:2], "a JPEG")
	})

	t.Run("returns not found for a page the print does not have", func(t *testing.T) {
		t.Parallel()

		f := newPrintFixture(t, PrintOptions{}, twoSlotLayout(2), 2)

		_, err := f.svc.GetPreview(t.Context(), 1, 2)

		assert.ErrorIs(t, err, apperr.ErrNotFound)
	})
}

func TestPrintService_Begin(t *testing.T) {
	t.Parallel()

	t.Run("marks the run as pending", func(t *testing.T) {
		t.Parallel()

		f := newPrintFixture(t, PrintOptions{}, twoSlotLayout(1), 0)

		started := f.svc.Begin(1)

		assert.True(t, started)
		state, found := f.svc.Get(1)
		require.True(t, found)
		assert.Equal(t, JobPending, state.Status)
	})

	t.Run("starts another run on its own", func(t *testing.T) {
		t.Parallel()

		f := newPrintFixture(t, PrintOptions{}, twoSlotLayout(1), 0)
		require.True(t, f.svc.Begin(1))

		started := f.svc.Begin(2)

		assert.True(t, started, "another run prints on its own")
	})

	t.Run("rejects a second start while the print is in flight", func(t *testing.T) {
		t.Parallel()

		f := newPrintFixture(t, PrintOptions{}, twoSlotLayout(1), 0)
		require.True(t, f.svc.Begin(1))

		started := f.svc.Begin(1)

		assert.False(t, started, "a print in flight is not started twice")
	})
}

func TestPrintService_Print(t *testing.T) {
	t.Parallel()

	queue := apitest.Faker(t).LetterN(8)

	t.Run("submits every page as one PDF job on the paper size and counts the prints", func(t *testing.T) {
		t.Parallel()

		f := newPrintFixture(t, PrintOptions{
			Enabled:       true,
			PrinterName:   queue,
			PaperSize:     "w288h432",
			MediaCapacity: 150,
		}, twoSlotLayout(2), 3)

		err := f.svc.Print(t.Context(), 1)

		require.NoError(t, err)
		jobs := f.printer.Submitted()
		require.Len(t, jobs, 1)
		assert.Equal(t, printer.SubmitOptions{
			PaperSize: "w288h432",
			Fill:      true,
		}, jobs[0].Options)
		assert.True(t, bytes.HasPrefix(jobs[0].Document, []byte("%PDF-1.4")))
		assert.Contains(t, string(jobs[0].Document), "/Count 2", "both pages are in one document")
		assert.Contains(t, string(jobs[0].Document), "/MediaBox [0 0 144.00 72.00]", "2 x 1 inch in points")
		state, found := f.svc.Get(1)
		require.True(t, found)
		assert.Equal(t, JobState{
			Status: JobDone,
		}, state, "the job left the queue")
		printMedia, err := f.printMedia.Get(t.Context())
		require.NoError(t, err)
		assert.Equal(t, 2, printMedia.Printed)
	})

	t.Run("records the job as printing while the queue holds it", func(t *testing.T) {
		t.Parallel()

		f := newPrintFixture(t, PrintOptions{
			Enabled:     true,
			PrinterName: queue,
		}, twoSlotLayout(1), 2)
		ctx, cancel := context.WithCancel(t.Context())
		f.printer.jobs = []string{queue + "-1"}
		f.printer.onQueue = cancelAfterCheck(cancel)

		err := f.svc.Print(ctx, 1)

		require.NoError(t, err, "the job stays in the queue")
		state, _ := f.svc.Get(1)
		assert.Equal(t, JobState{
			Status: JobPrinting,
		}, state)
	})

	t.Run("records the job as waiting and alerts the admin while the queue stops", func(t *testing.T) {
		t.Parallel()

		f := newPrintFixture(t, PrintOptions{
			Enabled:     true,
			PrinterName: queue,
			AdminEmail:  apitest.Faker(t).Email(),
		}, twoSlotLayout(1), 2)
		ctx, cancel := context.WithCancel(t.Context())
		f.printer.jobs = []string{queue + "-1"}
		stops := cancelAfterCheck(cancel)
		f.printer.onQueue = func() {
			f.printer.state = printer.QueueState{
				Status:    printer.QueueStopped,
				Accepting: true,
				Reasons:   []string{"media-empty-error"},
			}
			stops()
		}

		err := f.svc.Print(ctx, 1)

		require.NoError(t, err)
		state, _ := f.svc.Get(1)
		assert.Equal(t, JobState{
			Status: JobWaiting,
		}, state)
		require.Len(t, f.transport.sent(), 1)
		assert.Contains(t, f.transport.sent()[0].Subject, "has stopped")
		assert.Contains(t, f.transport.sent()[0].PlainBody, "media-empty-error")
	})

	t.Run("alerts the admin once when few prints are left on the roll", func(t *testing.T) {
		t.Parallel()

		f := newPrintFixture(t, PrintOptions{
			Enabled:       true,
			PrinterName:   queue,
			MediaCapacity: mediaLowRemaining + 2,
			AdminEmail:    apitest.Faker(t).Email(),
		}, twoSlotLayout(1), 2)
		require.NoError(t, f.svc.Print(t.Context(), 1))
		require.Empty(t, f.transport.sent(), "the roll is not low yet")

		err := f.svc.Print(t.Context(), 1)
		require.NoError(t, f.svc.Print(t.Context(), 1))

		require.NoError(t, err)
		require.Len(t, f.transport.sent(), 1)
		assert.Contains(t, f.transport.sent()[0].Subject, "running low")
		printMedia, err := f.printMedia.Get(t.Context())
		require.NoError(t, err)
		assert.True(t, printMedia.LowAlerted)
	})

	t.Run("rejects printing while it is off", func(t *testing.T) {
		t.Parallel()

		f := newPrintFixture(t, PrintOptions{
			PrinterName: queue,
		}, twoSlotLayout(1), 1)

		err := f.svc.Print(t.Context(), 1)

		assert.ErrorContains(t, err, "not enabled")
		assert.Empty(t, f.printer.Submitted())
	})

	t.Run("rejects printing without a printer", func(t *testing.T) {
		t.Parallel()

		f := newPrintFixture(t, PrintOptions{
			Enabled: true,
		}, twoSlotLayout(1), 1)

		err := f.svc.Print(t.Context(), 1)

		assert.ErrorContains(t, err, "no printer configured")
		assert.Empty(t, f.printer.Submitted())
	})

	t.Run("returns not found without captures", func(t *testing.T) {
		t.Parallel()

		f := newPrintFixture(t, PrintOptions{
			Enabled:     true,
			PrinterName: queue,
		}, twoSlotLayout(1), 0)

		err := f.svc.Print(t.Context(), 1)

		assert.ErrorIs(t, err, apperr.ErrNotFound)
	})

	t.Run("rejects an unavailable queue without printing", func(t *testing.T) {
		t.Parallel()

		f := newPrintFixture(t, PrintOptions{
			Enabled:     true,
			PrinterName: queue,
		}, twoSlotLayout(1), 2)
		f.printer.state.Status = printer.QueueStopped

		err := f.svc.Print(t.Context(), 1)

		assert.ErrorIs(t, err, ErrPrintQueueUnavailable)
		assert.Empty(t, f.printer.Submitted())
		state, found := f.svc.Get(1)
		require.True(t, found)
		assert.Equal(t, JobState{
			Status: JobFailed,
			Reason: JobReasonQueueUnavailable,
		}, state)
	})

	t.Run("reports a failed submission", func(t *testing.T) {
		t.Parallel()

		f := newPrintFixture(t, PrintOptions{
			Enabled:     true,
			PrinterName: queue,
		}, twoSlotLayout(1), 2)
		f.printer.submitErr = errors.New("printer: running lp: exit status 1 (not accepting jobs)")

		err := f.svc.Print(t.Context(), 1)

		assert.ErrorContains(t, err, "not accepting jobs")
		state, _ := f.svc.Get(1)
		assert.Equal(t, JobState{
			Status: JobFailed,
			Reason: JobReasonFailed,
		}, state)
	})
}

// cancelAfterCheck returns a hook for the reads of the queue that calls cancel from the second read on,
// since the first read is the check before the job is submitted.
func cancelAfterCheck(cancel func()) func() {
	reads := 0
	return func() {
		reads++
		if reads > 1 {
			cancel()
		}
	}
}

func TestFilledPages(t *testing.T) {
	t.Parallel()

	t.Run("leaves out pages without slots or captures", func(t *testing.T) {
		t.Parallel()

		layout := twoSlotLayout(3)
		layout.Pages[1].Elements = nil
		layout.Pages[2].Elements[0].Slot.PhotoIndex = 3

		pages := filledPages(layout, 3)

		require.Len(t, pages, 2, "a page without slots is left out")
		assert.Equal(t, 0, pages[0].index)
		assert.Equal(t, 2, pages[1].index, "a page with one slot among the captures is filled")
		assert.Empty(t, filledPages(layout, 0), "no page is filled without captures")
	})
}

func TestPrintService_TestConnection(t *testing.T) {
	t.Parallel()

	queue := apitest.Faker(t).LetterN(8)

	tests := []struct {
		name    string
		printer string
		state   printer.QueueState
		wantOK  bool
		message string
	}{
		{
			name:    "reports an idle printer",
			printer: queue,
			state: printer.QueueState{
				Status:    printer.QueueIdle,
				Accepting: true,
			},
			wantOK:  true,
			message: "is idle",
		},
		{
			name:    "reports a stopped printer",
			printer: queue,
			state: printer.QueueState{
				Status:    printer.QueueStopped,
				Accepting: true,
			},
			message: "is stopped",
		},
		{
			name:    "reports a printer that rejects new jobs",
			printer: queue,
			state: printer.QueueState{
				Status: printer.QueueIdle,
			},
			message: "rejects new jobs",
		},
		{
			name:    "reports an unknown printer",
			printer: queue + "x",
			message: "not found",
		},
		{
			name:    "rejects a missing printer selection",
			message: "no printer selected",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			f := newPrintFixture(t, PrintOptions{
				PrinterName: queue,
			}, twoSlotLayout(1), 0)
			f.printer.state = tt.state

			ok, message := f.svc.TestConnection(t.Context(), tt.printer)

			assert.Equal(t, tt.wantOK, ok)
			assert.Contains(t, message, tt.message)
		})
	}
}

func TestPrintService_CheckQueue(t *testing.T) {
	t.Parallel()

	queue := apitest.Faker(t).LetterN(8)

	t.Run("accepts a ready queue with room for the job", func(t *testing.T) {
		t.Parallel()

		f := newPrintFixture(t, PrintOptions{
			PrinterName: queue,
		}, twoSlotLayout(1), 0)
		f.printer.jobs = make([]string, maxPendingPrintJobs)

		err := f.svc.CheckQueue(t.Context())

		assert.NoError(t, err)
	})

	rejected := []struct {
		name    string
		prepare func(f printFixture)
	}{
		{
			name: "rejects a stopped queue",
			prepare: func(f printFixture) {
				f.printer.state.Status = printer.QueueStopped
			},
		},
		{
			name: "rejects a queue that rejects new jobs",
			prepare: func(f printFixture) {
				f.printer.state.Accepting = false
			},
		},
		{
			name: "rejects a queue with too many waiting jobs",
			prepare: func(f printFixture) {
				f.printer.jobs = make([]string, maxPendingPrintJobs+1)
			},
		},
		{
			name: "rejects a queue the print system cannot report",
			prepare: func(f printFixture) {
				f.printer.stateErr = errors.New("scheduler not running")
			},
		},
	}

	for _, tt := range rejected {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			f := newPrintFixture(t, PrintOptions{
				PrinterName: queue,
			}, twoSlotLayout(1), 0)
			tt.prepare(f)

			err := f.svc.CheckQueue(t.Context())

			assert.ErrorIs(t, err, ErrPrintQueueUnavailable)
		})
	}
}

func TestPrintService_Resume(t *testing.T) {
	t.Parallel()

	t.Run("returns not found for an unknown queue", func(t *testing.T) {
		t.Parallel()

		f := newPrintFixture(t, PrintOptions{
			PrinterName: apitest.Faker(t).LetterN(8),
		}, twoSlotLayout(1), 0)

		err := f.svc.Resume(t.Context(), "unknown")

		assert.ErrorIs(t, err, apperr.ErrNotFound)
	})
}
