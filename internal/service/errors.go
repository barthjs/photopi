package service

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/barthjs/photopi/internal/domain"
	"github.com/barthjs/photopi/internal/store"
)

// ExistsError is returned when a file of the name exists and the call may not replace it.
type ExistsError = store.ExistsError

// InUseError is returned when a file to delete is used by layouts, which it names sorted.
type InUseError struct {
	Layouts []string
}

// Error implements the error interface.
func (e *InUseError) Error() string {
	return "service: in use by the layouts " + strings.Join(e.Layouts, ", ")
}

// checkUnused returns an InUseError naming the layouts whose files, as files returns them, include name.
func checkUnused(ctx context.Context, layouts *store.LayoutStore, name string, files func(domain.Layout) []string) error {
	stored, err := layouts.List(ctx)
	if err != nil {
		return fmt.Errorf("service: listing layouts that may use %q: %w", name, err)
	}

	var users []string
	for _, layout := range stored {
		if slices.Contains(files(layout), name) {
			users = append(users, layout.Name)
		}
	}
	if len(users) > 0 {
		return &InUseError{
			Layouts: users,
		}
	}
	return nil
}
