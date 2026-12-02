package camera

import (
	"context"
	"io"
)

// webcamCamera is the backend counterpart of the browser-webcam driver.
// The browser renders its own preview and takes its own stills via getUserMedia.
type webcamCamera struct{}

// newWebcamCamera creates a webcamCamera.
func newWebcamCamera() *webcamCamera {
	return &webcamCamera{}
}

// StreamPreview implements Camera. It fails with ErrUnsupported, since the browser shows the webcam preview itself.
func (webcamCamera) StreamPreview(_ context.Context, _ io.Writer, _ string) error {
	return ErrUnsupported
}

// Capture implements Camera. It fails with ErrUnsupported, since the browser takes webcam pictures itself.
func (webcamCamera) Capture(_ context.Context) ([]byte, error) {
	return nil, ErrUnsupported
}
