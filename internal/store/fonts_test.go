package store

import (
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"

	"github.com/barthjs/photopi/internal/apitest"
	"github.com/barthjs/photopi/internal/apperr"
)

func TestSystemFontDirs(t *testing.T) {
	t.Parallel()

	t.Run("returns absolute folders", func(t *testing.T) {
		t.Parallel()

		dirs := SystemFontDirs()

		require.NotEmpty(t, dirs)
		for _, dir := range dirs {
			assert.True(t, filepath.IsAbs(dir), dir)
		}
	})
}

func TestFontStore_List(t *testing.T) {
	t.Parallel()

	t.Run("returns the fonts sorted by name and skips other files", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()
		f := apitest.Faker(t)
		storage := newTestStorage(t)
		st := NewFontStore(storage, nil, nil)
		require.NoError(t, st.Create(ctx, "zeta.otf", []byte(f.LoremIpsumSentence(4)), false))
		require.NoError(t, st.Create(ctx, "Alpha.TTF", []byte(f.LoremIpsumSentence(4)), false))
		putFile(t, storage, "fonts/notes.txt", []byte{})
		putFile(t, storage, "fonts/nested/deep.ttf", []byte("x"))

		names, err := st.List(ctx)

		require.NoError(t, err)
		assert.Equal(t, []string{"Alpha.TTF", "zeta.otf"}, names)
	})
}

func TestFontStore_SystemFonts(t *testing.T) {
	t.Parallel()

	t.Run("finds the fonts in the folders and their subfolders sorted by family and style", func(t *testing.T) {
		t.Parallel()

		first, second := t.TempDir(), t.TempDir()
		writeFile(t, filepath.Join(first, "nested", "GoRegular.TTF"), goregular.TTF)
		writeFile(t, filepath.Join(second, "GoBold.otf"), gobold.TTF)
		writeFile(t, filepath.Join(second, "copy.ttf"), goregular.TTF)
		writeFile(t, filepath.Join(second, "broken.ttf"), []byte("no font"))
		writeFile(t, filepath.Join(second, "collection.ttc"), gobold.TTF)
		writeFile(t, filepath.Join(second, "notes.txt"), []byte{})
		st := NewFontStore(newTestStorage(t), nil, []string{first, second, filepath.Join(first, "missing")})

		fonts := st.SystemFonts()

		require.Len(t, fonts, 2, "a copy, a broken file, a collection, and other files are left out")
		assert.Equal(t, "system:Go-Bold", fonts[0].Name)
		assert.Equal(t, "Bold", fonts[0].Style)
		assert.Equal(t, "system:GoRegular", fonts[1].Name)
		assert.Equal(t, "Go", fonts[1].Family)
		assert.True(t, fonts[1].System)
		assert.Positive(t, fonts[1].Ascent)
	})
}

func TestFontStore_Get(t *testing.T) {
	t.Parallel()

	t.Run("returns a font of the operating system", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "GoBold.ttf"), gobold.TTF)
		st := NewFontStore(newTestStorage(t), nil, []string{dir})

		data, err := st.Get(t.Context(), "system:Go-Bold")

		require.NoError(t, err)
		assert.Equal(t, gobold.TTF, data)
	})

	t.Run("returns the copy of a system font the system lacks", func(t *testing.T) {
		t.Parallel()

		st := NewFontStore(newTestStorage(t), nil, []string{t.TempDir()})
		require.NoError(t, st.Create(t.Context(), "Go-Bold.ttf", gobold.TTF, false))

		data, err := st.Get(t.Context(), "system:Go-Bold")

		require.NoError(t, err)
		assert.Equal(t, gobold.TTF, data)
	})

	t.Run("returns not found for an unknown font of the operating system", func(t *testing.T) {
		t.Parallel()

		st := NewFontStore(newTestStorage(t), nil, []string{t.TempDir()})

		_, err := st.Get(t.Context(), "system:"+apitest.Faker(t).LetterN(8))

		assert.ErrorIs(t, err, apperr.ErrNotFound)
	})
}

func TestFontStore_SaveCopy(t *testing.T) {
	t.Parallel()

	t.Run("keeps a copy of a system font under its PostScript name", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "GoBold.TTF"), gobold.TTF)
		st := NewFontStore(newTestStorage(t), nil, []string{dir})

		err := st.SaveCopy(t.Context(), "system:Go-Bold")

		require.NoError(t, err)
		names, err := st.List(t.Context())
		require.NoError(t, err)
		assert.Equal(t, []string{"Go-Bold.ttf"}, names)
		exists, err := st.Exists(t.Context(), "system:Go-Bold")
		require.NoError(t, err)
		assert.True(t, exists)
	})

	t.Run("leaves everything as it is for a font the system lacks, a font of the application, or an uploaded font", func(t *testing.T) {
		t.Parallel()

		bundled := fstest.MapFS{
			"GoBold.ttf": {
				Data: gobold.TTF,
			},
		}
		st := NewFontStore(newTestStorage(t), bundled, []string{t.TempDir()})

		require.NoError(t, st.SaveCopy(t.Context(), "system:"+apitest.Faker(t).LetterN(8)))
		require.NoError(t, st.SaveCopy(t.Context(), "system:Go-Bold"))
		require.NoError(t, st.SaveCopy(t.Context(), apitest.Faker(t).LetterN(8)+".ttf"))

		names, err := st.List(t.Context())
		require.NoError(t, err)
		assert.Empty(t, names)
	})
}

func TestFontStore_Create(t *testing.T) {
	t.Parallel()

	t.Run("rejects a name that cannot address a font file", func(t *testing.T) {
		t.Parallel()

		st := NewFontStore(newTestStorage(t), nil, nil)
		names := []string{"font.woff", "font"}
		for _, base := range invalidFileNames(".ttf") {
			names = append(names, base+".ttf")
		}

		for _, name := range names {
			err := st.Create(t.Context(), name, []byte("x"), false)

			assert.ErrorIs(t, err, ErrInvalidName, name)
		}
	})
}

func TestFontStore_Delete(t *testing.T) {
	t.Parallel()

	t.Run("removes the copy of a system font", func(t *testing.T) {
		t.Parallel()

		st := NewFontStore(newTestStorage(t), nil, nil)
		require.NoError(t, st.Create(t.Context(), "Go-Bold.ttf", gobold.TTF, false))

		err := st.Delete(t.Context(), "system:Go-Bold")

		require.NoError(t, err)
		names, err := st.List(t.Context())
		require.NoError(t, err)
		assert.Empty(t, names)
	})
}

func TestCopyName(t *testing.T) {
	t.Parallel()

	t.Run("names the system font of a file named by its PostScript name", func(t *testing.T) {
		t.Parallel()

		name, ok := CopyName("Go-Bold.otf", "Go-Bold")

		assert.True(t, ok)
		assert.Equal(t, "system:Go-Bold", name)
	})

	t.Run("finds no system font for a file of another name", func(t *testing.T) {
		t.Parallel()

		for _, postScriptName := range []string{"Go-Regular", ""} {
			_, ok := CopyName("Go-Bold.ttf", postScriptName)

			assert.False(t, ok, postScriptName)
		}
	})
}
