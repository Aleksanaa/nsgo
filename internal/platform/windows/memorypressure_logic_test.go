package windows

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestWindowsMemoryPressureLevel(t *testing.T) {
	cases := []struct {
		load uint32
		want driver.MemoryPressure
	}{
		{0, driver.MemoryPressureWarning},
		{80, driver.MemoryPressureWarning},
		{94, driver.MemoryPressureWarning},
		{95, driver.MemoryPressureCritical},
		{100, driver.MemoryPressureCritical},
	}
	for _, c := range cases {
		if got := windowsMemoryPressureLevel(c.load); got != c.want {
			t.Errorf("windowsMemoryPressureLevel(%d) = %v, want %v", c.load, got, c.want)
		}
	}
}
