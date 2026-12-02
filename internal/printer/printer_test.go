package printer

import (
	"testing"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	t.Parallel()

	t.Run("creates the printer of the driver", func(t *testing.T) {
		t.Parallel()

		runner := &fakeRunner{}

		cups, err := New(zerolog.Nop(), Options{
			Driver: DriverCUPS,
		}, WithRunner(runner))
		require.NoError(t, err)
		log, err := New(zerolog.Nop(), Options{
			Driver: DriverLog,
		})
		require.NoError(t, err)

		assert.Equal(t, newCUPSPrinter(runner), cups)
		assert.IsType(t, &logPrinter{}, log)
	})

	t.Run("runs the CUPS commands on the host without a runner", func(t *testing.T) {
		t.Parallel()

		p, err := New(zerolog.Nop(), Options{
			Driver: DriverCUPS,
		})

		require.NoError(t, err)
		assert.Equal(t, newCUPSPrinter(execRunner{}), p)
	})

	t.Run("rejects an unknown driver", func(t *testing.T) {
		t.Parallel()

		_, err := New(zerolog.Nop(), Options{
			Driver: "fax",
		})

		assert.ErrorContains(t, err, "unknown driver")
	})
}
