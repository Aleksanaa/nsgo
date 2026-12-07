//go:build darwin && !ios

package macos

import (
	"testing"
	"unsafe"
)

func TestViewStructSize(t *testing.T) {
	// Guards against re-embedding large value structs (ViewStyle, ViewProps,
	// Event, Transform) directly inside macos.view.
	if got := unsafe.Sizeof(view{}); got > 1024 {
		t.Errorf("macos.view size = %d B, want <= 1024 B", got)
	}
}
