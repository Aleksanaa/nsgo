//go:build js && wasm

package miniprogram

import (
	"syscall/js"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestDeviceModelReachesEnvironment(t *testing.T) {
	for _, tc := range []struct {
		model any
		want  string
	}{{"Google Pixel 8", "Google Pixel 8"}, {nil, ""}, {42, ""}} {
		read := js.FuncOf(func(js.Value, []js.Value) any {
			d := map[string]any{
				"safeTop": 0, "safeRight": 0, "safeBottom": 0, "safeLeft": 0,
				"pixelRatio": 2, "fontScale": 1, "language": "en_US",
				"os": "android", "osVersion": "14",
			}
			if tc.model != nil {
				d["deviceModel"] = tc.model
			}
			return d
		})
		s := surface{bridge: js.ValueOf(map[string]any{"device": read}), api: js.ValueOf(map[string]any{}),
			env: driver.Environment{DeviceModel: "Previous phone"}}
		got := s.environment()
		read.Release()
		if got.DeviceModel != tc.want || got.DeviceName != "" {
			t.Errorf("device model %v: identity = %q, %q", tc.model, got.DeviceName, got.DeviceModel)
		}
	}
}

// The runtime's secureRandom on the bridge, set once random.js has seeded crypto.getRandomValues, reaches the environment: WeakRandom where the host had no secure source or none was reported.
func TestSecureRandomReachesEnvironment(t *testing.T) {
	read := js.FuncOf(func(js.Value, []js.Value) any {
		return map[string]any{"safeTop": 0, "safeRight": 0, "safeBottom": 0, "safeLeft": 0, "pixelRatio": 2, "fontScale": 1, "language": "zh_CN", "os": "ios", "osVersion": "17.4"}
	})
	defer read.Release()
	for _, tc := range []struct {
		secure any
		weak   bool
	}{{true, false}, {false, true}, {nil, true}} {
		bridge := map[string]any{"device": read}
		if tc.secure != nil {
			bridge["secureRandom"] = tc.secure
		}
		s := surface{bridge: js.ValueOf(bridge), api: js.ValueOf(map[string]any{}), env: driver.Environment{WeakRandom: !tc.weak}}
		if got := s.environment(); got.WeakRandom != tc.weak {
			t.Errorf("secureRandom %v: WeakRandom = %v, want %v", tc.secure, got.WeakRandom, tc.weak)
		}
	}
}
