// Package collage composes photos, texts, and images onto pages of a physical paper size.
package collage

import (
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"strconv"
	"strings"

	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/math/f64"
)

// mmPerInch converts the paper size to pixels at the resolution of the pages.
const mmPerInch = 25.4

// Rect places an element on the page relative to the page size, each value between 0 and 1.
type Rect struct {
	X float64
	Y float64
	W float64
	H float64
}

// Element is one thing drawn on a page in its box, turned clockwise by RotationDeg around the center of the box.
// Exactly one of Photo, Text, and Image is set, and a photo does not turn.
type Element struct {
	Rect        Rect
	RotationDeg float64
	// Photo is a JPEG, turned upright by its EXIF orientation and cropped from its center to the shape of the box.
	Photo []byte
	Text  *Text
	Image *Image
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

// Render draws the elements on a white page in their order, the last one on top.
func (r *Renderer) Render(ctx context.Context, elements []Element) (*image.RGBA, error) {
	canvas := image.NewRGBA(image.Rect(0, 0, r.widthPx, r.heightPx))
	draw.Draw(canvas, canvas.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)

	for i, element := range elements {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		var err error
		switch {
		case element.Photo != nil:
			err = drawPhoto(canvas, r.boxRect(element.Rect), element.Photo)
		case element.Text != nil:
			err = r.drawText(canvas, element)
		case element.Image != nil:
			err = r.drawImage(canvas, element)
		}
		if err != nil {
			return nil, fmt.Errorf("collage: drawing element %d: %w", i, err)
		}
	}

	return canvas, nil
}

// place draws a sprite of the size of the box of element over canvas, turned by the rotation of element around its center.
func (r *Renderer) place(canvas *image.RGBA, sprite *image.RGBA, element Element) {
	box := r.boxRect(element.Rect)
	if element.RotationDeg == 0 {
		draw.Draw(canvas, box, sprite, image.Point{}, draw.Over)
		return
	}

	centerX := (element.Rect.X + element.Rect.W/2) * float64(r.widthPx)
	centerY := (element.Rect.Y + element.Rect.H/2) * float64(r.heightPx)
	spriteCenterX := float64(sprite.Bounds().Dx()) / 2
	spriteCenterY := float64(sprite.Bounds().Dy()) / 2
	angle := element.RotationDeg * math.Pi / 180
	cosA, sinA := math.Cos(angle), math.Sin(angle)

	// Rotate the sprite about its own center, then translate that center to the center of the box,
	// expressed directly as the Aff3 matrix Transform expects:
	// src-space (sx,sy) maps to dst-space (m[0]*sx+m[1]*sy+m[2], m[3]*sx+m[4]*sy+m[5]).
	m := f64.Aff3{
		cosA, -sinA, centerX - spriteCenterX*cosA + spriteCenterY*sinA,
		sinA, cosA, centerY - spriteCenterX*sinA - spriteCenterY*cosA,
	}
	xdraw.CatmullRom.Transform(canvas, m, sprite, sprite.Bounds(), xdraw.Over, nil)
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

// parseHexColor parses a "#rrggbb" color with an opacity from 0 to 1.
func parseHexColor(hex string, opacity float64) (color.NRGBA, error) {
	digits := strings.TrimPrefix(hex, "#")
	if len(digits) != 6 {
		return color.NRGBA{}, fmt.Errorf("collage: invalid color %q", hex)
	}

	value, err := strconv.ParseUint(digits, 16, 32)
	if err != nil {
		return color.NRGBA{}, fmt.Errorf("collage: invalid color %q: %w", hex, err)
	}

	return color.NRGBA{
		R: uint8(value >> 16),
		G: uint8(value >> 8),
		B: uint8(value),
		A: uint8(math.Round(min(max(opacity, 0), 1) * 255)),
	}, nil
}

// mmToPixels converts millimeters to pixels at a resolution.
func mmToPixels(mm float64, dpi int) int {
	return int(mm / mmPerInch * float64(dpi))
}
