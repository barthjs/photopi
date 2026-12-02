package share

import (
	"context"
)

// noneProvider is the provider of DriverNone and DriverSelf. It has no destination, so there is nothing to test,
// and an upload is a programming error the caller should have prevented by checking Enabled.
type noneProvider struct{}

// newNoneProvider creates a noneProvider.
func newNoneProvider() noneProvider {
	return noneProvider{}
}

// TestConnection implements Provider. It succeeds, since there is nothing to reach.
func (noneProvider) TestConnection(context.Context) error {
	return nil
}

// Upload implements Provider. It fails with ErrUnsupported.
func (noneProvider) Upload(context.Context, string, []File) (string, error) {
	return "", ErrUnsupported
}
