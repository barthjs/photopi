package collage

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/image/font/gofont/goregular"

	"github.com/barthjs/photopi/internal/textlayout"
)

// testJPEG encodes an image of one color as JPEG.
func testJPEG(t *testing.T, width, height int, c color.Color) []byte {
	t.Helper()

	return testJPEGOf(t, solidImage(width, height, c))
}

// solidImage returns an image of one color.
func solidImage(width, height int, c color.Color) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	fillRect(img, img.Bounds(), c)
	return img
}

// fillRect fills rect of img with c.
func fillRect(img *image.RGBA, rect image.Rectangle, c color.Color) {
	for y := rect.Min.Y; y < rect.Max.Y; y++ {
		for x := rect.Min.X; x < rect.Max.X; x++ {
			img.Set(x, y, c)
		}
	}
}

// testJPEGOf encodes img as JPEG.
func testJPEGOf(t *testing.T, img image.Image) []byte {
	t.Helper()

	var buf bytes.Buffer
	require.NoError(t, jpeg.Encode(&buf, img, &jpeg.Options{
		Quality: 95,
	}))
	return buf.Bytes()
}

// testText returns a black text of 10 pt in the Go font, centered on a blue background.
func testText(t *testing.T, content string) *Text {
	t.Helper()

	font, err := ParseFont(goregular.TTF)
	require.NoError(t, err)
	return &Text{
		Content:    content,
		Font:       font,
		SizePt:     10,
		MinSizePt:  6,
		FitStepPt:  0.5,
		Color:      "#000000",
		AlignX:     AlignCenter,
		AlignY:     textlayout.AlignMiddle,
		LineHeight: 1.2,
		Background: &Background{
			Color:   "#0000ff",
			Opacity: 1,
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

// pixel returns the color of a pixel with 8 bits per channel.
func pixel(img image.Image, x, y int) color.RGBA {
	r, g, b, a := img.At(x, y).RGBA()
	return color.RGBA{
		R: uint8(r >> 8),
		G: uint8(g >> 8),
		B: uint8(b >> 8),
		A: uint8(a >> 8),
	}
}
