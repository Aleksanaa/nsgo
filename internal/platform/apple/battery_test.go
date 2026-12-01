//go:build darwin

package apple

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestBatteryStateOf(t *testing.T) {
	for state, want := range map[int]driver.BatteryState{
		0: driver.BatteryUnknown,
		1: driver.BatteryUnplugged,
		2: driver.BatteryCharging,
		3: driver.BatteryFull,
		4: driver.BatteryUnknown,
	} {
		if got := batteryStateOf(state); got != want {
			t.Errorf("state %d reads %v, want %v", state, got, want)
		}
	}
}

// ProcessBattery reads a level in 0 to 1 and a known state on a machine with a battery, and reports unknown without one.
func TestProcessBattery(t *testing.T) {
	b := ProcessBattery()
	if b.State == driver.BatteryUnknown {
		return
	}
	if b.Level < 0 || b.Level > 1 {
		t.Fatalf("level %v outside 0 to 1", b.Level)
	}
}
