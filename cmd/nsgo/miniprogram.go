package main

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

// The miniprogram_<platform> targets write a mini program project for
// WeChat, QQ, Alipay or Douyin: the runtime (miniprogram/, embedded
// here), the app's module brotli compressed in a subpackage of its own, as
// WXWebAssembly and its likes load only files of the code package and
// each package holds at most 2 MB, and the files the platform's developer
// tool reads. The module and the runtime's logic (miniprogram/common) are
// the same on every platform; the render layer is WeChat's
// (miniprogram/wechat), its markup rewritten for QQ and Douyin, or
// Alipay's own (miniprogram/alipay).

//go:embed miniprogram
var miniprogramRuntime embed.FS

// packageLimit is the most a mini program's package may hold, the module's
// subpackage included.
const packageLimit = 2 << 20

// miniProgramPlatform is a platform mini programs run on: the files it
// reads and the developer tool that opens them.
type miniProgramPlatform struct {
	// name follows miniprogram_ in the target's name and names the
	// platform in nsgo.yaml's miniprogram.appid and the runtime's
	// config.js; title in messages.
	name, title string
	// markup, style and script are the extensions of its templates,
	// styles and template scripts. prefix begins its directives (wx:if)
	// and tag is its template scripts' element, which WeChat's markup is
	// rewritten with; Alipay's markup is its own.
	markup, style, script, prefix, tag string
	// project is the file its tool reads the project from, tourist the
	// AppID it previews a project without one of its own with.
	project, tourist string
	// tool is its developer tool on macOS, download where to get it.
	tool, download string
	// canvasNodes is set where a canvas view draws on a canvas node of its own; elsewhere it is shown as a picture, encoded each time it changes.
	canvasNodes bool
}

var miniProgramPlatforms = []miniProgramPlatform{
	{name: "wechat", title: "WeChat", markup: "wxml", style: "wxss", script: "wxs", prefix: "wx:", tag: "wxs", canvasNodes: true,
		project: "project.config.json", tourist: "touristappid", tool: "/Applications/wechatwebdevtools.app",
		download: "https://developers.weixin.qq.com/miniprogram/dev/devtools/download.html"},
	{name: "qq", title: "QQ", markup: "qml", style: "qss", script: "qs", prefix: "qq:", tag: "qs",
		project: "project.config.json", tool: "/Applications/QQ小程序开发者工具.app",
		download: "https://q.qq.com/wiki/tools/devtool/"},
	{name: "alipay", title: "Alipay", markup: "axml", style: "acss", script: "sjs",
		project: "mini.project.json", tool: "/Applications/小程序开发者工具.app",
		download: "https://opendocs.alipay.com/mini/ide/download"},
	{name: "douyin", title: "Douyin", markup: "ttml", style: "ttss", script: "sjs", prefix: "tt:", tag: "sjs",
		project: "project.config.json", tool: "/Applications/抖音开发者工具.app",
		download: "https://developer.open-douyin.com/docs/resource/zh-CN/mini-app/develop/developer-instrument/download/developer-instrument-update-and-download"},
}

// miniProgramTargets are the mini program targets' names.
func miniProgramTargets() []string {
	out := make([]string, len(miniProgramPlatforms))
	for i, mp := range miniProgramPlatforms {
		out[i] = "miniprogram_" + mp.name
	}
	return out
}

// miniProgramPlatformOf returns the platform of a mini program target.
func miniProgramPlatformOf(target string) (miniProgramPlatform, bool) {
	name, ok := strings.CutPrefix(target, "miniprogram_")
	for _, mp := range miniProgramPlatforms {
		if ok && mp.name == name {
			return mp, true
		}
	}
	return miniProgramPlatform{}, false
}

// miniprogramSubpackage is the subpackage the module is in.
const (
	miniprogramSubpackage      = "nsgo-app"
	wechatSpeechPluginName     = "WechatSI"
	wechatSpeechPluginProvider = "wx069ba97219f66d99"
)

// miniprogramTags are the build's tags: the backend, and no shader
// compiler, as the render layer draws no shader.
var miniprogramTags = []string{"nsgominiprogram", "nsgo_noshader"}

// miniProgramJSONEnv keeps mini program modules small even if the app uses jsonv2 on other targets.
func miniProgramJSONEnv(ctx context.Context, dir string, env []string) ([]string, error) {
	cur, err := goExperiment(ctx, dir, env)
	if err != nil {
		return nil, err
	}
	return append(env, "GOEXPERIMENT="+experiments(cur, "nojsonv2")), nil
}

// buildMiniProgram writes the project to dir. The module is built with
// encoding/json's first implementation, which is smaller, and when it is
// still too large for its package, again without inlining.
func buildMiniProgram(ctx context.Context, p *project, mp miniProgramPlatform, dir string) error {
	// Release builds (nsgo build, or nsgo dev -release) omit the dev client; dev builds keep it so DevTools, -highlight, -layout and -trace reach mini programs, still stripped with -s -w to fit the 2 MB package cap.
	if p.Release && p.devClient {
		p.devClient = false
		defer func() { p.devClient = true }()
	}
	tmp, err := os.MkdirTemp("", "nsgo-miniprogram")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	wasm := filepath.Join(tmp, "app.wasm")
	env, err := miniProgramJSONEnv(ctx, p.Dir, []string{"GOOS=js", "GOARCH=wasm"})
	if err != nil {
		return err
	}
	if use, err := shaderUse(ctx, p, env, miniprogramTags...); err != nil {
		return err
	} else if use != "" {
		warnIn(ctx, "%s", miniProgramShaderWarning(use))
	}
	if warning := miniProgramGameWarning(p, mp); warning != "" {
		warnIn(ctx, "%s", warning)
	}
	lazySpecs, lazySubs := wasmLazySpecs(ctx, p, env, miniprogramTags)
	var bundle miniProgramBundle
	if shouldSplitMiniProgram(p, lazySpecs) {
		stage(ctx, "compiling and splitting WebAssembly module")
		raw, err := buildMiniProgramRaw(ctx, p, wasm, env, miniprogramTags, nil, true)
		if err != nil {
			return err
		}
		if bundle, err = splitMiniProgramWasm(raw, p.Wasm, lazySpecs, lazySubs, p.MiniProgram.Subpackages, miniProgramChunkBudget); err != nil {
			return err
		}
	} else {
		module, err := buildMiniProgramModule(ctx, p, wasm, env, miniprogramTags, nil)
		if err != nil {
			return err
		}
		if len(module) > packageLimit {
			stage(ctx, "compiling Go without inlining")
			if module, err = buildMiniProgramModule(ctx, p, wasm, env, miniprogramTags, []string{"-gcflags=all=-l"}); err != nil {
				return err
			}
		}
		if len(module) > packageLimit && p.Wasm.Split != "off" {
			stage(ctx, "splitting WebAssembly module across subpackages")
			raw, err := buildMiniProgramRaw(ctx, p, wasm, env, miniprogramTags, nil, true)
			if err != nil {
				return err
			}
			if bundle, err = splitMiniProgramWasm(raw, p.Wasm, lazySpecs, lazySubs, p.MiniProgram.Subpackages, miniProgramChunkBudget); err != nil {
				// nsgo dev -automation links its agent, which the developer tool's simulator may still load past the limit; builds without it leave it out.
				if !p.devAutomation || p.Release {
					return err
				}
				warnIn(ctx, "the module with -automation's agent could not be split within %s (%v); keeping unsplit module for simulator",
					formatSize(packageLimit), err)
				bundle = miniProgramBundle{Primary: module}
			}
		} else {
			if len(module) > packageLimit {
				if !p.devAutomation || p.Release {
					return fmt.Errorf("the module is %s compressed, past the %s a mini program's package holds; "+
						"leave out what the app does not show on phones, such as the editor or the terminal",
						formatSize(int64(len(module))), formatSize(packageLimit))
				}
				warnIn(ctx, "the module with -automation's agent is %s compressed, past the %s %s's package holds; builds without -automation leave the agent out",
					formatSize(int64(len(module))), formatSize(packageLimit), mp.title)
			}
			bundle = miniProgramBundle{Primary: module}
		}
	}
	// What an earlier build or a packing tool wrote would count against the limits; the project file stays, keeping the AppID a developer tool wrote.
	for _, name := range []string{"nsgo", miniprogramSubpackage, "resources", subpackagesDir} {
		if err := os.RemoveAll(filepath.Join(dir, name)); err != nil {
			return err
		}
	}
	stage(ctx, "writing the project")
	if err := writeMiniProgramBundle(p, mp, dir, bundle); err != nil {
		return err
	}
	return mp.checkSizes(measurePackages(dir))
}

// checkSizes refuses a mini program whose main package or any resource subpackage passes packageLimit after the layout, naming the main package's biggest resources and miniprogram.subpackages.
func (mp miniProgramPlatform) checkSizes(z packageSizes) error {
	if z.main > packageLimit {
		msg := fmt.Sprintf("the main package is %s, past the %s a %s mini program's main package holds", formatSize(z.main), formatSize(packageLimit), mp.title)
		if len(z.biggest) == 0 {
			return errors.New(msg)
		}
		names := make([]string, len(z.biggest))
		for i, f := range z.biggest {
			names[i] = fmt.Sprintf("%s (%s)", f.path, formatSize(f.size))
		}
		return fmt.Errorf("%s; its biggest resources are %s: move resources into subpackages with nsgo.yaml's miniprogram.subpackages, each a name and the resources it takes, preload: true for those the app shows first", msg, strings.Join(names, ", "))
	}
	names := make([]string, 0, len(z.subpackages))
	for name := range z.subpackages {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		if n := z.subpackages[name]; n > packageLimit {
			return fmt.Errorf("subpackage %s is %s, past the %s a %s mini program's subpackage holds", name, formatSize(n), formatSize(packageLimit), mp.title)
		}
	}
	return nil
}

// miniProgramShaderWarning says that use, what shaderUse found, draws nothing in a mini program, whose render layer runs no shader: a program compiled with core's Must functions panics as the app starts.
func miniProgramShaderWarning(use string) string {
	return fmt.Sprintf("%s draws with shaders, which mini programs cannot run: CompileWGSL and CompileShader return errors.ErrUnsupported, MustCompileWGSL and MustCompileShader panic as the app starts, and gpu.View shows its children alone; build a mini game (minigame_wechat, minigame_douyin) to draw them", use)
}

// miniProgramGameWarning says, for a game built for a platform whose mini programs show canvases as pictures, that a canvas redrawn every frame is a PNG round trip per frame there; "" otherwise.
func miniProgramGameWarning(p *project, mp miniProgramPlatform) string {
	if !p.Game || mp.canvasNodes {
		return ""
	}
	var pictures []string
	for _, other := range miniProgramPlatforms {
		if !other.canvasNodes {
			pictures = append(pictures, other.title)
		}
	}
	if n := len(pictures); n > 1 {
		pictures = append(pictures[:n-2], pictures[n-2]+" and "+pictures[n-1])
	}
	return fmt.Sprintf("game: true, but %s mini programs show a canvas as a picture, encoded as a PNG and sent to the render layer each time it changes, so a canvas redrawn every frame plays as a slideshow on miniprogram_%s; build a mini game (minigame_wechat, minigame_douyin) or miniprogram_wechat, which draws canvases on a canvas node",
		strings.Join(pictures, ", "), mp.name)
}

// miniProgramLdflags returns the extra linker flags for a dev mini program module: stripped with -s -w so dev builds fit the 2 MB package cap while keeping full file paths for DevTools and core.App().Development true. Release builds are stripped already.
func miniProgramLdflags(p *project) []string {
	if p.Release {
		return nil
	}
	return []string{"-s -w"}
}

// buildMiniProgramRaw builds the raw uncompressed module to wasm. When
// keepNames is true, -s=false keeps the WebAssembly "name" section so wasmsplit
// can identify runtime, init and lazy-chunk symbols before stripping it again.
func buildMiniProgramRaw(ctx context.Context, p *project, wasm string, env, tags, flags []string, keepNames bool) ([]byte, error) {
	ldflags := miniProgramLdflags(p)
	if keepNames {
		ldflags = append(ldflags, "-s=false")
	}
	if err := goBuildWith(ctx, p, wasm, env, buildExtra{tags: tags, flags: flags}, ldflags...); err != nil {
		return nil, err
	}
	return os.ReadFile(wasm)
}

// buildMiniProgramModule builds the module to wasm with tags, a mini program's or a mini game's, and returns it compressed.
func buildMiniProgramModule(ctx context.Context, p *project, wasm string, env, tags, flags []string) ([]byte, error) {
	data, err := buildMiniProgramRaw(ctx, p, wasm, env, tags, flags, false)
	if err != nil {
		return nil, err
	}
	stage(ctx, "compressing the module")
	return compressBrotliBest(data)
}

// miniprogramConfig is nsgo/config.js: what the runtime starts the app
// with.
type miniprogramConfig struct {
	Platform         string               `json:"platform"`
	Wasm             string               `json:"wasm"`
	WasmChunks       *miniWasmChunks      `json:"wasmChunks,omitempty"`
	Subpackage       string               `json:"subpackage"`
	Subpackages      []resourceSubpackage `json:"subpackages"`
	Assets           map[string]string    `json:"assets"`
	CustomNavigation bool                 `json:"customNavigation"`
	SpeechPlugin     string               `json:"speechPlugin,omitempty"`
	Env              map[string]string    `json:"env"`
}

// writeSubpackagePage writes the stub page a mini program subpackage folder must declare.
func (mp miniProgramPlatform) writeSubpackagePage(sub string) error {
	for name, text := range map[string]string{
		"index.js": "Page({})\n", "index.json": "{}\n", "index." + mp.markup: "<view />\n", "index." + mp.style: "",
	} {
		if err := writeFile(filepath.Join(sub, name), []byte(text)); err != nil {
			return err
		}
	}
	return nil
}

// writeMiniProgram writes the runtime, module and project files for mp to
// dir. A project written before keeps its AppID, which a developer tool
// writes when it imports one with a test account.
func writeMiniProgram(p *project, mp miniProgramPlatform, dir string, module []byte) error {
	return writeMiniProgramBundle(p, mp, dir, miniProgramBundle{Primary: module})
}

func writeMiniProgramBundle(p *project, mp miniProgramPlatform, dir string, bundle miniProgramBundle) error {
	layer := "wechat"
	if mp.name == "alipay" {
		layer = "alipay"
	}
	for _, root := range []string{"common", layer} {
		err := fs.WalkDir(miniprogramRuntime, "miniprogram/"+root, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			data, err := miniprogramRuntime.ReadFile(path)
			if err != nil {
				return err
			}
			name, data := mp.rewrite(strings.TrimPrefix(path, "miniprogram/"+root+"/"), data)
			return writeFile(filepath.Join(dir, name), data)
		})
		if err != nil {
			return err
		}
	}
	atlas := slices.Concat(atlasJS, []byte("\nmodule.exports = drawAtlas\n"))
	if err := writeFile(filepath.Join(dir, "nsgo", "atlas.js"), atlas); err != nil {
		return err
	}
	goroot, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		return err
	}
	exec, err := os.ReadFile(filepath.Join(strings.TrimSpace(string(goroot)), "lib", "wasm", "wasm_exec.js"))
	if err != nil {
		return err
	}
	if err := writeFile(filepath.Join(dir, "nsgo", "wasm_exec.js"), miniprogramExec(exec)); err != nil {
		return err
	}
	sub := filepath.Join(dir, miniprogramSubpackage)
	if err := writeFile(filepath.Join(sub, "app.wasm.br"), bundle.Primary); err != nil {
		return err
	}
	// A subpackage holds at least one page.
	if err := mp.writeSubpackagePage(sub); err != nil {
		return err
	}
	if err := copyResources(p, filepath.Join(dir, "resources")); err != nil {
		return err
	}
	layout, err := layoutResourceSubpackages(dir, "miniprogram.subpackages", p.MiniProgram.Subpackages, mp.writeSubpackagePage)
	if err != nil {
		return err
	}
	wasmChunks, err := layoutSplitSubpackages(dir, bundle.Split, "/", mp.writeSubpackagePage, &layout)
	if err != nil {
		return err
	}
	cfg := miniprogramConfig{Platform: mp.name, Wasm: "/" + miniprogramSubpackage + "/app.wasm.br", WasmChunks: wasmChunks, Subpackage: miniprogramSubpackage,
		Subpackages: layout.subpackages, Assets: layout.assets,
		CustomNavigation: p.MiniProgram.CustomNavigation, Env: map[string]string{}}
	if cfg.Subpackages == nil {
		cfg.Subpackages = []resourceSubpackage{}
	}
	if cfg.Assets == nil {
		cfg.Assets = map[string]string{}
	}
	if mp.name == "wechat" && strings.TrimSpace(p.MiniProgram.WeChatSpeechPlugin) != "" {
		cfg.SpeechPlugin = wechatSpeechPluginName
	}
	if p.Updates.Channel != "" {
		cfg.Env["NSGO_UPDATE_CHANNEL"] = p.Updates.Channel
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	if err := writeFile(filepath.Join(dir, "nsgo", "config.js"), fmt.Appendf(nil, "module.exports = %s\n", data)); err != nil {
		return err
	}
	files := map[string]any{"app.json": mp.app(p, layout)}
	if project := mp.projectFile(p, dir); project != nil {
		files[mp.project] = project
	}
	if mp.name == "wechat" {
		files["sitemap.json"] = map[string]any{"rules": []any{map[string]any{"action": "allow", "page": "*"}}}
	}
	for name, v := range files {
		data, err := json.MarshalIndent(v, "", "  ")
		if err != nil {
			return err
		}
		if err := writeFile(filepath.Join(dir, name), append(data, '\n')); err != nil {
			return err
		}
	}
	return nil
}

// rewrite returns a file of WeChat's render layer, its name and contents,
// as mp reads it: with mp's extensions, directives and template scripts.
// Other files stay as they are.
func (mp miniProgramPlatform) rewrite(name string, data []byte) (string, []byte) {
	if mp.name == "wechat" || mp.name == "alipay" {
		return name, data
	}
	base, ext, _ := strings.Cut(filepath.Base(name), ".")
	switch ext {
	case "wxml":
		text := strings.NewReplacer(`wx:`, mp.prefix, "<wxs ", "<"+mp.tag+" ", `src="./index.wxs"`, `src="./index.`+mp.script+`"`).
			Replace(string(data))
		return filepath.Join(filepath.Dir(name), base+"."+mp.markup), []byte(text)
	case "wxss":
		return filepath.Join(filepath.Dir(name), base+"."+mp.style), data
	case "wxs":
		return filepath.Join(filepath.Dir(name), base+"."+mp.script), data
	}
	return name, data
}

// app is mp's app.json: the page, the module's subpackage and nsgo.yaml's
// resource subpackages (preloaded ones listed in preloadRule too), and the
// window, colored for the app's appearance.
func (mp miniProgramPlatform) app(p *project, layout resourceLayout) map[string]any {
	dark := p.Appearance == "dark"
	back := map[bool]string{false: "#ffffff", true: "#000000"}[dark]
	subPackages := []any{map[string]any{"root": miniprogramSubpackage, "name": miniprogramSubpackage, "pages": []string{"index"}}}
	preload := []string{miniprogramSubpackage}
	for _, s := range layout.subpackages {
		subPackages = append(subPackages, map[string]any{
			"root":  strings.TrimSuffix(s.Root, "/"),
			"name":  s.Name,
			"pages": []string{"index"},
		})
		if s.Preload {
			preload = append(preload, s.Name)
		}
	}
	app := map[string]any{
		"pages":       []string{"pages/index/index"},
		"subPackages": subPackages,
		"preloadRule": map[string]any{"pages/index/index": map[string]any{"network": "all", "packages": preload}},
	}
	if mp.name == "alipay" {
		window := map[string]any{"defaultTitle": p.Name, "titleBarColor": back, "backgroundColor": back}
		if p.MiniProgram.CustomNavigation {
			window["transparentTitle"] = "always"
		}
		app["window"] = window
		return app
	}
	window := map[string]any{"navigationBarTitleText": p.Name, "navigationBarBackgroundColor": back,
		"navigationBarTextStyle": map[bool]string{false: "black", true: "white"}[dark], "backgroundColor": back}
	if p.MiniProgram.CustomNavigation {
		window["navigationStyle"] = "custom"
	}
	app["window"] = window
	if mp.name == "wechat" {
		app["style"] = "v2"
		app["sitemapLocation"] = "sitemap.json"
		app["lazyCodeLoading"] = "requiredComponents"
		if p.Appearance == "" {
			app["darkmode"] = false
		}
		if v := strings.TrimSpace(p.MiniProgram.WeChatSpeechPlugin); v != "" {
			app["plugins"] = map[string]any{
				wechatSpeechPluginName: map[string]any{
					"version":  v,
					"provider": wechatSpeechPluginProvider,
				},
			}
		}
	}
	return app
}

// projectFile is the project file mp's developer tool reads, with
// nsgo.yaml's AppID, else the one the file holds, else mp's tourist one.
// QQ and Douyin's tools ask for an AppID when there is none.
func (mp miniProgramPlatform) projectFile(p *project, dir string) map[string]any {
	if mp.name == "alipay" {
		return map[string]any{"format": 2, "compileType": "mini", "compileOptions": map[string]any{"component2": true}}
	}
	appid := p.MiniProgram.AppID[mp.name]
	if appid == "" {
		var kept struct {
			AppID string `json:"appid"`
		}
		if data, err := os.ReadFile(filepath.Join(dir, mp.project)); err == nil && json.Unmarshal(data, &kept) == nil &&
			kept.AppID != mp.tourist {
			appid = kept.AppID
		}
	}
	if appid == "" {
		appid = mp.tourist
	}
	project := map[string]any{
		"description": p.Name + " (" + p.ID + "), an NSGo app",
		"projectname": p.Name,
		"compileType": "miniprogram",
		// urlCheck is off: an app's images reach any host while it is
		// developed; a released mini program lists its domains.
		"setting":     map[string]any{"es6": true, "enhance": true, "minified": true, "urlCheck": false},
		"packOptions": map[string]any{"ignore": []any{}, "include": []any{}},
	}
	if appid != "" {
		project["appid"] = appid
	}
	if mp.name == "wechat" {
		project["libVersion"] = "3.0.0"
	}
	return project
}

// miniprogramExec is Go's wasm_exec.js as a module the runtime calls with
// the global object Go runs in and what the mini program lacks: browsers'
// TextEncoder, performance and crypto, and WebAssembly, whose Instance it
// checks the module against while WXWebAssembly makes its own.
func miniprogramExec(src []byte) []byte {
	var b bytes.Buffer
	b.WriteString("// Go's wasm_exec.js (" + runtime.Version() + "), as a function of the globals it reaches.\n")
	b.WriteString("module.exports = function (globalThis, TextEncoder, TextDecoder, performance, crypto, WebAssembly) {\n")
	b.WriteString("const setTimeout = globalThis.setTimeout, clearTimeout = globalThis.clearTimeout;\n")
	b.WriteString("const fs = { writeSync: (fd, buf) => globalThis.fs.writeSync(fd, buf) };\n")
	b.Write(src)
	b.WriteString("\n};\n")
	return b.Bytes()
}

func writeFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// configureMiniProgramDev sets p's dev server address and run token for a mini program dev build, or clears them for -release builds so they match nsgo build.
func configureMiniProgramDev(p *project, opts devOptions) {
	if opts.server != nil && !opts.release {
		p.devURL, p.devToken = opts.server.url(), opts.server.token
	} else {
		p.devURL, p.devToken = "", ""
	}
	if opts.release {
		p.devClient = false
	}
}

// miniprogramSession writes the project into the dev cache and opens it in mp's developer tool: WeChat DevTools after each successful build, as it loads a rebuild only when the project is opened again, and the other tools once, as opening again would only bring their window forward on every rebuild.
func miniprogramSession(mp miniProgramPlatform, opts devOptions) session {
	dir := func(p *project) string { return p.cache("dev", "miniprogram_"+mp.name) }
	opened := false
	return session{
		build: func(ctx context.Context, p *project) error {
			configureMiniProgramDev(p, opts)
			return buildMiniProgram(ctx, p, mp, dir(p))
		},
		start: func(ctx context.Context, p *project) (app, error) {
			running := app{stop: func() {}}
			if opened && mp.name != "wechat" {
				return running, nil
			}
			note("%s", rel(dir(p)))
			if err := openMiniProgramProject(ctx, mp, dir(p)); err != nil {
				return running, err
			}
			opened = true
			return running, nil
		},
	}
}

// devToolsCLI is WeChat DevTools' command line on this machine, "" when
// it is not installed.
func devToolsCLI() string {
	var paths []string
	switch runtime.GOOS {
	case "darwin":
		paths = []string{"/Applications/wechatwebdevtools.app/Contents/MacOS/cli"}
	case "windows":
		paths = []string{`C:\Program Files (x86)\Tencent\微信web开发者工具\cli.bat`, `C:\Program Files\Tencent\微信web开发者工具\cli.bat`}
	}
	for _, p := range paths {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

// canOpenMiniProgram reports whether this machine opens mp's projects:
// WeChat's with DevTools' command line, the others' tools on macOS.
func canOpenMiniProgram(mp miniProgramPlatform) bool {
	if mp.name == "wechat" {
		return devToolsCLI() != ""
	}
	if runtime.GOOS != "darwin" {
		return false
	}
	_, err := os.Stat(mp.tool)
	return err == nil
}

// openMiniProgram opens the project in mp's developer tool: WeChat
// DevTools through its command line, whose service port must be on
// (Settings, Security), and the others as macOS opens a folder in an app.
func openMiniProgram(ctx context.Context, mp miniProgramPlatform, dir string) error {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	if !canOpenMiniProgram(mp) {
		return fmt.Errorf("%s's developer tool is not installed here: get it at %s, then open %s", mp.title, mp.download, rel(dir))
	}
	return openMiniProgramAt(ctx, mp, abs, devToolsCLI())
}

// openMiniProgramProject and runMiniProgramCommand are openMiniProgram and run, replaced by tests.
var (
	openMiniProgramProject = openMiniProgram
	runMiniProgramCommand  = run
)

func openMiniProgramAt(ctx context.Context, mp miniProgramPlatform, abs, cli string) error {
	if mp.name == "wechat" {
		// WeChat DevTools' open command neither compiles a project nor loads a rebuild into one already open. Closing it first makes the following auto command compile and load the fresh files on every -run and dev rebuild. Closing a project that is not open fails, which is safe to ignore.
		if err := runMiniProgramCommand(ctx, cli, "close", "--project", abs); err != nil && ctx.Err() != nil {
			return ctx.Err()
		}
		return runMiniProgramCommand(ctx, cli, "auto", "--project", abs)
	}
	return runMiniProgramCommand(ctx, "open", "-a", mp.tool, abs)
}
