package collage

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestJPEGOrientation(t *testing.T) {
	t.Parallel()

	t.Run("returns upright for a JPEG without EXIF", func(t *testing.T) {
		t.Parallel()

		plain := testJPEG(t, 8, 8, color.White)

		orientation := jpegOrientation(plain)

		assert.Equal(t, 1, orientation, "a JPEG without EXIF is upright")
	})

	t.Run("returns the stored orientation", func(t *testing.T) {
		t.Parallel()

		plain := testJPEG(t, 8, 8, color.White)

		for orientation := range uint16(8) {
			got := jpegOrientation(withOrientation(t, plain, orientation+1))

			assert.Equal(t, int(orientation+1), got)
		}
	})

	t.Run("returns upright for an unknown orientation", func(t *testing.T) {
		t.Parallel()

		plain := testJPEG(t, 8, 8, color.White)

		orientation := jpegOrientation(withOrientation(t, plain, 9))

		assert.Equal(t, 1, orientation, "an unknown orientation counts as upright")
	})

	t.Run("returns upright for data that is not a JPEG", func(t *testing.T) {
		t.Parallel()

		orientation := jpegOrientation([]byte("not a jpeg"))

		assert.Equal(t, 1, orientation)
	})

	t.Run("returns upright for a segment without a marker", func(t *testing.T) {
		t.Parallel()

		orientation := jpegOrientation([]byte{0xFF, 0xD8, 0x00, 0xE1, 0x00, 0x02})

		assert.Equal(t, 1, orientation, "data that is no segment ends the search")
	})

	t.Run("ignores a truncated segment", func(t *testing.T) {
		t.Parallel()

		plain := testJPEG(t, 8, 8, color.White)

		orientation := jpegOrientation(withOrientation(t, plain, 6)[:12])

		assert.Equal(t, 1, orientation, "a truncated segment is ignored")
	})
}

func TestExifOrientation(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		tiff []byte
		want int
	}{
		{
			name: "reads the orientation in little endian order",
			tiff: []byte{
				'I', 'I', 42, 0, 8, 0, 0, 0,
				1, 0,
				0x12, 0x01, 3, 0, 1, 0, 0, 0, 6, 0, 0, 0,
			},
			want: 6,
		},
		{
			name: "reads the orientation in big endian order",
			tiff: []byte{
				'M', 'M', 0, 42, 0, 0, 0, 8,
				0, 1,
				0x01, 0x12, 0, 3, 0, 0, 0, 1, 0, 3, 0, 0,
			},
			want: 3,
		},
		{
			name: "skips other tags before the orientation",
			tiff: []byte{
				'I', 'I', 42, 0, 8, 0, 0, 0,
				2, 0,
				0x0F, 0x01, 2, 0, 1, 0, 0, 0, 0, 0, 0, 0,
				0x12, 0x01, 3, 0, 1, 0, 0, 0, 8, 0, 0, 0,
			},
			want: 8,
		},
		{
			name: "returns upright for data shorter than a header",
			tiff: []byte{'I', 'I', 42, 0, 8, 0, 0},
			want: 1,
		},
		{
			name: "returns upright for an unknown byte order",
			tiff: []byte{
				'X', 'X', 42, 0, 8, 0, 0, 0,
				1, 0,
				0x12, 0x01, 3, 0, 1, 0, 0, 0, 6, 0, 0, 0,
			},
			want: 1,
		},
		{
			name: "returns upright for a wrong magic number",
			tiff: []byte{
				'I', 'I', 43, 0, 8, 0, 0, 0,
				1, 0,
				0x12, 0x01, 3, 0, 1, 0, 0, 0, 6, 0, 0, 0,
			},
			want: 1,
		},
		{
			name: "returns upright for a directory inside the header",
			tiff: []byte{
				'I', 'I', 42, 0, 4, 0, 0, 0,
				1, 0,
				0x12, 0x01, 3, 0, 1, 0, 0, 0, 6, 0, 0, 0,
			},
			want: 1,
		},
		{
			name: "returns upright for a directory beyond the data",
			tiff: []byte{'I', 'I', 42, 0, 64, 0, 0, 0},
			want: 1,
		},
		{
			name: "returns upright for a truncated directory entry",
			tiff: []byte{
				'I', 'I', 42, 0, 8, 0, 0, 0,
				1, 0,
				0x12, 0x01, 3, 0, 1, 0,
			},
			want: 1,
		},
		{
			name: "returns upright for a directory without the orientation",
			tiff: []byte{
				'I', 'I', 42, 0, 8, 0, 0, 0,
				1, 0,
				0x0F, 0x01, 2, 0, 1, 0, 0, 0, 0, 0, 0, 0,
			},
			want: 1,
		},
		{
			name: "returns upright for an orientation of zero",
			tiff: []byte{
				'I', 'I', 42, 0, 8, 0, 0, 0,
				1, 0,
				0x12, 0x01, 3, 0, 1, 0, 0, 0, 0, 0, 0, 0,
			},
			want: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			orientation := exifOrientation(tt.tiff)

			assert.Equal(t, tt.want, orientation)
		})
	}
}

// withOrientation inserts an EXIF APP1 segment with the orientation tag right after the start of a JPEG.
func withOrientation(t *testing.T, data []byte, orientation uint16) []byte {
	t.Helper()

	require.True(t, bytes.HasPrefix(data, []byte{0xFF, 0xD8}))

	// TIFF header in big-endian order, one image directory with the orientation tag
	var tiff bytes.Buffer
	_, _ = tiff.WriteString("MM")
	_ = binary.Write(&tiff, binary.BigEndian, uint16(42))
	_ = binary.Write(&tiff, binary.BigEndian, uint32(8))
	_ = binary.Write(&tiff, binary.BigEndian, uint16(1))
	_ = binary.Write(&tiff, binary.BigEndian, uint16(0x0112))
	_ = binary.Write(&tiff, binary.BigEndian, uint16(3))
	_ = binary.Write(&tiff, binary.BigEndian, uint32(1))
	_ = binary.Write(&tiff, binary.BigEndian, orientation)
	_ = binary.Write(&tiff, binary.BigEndian, uint16(0))
	_ = binary.Write(&tiff, binary.BigEndian, uint32(0))

	payload := append([]byte("Exif\x00\x00"), tiff.Bytes()...)
	segment := []byte{0xFF, 0xE1}
	segment = binary.BigEndian.AppendUint16(segment, uint16(len(payload)+2))
	segment = append(segment, payload...)

	result := append([]byte{0xFF, 0xD8}, segment...)
	return append(result, data[2:]...)
}

func TestCenterCrop(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		bounds image.Rectangle
		aspect float64
		want   image.Rectangle
	}{
		{
			name:   "crops the sides of a wide image",
			bounds: image.Rect(0, 0, 120, 40),
			aspect: 1,
			want:   image.Rect(40, 0, 80, 40),
		},
		{
			name:   "crops top and bottom of a tall image",
			bounds: image.Rect(0, 0, 40, 120),
			aspect: 1,
			want:   image.Rect(0, 40, 40, 80),
		},
		{
			name:   "keeps a matching image whole",
			bounds: image.Rect(0, 0, 60, 40),
			aspect: 1.5,
			want:   image.Rect(0, 0, 60, 40),
		},
		{
			name:   "keeps empty bounds",
			bounds: image.Rect(0, 0, 0, 40),
			aspect: 1,
			want:   image.Rect(0, 0, 0, 40),
		},
		{
			name:   "keeps the bounds for an aspect ratio that is not positive",
			bounds: image.Rect(0, 0, 120, 40),
			aspect: 0,
			want:   image.Rect(0, 0, 120, 40),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			crop := centerCrop(tt.bounds, tt.aspect)

			assert.Equal(t, tt.want, crop)
		})
	}
}

func TestOrientRGBA(t *testing.T) {
	t.Parallel()

	// A 2 x 1 image, a on the left and b on the right
	a := color.RGBA{
		R: 255,
		A: 255,
	}
	b := color.RGBA{
		B: 255,
		A: 255,
	}
	src := image.NewRGBA(image.Rect(0, 0, 2, 1))
	src.Set(0, 0, a)
	src.Set(1, 0, b)

	tests := []struct {
		name        string
		orientation int
		want        []color.RGBA
		size        image.Point
	}{
		{
			name:        "keeps the image for orientation 1",
			orientation: 1,
			want:        []color.RGBA{a, b},
			size:        image.Pt(2, 1),
		},
		{
			name:        "mirrors the image horizontally for orientation 2",
			orientation: 2,
			want:        []color.RGBA{b, a},
			size:        image.Pt(2, 1),
		},
		{
			name:        "turns the image half around for orientation 3",
			orientation: 3,
			want:        []color.RGBA{b, a},
			size:        image.Pt(2, 1),
		},
		{
			name:        "mirrors the image vertically for orientation 4",
			orientation: 4,
			want:        []color.RGBA{a, b},
			size:        image.Pt(2, 1),
		},
		{
			name:        "transposes the image for orientation 5",
			orientation: 5,
			want:        []color.RGBA{a, b},
			size:        image.Pt(1, 2),
		},
		{
			name:        "turns the image clockwise for orientation 6",
			orientation: 6,
			want:        []color.RGBA{a, b},
			size:        image.Pt(1, 2),
		},
		{
			name:        "transverses the image for orientation 7",
			orientation: 7,
			want:        []color.RGBA{b, a},
			size:        image.Pt(1, 2),
		},
		{
			name:        "turns the image counterclockwise for orientation 8",
			orientation: 8,
			want:        []color.RGBA{b, a},
			size:        image.Pt(1, 2),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			dst := orientRGBA(src, tt.orientation)

			require.Equal(t, tt.size, dst.Bounds().Size())
			var got []color.RGBA
			for y := range tt.size.Y {
				for x := range tt.size.X {
					got = append(got, dst.RGBAAt(x, y))
				}
			}
			assert.Equal(t, tt.want, got)
		})
	}
}
