package service

import (
	"context"
	"embed"
	"encoding/json/v2"
	"errors"
	"fmt"
	"path"
	"strings"

	"github.com/barthjs/photopi/internal/apperr"
	"github.com/barthjs/photopi/internal/domain"
	"github.com/barthjs/photopi/internal/i18n"
	"github.com/barthjs/photopi/internal/store"
)

//go:embed layouts/defaults/*.json
var defaultLayoutsFS embed.FS

const (
	// maxGroupDepth is how deep groups may nest in one another.
	maxGroupDepth = 4
	// boxTolerance lets a box end on the page edge despite the rounding of fractions in the browser.
	boxTolerance = 1e-9
)

// LayoutService manages the print layouts.
type LayoutService struct {
	store *store.LayoutStore
}

// NewLayoutService creates a LayoutService.
func NewLayoutService(layouts *store.LayoutStore) *LayoutService {
	return &LayoutService{
		store: layouts,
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
func (s *LayoutService) Save(ctx context.Context, name string, layout domain.Layout) error {
	if layout.Name != name {
		return apperr.NewValidationError("name", "invalid")
	}
	if err := validateLayout(layout); err != nil {
		return err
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
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}

		data, err := defaultLayoutsFS.ReadFile(path.Join("layouts/defaults", entry.Name()))
		if err != nil {
			return fmt.Errorf("service: reading embedded default layout %q: %w", entry.Name(), err)
		}

		var layout domain.Layout
		if err := json.Unmarshal(data, &layout); err != nil {
			return fmt.Errorf("service: parsing embedded default layout %q: %w", entry.Name(), err)
		}

		// T returns the key itself when no translation exists, the embedded English name then stays
		key := "layout." + strings.TrimSuffix(entry.Name(), ".json")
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

// validateLayout checks the rules of a layout that span more than one field: the slots number the photos
// from 1 without gaps, the IDs are unique, groups nest at most maxGroupDepth deep, and boxes stay on the page.
func validateLayout(layout domain.Layout) error {
	v := layoutValidator{
		ids:    map[string]struct{}{},
		photos: map[int]string{},
		fields: apperr.FieldErrors{},
	}

	for p, page := range layout.Pages {
		v.elements(fmt.Sprintf("pages[%d].elements", p), page.Elements)
	}

	// Unique numbers from 1 run without a gap exactly when none exceeds their count
	for index, field := range v.photos {
		if index > len(v.photos) {
			v.fail(field, "photo_index_gap")
		}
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
	ids     map[string]struct{}
	photos  map[int]string
	fields  apperr.FieldErrors
	inGroup int
}

// elements checks a list of elements and their groups.
func (v *layoutValidator) elements(field string, elements []domain.LayoutElement) {
	for i, element := range elements {
		elementField := fmt.Sprintf("%s[%d]", field, i)

		if _, taken := v.ids[element.ID]; taken {
			v.fail(elementField+".id", "unique")
		}
		v.ids[element.ID] = struct{}{}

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
			index := element.Slot.PhotoIndex
			if _, taken := v.photos[index]; taken {
				v.fail(elementField+".slot.photoIndex", "unique")
			}
			v.photos[index] = elementField + ".slot.photoIndex"
		case domain.LayoutElementGroup:
			if v.inGroup >= maxGroupDepth {
				v.fail(elementField+".group", "max_depth")
				continue
			}
			v.inGroup++
			v.elements(elementField+".group.children", element.Group.Children)
			v.inGroup--
		}
	}
}

// fail records a violation of a field.
func (v *layoutValidator) fail(field, tag string) {
	v.fields[field] = append(v.fields[field], apperr.FieldError{
		Tag: tag,
	})
}
