package service

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/goregular"

	"github.com/barthjs/photopi/internal/store"
)

func TestFontService_List(t *testing.T) {
	t.Parallel()

	t.Run("marks the regular style of the default family as the default font", func(t *testing.T) {
		t.Parallel()

		storage := newTestStorage(t)
		bundled := fstest.MapFS{
			"GoRegular.ttf": {
				Data: goregular.TTF,
			},
			"GoMono.ttf": {
				Data: gomono.TTF,
			},
		}
		options := FontOptions{
			DefaultFamily: "Go Mono",
		}
		svc := NewFontService(options, store.NewFontStore(storage, bundled, nil), store.NewLayoutStore(storage))

		fonts, err := svc.List(t.Context())

		require.NoError(t, err)
		require.Len(t, fonts, 2)
		defaults := map[string]bool{}
		for _, font := range fonts {
			defaults[font.Family] = font.Default
		}
		assert.Equal(t, map[string]bool{
			"Go":      false,
			"Go Mono": true,
		}, defaults, "the default family wins over the first regular style")
	})
}
