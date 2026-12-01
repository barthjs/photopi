package collage

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"strconv"
	"strings"

	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/f64"
	"golang.org/x/image/math/fixed"
)

// captionRenderer draws a caption onto the canvas of a page.
// One instance serves every page of a Renderer, since parsing the font is the expensive part.
type captionRenderer struct {
	caption Caption
	drawer  *font.Drawer
	face    font.Face
}

// newCaptionRenderer parses the font of the caption at the resolution of the pages.
// Close must be called once the pages are rendered.
func newCaptionRenderer(caption Caption, dpi int) (*captionRenderer, error) {
	textColor, err := parseHexColor(caption.Color)
	if err != nil {
		textColor = color.Black
	}

	parsed, err := opentype.Parse(goregular.TTF)
	if err != nil {
		return nil, fmt.Errorf("collage: parsing the caption font: %w", err)
	}

	face, err := opentype.NewFace(parsed, &opentype.FaceOptions{
		Size:    caption.SizePt,
		DPI:     float64(dpi),
		Hinting: font.HintingFull,
	})
	if err != nil {
		return nil, fmt.Errorf("collage: creating the caption font face: %w", err)
	}

	return &captionRenderer{
		caption: caption,
		drawer: &font.Drawer{
			Src:  image.NewUniform(textColor),
			Face: face,
		},
		face: face,
	}, nil
}

// Close releases the font face's resources.
func (c *captionRenderer) Close() {
	_ = c.face.Close()
}

// draw renders the caption on a translucent box, so it stays legible on any photo,
// rotated around its center. font.Drawer only draws horizontal text,
// so the caption is rendered into a sprite first and then rotated onto canvas.
func (c *captionRenderer) draw(canvas *image.RGBA) {
	text := c.caption.Text
	if text == "" {
		return
	}

	textWidth := c.drawer.MeasureString(text).Round()
	metrics := c.face.Metrics()
	ascent, descent := metrics.Ascent.Round(), metrics.Descent.Round()

	const boxPaddingPx = 6
	spriteW := textWidth + 2*boxPaddingPx
	spriteH := ascent + descent + 2*boxPaddingPx
	if spriteW <= 0 || spriteH <= 0 {
		return
	}

	sprite := image.NewRGBA(image.Rect(0, 0, spriteW, spriteH))
	draw.Draw(sprite, sprite.Bounds(), image.NewUniform(color.NRGBA{
		R: 255,
		G: 255,
		B: 255,
		A: 190,
	}), image.Point{}, draw.Src)
	c.drawer.Dst = sprite
	c.drawer.Dot = fixed.Point26_6{
		X: fixed.I(boxPaddingPx),
		Y: fixed.I(boxPaddingPx + ascent),
	}
	c.drawer.DrawString(text)

	bounds := canvas.Bounds()
	centerX := c.caption.X * float64(bounds.Dx())
	centerY := c.caption.Y * float64(bounds.Dy())
	spriteCenterX := float64(spriteW) / 2
	spriteCenterY := float64(spriteH) / 2

	angle := c.caption.RotationDeg * math.Pi / 180
	cosA, sinA := math.Cos(angle), math.Sin(angle)

	// Rotate the sprite about its own center, then translate that center to (centerX, centerY),
	// expressed directly as the Aff3 matrix Transform expects:
	// src-space (sx,sy) maps to dst-space (m[0]*sx+m[1]*sy+m[2], m[3]*sx+m[4]*sy+m[5]).
	m := f64.Aff3{
		cosA, -sinA, centerX - spriteCenterX*cosA + spriteCenterY*sinA,
		sinA, cosA, centerY - spriteCenterX*sinA - spriteCenterY*cosA,
	}
	xdraw.CatmullRom.Transform(canvas, m, sprite, sprite.Bounds(), xdraw.Over, nil)
}

// parseHexColor parses a "#rrggbb" string into an opaque color.
// It returns black with an error on failure, so an invalid color never breaks rendering.
func parseHexColor(hex string) (color.Color, error) {
	hex = strings.TrimPrefix(hex, "#")
	if len(hex) != 6 {
		return color.Black, fmt.Errorf("collage: invalid color %q", hex)
	}

	value, err := strconv.ParseUint(hex, 16, 32)
	if err != nil {
		return color.Black, fmt.Errorf("collage: invalid color %q: %w", hex, err)
	}

	return color.RGBA{
		R: uint8(value >> 16),
		G: uint8(value >> 8),
		B: uint8(value),
		A: 255,
	}, nil
}
