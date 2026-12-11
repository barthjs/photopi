package store

import (
	"context"

	"github.com/barthjs/photopi/internal/media"
)

// assetsFolder is the storage folder the uploaded images are kept in.
const assetsFolder = "assets"

// AssetStore keeps the uploaded images of the layouts as PNG or JPEG files in the storage, named by their file name.
type AssetStore struct {
	files *namedFiles
}

// NewAssetStore creates an AssetStore.
func NewAssetStore(storage media.Storage) *AssetStore {
	return &AssetStore{
		files: newNamedFiles(storage, assetsFolder, "asset", ".png", ".jpg", ".jpeg"),
	}
}

// List returns the names of all assets, sorted.
func (s *AssetStore) List(ctx context.Context) ([]string, error) {
	return s.files.list(ctx)
}

// Get returns the content of the asset with the given name, or apperr.ErrNotFound if it does not exist.
// A name that cannot address an asset file fails with ErrInvalidName.
func (s *AssetStore) Get(ctx context.Context, name string) ([]byte, error) {
	return s.files.get(ctx, name)
}

// Exists reports whether the asset with the given name exists.
// A name that cannot address an asset file fails with ErrInvalidName.
func (s *AssetStore) Exists(ctx context.Context, name string) (bool, error) {
	return s.files.exists(ctx, name)
}

// Create writes data as the asset with the given name.
// An existing asset is only replaced with replace, otherwise it fails with an ExistsError.
// A name that cannot address an asset file fails with ErrInvalidName.
func (s *AssetStore) Create(ctx context.Context, name string, data []byte, replace bool) error {
	return s.files.create(ctx, name, data, replace)
}

// Delete removes the asset with the given name, or returns apperr.ErrNotFound if it does not exist.
// A name that cannot address an asset file fails with ErrInvalidName.
func (s *AssetStore) Delete(ctx context.Context, name string) error {
	return s.files.delete(ctx, name)
}
