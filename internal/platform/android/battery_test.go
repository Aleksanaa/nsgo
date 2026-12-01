//go:build android || nsgoandroidhost

package android

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestBatteryAt(t *testing.T) {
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
	write("usb/type", "USB\n")
	write("battery/type", "Battery\n")
	write("battery/capacity", "42\n")
	write("battery/status", "Charging\n")
	if got, want := batteryAt(root), (driver.Battery{Level: 0.42, State: driver.BatteryCharging}); got != want {
		t.Fatalf("battery %+v, want %+v", got, want)
	}
}

func TestBatteryAtWithoutBattery(t *testing.T) {
	if got := batteryAt(filepath.Join(t.TempDir(), "missing")); got != (driver.Battery{}) {
		t.Fatalf("battery %+v, want unknown", got)
	}
}

func TestBatteryState(t *testing.T) {
	for status, want := range map[string]driver.BatteryState{
		"Charging":     driver.BatteryCharging,
		"Full":         driver.BatteryFull,
		"Discharging":  driver.BatteryUnplugged,
		"Not charging": driver.BatteryFull,
		"Unknown":      driver.BatteryUnknown,
	} {
		if got := batteryState(status); got != want {
			t.Errorf("%q reads %v, want %v", status, got, want)
		}
	}
}
