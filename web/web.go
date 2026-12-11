package web

import (
	"embed"
	"io/fs"
)

// Files holds the built frontend. Vite names shared chunks with a leading underscore,
// which go:embed only includes with all:.
//
//go:embed all:dist
var Files embed.FS

// Fonts returns the fonts that come with the application, which the build copies into dist/fonts.
// A build without them offers no fonts.
func Fonts() fs.FS {
	fonts, _ := fs.Sub(Files, "dist/fonts") // fails only for an invalid folder name, which this constant is not
	return fonts
}
