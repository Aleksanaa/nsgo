//go:build linux && !android

package linux

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/platform/imageload"
	"github.com/nsgo-dev/nsgo/internal/platform/imageload/imageloadtest"
)

func TestHTTP(t *testing.T) {
	imageloadtest.CheckHTTP(t, httpGet)
	imageloadtest.CheckHTTPNoRedirect(t, httpGetNoRedirect)
	imageloadtest.CheckHTTPNoRedirect(t, func(ctx context.Context, url string, header imageload.Header, progress imageload.Progress) (*imageload.Response, error) {
		return httpGetToFileNoRedirect(ctx, url, header, filepath.Join(t.TempDir(), "out"), progress)
	})
}
