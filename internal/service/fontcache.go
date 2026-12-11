package service

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/barthjs/photopi/internal/apperr"
	"github.com/barthjs/photopi/internal/collage"
	"github.com/barthjs/photopi/internal/store"
)

// errNoFont reports that neither a font nor any font in place of it is there, so a text cannot be drawn.
var errNoFont = errors.New("service: no font to draw the text")

// fontCache loads every font of one rendering once, and the default font in place of one that is missing.
type fontCache struct {
	defaultFamily string
	store         *store.FontStore

	mu    sync.Mutex
	fonts map[string]*collage.Font
}

// newFontCache creates an empty fontCache that loads from fonts, with defaultFamily as in FontOptions.
func newFontCache(defaultFamily string, fonts *store.FontStore) *fontCache {
	return &fontCache{
		defaultFamily: defaultFamily,
		store:         fonts,
		fonts:         map[string]*collage.Font{},
	}
}

// get returns the font with the given name, loading it on first use.
func (c *fontCache) get(ctx context.Context, name string) (*collage.Font, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if cached, ok := c.fonts[name]; ok {
		return cached, nil
	}

	data, err := c.store.Get(ctx, name)
	if errors.Is(err, apperr.ErrNotFound) || errors.Is(err, store.ErrInvalidName) {
		data, err = c.fallbackData(ctx, name)
	}
	if err != nil {
		return nil, fmt.Errorf("service: loading font %q: %w", name, err)
	}
	parsed, err := collage.ParseFont(data)
	if err != nil {
		return nil, fmt.Errorf("service: reading font %q: %w", name, err)
	}
	c.fonts[name] = parsed
	return parsed, nil
}

// fallbackData returns the file of the default font for the missing font with the given name,
// chosen from the fonts of the application and of the operating system,
// else the first uploaded font, or errNoFont without one.
func (c *fontCache) fallbackData(ctx context.Context, missing string) ([]byte, error) {
	fallback := defaultFont(c.store.SystemFonts(), c.defaultFamily)
	if fallback == "" {
		uploaded, err := c.store.List(ctx)
		if err != nil {
			return nil, err
		}
		if len(uploaded) > 0 {
			fallback = uploaded[0]
		}
	}
	if fallback == "" || fallback == missing {
		return nil, errNoFont
	}
	return c.store.Get(ctx, fallback)
}
