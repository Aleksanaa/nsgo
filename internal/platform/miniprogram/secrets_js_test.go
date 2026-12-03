//go:build js && wasm

package miniprogram

import (
	"syscall/js"
	"testing"
)

// TestEncryptedStorageWithoutCanIUse checks that a host without canIUse, as WeChat's mini games document none, stores secrets encrypted when its base library takes the encrypt option, and that a host with canIUse is asked.
func TestEncryptedStorageWithoutCanIUse(t *testing.T) {
	var funcs []js.Func
	t.Cleanup(func() {
		for _, f := range funcs {
			f.Release()
		}
	})
	fn := func(f func([]js.Value) any) js.Func {
		g := js.FuncOf(func(_ js.Value, args []js.Value) any { return f(args) })
		funcs = append(funcs, g)
		return g
	}
	host := func(sdk string, canIUse any) js.Value {
		api := js.Global().Get("Object").New()
		for _, name := range []string{"setStorage", "getStorage", "removeStorage"} {
			api.Set(name, fn(func([]js.Value) any { return nil }))
		}
		if sdk != "" {
			api.Set("getAppBaseInfo", fn(func([]js.Value) any { return map[string]any{"SDKVersion": sdk} }))
		}
		if canIUse != nil {
			api.Set("canIUse", fn(func([]js.Value) any { return canIUse }))
		}
		return api
	}
	for _, tc := range []struct {
		name     string
		api      js.Value
		platform string
		want     bool
	}{
		{"wechat mini game", host("3.6.0", nil), "wechat", true},
		{"wechat at the first version", host("2.21.3", nil), "wechat", true},
		{"wechat too old", host("2.21.2", nil), "wechat", false},
		{"no base info", host("", nil), "wechat", false},
		{"douyin documents no encrypt option", host("3.6.0", nil), "douyin", false},
		{"no platform", host("3.6.0", nil), "", false},
		{"canIUse says yes", host("", true), "", true},
		{"canIUse says no over a new base library", host("3.6.0", false), "wechat", false},
	} {
		if got := supportsEncryptedStorage(tc.api, tc.platform); got != tc.want {
			t.Errorf("%s: supportsEncryptedStorage = %v, want %v", tc.name, got, tc.want)
		}
	}
}
