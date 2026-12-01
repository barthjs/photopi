// Package collage composes photos and a caption onto pages of a physical paper size.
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

// Photo is a JPEG photo and where it goes on the page.
type Photo struct {
	Rect Rect
	Data []byte
}

// Caption is a line of text on a translucent box, placed by its center relative to the page size.
type Caption struct {
	Text        string
	X           float64
	Y           float64
	RotationDeg float64
	SizePt      float64
	// Color is a "#rrggbb" color, black if it is invalid.
	Color string
}

// Options holds the settings of a Renderer.
type Options struct {
	WidthMM  float64
	HeightMM float64
	DPI      int
	// Caption is drawn on every page, nil for none.
	Caption *Caption
}

// Renderer renders pages of one paper size and caption.
// Close must be called once the pages are rendered.
type Renderer struct {
	widthPx  int
	heightPx int
	caption  *captionRenderer
}

// New creates a Renderer and prepares the font of its caption once for every page.
func New(options Options) (*Renderer, error) {
	widthPx := mmToPixels(options.WidthMM, options.DPI)
	heightPx := mmToPixels(options.HeightMM, options.DPI)
	if widthPx <= 0 || heightPx <= 0 {
		return nil, errors.New("collage: the page has no size")
	}

	r := &Renderer{
		widthPx:  widthPx,
		heightPx: heightPx,
	}
	if options.Caption != nil {
		caption, err := newCaptionRenderer(*options.Caption, options.DPI)
		if err != nil {
			return nil, err
		}
		r.caption = caption
	}

	return r, nil
}

// Close releases the font of the caption.
func (r *Renderer) Close() {
	if r.caption != nil {
		r.caption.Close()
	}
}

// Render composes the photos on a white page in their order and draws the caption over them.
// Each photo is turned upright by its EXIF orientation and cropped from its center to the shape of its place.
func (r *Renderer) Render(ctx context.Context, photos []Photo) (*image.RGBA, error) {
	canvas := image.NewRGBA(image.Rect(0, 0, r.widthPx, r.heightPx))
	draw.Draw(canvas, canvas.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)

	for i, photo := range photos {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		dstRect := image.Rect(
			int(photo.Rect.X*float64(r.widthPx)),
			int(photo.Rect.Y*float64(r.heightPx)),
			int((photo.Rect.X+photo.Rect.W)*float64(r.widthPx)),
			int((photo.Rect.Y+photo.Rect.H)*float64(r.heightPx)),
		)
		if err := drawPhoto(canvas, dstRect, photo.Data); err != nil {
			return nil, fmt.Errorf("collage: drawing photo %d: %w", i, err)
		}
	}

	if r.caption != nil {
		r.caption.draw(canvas)
	}

	return canvas, nil
}

// mmToPixels converts millimeters to pixels at a resolution.
func mmToPixels(mm float64, dpi int) int {
	return int(mm / mmPerInch * float64(dpi))
}
