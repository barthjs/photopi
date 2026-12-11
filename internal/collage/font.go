package collage

import (
	"bytes"
	"fmt"

	"golang.org/x/image/font"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"

	"github.com/barthjs/photopi/internal/fontinfo"
)

// Font is a TrueType or OpenType font for the texts of a page, with its names and its vertical extent.
// Its methods share one buffer, so a Font must not be used by several goroutines at once.
type Font struct {
	fontinfo.Info

	font     *sfnt.Font
	buffer   sfnt.Buffer
	advances map[rune]float64
}

// ParseFont reads a font file with its names and its vertical extent.
func ParseFont(data []byte) (*Font, error) {
	parsed, err := fontinfo.Parse(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("collage: %w", err)
	}

	f := &Font{
		font:     parsed,
		advances: map[rune]float64{},
	}
	f.Info, err = fontinfo.Of(parsed, &f.buffer)
	if err != nil {
		return nil, err
	}
	return f, nil
}

// Measure returns the width of text at a font size of 1 as the sum of the advances of its characters.
// Kerning and ligatures are left out, since a browser preview can measure only single characters alike.
func (f *Font) Measure(text string) float64 {
	width := 0.0
	for _, r := range text {
		advance, ok := f.advances[r]
		if !ok {
			advance = f.advance(r)
			f.advances[r] = advance
		}
		width += advance
	}
	return width
}

// advance returns the advance width of one character at a font size of 1, 0 for one the font cannot draw.
func (f *Font) advance(r rune) float64 {
	unitsPerEm := fixed.Int26_6(f.font.UnitsPerEm())
	index, err := f.font.GlyphIndex(&f.buffer, r)
	if err != nil {
		return 0
	}
	advance, err := f.font.GlyphAdvance(&f.buffer, index, unitsPerEm, font.HintingNone)
	if err != nil {
		return 0
	}
	return float64(advance) / float64(unitsPerEm)
}
