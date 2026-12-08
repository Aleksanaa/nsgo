package harmonyos

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestMemoryPressureLevel(t *testing.T) {
	cases := []struct {
		raw  int
		want driver.MemoryPressure
		ok   bool
	}{
		{0, 0, false},
		{1, driver.MemoryPressureWarning, true},
		{2, driver.MemoryPressureCritical, true},
		{3, 0, false},
		{-1, 0, false},
	}
	for _, c := range cases {
		got, ok := memoryPressureLevel(c.raw)
		if got != c.want || ok != c.ok {
			t.Errorf("memoryPressureLevel(%d) = (%v, %v), want (%v, %v)", c.raw, got, ok, c.want, c.ok)
		}
	}
}
