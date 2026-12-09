package android

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestScrollTargetCapabilityBit(t *testing.T) {
	if capScrollTarget == 0 || capScrollTarget&(capScrollTarget-1) != 0 {
		t.Fatalf("capScrollTarget %d is not a single bit", capScrollTarget)
	}
	if capScrollTarget&(capCompressedETC2|capCompressedASTC|capWideColor) != 0 {
		t.Fatalf("capScrollTarget %d collides with sixth capability bits", capScrollTarget)
	}
	src, err := os.ReadFile(filepath.Join("java", "dev", "oneo", "nsgo", "Protocol.java"))
	if err != nil {
		t.Fatal(err)
	}
	re := regexp.MustCompile(`CAP_SCROLL_TARGET\s*=\s*(\d+)`)
	m := re.FindSubmatch(src)
	if m == nil || string(m[1]) != strconv.Itoa(capScrollTarget) {
		t.Fatalf("Protocol.java CAP_SCROLL_TARGET = %q, want %d", m, capScrollTarget)
	}
}

func TestWriteViewPropsScrollTargetGated(t *testing.T) {
	props := driver.ViewProps{ScrollTarget: 42}
	var legacy, modern writer
	writeViewPropsWith(&legacy, &props, false)
	writeViewPropsWith(&modern, &props, true)
	if len(modern.buf) != len(legacy.buf)+4 {
		t.Fatalf("modern props len = %d, want legacy (%d) + 4", len(modern.buf), len(legacy.buf))
	}
	tail := modern.buf[len(legacy.buf):]
	got := binary.BigEndian.Uint32(tail)
	if got != 42 {
		t.Fatalf("encoded ScrollTarget = %d, want 42", got)
	}
}
