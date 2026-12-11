package app

import (
	"io/fs"

	"github.com/barthjs/photopi/internal/media"
	"github.com/barthjs/photopi/internal/store"
)

// Stores holds the stores of the application, all reading from the same file storage.
type Stores struct {
	Asset      *store.AssetStore
	Capture    *store.CaptureStore
	Collage    *store.CollageStore
	Font       *store.FontStore
	Layout     *store.LayoutStore
	Overlay    *store.OverlayStore
	PrintMedia *store.PrintMediaStore
	Run        *store.RunStore
}

// NewStores builds the stores on storage, with the fonts of the application in bundledFonts
// and those of the operating system in systemFontDirs.
func NewStores(storage media.Storage, bundledFonts fs.FS, systemFontDirs []string) Stores {
	runFiles := store.NewRunFileIndex(storage)
	return Stores{
		Asset:      store.NewAssetStore(storage),
		Capture:    store.NewCaptureStore(storage, runFiles),
		Collage:    store.NewCollageStore(storage),
		Font:       store.NewFontStore(storage, bundledFonts, systemFontDirs),
		Layout:     store.NewLayoutStore(storage),
		Overlay:    store.NewOverlayStore(storage),
		PrintMedia: store.NewPrintMediaStore(storage),
		Run:        store.NewRunStore(storage, runFiles),
	}
}
