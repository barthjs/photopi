package store

import (
	"errors"
	"fmt"
)

var (
	// ErrInvalidName is returned when a name would address a file outside the store's folder
	// or its file name would be longer than a file system accepts.
	ErrInvalidName = errors.New("store: invalid name")
	// ErrUnreadableFile is returned together with the readable items of a list
	// when one of its files cannot be read or decoded, so one broken file does not hide the others.
	ErrUnreadableFile = errors.New("store: unreadable file")
	// ErrAmbiguousFile is returned when an item has files in several formats.
	ErrAmbiguousFile = errors.New("store: item stored in several formats")
)

// ExistsError is returned when a file of the name exists and the call may not replace it.
type ExistsError struct {
	Name string
}

// Error implements the error interface.
func (e *ExistsError) Error() string {
	return fmt.Sprintf("store: %q exists", e.Name)
}
