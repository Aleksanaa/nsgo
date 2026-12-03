package tsx_test

import (
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/tsx"
	"github.com/nsgo-dev/nsgo/tsx/internal/prefixtest"
)

func init() {
	tsx.Register("app/prefixed", map[string]core.Node{"Chip": prefixtest.Chip{}, "Badge": prefixtest.Badge{}}, tsx.TypePrefix("Chip"))
}

func TestTypePrefixNamesThePackagesTypes(t *testing.T) {
	d := tsx.Declarations()["types/app/prefixed.d.ts"]
	for _, want := range []string{"export type ChipSize = string;", "theme?: ChipTheme", "export interface ChipTheme {", "export type ChipKind = string;"} {
		if !strings.Contains(d, want) {
			t.Errorf("app/prefixed declares no %q:\n%s", want, d)
		}
	}
	if strings.Contains(d, "ChipChipKind") {
		t.Errorf("a name starting with the prefix took it again:\n%s", d)
	}
}
