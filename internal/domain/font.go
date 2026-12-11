package domain

// Font is a font the texts of a layout can use: one that comes with the application,
// one of the operating system, or an uploaded one.
// Ascent and Descent are the extent above and below the baseline at a font size of 1,
// which the editor needs to place the lines of a text like the print.
// Default marks the font a new text starts with and the print uses in place of a font that is missing.
type Font struct {
	Name    string
	Family  string
	Style   string
	System  bool
	Default bool
	Ascent  float64
	Descent float64
}

// Asset is an uploaded image the layouts can show, with its size in pixels.
type Asset struct {
	Name   string
	Width  int
	Height int
}
