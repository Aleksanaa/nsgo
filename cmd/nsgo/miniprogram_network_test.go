package main

import (
	"testing"

	"github.com/nsgo-dev/nsgo/cmd/nsgo/internal/jsvm"
)

// TestMiniProgramNetworkStatus exercises the runtime's mapping of the host's network status and the snapshot Go reads.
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
		// Alipay's getNetworkType.
		{`{networkAvailable: false, networkType: 'NOTREACHABLE'}`, `{"online":false,"expensive":false}`},
		{`{networkType: 'NOTREACHABLE'}`, `{"online":false,"expensive":false}`},
		{`{networkAvailable: true, networkType: 'WIFI'}`, `{"online":true,"expensive":false}`},
		{`{networkAvailable: true, networkType: 'WWAN'}`, `{"online":true,"expensive":true}`},
		{`{networkAvailable: true, networkType: 'UNKNOWN'}`, `{"online":true,"expensive":false}`},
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

	// followNetwork reads the state at start, follows changes with a device event each, and stops following.
	runJS(t, vm, `function check(condition, message) { if (!condition) throw new Error(message) }
var handlers = {}, sent = [], offed = null
var host = {
  api: {
    getNetworkType(o) { o.success({ networkAvailable: false, networkType: 'NOTREACHABLE' }) },
    offNetworkStatusChange(f) { offed = f },
  },
  on(name, f) { handlers[name] = f },
}
var unfollow = module.exports.followNetwork(host, function () { sent.push(Array.prototype.slice.call(arguments).join()) })
check(JSON.stringify(host.network.state) === '{"online":false,"expensive":false}', 'start state ' + JSON.stringify(host.network.state))
handlers.onNetworkStatusChange({ isConnected: true, networkType: '5g' })
check(JSON.stringify(host.network.state) === '{"online":true,"expensive":true}', 'changed state ' + JSON.stringify(host.network.state))
handlers.onNetworkStatusChange({ networkType: 'unknown' })
check(sent.join('|') === 'device,0|device,0', 'sent ' + sent.join('|'))
unfollow()
check(offed === handlers.onNetworkStatusChange, 'stopping did not unsubscribe')

// A change that arrives before getNetworkType answers keeps its newer state.
var answer = null, late = {}
var slow = { api: { getNetworkType(o) { answer = o.success } }, on(name, f) { late[name] = f } }
module.exports.followNetwork(slow, function () {})
late.onNetworkStatusChange({ isConnected: false, networkType: 'none' })
answer({ networkType: 'wifi' })
check(JSON.stringify(slow.network.state) === '{"online":false,"expensive":false}', 'a late answer replaced ' + JSON.stringify(slow.network.state))`)
}

// TestMiniGameRuntimeFollowsNetwork checks that a mini game's snapshot carries the host's network status and that a change reaches Go as a device event.
func TestMiniGameRuntimeFollowsNetwork(t *testing.T) {
	vm := runRandomModule(t)
	loadMiniGameRuntime(t, vm)
	runJS(t, vm, `check(!('network' in minigame.gameDevice({ getSystemInfoSync: () => ({ windowWidth: 300, windowHeight: 500 }) })), 'a game snapshot without a report carries one')
check(JSON.stringify(minigame.gameDevice({ getSystemInfoSync: () => ({ windowWidth: 300, windowHeight: 500 }) }, { online: false, expensive: false }).network) === '{"online":false,"expensive":false}', 'the game snapshot drops the network')
var handlers = {}, events = [], offed = null
var host = {
  api: {
    getNetworkType(o) { o.success({ isConnected: true, networkType: 'wifi' }) },
    offNetworkStatusChange(f) { offed = f },
  },
  screen: { width: 0, height: 0, getContext() { return { save() {}, restore() {}, fillRect() {} } } },
  loadSubpackage() { return Promise.resolve() },
  instantiate() { return Promise.resolve({ instance: {} }) },
  device() { return { width: 375, height: 812, pixelRatio: 3 } },
  measure() { return 0 }, measureMetrics() { return null },
  random: random.hostSource({ getRandomValues(o) { o.success({ randomValues: new Uint8Array(o.length).fill(7).buffer }) } }),
  setTimeout() { return 1 }, clearTimeout() {},
  requestFrame() { return 1 }, cancelFrame() {},
  on(name, f) { handlers[name] = f },
}
var game = null, failed = null
minigame.start(host).then(function (gm) { game = gm }, function (e) { failed = e })`)
	runJS(t, vm, `if (failed) throw failed
check(game, 'the game did not start')
check(JSON.stringify(host.network.state) === '{"online":true,"expensive":false}', 'start state ' + JSON.stringify(host.network.state))
window.g.nsgoMP.event = function () { events.push(Array.prototype.slice.call(arguments).join()) }
handlers.onNetworkStatusChange({ isConnected: false, networkType: 'none' })
check(JSON.stringify(host.network.state) === '{"online":false,"expensive":false}', 'changed state ' + JSON.stringify(host.network.state))
check(events.join('|') === 'device,0', 'events ' + events.join('|'))
game.stop()
check(offed === handlers.onNetworkStatusChange, 'stopping did not unsubscribe')`)
}
