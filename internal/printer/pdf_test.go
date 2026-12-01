package printer

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPDFFromJPEGs(t *testing.T) {
	t.Parallel()

	t.Run("returns a PDF with a page per image", func(t *testing.T) {
		t.Parallel()

		pages := [][]byte{
			testJPEG(t, color.White),
			testJPEG(t, color.Black),
		}

		pdf, err := PDFFromJPEGs(pages, 101.6, 152.4)

		require.NoError(t, err)
		text := string(pdf)
		assert.True(t, strings.HasPrefix(text, "%PDF-1.4\n"))
		assert.True(t, strings.HasSuffix(text, "%%EOF"))
		assert.Contains(t, text, "/Kids [4 0 R 6 0 R] /Count 2")
		assert.Equal(t, 2, strings.Count(text, "/MediaBox [0 0 288.00 432.00]"), "4 x 6 inch in points on every page")
		assert.Equal(t, 2, strings.Count(text, "/Width 30 /Height 20"))
		assert.Contains(t, text, "xref\n0 8\n", "catalog, page tree, content, and a page and an image per page")
	})

	t.Run("rejects data that is not a JPEG", func(t *testing.T) {
		t.Parallel()

		_, err := PDFFromJPEGs([][]byte{[]byte("not a jpeg")}, 10, 10)

		assert.Error(t, err)
	})

	t.Run("rejects a document without pages", func(t *testing.T) {
		t.Parallel()

		_, err := PDFFromJPEGs(nil, 10, 10)

		assert.Error(t, err)
	})
}

// testJPEG encodes a 30 x 20 pixel JPEG of one color.
func testJPEG(t *testing.T, c color.Color) []byte {
	t.Helper()

	img := image.NewRGBA(image.Rect(0, 0, 30, 20))
	draw.Draw(img, img.Bounds(), image.NewUniform(c), image.Point{}, draw.Src)
	var buf bytes.Buffer
	require.NoError(t, jpeg.Encode(&buf, img, nil))
	return buf.Bytes()
}
