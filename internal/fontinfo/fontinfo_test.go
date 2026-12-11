package fontinfo

import (
	"bytes"
	"encoding/binary"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/sfnt"
)

func TestRead(t *testing.T) {
	t.Parallel()

	t.Run("reads the names and the vertical extent of a font file", func(t *testing.T) {
		t.Parallel()

		info, err := Read(bytes.NewReader(gobold.TTF))

		require.NoError(t, err)
		assert.Equal(t, "Go", info.Family)
		assert.Equal(t, "Bold", info.Style)
		assert.Equal(t, "Go-Bold", info.PostScriptName)
		assert.Positive(t, info.Ascent)
		assert.Positive(t, info.Descent)
	})

	t.Run("reads a font whose kerning sfnt cannot parse", func(t *testing.T) {
		t.Parallel()

		// A copy of a font whose table directory lists a GPOS table that sfnt cannot parse
		count := int(binary.BigEndian.Uint16(gobold.TTF[4:]))
		records := slices.Clone(gobold.TTF[12 : 12+16*count])
		body := gobold.TTF[12+16*count:]
		// The new record moves every table by its 16 bytes, and the broken table follows them at the end
		for record := range slices.Chunk(records, 16) {
			binary.BigEndian.PutUint32(record[8:], binary.BigEndian.Uint32(record[8:])+16)
		}
		brokenOffset := (len(gobold.TTF) + 16 + 3) &^ 3
		broken := make([]byte, 16)
		binary.BigEndian.PutUint32(broken, 0x47504f53) // GPOS
		binary.BigEndian.PutUint32(broken[8:], uint32(brokenOffset))
		binary.BigEndian.PutUint32(broken[12:], 10)
		// The records are sorted by tag, and GPOS sorts before every lowercase tag
		index := 0
		for index < count && string(records[16*index:16*index+4]) < "GPOS" {
			index++
		}
		records = slices.Insert(records, 16*index, broken...)
		header := slices.Clone(gobold.TTF[:12])
		binary.BigEndian.PutUint16(header[4:], uint16(count+1))
		data := slices.Concat(header, records, body)
		data = append(data, make([]byte, brokenOffset-len(data))...)
		// A GPOS table of version 1.0 whose lists point past its end
		data = append(data, 0, 1, 0, 0, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff)
		_, err := sfnt.Parse(data)
		require.Error(t, err, "sfnt fails on the kerning")

		info, err := Read(bytes.NewReader(data))

		require.NoError(t, err)
		assert.Equal(t, "Go-Bold", info.PostScriptName)
		assert.Positive(t, info.Ascent)
	})

	t.Run("rejects a font with color bitmaps in place of outlines", func(t *testing.T) {
		t.Parallel()

		// A copy of a font whose table directory names its glyph locations a table of color bitmaps
		count := int(binary.BigEndian.Uint16(gobold.TTF[4:]))
		records := slices.Collect(slices.Chunk(slices.Clone(gobold.TTF[12:12+16*count]), 16))
		for _, record := range records {
			if string(record[:4]) == "loca" {
				copy(record, "CBLC")
			}
		}
		slices.SortFunc(records, func(a, b []byte) int { return bytes.Compare(a[:4], b[:4]) })
		data := slices.Concat(append([][]byte{gobold.TTF[:12]}, append(records, gobold.TTF[12+16*count:])...)...)

		_, err := Read(bytes.NewReader(data))

		assert.ErrorIs(t, err, sfnt.ErrColoredGlyph)
	})

	t.Run("rejects data that is no font", func(t *testing.T) {
		t.Parallel()

		_, err := Read(bytes.NewReader([]byte("no font")))

		assert.ErrorContains(t, err, "parsing font")
	})
}
