package store

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/barthjs/photopi/internal/apitest"
	"github.com/barthjs/photopi/internal/domain"
)

func TestPrintMediaStore_Get(t *testing.T) {
	t.Parallel()

	t.Run("returns the saved count", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()
		st := NewPrintMediaStore(newTestStorage(t))
		saved := domain.PrintMedia{
			Printed:    apitest.Faker(t).IntRange(1, 500),
			LowAlerted: true,
		}
		require.NoError(t, st.Save(ctx, saved))

		got, err := st.Get(ctx)

		require.NoError(t, err)
		assert.Equal(t, saved, got)
	})

	t.Run("returns a count of zero while none is stored", func(t *testing.T) {
		t.Parallel()

		got, err := NewPrintMediaStore(newTestStorage(t)).Get(t.Context())

		require.NoError(t, err)
		assert.Equal(t, domain.PrintMedia{}, got)
	})

	t.Run("rejects a broken file", func(t *testing.T) {
		t.Parallel()

		storage := newTestStorage(t)
		putFile(t, storage, "printer/media.json", []byte("{"))

		_, err := NewPrintMediaStore(storage).Get(t.Context())

		assert.ErrorContains(t, err, "decoding print media")
	})
}
