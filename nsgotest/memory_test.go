package nsgotest

import (
	"runtime"
	"testing"
)

func TestProcessMemory(t *testing.T) {
	memory, ok := ProcessMemory()
	switch runtime.GOOS {
	case "darwin", "ios", "linux", "android", "windows":
		if !ok || memory == 0 {
			t.Fatalf("ProcessMemory() = %d, %v; want a reading", memory, ok)
		}
	default:
		if ok || memory != 0 {
			t.Fatalf("ProcessMemory() = %d, %v; want 0, false", memory, ok)
		}
	}
}
