package store

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/barthjs/photopi/internal/domain"
)

func TestLayoutStore_List(t *testing.T) {
	t.Parallel()

	t.Run("reads layouts written as YAML, JSON, and TOML", func(t *testing.T) {
		t.Parallel()

		storage := newTestStorage(t)
		putFile(t, storage, "layouts/a.yaml", []byte("name: a\npaper:\n  widthMM: 100\n"))
		putFile(t, storage, "layouts/b.yml", []byte("name: b\n"))
		putFile(t, storage, "layouts/c.json", []byte(`{"name": "c"}`))
		putFile(t, storage, "layouts/d.toml", []byte("name = \"d\"\n[paper]\nheightMM = 150\n"))

		layouts, err := NewLayoutStore(storage).List(t.Context())

		require.NoError(t, err)
		names := make([]string, 0, len(layouts))
		for _, layout := range layouts {
			names = append(names, layout.Name)
		}
		assert.Equal(t, []string{"a", "b", "c", "d"}, names)
		assert.InDelta(t, 100, layouts[0].Paper.WidthMM, 0)
		assert.InDelta(t, 150, layouts[3].Paper.HeightMM, 0)
	})

	t.Run("skips other files", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()
		storage := newTestStorage(t)
		st := NewLayoutStore(storage)
		require.NoError(t, st.Save(ctx, "valid", testLayout("valid")))
		putFile(t, storage, "layouts/notes.txt", []byte{})
		putFile(t, storage, "layouts/nested/deep.json", []byte("{}"))
		putFile(t, storage, "other.json", []byte("{}"))

		layouts, err := st.List(ctx)

		require.NoError(t, err)
		assert.Equal(t, []domain.Layout{
			testLayout("valid"),
		}, layouts)
	})

	t.Run("rejects a broken file", func(t *testing.T) {
		t.Parallel()

		storage := newTestStorage(t)
		putFile(t, storage, "layouts/broken.json", []byte("{"))

		_, err := NewLayoutStore(storage).List(t.Context())

		assert.ErrorContains(t, err, "decoding layout")
	})

	t.Run("rejects a layout in several formats", func(t *testing.T) {
		t.Parallel()

		storage := newTestStorage(t)
		putFile(t, storage, "layouts/twice.yaml", []byte("name: twice\n"))
		putFile(t, storage, "layouts/twice.json", []byte(`{"name": "twice"}`))

		layouts, err := NewLayoutStore(storage).List(t.Context())

		assert.ErrorIs(t, err, ErrAmbiguousFile)
		assert.Empty(t, layouts)
	})
}

func TestLayoutStore_Get(t *testing.T) {
	t.Parallel()

	t.Run("rejects a broken file", func(t *testing.T) {
		t.Parallel()

		storage := newTestStorage(t)
		putFile(t, storage, "layouts/broken.json", []byte("{"))

		_, err := NewLayoutStore(storage).Get(t.Context(), "broken")

		assert.ErrorContains(t, err, `decoding layout "broken"`)
	})
}

func TestLayoutStore_Save(t *testing.T) {
	t.Parallel()

	t.Run("writes YAML and replaces the layout in another format", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()
		storage := newTestStorage(t)
		st := NewLayoutStore(storage)
		putFile(t, storage, "layouts/grid.json", []byte(`{"name": "grid"}`))

		err := st.Save(ctx, "grid", testLayout("grid"))

		require.NoError(t, err)
		assert.Equal(t, []string{"layouts/grid.yaml"}, listFiles(t, storage, "layouts/"))
		assert.Contains(t, string(readFile(t, storage, "layouts/grid.yaml")), "widthMM: 100")
		saved, err := st.Get(ctx, "grid")
		require.NoError(t, err)
		assert.Equal(t, testLayout("grid"), *saved)
	})
}

func TestLayoutStore_Delete(t *testing.T) {
	t.Parallel()

	t.Run("removes the layout in every format", func(t *testing.T) {
		t.Parallel()

		storage := newTestStorage(t)
		putFile(t, storage, "layouts/twice.yaml", []byte("name: twice\n"))
		putFile(t, storage, "layouts/twice.toml", []byte("name = \"twice\"\n"))

		err := NewLayoutStore(storage).Delete(t.Context(), "twice")

		require.NoError(t, err)
		assert.Empty(t, listFiles(t, storage, "layouts/"))
	})
}

func TestLayoutStore_Seed(t *testing.T) {
	t.Parallel()

	t.Run("leaves existing layouts alone", func(t *testing.T) {
		t.Parallel()

		storage := newTestStorage(t)
		putFile(t, storage, "layouts/own.json", []byte("{}"))

		err := NewLayoutStore(storage).Seed(t.Context(), []domain.Layout{
			testLayout("a"),
		})

		require.NoError(t, err)
		assert.Equal(t, []string{"layouts/own.json"}, listFiles(t, storage, "layouts/"))
	})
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
					{
						ID:     "slot",
						Kind:   domain.LayoutElementSlot,
						W:      1,
						H:      1,
						Locked: true,
						Slot: &domain.LayoutSlot{
							PhotoIndex: 1,
						},
					},
				},
			},
		},
		Master: domain.LayoutMaster{
			Elements: []domain.LayoutElement{},
		},
	}
}
