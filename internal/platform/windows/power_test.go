//go:build windows

package windows

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestBatteryOf(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status powerStatus
		want   driver.Battery
	}{
		{name: "charging", status: powerStatus{ac: 1, battery: 8, percent: 42}, want: driver.Battery{Level: 0.42, State: driver.BatteryCharging}},
		{name: "full", status: powerStatus{ac: 1, battery: 1, percent: 100}, want: driver.Battery{Level: 1, State: driver.BatteryFull}},
		{name: "unplugged", status: powerStatus{ac: 0, battery: 1, percent: 73}, want: driver.Battery{Level: 0.73, State: driver.BatteryUnplugged}},
		{name: "no battery", status: powerStatus{ac: 1, battery: 128, percent: 255}, want: driver.Battery{}},
		{name: "unknown percent", status: powerStatus{ac: 0, battery: 1, percent: 255}, want: driver.Battery{Level: -1, State: driver.BatteryUnplugged}},
		{name: "out of range percent", status: powerStatus{ac: 0, battery: 1, percent: 120}, want: driver.Battery{Level: -1, State: driver.BatteryUnplugged}},
		{name: "unknown ac", status: powerStatus{ac: 255, battery: 1, percent: 50}, want: driver.Battery{}},
		{name: "invalid ac", status: powerStatus{ac: 2, battery: 1, percent: 50}, want: driver.Battery{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := batteryOf(tc.status); got != tc.want {
				t.Fatalf("battery %+v, want %+v", got, tc.want)
			}
		})
	}
}
