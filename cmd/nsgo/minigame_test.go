package main

import (
	"encoding/json"
	"os"
	"path/filepath"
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
			if err := writeMiniGame(p, mg, dir, []byte("module")); err != nil {
				t.Fatal(err)
			}
			for _, name := range []string{"game.js", "game.json", mg.project, "nsgo/minigame.js", "nsgo/polyfills.js", "nsgo/runtime.js",
				"nsgo/random.js", "nsgo/api.js", "nsgo/atlas.js", "nsgo/wasm_exec.js", "nsgo/config.js", "nsgo-app/app.wasm.br", "nsgo-app/game.js"} {
				if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
					t.Errorf("missing %s", name)
				}
			}
			var game struct {
				Orientation string `json:"deviceOrientation"`
				Subpackages []struct {
					Name, Root string
				} `json:"subpackages"`
				IOSHighPerformance *bool `json:"iOSHighPerformance"`
			}
			data, _ := os.ReadFile(filepath.Join(dir, "game.json"))
			if err := json.Unmarshal(data, &game); err != nil {
				t.Fatal(err)
			}
			if game.Orientation != "landscape" || len(game.Subpackages) != 1 || game.Subpackages[0].Name != "nsgo-app" || game.Subpackages[0].Root != "nsgo-app/" {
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
			if err := writeMiniGame(p, mg, dir, []byte("module")); err != nil {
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
    case './config.js': m = { platform: 'wechat', wasm: 'nsgo-app/app.wasm.br', subpackage: 'nsgo-app', env: {} }; break
    case './tree.js': m = { Tree: class {} }; break
    case './speak.js': m = { createSpeaker() {} }; break
    case './updates.js': m = { updateManager: () => null }; break
    case './signin.js': m = { available: () => false, signIn() {} }; break
    case './pixels.js': m = {}; break
    case './api.js': m = { globalOf() {}, apiOf() {} }; break
    case './atlas.js': m = function () {}; break
    case './wasm_exec.js': m = function (g) {
      g.Go = function () { this.importObject = {}; this.run = function () { log.push('run'); g.nsgoMP.ready(); window.g = g; return new Promise(function () {}) } }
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
	loadMiniGameRuntime(t, vm)
	runJS(t, vm, `var handlers = {}, frames = [], events = []
var screen = { width: 0, height: 0 }
var host = {
  api: {}, screen: screen,
  subpackages() { return [{ name: 'levels', root: 'subpackages/levels/' }] },
  exists(path) { return path === 'subpackages/levels/resources/l1.yaml' },
  loadSubpackage(name) { log.push('load:' + name); return Promise.resolve() },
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
check(screen.width === 1125 && screen.height === 2436, 'screen ' + screen.width + 'x' + screen.height)
var bridge = window.g.nsgoMP
check(bridge.screen === screen, 'the bridge has no screen')
check(bridge.resourceRoots.join() === '/resources/,resources/,subpackages/levels/resources/', 'roots ' + bridge.resourceRoots.join())
check(bridge.assetPath('l1.yaml') === 'subpackages/levels/resources/l1.yaml', 'asset in a subpackage ' + bridge.assetPath('l1.yaml'))
check(bridge.assetPath('a.png') === 'resources/a.png', 'asset in the main package ' + bridge.assetPath('a.png'))
bridge.event = function () { events.push(JSON.stringify(Array.prototype.slice.call(arguments))) }
handlers.onTouchStart({ changedTouches: [{ identifier: 4, clientX: 10, clientY: 20 }], touches: [{ identifier: 4, clientX: 10, clientY: 20 }] })
handlers.onTouchEnd({ changedTouches: [{ identifier: 4, clientX: 11, clientY: 21 }], touches: [] })
handlers.onKeyboardInput({ value: 'hi' })
handlers.onHide()
bridge.tick(); bridge.tick()
check(frames.length === 1, 'ticks asked for ' + frames.length + ' frames')
frames[0](0)
check(events.join('|') === '["gtouch",0,0,[[4,10,20]],[[4,10,20]]]|["gtouch",0,2,[[4,11,21]],[]]|["kbinput",0,"hi"]|["lifecycle",0,false]|["frame",0]', 'events ' + events.join('|'))
game.stop()
bridge.tick()
check(frames.length === 1, 'a stopped game asked for a frame')`)
}

func TestMiniGameRuntimeReadsDeclaredSubpackages(t *testing.T) {
	vm := runRandomModule(t)
	loadMiniGameRuntime(t, vm)
	got := runJS(t, vm, `var files = { 'game.json': JSON.stringify({ subPackages: [{ name: 'nsgo-app', root: 'nsgo-app/' }, { name: 'levels', root: 'subpackages/levels' }, { root: 'subpackages/music/' }] }) }
var api = { getFileSystemManager() { return { readFileSync(p) { if (!(p in files)) throw new Error('no ' + p); return files[p] } } } }
JSON.stringify(minigame.declaredSubpackages(api)) + ' ' + JSON.stringify(minigame.declaredSubpackages({ getFileSystemManager() { return { readFileSync() { throw new Error('none') } } } }))`)
	if want := `[{"name":"levels","root":"subpackages/levels/"},{"name":"subpackages/music/","root":"subpackages/music/"}] []`; got != want {
		t.Fatalf("subpackages = %s, want %s", got, want)
	}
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
