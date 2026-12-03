package main

import (
	"testing"

	"github.com/nsgo-dev/nsgo/cmd/nsgo/internal/jsvm"
)

// TestMiniProgramNetworkStatus exercises the runtime's mapping of the host's
// network status and the snapshot Go reads.
func TestMiniProgramNetworkStatus(t *testing.T) {
	vm := jsvm.New()
	vm.Set("module", vm.NewObject())
	vm.Set("require", func(string) jsvm.Value { return vm.NewObject() })
	src, err := miniprogramRuntime.ReadFile("miniprogram/common/nsgo/runtime.js")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := vm.RunString(string(src)); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ event, want string }{
		{`{isConnected: true, networkType: 'wifi'}`, `{"online":true,"expensive":false}`},
		{`{isConnected: true, networkType: 'ethernet'}`, `{"online":true,"expensive":false}`},
		{`{isConnected: true, networkType: '4g'}`, `{"online":true,"expensive":true}`},
		{`{isConnected: false, networkType: 'none'}`, `{"online":false,"expensive":false}`},
		{`{networkType: 'wifi'}`, `{"online":true,"expensive":false}`},
		{`{networkType: 'none'}`, `{"online":false,"expensive":false}`},
		{`{networkType: 'unknown'}`, `undefined`},
		{`{isConnected: true, networkType: 'unknown'}`, `{"online":true,"expensive":false}`},
		{`null`, `undefined`},
	} {
		got, err := vm.RunString(`String(JSON.stringify(module.exports.networkOf(` + tc.event + `)))`)
		if err != nil {
			t.Fatal(err)
		}
		if got.String() != tc.want {
			t.Errorf("%s = %s, want %s", tc.event, got.String(), tc.want)
		}
	}

	const api = `{
  getSystemInfoSync: () => ({windowWidth: 300, windowHeight: 500, screenHeight: 500, screenWidth: 300,
    safeArea: {top: 0, left: 0, right: 300, bottom: 500}, pixelRatio: 2, theme: 'light',
    fontSizeScaleFactor: 1, language: 'en_US', platform: 'ios', system: 'iOS 17.0',
    brand: 'Apple', model: 'iPhone'})
}`
	got, err := vm.RunString(`JSON.stringify(module.exports.device(` + api + `, {online: true, expensive: true}).network)`)
	if err != nil {
		t.Fatal(err)
	}
	if got.String() != `{"online":true,"expensive":true}` {
		t.Errorf("snapshot network = %s", got.String())
	}
	got, err = vm.RunString(`'network' in module.exports.device(` + api + `)`)
	if err != nil {
		t.Fatal(err)
	}
	if got.ToBoolean() {
		t.Error("a snapshot without a network report carries one")
	}
}
