package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	projectcfg "github.com/nsgo-dev/nsgo/project"
)

// miniGameSubpackagesOf reads the subpackages game.json declares under the key mg reads, failing when the other key is there too.
func miniGameSubpackagesOf(t *testing.T, mg miniGamePlatform, data []byte) []struct{ Name, Root string } {
	t.Helper()
	var game map[string]json.RawMessage
	if err := json.Unmarshal(data, &game); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"subpackages", "subPackages"} {
		if _, ok := game[key]; ok != (key == mg.subpackagesKey) {
			t.Fatalf("%s's game.json has %s: %v, want only %s: %s", mg.name, key, ok, mg.subpackagesKey, data)
		}
	}
	var out []struct{ Name, Root string }
	if err := json.Unmarshal(game[mg.subpackagesKey], &out); err != nil {
		t.Fatal(err)
	}
	return out
}

// miniGameTestProject is a project whose resources hold files, each of the given size, and whose minigame.subpackages are subs.
func miniGameTestProject(t *testing.T, files map[string]int, subs ...projectcfg.MiniGameSubpackage) *project {
	t.Helper()
	p := &project{Dir: t.TempDir(), Name: "Demo", ID: "dev.demo"}
	for name, n := range files {
		if err := writeFile(filepath.Join(p.Dir, "resources", filepath.FromSlash(name)), make([]byte, n)); err != nil {
			t.Fatal(err)
		}
	}
	p.MiniGame.Subpackages = subs
	return p
}

// readMiniGameConfig reads the nsgo/config.js the build wrote in dir.
func readMiniGameConfig(t *testing.T, dir string) minigameConfig {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, "nsgo", "config.js"))
	if err != nil {
		t.Fatal(err)
	}
	var cfg minigameConfig
	if err := json.Unmarshal([]byte(strings.TrimPrefix(strings.TrimSpace(string(data)), "module.exports = ")), &cfg); err != nil {
		t.Fatalf("config.js: %v\n%s", err, data)
	}
	return cfg
}

func TestMiniGameSubpackagesLayout(t *testing.T) {
	for _, target := range miniGameTargets() {
		mg, _ := miniGamePlatformOf(target)
		t.Run(mg.name, func(t *testing.T) {
			p := miniGameTestProject(t, map[string]int{
				"title.jpg":                   400,
				"sprites/chars/hero.png":      200,
				"sprites/chars/hero.json":     20,
				"audio/theme.m4a":             1000,
				"sprites/monsters/ch1_a.png":  300,
				"sprites/monsters/ch2_a.png":  300,
				"sprites/monsters/shared.png": 50,
			},
				projectcfg.MiniGameSubpackage{Name: "shared", Resources: []string{"sprites/chars/", "audio"}, Preload: true},
				projectcfg.MiniGameSubpackage{Name: "chapter1", Resources: []string{"sprites/monsters/ch1_*"}},
			)
			p.LaunchScreen = &projectcfg.LaunchScreen{Background: "#0b1020", Progress: "#f2c14e"}
			dir := t.TempDir()
			layout, err := writeMiniGame(p, mg, dir, []byte("module"), false)
			if err != nil {
				t.Fatal(err)
			}
			for _, name := range []string{
				"resources/title.jpg", "resources/sprites/monsters/ch2_a.png", "resources/sprites/monsters/shared.png",
				"subpackages/shared/game.js", "subpackages/shared/resources/sprites/chars/hero.png", "subpackages/shared/resources/sprites/chars/hero.json", "subpackages/shared/resources/audio/theme.m4a",
				"subpackages/chapter1/game.js", "subpackages/chapter1/resources/sprites/monsters/ch1_a.png",
			} {
				if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(name))); err != nil {
					t.Errorf("missing %s", name)
				}
			}
			for _, name := range []string{"resources/sprites/chars", "resources/audio", "resources/sprites/monsters/ch1_a.png"} {
				if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(name))); err == nil {
					t.Errorf("%s is still in the main package", name)
				}
			}
			data, _ := os.ReadFile(filepath.Join(dir, "game.json"))
			subs := miniGameSubpackagesOf(t, mg, data)
			if len(subs) != 3 || subs[0] != (struct{ Name, Root string }{"nsgo-app", "nsgo-app/"}) ||
				subs[1] != (struct{ Name, Root string }{"shared", "subpackages/shared/"}) || subs[2] != (struct{ Name, Root string }{"chapter1", "subpackages/chapter1/"}) {
				t.Fatalf("game.json subpackages = %+v", subs)
			}
			cfg := readMiniGameConfig(t, dir)
			wantAssets := map[string]string{"sprites/chars/hero.png": "shared", "sprites/chars/hero.json": "shared", "audio/theme.m4a": "shared", "sprites/monsters/ch1_a.png": "chapter1"}
			if len(cfg.Assets) != len(wantAssets) {
				t.Errorf("assets = %v", cfg.Assets)
			}
			for k, v := range wantAssets {
				if cfg.Assets[k] != v {
					t.Errorf("assets[%s] = %q, want %q", k, cfg.Assets[k], v)
				}
			}
			if len(cfg.Subpackages) != 2 || cfg.Subpackages[0] != (miniGameSubpackage{"shared", "subpackages/shared/", true, 1220 + int64(len("module.exports = {}\n"))}) ||
				cfg.Subpackages[1] != (miniGameSubpackage{"chapter1", "subpackages/chapter1/", false, 300 + int64(len("module.exports = {}\n"))}) {
				t.Errorf("config subpackages = %+v", cfg.Subpackages)
			}
			if cfg.ModuleBytes != dirSize(filepath.Join(dir, "nsgo-app")) || cfg.Loader != (minigameLoader{"#0b1020", "#f2c14e"}) {
				t.Errorf("config = %+v", cfg)
			}
			if len(layout.subpackages) != 2 || len(layout.assets) != 4 {
				t.Errorf("layout = %+v", layout)
			}
			// Measured after the layout, the subpackages leave the main package.
			z := measureMiniGame(dir)
			if z.subpackages["shared"] != cfg.Subpackages[0].Bytes || z.subpackages["chapter1"] != cfg.Subpackages[1].Bytes {
				t.Errorf("sizes = %+v", z)
			}
			if len(z.biggest) != 3 || z.biggest[0].path != "title.jpg" || z.biggest[1].path != "sprites/monsters/ch2_a.png" {
				t.Errorf("biggest = %+v", z.biggest)
			}
			// Written again over the last build's tree, as buildMiniGame clears it, the layout is the same.
			for _, name := range []string{"resources", "subpackages"} {
				os.RemoveAll(filepath.Join(dir, name))
			}
			before, _ := os.ReadFile(filepath.Join(dir, "nsgo", "config.js"))
			if _, err := writeMiniGame(p, mg, dir, []byte("module"), false); err != nil {
				t.Fatal(err)
			}
			if after, _ := os.ReadFile(filepath.Join(dir, "nsgo", "config.js")); string(after) != string(before) {
				t.Errorf("config.js changed:\n%s\n%s", before, after)
			}
		})
	}
}

func TestMiniGameSubpackagesLayoutRefusals(t *testing.T) {
	mg, _ := miniGamePlatformOf("minigame_wechat")
	for _, tc := range []struct {
		name string
		subs []projectcfg.MiniGameSubpackage
		want string
	}{
		{"two take a file", []projectcfg.MiniGameSubpackage{{Name: "a", Resources: []string{"lv*"}}, {Name: "b", Resources: []string{"*.png"}}}, "resources/lv1.png is in two"},
		{"takes nothing", []projectcfg.MiniGameSubpackage{{Name: "a", Resources: []string{"lv1.png", "missing/"}}}, `a: "missing/" takes no file`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := miniGameTestProject(t, map[string]int{"lv1.png": 10, "lv2.yaml": 10}, tc.subs...)
			if _, err := writeMiniGame(p, mg, t.TempDir(), []byte("module"), false); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want %q", err, tc.want)
			}
		})
	}
}

// TestMiniGameMainPackageErrorNamesResources checks that a main package past its limit after the layout is refused with its biggest resources named and minigame.subpackages suggested, and that moving them into a subpackage makes it fit.
func TestMiniGameMainPackageErrorNamesResources(t *testing.T) {
	mg, _ := miniGamePlatformOf("minigame_wechat")
	const mb = 1 << 20
	files := map[string]int{"monsters/big.png": 2 * mb, "monsters/mid.png": mb + mb/2, "ui/title.jpg": mb, "tiny.txt": 10}
	dir := t.TempDir()
	if _, err := writeMiniGame(miniGameTestProject(t, files), mg, dir, []byte("module"), false); err != nil {
		t.Fatal(err)
	}
	err := mg.checkSizes(measureMiniGame(dir))
	if err == nil {
		t.Fatal("a 4.5 MB main package passed")
	}
	for _, want := range []string{"the main package is", "monsters/big.png (2.0 MB), monsters/mid.png (1.5 MB), ui/title.jpg (1.0 MB), tiny.txt", "minigame.subpackages"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q lacks %q", err, want)
		}
	}
	dir = t.TempDir()
	p := miniGameTestProject(t, files, projectcfg.MiniGameSubpackage{Name: "monsters", Resources: []string{"monsters"}})
	if _, err := writeMiniGame(p, mg, dir, []byte("module"), false); err != nil {
		t.Fatal(err)
	}
	if err := mg.checkSizes(measureMiniGame(dir)); err != nil {
		t.Fatalf("with the monsters in a subpackage: %v", err)
	}
	// Douyin holds a subpackage to 20 MB, counted after the layout.
	douyin, _ := miniGamePlatformOf("minigame_douyin")
	dir = t.TempDir()
	p = miniGameTestProject(t, map[string]int{"big/a.bin": 21 * mb}, projectcfg.MiniGameSubpackage{Name: "big", Resources: []string{"big"}})
	if _, err := writeMiniGame(p, douyin, dir, []byte("module"), false); err != nil {
		t.Fatal(err)
	}
	if err := douyin.checkSizes(measureMiniGame(dir)); err == nil || !strings.Contains(err.Error(), "subpackage big is") {
		t.Fatalf("a 21 MB Douyin subpackage: %v", err)
	}
}

// TestMiniGameConfigSaysWhetherTheGameDrawsWithWebGL checks that config.js tells the runtime a game built with shaders, whose loader must take the screen's WebGL 2 context before Go starts.
func TestMiniGameConfigSaysWhetherTheGameDrawsWithWebGL(t *testing.T) {
	mg, _ := miniGamePlatformOf("minigame_wechat")
	for _, gl := range []bool{false, true} {
		dir := t.TempDir()
		if _, err := writeMiniGame(miniGameTestProject(t, map[string]int{"a.txt": 1}), mg, dir, []byte("module"), gl); err != nil {
			t.Fatal(err)
		}
		if got := readMiniGameConfig(t, dir).WebGL; got != gl {
			t.Errorf("built with shaders %v: config.js webgl = %v", gl, got)
		}
	}
}
