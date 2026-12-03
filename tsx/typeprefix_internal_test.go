package tsx

import (
	"strings"
	"testing"
)

func TestTypePrefixRejectsASecondPrefix(t *testing.T) {
	const pkg = "example.com/chips"
	registryMu.Lock()
	defer registryMu.Unlock()
	defer delete(typePrefixes, pkg)
	prefixTypes(pkg, "Chip")
	prefixTypes(pkg, "Chip")
	defer func() {
		if r, _ := recover().(string); !strings.Contains(r, `already prefixed "Chip"`) {
			t.Errorf("a second prefix for the package panicked with %q", r)
		}
	}()
	prefixTypes(pkg, "Tag")
}
