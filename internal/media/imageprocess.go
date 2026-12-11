package media

import (
	"bytes"
	"image"
	"image/jpeg"

	"github.com/gen2brain/webp"
	xdraw "golang.org/x/image/draw"
)

// ScaleDown downscales img with a Catmull-Rom filter so that neither edge exceeds maxEdge, keeping the aspect ratio.
func ScaleDown(img image.Image, maxEdge int) image.Image {
	bounds := img.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	if width <= maxEdge && height <= maxEdge {
		return img
	}

	var newWidth, newHeight int
	if width >= height {
		newWidth = maxEdge
		newHeight = height * maxEdge / width
	} else {
		newHeight = maxEdge
		newWidth = width * maxEdge / height
	}
	if newWidth < 1 {
		newWidth = 1
	}
	if newHeight < 1 {
		newHeight = 1
	}

	dst := image.NewRGBA(image.Rect(0, 0, newWidth, newHeight))
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), img, bounds, xdraw.Src, nil)
	return dst
}

// ScaleDownSteps downscales img to each of the edges, given from the largest to the smallest, like ScaleDown.
// Every step derives from the previous one, so only the first step reads the full image,
// and the caller may drop the full image as soon as the steps exist.
func ScaleDownSteps(img image.Image, edges ...int) []image.Image {
	steps := make([]image.Image, 0, len(edges))
	for _, edge := range edges {
		img = ScaleDown(img, edge)
		steps = append(steps, img)
	}
	return steps
}

// EncodeJPEG encodes an image as a baseline JPEG at the given quality, which also strips all metadata.
func EncodeJPEG(img image.Image, quality int) ([]byte, error) {
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{
		Quality: quality,
	}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// EncodeWebP encodes an image as a lossy WebP at the given quality, which also strips all metadata.
func EncodeWebP(img image.Image, quality int) ([]byte, error) {
	var buf bytes.Buffer
	// The encoder treats an unset method as the fastest one, so the default is set explicitly
	if err := webp.Encode(&buf, img, webp.Options{
		Quality: quality,
		Method:  webp.DefaultMethod,
	}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// dHashWidth and dHashHeight are the sample dimensions for the difference hash.
// Comparing each pixel to its right neighbor across a 9x8 grayscale grid yields exactly 8x8 = 64 comparison bits.
const (
	dHashWidth  = 9
	dHashHeight = 8
)

// PerceptualHash computes a 64-bit difference hash of a decoded image, which is a few bits apart for visually similar images.
func PerceptualHash(img image.Image) uint64 {
	// The image is downscaled to a small grayscale grid, and one bit is set per horizontal brightness gradient,
	// so comparing two hashes is a Hamming-distance check.
	gray := image.NewGray(image.Rect(0, 0, dHashWidth, dHashHeight))
	xdraw.CatmullRom.Scale(gray, gray.Bounds(), img, img.Bounds(), xdraw.Src, nil)

	var hash uint64
	bit := 0
	for y := range dHashHeight {
		for x := range dHashWidth - 1 {
			if gray.GrayAt(x, y).Y > gray.GrayAt(x+1, y).Y {
				hash |= uint64(1) << uint(63-bit)
			}
			bit++
		}
	}

	return hash
}
