//go:build darwin

package apple

import (
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/platform/imageload"
	"github.com/nsgo-dev/nsgo/internal/platform/imageload/imageloadtest"
)

func TestHTTP(t *testing.T) {
	imageloadtest.CheckHTTP(t, httpGet)
	imageloadtest.CheckHTTPNoRedirect(t, httpGetNoRedirect)
}

func TestHTTPTimeouts(t *testing.T) {
	cfg := session().Send(sel("configuration"))
	if got := objc.Send[float64](cfg, sel("timeoutIntervalForRequest")); got != imageload.HTTPReadTimeout.Seconds() {
		t.Fatalf("timeoutIntervalForRequest = %v, want %v", got, imageload.HTTPReadTimeout.Seconds())
	}
	if got := objc.Send[float64](cfg, sel("timeoutIntervalForResource")); got != imageload.HTTPResourceTimeout.Seconds() {
		t.Fatalf("timeoutIntervalForResource = %v, want %v", got, imageload.HTTPResourceTimeout.Seconds())
	}
}
