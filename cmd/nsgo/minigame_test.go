package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/cmd/nsgo/internal/jsvm"
)

func TestMiniGameTargetsMapToPlatforms(t *testing.T) {
	for _, target := range miniGameTargets() {
		mg, ok := miniGamePlatformOf(target)
		if !ok || "minigame_"+mg.name != target {
			t.Fatalf("%s maps to %+v", target, mg)
		}
		if mp := mg.miniProgramPlatform(); mp.name != mg.name {
			t.Fatalf("%s opens in %s's developer tool", target, mp.name)
		}
	}
	if _, ok := miniGamePlatformOf("miniprogram_wechat"); ok {
		t.Fatal("a mini program is a mini game")
	}
}

func TestMiniGameSizeLimits(t *testing.T) {
	wechat, _ := miniGamePlatformOf("minigame_wechat")
	douyin, _ := miniGamePlatformOf("minigame_douyin")
	const mb = 1 << 20
	cases := []struct {
		name string
		mg   miniGamePlatform
		z    miniGameSizes
		want string
	}{
		{"fits", wechat, miniGameSizes{main: 3 * mb, module: 20 * mb}, ""},
		{"main", wechat, miniGameSizes{main: 5 * mb, module: mb}, "the main package is"},
		{"wechat module has no subpackage limit", wechat, miniGameSizes{main: mb, module: 25 * mb}, ""},
		{"wechat total", wechat, miniGameSizes{main: mb, module: 20 * mb, subpackages: map[string]int64{"levels": 10 * mb}}, "in all its packages"},
		{"douyin module", douyin, miniGameSizes{main: mb, module: 21 * mb}, "the module's subpackage (nsgo-app)"},
		{"douyin subpackage", douyin, miniGameSizes{main: mb, module: mb, subpackages: map[string]int64{"a": mb, "b": 21 * mb}}, "subpackage b is"},
		{"douyin total", douyin, miniGameSizes{main: mb, module: 15 * mb, subpackages: map[string]int64{"a": 5 * mb}}, "in all its packages"},
	}
	for _, c := range cases {
		err := c.mg.checkSizes(c.z)
		if c.want == "" && err != nil || c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)) {
			t.Errorf("%s: %v, want %q", c.name, err, c.want)
		}
	}
}

// TestMiniGameScreen: nsgo.yaml's minigame.webgl decides the screen when set, what shaderUse found otherwise, and a game on WebGL 2 is told what put it there and how to keep the 2D screen.
func TestMiniGameScreen(t *testing.T) {
	wechat, _ := miniGamePlatformOf("minigame_wechat")
	douyin, _ := miniGamePlatformOf("minigame_douyin")
	const use = "github.com/nsgo-dev/game/pkg/sprite (core.CompileShader)"
	for _, c := range []struct {
		name   string
		mg     miniGamePlatform
		webgl  *bool
		hp     bool
		use    string
		gl     bool
		detail []string
		warn   []string
	}{
		{name: "nothing compiles", mg: wechat},
		{name: "a package compiles", mg: wechat, use: use, gl: true, detail: []string{use}, warn: []string{use, "minigame.webgl: false", "minigame.ios_high_performance"}},
		{name: "high-performance mode", mg: wechat, hp: true, use: use, gl: true, detail: []string{use, "minigame.webgl: false"}},
		{name: "douyin", mg: douyin, use: use, gl: true, detail: []string{use, "minigame.webgl: false"}},
		{name: "forced 2D", mg: wechat, webgl: new(false), use: use, detail: []string{"in 2D", use, "ErrUnsupported"}},
		{name: "forced 2D in high-performance mode", mg: wechat, webgl: new(false), hp: true, use: use, detail: []string{"in 2D"}},
		{name: "forced 2D with nothing to compile", mg: wechat, webgl: new(false)},
		{name: "forced WebGL", mg: wechat, webgl: new(true), gl: true, detail: []string{"minigame.webgl is true"}, warn: []string{"minigame.webgl is true", "minigame.ios_high_performance"}},
		{name: "forced WebGL on douyin", mg: douyin, webgl: new(true), gl: true, detail: []string{"minigame.webgl is true"}},
	} {
		p := &project{}
		p.MiniGame.WebGL, p.MiniGame.IOSHighPerformance = c.webgl, c.hp
		s := c.mg.screen(p, c.use)
		want := minigameTags
		if c.gl {
			want = minigameGPUTags
		}
		if s.gl != c.gl || !slices.Equal(s.tags, want) {
			t.Errorf("%s: gl %v with %v, want %v with %v", c.name, s.gl, s.tags, c.gl, want)
		}
		for _, m := range []struct {
			what, got string
			want      []string
		}{{"detail", s.detail, c.detail}, {"warning", s.warning, c.warn}} {
			if (m.got == "") != (len(m.want) == 0) {
				t.Errorf("%s: %s %q, want one with %q", c.name, m.what, m.got, m.want)
			}
			for _, part := range m.want {
				if !strings.Contains(m.got, part) {
					t.Errorf("%s: %s %q lacks %q", c.name, m.what, m.got, part)
				}
			}
		}
	}
}

func TestMeasureMiniGameSplitsPackages(t *testing.T) {
	dir := t.TempDir()
	write := func(name string, n int) {
		if err := writeFile(filepath.Join(dir, filepath.FromSlash(name)), make([]byte, n)); err != nil {
			t.Fatal(err)
		}
	}
	write("game.js", 100)
	write("resources/a.png", 1000)
	write("nsgo-app/app.wasm.br", 5000)
	write("subpackages/levels/resources/l1.yaml", 300)
	z := measureMiniGame(dir)
	if z.main != 1100 || z.module != 5000 || z.subpackages["levels"] != 300 || z.total() != 6400 {
		t.Fatalf("sizes = %+v", z)
	}
}

func TestMiniGameProject(t *testing.T) {
	for _, target := range miniGameTargets() {
		mg, _ := miniGamePlatformOf(target)
		t.Run(mg.name, func(t *testing.T) {
			dir := t.TempDir()
			p := &project{Dir: t.TempDir(), Name: "Demo", ID: "dev.demo"}
			p.MiniGame.Orientation = "landscape"
			p.MiniGame.IOSHighPerformance = true
			p.MiniProgram.AppID = map[string]string{mg.name: "mp-id"}
			if _, err := writeMiniGame(p, mg, dir, []byte("module"), false); err != nil {
				t.Fatal(err)
			}
			for _, name := range []string{"game.js", "game.json", mg.project, "nsgo/minigame.js", "nsgo/polyfills.js", "nsgo/runtime.js",
				"nsgo/random.js", "nsgo/api.js", "nsgo/atlas.js", "nsgo/wasm_exec.js", "nsgo/config.js", "nsgo-app/app.wasm.br", "nsgo-app/game.js"} {
				if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
					t.Errorf("missing %s", name)
				}
			}
			var game struct {
				Orientation        string `json:"deviceOrientation"`
				IOSHighPerformance *bool  `json:"iOSHighPerformance"`
			}
			data, _ := os.ReadFile(filepath.Join(dir, "game.json"))
			if err := json.Unmarshal(data, &game); err != nil {
				t.Fatal(err)
			}
			subpackages := miniGameSubpackagesOf(t, mg, data)
			if game.Orientation != "landscape" || len(subpackages) != 1 || subpackages[0].Name != "nsgo-app" || subpackages[0].Root != "nsgo-app/" {
				t.Fatalf("game.json = %s", data)
			}
			if (game.IOSHighPerformance != nil) != (mg.name == "wechat") {
				t.Fatalf("iOSHighPerformance on %s: %s", mg.name, data)
			}
			var proj struct {
				AppID       string `json:"appid"`
				CompileType string `json:"compileType"`
			}
			data, _ = os.ReadFile(filepath.Join(dir, mg.project))
			if err := json.Unmarshal(data, &proj); err != nil || proj.CompileType != "game" || proj.AppID != "mp-id" {
				t.Fatalf("%s = %s", mg.project, data)
			}
			if _, from := mg.appID(p, dir); from != appIDMiniProgram {
				t.Fatalf("the mini program's AppID, kept by the last build, came from %d", from)
			}
			// Without any AppID, WeChat's project takes touristappid, which its developer tool refuses for a game, so build says how to get one.
			if w := mg.touristWarning(); (w != "") != (mg.name == "wechat") || (w != "" && (!strings.Contains(w, "minigame.appid.wechat") || !strings.Contains(w, "developers.weixin.qq.com/sandbox"))) {
				t.Fatalf("tourist warning on %s: %q", mg.name, w)
			}
			// The AppID a developer tool wrote into the project wins over the mini program's, which a game never opens with.
			kept := strings.Replace(string(data), `"mp-id"`, `"dev-id"`, 1)
			if err := os.WriteFile(filepath.Join(dir, mg.project), []byte(kept), 0o644); err != nil {
				t.Fatal(err)
			}
			if got, from := mg.appID(p, dir); got != "dev-id" || from != appIDKept {
				t.Fatalf("appID = %q from %d, want the kept dev-id", got, from)
			}
			// A mini game's own AppID wins over both.
			p.MiniGame.AppID = map[string]string{mg.name: "mg-id"}
			if got, from := mg.appID(p, dir); got != "mg-id" || from != appIDMiniGame {
				t.Fatalf("appID = %q from %d", got, from)
			}
			// Written twice, the files do not change.
			before, _ := os.ReadFile(filepath.Join(dir, "game.json"))
			if _, err := writeMiniGame(p, mg, dir, []byte("module"), false); err != nil {
				t.Fatal(err)
			}
			if after, _ := os.ReadFile(filepath.Join(dir, "game.json")); string(after) != string(before) {
				t.Fatalf("game.json changed:\n%s\n%s", before, after)
			}
		})
	}
}

// loadMiniGameRuntime runs minigame.js in vm with the runtime files it requires: runtime.js, random.js, polyfills.js and net.js as shipped, the rest as stand-ins. The stand-in wasm_exec.js's Go records its run in log and signals ready.
func loadMiniGameRuntime(t *testing.T, vm *jsvm.Runtime) {
	t.Helper()
	read := func(fs interface{ ReadFile(string) ([]byte, error) }, name string) string {
		data, err := fs.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	vm.Set("srcRuntime", read(miniprogramRuntime, "miniprogram/common/nsgo/runtime.js"))
	vm.Set("srcPolyfills", read(minigameRuntime, "minigame/nsgo/polyfills.js"))
	vm.Set("srcNet", read(minigameRuntime, "minigame/nsgo/net.js"))
	vm.Set("srcMinigame", read(minigameRuntime, "minigame/nsgo/minigame.js"))
	runJS(t, vm, `var log = []
var loaded = {}
function load(src) {
  var module = { exports: {} }
  new Function('module', 'require', src)(module, require)
  return module.exports
}
function require(name) {
  if (loaded[name]) return loaded[name]
  var m
  switch (name) {
    case './random.js': m = random; break
    case './runtime.js': m = load(srcRuntime); break
    case './polyfills.js': m = load(srcPolyfills); var install = m.install; m.install = function (g, host) { log.push('polyfills'); return install(g, host) }; break
    case './net.js': m = load(srcNet); break
    case './config.js': m = Object.assign({ platform: 'wechat', wasm: 'nsgo-app/app.wasm.br', subpackage: 'nsgo-app', moduleBytes: 300, env: {} }, typeof testConfig === 'object' ? testConfig : {}); break
    case './tree.js': m = { Tree: class {} }; break
    case './speak.js': m = { createSpeaker() {} }; break
    case './updates.js': m = { updateManager: () => null }; break
    case './signin.js': m = { available: () => false, signIn() {} }; break
    case './host.js': m = { createHost: () => ({ apis: 0 }) }; break
    case './pixels.js': m = {}; break
    case './canvases.js': m = {}; break
    case './api.js': m = { globalOf() {}, apiOf() {} }; break
    case './atlas.js': m = function () {}; break
    case './wasm_exec.js': m = function (g, TextEncoder, TextDecoder, performance, crypto, WebAssembly) {
      g.Go = function () { this.importObject = {}; this.run = function (instance) {
        // Go's run starts with this check.
        if (!(instance instanceof WebAssembly.Instance)) return Promise.reject(new Error('Go.run: WebAssembly.Instance expected'))
        log.push('run'); g.nsgoMP.ready(); window.g = g; return new Promise(function () {})
      } }
    }; break
    default: throw new Error('require ' + name)
  }
  loaded[name] = m
  return m
}
var window = {}
var minigame = load(srcMinigame)`)
}

func TestMiniGameRuntimeStartsGoAndForwardsTouches(t *testing.T) {
	vm := runRandomModule(t)
	runJS(t, vm, `var testConfig = {
  subpackages: [{ name: 'levels', root: 'subpackages/levels/', preload: true, bytes: 100 }, { name: 'music', root: 'subpackages/music/', preload: false, bytes: 50 }],
  assets: { 'l1.yaml': 'levels', 'theme.m4a': 'music' },
  loader: { background: '#0b1020', progress: '#f2c14e' },
}`)
	loadMiniGameRuntime(t, vm)
	runJS(t, vm, `var handlers = {}, frames = [], events = [], painted = []
var screen = { width: 0, height: 0, getContext() { return ctx } }
var ctx = { save() {}, restore() {}, fillRect(x, y, w, h) { if (this.globalAlpha === 1 && this.fillStyle === '#f2c14e') painted.push(w) } }
var host = {
  api: {}, screen: screen,
  loadSubpackage(name, onProgress) {
    log.push('load:' + name)
    if (name === 'nsgo-app') onProgress({ progress: 50, totalBytesWritten: 150, totalBytesExpectedToWrite: 300 })
    return Promise.resolve()
  },
  instantiate(path) { log.push('instantiate:' + path); return Promise.resolve({ instance: {} }) },
  device() { return { width: 375, height: 812, pixelRatio: 3 } },
  measure() { return 0 }, measureMetrics() { return null },
  random: random.hostSource({ getRandomValues(o) { log.push('seed'); o.success({ randomValues: new Uint8Array(o.length).fill(7).buffer }) } }),
  setTimeout() { return 1 }, clearTimeout() {},
  requestFrame(f) { frames.push(f); return frames.length }, cancelFrame() {},
  on(name, f) { handlers[name] = f },
}
var game = null, failed = null
minigame.start(host).then(function (gm) { game = gm }, function (e) { failed = e })`)
	runJS(t, vm, `if (failed) throw failed
check(game, 'the game did not start')
check(log.join() === 'seed,load:nsgo-app,load:levels,instantiate:nsgo-app/app.wasm.br,polyfills,run', 'start order ' + log.join())
check(!('onThemeChange' in handlers), 'registered onThemeChange, which mini games do not have')
check(screen.width === 1125 && screen.height === 2436, 'screen ' + screen.width + 'x' + screen.height)
var bridge = window.g.nsgoMP
check(bridge.screen === screen, 'the bridge has no screen')
check(bridge.platform === 'wechat', 'platform ' + bridge.platform)
check(bridge.secureRandom === true, 'a game seeded from the secure source reports weak')
check(bridge.assetPath('l1.yaml') === 'subpackages/levels/resources/l1.yaml', 'asset in a subpackage ' + bridge.assetPath('l1.yaml'))
check(bridge.assetPath('a.png') === 'resources/a.png', 'asset in the main package ' + bridge.assetPath('a.png'))
check(bridge.assetRoots('theme.m4a').join() === '/subpackages/music/resources/,subpackages/music/resources/', 'roots ' + bridge.assetRoots('theme.m4a').join())
check(bridge.assetRoots('a.png').join() === '/resources/,resources/', 'main roots ' + bridge.assetRoots('a.png').join())
check(bridge.assetSubpackage('l1.yaml') === null, 'a preloaded subpackage is pending')
check(bridge.assetSubpackage('theme.m4a') === 'music', 'a lazy subpackage is not pending')
check(bridge.assetSubpackage('a.png') === null, 'the main package is pending')
// The bar is drawn empty, at half the module's bytes (150 of 400), at the whole module's (300 of 400), and full once both loaded: 192 points at 3x is 576 pixels.
check(painted.join() === '0,216,432,576', 'loader painted ' + painted.join())
bridge.event = function () { events.push(JSON.stringify(Array.prototype.slice.call(arguments))) }
handlers.onTouchStart({ changedTouches: [{ identifier: 4, clientX: 10, clientY: 20 }], touches: [{ identifier: 4, clientX: 10, clientY: 20 }] })
handlers.onTouchEnd({ changedTouches: [{ identifier: 4, clientX: 11, clientY: 21 }], touches: [] })
handlers.onKeyboardInput({ value: 'hi' })
handlers.onHide()
bridge.tick(); bridge.tick()
check(frames.length === 1, 'ticks asked for ' + frames.length + ' frames')
frames[0](0)
// The keyboard's events reach Go once the host's call that fired them has returned.
check(events.join('|') === '["gtouch",0,0,[[4,10,20]],[[4,10,20]]]|["gtouch",0,2,[[4,11,21]],[]]|["lifecycle",0,false]|["frame",0]', 'events ' + events.join('|'))`)
	runJS(t, vm, `check(events[events.length - 1] === '["kbinput",0,"hi"]', 'events ' + events.join('|'))
game.stop()
bridge.tick()
check(frames.length === 1, 'a stopped game asked for a frame')`)
}

// TestMiniGameRunsAnInstanceFromAnotherRealm checks that Go runs an instance whose prototype chain is not this realm's, as WeChat DevTools' simulator gives (#3135); Object.create(null) stands in for it, as instanceof Object is false for both.
func TestMiniGameRunsAnInstanceFromAnotherRealm(t *testing.T) {
	vm := runRandomModule(t)
	runJS(t, vm, `var testConfig = {}`)
	loadMiniGameRuntime(t, vm)
	runJS(t, vm, `var host = {
  api: {}, screen: { width: 0, height: 0, getContext() { return { save() {}, restore() {}, fillRect() {} } } },
  loadSubpackage() { return Promise.resolve() },
  instantiate() { return Promise.resolve({ instance: Object.create(null) }) },
  device() { return { width: 375, height: 812, pixelRatio: 3 } },
  measure() { return 0 }, measureMetrics() { return null },
  random: random.hostSource({ getRandomValues(o) { o.success({ randomValues: new Uint8Array(o.length).buffer }) } }),
  setTimeout() { return 1 }, clearTimeout() {},
  requestFrame() { return 1 }, cancelFrame() {},
  on() {},
}
var game = null, failed = null
minigame.start(host).then(function (gm) { game = gm }, function (e) { failed = e })`)
	runJS(t, vm, `if (failed) throw failed
check(game, 'the game did not start: ' + log.join())
check(log.indexOf('run') >= 0, 'Go did not run: ' + log.join())`)
}

// TestMiniGameRuntimeLoadsSubpackagesLazily checks the bridge's lazy loading with a stand-in host: a subpackage loads once however many readers ask, every waiter hears when it has, and a failed load reaches every waiter as its reason and is tried again on the next read.
func TestMiniGameRuntimeLoadsSubpackagesLazily(t *testing.T) {
	vm := runRandomModule(t)
	loadMiniGameRuntime(t, vm)
	runJS(t, vm, `var asked = [], answers = {}
var host = {
  loadSubpackage(name) {
    asked.push(name)
    return new Promise(function (resolve, reject) { answers[name] = { resolve: resolve, reject: reject } })
  },
}
var packages = minigame.resourcePackages(host, [{ name: 'music', root: 'subpackages/music/' }, { name: 'levels', root: 'subpackages/levels/' }], { 'theme.m4a': 'music', 'sfx/hit.wav': 'music', 'l1.yaml': 'levels' })
var heard = []
function read(path) {
  var name = packages.pending(path)
  if (!name) { heard.push(path + ':now'); return }
  packages.load(name).then(function () { heard.push(path + ':ok') }, function (e) { heard.push(path + ':' + e.errMsg) })
}
read('theme.m4a'); read('sfx/hit.wav'); read('a.png')`)
	runJS(t, vm, `check(asked.join() === 'music', 'asked ' + asked.join())
check(heard.join() === 'a.png:now', 'heard before the load ' + heard.join())
answers.music.resolve()`)
	runJS(t, vm, `check(heard.join() === 'a.png:now,theme.m4a:ok,sfx/hit.wav:ok', 'heard ' + heard.join())
check(packages.pending('theme.m4a') === null, 'a loaded subpackage is still pending')
heard = []
read('l1.yaml'); read('l1.yaml')`)
	runJS(t, vm, `check(asked.join() === 'music,levels', 'asked ' + asked.join())
answers.levels.reject({ errMsg: 'loadSubpackage:fail network' })`)
	runJS(t, vm, `check(heard.join() === 'l1.yaml:loadSubpackage:fail network,l1.yaml:loadSubpackage:fail network', 'heard ' + heard.join())
check(packages.pending('l1.yaml') === 'levels', 'a failed subpackage is not pending')
read('l1.yaml')`)
	runJS(t, vm, `check(asked.join() === 'music,levels,levels', 'a failed load was not tried again: ' + asked.join())`)
}

// TestMiniGameRuntimeStartsWithoutASecureSource checks that a host with no secure random source, as Douyin's mini games may be, still starts the game, seeded from weak entropy, with the bridge's secureRandom false so Go reports core.Env.HasSecureRandom false.
func TestMiniGameRuntimeStartsWithoutASecureSource(t *testing.T) {
	vm := runRandomModule(t)
	loadMiniGameRuntime(t, vm)
	runJS(t, vm, `var warned = []
console.warn = function (m) { warned.push(m) }
// The prelude makes Math.random throw; weakEntropy draws on it here.
Math.random = function () { return 0.25 }
var host = {
  api: {}, screen: { width: 0, height: 0 },
  loadSubpackage(name) { log.push('load:' + name); return Promise.resolve() },
  instantiate() { log.push('instantiate'); return Promise.resolve({ instance: {} }) },
  device() { return { width: 10, height: 10, pixelRatio: 1 } },
  measure() { return 0 }, measureMetrics() { return null },
  random: random.hostSource({}),
  setTimeout() { return 1 }, clearTimeout() {}, requestFrame() { return 1 }, cancelFrame() {}, on() {},
}
var game = null, failed = null
minigame.start(host).then(function (gm) { game = gm }, function (e) { failed = e })`)
	runJS(t, vm, `if (failed) throw failed
check(host.random === null, 'the stand-in host has a secure source')
check(game, 'the game did not start without a secure source')
check(log.join() === 'load:nsgo-app,instantiate,polyfills,run', 'start order ' + log.join())
check(window.g.nsgoMP.secureRandom === false, 'a weakly seeded game reports secure')
check(warned.length === 1 && /no secure random source/.test(warned[0]), 'warnings ' + JSON.stringify(warned))
var bytes = new Uint8Array(16)
window.g.crypto.getRandomValues(bytes)
check(bytes.some(function (b) { return b !== 0 }), 'getRandomValues served zeros')
game.stop()`)
}

// TestMiniGameRuntimeBridgeReportsLoadFailures checks the bridge Go calls: loadSubpackage answers null once loaded and the host's errMsg when the load fails.
func TestMiniGameRuntimeBridgeReportsLoadFailures(t *testing.T) {
	vm := runRandomModule(t)
	runJS(t, vm, `var testConfig = { subpackages: [{ name: 'levels', root: 'subpackages/levels/', preload: false, bytes: 10 }], assets: { 'l1.yaml': 'levels' } }`)
	loadMiniGameRuntime(t, vm)
	runJS(t, vm, `var fail = true, loads = 0
var host = {
  api: {}, screen: { width: 0, height: 0 },
  loadSubpackage(name) {
    if (name === 'levels') { loads++; return fail ? Promise.reject({ errMsg: 'loadSubpackage:fail timeout' }) : Promise.resolve() }
    return Promise.resolve()
  },
  instantiate() { return Promise.resolve({ instance: {} }) },
  device() { return { width: 10, height: 10, pixelRatio: 1 } },
  measure() { return 0 }, measureMetrics() { return null },
  random: random.hostSource({ getRandomValues(o) { o.success({ randomValues: new Uint8Array(o.length).fill(7).buffer }) } }),
  setTimeout() { return 1 }, clearTimeout() {}, requestFrame() { return 1 }, cancelFrame() {}, on() {},
}
var answers = []
minigame.start(host).then(function () {
  var bridge = window.g.nsgoMP
  check(loads === 0, 'a lazy subpackage loaded before Go started')
  bridge.loadSubpackage('levels', function (e) {
    answers.push(e)
    fail = false
    bridge.loadSubpackage('levels', function (e) { answers.push(e); answers.push(bridge.assetSubpackage('l1.yaml')) })
  })
})`)
	runJS(t, vm, `check(JSON.stringify(answers) === '["loadSubpackage:fail timeout",null,null]', 'answers ' + JSON.stringify(answers))
check(loads === 2, 'loads ' + loads)`)
}

// TestMiniGameInstantiateKeepsThePlatformsError checks that a module no loader takes is reported with the platform loader's error, not the standard WebAssembly's refusal of a path that comes after it.
func TestMiniGameInstantiateKeepsThePlatformsError(t *testing.T) {
	vm := runRandomModule(t)
	loadMiniGameRuntime(t, vm)
	runJS(t, vm, `var rt = require('./runtime.js')
var TTWebAssembly = { instantiate() { return Promise.reject(new Error('tt: no such subpackage')) } }
var WebAssembly = { instantiate() { return Promise.reject(new TypeError('WebAssembly.instantiate(): Argument 0 must be a buffer source')) } }
var why = null
rt.instantiate(['TTWebAssembly', 'WebAssembly'], 'nsgo-app/app.wasm.br', {}).then(null, function (e) { why = e })`)
	runJS(t, vm, `check(why && why.message === 'tt: no such subpackage', 'rejected with ' + why)`)
}

// TestMiniGameLoaderTakesTheScreenContextGoDrawsWith checks that a game built with shaders has the runtime try WebGL 2 on a canvas of its own before the loader paints the screen: where it works the loader clears through the screen's WebGL 2 context, which Go then draws on, and where it does not the loader paints in 2D and Go is told why; a game without shaders paints in 2D and tells Go nothing.
func TestMiniGameLoaderTakesTheScreenContextGoDrawsWith(t *testing.T) {
	vm := runRandomModule(t)
	loadMiniGameRuntime(t, vm)
	runJS(t, vm, `function glHost(version, links) {
  var h = { asked: [], probe: null, clears: [], lost: 0 }
  function gl(rec) {
    return {
      VERSION: 1, COMPILE_STATUS: 2, LINK_STATUS: 3, COLOR_BUFFER_BIT: 4, SCISSOR_TEST: 5, VERTEX_SHADER: 6, FRAGMENT_SHADER: 7,
      getParameter: function () { return version },
      createShader: function () { return {} }, shaderSource: function () {}, compileShader: function () {},
      createProgram: function () { return {} }, attachShader: function () {}, linkProgram: function () {},
      getShaderParameter: function () { return links }, getProgramParameter: function () { return links },
      deleteProgram: function () {}, deleteShader: function () {},
      getExtension: function (name) { return name === 'WEBGL_lose_context' ? { loseContext: function () { h.lost++ } } : null },
      viewport: function () {}, enable: function () {}, disable: function () {},
      scissor: function (x, y, w, hh) { this.box = [x, y, w, hh].join(' ') },
      clearColor: function (r, g, b) { this.color = [r, g, b].map(function (c) { return Math.round(c * 255) }).join(' ') },
      clear: function () { if (rec) h.clears.push(this.color + (this.box ? ' @ ' + this.box : '')); this.box = null },
    }
  }
  var screenGL = gl(true)
  h.screen = { width: 300, height: 200, getContext: function (type) { h.asked.push(type); return type === 'webgl2' ? screenGL : { save() {}, restore() {}, fillRect() { h.clears.push('2d') } } } }
  h.api = { createCanvas: function () { h.probe = { getContext: function (type) { return type === 'webgl2' ? gl(false) : null } }; return h.probe } }
  return h
}
var device = { pixelRatio: 2 }, colors = { background: '#000000', progress: '#ffffff' }
var h = glHost('WebGL 2.0 (OpenGL ES 3.0 Chromium)', true)
var s = minigame.screenContext(h, true)
check(s.webgl2 === true && s.gl, 'a working WebGL 2 was refused: ' + s.webgl2)
check(h.asked.join() === 'webgl2', 'the screen was asked for ' + h.asked.join())
check(h.probe && h.lost === 1, 'the probe did not run on a canvas of its own or kept its context')
minigame.paintLoader(s, h.screen, device, colors, 0.5)
// 192 points at 2x is wider than 60% of 300 pixels: a 180 by 8 bar centred at y 96, which WebGL counts from the bottom; the track is white at 22% over black.
check(h.clears.join('|') === '0 0 0|56 56 56 @ 60 96 180 8|255 255 255 @ 60 96 90 8', 'loader cleared ' + h.clears.join('|'))
var cases = [['WebGL 1.0 (OpenGL ES 2.0)', true, "the host's webgl2 context is WebGL 1.0 (OpenGL ES 2.0)"], ['WebGL 2.0', false, "the host's WebGL 2 does not link a GLSL ES 3.00 program"]]
cases.forEach(function (c) {
  var h = glHost(c[0], c[1])
  var s = minigame.screenContext(h, true)
  check(s.webgl2 === c[2], 'verdict ' + s.webgl2)
  check(h.asked.join() === '2d' && !s.gl && h.lost === 1, 'a failed probe left the screen asked for ' + h.asked.join())
  minigame.paintLoader(s, h.screen, device, colors, 1)
  check(h.clears.length === 3 && h.clears.every(function (c) { return c === '2d' }), 'the 2D loader painted ' + h.clears.join('|'))
})
h = glHost('WebGL 2.0', true)
s = minigame.screenContext(h, false)
check(s.webgl2 === undefined && !s.gl && h.probe === null && h.asked.join() === '2d', 'a game without shaders tried WebGL')`)
}

// TestMiniGameDeviceReportsTheMenuButton checks that gameDevice reports the host's capsule from getMenuButtonBoundingClientRect, in the screen's points, and leaves it out where the host has no such function or reports an empty frame; the safe area stays the system's either way.
func TestMiniGameDeviceReportsTheMenuButton(t *testing.T) {
	vm := runRandomModule(t)
	loadMiniGameRuntime(t, vm)
	runJS(t, vm, `var info = { windowWidth: 812, windowHeight: 375, screenWidth: 812, screenHeight: 375, pixelRatio: 3, safeArea: { top: 0, left: 44, right: 768, bottom: 354 } }
function api(menu) {
  var a = { getWindowInfo: () => info, getAppBaseInfo: () => info, getDeviceInfo: () => info }
  if (menu !== undefined) a.getMenuButtonBoundingClientRect = () => menu
  return a
}
var d = minigame.gameDevice(api({ left: 717, top: 8, right: 804, bottom: 40, width: 87, height: 32 }))
check(JSON.stringify(d.menuButton) === JSON.stringify({ x: 717, y: 8, width: 87, height: 32 }), 'menuButton ' + JSON.stringify(d.menuButton))
check(d.safeTop === 0 && d.safeRight === 44 && d.safeLeft === 44 && d.safeBottom === 21, 'the safe area took the capsule in: ' + JSON.stringify([d.safeTop, d.safeRight, d.safeBottom, d.safeLeft]))
check(!('menuButton' in minigame.gameDevice(api())), 'a host without getMenuButtonBoundingClientRect reported a capsule')
check(!('menuButton' in minigame.gameDevice(api({ left: 0, top: 0, right: 0, bottom: 0, width: 0, height: 0 }))), 'an empty frame was reported as a capsule')
check(!('menuButton' in minigame.gameDevice(api(null))), 'a null frame was reported as a capsule')`)
}
