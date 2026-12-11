package service

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/barthjs/photopi/internal/domain"
	"github.com/barthjs/photopi/internal/i18n"
	"github.com/barthjs/photopi/internal/media"
	"github.com/barthjs/photopi/internal/store"
)

func TestLayoutService_Save(t *testing.T) {
	t.Parallel()

	t.Run("rejects a layout of another name", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()
		svc := newTestLayoutService(t)

		err := svc.Save(ctx, "a", testLayout("b"))

		assertValidation(t, err, "name", "invalid")
		layouts, err := svc.List(ctx)
		require.NoError(t, err)
		assert.Empty(t, layouts, "a layout of another name is not stored")
	})
}

func TestLayoutService_EnsureDefaults(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	bundle, err := i18n.NewFS(fstest.MapFS{
		"locales/en.json": {
			Data: []byte(`{"layout": {"square-4x4": "Square one"}}`),
		},
	})
	require.NoError(t, err)

	t.Run("seeds the built-in layouts with translated names", func(t *testing.T) {
		t.Parallel()

		svc := newTestLayoutService(t)

		err := svc.EnsureDefaults(ctx, bundle, "en")

		require.NoError(t, err)
		layouts, err := svc.List(ctx)
		require.NoError(t, err)
		names := make([]string, 0, len(layouts))
		for _, layout := range layouts {
			names = append(names, layout.Name)
		}
		assert.Equal(t, []string{"Four images (4 × 6 in)", "Single image (4 × 6 in)", "Square one"}, names, "without a translation, the embedded name stays")
	})

	t.Run("leaves existing layouts alone", func(t *testing.T) {
		t.Parallel()

		storage := newTestStorage(t)
		putFile(t, storage, "layouts/own.json", marshalLayout(t, testLayout("own")))
		svc := newLayoutServiceOn(storage)

		err := svc.EnsureDefaults(ctx, bundle, "en")

		require.NoError(t, err)
		assert.Equal(t, []string{"layouts/own.json"}, listFiles(t, storage, "layouts/"))
	})
}

// newTestLayoutService builds a layout service on a fresh local storage.
func newTestLayoutService(t *testing.T) *LayoutService {
	t.Helper()

	return newLayoutServiceOn(newTestStorage(t))
}

// newLayoutServiceOn builds a layout service with its stores on storage.
func newLayoutServiceOn(storage media.Storage) *LayoutService {
	return NewLayoutService(
		store.NewLayoutStore(storage),
		store.NewFontStore(storage, nil, nil),
		store.NewAssetStore(storage),
	)
}

// testLayout returns a valid layout with one locked full-page slot.
func testLayout(name string) domain.Layout {
	return domain.Layout{
		Name: name,
		Paper: domain.LayoutPaper{
			WidthMM:  100,
			HeightMM: 150,
		},
		Pages: []domain.LayoutPage{
			{
				Elements: []domain.LayoutElement{
					slotElement(1, 0, 0, 1, 1),
				},
			},
		},
		Master: domain.LayoutMaster{
			Elements: []domain.LayoutElement{},
		},
	}
}
