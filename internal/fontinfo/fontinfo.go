// Package fontinfo reads the names and the vertical extent of TrueType and OpenType font files.
package fontinfo

import (
	"encoding/binary"
	"fmt"
	"io"
	"slices"

	"golang.org/x/image/font"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

// Info holds the names and the vertical extent of a font file.
type Info struct {
	// Family, Style, and PostScriptName are the names the font file gives, empty if it gives none.
	// The PostScript name tells the fonts apart, the same font has it on every system.
	Family         string
	Style          string
	PostScriptName string
	// Ascent and Descent are the extent above and below the baseline at a font size of 1.
	Ascent  float64
	Descent float64
}

const (
	// cffVersion starts a font file with CFF outlines, OTTO.
	cffVersion = 0x4f54544f
	// outlineSample is the letter whose glyph shows whether a font has outlines at all.
	outlineSample = 'A'
	// outlineSize is the size the outlines are loaded at, which only has to be one a glyph can take.
	outlineSize = fixed.Int26_6(16 << 6)
)

// kerningTables are the tags of the tables that hold the kerning of a font.
var kerningTables = []string{
	"GPOS",
	"kern",
}

// Read reads the names and the vertical extent of a font file, reading only the tables it needs from r.
// It fails for a font a browser rejects for its outlines: one with color bitmaps in place of outlines,
// or one with CFF outlines of which a single glyph is broken.
func Read(r io.ReaderAt) (Info, error) {
	parsed, err := Parse(r)
	if err != nil {
		return Info{}, err
	}
	var buffer sfnt.Buffer
	if err := checkOutlines(r, parsed, &buffer); err != nil {
		return Info{}, err
	}
	return Of(parsed, &buffer)
}

// Parse parses a TrueType or OpenType font file without its kerning, reading only the tables it needs from r.
func Parse(r io.ReaderAt) (*sfnt.Font, error) {
	// sfnt reads the kerning while parsing and fails on some layouts of it that common fonts use
	parsed, err := sfnt.ParseReaderAt(withoutTables(r, kerningTables))
	if err != nil {
		return nil, fmt.Errorf("fontinfo: parsing font: %w", err)
	}
	return parsed, nil
}

// Of reads the names and the vertical extent of a parsed font, using buffer for the tables it reads.
func Of(parsed *sfnt.Font, buffer *sfnt.Buffer) (Info, error) {
	unitsPerEm := fixed.Int26_6(parsed.UnitsPerEm())
	metrics, err := parsed.Metrics(buffer, unitsPerEm, font.HintingNone)
	if err != nil {
		return Info{}, fmt.Errorf("fontinfo: reading the metrics of the font: %w", err)
	}

	// The typographic names group all weights under one family, where the older names make some weights
	// a family of their own. A font without names is still usable, the caller names it by its file then.
	return Info{
		Family:         name(parsed, buffer, sfnt.NameIDTypographicFamily, sfnt.NameIDFamily),
		Style:          name(parsed, buffer, sfnt.NameIDTypographicSubfamily, sfnt.NameIDSubfamily),
		PostScriptName: name(parsed, buffer, sfnt.NameIDPostScript),
		Ascent:         float64(metrics.Ascent) / float64(unitsPerEm),
		Descent:        float64(metrics.Descent) / float64(unitsPerEm),
	}, nil
}

// name returns the first of the names of a font that the file gives, or an empty string for none.
func name(parsed *sfnt.Font, buffer *sfnt.Buffer, ids ...sfnt.NameID) string {
	for _, id := range ids {
		if value, err := parsed.Name(buffer, id); err == nil && value != "" {
			return value
		}
	}
	return ""
}

// sfntVersions are the versions at the start of a single TrueType or OpenType font file.
var sfntVersions = []uint32{
	0x00010000,
	cffVersion,
	0x74727565, // true
}

// withoutTables returns r with the given tables removed from the table directory at the start of the file,
// or r itself for a file that is no single font or holds none of them, which sfnt then judges on its own.
func withoutTables(r io.ReaderAt, tags []string) io.ReaderAt {
	// A font file starts with its version, the number of tables, three fields for a binary search,
	// and then one record of 16 bytes per table: its tag, a checksum, its offset, and its length.
	header := make([]byte, 12)
	if _, err := r.ReadAt(header, 0); err != nil {
		return r
	}
	if !slices.Contains(sfntVersions, binary.BigEndian.Uint32(header)) {
		return r
	}
	records := make([]byte, 16*int(binary.BigEndian.Uint16(header[4:])))
	if _, err := r.ReadAt(records, 12); err != nil {
		return r
	}

	kept := header
	for record := range slices.Chunk(records, 16) {
		if !slices.Contains(tags, string(record[:4])) {
			kept = append(kept, record...)
		}
	}
	if len(kept) == 12+len(records) {
		return r
	}
	// sfnt reads only as many records as the header counts and ignores the fields for the binary search
	binary.BigEndian.PutUint16(kept[4:], uint16((len(kept)-12)/16)) //nolint:gosec // fewer records than the uint16 count read before
	return overlay{
		ReaderAt: r,
		start:    kept,
	}
}

// overlay is a file whose first bytes are replaced by start.
type overlay struct {
	io.ReaderAt
	start []byte
}

// ReadAt implements io.ReaderAt.
func (o overlay) ReadAt(p []byte, offset int64) (int, error) {
	if offset >= int64(len(o.start)) {
		return o.ReaderAt.ReadAt(p, offset)
	}
	n := copy(p, o.start[offset:])
	if n == len(p) {
		return n, nil
	}
	m, err := o.ReaderAt.ReadAt(p[n:], offset+int64(n))
	return n + m, err
}

// checkOutlines loads the outlines a browser checks before it draws a font. A font with color bitmaps
// fails on every glyph, so the glyph of a sample letter tells, while CFF outlines are checked glyph by glyph,
// since browsers reject the whole font for one broken glyph.
func checkOutlines(r io.ReaderAt, parsed *sfnt.Font, buffer *sfnt.Buffer) error {
	// A font without the sample letter is checked with its first glyph, which every font has
	sample, err := parsed.GlyphIndex(buffer, outlineSample)
	if err != nil {
		return fmt.Errorf("fontinfo: finding the glyph of %q: %w", outlineSample, err)
	}
	glyphs := []sfnt.GlyphIndex{
		sample,
	}
	if isCFF(r) {
		glyphs = glyphs[:0]
		for index := range parsed.NumGlyphs() {
			glyphs = append(glyphs, sfnt.GlyphIndex(index)) //nolint:gosec // a font holds at most 65535 glyphs
		}
	}
	for _, glyph := range glyphs {
		if _, err := parsed.LoadGlyph(buffer, glyph, outlineSize, nil); err != nil {
			return fmt.Errorf("fontinfo: loading glyph %d: %w", glyph, err)
		}
	}
	return nil
}

// isCFF reports whether a font file holds CFF outlines, which its version at the start marks.
func isCFF(r io.ReaderAt) bool {
	version := make([]byte, 4)
	if _, err := r.ReadAt(version, 0); err != nil {
		return false
	}
	return binary.BigEndian.Uint32(version) == cffVersion
}
