package collage

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/font/gofont/gobold"
)

func TestParseFont(t *testing.T) {
	t.Parallel()

	t.Run("reads the names and the vertical extent of a font", func(t *testing.T) {
		t.Parallel()

		font, err := ParseFont(gobold.TTF)

		require.NoError(t, err)
		assert.Equal(t, "Go", font.Family)
		assert.Equal(t, "Bold", font.Style)
		assert.Equal(t, "Go-Bold", font.PostScriptName)
		assert.Positive(t, font.Ascent)
		assert.Positive(t, font.Descent)
	})

	t.Run("rejects data that is no font", func(t *testing.T) {
		t.Parallel()

		_, err := ParseFont([]byte("no font"))

		assert.ErrorContains(t, err, "parsing font")
	})
}

func TestFont_Measure(t *testing.T) {
	t.Parallel()

	t.Run("sums the advances of the characters", func(t *testing.T) {
		t.Parallel()
		font, err := ParseFont(gobold.TTF)
		require.NoError(t, err)

		width := font.Measure("ab")

		assert.InDelta(t, font.Measure("a")+font.Measure("b"), width, 1e-12)
		assert.Positive(t, width)
		assert.Zero(t, font.Measure(""))
	})
}
