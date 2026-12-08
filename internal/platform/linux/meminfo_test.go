package linux

import (
	"math"
	"testing"
)

func TestParseMemInfoGB(t *testing.T) {
	sample := "MemTotal:       16777216 kB\nMemFree:         8388608 kB\n"
	if got := parseMemInfoGB(sample); math.Abs(float64(got-16)) > 0.01 {
		t.Fatalf("parseMemInfoGB = %v, want 16", got)
	}
	if got := parseMemInfoGB("MemFree: 1024 kB\n"); got != 0 {
		t.Fatalf("missing MemTotal = %v, want 0", got)
	}
	if got := parseMemInfoGB("MemTotal: bogus kB\n"); got != 0 {
		t.Fatalf("invalid MemTotal = %v, want 0", got)
	}
}
