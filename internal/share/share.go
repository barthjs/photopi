// Package share uploads files to cloud storage and shares them through a public link,
// behind a driver-agnostic interface, with interchangeable Nextcloud and none backends.
package share

import (
	"context"
	"errors"
	"fmt"
)

// Driver selects the cloud share provider.
type Driver string

const (
	DriverNone      Driver = ""
	DriverNextcloud Driver = "nextcloud"
	DriverSelf      Driver = "self"
)

// ErrUnsupported is returned by the provider of DriverNone and DriverSelf, which has nowhere to upload to.
var ErrUnsupported = errors.New("share: no cloud share provider configured")

// Provider uploads files to a remote storage and shares them.
type Provider interface {
	// TestConnection verifies that the configured destination of the provider is reachable and accepts the credentials.
	TestConnection(ctx context.Context) error
	// Upload uploads files into a remoteFolder, creating it if necessary, and returns a public share URL for that folder.
	Upload(ctx context.Context, remoteFolder string, files []File) (shareURL string, err error)
}

// File is one file of an upload with its name and content.
type File struct {
	Name string
	Data []byte
}

// Options holds the settings of a Provider.
type Options struct {
	Driver            Driver
	NextcloudURL      string
	NextcloudUsername string
	NextcloudPassword string
	NextcloudFolder   string
}

// New creates a Provider for the configured Driver.
func New(options Options) (Provider, error) {
	switch options.Driver {
	case DriverNone, DriverSelf:
		// The application shares the files of DriverSelf itself, so the package has nothing to upload
		return newNoneProvider(), nil
	case DriverNextcloud:
		return newNextcloudProvider(options), nil
	default:
		return nil, fmt.Errorf("share: unknown driver %q", options.Driver)
	}
}

// Enabled reports whether p uploads somewhere, which is false for the provider of DriverNone and DriverSelf.
func Enabled(p Provider) bool {
	_, none := p.(noneProvider)
	return p != nil && !none
}
