package service

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"path"
	"strings"

	"github.com/barthjs/photopi/internal/apperr"
	"github.com/barthjs/photopi/internal/domain"
	"github.com/barthjs/photopi/internal/i18n"
	"github.com/barthjs/photopi/internal/store"
)

//go:embed layouts/defaults/*.yaml
var defaultLayoutsFS embed.FS

// defaultLayoutExtension is the extension of the built-in layouts, in the format the store writes layouts in.
const defaultLayoutExtension = ".yaml"

const (
	// maxGroupDepth is how deep groups may nest in one another.
	maxGroupDepth = 4
	// boxTolerance lets a box end on the page edge despite the rounding of fractions in the browser.
	boxTolerance = 1e-9
)

// LayoutService manages the print layouts.
type LayoutService struct {
	store  *store.LayoutStore
	fonts  *store.FontStore
	assets *store.AssetStore
}

// NewLayoutService creates a LayoutService.
func NewLayoutService(layouts *store.LayoutStore, fonts *store.FontStore, assets *store.AssetStore) *LayoutService {
	return &LayoutService{
		store:  layouts,
		fonts:  fonts,
		assets: assets,
	}
}

// List returns all layouts, sorted by name.
func (s *LayoutService) List(ctx context.Context) ([]domain.Layout, error) {
	return s.store.List(ctx)
}

// Get returns the layout with the given name, or apperr.ErrNotFound if it does not exist
// or name cannot address a layout file.
func (s *LayoutService) Get(ctx context.Context, name string) (*domain.Layout, error) {
	layout, err := s.store.Get(ctx, name)
	if errors.Is(err, store.ErrInvalidName) {
		return nil, apperr.ErrNotFound
	}
	return layout, err
}

// Save creates or replaces the layout with the given name, which has to match the layout's own name,
// so a stored layout always carries its file name. The Layout rules page of the documentation describes
// the rules it checks, and a violation fails with a validation error of the field.
// Every system font the texts use that the system has is kept as a copy among the uploaded fonts.
func (s *LayoutService) Save(ctx context.Context, name string, layout domain.Layout) error {
	if layout.Name != name {
		return apperr.NewValidationError("name", "invalid")
	}
	if err := s.validate(ctx, layout); err != nil {
		return err
	}
	for _, font := range layout.Fonts() {
		if err := s.fonts.SaveCopy(ctx, font); err != nil {
			return err
		}
	}

	err := s.store.Save(ctx, name, layout)
	if errors.Is(err, store.ErrInvalidName) {
		return apperr.NewValidationError("name", "invalid")
	}
	return err
}

// Delete removes the layout with the given name, or returns apperr.ErrNotFound if it does not exist
// or name cannot address a layout file.
func (s *LayoutService) Delete(ctx context.Context, name string) error {
	err := s.store.Delete(ctx, name)
	if errors.Is(err, store.ErrInvalidName) {
		return apperr.ErrNotFound
	}
	return err
}

// EnsureDefaults stores the built-in layouts with their names translated into locale if no layout is stored yet.
func (s *LayoutService) EnsureDefaults(ctx context.Context, translator *i18n.Bundle, locale string) error {
	entries, err := defaultLayoutsFS.ReadDir("layouts/defaults")
	if err != nil {
		return fmt.Errorf("service: reading embedded default layouts: %w", err)
	}

	layouts := make([]domain.Layout, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || path.Ext(entry.Name()) != defaultLayoutExtension {
			continue
		}

		data, err := defaultLayoutsFS.ReadFile(path.Join("layouts/defaults", entry.Name()))
		if err != nil {
			return fmt.Errorf("service: reading embedded default layout %q: %w", entry.Name(), err)
		}

		var layout domain.Layout
		if err := store.DecodeFile(defaultLayoutExtension, data, &layout); err != nil {
			return fmt.Errorf("service: parsing embedded default layout %q: %w", entry.Name(), err)
		}

		// T returns the key itself when no translation exists, the embedded English name then stays
		key := "layout." + strings.TrimSuffix(entry.Name(), defaultLayoutExtension)
		if translated := translator.T(locale, key, nil); translated != key {
			layout.Name = translated
		}
		layouts = append(layouts, layout)
	}

	if err := s.store.Seed(ctx, layouts); err != nil {
		return fmt.Errorf("service: seeding default layouts: %w", err)
	}

	return nil
}

// validate checks the rules of a layout that span more than one field: every page holds a slot,
// the slots number the photos from 1 without gaps, the master holds no slot, the IDs are unique,
// groups nest at most maxGroupDepth deep, boxes stay on the page, only texts and images turn,
// and images name existing files. A text may name a missing font, which prints in the default font.
func (s *LayoutService) validate(ctx context.Context, layout domain.Layout) error {
	v := layoutValidator{
		ids:    map[string]struct{}{},
		photos: map[int]string{},
		fields: apperr.FieldErrors{},
		assets: map[string][]string{},
	}

	for p, page := range layout.Pages {
		field := fmt.Sprintf("pages[%d]", p)
		if len(page.Slots()) == 0 {
			v.fail(field+".elements", "slot_required")
		}
		v.elements(field+".elements", page.Elements, true)
	}
	v.elements("master.elements", layout.Master.Elements, false)

	// Unique numbers from 1 run without a gap exactly when none exceeds their count
	for index, field := range v.photos {
		if index > len(v.photos) {
			v.fail(field, "photo_index_gap")
		}
	}

	if err := v.references(ctx, v.assets, func(ctx context.Context, name string) (bool, error) {
		exists, err := s.assets.Exists(ctx, name)
		if errors.Is(err, store.ErrInvalidName) {
			return false, nil
		}
		return exists, err
	}); err != nil {
		return err
	}

	if len(v.fields) > 0 {
		return &apperr.ValidationError{
			Fields: v.fields,
		}
	}
	return nil
}

// layoutValidator collects the violations of the rules of a layout.
type layoutValidator struct {
	ids    map[string]struct{}
	photos map[int]string
	fields apperr.FieldErrors
	// assets maps every referenced image to the fields that name it.
	assets  map[string][]string
	inGroup int
}

// elements checks a list of elements and their groups. Slots are allowed on pages, not in the master.
func (v *layoutValidator) elements(field string, elements []domain.LayoutElement, slotsAllowed bool) {
	for i, element := range elements {
		elementField := fmt.Sprintf("%s[%d]", field, i)

		if _, taken := v.ids[element.ID]; taken {
			v.fail(elementField+".id", "unique")
		}
		v.ids[element.ID] = struct{}{}

		// Slots are not turned, since the photo would have to turn with them, and a group turns its children instead
		if (element.Kind == domain.LayoutElementSlot || element.Kind == domain.LayoutElementGroup) && element.RotationDeg != 0 {
			v.fail(elementField+".rotationDeg", "not_rotatable")
		}

		if element.Kind != domain.LayoutElementGroup {
			if element.X+element.W > 1+boxTolerance {
				v.fail(elementField+".w", "on_page")
			}
			if element.Y+element.H > 1+boxTolerance {
				v.fail(elementField+".h", "on_page")
			}
		}

		switch element.Kind {
		case domain.LayoutElementSlot:
			if !slotsAllowed {
				v.fail(elementField+".kind", "slot_in_master")
				continue
			}
			index := element.Slot.PhotoIndex
			if _, taken := v.photos[index]; taken {
				v.fail(elementField+".slot.photoIndex", "unique")
			}
			v.photos[index] = elementField + ".slot.photoIndex"
		case domain.LayoutElementText:
			// A text may name any font, a missing one prints in the default font
		case domain.LayoutElementImage:
			v.assets[element.Image.Asset] = append(v.assets[element.Image.Asset], elementField+".image.asset")
		case domain.LayoutElementGroup:
			if v.inGroup >= maxGroupDepth {
				v.fail(elementField+".group", "max_depth")
				continue
			}
			v.inGroup++
			v.elements(elementField+".group.children", element.Group.Children, slotsAllowed)
			v.inGroup--
		}
	}
}

// references records a violation at every field that names a file exists does not find.
func (v *layoutValidator) references(ctx context.Context, files map[string][]string, exists func(context.Context, string) (bool, error)) error {
	for name, fields := range files {
		found, err := exists(ctx, name)
		if err != nil {
			return fmt.Errorf("service: checking file %q of a layout: %w", name, err)
		}
		if found {
			continue
		}
		for _, field := range fields {
			v.fail(field, "exists")
		}
	}
	return nil
}

// fail records a violation of a field.
func (v *layoutValidator) fail(field, tag string) {
	v.fields[field] = append(v.fields[field], apperr.FieldError{
		Tag: tag,
	})
}
