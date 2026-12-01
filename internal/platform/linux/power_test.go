//go:build linux && !android

package linux

import (
	"math"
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
	write("00-mouse/type", "Battery\n")
	write("00-mouse/scope", "Device\n")
	write("00-mouse/capacity", "99\n")
	write("00-mouse/status", "Discharging\n")
	write("BAT0/type", "Battery\n")
	write("BAT0/scope", "System\n")
	write("BAT0/capacity", "73\n")
	write("BAT0/status", "Charging\n")
	if got, want := sysfsBattery(root), (driver.Battery{Level: 0.73, State: driver.BatteryCharging}); got != want {
		t.Fatalf("battery %+v, want %+v", got, want)
	}
}

func TestSysfsBatterySkipsPeripheralOnly(t *testing.T) {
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
	write("hidpp_battery_0/type", "Battery\n")
	write("hidpp_battery_0/scope", "Device\n")
	write("hidpp_battery_0/capacity", "85\n")
	write("hidpp_battery_0/status", "Discharging\n")
	if got := sysfsBattery(root); got != (driver.Battery{}) {
		t.Fatalf("peripheral battery reported %+v, want unknown", got)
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

func TestUPowerBattery(t *testing.T) {
	for _, tc := range []struct {
		name    string
		present bool
		state   uint32
		pct     float64
		hasPct  bool
		want    driver.Battery
	}{
		{name: "not present", present: false, state: 1, pct: 50, hasPct: true, want: driver.Battery{}},
		{name: "unknown state returns zero", present: true, state: 0, pct: 50, hasPct: true, want: driver.Battery{}},
		{name: "charging", present: true, state: 1, pct: 42, hasPct: true, want: driver.Battery{Level: 0.42, State: driver.BatteryCharging}},
		{name: "clamped over 100", present: true, state: 4, pct: 120, hasPct: true, want: driver.Battery{Level: 1, State: driver.BatteryFull}},
		{name: "negative percentage", present: true, state: 2, pct: -5, hasPct: true, want: driver.Battery{Level: -1, State: driver.BatteryUnplugged}},
		{name: "nan percentage", present: true, state: 2, pct: math.NaN(), hasPct: true, want: driver.Battery{Level: -1, State: driver.BatteryUnplugged}},
		{name: "missing percentage", present: true, state: 1, hasPct: false, want: driver.Battery{Level: -1, State: driver.BatteryCharging}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := upowerBattery(tc.present, tc.state, tc.pct, tc.hasPct); got != tc.want {
				t.Fatalf("upowerBattery = %+v, want %+v", got, tc.want)
			}
		})
	}
}
