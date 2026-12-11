package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"path"
	"strings"
	"time"

	"github.com/barthjs/photopi/internal/apperr"
	"github.com/barthjs/photopi/internal/domain"
	"github.com/barthjs/photopi/internal/store"
)

// AssetService manages the images the layouts show.
type AssetService struct {
	store   *store.AssetStore
	layouts *store.LayoutStore
}

// NewAssetService creates an AssetService.
func NewAssetService(assets *store.AssetStore, layouts *store.LayoutStore) *AssetService {
	return &AssetService{
		store:   assets,
		layouts: layouts,
	}
}

// List returns all assets with their size, sorted by name. A file that cannot be read as an image is left out.
func (s *AssetService) List(ctx context.Context) ([]domain.Asset, error) {
	names, err := s.store.List(ctx)
	if err != nil {
		return nil, err
	}

	assets := make([]domain.Asset, 0, len(names))
	for _, name := range names {
		data, err := s.store.Get(ctx, name)
		if err != nil {
			return nil, err
		}
		asset, err := assetInfo(name, data)
		if err != nil {
			continue
		}
		assets = append(assets, asset)
	}

	return assets, nil
}

// Get returns the file of the asset with the given name, or apperr.ErrNotFound if it does not exist
// or name cannot address an asset file.
func (s *AssetService) Get(ctx context.Context, name string) ([]byte, error) {
	data, err := s.store.Get(ctx, name)
	if errors.Is(err, store.ErrInvalidName) {
		return nil, apperr.ErrNotFound
	}
	return data, err
}

// Create stores data as an asset under the sanitized filename of the upload with the extension of its format.
// An asset of the same name is only replaced with replace, otherwise it fails with an ExistsError.
// The API has checked that data is a PNG or JPEG image.
func (s *AssetService) Create(ctx context.Context, filename string, data []byte, replace bool) (domain.Asset, error) {
	_, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return domain.Asset{}, apperr.NewValidationError("file", "invalid_format")
	}

	name := sanitizeFilename(filename)
	base := strings.TrimSuffix(name, path.Ext(name))
	if base == "" {
		base = fmt.Sprintf("asset-%d", time.Now().UnixNano())
	}
	extension := ".png"
	if format == "jpeg" {
		extension = ".jpg"
	}
	name = base + extension

	asset, err := assetInfo(name, data)
	if err != nil {
		return domain.Asset{}, apperr.NewValidationError("file", "invalid_format")
	}

	err = s.store.Create(ctx, name, data, replace)
	if errors.Is(err, store.ErrInvalidName) {
		return domain.Asset{}, apperr.NewValidationError("file", "invalid")
	}
	if err != nil {
		return domain.Asset{}, err
	}

	return asset, nil
}

// Delete removes the asset with the given name, or returns apperr.ErrNotFound if it does not exist
// or name cannot address an asset file. An asset that a layout uses fails with an InUseError naming the layouts.
func (s *AssetService) Delete(ctx context.Context, name string) error {
	exists, err := s.store.Exists(ctx, name)
	if errors.Is(err, store.ErrInvalidName) {
		return apperr.ErrNotFound
	}
	if err != nil {
		return err
	}
	if !exists {
		return apperr.ErrNotFound
	}

	if err := checkUnused(ctx, s.layouts, name, domain.Layout.Assets); err != nil {
		return err
	}

	return s.store.Delete(ctx, name)
}

// assetInfo reads the size of an asset from the header of its image.
func assetInfo(name string, data []byte) (domain.Asset, error) {
	config, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return domain.Asset{}, fmt.Errorf("service: reading asset %q: %w", name, err)
	}

	return domain.Asset{
		Name:   name,
		Width:  config.Width,
		Height: config.Height,
	}, nil
}
