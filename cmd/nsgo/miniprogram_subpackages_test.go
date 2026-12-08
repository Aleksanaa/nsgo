package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	projectcfg "github.com/nsgo-dev/nsgo/project"
)

// miniProgramTestProject is a project whose resources hold files, each of the given size, and whose miniprogram.subpackages are subs.
func miniProgramTestProject(t *testing.T, files map[string]int, subs ...projectcfg.Subpackage) *project {
	t.Helper()
	p := &project{Dir: t.TempDir(), Name: "Demo", ID: "dev.demo"}
	for name, n := range files {
		if err := writeFile(filepath.Join(p.Dir, "resources", filepath.FromSlash(name)), make([]byte, n)); err != nil {
			t.Fatal(err)
		}
	}
	p.MiniProgram.Subpackages = subs
	return p
}

// readMiniProgramConfig reads the nsgo/config.js the build wrote in dir.
func readMiniProgramConfig(t *testing.T, dir string) miniprogramConfig {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, "nsgo", "config.js"))
	if err != nil {
		t.Fatal(err)
	}
	var cfg miniprogramConfig
	if err := json.Unmarshal([]byte(strings.TrimPrefix(strings.TrimSpace(string(data)), "module.exports = ")), &cfg); err != nil {
		t.Fatalf("config.js: %v\n%s", err, data)
	}
	return cfg
}

func TestMiniProgramSubpackagesLayout(t *testing.T) {
	for _, mp := range miniProgramPlatforms {
		t.Run(mp.name, func(t *testing.T) {
			p := miniProgramTestProject(t, map[string]int{
				"title.jpg":                   400,
				"sprites/chars/hero.png":      200,
				"sprites/chars/hero.json":     20,
				"fonts/ui.ttf":                1000,
				"sprites/monsters/ch1_a.png":  300,
				"sprites/monsters/ch2_a.png":  300,
				"sprites/monsters/shared.png": 50,
			},
				projectcfg.Subpackage{Name: "shared", Resources: []string{"sprites/chars/", "fonts"}, Preload: true},
				projectcfg.Subpackage{Name: "chapter1", Resources: []string{"sprites/monsters/ch1_*"}},
			)
			dir := t.TempDir()
			if err := writeMiniProgram(p, mp, dir, []byte("module")); err != nil {
				t.Fatal(err)
			}
			for _, name := range []string{
				"resources/title.jpg", "resources/sprites/monsters/ch2_a.png", "resources/sprites/monsters/shared.png",
				"subpackages/shared/index.js", "subpackages/shared/index.json", "subpackages/shared/index." + mp.markup, "subpackages/shared/index." + mp.style,
				"subpackages/shared/resources/sprites/chars/hero.png", "subpackages/shared/resources/sprites/chars/hero.json", "subpackages/shared/resources/fonts/ui.ttf",
				"subpackages/chapter1/index.js", "subpackages/chapter1/index.json", "subpackages/chapter1/index." + mp.markup, "subpackages/chapter1/index." + mp.style,
				"subpackages/chapter1/resources/sprites/monsters/ch1_a.png",
			} {
				if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(name))); err != nil {
					t.Errorf("missing %s", name)
				}
			}
			for _, name := range []string{"resources/sprites/chars", "resources/fonts", "resources/sprites/monsters/ch1_a.png"} {
				if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(name))); err == nil {
					t.Errorf("%s is still in the main package", name)
				}
			}
			var app struct {
				SubPackages []struct {
					Root  string   `json:"root"`
					Name  string   `json:"name"`
					Pages []string `json:"pages"`
				} `json:"subPackages"`
				PreloadRule map[string]struct {
					Network  string   `json:"network"`
					Packages []string `json:"packages"`
				} `json:"preloadRule"`
			}
			data, err := os.ReadFile(filepath.Join(dir, "app.json"))
			if err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(data, &app); err != nil {
				t.Fatal(err)
			}
			if len(app.SubPackages) != 3 ||
				app.SubPackages[0].Root != "nsgo-app" || app.SubPackages[0].Name != "nsgo-app" || !slices.Equal(app.SubPackages[0].Pages, []string{"index"}) ||
				app.SubPackages[1].Root != "subpackages/shared" || app.SubPackages[1].Name != "shared" || !slices.Equal(app.SubPackages[1].Pages, []string{"index"}) ||
				app.SubPackages[2].Root != "subpackages/chapter1" || app.SubPackages[2].Name != "chapter1" || !slices.Equal(app.SubPackages[2].Pages, []string{"index"}) {
				t.Fatalf("app.json subPackages = %+v", app.SubPackages)
			}
			rule := app.PreloadRule["pages/index/index"]
			if rule.Network != "all" || !slices.Equal(rule.Packages, []string{"nsgo-app", "shared"}) {
				t.Fatalf("app.json preloadRule = %+v, want [nsgo-app shared]", app.PreloadRule)
			}
			cfg := readMiniProgramConfig(t, dir)
			wantAssets := map[string]string{
				"sprites/chars/hero.png":     "shared",
				"sprites/chars/hero.json":    "shared",
				"fonts/ui.ttf":               "shared",
				"sprites/monsters/ch1_a.png": "chapter1",
			}
			if len(cfg.Assets) != len(wantAssets) {
				t.Errorf("assets = %v", cfg.Assets)
			}
			for k, v := range wantAssets {
				if cfg.Assets[k] != v {
					t.Errorf("assets[%s] = %q, want %q", k, cfg.Assets[k], v)
				}
			}
			stubBytes := int64(len("Page({})\n") + len("{}\n") + len("<view />\n"))
			if len(cfg.Subpackages) != 2 ||
				cfg.Subpackages[0] != (resourceSubpackage{"shared", "subpackages/shared/", true, 1220 + stubBytes}) ||
				cfg.Subpackages[1] != (resourceSubpackage{"chapter1", "subpackages/chapter1/", false, 300 + stubBytes}) {
				t.Errorf("config subpackages = %+v", cfg.Subpackages)
			}
			z := measurePackages(dir)
			if z.subpackages["shared"] != cfg.Subpackages[0].Bytes || z.subpackages["chapter1"] != cfg.Subpackages[1].Bytes {
				t.Errorf("sizes = %+v", z)
			}
			if len(z.biggest) != 3 || z.biggest[0].path != "title.jpg" || z.biggest[1].path != "sprites/monsters/ch2_a.png" {
				t.Errorf("biggest = %+v", z.biggest)
			}
		})
	}
}

func TestMiniProgramSubpackagesLayoutRefusals(t *testing.T) {
	mp, _ := miniProgramPlatformOf("miniprogram_wechat")
	for _, tc := range []struct {
		name string
		subs []projectcfg.Subpackage
		want string
	}{
		{"two take a file", []projectcfg.Subpackage{{Name: "a", Resources: []string{"lv*"}}, {Name: "b", Resources: []string{"*.png"}}}, "resources/lv1.png is in two of nsgo.yaml's miniprogram.subpackages"},
		{"takes nothing", []projectcfg.Subpackage{{Name: "a", Resources: []string{"lv1.png", "missing/"}}}, `miniprogram.subpackages a: "missing/" takes no file`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := miniProgramTestProject(t, map[string]int{"lv1.png": 10, "lv2.yaml": 10}, tc.subs...)
			if err := writeMiniProgram(p, mp, t.TempDir(), []byte("module")); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want %q", err, tc.want)
			}
		})
	}
}

// TestMiniProgramMainPackageLimit checks that a main package past 2 MB after the layout is refused naming its biggest resources and miniprogram.subpackages, that moving resources into subpackages makes it fit, and that a resource subpackage past 2 MB is refused.
func TestMiniProgramMainPackageLimit(t *testing.T) {
	mp, _ := miniProgramPlatformOf("miniprogram_wechat")
	const mb = 1 << 20
	files := map[string]int{"monsters/big.png": mb, "monsters/mid.png": mb / 2, "ui/title.jpg": mb, "tiny.txt": 10}
	dir := t.TempDir()
	if err := writeMiniProgram(miniProgramTestProject(t, files), mp, dir, []byte("module")); err != nil {
		t.Fatal(err)
	}
	err := mp.checkSizes(measurePackages(dir))
	if err == nil {
		t.Fatal("a 2.5 MB main package passed")
	}
	for _, want := range []string{"the main package is", "monsters/big.png (1.0 MB), ui/title.jpg (1.0 MB), monsters/mid.png (512.0 KB), tiny.txt", "miniprogram.subpackages"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q lacks %q", err, want)
		}
	}
	dir = t.TempDir()
	p := miniProgramTestProject(t, files, projectcfg.Subpackage{Name: "monsters", Resources: []string{"monsters"}})
	if err := writeMiniProgram(p, mp, dir, []byte("module")); err != nil {
		t.Fatal(err)
	}
	if err := mp.checkSizes(measurePackages(dir)); err != nil {
		t.Fatalf("with monsters in a subpackage: %v", err)
	}
	dir = t.TempDir()
	p = miniProgramTestProject(t, map[string]int{"big/a.bin": 2*mb + 1024}, projectcfg.Subpackage{Name: "big", Resources: []string{"big"}})
	if err := writeMiniProgram(p, mp, dir, []byte("module")); err != nil {
		t.Fatal(err)
	}
	if err := mp.checkSizes(measurePackages(dir)); err == nil || !strings.Contains(err.Error(), "subpackage big is") {
		t.Fatalf("a 2+ MB subpackage: %v", err)
	}
}

// TestMiniProgramRuntimeSubpackages checks runtime.js with resource subpackages: preloaded subpackages load alongside nsgo-app before Go starts, lazy ones stay pending until loadSubpackage is called, assetPath carries a leading slash for component templates, concurrent callers share one load, and failed loads report errMsg and retry on the next read.
func TestMiniProgramRuntimeSubpackages(t *testing.T) {
	rt, err := miniprogramRuntime.ReadFile("miniprogram/common/nsgo/runtime.js")
	if err != nil {
		t.Fatal(err)
	}
	vm := runRandomModule(t)
	vm.Set("rtSrc", string(rt))
	runJS(t, vm, `var log = []
var loaded = {}
function require(name) {
  if (loaded[name]) return loaded[name]
  var m
  switch (name) {
    case './random.js': m = random; break
    case './config.js': m = {
      platform: 'wechat', wasm: '/nsgo-app/app.wasm.br', subpackage: 'nsgo-app', env: {},
      subpackages: [
        { name: 'shared', root: 'subpackages/shared/', preload: true, bytes: 100 },
        { name: 'chapter1', root: 'subpackages/chapter1/', preload: false, bytes: 50 },
      ],
      assets: { 'ui/logo.png': 'shared', 'monsters/a.png': 'chapter1', 'monsters/b.png': 'chapter1' },
    }; break
    case './tree.js': m = { Tree: class { add() {} take() { return {} } } }; break
    case './pixels.js': m = { buffer() {}, show() {}, release() {}, offscreen() {}, clear() {} }; break
    case './canvases.js': m = { node() {}, listen() {}, clear() {} }; break
    case './signin.js': m = { available: () => false, signIn() {} }; break
    case './host.js': m = { createHost: () => ({ apis: 0, shareMessage() {} }), pageShares: () => false }; break
    case './speak.js': m = { createSpeaker: () => ({ available: false, start() {}, stop() {}, voices: () => [], close() {} }) }; break
    case './updates.js': m = { updateManager: () => null }; break
    case './api.js': m = { globalOf() {}, apiOf() {} }; break
    case './atlas.js': m = function () {}; break
    case './wasm_exec.js': m = function (g) {
      g.Go = function () { this.importObject = {}; this.run = function () { log.push('run'); window.g = g; g.nsgoMP.ready(); return new Promise(function () {}) } }
    }; break
    default: throw new Error('require ' + name)
  }
  loaded[name] = m
  return m
}
var window = {}
var rtMod = { exports: {} }
new Function('module', 'require', rtSrc)(rtMod, require)
var runtime = rtMod.exports
var failChapter = true, chapterLoads = 0
var host = {
  api: {},
  loadSubpackage(name) {
    log.push('load:' + name)
    if (name === 'chapter1') {
      chapterLoads++
      return failChapter ? Promise.reject({ errMsg: 'loadSubpackage:fail network' }) : Promise.resolve()
    }
    return Promise.resolve()
  },
  instantiate(path) { log.push('instantiate:' + path); return Promise.resolve({ instance: {} }) },
  device() { return { width: 375, height: 812, pixelRatio: 2 } },
  measure() { return 0 },
  random: random.hostSource({ getRandomValues(o) { log.push('seed'); o.success({ randomValues: new Uint8Array(o.length).fill(5).buffer }) } }),
  setTimeout() { return 1 }, clearTimeout() {}, on() {},
}
var app = null, failed = null
runtime.start({ setData() {} }, host).then(function (a) { app = a }, function (e) { failed = e })`)
	runJS(t, vm, `if (failed) throw failed
check(app, 'the app did not start')
check(log.join() === 'seed,load:nsgo-app,load:shared,instantiate:/nsgo-app/app.wasm.br,run', 'start order ' + log.join())
var bridge = window.g.nsgoMP
check(bridge.assetPath('ui/logo.png') === '/subpackages/shared/resources/ui/logo.png', 'subpackage assetPath ' + bridge.assetPath('ui/logo.png'))
check(bridge.assetPath('title.jpg') === '/resources/title.jpg', 'main assetPath ' + bridge.assetPath('title.jpg'))
check(bridge.assetRoots('monsters/a.png').join() === '/subpackages/chapter1/resources/,subpackages/chapter1/resources/', 'roots ' + bridge.assetRoots('monsters/a.png').join())
check(bridge.assetRoots('title.jpg').join() === '/resources/,resources/', 'main roots ' + bridge.assetRoots('title.jpg').join())
check(bridge.assetSubpackage('ui/logo.png') === null, 'preloaded subpackage still pending')
check(bridge.assetSubpackage('monsters/a.png') === 'chapter1', 'lazy subpackage not pending')
check(bridge.assetSubpackage('title.jpg') === null, 'main package pending')
check(chapterLoads === 0, 'lazy subpackage loaded at start')
var answers = []
bridge.loadSubpackage('chapter1', function (e) { answers.push('a:' + e) })
bridge.loadSubpackage('chapter1', function (e) { answers.push('b:' + e) })`)
	runJS(t, vm, `check(chapterLoads === 1, 'concurrent loads called host ' + chapterLoads + ' times')
check(answers.join() === 'a:loadSubpackage:fail network,b:loadSubpackage:fail network', 'failure answers ' + answers.join())
check(bridge.assetSubpackage('monsters/a.png') === 'chapter1', 'failed subpackage not pending')
failChapter = false
answers = []
bridge.loadSubpackage('chapter1', function (e) { answers.push(e); answers.push(bridge.assetSubpackage('monsters/b.png')) })`)
	runJS(t, vm, `check(chapterLoads === 2, 'retry count ' + chapterLoads)
check(JSON.stringify(answers) === '[null,null]', 'retry answers ' + JSON.stringify(answers))
app.stop()`)
}
