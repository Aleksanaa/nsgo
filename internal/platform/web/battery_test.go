//go:build js && wasm

package web

import (
	"math"
	"syscall/js"
	"testing"
	"time"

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

// TestWatchBatteryPlainObject checks that a getBattery answering with a
// plain object, as privacy extensions such as AdGuard do, neither panics
// nor is listened to.
func TestWatchBatteryPlainObject(t *testing.T) {
	g := js.Global()
	navigator := g.Get("navigator")
	if !navigator.Truthy() {
		t.Skip("requires a browser")
	}
	original := navigator.Get("getBattery")
	stub := js.FuncOf(func(js.Value, []js.Value) any {
		return g.Get("Promise").Call("resolve", g.Get("Object").New())
	})
	defer stub.Release()
	g.Get("Object").Call("defineProperty", navigator, "getBattery", map[string]any{"value": stub, "configurable": true, "writable": true})
	defer func() {
		if original.Truthy() {
			g.Get("Object").Call("defineProperty", navigator, "getBattery", map[string]any{"value": original, "configurable": true, "writable": true})
		} else {
			g.Get("Reflect").Call("deleteProperty", navigator, "getBattery")
		}
	}()

	s := &surface{}
	s.watchBattery()
	limit := time.Now().Add(3 * time.Second)
	for !s.watch.battery.Truthy() {
		if time.Now().After(limit) {
			t.Fatal("timed out waiting for the battery")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if eventTarget(s.watch.battery) {
		t.Fatal("a plain object is an event target")
	}
	if s.watch.batteryKnown {
		t.Fatal("a battery without a level or charging flag is known")
	}
	s.stopBattery()
}
