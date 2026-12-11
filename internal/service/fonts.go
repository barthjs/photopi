package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/barthjs/photopi/internal/apperr"
	"github.com/barthjs/photopi/internal/domain"
	"github.com/barthjs/photopi/internal/fontinfo"
	"github.com/barthjs/photopi/internal/store"
)

// defaultFontFamilies are the families the default font is taken from after FontOptions.DefaultFamily,
// the first one the system has wins, common sans-serif fonts of Windows, macOS, and Linux.
var defaultFontFamilies = []string{
	"Arial",
	"Helvetica",
	"Segoe UI",
	"DejaVu Sans",
	"Liberation Sans",
	"Noto Sans",
}

// regularFontStyles are the names of the upright style of normal weight a family gives.
var regularFontStyles = []string{
	"Regular",
	"Book",
	"Roman",
	"Normal",
}

// fontExtensions are the extensions of the font files an upload may have.
var fontExtensions = []string{
	".ttf",
	".otf",
}

// FontOptions configures a FontService.
type FontOptions struct {
	// DefaultFamily is the family whose regular style is the default font where the fonts hold it,
	// usually one that comes with the application. Empty leaves the default to defaultFontFamilies.
	DefaultFamily string
}

// FontService manages the fonts the texts of the layouts use.
type FontService struct {
	options FontOptions
	store   *store.FontStore
	layouts *store.LayoutStore
}

// NewFontService creates a FontService.
func NewFontService(options FontOptions, fonts *store.FontStore, layouts *store.LayoutStore) *FontService {
	return &FontService{
		options: options,
		store:   fonts,
		layouts: layouts,
	}
}

// List returns the fonts of the application and of the operating system sorted by family and style,
// followed by the uploaded ones sorted by name, with the default font marked.
// An uploaded file that cannot be read as a font is left out.
func (s *FontService) List(ctx context.Context) ([]domain.Font, error) {
	fonts := s.store.SystemFonts()

	names, err := s.store.List(ctx)
	if err != nil {
		return nil, err
	}
	for _, name := range names {
		data, err := s.store.Get(ctx, name)
		if err != nil {
			return nil, err
		}
		info, postScriptName, err := fontInfo(name, data)
		if err != nil {
			continue
		}
		// A copy stands in for its system font only where the system lacks it, and then under its name
		if systemName, ok := store.CopyName(name, postScriptName); ok {
			if s.store.HasSystemFont(systemName) {
				continue
			}
			info.Name = systemName
		}
		fonts = append(fonts, info)
	}

	defaultName := defaultFont(fonts, s.options.DefaultFamily)
	for i := range fonts {
		fonts[i].Default = fonts[i].Name == defaultName
	}
	return fonts, nil
}

// Get returns the file of the font with the given name, or apperr.ErrNotFound if it does not exist
// or name cannot address a font file.
func (s *FontService) Get(ctx context.Context, name string) ([]byte, error) {
	data, err := s.store.Get(ctx, name)
	if errors.Is(err, store.ErrInvalidName) {
		return nil, apperr.ErrNotFound
	}
	return data, err
}

// Create stores data as a font under the sanitized filename of the upload.
// A font of the same name is only replaced with replace, otherwise it fails with an ExistsError.
// The file has to end with .ttf or .otf and be readable as a font, otherwise it fails with a validation error.
func (s *FontService) Create(ctx context.Context, filename string, data []byte, replace bool) (domain.Font, error) {
	name := sanitizeFilename(filename)
	extension := strings.ToLower(path.Ext(name))
	if !containsFold(fontExtensions, extension) {
		return domain.Font{}, apperr.NewValidationError("file", "unsupported_type")
	}
	if strings.TrimSuffix(name, path.Ext(name)) == "" {
		name = fmt.Sprintf("font-%d%s", time.Now().UnixNano(), extension)
	}

	info, _, err := fontInfo(name, data)
	if err != nil {
		return domain.Font{}, apperr.NewValidationError("file", "invalid_format")
	}

	err = s.store.Create(ctx, name, data, replace)
	if errors.Is(err, store.ErrInvalidName) {
		return domain.Font{}, apperr.NewValidationError("file", "invalid")
	}
	if err != nil {
		return domain.Font{}, err
	}

	return info, nil
}

// Delete removes the uploaded font with the given name, or returns apperr.ErrNotFound if it does not exist
// or name cannot address a font file. A font that a layout uses fails with an InUseError naming the layouts.
func (s *FontService) Delete(ctx context.Context, name string) error {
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

	if err := checkUnused(ctx, s.layouts, name, domain.Layout.Fonts); err != nil {
		return err
	}

	return s.store.Delete(ctx, name)
}

// fontInfo reads the family, the style, and the vertical extent of an uploaded font file,
// named by its file name when it names no family, and its PostScript name.
func fontInfo(name string, data []byte) (domain.Font, string, error) {
	parsed, err := fontinfo.Read(bytes.NewReader(data))
	if err != nil {
		return domain.Font{}, "", fmt.Errorf("service: reading font %q: %w", name, err)
	}

	family := parsed.Family
	if family == "" {
		family = strings.TrimSuffix(name, path.Ext(name))
	}
	return domain.Font{
		Name:    name,
		Family:  family,
		Style:   parsed.Style,
		Ascent:  parsed.Ascent,
		Descent: parsed.Descent,
	}, parsed.PostScriptName, nil
}

// defaultFont returns the name of the font a new text starts with and a renderer uses in place of a missing one:
// the regular style of the first of preferred and defaultFontFamilies that fonts hold, else their first regular style,
// else their first font, or an empty string without fonts.
func defaultFont(fonts []domain.Font, preferred string) string {
	regular := func(font domain.Font) bool { return containsFold(regularFontStyles, font.Style) }
	for _, family := range slices.Concat([]string{preferred}, defaultFontFamilies) {
		index := slices.IndexFunc(fonts, func(font domain.Font) bool {
			return strings.EqualFold(font.Family, family) && regular(font)
		})
		if index >= 0 {
			return fonts[index].Name
		}
	}
	if index := slices.IndexFunc(fonts, regular); index >= 0 {
		return fonts[index].Name
	}
	if len(fonts) > 0 {
		return fonts[0].Name
	}
	return ""
}

// containsFold reports whether values holds value, compared without case.
func containsFold(values []string, value string) bool {
	for _, candidate := range values {
		if strings.EqualFold(candidate, value) {
			return true
		}
	}
	return false
}
