//go:build darwin

package apple

import (
	"math"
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

func TestNormalizeBatteryLevel(t *testing.T) {
	for _, tc := range []struct {
		name string
		in   float32
		want float32
	}{
		{name: "zero", in: 0, want: 0},
		{name: "mid", in: 0.42, want: 0.42},
		{name: "full", in: 1, want: 1},
		{name: "above one", in: 1.5, want: 1},
		{name: "negative", in: -1, want: -1},
		{name: "small negative", in: -0.01, want: -1},
		{name: "nan", in: float32(math.NaN()), want: -1},
		{name: "pos inf", in: float32(math.Inf(1)), want: -1},
		{name: "neg inf", in: float32(math.Inf(-1)), want: -1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := normalizeBatteryLevel(tc.in); got != tc.want {
				t.Fatalf("normalizeBatteryLevel(%v) = %v, want %v", tc.in, got, tc.want)
			}
		})
	}
}

func TestMacBatteryDesc(t *testing.T) {
	loadBattery()
	cfTrue := kCFBooleanTrueBattery
	cfFalse := uintptr(Global(batteryCoreFoundPath, "kCFBooleanFalse"))
	if cfTrue == 0 || cfFalse == 0 {
		t.Fatal("missing CoreFoundation boolean constants")
	}

	makeDesc := func(entries map[string]any) uintptr {
		t.Helper()
		var keys, vals, owned []uintptr
		for k, v := range entries {
			ck := CFString(k)
			owned = append(owned, ck)
			var cv uintptr
			switch v := v.(type) {
			case bool:
				if v {
					cv = cfTrue
				} else {
					cv = cfFalse
				}
			case int32:
				cv = int32Number(v)
				owned = append(owned, cv)
			case string:
				cv = CFString(v)
				owned = append(owned, cv)
			default:
				t.Fatalf("unsupported test value type %T", v)
			}
			keys = append(keys, ck)
			vals = append(vals, cv)
		}
		dict := dictionary(keys, vals)
		for _, ref := range owned {
			Release(ref)
		}
		return dict
	}

	for _, tc := range []struct {
		name   string
		fields map[string]any
		want   driver.Battery
		wantOK bool
	}{
		{
			name: "charging",
			fields: map[string]any{
				"Type":               "InternalBattery",
				"Is Present":         true,
				"Current Capacity":   int32(42),
				"Max Capacity":       int32(100),
				"Is Charging":        true,
				"Is Charged":         false,
				"Power Source State": "AC Power",
			},
			want:   driver.Battery{Level: 0.42, State: driver.BatteryCharging},
			wantOK: true,
		},
		{
			name: "full",
			fields: map[string]any{
				"Type":               "InternalBattery",
				"Is Present":         true,
				"Current Capacity":   int32(100),
				"Max Capacity":       int32(100),
				"Is Charging":        false,
				"Is Charged":         true,
				"Power Source State": "AC Power",
			},
			want:   driver.Battery{Level: 1, State: driver.BatteryFull},
			wantOK: true,
		},
		{
			name: "not charging on AC",
			fields: map[string]any{
				"Type":               "InternalBattery",
				"Is Present":         true,
				"Current Capacity":   int32(80),
				"Max Capacity":       int32(100),
				"Is Charging":        false,
				"Is Charged":         false,
				"Power Source State": "AC Power",
			},
			want:   driver.Battery{Level: 0.8, State: driver.BatteryFull},
			wantOK: true,
		},
		{
			name: "unplugged",
			fields: map[string]any{
				"Type":               "InternalBattery",
				"Is Present":         true,
				"Current Capacity":   int32(65),
				"Max Capacity":       int32(100),
				"Is Charging":        false,
				"Is Charged":         false,
				"Power Source State": "Battery Power",
			},
			want:   driver.Battery{Level: 0.65, State: driver.BatteryUnplugged},
			wantOK: true,
		},
		{
			name: "missing capacity",
			fields: map[string]any{
				"Type":               "InternalBattery",
				"Is Present":         true,
				"Max Capacity":       int32(100),
				"Is Charging":        false,
				"Power Source State": "Battery Power",
			},
			want:   driver.Battery{Level: -1, State: driver.BatteryUnplugged},
			wantOK: true,
		},
		{
			name: "zero max capacity",
			fields: map[string]any{
				"Type":               "InternalBattery",
				"Is Present":         true,
				"Current Capacity":   int32(50),
				"Max Capacity":       int32(0),
				"Is Charging":        true,
				"Power Source State": "AC Power",
			},
			want:   driver.Battery{Level: -1, State: driver.BatteryCharging},
			wantOK: true,
		},
		{
			name: "clamped capacity above max",
			fields: map[string]any{
				"Type":               "InternalBattery",
				"Is Present":         true,
				"Current Capacity":   int32(120),
				"Max Capacity":       int32(100),
				"Is Charging":        false,
				"Power Source State": "Battery Power",
			},
			want:   driver.Battery{Level: 1, State: driver.BatteryUnplugged},
			wantOK: true,
		},
		{
			name: "not present",
			fields: map[string]any{
				"Type":               "InternalBattery",
				"Is Present":         false,
				"Current Capacity":   int32(50),
				"Max Capacity":       int32(100),
				"Power Source State": "AC Power",
			},
			want:   driver.Battery{},
			wantOK: false,
		},
		{
			name: "ups skipped",
			fields: map[string]any{
				"Type":               "UPS",
				"Is Present":         true,
				"Current Capacity":   int32(90),
				"Max Capacity":       int32(100),
				"Power Source State": "AC Power",
			},
			want:   driver.Battery{},
			wantOK: false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			desc := makeDesc(tc.fields)
			defer Release(desc)
			got, ok := macBatteryDesc(desc)
			if ok != tc.wantOK || got != tc.want {
				t.Fatalf("macBatteryDesc = (%+v, %v), want (%+v, %v)", got, ok, tc.want, tc.wantOK)
			}
		})
	}
}

func TestObserveMacBatteryRemovesHandlerOnStop(t *testing.T) {
	stop := observeMacBattery(func() {})
	batteryHandlersMu.Lock()
	during := len(batteryHandlers)
	batteryHandlersMu.Unlock()
	if during == 0 {
		t.Fatal("handler was not registered")
	}
	stop()
	stop() // idempotent
	batteryHandlersMu.Lock()
	after := len(batteryHandlers)
	batteryHandlersMu.Unlock()
	if after != during-1 {
		t.Fatalf("handler count after stop = %d, want %d", after, during-1)
	}
}

// ProcessBattery reads a level in 0 to 1 (or -1 when unknown) and a known state on a machine with a battery, and reports unknown without one.
func TestProcessBattery(t *testing.T) {
	b := ProcessBattery()
	if b.State == driver.BatteryUnknown {
		return
	}
	if b.Level != -1 && (b.Level < 0 || b.Level > 1) {
		t.Fatalf("level %v outside 0 to 1 or -1", b.Level)
	}
}
