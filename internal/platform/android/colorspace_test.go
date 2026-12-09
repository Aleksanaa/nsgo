package android

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"testing"
)

func TestWideColorCapabilityBit(t *testing.T) {
	if capWideColor == 0 || capWideColor&(capWideColor-1) != 0 {
		t.Fatalf("capWideColor %d is not a single bit", capWideColor)
	}
	if capWideColor&(capCompressedETC2|capCompressedASTC) != 0 {
		t.Fatalf("capWideColor %d collides with sixth capability bits", capWideColor)
	}
	src, err := os.ReadFile(filepath.Join("java", "dev", "oneo", "nsgo", "Protocol.java"))
	if err != nil {
		t.Fatal(err)
	}
	re := regexp.MustCompile(`CAP_WIDE_COLOR\s*=\s*(\d+)`)
	m := re.FindSubmatch(src)
	if m == nil || string(m[1]) != strconv.Itoa(capWideColor) {
		t.Fatalf("Protocol.java CAP_WIDE_COLOR = %q, want %d", m, capWideColor)
	}
}
