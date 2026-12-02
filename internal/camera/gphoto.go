package camera

import (
	"context"
	"fmt"
	"io"
	"os/exec"

	"github.com/rs/zerolog"
)

// gphotoCamera drives a tethered camera through gphoto2 over USB, whose settings are all made on the camera body,
// and stops a running live view for a still, since only one gphoto2 process can hold the connection.
type gphotoCamera struct {
	logger zerolog.Logger

	device *deviceSession
}

// newGphotoCamera creates a gphotoCamera and verifies gphoto2 is on PATH.
func newGphotoCamera(logger zerolog.Logger) (*gphotoCamera, error) {
	if _, err := exec.LookPath("gphoto2"); err != nil {
		return nil, fmt.Errorf("camera: required tool \"gphoto2\" not found in PATH: %w", err)
	}

	return &gphotoCamera{
		logger: logger,
		device: newDeviceSession(),
	}, nil
}

// StreamPreview implements Camera. It streams the live view movie capture of gphoto2
// until a concurrent Capture stops it to take the still over the same USB connection.
// gphoto2 handles SIGTERM like SIGINT and closes its PTP session before it exits.
func (c *gphotoCamera) StreamPreview(ctx context.Context, w io.Writer, boundary string) error {
	return streamPreviewProcess(ctx, c.logger, c.device, command{
		label: "gphoto2 live view",
		name:  "gphoto2",
		args: []string{
			"--capture-movie",
			"--stdout",
		},
	}, w, boundary)
}

// Capture implements Camera. It takes a still at the settings of the camera body, after stopping a running live view.
func (c *gphotoCamera) Capture(ctx context.Context) ([]byte, error) {
	// The live view is stopped with SIGTERM and a grace period, so gphoto2 closes its PTP session.
	// A live view killed with SIGKILL leaves the PTP state of the camera unsettled,
	// and the next still can come back truncated, a JPEG that looks valid but is incomplete.
	return captureProcess(ctx, c.logger, c.device, command{
		label: "gphoto2 capture",
		name:  "gphoto2",
		args: []string{
			"--capture-image-and-download",
			"--stdout",
		},
	})
}
