// Package media provides file storage behind a driver-agnostic interface,
// with interchangeable local filesystem and S3-compatible backends.
package media

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"time"
)

// Driver selects the backend that stores the files.
type Driver string

const (
	DriverLocal Driver = "local"
	DriverS3    Driver = "s3"
)

var (
	// ErrInvalidPath is returned when a storage path is empty, absolute, or escapes the root.
	ErrInvalidPath = errors.New("media: invalid storage path")
	// ErrNotFound is returned when no object exists at the requested path.
	ErrNotFound = errors.New("media: object not found")
	// ErrInvalidTTL is returned when a signed URL is requested with a lifetime that is not positive.
	ErrInvalidTTL = errors.New("media: signed URL lifetime must be positive")
)

// defaultCacheControl lets clients keep an object and revalidate it on every use by its ETag or modification time.
const defaultCacheControl = "no-cache"

// Storage abstracts a file storage.
type Storage interface {
	// TestConnection verifies that the storage backend is reachable and usable.
	TestConnection(ctx context.Context) error

	// Exists reports whether an object exists at a path.
	Exists(ctx context.Context, objectPath string) (bool, error)
	// Get opens the object at a path for reading, or returns ErrNotFound.
	// The caller must close the returned reader. Use ReadAll to fetch the full content at once.
	Get(ctx context.Context, objectPath string) (io.ReadCloser, error)
	// Put streams r to the path, creating parent prefixes as needed.
	// size is the number of bytes to write, or -1 when unknown (the backend then streams).
	Put(ctx context.Context, objectPath string, r io.Reader, size int64) error
	// Delete removes the object at a path. Deleting a missing object is not an error.
	Delete(ctx context.Context, objectPath string) error

	// Size returns the size of the object in bytes.
	Size(ctx context.Context, objectPath string) (int64, error)
	// List returns all object paths (relative, slash-separated) starting with the given prefix.
	List(ctx context.Context, prefix string) ([]string, error)

	// Copy duplicates an existing object to a new path.
	Copy(ctx context.Context, src, dest string) error

	// SignedURL returns a URL that serves the object at path for ttl. S3 returns a presigned URL
	// that points to the bucket. The local driver returns a URL below Options.SignedURLBase,
	// which SignedHandler serves once it has checked the signature and the expiry.
	SignedURL(ctx context.Context, objectPath string, ttl time.Duration) (string, error)
}

// objectSource is a driver whose objects the handlers of this package serve.
type objectSource interface {
	// openObject opens the object at a path for a response, or returns ErrNotFound.
	// The caller must close its content.
	openObject(ctx context.Context, objectPath string) (*object, error)
}

// object is an opened object with the metadata that conditional and range requests need.
type object struct {
	content io.ReadSeekCloser
	modTime time.Time
	// etag is the entity tag without quotes, or empty for a driver without one.
	etag string
}

// Options holds the settings of a Storage.
type Options struct {
	Driver         Driver
	LocalPath      string
	S3Endpoint     string
	S3Region       string
	S3Bucket       string
	S3AccessKey    string
	S3SecretKey    string
	S3UsePathStyle bool

	// SignedURLBase is the absolute or root-relative URL prefix of the signed URLs of the local driver,
	// where SignedHandler is mounted.
	SignedURLBase string
	// SigningKey signs the URLs of the local driver, a random key generated at startup if empty.
	SigningKey []byte
}

// Option configures the Storage that New creates and the one that Test checks.
type Option func(*settings)

// settings holds the values that the Option values set.
type settings struct {
	s3Transport  http.RoundTripper
	now          func() time.Time
	cacheControl func(objectPath string) string
}

// WithS3Transport sends the S3 requests through transport instead of the default transport of the client,
// so they can trust a private certificate authority. A nil transport is ignored.
func WithS3Transport(transport http.RoundTripper) Option {
	return func(s *settings) {
		if transport != nil {
			s.s3Transport = transport
		}
	}
}

// WithClock sets the time source of the expiry of the signed URLs of the local driver,
// since S3 checks the expiry on its server. A nil clock is ignored.
func WithClock(now func() time.Time) Option {
	return func(s *settings) {
		if now != nil {
			s.now = now
		}
	}
}

// WithCacheControl sets the policy that returns the Cache-Control header of the object at a storage path,
// which S3 stores with the object. Without a policy or for an empty header,
// clients revalidate the object on every use. A nil policy is ignored.
func WithCacheControl(policy func(objectPath string) string) Option {
	return func(s *settings) {
		if policy != nil {
			s.cacheControl = policy
		}
	}
}

// New creates a Storage for the configured Driver.
func New(options Options, opts ...Option) (Storage, error) {
	s := newSettings(opts)

	switch options.Driver {
	case DriverLocal:
		return newLocalStorage(options, s)
	case DriverS3:
		return newS3Storage(options, s)
	default:
		return nil, fmt.Errorf("media: unknown driver %q", options.Driver)
	}
}

// Test checks that a storage with options would work without changing anything, for settings not saved yet.
func Test(ctx context.Context, options Options, opts ...Option) error {
	s := newSettings(opts)

	switch options.Driver {
	case DriverLocal:
		return testLocalStorage(ctx, options.LocalPath)
	case DriverS3:
		return testS3Storage(ctx, options, s)
	default:
		return fmt.Errorf("media: unknown driver %q", options.Driver)
	}
}

// newSettings applies opts to the default settings.
func newSettings(opts []Option) settings {
	s := settings{
		now: time.Now,
	}
	for _, opt := range opts {
		opt(&s)
	}
	return s
}

// ReadAll fetches the full content stored at a path and closes the reader.
// It is a convenience for callers that need the whole object in memory rather than streaming it.
func ReadAll(ctx context.Context, s Storage, objectPath string) ([]byte, error) {
	reader, err := s.Get(ctx, objectPath)
	if err != nil {
		return nil, err
	}
	defer func() { _ = reader.Close() }()

	data, err := io.ReadAll(reader)
	if err != nil {
		return nil, err
	}
	return data, nil
}

// cacheControlOf returns the Cache-Control header of the object at path under the policy of WithCacheControl.
func cacheControlOf(policy func(objectPath string) string, objectPath string) string {
	if policy == nil {
		return defaultCacheControl
	}
	if header := policy(objectPath); header != "" {
		return header
	}
	return defaultCacheControl
}

// validatePath rejects empty, absolute, or traversal storage paths.
func validatePath(objectPath string) error {
	// A name that only starts with two dots stays inside the root
	cleaned := filepath.Clean(objectPath)
	if cleaned == "." || !filepath.IsLocal(cleaned) {
		return ErrInvalidPath
	}
	return nil
}
