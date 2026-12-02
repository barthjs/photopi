package share_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/barthjs/photopi/internal/share"
)

func TestNoneProvider_TestConnection(t *testing.T) {
	t.Parallel()

	t.Run("succeeds without anything to test", func(t *testing.T) {
		t.Parallel()

		provider, err := share.New(share.Options{
			Driver: share.DriverNone,
		})
		require.NoError(t, err)

		err = provider.TestConnection(t.Context())

		assert.NoError(t, err, "there is nothing to test")
	})
}

func TestNoneProvider_Upload(t *testing.T) {
	t.Parallel()

	t.Run("rejects the upload", func(t *testing.T) {
		t.Parallel()

		provider, err := share.New(share.Options{
			Driver: share.DriverNone,
		})
		require.NoError(t, err)

		shareURL, err := provider.Upload(t.Context(), "run", []share.File{
			{
				Name: "a.jpg",
			},
		})

		require.ErrorIs(t, err, share.ErrUnsupported)
		assert.Empty(t, shareURL)
	})
}
