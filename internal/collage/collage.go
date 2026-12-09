// Package collage composes photos onto pages of a physical paper size.
package collage

import (
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
)

// mmPerInch converts the paper size to pixels at the resolution of the pages.
const mmPerInch = 25.4

// Rect places a photo on the page relative to the page size, each value between 0 and 1.
type Rect struct {
	X float64
	Y float64
	W float64
	H float64
}

// Photo is one photo drawn in its box. Data is a JPEG, turned upright by its EXIF orientation
// and cropped from its center to the shape of the box.
type Photo struct {
	Rect Rect
	Data []byte
}

// Options holds the settings of a Renderer.
type Options struct {
	WidthMM  float64
	HeightMM float64
	DPI      int
}

// Renderer renders pages of one paper size.
type Renderer struct {
	widthPx  int
	heightPx int
	dpi      int
}

// New creates a Renderer.
func New(options Options) (*Renderer, error) {
	widthPx := mmToPixels(options.WidthMM, options.DPI)
	heightPx := mmToPixels(options.HeightMM, options.DPI)
	if widthPx <= 0 || heightPx <= 0 {
		return nil, errors.New("collage: the page has no size")
	}

	return &Renderer{
		widthPx:  widthPx,
		heightPx: heightPx,
		dpi:      options.DPI,
	}, nil
}

// Render draws the photos on a white page in their order, the last one on top.
func (r *Renderer) Render(ctx context.Context, photos []Photo) (*image.RGBA, error) {
	canvas := image.NewRGBA(image.Rect(0, 0, r.widthPx, r.heightPx))
	draw.Draw(canvas, canvas.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)

	for i, photo := range photos {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if err := drawPhoto(canvas, r.boxRect(photo.Rect), photo.Data); err != nil {
			return nil, fmt.Errorf("collage: drawing photo %d: %w", i, err)
		}
	}

	return canvas, nil
}

// boxRect returns a box in pixels of the page.
func (r *Renderer) boxRect(rect Rect) image.Rectangle {
	return image.Rect(
		int(rect.X*float64(r.widthPx)),
		int(rect.Y*float64(r.heightPx)),
		int((rect.X+rect.W)*float64(r.widthPx)),
		int((rect.Y+rect.H)*float64(r.heightPx)),
	)
}

// mmToPixels converts millimeters to pixels at a resolution.
func mmToPixels(mm float64, dpi int) int {
	return int(mm / mmPerInch * float64(dpi))
}
