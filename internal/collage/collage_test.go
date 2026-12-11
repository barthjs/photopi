package collage

import (
	"context"
	"image"
	"image/color"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/barthjs/photopi/internal/textlayout"
)

// oneInch is a square page of one inch, 300 pixels wide at the resolution of the tests.
var oneInch = Options{
	WidthMM:  25.4,
	HeightMM: 25.4,
	DPI:      300,
}

// twoByOne is a page of 2 x 1 inch, 600 x 300 pixels at the resolution of the tests.
var twoByOne = Options{
	WidthMM:  50.8,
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

		r := newTestRenderer(t, twoByOne)

		img, err := r.Render(t.Context(), []Element{
			{
				Rect: Rect{
					W: 0.5,
					H: 1,
				},
				Photo: testJPEG(t, 40, 40, color.RGBA{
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

		img, err := r.Render(t.Context(), []Element{
			{
				Rect:  fullPage,
				Photo: testJPEGOf(t, photo),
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

		img, err := r.Render(t.Context(), []Element{
			{
				Rect:  fullPage,
				Photo: withOrientation(t, testJPEGOf(t, photo), 6),
			},
		})

		require.NoError(t, err)
		assert.Greater(t, pixel(img, 150, 40).R, uint8(200), "the left edge of the stored photo is on top")
		assert.Greater(t, pixel(img, 150, 260).B, uint8(200), "the right edge of the stored photo is at the bottom")
	})

	t.Run("draws a text on its background in its box", func(t *testing.T) {
		t.Parallel()

		r := newTestRenderer(t, twoByOne)

		img, err := r.Render(t.Context(), []Element{
			{
				Rect: Rect{
					X: 0.25,
					Y: 0.25,
					W: 0.5,
					H: 0.5,
				},
				Text: testText(t, "Summer Party 1/1"),
			},
		})

		require.NoError(t, err)
		assert.Less(t, darkest(img, image.Rect(150, 75, 450, 225)), uint8(100), "the text is drawn in its box")
		background := pixel(img, 155, 80)
		assert.Greater(t, background.B, uint8(200), "the background fills the box")
		assert.Less(t, background.R, uint8(100), "the background fills the box")
		assert.Greater(t, pixel(img, 590, 290).R, uint8(240), "the rest of the page stays white")
	})

	t.Run("clips a text that does not fit its box", func(t *testing.T) {
		t.Parallel()

		r := newTestRenderer(t, twoByOne)
		text := testText(t, "WWWWWWWWWWWWWWWWWWWW")
		text.Background = nil
		text.SizePt = 40
		text.AlignY = textlayout.AlignTop

		img, err := r.Render(t.Context(), []Element{
			{
				Rect: Rect{
					X: 0.4,
					Y: 0.4,
					W: 0.2,
					H: 0.2,
				},
				Text: text,
			},
		})

		require.NoError(t, err)
		assert.Less(t, darkest(img, image.Rect(240, 120, 360, 180)), uint8(100), "the text fills its box")
		assert.Greater(t, darkest(img, image.Rect(0, 200, 600, 300)), uint8(200), "nothing is drawn below the box")
	})

	t.Run("turns a text around the center of its box", func(t *testing.T) {
		t.Parallel()

		r := newTestRenderer(t, twoByOne)
		text := testText(t, "")
		text.Background.Color = "#000000"

		img, err := r.Render(t.Context(), []Element{
			{
				Rect: Rect{
					X: 0.25,
					Y: 0.45,
					W: 0.5,
					H: 0.1,
				},
				RotationDeg: 90,
				Text:        text,
			},
		})

		require.NoError(t, err)
		assert.Less(t, darkest(img, image.Rect(295, 20, 305, 40)), uint8(100), "the turned box reaches up")
		assert.Greater(t, darkest(img, image.Rect(160, 140, 200, 160)), uint8(200), "the turned box leaves its former ends")
	})

	t.Run("draws an image with its opacity", func(t *testing.T) {
		t.Parallel()

		r := newTestRenderer(t, twoByOne)

		img, err := r.Render(t.Context(), []Element{
			{
				Rect: Rect{
					X: 0.5,
					W: 0.5,
					H: 1,
				},
				Image: &Image{
					Source:  solidImage(10, 10, color.Black),
					Fit:     ImageCover,
					Opacity: 0.5,
				},
			},
		})

		require.NoError(t, err)
		assert.InDelta(t, 128, int(pixel(img, 450, 150).R), 20, "half opaque black over white is gray")
		assert.Greater(t, pixel(img, 150, 150).R, uint8(240), "the left half stays white")
	})

	t.Run("shows a whole image in its box", func(t *testing.T) {
		t.Parallel()

		r := newTestRenderer(t, twoByOne)

		img, err := r.Render(t.Context(), []Element{
			{
				Rect: fullPage,
				Image: &Image{
					Source:  solidImage(10, 10, color.Black),
					Fit:     ImageContain,
					Opacity: 1,
				},
			},
		})

		require.NoError(t, err)
		assert.Less(t, pixel(img, 300, 150).R, uint8(30), "the square image fills the middle")
		assert.Greater(t, pixel(img, 50, 150).R, uint8(240), "the sides of the wide page stay white")
	})

	t.Run("rejects a text of an invalid color", func(t *testing.T) {
		t.Parallel()

		r := newTestRenderer(t, oneInch)
		text := testText(t, "Summer Party")
		text.Color = "not a color"

		_, err := r.Render(t.Context(), []Element{
			{
				Rect: fullPage,
				Text: text,
			},
		})

		assert.ErrorContains(t, err, "invalid color")
	})

	t.Run("rejects a photo that is not a JPEG", func(t *testing.T) {
		t.Parallel()

		r := newTestRenderer(t, oneInch)

		_, err := r.Render(t.Context(), []Element{
			{
				Rect:  fullPage,
				Photo: []byte("not a jpeg"),
			},
		})

		assert.ErrorContains(t, err, "element 0")
	})

	t.Run("stops once ctx ended", func(t *testing.T) {
		t.Parallel()

		r := newTestRenderer(t, oneInch)
		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		_, err := r.Render(ctx, []Element{
			{
				Rect:  fullPage,
				Photo: testJPEG(t, 4, 4, color.White),
			},
		})

		assert.ErrorIs(t, err, context.Canceled)
	})
}

// newTestRenderer creates a Renderer.
func newTestRenderer(t *testing.T, options Options) *Renderer {
	t.Helper()

	r, err := New(options)
	require.NoError(t, err)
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
