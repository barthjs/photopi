package media

import (
	"bytes"
	"errors"
	"image"
	_ "image/jpeg" // The JPEG decoder registers itself for image.Decode
	_ "image/png"  // The PNG decoder registers itself for image.Decode, so WithFormats can accept PNG
	"io"
	"slices"
)

const (
	// defaultMaxImagePixels caps the decoded pixel count unless the caller sets its own budget with WithMaxPixels.
	// Decoding allocates several bytes per pixel, so this bound protects the process from decompression-bomb images
	// that are small on disk but enormous once expanded.
	defaultMaxImagePixels = 50_000_000 // 50MP
)

var (
	// ErrUnsupportedFormat is returned when the data is no image in an accepted format.
	ErrUnsupportedFormat = errors.New("media: unsupported image format")
	// ErrImageTooLarge is returned when the uploaded image exceeds the maximum pixel budget.
	ErrImageTooLarge = errors.New("media: image resolution too high: exceeds the maximum pixel budget")
	// ErrImageTooSmall is returned when an edge of the uploaded image is shorter than the minimum dimension.
	ErrImageTooSmall = errors.New("media: image resolution too low: below the minimum dimension")
)

// ImageFormat is the name under which the image package registers a format.
type ImageFormat string

const (
	ImageFormatJPEG ImageFormat = "jpeg"
	ImageFormatPNG  ImageFormat = "png"
	ImageFormatWebP ImageFormat = "webp"
)

// DecodeOption configures the formats and resolution bounds of ValidateImageData and DecodeImage.
type DecodeOption func(*decodeOptions)

// decodeOptions holds the settings the DecodeOption values apply.
type decodeOptions struct {
	formats      []ImageFormat
	maxPixels    int64
	minDimension int
}

// WithFormats sets the formats an image may have. Without it, JPEG and WebP are accepted.
func WithFormats(formats ...ImageFormat) DecodeOption {
	return func(o *decodeOptions) {
		o.formats = formats
	}
}

// WithMaxPixels sets the largest pixel count, width times height, an image may have.
// The memory a decode needs grows with the pixel count,
// so a caller that knows the size of its uploads sets a budget just above it.
func WithMaxPixels(maxPixels int64) DecodeOption {
	return func(o *decodeOptions) {
		o.maxPixels = maxPixels
	}
}

// WithMinDimension sets the shortest length both edges of an image must reach. Without it, any size is accepted.
func WithMinDimension(minDimension int) DecodeOption {
	return func(o *decodeOptions) {
		o.minDimension = minDimension
	}
}

// ValidateImageData verifies that the data is an image in an accepted format within the resolution bounds, reading only its header.
func ValidateImageData(data []byte, opts ...DecodeOption) error {
	_, err := decodeHeader(bytes.NewReader(data), newDecodeOptions(opts))
	return err
}

// DecodeImage decodes an image in an accepted format from r once for every later use, and fails with ErrImageTooLarge
// or ErrImageTooSmall before any pixel memory is allocated, or ErrUnsupportedFormat.
func DecodeImage(r io.Reader, opts ...DecodeOption) (image.Image, error) {
	// The header is read through a copy, so the full decode can replay the bytes the header check consumed
	var header bytes.Buffer
	if _, err := decodeHeader(io.TeeReader(r, &header), newDecodeOptions(opts)); err != nil {
		return nil, err
	}

	img, _, err := image.Decode(io.MultiReader(&header, r))
	if err != nil {
		return nil, ErrUnsupportedFormat
	}
	return img, nil
}

// decodeHeader reads the dimensions and the format of an image from r and checks them against the options.
func decodeHeader(r io.Reader, o decodeOptions) (image.Config, error) {
	cfg, format, err := image.DecodeConfig(r)
	if err != nil || !slices.Contains(o.formats, ImageFormat(format)) {
		return image.Config{}, ErrUnsupportedFormat
	}
	return cfg, checkResolution(cfg, o)
}

// newDecodeOptions applies the options to the defaults.
func newDecodeOptions(opts []DecodeOption) decodeOptions {
	o := decodeOptions{
		formats: []ImageFormat{
			ImageFormatJPEG,
			ImageFormatWebP,
		},
		maxPixels: defaultMaxImagePixels,
	}
	for _, opt := range opts {
		opt(&o)
	}
	return o
}

// checkResolution returns ErrImageTooLarge or ErrImageTooSmall for image dimensions outside the bounds of o.
func checkResolution(cfg image.Config, o decodeOptions) error {
	if int64(cfg.Width)*int64(cfg.Height) > o.maxPixels {
		return ErrImageTooLarge
	}
	if cfg.Width < o.minDimension || cfg.Height < o.minDimension {
		return ErrImageTooSmall
	}
	return nil
}
