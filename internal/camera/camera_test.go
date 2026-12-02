package camera_test

import (
	"testing"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/barthjs/photopi/internal/camera"
)

// TestNew is not parallel, since a subtest replaces PATH.
func TestNew(t *testing.T) {
	t.Run("rejects an unknown driver", func(t *testing.T) {
		t.Parallel()

		cam, err := camera.New(zerolog.Nop(), camera.Options{
			Driver: "pinhole",
		})

		require.Error(t, err)
		assert.ErrorContains(t, err, `unknown driver "pinhole"`)
		assert.Nil(t, cam)
	})

	t.Run("rejects a driver without its tools", func(t *testing.T) {
		t.Setenv("PATH", t.TempDir())

		tests := []struct {
			driver camera.Driver
			tool   string
		}{
			{
				driver: camera.DriverRPiCam,
				tool:   "rpicam-vid",
			},
			{
				driver: camera.DriverGphoto,
				tool:   "gphoto2",
			},
		}

		for _, tt := range tests {
			t.Run(string(tt.driver), func(t *testing.T) {
				_, err := camera.New(zerolog.Nop(), camera.Options{
					Driver: tt.driver,
				})

				require.Error(t, err)
				assert.ErrorContains(t, err, `required tool "`+tt.tool+`" not found`)
			})
		}
	})
}
