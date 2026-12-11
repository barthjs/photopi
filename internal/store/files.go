package store

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"
	"sync"

	"github.com/barthjs/photopi/internal/apperr"
	"github.com/barthjs/photopi/internal/media"
)

// maxFileNameBytes is the longest file name common file systems accept, counted in bytes.
const maxFileNameBytes = 255

// reservedFileNames are the device names Windows reserves as file names.
var reservedFileNames = map[string]struct{}{
	"CON":  {},
	"PRN":  {},
	"AUX":  {},
	"NUL":  {},
	"COM1": {},
	"COM2": {},
	"COM3": {},
	"COM4": {},
	"COM5": {},
	"COM6": {},
	"COM7": {},
	"COM8": {},
	"COM9": {},
	"LPT1": {},
	"LPT2": {},
	"LPT3": {},
	"LPT4": {},
	"LPT5": {},
	"LPT6": {},
	"LPT7": {},
	"LPT8": {},
	"LPT9": {},
}

// dataFiles keeps the items of one kind as data files in a folder of the storage, one file per name.
// It reads every format of DecodeFile and writes in the format of its extension, which replaces a file
// of the same name in another format, and a name with files in several formats cannot be read,
// since it would be unclear which one holds the item. Every method holds the lock,
// so a list never reads a file that a concurrent save is still writing.
type dataFiles[T any] struct {
	storage   media.Storage
	folder    string
	noun      string
	extension string

	mu sync.Mutex
}

// newDataFiles creates a dataFiles for the items in folder that writes files with extension,
// named by noun in error messages.
func newDataFiles[T any](storage media.Storage, folder, noun, extension string) *dataFiles[T] {
	return &dataFiles[T]{
		storage:   storage,
		folder:    folder,
		noun:      noun,
		extension: extension,
	}
}

// names returns the names of all items, sorted.
func (f *dataFiles[T]) names(ctx context.Context) ([]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	files, err := f.find(ctx)
	if err != nil {
		return nil, err
	}

	return slices.Sorted(maps.Keys(files)), nil
}

// list returns all items, sorted by the name of their file. A file that cannot be read is left out
// and reported with ErrUnreadableFile, together with the items that could be read.
func (f *dataFiles[T]) list(ctx context.Context) ([]T, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	files, err := f.find(ctx)
	if err != nil {
		return nil, err
	}

	items := make([]T, 0, len(files))
	var unreadable []error
	for _, name := range slices.Sorted(maps.Keys(files)) {
		item, err := f.decode(ctx, name, files[name])
		if err != nil {
			unreadable = append(unreadable, fmt.Errorf("%w: %w", ErrUnreadableFile, err))
			continue
		}
		items = append(items, *item)
	}

	return items, errors.Join(unreadable...)
}

// get returns the item with the given name, apperr.ErrNotFound if it does not exist,
// or ErrInvalidName for a name that cannot address a file.
func (f *dataFiles[T]) get(ctx context.Context, name string) (*T, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	paths, err := f.existing(ctx, name)
	if err != nil {
		return nil, err
	}
	if len(paths) == 0 {
		return nil, apperr.ErrNotFound
	}

	return f.decode(ctx, name, paths)
}

// save writes the item under the given name, replacing an existing one in any format, or fails with ErrInvalidName.
func (f *dataFiles[T]) save(ctx context.Context, name string, item T) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	p, err := filePath(f.folder, name, f.extension)
	if err != nil {
		return err
	}
	others, err := f.existing(ctx, name)
	if err != nil {
		return err
	}

	data, err := encodeFile(f.extension, item)
	if err != nil {
		return fmt.Errorf("store: encoding %s %q: %w", f.noun, name, err)
	}

	if err := f.storage.Put(ctx, p, bytes.NewReader(data), int64(len(data))); err != nil {
		return fmt.Errorf("store: saving %s %q: %w", f.noun, name, err)
	}

	// The file in another format would hold an older state of the item under the same name
	for _, other := range others {
		if other == p {
			continue
		}
		if err := f.storage.Delete(ctx, other); err != nil {
			return fmt.Errorf("store: replacing %s %q: %w", f.noun, name, err)
		}
	}

	return nil
}

// delete removes the item with the given name in every format, returns apperr.ErrNotFound if it does not exist,
// or fails with ErrInvalidName.
func (f *dataFiles[T]) delete(ctx context.Context, name string) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	paths, err := f.existing(ctx, name)
	if err != nil {
		return err
	}
	if len(paths) == 0 {
		return apperr.ErrNotFound
	}

	for _, p := range paths {
		if err := f.storage.Delete(ctx, p); err != nil {
			return fmt.Errorf("store: deleting %s %q: %w", f.noun, name, err)
		}
	}

	return nil
}

// find returns the storage paths of the files in the folder by the name of their item while the caller holds the lock.
func (f *dataFiles[T]) find(ctx context.Context) (map[string][]string, error) {
	paths, err := f.storage.List(ctx, f.folder+"/")
	if err != nil {
		return nil, fmt.Errorf("store: listing %ss: %w", f.noun, err)
	}

	files := make(map[string][]string, len(paths))
	for _, p := range paths {
		for _, extension := range dataExtensions() {
			if name, ok := fileName(f.folder, p, extension); ok {
				files[name] = append(files[name], p)
				break
			}
		}
	}

	return files, nil
}

// existing returns the storage paths of the files of the item with the given name in every format
// while the caller holds the lock, or ErrInvalidName for a name that cannot address a file.
func (f *dataFiles[T]) existing(ctx context.Context, name string) ([]string, error) {
	var paths []string
	for _, extension := range dataExtensions() {
		p, err := filePath(f.folder, name, extension)
		if err != nil {
			return nil, err
		}
		exists, err := f.storage.Exists(ctx, p)
		if err != nil {
			return nil, fmt.Errorf("store: checking %s %q: %w", f.noun, name, err)
		}
		if exists {
			paths = append(paths, p)
		}
	}
	return paths, nil
}

// decode reads the item with the given name from its files while the caller holds the lock,
// and fails with ErrAmbiguousFile if the name has files in several formats.
func (f *dataFiles[T]) decode(ctx context.Context, name string, paths []string) (*T, error) {
	if len(paths) > 1 {
		return nil, fmt.Errorf("%w: %s %q", ErrAmbiguousFile, f.noun, name)
	}

	data, err := media.ReadAll(ctx, f.storage, paths[0])
	if err != nil {
		if errors.Is(err, media.ErrNotFound) {
			return nil, apperr.ErrNotFound
		}
		return nil, fmt.Errorf("store: reading %s %q: %w", f.noun, name, err)
	}

	var item T
	if err := DecodeFile(path.Ext(paths[0]), data, &item); err != nil {
		return nil, fmt.Errorf("store: decoding %s %q: %w", f.noun, name, err)
	}

	return &item, nil
}

// fileName returns the name of the item kept in the file at a storage path, and false for a file the store did not write.
func fileName(folder, p, extension string) (string, bool) {
	base, found := strings.CutPrefix(p, folder+"/")
	if !found {
		return "", false
	}
	name, found := strings.CutSuffix(base, extension)
	if !found {
		return "", false
	}
	if _, err := filePath(folder, name, extension); err != nil {
		return "", false
	}
	return name, true
}

// filePath returns the storage path of the file that keeps the item with the given name in folder,
// or ErrInvalidName for a name that does not address a file directly inside the folder, since fileName only finds those.
// A name that Windows or Linux refuses as a file name is rejected as well, and so is one that would exceed maxFileNameBytes,
// since the file could not be written.
func filePath(folder, name, extension string) (string, error) {
	if strings.TrimSpace(name) == "" || name == "." || name == ".." {
		return "", ErrInvalidName
	}
	// Windows forbids more than Linux, and rejecting it everywhere keeps a stored name valid on every system
	if strings.ContainsFunc(name, forbiddenInFileName) || isReservedFileName(name) {
		return "", ErrInvalidName
	}
	if len(name)+len(extension) > maxFileNameBytes {
		return "", ErrInvalidName
	}
	return folder + "/" + name + extension, nil
}

// forbiddenInFileName reports whether a character cannot appear in a file name on Windows or Linux.
func forbiddenInFileName(r rune) bool {
	return r < 0x20 || r == 0x7F || strings.ContainsRune(`/\<>:"|?*`, r)
}

// isReservedFileName reports whether the part of a name before its first dot names a device on Windows,
// which reserves these names with any extension.
func isReservedFileName(name string) bool {
	base, _, _ := strings.Cut(name, ".")
	_, reserved := reservedFileNames[strings.ToUpper(strings.TrimSpace(base))]
	return reserved
}
