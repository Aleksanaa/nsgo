//go:build js && wasm && nsgominiprogram

package miniprogram

import (
	"syscall/js"
	"testing"
)

// TestCurrentInMiniPrograms reads the platform from nsgoMP.host and the kind from the build's tags: MiniGame with nsgominigame, else MiniProgram.
func TestCurrentInMiniPrograms(t *testing.T) {
	old := js.Global().Get("nsgoMP")
	t.Cleanup(func() { js.Global().Set("nsgoMP", old) })
	js.Global().Set("nsgoMP", map[string]any{"host": map[string]any{"platform": "douyin"}})
	if got, want := Current(), (Container{Kind: wantKind, Platform: Douyin}); got != want {
		t.Fatalf("Current() = %+v, want %+v", got, want)
	}
	js.Global().Set("nsgoMP", js.Undefined())
	if got, want := Current(), (Container{Kind: wantKind}); got != want {
		t.Fatalf("Current() without the runtime's bridge = %+v, want %+v", got, want)
	}
}
