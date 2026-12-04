package web

import (
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestWithSubresourcePolicy(t *testing.T) {
	p := &driver.WebSubresources{Schemes: []string{"data"}}
	meta := subresourcePolicyMeta(p)
	if !strings.Contains(meta, "default-src data:") || !strings.HasPrefix(meta, `<meta http-equiv="Content-Security-Policy"`) {
		t.Fatalf("meta = %q", meta)
	}
	for doc, want := range map[string]string{
		"<!DOCTYPE html><html><img src=x></html>": "<!DOCTYPE html>" + meta + "<html><img src=x></html>",
		"<p>hi</p>": meta + "<p>hi</p>",
	} {
		if got := withSubresourcePolicy(doc, p); got != want {
			t.Errorf("withSubresourcePolicy(%q) = %q, want %q", doc, got, want)
		}
	}
	if got := withSubresourcePolicy("<p>hi</p>", nil); got != "<p>hi</p>" {
		t.Errorf("no policy changed the document: %q", got)
	}
}
