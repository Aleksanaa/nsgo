package main

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/cmd/nsgo/internal/jsvm"
)

// loadMiniProgramRuntimeVM loads runtime.js with real tree.js and deterministic
// stubbed host modules so tests can drive bridge.submit, bridge.tick, setData
// completion callbacks, and start/stop listener registration.
func loadMiniProgramRuntimeVM(t *testing.T, platform string) *jsvm.Runtime {
	t.Helper()
	rtSrc, err := miniprogramRuntime.ReadFile("miniprogram/common/nsgo/runtime.js")
	if err != nil {
		t.Fatal(err)
	}
	treeSrc, err := miniprogramRuntime.ReadFile("miniprogram/common/nsgo/tree.js")
	if err != nil {
		t.Fatal(err)
	}
	vm := jsvm.New()
	vm.Set("console", map[string]any{"log": func() {}, "warn": func() {}, "error": func() {}})
	atlas, err := vm.RunString("(function () {\n" + string(atlasJS) + "\nreturn drawAtlas;\n})()")
	if err != nil {
		t.Fatal(err)
	}
	treeMod, err := vm.RunString("(function () {\nconst module = { exports: {} };\n" + string(treeSrc) + "\nreturn module.exports;\n})()")
	if err != nil {
		t.Fatal(err)
	}
	mod := vm.NewObject()
	vm.Set("module", mod)
	vm.Set("require", func(call jsvm.FunctionCall) jsvm.Value {
		switch call.Argument(0).String() {
		case "./config.js":
			return vm.ToValue(map[string]any{"platform": platform, "wasm": "/nsgo-app/app.wasm.br", "subpackage": "nsgo-app"})
		case "./tree.js":
			return treeMod
		case "./pixels.js":
			return vm.ToValue(map[string]any{"clear": func() {}})
		case "./canvases.js":
			return vm.ToValue(map[string]any{"listen": func() {}, "clear": func() {}, "node": func() any { return nil }})
		case "./signin.js":
			return vm.ToValue(map[string]any{"available": func() bool { return false }, "signIn": func() {}})
		case "./host.js":
			return vm.ToValue(map[string]any{"createHost": func() any { return map[string]any{"apis": 0} }})
		case "./speak.js":
			return vm.ToValue(map[string]any{"createSpeaker": func() any {
				return map[string]any{"available": false, "voices": func() []any { return nil }, "start": func() {}, "stop": func() {}, "close": func() {}}
			}})
		case "./updates.js":
			return vm.ToValue(map[string]any{"updateManager": func() any { return nil }})
		case "./api.js":
			return vm.ToValue(map[string]any{"globalOf": func() any { return nil }, "apiOf": func() any { return nil }})
		case "./atlas.js":
			return atlas
		case "./random.js":
			return randomModule(t, vm)
		case "./wasm_exec.js":
			v, _ := vm.RunString(`(function (g) {
				g.Go = function () {
					this.importObject = {}
					this.run = function () {
						g.nsgoMP.event = function (...args) { g.__events.push(args) }
						g.nsgoMP.ready()
						return new Promise(function () {})
					}
				}
				g.__events = []
				globalThis.__goGlobal = g
			})`)
			return v
		}
		return jsvm.Undefined()
	})
	if _, err := vm.RunString(string(rtSrc)); err != nil {
		t.Fatal(err)
	}
	return vm
}

func TestMiniProgramRuntimeSetDataChunkingAndPacing(t *testing.T) {
	vm := loadMiniProgramRuntimeVM(t, "wechat")
	const script = `
function assert(cond, msg) { if (!cond) throw new Error(msg) }

// Helper to apply mini-program dotted/indexed setData path updates to a plain page state.
function applyPatch(state, patch) {
  for (const key of Object.keys(patch)) {
    const val = JSON.parse(JSON.stringify(patch[key]))
    const parts = key.replace(/\[(\d+)\]/g, '.$1').split('.')
    let cur = state
    for (let i = 0; i < parts.length - 1; i++) {
      const p = /^\d+$/.test(parts[i]) ? Number(parts[i]) : parts[i]
      cur = cur[p]
    }
    const last = parts[parts.length - 1]
    cur[/^\d+$/.test(last) ? Number(last) : last] = val
  }
}

// 1. Oversized multi-key batch splits across ordered chunks under the default 256 KiB budget.
const rt = module.exports
assert(rt.DEFAULT_SETDATA_BUDGET === 256 * 1024, 'default budget = ' + rt.DEFAULT_SETDATA_BUDGET)
const bigMulti = {}
const payload = 'x'.repeat(20 * 1024)
for (let i = 0; i < 20; i++) {
  bigMulti['root.c[' + i + '].s'] = payload
}
const multiChunks = rt.chunkSetData(bigMulti)
assert(multiChunks.length >= 2, 'expected >= 2 chunks for 400 KiB multi-key batch, got ' + multiChunks.length)
let seenKeys = []
for (let i = 0; i < multiChunks.length; i++) {
  const bytes = rt.utf8ByteLength(JSON.stringify(multiChunks[i]))
  assert(bytes <= rt.DEFAULT_SETDATA_BUDGET, 'chunk ' + i + ' exceeded 256 KiB: ' + bytes)
  seenKeys = seenKeys.concat(Object.keys(multiChunks[i]))
}
assert(seenKeys.length === 20, 'expected all 20 keys preserved, got ' + seenKeys.length)
for (let i = 0; i < 20; i++) {
  assert(seenKeys[i] === 'root.c[' + i + '].s', 'chunk key order mismatch at ' + i + ': ' + seenKeys[i])
}

// 2. Oversized single root subtree splits into shallow shell + indexed child chunks
//    without ancestor/descendant path overlap in any chunk, and reconstructs identically.
const bigRoot = { id: 1, k: 'view', f: [0, 0, 375, 812], s: '', a: '', tr: '', p: false, io: false, lp: false, tf: false, tc: false, c: [] }
for (let i = 0; i < 20; i++) {
  bigRoot.c.push({ id: i + 2, k: 'text', f: [0, i * 20, 100, 20], s: 'y'.repeat(20 * 1024), a: '', tr: '', p: false, io: false, lp: false, tf: false, tc: false, c: [] })
}
const rootChunks = rt.chunkSetData({ root: bigRoot })
assert(rootChunks.length >= 3, 'expected >= 3 chunks for oversized root, got ' + rootChunks.length)
assert('root' in rootChunks[0] && Object.keys(rootChunks[0]).length === 1, 'shell chunk should isolate root')
const rebuilt = { root: null }
for (let i = 0; i < rootChunks.length; i++) {
  const bytes = rt.utf8ByteLength(JSON.stringify(rootChunks[i]))
  assert(bytes <= rt.DEFAULT_SETDATA_BUDGET, 'root chunk ' + i + ' exceeded 256 KiB: ' + bytes)
  applyPatch(rebuilt, rootChunks[i])
}
assert(JSON.stringify(rebuilt.root) === JSON.stringify(bigRoot), 'reconstructed root does not match original')

// 3. End-to-end start(): flush() awaits setData(chunk, cb) completion before sending
//    the next chunk or queued batch, coalesces updates submitted while in-flight, and
//    tick() defers frame events until setData drains.
let now = 0, nextTimer = 1, timers = []
const sentChunks = []
const pendingCallbacks = []
const page = {
  data: { root: null, ov: [], back: false },
  setData(patch, cb) {
    sentChunks.push(patch)
    applyPatch(this.data, patch)
    pendingCallbacks.push(cb)
  },
}
const host = {
  api: {},
  setDataBudget: 1024,
  random: (n) => Promise.resolve(new Uint8Array(n).fill(1)),
  loadSubpackage: () => Promise.resolve(),
  instantiate: () => Promise.resolve({ instance: {} }),
  device: () => ({ width: 375, height: 812 }),
  measure: () => 0,
  setTimeout(fn, ms) {
    const id = nextTimer++
    timers.push({ id, at: now + (ms || 0), fn })
    return id
  },
  clearTimeout(id) {
    timers = timers.filter((t) => t.id !== id)
  },
  on() {},
  off() {},
}
function fireTimers(ms) {
  const target = now + ms
  while (true) {
    let idx = -1
    for (let i = 0; i < timers.length; i++) {
      if (timers[i].at <= target && (idx < 0 || timers[i].at < timers[idx].at)) idx = i
    }
    if (idx < 0) break
    const t = timers.splice(idx, 1)[0]
    now = t.at
    t.fn()
  }
  now = target
}

var app = null, startErr = null
rt.start(page, host).then((a) => (app = a), (e) => (startErr = e))
`
	if _, err := vm.RunString(script); err != nil {
		t.Fatal(err)
	}
	if _, err := vm.RunString(`
if (startErr) throw startErr
assert(app, 'runtime did not start')
const mp = globalThis.__goGlobal.nsgoMP

// Submit an initial tree larger than the 1024-byte test budget -> multiple chunks.
const initOps = [['c', 1, 'view'], ['root', 1]]
for (let i = 0; i < 6; i++) {
  initOps.push(['c', i + 2, 'view'], ['i', 1, i + 2, null], ['s', i + 2, 'a'.repeat(300)])
}
mp.submit(JSON.stringify(initOps))
`); err != nil {
		t.Fatal(err)
	}
	// After microtask flush, ONLY chunk 0 must be in-flight.
	if _, err := vm.RunString(`
assert(sentChunks.length === 1, 'expected 1 in-flight chunk before callback, got ' + sentChunks.length)
assert(pendingCallbacks.length === 1, 'expected 1 pending callback')

// Request a frame tick while setData is in-flight; 16ms timer must NOT fire frame yet.
mp.tick()
fireTimers(16)
assert(globalThis.__goGlobal.__events.length === 0, 'tick fired frame while setData was in-flight: ' + JSON.stringify(globalThis.__goGlobal.__events))

// Submit two more batches while chunk 0 is still in-flight; they must wait AND coalesce.
mp.submit(JSON.stringify([['s', 2, 'first-queued']]))
mp.submit(JSON.stringify([['s', 2, 'second-queued']]))
assert(sentChunks.length === 1, 'submit dispatched while previous setData was still in-flight')

// Drain all chunks of the first batch one callback at a time.
const batch1Start = sentChunks.length
let steps = 0
while (pendingCallbacks.length > 0) {
  const cb = pendingCallbacks.shift()
  cb()
  steps++
  // Each callback queues at most 1 next chunk via microtask, settled on next turn.
  break
}
`); err != nil {
		t.Fatal(err)
	}
	// Step through remaining callbacks one VM turn at a time to verify strict 1-in-flight ordering.
	for range 20 {
		v, err := vm.RunString(`
if (pendingCallbacks.length > 1) throw new Error('more than one setData in-flight: ' + pendingCallbacks.length)
if (pendingCallbacks.length === 0) 'done'
else {
  const cb = pendingCallbacks.shift()
  cb()
  'more'
}
`)
		if err != nil {
			t.Fatal(err)
		}
		if v.String() == "done" {
			break
		}
	}
	if _, err := vm.RunString(`
assert(pendingCallbacks.length === 0, 'unsettled callbacks remained')
assert(sentChunks.length >= 4, 'expected chunked init + coalesced follow-up, got ' + sentChunks.length)
// Final page state reflects the coalesced second-queued value, never skipping chunks.
assert(page.data.root && page.data.root.c.length === 6, 'root children count = ' + (page.data.root && page.data.root.c.length))
assert(page.data.root.c[0].s === 'second-queued', 'coalesced style = ' + page.data.root.c[0].s)
// Deferred frame fired once all in-flight setData drained.
assert(JSON.stringify(globalThis.__goGlobal.__events) === '[["frame",0]]', 'deferred frame events = ' + JSON.stringify(globalThis.__goGlobal.__events))
app.stop()
`); err != nil {
		t.Fatal(err)
	}
}

func TestMiniProgramRuntimeStopUnregistersAllListeners(t *testing.T) {
	for _, platform := range []string{"wechat", "alipay"} {
		t.Run(platform, func(t *testing.T) {
			vm := loadMiniProgramRuntimeVM(t, platform)
			const script = `
function assert(cond, msg) { if (!cond) throw new Error(msg) }
const registered = []
const unregistered = []
const apiOff = []
const host = {
  api: {
    getNetworkType(o) { o.success({ isConnected: true, networkType: 'wifi' }) },
    offThemeChange(fn) { apiOff.push(['offThemeChange', fn]) },
  },
  random: (n) => Promise.resolve(new Uint8Array(n).fill(1)),
  loadSubpackage: () => Promise.resolve(),
  instantiate: () => Promise.resolve({ instance: {} }),
  device: () => ({ width: 375, height: 812 }),
  measure: () => 0,
  setTimeout: () => 1,
  clearTimeout: () => {},
  on(name, fn) { registered.push([name, fn]) },
  off(name, fn) { unregistered.push([name, fn]) },
}
var app = null, err = null
module.exports.start({ setData(d, cb) { if (cb) cb() } }, host).then((a) => (app = a), (e) => (err = e))
`
			if _, err := vm.RunString(script); err != nil {
				t.Fatal(err)
			}
			wantCount := 5 // onThemeChange, onWindowResize, onAppShow, onAppHide, onNetworkStatusChange
			if platform == "alipay" {
				wantCount = 6 // + onKeyboardHeightChange
			}
			check := `
if (err) throw err
assert(app, 'start did not settle')
assert(registered.length === ` + string(rune('0'+wantCount)) + `, 'registered count = ' + registered.length + ': ' + registered.map((r) => r[0]).join(','))
assert(unregistered.length === 0, 'unregistered before stop')
app.stop()
assert(unregistered.length === registered.length, 'stop unregistered ' + unregistered.length + ' of ' + registered.length)
for (const [onName, fn] of registered) {
  const wantOff = 'off' + onName.slice(2)
  const matched = unregistered.some(([offName, offFn]) => offName === wantOff && offFn === fn)
  assert(matched, 'missing ' + wantOff + ' for exact handler registered with ' + onName)
}
// Calling stop() a second time is idempotent and does not double-unregister.
app.stop()
assert(unregistered.length === registered.length, 'second stop double-unregistered listeners')
`
			if _, err := vm.RunString(check); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestMiniProgramTreeIncrementalIndexedOps(t *testing.T) {
	apply := runTree(t)
	_ = apply(`[["c",1,"view"],["root",1],["c",2,"view"],["c",3,"view"],["i",1,2,null],["i",1,3,null],["s",2,"a"],["s",3,"b"]]`)

	// 1. Pure append emits root.c[2] without re-serializing unchanged siblings 2 and 3.
	appended := apply(`[["c",4,"view"],["i",1,4,null],["s",4,"c"]]`)
	if k := keys(t, appended); k != "root.c[2]" {
		t.Fatalf("append keys = %q, want root.c[2] (%s)", k, appended)
	}
	if strings.Contains(appended, `"id":2`) || strings.Contains(appended, `"id":3`) {
		t.Fatalf("append re-serialized unchanged siblings: %s", appended)
	}

	// 2. Append + field change on unchanged sibling emits BOTH root.c[3] and root.c[0].s,
	//    while skipping the redundant field path for the newly appended child 5.
	mixed := apply(`[["c",5,"view"],["i",1,5,null],["s",5,"d"],["s",2,"a2"]]`)
	if k := keys(t, mixed); k != "root.c[0].s root.c[3]" {
		t.Fatalf("mixed append keys = %q, want 'root.c[0].s root.c[3]' (%s)", k, mixed)
	}
	if strings.Contains(mixed, `"id":3`) || strings.Contains(mixed, `"id":4`) {
		t.Fatalf("mixed append re-serialized unchanged siblings: %s", mixed)
	}

	// 3. In-place child replacement (same length, only slot 1 changed) emits root.c[1] alone.
	replaced := apply(`[["r",3],["c",6,"view"],["i",1,6,4],["s",6,"b2"]]`)
	if k := keys(t, replaced); k != "root.c[1]" {
		t.Fatalf("replace keys = %q, want root.c[1] (%s)", k, replaced)
	}
	if strings.Contains(replaced, `"id":2`) || strings.Contains(replaced, `"id":4`) || strings.Contains(replaced, `"id":5`) {
		t.Fatalf("replace re-serialized unchanged siblings: %s", replaced)
	}

	// 4. Net-zero structural edit (append + remove in same turn) emits nothing.
	noop := apply(`[["c",7,"view"],["i",1,7,null],["d",7]]`)
	if noop != "{}" {
		t.Fatalf("net-zero structural edit = %s, want {}", noop)
	}

	// 5. Child shrink still emits full root.c so the array length shortens.
	shrunk := apply(`[["d",5]]`)
	if k := keys(t, shrunk); k != "root.c" {
		t.Fatalf("shrink keys = %q, want root.c (%s)", k, shrunk)
	}
	var m map[string][]any
	if err := json.Unmarshal([]byte(shrunk), &m); err != nil {
		t.Fatal(err)
	}
	if len(m["root.c"]) != 3 {
		t.Fatalf("shrunk root.c len = %d, want 3", len(m["root.c"]))
	}
}

func runWeChatNodeVM(t *testing.T) *jsvm.Runtime {
	t.Helper()
	src, err := miniprogramRuntime.ReadFile("miniprogram/wechat/components/nsgo-node/index.js")
	if err != nil {
		t.Fatal(err)
	}
	vm := jsvm.New()
	if _, err := vm.RunString(`
var compDef, now = 0, nextTimer = 1, timers = []
function Component(d) { compDef = d }
function require() { return { attach() {}, detach() {}, run() {} } }
function setTimeout(fn, ms) {
  var id = nextTimer++
  timers.push({ id, at: now + (ms || 0), fn })
  return id
}
function clearTimeout(id) {
  timers = timers.filter(function (t) { return t.id !== id })
}
function advance(ms) {
  var target = now + ms
  while (true) {
    var idx = -1
    for (var i = 0; i < timers.length; i++) {
      if (timers[i].at <= target && (idx < 0 || timers[i].at < timers[idx].at)) idx = i
    }
    if (idx < 0) break
    var t = timers.splice(idx, 1)[0]
    now = t.at
    t.fn()
  }
  now = target
}
`); err != nil {
		t.Fatal(err)
	}
	if _, err := vm.RunString(string(src)); err != nil {
		t.Fatal(err)
	}
	if _, err := vm.RunString(`
function mountNode(node) {
  var sent = []
  var inst = Object.assign({
    data: { node: node },
    triggerEvent: function (_, detail) { sent.push(detail) },
    sent: sent,
  }, compDef.methods)
  inst.detached = compDef.lifetimes.detached
  return inst
}
`); err != nil {
		t.Fatal(err)
	}
	return vm
}

func TestMiniProgramScrollAndTouchCoalescing(t *testing.T) {
	t.Run("wechat", func(t *testing.T) {
		vm := runWeChatNodeVM(t)
		const script = `
function assert(cond, msg) { if (!cond) throw new Error(msg) }
function touch(type, ts, x, y) {
  return { type: type, timeStamp: ts, changedTouches: [{ identifier: 1, pageX: x, pageY: y }], touches: type === 'touchend' ? [] : [{ identifier: 1, pageX: x, pageY: y }] }
}

// 1. Rapid onScroll burst coalesces to leading edge + single trailing edge per 16ms frame.
var sv = mountNode({ id: 10 })
sv.onScroll({ detail: { scrollLeft: 0, scrollTop: 10 } })
sv.onScroll({ detail: { scrollLeft: 0, scrollTop: 20 } })
sv.onScroll({ detail: { scrollLeft: 0, scrollTop: 30 } })
sv.onScroll({ detail: { scrollLeft: 0, scrollTop: 40 } })
assert(JSON.stringify(sv.sent) === '[["scroll",10,0,10]]', 'leading scroll = ' + JSON.stringify(sv.sent))
advance(16)
assert(JSON.stringify(sv.sent) === '[["scroll",10,0,10],["scroll",10,0,40]]', 'coalesced scroll = ' + JSON.stringify(sv.sent))
// A burst ending with dragend flushes pending scroll BEFORE dragend.
sv.sent.length = 0
sv.onScroll({ detail: { scrollLeft: 0, scrollTop: 50 } })
sv.onScroll({ detail: { scrollLeft: 0, scrollTop: 65 } })
sv.onDragEnd()
assert(JSON.stringify(sv.sent) === '[["scroll",10,0,50],["scroll",10,0,65],["dragend",10]]', 'dragend flush = ' + JSON.stringify(sv.sent))
advance(150)
assert(sv.sent[sv.sent.length - 1][0] === 'scrollend', 'scrollend missing: ' + JSON.stringify(sv.sent))

// 2. Rapid touchmove burst coalesces per 16ms frame, deduplicates bubbled copies,
//    and flushes pending touchmove before touchend.
var inner = mountNode({ id: 20 })
var outer = mountNode({ id: 19 })
inner.onTouch(touch('touchstart', 100, 10, 10))
outer.onTouch(touch('touchstart', 100, 10, 10)) // bubbled duplicate
inner.onTouch(touch('touchmove', 102, 12, 12))
outer.onTouch(touch('touchmove', 102, 12, 12)) // bubbled duplicate
inner.onTouch(touch('touchmove', 104, 14, 14))
inner.onTouch(touch('touchmove', 106, 16, 16))
inner.onTouch(touch('touchmove', 108, 18, 18))
assert(outer.sent.length === 0, 'outer received bubbled duplicates: ' + JSON.stringify(outer.sent))
assert(inner.sent.length === 2, 'expected start + leading move only, got ' + JSON.stringify(inner.sent))
// touchend arrives before 16ms expires: flushes latest move (18,18) BEFORE touchend.
inner.onTouch(touch('touchend', 110, 18, 18))
outer.onTouch(touch('touchend', 110, 18, 18))
assert(outer.sent.length === 0, 'outer received bubbled touchend')
assert(inner.sent.length === 4, 'expected start, move1, coalesced move4, end; got ' + JSON.stringify(inner.sent))
assert(inner.sent[2][3] === 1 && inner.sent[2][4][0][1] === 18, 'coalesced move = ' + JSON.stringify(inner.sent[2]))
assert(inner.sent[3][3] === 2, 'touchend phase = ' + JSON.stringify(inner.sent[3]))

// 3. Detached component drops pending scroll without firing after unmount.
var doomed = mountNode({ id: 30 })
doomed.onScroll({ detail: { scrollLeft: 0, scrollTop: 1 } })
doomed.onScroll({ detail: { scrollLeft: 0, scrollTop: 2 } })
doomed.detached()
advance(200)
assert(doomed.sent.length === 1, 'detached node emitted after unmount: ' + JSON.stringify(doomed.sent))
`
		if _, err := vm.RunString(script); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("alipay", func(t *testing.T) {
		vm := runAlipayNodeVM(t)
		const script = `
function assert(cond, msg) { if (!cond) throw new Error(msg) }
var sv = mountNode({ id: 40, k: 'scroll', sc: { h: false, off: false } })
sv.onScroll({ detail: { scrollLeft: 0, scrollTop: 5 } })
sv.onScroll({ detail: { scrollLeft: 0, scrollTop: 15 } })
sv.onScroll({ detail: { scrollLeft: 0, scrollTop: 25 } })
assert(JSON.stringify(sv.sent) === '[["scroll",40,0,5]]', 'alipay leading = ' + JSON.stringify(sv.sent))
advance(16)
assert(JSON.stringify(sv.sent) === '[["scroll",40,0,5],["scroll",40,0,25]]', 'alipay coalesced = ' + JSON.stringify(sv.sent))
`
		if _, err := vm.RunString(script); err != nil {
			t.Fatal(err)
		}
	})
}

func TestMiniProgramAlipayUnlinkSync(t *testing.T) {
	vm := runAPI(t, "alipay", `{
		unlinked: [],
		getFileSystemManager() {
			const self = this
			return {
				readFileSync() {},
				writeFileSync() {},
				unlinkSync(o) { self.unlinked.push(o.filePath) },
			}
		},
	}`)
	v, err := vm.RunString(`api.getFileSystemManager().unlinkSync('https://usr/nsgo-image-1.png'); base.unlinked.join(',')`)
	if err != nil {
		t.Fatal(err)
	}
	if got := v.String(); got != "https://usr/nsgo-image-1.png" {
		t.Fatalf("unlinked = %q, want https://usr/nsgo-image-1.png", got)
	}
}
