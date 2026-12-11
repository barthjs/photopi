package store

import (
	"context"
	"errors"

	"github.com/barthjs/photopi/internal/apperr"
	"github.com/barthjs/photopi/internal/domain"
	"github.com/barthjs/photopi/internal/media"
)

const (
	// printerFolder is the storage folder the state of the printer is kept in.
	printerFolder  = "printer"
	printMediaName = "media"
)

// PrintMediaStore keeps the count of the prints on the media roll as a JSON file in the storage.
type PrintMediaStore struct {
	files *dataFiles[domain.PrintMedia]
}

// NewPrintMediaStore creates a PrintMediaStore.
func NewPrintMediaStore(storage media.Storage) *PrintMediaStore {
	return &PrintMediaStore{
		files: newDataFiles[domain.PrintMedia](storage, printerFolder, "print media", extensionJSON),
	}
}

// Get returns the stored count, or a count of zero while none is stored.
func (s *PrintMediaStore) Get(ctx context.Context) (domain.PrintMedia, error) {
	stored, err := s.files.get(ctx, printMediaName)
	if errors.Is(err, apperr.ErrNotFound) {
		return domain.PrintMedia{}, nil
	}
	if err != nil {
		return domain.PrintMedia{}, err
	}
	return *stored, nil
}

// Save replaces the stored count.
func (s *PrintMediaStore) Save(ctx context.Context, printMedia domain.PrintMedia) error {
	return s.files.save(ctx, printMediaName, printMedia)
}
