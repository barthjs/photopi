package collage

import (
	"image"
	"image/draw"
	"math"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"

	"github.com/barthjs/photopi/internal/textlayout"
)

// ptPerInch converts font sizes in points to pixels at the resolution of the pages.
const ptPerInch = 72

// AlignX places the lines of a text horizontally in its box.
type AlignX int

const (
	AlignLeft AlignX = iota
	AlignCenter
	AlignRight
)

// Text is a text broken into lines that fit its box by the rules of textlayout and clipped at its box.
type Text struct {
	Content string
	Font    *Font
	SizePt  float64
	// Fit shrinks the font in steps of FitStepPt down to MinSizePt until the text fits its box.
	Fit        bool
	MinSizePt  float64
	FitStepPt  float64
	Color      string
	AlignX     AlignX
	AlignY     textlayout.AlignY
	LineHeight float64
	// Background fills the box below the text, nil for none.
	Background *Background
}

// Background is a color with an opacity from 0 to 1.
type Background struct {
	Color   string
	Opacity float64
}

// drawText draws the lines of a text on its background into a sprite of its box and places it on canvas.
func (r *Renderer) drawText(canvas *image.RGBA, element Element) error {
	text := element.Text
	box := r.boxRect(element.Rect)
	sprite := image.NewRGBA(image.Rect(0, 0, box.Dx(), box.Dy()))
	if text.Background != nil {
		background, err := parseHexColor(text.Background.Color, text.Background.Opacity)
		if err != nil {
			return err
		}
		draw.Draw(sprite, sprite.Bounds(), image.NewUniform(background), image.Point{}, draw.Src)
	}

	textColor, err := parseHexColor(text.Color, 1)
	if err != nil {
		return err
	}

	ptToPx := float64(r.dpi) / ptPerInch
	boxWidth := element.Rect.W * float64(r.widthPx)
	layout := textlayout.Layout(text.Content, textlayout.Options{
		Width:       boxWidth,
		Height:      element.Rect.H * float64(r.heightPx),
		FontSize:    text.SizePt * ptToPx,
		LineHeight:  text.LineHeight,
		Ascent:      text.Font.Ascent,
		Descent:     text.Font.Descent,
		Fit:         text.Fit,
		MinFontSize: text.MinSizePt * ptToPx,
		FitStep:     text.FitStepPt * ptToPx,
		AlignY:      text.AlignY,
	}, text.Font.Measure)

	face, err := opentype.NewFace(text.Font.font, &opentype.FaceOptions{
		Size:    layout.FontSize,
		DPI:     ptPerInch,
		Hinting: font.HintingNone,
	})
	if err != nil {
		return err
	}
	defer func() { _ = face.Close() }()

	// Every character is placed at the sum of the advances before it, the same widths textlayout measured
	drawer := &font.Drawer{
		Dst:  sprite,
		Src:  image.NewUniform(textColor),
		Face: face,
	}
	for _, line := range layout.Lines {
		x := 0.0
		switch text.AlignX {
		case AlignLeft:
		case AlignCenter:
			x = (boxWidth - line.Width) / 2
		case AlignRight:
			x = boxWidth - line.Width
		}
		for _, character := range line.Text {
			drawer.Dot = fixed.Point26_6{
				X: fixed.Int26_6(math.Round(x * 64)),
				Y: fixed.Int26_6(math.Round(line.Baseline * 64)),
			}
			drawer.DrawString(string(character))
			x += text.Font.Measure(string(character)) * layout.FontSize
		}
	}

	r.place(canvas, sprite, element)
	return nil
}
