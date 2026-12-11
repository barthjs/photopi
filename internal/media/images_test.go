package media

import (
	"bytes"
	"image"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidateImageData(t *testing.T) {
	t.Parallel()

	t.Run("accepts a JPEG", func(t *testing.T) {
		t.Parallel()

		data := makeJPEG(t, 512, 512)

		err := ValidateImageData(data)

		require.NoError(t, err)
	})

	t.Run("accepts a format the caller allows", func(t *testing.T) {
		t.Parallel()

		data := makePNG(t, 512, 512)

		err := ValidateImageData(data, WithFormats(ImageFormatPNG))

		require.NoError(t, err)
	})

	t.Run("accepts an image within the pixel budget of the caller", func(t *testing.T) {
		t.Parallel()

		data := makeJPEG(t, 600, 512)

		err := ValidateImageData(data, WithMaxPixels(600*512))

		require.NoError(t, err)
	})

	t.Run("accepts an image at the minimum dimension of the caller", func(t *testing.T) {
		t.Parallel()

		data := makeJPEG(t, 600, 512)

		err := ValidateImageData(data, WithMinDimension(512))

		require.NoError(t, err)
	})

	t.Run("rejects a PNG", func(t *testing.T) {
		t.Parallel()

		data := makePNG(t, 512, 512)

		err := ValidateImageData(data)

		assert.ErrorIs(t, err, ErrUnsupportedFormat)
	})

	t.Run("rejects an image below the minimum dimension of the caller", func(t *testing.T) {
		t.Parallel()

		data := makeJPEG(t, 600, 512)

		err := ValidateImageData(data, WithMinDimension(513))

		assert.ErrorIs(t, err, ErrImageTooSmall)
	})

	t.Run("rejects an image beyond the pixel budget of the caller", func(t *testing.T) {
		t.Parallel()

		data := makeJPEG(t, 600, 512)

		err := ValidateImageData(data, WithMaxPixels(600*512-1))

		assert.ErrorIs(t, err, ErrImageTooLarge)
	})
}

func TestDecodeImage(t *testing.T) {
	t.Parallel()

	t.Run("returns a JPEG", func(t *testing.T) {
		t.Parallel()

		data := makeJPEG(t, 600, 512)

		img, err := DecodeImage(bytes.NewReader(data))

		require.NoError(t, err)
		assert.Equal(t, image.Pt(600, 512), img.Bounds().Size())
	})
}
