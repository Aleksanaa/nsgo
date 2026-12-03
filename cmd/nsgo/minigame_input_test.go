package main

import (
	"testing"

	"github.com/nsgo-dev/nsgo/cmd/nsgo/internal/jsvm"
)

// startMiniGameWith returns a VM that started the mini game runtime on a stand-in host whose platform APIs are api, a JavaScript expression, with the bridge in bridge, the host's event handlers in handlers and what the bridge sends Go in events.
func startMiniGameWith(t *testing.T, api string) *jsvm.Runtime {
	t.Helper()
	vm := runRandomModule(t)
	loadMiniGameRuntime(t, vm)
	runJS(t, vm, `var handlers = {}, events = [], calls = []
var host = {
  api: `+api+`, screen: { width: 0, height: 0 },
  subpackages() { return [] }, exists() { return false },
  loadSubpackage() { return Promise.resolve() },
  instantiate() { return Promise.resolve({ instance: {} }) },
  device() { return { width: 375, height: 812, pixelRatio: 2 } },
  measure() { return 0 }, measureMetrics() { return null },
  random: random.hostSource({ getRandomValues(o) { o.success({ randomValues: new Uint8Array(o.length).buffer }) } }),
  setTimeout() { return 1 }, clearTimeout() {},
  requestFrame() { return 1 }, cancelFrame() {},
  on(name, f) { handlers[name] = f },
}
var game = null, failed = null
minigame.start(host).then(function (gm) { game = gm }, function (e) { failed = e })`)
	runJS(t, vm, `if (failed) throw failed
check(game, 'the game did not start')
var bridge = window.g.nsgoMP
bridge.event = function () { events.push(JSON.stringify(Array.prototype.slice.call(arguments))) }`)
	t.Cleanup(func() { runJS(t, vm, `game.stop()`) })
	return vm
}

func TestMiniGameRuntimeDrivesTheKeyboardAndLoadsFonts(t *testing.T) {
	vm := startMiniGameWith(t, `{
  showKeyboard(o) { calls.push('show:' + o.defaultValue + ':' + o.maxLength) },
  updateKeyboard(o) { calls.push('update:' + o.value) },
  hideKeyboard(o) { calls.push('hide:' + typeof o) },
  loadFont(path) { calls.push('font:' + path); return path.indexOf('bad') >= 0 ? null : 'wxfont_0' },
}`)
	runJS(t, vm, `bridge.showKeyboard({ defaultValue: 'ab', maxLength: 8 })
bridge.updateKeyboard({ value: 'abc' })
var family = bridge.loadFont('wxfile://usr/nsgo-font-1.ttf')
var bad = bridge.loadFont('wxfile://usr/bad.ttf')
bridge.hideKeyboard()
check(family === 'wxfont_0' && bad === null, 'families ' + family + ', ' + bad)
check(calls.join() === 'show:ab:8,update:abc,font:wxfile://usr/nsgo-font-1.ttf,font:wxfile://usr/bad.ttf,hide:object', 'calls ' + calls.join())
handlers.onKeyboardInput({ value: 'abcd' })
handlers.onKeyboardConfirm({ value: 'abcd' })
handlers.onKeyboardComplete({})
check(events.length === 0, 'keyboard events reached Go within the host call: ' + events.join('|'))`)
	runJS(t, vm, `check(events.join('|') === '["kbinput",0,"abcd"]|["kbconfirm",0,"abcd"]|["kbcomplete",0,""]', 'events ' + events.join('|'))`)
}

// A host that answers hideKeyboard by calling its onKeyboardComplete handler at once reaches Go only after hideKeyboard has returned to Go, which calls it with its lock held.
func TestMiniGameRuntimeForwardsKeyboardEventsAfterTheHostCall(t *testing.T) {
	vm := startMiniGameWith(t, `{
  hideKeyboard(o) { calls.push('hide'); handlers.onKeyboardComplete({ value: 'x' }); calls.push('hidden:' + events.length) },
}`)
	runJS(t, vm, `bridge.hideKeyboard()
check(calls.join() === 'hide,hidden:0', 'calls ' + calls.join())`)
	runJS(t, vm, `check(events.join('|') === '["kbcomplete",0,"x"]', 'events ' + events.join('|'))`)
}

func TestMiniGameRuntimeWithoutFontsOrKeyboard(t *testing.T) {
	vm := startMiniGameWith(t, `{}`)
	runJS(t, vm, `check(bridge.loadFont('wxfile://usr/a.ttf') === null, 'a host without loadFont loaded a font')
bridge.showKeyboard({}); bridge.updateKeyboard({}); bridge.hideKeyboard()`)
}
