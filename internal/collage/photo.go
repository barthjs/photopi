package collage

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/draw"
	"image/jpeg"
	"math"

	xdraw "golang.org/x/image/draw"
)

// drawPhoto decodes a JPEG photo, turns it upright by its EXIF orientation,
// crops it from the center to the aspect ratio of dstRect, and scales it into dstRect of canvas.
func drawPhoto(canvas *image.RGBA, dstRect image.Rectangle, data []byte) error {
	photo, err := jpeg.Decode(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("decoding: %w", err)
	}
	if dstRect.Empty() {
		return nil
	}

	orientation := jpegOrientation(data)
	// Orientations 5 to 8 turn the photo by 90 degrees, so it is cropped to the turned aspect ratio
	turned := orientation >= 5
	aspect := float64(dstRect.Dx()) / float64(dstRect.Dy())
	if turned {
		aspect = 1 / aspect
	}
	srcRect := centerCrop(photo.Bounds(), aspect)

	if orientation == 1 {
		xdraw.CatmullRom.Scale(canvas, dstRect, photo, srcRect, xdraw.Over, nil)
		return nil
	}

	// Scaling first and turning the small result is far cheaper than turning the full capture
	scaledSize := dstRect.Size()
	if turned {
		scaledSize = image.Pt(scaledSize.Y, scaledSize.X)
	}
	scaled := image.NewRGBA(image.Rectangle{
		Max: scaledSize,
	})
	xdraw.CatmullRom.Scale(scaled, scaled.Bounds(), photo, srcRect, xdraw.Src, nil)

	upright := orientRGBA(scaled, orientation)
	draw.Draw(canvas, dstRect, upright, image.Point{}, draw.Over)
	return nil
}

// jpegOrientation returns the EXIF orientation (1 to 8) of JPEG data, or 1 if it carries none.
// It reads only the orientation tag of the first image directory of the APP1 segment.
func jpegOrientation(data []byte) int {
	if len(data) < 4 || data[0] != 0xFF || data[1] != 0xD8 {
		return 1
	}

	offset := 2
	for offset+4 <= len(data) {
		if data[offset] != 0xFF {
			return 1
		}
		marker := data[offset+1]
		// Start of scan or end of image, the metadata segments are over
		if marker == 0xDA || marker == 0xD9 {
			return 1
		}

		length := int(binary.BigEndian.Uint16(data[offset+2:]))
		end := offset + 2 + length
		if length < 2 || end > len(data) {
			return 1
		}

		segment := data[offset+4 : end]
		if marker == 0xE1 && bytes.HasPrefix(segment, []byte("Exif\x00\x00")) {
			return exifOrientation(segment[6:])
		}
		offset = end
	}

	return 1
}

// exifOrientation reads the orientation tag from the first image directory of a TIFF structure.
func exifOrientation(tiff []byte) int {
	if len(tiff) < 8 {
		return 1
	}

	var order binary.ByteOrder
	switch string(tiff[:2]) {
	case "II":
		order = binary.LittleEndian
	case "MM":
		order = binary.BigEndian
	default:
		return 1
	}
	if order.Uint16(tiff[2:]) != 42 {
		return 1
	}

	const orientationTag = 0x0112
	const entrySize = 12

	directory := int(order.Uint32(tiff[4:]))
	if directory < 8 || directory+2 > len(tiff) {
		return 1
	}

	entries := int(order.Uint16(tiff[directory:]))
	for i := range entries {
		entry := directory + 2 + i*entrySize
		if entry+entrySize > len(tiff) {
			return 1
		}
		if order.Uint16(tiff[entry:]) != orientationTag {
			continue
		}

		orientation := int(order.Uint16(tiff[entry+8:]))
		if orientation < 1 || orientation > 8 {
			return 1
		}
		return orientation
	}

	return 1
}

// centerCrop returns the largest rectangle with the aspect ratio (width / height) in the center of bounds.
func centerCrop(bounds image.Rectangle, aspect float64) image.Rectangle {
	width, height := bounds.Dx(), bounds.Dy()
	if width == 0 || height == 0 || aspect <= 0 {
		return bounds
	}

	cropWidth, cropHeight := width, height
	if float64(width)/float64(height) > aspect {
		cropWidth = max(1, int(math.Round(float64(height)*aspect)))
	} else {
		cropHeight = max(1, int(math.Round(float64(width)/aspect)))
	}

	minX := bounds.Min.X + (width-cropWidth)/2
	minY := bounds.Min.Y + (height-cropHeight)/2
	return image.Rect(minX, minY, minX+cropWidth, minY+cropHeight)
}

// orientRGBA turns an image as stored with the EXIF orientation into its upright form.
func orientRGBA(src *image.RGBA, orientation int) *image.RGBA {
	width, height := src.Bounds().Dx(), src.Bounds().Dy()
	dstWidth, dstHeight := width, height
	if orientation >= 5 {
		dstWidth, dstHeight = height, width
	}

	dst := image.NewRGBA(image.Rect(0, 0, dstWidth, dstHeight))
	for y := range dstHeight {
		for x := range dstWidth {
			srcX, srcY := orientedSource(orientation, x, y, width, height)
			srcOffset := src.PixOffset(src.Bounds().Min.X+srcX, src.Bounds().Min.Y+srcY)
			dstOffset := dst.PixOffset(x, y)
			copy(dst.Pix[dstOffset:dstOffset+4], src.Pix[srcOffset:srcOffset+4])
		}
	}

	return dst
}

// orientedSource returns the pixel of the stored image of width x height
// that lands on x, y of the upright image for an EXIF orientation.
func orientedSource(orientation int, x, y, width, height int) (int, int) {
	switch orientation {
	case 2:
		return width - 1 - x, y
	case 3:
		return width - 1 - x, height - 1 - y
	case 4:
		return x, height - 1 - y
	case 5:
		return y, x
	case 6:
		return y, height - 1 - x
	case 7:
		return width - 1 - y, height - 1 - x
	case 8:
		return width - 1 - y, x
	default:
		return x, y
	}
}
