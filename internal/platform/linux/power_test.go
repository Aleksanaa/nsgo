//go:build linux && !android

package linux

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestSysfsBattery(t *testing.T) {
	root := t.TempDir()
	write := func(name, content string) {
		t.Helper()
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("AC/type", "Mains\n")
	write("BAT0/type", "Battery\n")
	write("BAT0/capacity", "73\n")
	write("BAT0/status", "Charging\n")
	if got, want := sysfsBattery(root), (driver.Battery{Level: 0.73, State: driver.BatteryCharging}); got != want {
		t.Fatalf("battery %+v, want %+v", got, want)
	}
}

func TestSysfsBatteryWithoutPowerSupply(t *testing.T) {
	if got := sysfsBattery(filepath.Join(t.TempDir(), "missing")); got != (driver.Battery{}) {
		t.Fatalf("battery %+v, want unknown", got)
	}
}

func TestSysfsBatteryState(t *testing.T) {
	for status, want := range map[string]driver.BatteryState{
		"Charging":     driver.BatteryCharging,
		"Full":         driver.BatteryFull,
		"Discharging":  driver.BatteryUnplugged,
		"Not charging": driver.BatteryFull,
		"Unknown":      driver.BatteryUnknown,
	} {
		if got := sysfsBatteryState(status); got != want {
			t.Errorf("%q reads %v, want %v", status, got, want)
		}
	}
}

func TestUPowerState(t *testing.T) {
	for state, want := range map[uint32]driver.BatteryState{
		1: driver.BatteryCharging,
		2: driver.BatteryUnplugged,
		3: driver.BatteryUnplugged,
		4: driver.BatteryFull,
		5: driver.BatteryCharging,
		6: driver.BatteryUnplugged,
		0: driver.BatteryUnknown,
	} {
		if got := upowerState(state); got != want {
			t.Errorf("state %d reads %v, want %v", state, got, want)
		}
	}
}
