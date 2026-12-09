package windows

import (
	"encoding/binary"
	"testing"
)

func TestDisplayP3ICCProfileStructure(t *testing.T) {
	p := displayP3ICCProfile()
	if len(p) < 128+4 {
		t.Fatalf("ICC profile too small: %d bytes", len(p))
	}
	if got := int(binary.BigEndian.Uint32(p[0:4])); got != len(p) {
		t.Fatalf("ICC header size = %d, want %d", got, len(p))
	}
	if got := string(p[12:16]); got != "mntr" {
		t.Errorf("device class = %q, want mntr", got)
	}
	if got := string(p[16:20]); got != "RGB " {
		t.Errorf("color space = %q, want 'RGB '", got)
	}
	if got := string(p[20:24]); got != "XYZ " {
		t.Errorf("PCS = %q, want 'XYZ '", got)
	}
	if got := string(p[36:40]); got != "acsp" {
		t.Errorf("signature = %q, want acsp", got)
	}
	count := int(binary.BigEndian.Uint32(p[128:132]))
	if count != 9 {
		t.Fatalf("tag count = %d, want 9", count)
	}
	seen := map[string]bool{}
	for i := range count {
		at := 132 + i*12
		sig := string(p[at : at+4])
		off := int(binary.BigEndian.Uint32(p[at+4 : at+8]))
		size := int(binary.BigEndian.Uint32(p[at+8 : at+12]))
		if off%4 != 0 || off+size > len(p) || size < 8 {
			t.Fatalf("tag %q out of bounds or unaligned: off=%d size=%d total=%d", sig, off, size, len(p))
		}
		seen[sig] = true
	}
	for _, want := range []string{"desc", "cprt", "wtpt", "rXYZ", "gXYZ", "bXYZ", "rTRC", "gTRC", "bTRC"} {
		if !seen[want] {
			t.Errorf("missing required ICC tag %q", want)
		}
	}
}
