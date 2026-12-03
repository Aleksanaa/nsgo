//go:build !(js && wasm && nsgominiprogram)

package miniprogram

import "testing"

func TestCurrentOutsideMiniPrograms(t *testing.T) {
	if got := Current(); got != (Container{}) {
		t.Fatalf("Current() = %+v outside mini programs and mini games, want the zero Container", got)
	}
}
