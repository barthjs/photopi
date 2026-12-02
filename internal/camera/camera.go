// Package camera streams a live preview and takes stills behind a driver-agnostic interface,
// with interchangeable webcam, rpicam, and gphoto2 backends.
package camera

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/rs/zerolog"
)

// Driver selects the camera backend.
type Driver string

const (
	DriverWebcam Driver = "webcam"
	DriverRPiCam Driver = "rpicam"
	DriverGphoto Driver = "gphoto2"
)

var (
	// ErrUnsupported is returned when a feature is not available with the current driver.
	ErrUnsupported = errors.New("camera: operation not supported by this driver")
	// ErrPreviewStopped ends a preview stream that a capture stopped to take the photo with the same device.
	ErrPreviewStopped = errors.New("camera: preview stopped for a capture")
)

// Camera streams a live preview and takes stills.
type Camera interface {
	// StreamPreview writes a continuous MJPEG multipart/x-mixed-replace body to w,
	// using the given boundary, until ctx is canceled or the underlying source stops producing frames.
	StreamPreview(ctx context.Context, w io.Writer, boundary string) error
	// Capture takes one full-resolution still and returns its encoded JPEG bytes.
	Capture(ctx context.Context) ([]byte, error)
}

// Options holds the settings of a Camera. The image settings apply to the rpicam driver only,
// where their zero values keep the tools' own behavior.
type Options struct {
	Driver        Driver
	CaptureWidth  int
	CaptureHeight int
	PreviewWidth  int
	PreviewHeight int
	PreviewFPS    int
	// ExposureTime fixes the exposure time while the gain stays automatic, 0 for a fully automatic exposure.
	ExposureTime time.Duration
	// ExposureMode selects the profile of the automatic exposure, it has no effect with a fixed ExposureTime.
	ExposureMode ExposureMode
	// AnalogueGain fixes the sensor gain, 0 for an automatic gain.
	AnalogueGain float64
	// ExposureCompensation shifts the automatic exposure in stops.
	ExposureCompensation float64
	WhiteBalance         WhiteBalance
	HorizontalFlip       bool
	VerticalFlip         bool
	// Rotation turns the image by 0 or 180 degrees, the only rotations the sensor supports.
	Rotation int
	// JPEGQuality is the JPEG quality of the still from 1 to 100, 0 for the tool's default.
	JPEGQuality   int
	AutofocusMode AutofocusMode
	Denoise       Denoise
}

// New creates a Camera for the configured Driver.
func New(logger zerolog.Logger, options Options) (Camera, error) {
	switch options.Driver {
	case DriverWebcam:
		return newWebcamCamera(), nil
	case DriverRPiCam:
		return newRPiCamCamera(logger, options)
	case DriverGphoto:
		return newGphotoCamera(logger)
	default:
		return nil, fmt.Errorf("camera: unknown driver %q", options.Driver)
	}
}
