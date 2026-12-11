package store

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"
	"sync"

	"github.com/barthjs/photopi/internal/apperr"
	"github.com/barthjs/photopi/internal/media"
)

// namedFiles keeps files of one kind in a folder of the storage, keyed by their file name with its extension.
// Only names with one of the extensions address a file, compared without case.
// Every method holds the lock, so a list never sees a file that a concurrent create is still writing.
type namedFiles struct {
	storage    media.Storage
	folder     string
	noun       string
	extensions []string

	mu sync.Mutex
}

// newNamedFiles creates a namedFiles for the files in folder with one of the extensions,
// named by noun in error messages.
func newNamedFiles(storage media.Storage, folder, noun string, extensions ...string) *namedFiles {
	return &namedFiles{
		storage:    storage,
		folder:     folder,
		noun:       noun,
		extensions: extensions,
	}
}

// list returns the names of all files, sorted.
func (f *namedFiles) list(ctx context.Context) ([]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	paths, err := f.storage.List(ctx, f.folder+"/")
	if err != nil {
		return nil, fmt.Errorf("store: listing %ss: %w", f.noun, err)
	}

	names := make([]string, 0, len(paths))
	for _, p := range paths {
		name, found := strings.CutPrefix(p, f.folder+"/")
		if !found {
			continue
		}
		if _, err := f.path(name); err != nil {
			continue
		}
		names = append(names, name)
	}
	slices.Sort(names)

	return names, nil
}

// get returns the content of the file with the given name, apperr.ErrNotFound if it does not exist,
// or ErrInvalidName for a name that cannot address a file.
func (f *namedFiles) get(ctx context.Context, name string) ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	p, err := f.path(name)
	if err != nil {
		return nil, err
	}

	data, err := media.ReadAll(ctx, f.storage, p)
	if err != nil {
		if errors.Is(err, media.ErrNotFound) {
			return nil, apperr.ErrNotFound
		}
		return nil, fmt.Errorf("store: reading %s %q: %w", f.noun, name, err)
	}

	return data, nil
}

// exists reports whether the file with the given name exists, or fails with ErrInvalidName.
func (f *namedFiles) exists(ctx context.Context, name string) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	p, err := f.path(name)
	if err != nil {
		return false, err
	}

	exists, err := f.storage.Exists(ctx, p)
	if err != nil {
		return false, fmt.Errorf("store: checking %s %q: %w", f.noun, name, err)
	}
	return exists, nil
}

// create writes data as the file with the given name, or fails with ErrInvalidName.
// An existing file is only replaced with replace, otherwise it fails with an ExistsError.
func (f *namedFiles) create(ctx context.Context, name string, data []byte, replace bool) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	p, err := f.path(name)
	if err != nil {
		return err
	}

	if !replace {
		exists, err := f.storage.Exists(ctx, p)
		if err != nil {
			return fmt.Errorf("store: checking %s %q: %w", f.noun, name, err)
		}
		if exists {
			return &ExistsError{
				Name: name,
			}
		}
	}

	if err := f.storage.Put(ctx, p, bytes.NewReader(data), int64(len(data))); err != nil {
		return fmt.Errorf("store: saving %s %q: %w", f.noun, name, err)
	}
	return nil
}

// delete removes the file with the given name, returns apperr.ErrNotFound if it does not exist,
// or fails with ErrInvalidName.
func (f *namedFiles) delete(ctx context.Context, name string) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	p, err := f.path(name)
	if err != nil {
		return err
	}

	exists, err := f.storage.Exists(ctx, p)
	if err != nil {
		return fmt.Errorf("store: checking %s %q: %w", f.noun, name, err)
	}
	if !exists {
		return apperr.ErrNotFound
	}

	if err := f.storage.Delete(ctx, p); err != nil {
		return fmt.Errorf("store: deleting %s %q: %w", f.noun, name, err)
	}
	return nil
}

// path returns the storage path of the file with the given name,
// or ErrInvalidName for a name without one of the extensions or one that cannot address a file.
func (f *namedFiles) path(name string) (string, error) {
	extension := path.Ext(name)
	if !slices.ContainsFunc(f.extensions, func(allowed string) bool { return strings.EqualFold(allowed, extension) }) {
		return "", ErrInvalidName
	}
	return filePath(f.folder, strings.TrimSuffix(name, extension), extension)
}
