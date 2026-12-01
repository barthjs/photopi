package collage

import (
	"context"
	"image"
	"image/color"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// oneInch is a square page of one inch, 300 pixels wide at the resolution of the tests.
var oneInch = Options{
	WidthMM:  25.4,
	HeightMM: 25.4,
	DPI:      300,
}

// fullPage is a place that covers the whole page.
var fullPage = Rect{
	W: 1,
	H: 1,
}

func TestNew(t *testing.T) {
	t.Parallel()

	t.Run("rejects a page without size", func(t *testing.T) {
		t.Parallel()

		_, err := New(Options{
			DPI: 300,
		})

		assert.ErrorContains(t, err, "no size")
	})
}

func TestRenderer_Render(t *testing.T) {
	t.Parallel()

	t.Run("places the photos at the resolution of the page", func(t *testing.T) {
		t.Parallel()

		r := newTestRenderer(t, Options{
			WidthMM:  50.8,
			HeightMM: 25.4,
			DPI:      300,
		})

		img, err := r.Render(t.Context(), []Photo{
			{
				Rect: Rect{
					W: 0.5,
					H: 1,
				},
				Data: testJPEG(t, 40, 40, color.RGBA{
					R: 255,
					A: 255,
				}),
			},
		})

		require.NoError(t, err)
		assert.Equal(t, image.Rect(0, 0, 600, 300), img.Bounds(), "2 x 1 inch at 300 dpi")
		assert.Greater(t, pixel(img, 150, 150).R, uint8(200), "the photo fills its place")
		blank := pixel(img, 450, 150)
		assert.Greater(t, blank.G, uint8(240), "the rest of the page stays white")
	})

	t.Run("crops a photo from the center to its place", func(t *testing.T) {
		t.Parallel()

		r := newTestRenderer(t, oneInch)
		// A wide photo with blue edges and a green center the size of a square
		photo := solidImage(120, 40, color.RGBA{
			B: 255,
			A: 255,
		})
		fillRect(photo, image.Rect(40, 0, 80, 40), color.RGBA{
			G: 255,
			A: 255,
		})

		img, err := r.Render(t.Context(), []Photo{
			{
				Rect: fullPage,
				Data: testJPEGOf(t, photo),
			},
		})

		require.NoError(t, err)
		for _, x := range []int{30, 150, 270} {
			assert.Greater(t, pixel(img, x, 150).G, uint8(200), "only the center of the photo fills the place at x %d", x)
		}
	})

	t.Run("turns a photo upright by its EXIF orientation", func(t *testing.T) {
		t.Parallel()

		r := newTestRenderer(t, oneInch)
		// Stored with red on the left and blue on the right, shown turned clockwise, so red is on top
		photo := solidImage(40, 40, color.RGBA{
			B: 255,
			A: 255,
		})
		fillRect(photo, image.Rect(0, 0, 20, 40), color.RGBA{
			R: 255,
			A: 255,
		})

		img, err := r.Render(t.Context(), []Photo{
			{
				Rect: fullPage,
				Data: withOrientation(t, testJPEGOf(t, photo), 6),
			},
		})

		require.NoError(t, err)
		assert.Greater(t, pixel(img, 150, 40).R, uint8(200), "the left edge of the stored photo is on top")
		assert.Greater(t, pixel(img, 150, 260).B, uint8(200), "the right edge of the stored photo is at the bottom")
	})

	t.Run("draws the caption in black for an invalid color", func(t *testing.T) {
		t.Parallel()

		options := oneInch
		options.Caption = &Caption{
			Text:   "Summer Party",
			X:      0.5,
			Y:      0.5,
			SizePt: 6,
			Color:  "not a color",
		}
		r := newTestRenderer(t, options)

		img, err := r.Render(t.Context(), nil)

		require.NoError(t, err)
		darkest := pixel(img, 0, 150)
		for x := range 300 {
			if current := pixel(img, x, 150); current.R < darkest.R {
				darkest = current
			}
		}
		assert.Less(t, darkest.R, uint8(100), "the caption falls back to black")
		assert.Less(t, darkest.G, uint8(100), "the caption falls back to black")
		assert.Less(t, darkest.B, uint8(100), "the caption falls back to black")
	})

	t.Run("rejects a photo that is not a JPEG", func(t *testing.T) {
		t.Parallel()

		r := newTestRenderer(t, oneInch)

		_, err := r.Render(t.Context(), []Photo{
			{
				Rect: fullPage,
				Data: []byte("not a jpeg"),
			},
		})

		assert.ErrorContains(t, err, "photo 0")
	})

	t.Run("stops once ctx ended", func(t *testing.T) {
		t.Parallel()

		r := newTestRenderer(t, oneInch)
		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		_, err := r.Render(ctx, []Photo{
			{
				Rect: fullPage,
				Data: testJPEG(t, 4, 4, color.White),
			},
		})

		assert.ErrorIs(t, err, context.Canceled)
	})
}

// newTestRenderer creates a Renderer that is closed with the test.
func newTestRenderer(t *testing.T, options Options) *Renderer {
	t.Helper()

	r, err := New(options)
	require.NoError(t, err)
	t.Cleanup(r.Close)
	return r
}

func TestMMToPixels(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		mm   float64
		dpi  int
		want int
	}{
		{
			name: "converts one inch at print resolution",
			mm:   25.4,
			dpi:  300,
			want: 300,
		},
		{
			name: "converts four inches at screen resolution",
			mm:   101.6,
			dpi:  96,
			want: 384,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			pixels := mmToPixels(tt.mm, tt.dpi)

			assert.Equal(t, tt.want, pixels)
		})
	}
}
