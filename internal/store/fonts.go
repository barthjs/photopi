package store

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"

	"github.com/barthjs/photopi/internal/apperr"
	"github.com/barthjs/photopi/internal/domain"
	"github.com/barthjs/photopi/internal/fontinfo"
	"github.com/barthjs/photopi/internal/media"
)

// fontsFolder is the storage folder the uploaded fonts are kept in.
const fontsFolder = "fonts"

// SystemFontPrefix starts the name of a font that comes with the application or with the operating system,
// followed by its PostScript name, so the same font has the same name on every system.
// No file name holds the colon, so no upload takes such a name.
const SystemFontPrefix = "system:"

// systemFontExtensions are the extensions of the font files of the operating system that are offered.
// Collections such as .ttc are left out, since a browser loads only their first font and could not preview the others.
var systemFontExtensions = []string{
	".ttf",
	".otf",
}

// FontStore keeps the uploaded fonts as TTF or OTF files in the storage, named by their file name.
// It offers the fonts that come with the application and those in the font folders of the operating system
// as system fonts, named by SystemFontPrefix and their PostScript name.
// It finds the system fonts once, so a font installed later shows after a restart.
// A font of the operating system can be kept as a copy among the uploaded fonts,
// named by its PostScript name and its extension, which stands in for it on a system that lacks it.
type FontStore struct {
	files      *namedFiles
	bundled    fs.FS
	systemDirs []string

	systemOnce  sync.Once
	systemFonts []domain.Font
	systemFiles map[string]systemFontFile
}

// systemFontFile is the file of a system font in the folder it was found in.
type systemFontFile struct {
	dir     fs.FS
	path    string
	bundled bool
}

// NewFontStore creates a FontStore that offers the fonts in bundled, which come with the application,
// and those in systemDirs, see SystemFontDirs. A nil bundled offers no fonts of the application.
// Of fonts with the same PostScript name, one of bundled wins over one of the operating system.
func NewFontStore(storage media.Storage, bundled fs.FS, systemDirs []string) *FontStore {
	return &FontStore{
		files:      newNamedFiles(storage, fontsFolder, "font", ".ttf", ".otf"),
		bundled:    bundled,
		systemDirs: systemDirs,
	}
}

// SystemFontDirs returns the folders the operating system keeps its fonts and those of the user in.
func SystemFontDirs() []string {
	home, _ := os.UserHomeDir() // without a home folder, only the fonts of the system are offered
	var dirs []string
	switch runtime.GOOS {
	case "windows":
		dirs = []string{
			filepath.Join(cmp.Or(os.Getenv("WINDIR"), `C:\Windows`), "Fonts"),
			filepath.Join(os.Getenv("LOCALAPPDATA"), "Microsoft", "Windows", "Fonts"),
		}
	case "darwin":
		dirs = []string{
			"/System/Library/Fonts",
			"/Library/Fonts",
			filepath.Join(home, "Library", "Fonts"),
		}
	default:
		dirs = []string{
			"/usr/share/fonts",
			"/usr/local/share/fonts",
			filepath.Join(cmp.Or(os.Getenv("XDG_DATA_HOME"), filepath.Join(home, ".local", "share")), "fonts"),
			filepath.Join(home, ".fonts"),
		}
	}
	// A variable that is not set leaves a relative folder, which would search the working directory
	return slices.DeleteFunc(dirs, func(dir string) bool { return !filepath.IsAbs(dir) })
}

// List returns the names of all uploaded fonts, sorted.
func (s *FontStore) List(ctx context.Context) ([]string, error) {
	return s.files.list(ctx)
}

// SystemFonts returns the fonts of the application and of the operating system, sorted by family and style.
func (s *FontStore) SystemFonts() []domain.Font {
	s.systemOnce.Do(s.findSystemFonts)
	return slices.Clone(s.systemFonts)
}

// HasSystemFont reports whether the application or the operating system has the font with the given name.
func (s *FontStore) HasSystemFont(name string) bool {
	s.systemOnce.Do(s.findSystemFonts)
	_, ok := s.systemFiles[name]
	return ok
}

// Get returns the content of the uploaded or system font with the given name,
// for a system font the system lacks the content of its copy, or apperr.ErrNotFound if it does not exist.
// A name that cannot address a font file fails with ErrInvalidName.
func (s *FontStore) Get(ctx context.Context, name string) ([]byte, error) {
	if !strings.HasPrefix(name, SystemFontPrefix) {
		return s.files.get(ctx, name)
	}

	s.systemOnce.Do(s.findSystemFonts)
	file, ok := s.systemFiles[name]
	if !ok {
		copyFile, err := s.copyFile(ctx, name)
		if err != nil {
			return nil, err
		}
		return s.files.get(ctx, copyFile)
	}
	data, err := fs.ReadFile(file.dir, file.path)
	if err != nil {
		return nil, fmt.Errorf("store: reading system font %q: %w", name, err)
	}
	return data, nil
}

// Exists reports whether the uploaded font with the given name exists, or for a system font whether its copy does.
// A name that cannot address a font file fails with ErrInvalidName.
func (s *FontStore) Exists(ctx context.Context, name string) (bool, error) {
	if !strings.HasPrefix(name, SystemFontPrefix) {
		return s.files.exists(ctx, name)
	}
	_, err := s.copyFile(ctx, name)
	if errors.Is(err, apperr.ErrNotFound) {
		return false, nil
	}
	return err == nil, err
}

// SaveCopy keeps a copy of the font of the operating system with the given name among the uploaded fonts,
// unless it is kept already. A name of no system font, of a font the system lacks,
// or of a font that comes with the application, which every installation has, leaves everything as it is.
func (s *FontStore) SaveCopy(ctx context.Context, name string) error {
	if !strings.HasPrefix(name, SystemFontPrefix) {
		return nil
	}
	s.systemOnce.Do(s.findSystemFonts)
	system, ok := s.systemFiles[name]
	if !ok || system.bundled {
		return nil
	}

	file := strings.TrimPrefix(name, SystemFontPrefix) + strings.ToLower(path.Ext(system.path))
	exists, err := s.files.exists(ctx, file)
	// A PostScript name that no file name can hold keeps no copy
	if errors.Is(err, ErrInvalidName) {
		return nil
	}
	if err != nil || exists {
		return err
	}
	data, err := fs.ReadFile(system.dir, system.path)
	if err != nil {
		return fmt.Errorf("store: reading system font %q: %w", name, err)
	}
	// The copy was missing a moment ago, so writing it replaces nothing a user uploaded
	return s.files.create(ctx, file, data, true)
}

// Create writes data as the font with the given name.
// An existing font is only replaced with replace, otherwise it fails with an ExistsError.
// A name that cannot address a font file fails with ErrInvalidName.
func (s *FontStore) Create(ctx context.Context, name string, data []byte, replace bool) error {
	return s.files.create(ctx, name, data, replace)
}

// Delete removes the uploaded font with the given name, or for a system font its copy,
// or returns apperr.ErrNotFound if it does not exist. A name that cannot address a font file fails with ErrInvalidName.
func (s *FontStore) Delete(ctx context.Context, name string) error {
	if !strings.HasPrefix(name, SystemFontPrefix) {
		return s.files.delete(ctx, name)
	}
	file, err := s.copyFile(ctx, name)
	if err != nil {
		return err
	}
	return s.files.delete(ctx, file)
}

// CopyName returns the name of the system font an uploaded font file is the copy of, named by its PostScript name,
// and false for a file of another name.
func CopyName(file, postScriptName string) (string, bool) {
	if postScriptName == "" || strings.TrimSuffix(file, filepath.Ext(file)) != postScriptName {
		return "", false
	}
	return SystemFontPrefix + postScriptName, true
}

// copyFile returns the file name of the copy of the system font with the given name, or apperr.ErrNotFound without one.
func (s *FontStore) copyFile(ctx context.Context, name string) (string, error) {
	base := strings.TrimPrefix(name, SystemFontPrefix)
	for _, extension := range systemFontExtensions {
		exists, err := s.files.exists(ctx, base+extension)
		if errors.Is(err, ErrInvalidName) {
			return "", apperr.ErrNotFound
		}
		if err != nil {
			return "", err
		}
		if exists {
			return base + extension, nil
		}
	}
	return "", apperr.ErrNotFound
}

// findSystemFonts reads the names of the font files that come with the application
// and of those in the system folders and their subfolders. Of fonts with the same PostScript name,
// the first one found wins, so one of the application comes before one of the operating system.
func (s *FontStore) findSystemFonts() {
	s.systemFiles = map[string]systemFontFile{}
	if s.bundled != nil {
		s.addSystemFonts(s.bundled, true)
	}
	for _, dir := range s.systemDirs {
		s.addSystemFonts(os.DirFS(dir), false)
	}
	slices.SortFunc(s.systemFonts, func(a, b domain.Font) int {
		return cmp.Or(cmp.Compare(a.Family, b.Family), cmp.Compare(a.Style, b.Style), cmp.Compare(a.Name, b.Name))
	})
}

// addSystemFonts adds the fonts in dir and its subfolders that no font found before has the PostScript name of.
func (s *FontStore) addSystemFonts(dir fs.FS, bundled bool) {
	// A folder that does not exist or cannot be read offers no fonts
	_ = fs.WalkDir(dir, ".", func(file string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !hasSystemFontExtension(file) {
			return nil //nolint:nilerr // an unreadable entry leaves out its fonts instead of ending the search
		}
		font, ok := readSystemFont(dir, file)
		if !ok {
			return nil
		}
		if _, found := s.systemFiles[font.Name]; !found {
			s.systemFiles[font.Name] = systemFontFile{
				dir:     dir,
				path:    file,
				bundled: bundled,
			}
			s.systemFonts = append(s.systemFonts, font)
		}
		return nil
	})
}

// hasSystemFontExtension reports whether a file has one of the extensions of the offered system fonts.
func hasSystemFontExtension(file string) bool {
	return slices.ContainsFunc(systemFontExtensions, func(extension string) bool {
		return strings.EqualFold(path.Ext(file), extension)
	})
}

// readSystemFont reads the names of a system font file, named by its file when it gives no names,
// and reports false for a file that is no readable font.
func readSystemFont(dir fs.FS, file string) (domain.Font, bool) {
	opened, err := dir.Open(file)
	if err != nil {
		return domain.Font{}, false
	}
	defer func() { _ = opened.Close() }() // a file only read from has nothing to flush

	// The fonts of the operating system can be large, so only the tables the names need are read where the file allows it
	reader, ok := opened.(io.ReaderAt)
	if !ok {
		data, err := io.ReadAll(opened)
		if err != nil {
			return domain.Font{}, false
		}
		reader = bytes.NewReader(data)
	}
	info, err := fontinfo.Read(reader)
	if err != nil {
		return domain.Font{}, false
	}
	base := strings.TrimSuffix(path.Base(file), path.Ext(file))
	return domain.Font{
		Name:    SystemFontPrefix + cmp.Or(info.PostScriptName, base),
		Family:  cmp.Or(info.Family, base),
		Style:   info.Style,
		System:  true,
		Ascent:  info.Ascent,
		Descent: info.Descent,
	}, true
}
