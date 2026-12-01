//go:build js && wasm

package web

import (
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestWebBattery(t *testing.T) {
	for _, tc := range []struct {
		name     string
		level    float64
		charging bool
		known    bool
		want     driver.Battery
	}{
		{name: "charging", level: 0.42, charging: true, known: true, want: driver.Battery{Level: 0.42, State: driver.BatteryCharging}},
		{name: "full", level: 1, charging: true, known: true, want: driver.Battery{Level: 1, State: driver.BatteryFull}},
		{name: "unplugged", level: 0.73, known: true, want: driver.Battery{Level: 0.73, State: driver.BatteryUnplugged}},
		{name: "clamped above one", level: 1.5, charging: true, known: true, want: driver.Battery{Level: 1, State: driver.BatteryFull}},
		{name: "negative level", level: -0.2, known: true, want: driver.Battery{Level: -1, State: driver.BatteryUnplugged}},
		{name: "nan level", level: math.NaN(), charging: true, known: true, want: driver.Battery{Level: -1, State: driver.BatteryCharging}},
		{name: "inf level", level: math.Inf(1), known: true, want: driver.Battery{Level: -1, State: driver.BatteryUnplugged}},
		{name: "unknown", want: driver.Battery{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := webBattery(tc.level, tc.charging, tc.known); got != tc.want {
				t.Fatalf("battery %+v, want %+v", got, tc.want)
			}
		})
	}
}
