package collage

import (
	"image"
	"math"

	xdraw "golang.org/x/image/draw"
)

// ImageFit says how an image fills its box.
type ImageFit int

const (
	// ImageContain shows the whole image and leaves the rest of the box empty.
	ImageContain ImageFit = iota
	// ImageCover fills the box and crops the image from its center.
	ImageCover
)

// Image is a decoded image with how it fills its box and its opacity from 0 to 1.
type Image struct {
	Source  image.Image
	Fit     ImageFit
	Opacity float64
}

// drawImage scales an image into a sprite of its box and places it on canvas.
func (r *Renderer) drawImage(canvas *image.RGBA, element Element) error {
	img := element.Image
	box := r.boxRect(element.Rect)
	sprite := image.NewRGBA(image.Rect(0, 0, box.Dx(), box.Dy()))
	bounds := img.Source.Bounds()
	switch img.Fit {
	case ImageCover:
		crop := centerCrop(bounds, float64(box.Dx())/float64(max(box.Dy(), 1)))
		xdraw.CatmullRom.Scale(sprite, sprite.Bounds(), img.Source, crop, xdraw.Src, nil)
	case ImageContain:
		scale := min(float64(box.Dx())/float64(bounds.Dx()), float64(box.Dy())/float64(bounds.Dy()))
		width := int(math.Round(float64(bounds.Dx()) * scale))
		height := int(math.Round(float64(bounds.Dy()) * scale))
		offset := image.Pt((box.Dx()-width)/2, (box.Dy()-height)/2)
		xdraw.CatmullRom.Scale(sprite, image.Rectangle{
			Min: offset,
			Max: offset.Add(image.Pt(width, height)),
		}, img.Source, bounds, xdraw.Src, nil)
	}

	// The sprite holds premultiplied colors, so scaling every channel applies the opacity
	if img.Opacity < 1 {
		for i := range sprite.Pix {
			sprite.Pix[i] = uint8(math.Round(float64(sprite.Pix[i]) * max(img.Opacity, 0)))
		}
	}

	r.place(canvas, sprite, element)
	return nil
}
