// Package textlayout breaks a text into lines that fit a box and finds the font size at which it fits.
// It measures through a function, so a renderer and a browser preview that measure the same font
// get the same lines. The rules are described on the Layout rules page of the documentation.
package textlayout

import "strings"

// Measure returns the advance width of a string at a font size of 1, in the unit of the box.
// Widths scale linearly with the font size, so one measurement serves every size.
type Measure func(text string) float64

// Options describe the box and the font a text is laid out with. Sizes share one unit.
type Options struct {
	Width  float64
	Height float64
	// FontSize is the size the text starts with, and the only one without Fit.
	FontSize float64
	// LineHeight is the distance of two baselines as a multiple of the font size.
	LineHeight float64
	// Ascent and Descent are the extent of the font above and below the baseline at a font size of 1.
	Ascent  float64
	Descent float64
	// Fit shrinks the font in steps of FitStep down to MinFontSize until the text fits.
	Fit         bool
	MinFontSize float64
	FitStep     float64
	AlignY      AlignY
}

// AlignY places the block of lines vertically in the box.
type AlignY int

const (
	AlignTop AlignY = iota
	AlignMiddle
	AlignBottom
)

// Line is one line of a laid-out text.
type Line struct {
	Text string
	// Width is the advance width of the line at the font size of the result.
	Width float64
	// Baseline is the distance of the baseline from the top of the box.
	Baseline float64
}

// Result is a text laid out in a box.
type Result struct {
	Lines    []Line
	FontSize float64
	// Fits is false when the lines are higher than the box or a word is wider than it,
	// a renderer then clips the text at the box.
	Fits bool
}

// Layout breaks text into lines that fit the width of the box and places them vertically.
// Lines of the text stay lines, words wrap at spaces, and a word wider than the box breaks between its characters.
// With Fit, the largest font size from FontSize down to MinFontSize at which the text fits wins,
// and the smallest one is used when none fits.
func Layout(text string, options Options, measure Measure) Result {
	size := options.FontSize
	lines, broken := wrap(text, options.Width/size, measure)
	// Each size is computed from the start, so repeated subtraction adds up no rounding errors
	for step := 1; options.Fit && !fits(len(lines), broken, size, options); step++ {
		next := options.FontSize - float64(step)*options.FitStep
		if next < options.MinFontSize {
			break
		}
		size = next
		lines, broken = wrap(text, options.Width/size, measure)
	}

	lineHeight := options.LineHeight * size
	blockHeight := float64(len(lines)) * lineHeight
	top := 0.0
	switch options.AlignY {
	case AlignTop:
	case AlignMiddle:
		top = (options.Height - blockHeight) / 2
	case AlignBottom:
		top = options.Height - blockHeight
	}

	// Like CSS, the space a line has beyond the extent of the font is split evenly above and below it
	halfLeading := (lineHeight - (options.Ascent+options.Descent)*size) / 2
	result := Result{
		Lines:    make([]Line, 0, len(lines)),
		FontSize: size,
		Fits:     fits(len(lines), broken, size, options),
	}
	for i, line := range lines {
		result.Lines = append(result.Lines, Line{
			Text:     line,
			Width:    measure(line) * size,
			Baseline: top + float64(i)*lineHeight + halfLeading + options.Ascent*size,
		})
	}

	return result
}

// fits reports whether lines at size fit the height of the box without a broken word.
func fits(lines int, broken bool, size float64, options Options) bool {
	// A tiny tolerance keeps rounding in the sums from rejecting a text that fits exactly
	const tolerance = 1e-9
	return !broken && float64(lines)*options.LineHeight*size <= options.Height+tolerance
}

// wrap breaks text into lines no wider than width at a font size of 1,
// and reports whether a word had to break between its characters.
func wrap(text string, width float64, measure Measure) ([]string, bool) {
	var lines []string
	broken := false
	for paragraph := range strings.SplitSeq(text, "\n") {
		paragraphLines, paragraphBroken := wrapParagraph(paragraph, width, measure)
		lines = append(lines, paragraphLines...)
		broken = broken || paragraphBroken
	}
	return lines, broken
}

// wrapParagraph breaks one line of the text at its spaces, and a word wider than width between its characters.
func wrapParagraph(paragraph string, width float64, measure Measure) ([]string, bool) {
	words := strings.Split(paragraph, " ")
	var lines []string
	broken := false
	current := ""
	started := false

	for _, word := range words {
		if !started {
			current, started = word, true
		} else if candidate := current + " " + word; measure(candidate) <= width {
			current = candidate
			continue
		} else {
			lines = append(lines, current)
			current = word
		}

		// A word that does not fit a line of its own breaks, and its last part starts the next line
		if measure(current) > width {
			parts := breakWord(current, width, measure)
			lines = append(lines, parts[:len(parts)-1]...)
			current = parts[len(parts)-1]
			broken = true
		}
	}

	return append(lines, current), broken
}

// breakWord splits a word into parts no wider than width, each with at least one character.
func breakWord(word string, width float64, measure Measure) []string {
	runes := []rune(word)
	var parts []string
	start := 0
	for start < len(runes) {
		end := start + 1
		for end < len(runes) && measure(string(runes[start:end+1])) <= width {
			end++
		}
		parts = append(parts, string(runes[start:end]))
		start = end
	}
	return parts
}
