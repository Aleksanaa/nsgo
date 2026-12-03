package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// miniPublishTarget is a mini game or mini program target nsgo publish miniprogram uploads: its platform (wechat or douyin) and whether it is a mini game.
type miniPublishTarget struct {
	name, platform string
	game           bool
}

// miniPublishTargets are the targets publish miniprogram takes. The mini game targets are named here rather than taken from the target table so this command accepts them whichever lands first.
var miniPublishTargets = []miniPublishTarget{
	{name: "minigame_wechat", platform: "wechat", game: true},
	{name: "minigame_douyin", platform: "douyin", game: true},
	{name: "miniprogram_wechat", platform: "wechat"},
	{name: "miniprogram_douyin", platform: "douyin"},
}

func miniPublishTargetOf(name string) (miniPublishTarget, bool) {
	for _, t := range miniPublishTargets {
		if t.name == name {
			return t, true
		}
	}
	return miniPublishTarget{}, false
}

// release is where nsgo build puts the target's project in the releases directory.
func (t miniPublishTarget) release() string {
	if t.game {
		return "minigame/" + t.platform
	}
	return "miniprogram/" + t.platform
}

// compileType is project.config.json's compileType for the target's kind.
func (t miniPublishTarget) compileType() string {
	if t.game {
		return "game"
	}
	return "miniprogram"
}

// appIDKey is the nsgo.yaml key that names the target's AppID, by platform.
func (t miniPublishTarget) appIDKey() string {
	if t.game {
		return "minigame.appid"
	}
	return "miniprogram.appid"
}

// projectAppID is the AppID nsgo.yaml gives the target's project, built in dir, as nsgo build resolves it: a mini program's miniprogram.appid; a mini game's minigame.appid, else the AppID its built project.config.json keeps, else its miniprogram.appid with build's warning; "" for none.
func (t miniPublishTarget) projectAppID(ctx context.Context, p *project, dir string) string {
	if !t.game {
		return p.MiniProgram.AppID[t.platform]
	}
	mg, _ := miniGamePlatformOf(t.name)
	id, from := mg.appID(p, dir)
	switch from {
	case appIDMiniProgram:
		mg.warnMiniProgramAppID(ctx)
	case appIDTourist:
		return ""
	}
	return id
}

func (t miniPublishTarget) title() string {
	vendor := map[string]string{"wechat": "WeChat", "douyin": "Douyin"}[t.platform]
	if t.game {
		return vendor + " mini game"
	}
	return vendor + " mini program"
}

// miniPublishTimeouts bound each step that runs a vendor tool: the preflight, a preview and an upload. Tests shorten them.
var miniPublishTimeouts = struct{ check, preview, upload time.Duration }{2 * time.Minute, 5 * time.Minute, 15 * time.Minute}

// wechatDevToolsCLI finds WeChat DevTools' command line, replaced by tests.
var wechatDevToolsCLI = devToolsCLI

var (
	miniPublishVersion = regexp.MustCompile(`^\d+\.\d+\.\d+$`)
	miniPublishAppID   = regexp.MustCompile(`^[A-Za-z0-9]{1,32}$`)
	// WeChat's server answers a key whose IP allowlist misses the caller with -10008 and "invalid ip: <address>"; the number alone means something else inside miniprogram-ci, so the text is what counts.
	wechatInvalidIP = regexp.MustCompile(`(?i)invalid ip:\s*([0-9a-f:.]*[0-9a-f])`)
	// pemBlock matches a PEM body, also one cut short or echoed with escaped newlines.
	pemBlock = regexp.MustCompile(`(?s)-----BEGIN.*?(?:-----END[^\r\n]*?-----|$)`)
	// douyinNotLoggedIn matches what tmg and tma print without a login: "请先登录" without a user, "检测到本地无 Cookie，请重新登录" without a cookie, "尚未登录" on a 401, and check-session's "❌ 未登录(Not logged in, ...)".
	douyinNotLoggedIn = regexp.MustCompile(`(?i)请先登录|请重新登录|尚未登录|未登录|not logged in|not login|please login|login first`)
	devToolsLoggedOut = regexp.MustCompile(`(?i)"?login"?\s*:\s*false`)
)

const miniPublishDescLimit = 200

type miniPublishOptions struct {
	target, version, desc, preview string
	check                          bool
}

// miniPublisher holds what one publish miniprogram run needs once everything is checked: the built project, the AppID, and the tool it drives.
type miniPublisher struct {
	t                    miniPublishTarget
	dir, appID           string
	version, desc        string
	tool                 string // the vendor tool's executable
	ci                   bool   // tool is miniprogram-ci, which takes the upload key
	key, keyPath, keyDir string // the upload key, its file, and the temporary directory publish wrote it to
	env                  []string
}

// publishMiniProgram previews or uploads a built WeChat or Douyin mini game or mini program through the vendor's command line tool.
func publishMiniProgram(ctx context.Context, args []string) error {
	flags := flag.NewFlagSet("publish miniprogram", flag.ExitOnError)
	var o miniPublishOptions
	flags.StringVar(&o.target, "target", "", "the `target`: minigame_wechat, minigame_douyin, miniprogram_wechat or miniprogram_douyin")
	flags.StringVar(&o.version, "version", "", "the upload's `version`, major.minor.patch (default: nsgo.yaml's version)")
	flags.StringVar(&o.desc, "desc", "", "the upload's `description`, at most 200 characters (default: nsgo <version>)")
	flags.StringVar(&o.preview, "preview", "", "preview instead of uploading, writing the QR code to this PNG `file`")
	flags.BoolVar(&o.check, "check", false, "only check that the tool, its login or the upload key, the AppID and, for WeChat with an upload key, its IP allowlist let this machine upload")
	if err := parseCommand(flags, args, 1); err != nil {
		return err
	}
	m, err := prepareMiniPublish(ctx, o, flags.Arg(0), os.Getenv("NSGO_MINIPROGRAM_UPLOAD_KEY"), strings.TrimSpace(os.Getenv("NSGO_MINIPROGRAM_APP_ID")))
	if err != nil {
		return err
	}
	defer m.close()
	switch {
	case o.check:
		return m.checkUpload(ctx)
	case o.preview != "":
		return m.previewTo(ctx, o.preview)
	}
	return m.upload(ctx)
}

// prepareMiniPublish checks everything that needs no network, finds the tool and writes a key given as text to a private file, before any step runs.
func prepareMiniPublish(ctx context.Context, o miniPublishOptions, path, key, envAppID string) (*miniPublisher, error) {
	t, ok := miniPublishTargetOf(o.target)
	if !ok {
		names := make([]string, len(miniPublishTargets))
		for i, t := range miniPublishTargets {
			names[i] = t.name
		}
		if o.target == "" {
			return nil, fmt.Errorf("publish miniprogram: set -target to one of %s", strings.Join(names, ", "))
		}
		return nil, fmt.Errorf("publish miniprogram: -target %q is not one of %s", o.target, strings.Join(names, ", "))
	}
	if o.check && o.preview != "" {
		return nil, errors.New("publish miniprogram: -check and -preview each run on their own; pass one")
	}
	dir, p, err := locateMiniPublish(t, path)
	if err != nil {
		return nil, err
	}
	built, err := readMiniProjectConfig(dir)
	if err != nil {
		return nil, err
	}
	if built.CompileType != "" && built.CompileType != t.compileType() {
		return nil, fmt.Errorf("publish miniprogram: %s holds a project of compileType %q, not a %s's %q; build -target %s, or pass the target it was built for", rel(dir), built.CompileType, t.title(), t.compileType(), t.name)
	}
	m := &miniPublisher{t: t, dir: dir, version: o.version, desc: o.desc}
	if m.version == "" && p != nil {
		m.version = p.Version
	}
	if !miniPublishVersion.MatchString(m.version) {
		if m.version == "" {
			return nil, errors.New("publish miniprogram: set -version to the upload's version, major.minor.patch")
		}
		return nil, fmt.Errorf("publish miniprogram: version %q is not major.minor.patch", m.version)
	}
	if m.desc == "" {
		// Douyin requires a description; WeChat shows it beside the version.
		m.desc = "nsgo " + m.version
	}
	if n := utf8.RuneCountInString(m.desc); n > miniPublishDescLimit {
		return nil, fmt.Errorf("publish miniprogram: -desc is %d characters; WeChat and Douyin take at most %d", n, miniPublishDescLimit)
	}
	m.appID = envAppID
	if m.appID == "" && p != nil {
		m.appID = t.projectAppID(ctx, p, dir)
	}
	if m.appID == "" {
		m.appID = built.AppID
	}
	if err := t.checkAppID(m.appID); err != nil {
		return nil, err
	}
	key = strings.TrimSpace(key)
	m.ci = t.platform == "wechat" && key != ""
	if !m.ci && built.AppID != m.appID {
		// DevTools, tmg and tma upload with the AppID in project.config.json, whatever this command is told.
		return nil, fmt.Errorf("publish miniprogram: %s was built for AppID %q, not %s; build it again with %s.%s set in nsgo.yaml", rel(filepath.Join(dir, "project.config.json")), built.AppID, m.appID, t.appIDKey(), t.platform)
	}
	if err := m.findTool(); err != nil {
		return nil, err
	}
	m.env = os.Environ()
	if m.ci {
		// Resolve WeChat's servers over IPv4 first: a Mac's rotating temporary IPv6 addresses make an allowlisted one go stale.
		m.env = withNodeOption(m.env, "--dns-result-order=ipv4first")
	}
	if key != "" {
		if err := m.useKey(key); err != nil {
			return nil, err
		}
	}
	return m, nil
}

// locateMiniPublish returns the built project's directory: path itself when it holds a built project (project.config.json and no nsgo.yaml), else the project at path's release directory for t, with the project.
func locateMiniPublish(t miniPublishTarget, path string) (string, *project, error) {
	if path == "" {
		path = "."
	}
	if regularFile(filepath.Join(path, "project.config.json")) && !regularFile(filepath.Join(path, "nsgo.yaml")) {
		abs, err := filepath.Abs(path)
		return abs, nil, err
	}
	p, err := load(path)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil, fmt.Errorf("publish miniprogram: %s is neither an NSGo project nor a built %s's project (no nsgo.yaml or project.config.json)", rel(path), t.title())
	}
	if err != nil {
		return "", nil, err
	}
	dir := filepath.Join(p.releaseDir(), filepath.FromSlash(t.release()))
	if !regularFile(filepath.Join(dir, "project.config.json")) {
		return "", nil, fmt.Errorf("publish miniprogram: %s needs a completed nsgo build -target %s (missing %s)", t.name, t.name, rel(filepath.Join(dir, "project.config.json")))
	}
	return dir, p, nil
}

func regularFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

type miniProjectConfig struct {
	AppID       string `json:"appid"`
	CompileType string `json:"compileType"`
}

func readMiniProjectConfig(dir string) (miniProjectConfig, error) {
	var c miniProjectConfig
	data, err := os.ReadFile(filepath.Join(dir, "project.config.json"))
	if err != nil {
		return c, err
	}
	if err := json.Unmarshal(data, &c); err != nil {
		return c, fmt.Errorf("publish miniprogram: %s: %w", rel(filepath.Join(dir, "project.config.json")), err)
	}
	return c, nil
}

// checkAppID refuses a missing AppID and the tourist one, neither of which can upload.
func (t miniPublishTarget) checkAppID(appID string) error {
	if appID == "" {
		return fmt.Errorf("publish miniprogram: set miniprogram.appid.%s in nsgo.yaml, or NSGO_MINIPROGRAM_APP_ID, to the %s's AppID", t.platform, t.title())
	}
	if strings.EqualFold(appID, "touristappid") {
		return fmt.Errorf("publish miniprogram: the tourist AppID only previews in the developer tool and cannot upload; set miniprogram.appid.%s in nsgo.yaml, or NSGO_MINIPROGRAM_APP_ID, to the %s's own AppID", t.platform, t.title())
	}
	prefix := map[string]string{"wechat": "wx", "douyin": "tt"}[t.platform]
	if !miniPublishAppID.MatchString(appID) || !strings.HasPrefix(strings.ToLower(appID), prefix) {
		return fmt.Errorf("publish miniprogram: %q is not a %s AppID, which starts with %s", appID, t.title(), prefix)
	}
	return nil
}

// findTool picks the vendor tool: miniprogram-ci for WeChat with an upload key, else WeChat DevTools' command line; tmg for Douyin's mini games and tma for its mini programs.
func (m *miniPublisher) findTool() error {
	var name, install string
	switch {
	case m.ci:
		name, install = "miniprogram-ci", "npm install -g miniprogram-ci (Node 16.1 or later)"
	case m.t.platform == "wechat":
		if m.tool = wechatDevToolsCLI(); m.tool == "" {
			wechat, _ := miniProgramPlatformOf("miniprogram_wechat")
			return fmt.Errorf("publish miniprogram: set NSGO_MINIPROGRAM_UPLOAD_KEY to the %s's code upload key for miniprogram-ci, or install WeChat DevTools (%s), log in, and turn its service port on (Settings, Security)", m.t.title(), wechat.download)
		}
		return nil
	case m.t.game:
		name, install = "tmg", "npm install -g tt-minigame-ide-cli, then run tmg login once"
	default:
		name, install = "tma", "npm install -g tt-ide-cli (Node 18.17 or later)"
	}
	path, err := exec.LookPath(name)
	if err != nil {
		return fmt.Errorf("publish miniprogram: %s needs %s on PATH: %s", m.t.title(), name, install)
	}
	m.tool = path
	return nil
}

// withNodeOption adds option to NODE_OPTIONS in env, keeping the options already there.
func withNodeOption(env []string, option string) []string {
	out := slices.Clone(env)
	for i, kv := range out {
		if v, ok := strings.CutPrefix(kv, "NODE_OPTIONS="); ok {
			out[i] = "NODE_OPTIONS=" + strings.TrimSpace(v+" "+option)
			return out
		}
	}
	return append(out, "NODE_OPTIONS="+option)
}

// useKey takes NSGO_MINIPROGRAM_UPLOAD_KEY: for miniprogram-ci a PEM key, written to a private temporary file, or a path to one; for tma a token. Errors never show it.
func (m *miniPublisher) useKey(key string) error {
	m.key = key
	switch {
	case m.t.platform == "douyin" && m.t.game:
		// tmg has no token login; it uploads with the session tmg login keeps.
		m.key = ""
		return nil
	case m.t.platform == "douyin":
		return nil
	case strings.Contains(key, "-----BEGIN"):
		dir, err := os.MkdirTemp("", "nsgo-miniprogram-key-*")
		if err != nil {
			return err
		}
		m.keyDir = dir
		m.keyPath = filepath.Join(dir, "private."+m.appID+".key")
		if err := os.WriteFile(m.keyPath, []byte(key+"\n"), 0o600); err != nil {
			m.close()
			return errors.New("publish miniprogram: cannot write the upload key to a temporary file")
		}
		return nil
	}
	abs, err := filepath.Abs(key)
	if err != nil || !regularFile(abs) {
		return errors.New("publish miniprogram: NSGO_MINIPROGRAM_UPLOAD_KEY holds neither a PEM private key nor the path of a key file")
	}
	m.keyPath = abs
	return nil
}

// close removes the key file publish wrote.
func (m *miniPublisher) close() {
	if m.keyDir != "" {
		os.RemoveAll(m.keyDir)
		m.keyDir = ""
	}
}

// scrub removes the key, its file's path and that file's directory, in the forms tools print paths in, and any PEM body from text.
func (m *miniPublisher) scrub(text string) string {
	return scrubMiniPublish(text, m.key, m.keyPath)
}

func scrubMiniPublish(text, key, keyPath string) string {
	if key != "" {
		text = strings.ReplaceAll(text, key, "[redacted key]")
	}
	if keyPath != "" {
		sources := []string{keyPath}
		// The directory, cut at either separator so a Windows path reads the same on any host; never a root, which would swallow every path.
		if i := strings.LastIndexAny(keyPath, `/\`); i > 0 {
			if d := keyPath[:i]; !strings.HasSuffix(d, ":") {
				sources = append(sources, d)
			}
		}
		for _, source := range sources {
			for _, form := range []string{source, strings.ReplaceAll(source, `\`, "/"), strings.ReplaceAll(source, `\`, `\\`)} {
				text = strings.ReplaceAll(text, form, "[redacted key path]")
			}
		}
	}
	return pemBlock.ReplaceAllString(text, "[redacted key]")
}

// run runs the tool with args within timeout, and returns its output scrubbed. A failure's error carries that output but never the arguments, which hold the key's path or a token.
func (m *miniPublisher) run(ctx context.Context, timeout time.Duration, what string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, m.tool, args...)
	cmd.Env = m.env
	// Node tools leave helpers holding the output pipe; stop waiting for them once the tool itself has exited or been killed.
	cmd.WaitDelay = 5 * time.Second
	out, err := cmd.CombinedOutput()
	text := strings.TrimSpace(m.scrub(string(out)))
	// The address is read before scrubbing, which removes everything after a PEM body cut short.
	ip := wechatInvalidIP.FindSubmatch(out)
	if err == nil {
		return text, nil
	}
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return text, fmt.Errorf("publish miniprogram: %s timed out after %s\n%s", what, timeout, text)
	}
	if m.ci && ip != nil {
		return text, fmt.Errorf("publish miniprogram: WeChat refuses this upload key from %s: add the address to the key's IP allowlist (WeChat Official Accounts Platform, Development, Development settings, code upload), or turn the allowlist off\n%s", ip[1], text)
	}
	return text, m.failed(what, text, m.scrub(err.Error()))
}

// failed is the error of a step that failed, whether or not the tool exited non-zero: text is its scrubbed output, cause what went wrong. A Douyin login problem in the output turns into the login to make.
func (m *miniPublisher) failed(what, text, cause string) error {
	if m.t.platform == "douyin" && douyinNotLoggedIn.MatchString(text) {
		login := "run tmg login once on this machine"
		if !m.t.game {
			login = "set NSGO_MINIPROGRAM_UPLOAD_KEY to a Douyin CLI token, or run tma login once on this machine"
		}
		return fmt.Errorf("publish miniprogram: %s failed: Douyin's tool is not logged in; %s\n%s", what, login, text)
	}
	return fmt.Errorf("publish miniprogram: %s failed: %s\n%s", what, cause, text)
}

// expect runs the tool as run does, and fails too when the output lacks want, the text the tool prints on success: tmg and tma log a failed upload, set-app-config or check-session and still exit 0.
func (m *miniPublisher) expect(ctx context.Context, timeout time.Duration, what, want string, args ...string) error {
	text, err := m.run(ctx, timeout, what, args...)
	if err == nil && !strings.Contains(text, want) {
		err = m.failed(what, text, fmt.Sprintf("it exited without printing %q", want))
	}
	return err
}

// ciArgs are miniprogram-ci's arguments for command on the project in dir.
func (m *miniPublisher) ciArgs(command, dir string, robot int) []string {
	projectType := "miniProgram"
	if m.t.game {
		projectType = "miniGame"
	}
	return []string{command, "--pp", dir, "--pkp", m.keyPath, "--appid", m.appID, "--pt", projectType,
		"--uv", m.version, "--ud", m.desc, "-r", fmt.Sprint(robot), "--use-project-config", "--locales", "en"}
}

// login gives tma the token for the AppID, which it keeps in its own configuration.
func (m *miniPublisher) login(ctx context.Context) error {
	if m.t.platform != "douyin" || m.t.game || m.key == "" {
		return nil
	}
	return m.expect(ctx, miniPublishTimeouts.check, "tma set-app-config", "Set app config success", "set-app-config", m.appID, "--token", m.key)
}

// checkUpload runs the preflight: with miniprogram-ci, a preview of a throwaway project with the key, whose refusal names the address to allowlist; with DevTools, whether it is logged in; with tma and no token, whether its login holds; with tmg, a query of the AppID's released version, which needs tmg's login.
func (m *miniPublisher) checkUpload(ctx context.Context) error {
	step := begin("checking %s uploads for %s", m.t.title(), m.appID)
	var err error
	done := m.t.title() + " " + m.appID + " can upload from this machine"
	switch {
	case m.ci:
		err = m.checkKey(ctx)
	case m.t.platform == "wechat":
		var out string
		if out, err = m.run(ctx, miniPublishTimeouts.check, "WeChat DevTools islogin", "islogin", "--lang", "en"); err == nil && devToolsLoggedOut.MatchString(out) {
			err = errors.New("publish miniprogram: WeChat DevTools is not logged in; log in to it, or set NSGO_MINIPROGRAM_UPLOAD_KEY to use miniprogram-ci")
		}
	case m.t.game:
		// tmg has no session check; version reads the AppID from project.config.json and asks Douyin with the login's cookie, and unlike tmg's other commands sets a failing exit status when that fails.
		_, err = m.run(ctx, miniPublishTimeouts.check, "tmg version", "version", m.dir)
	case m.key != "":
		// set-app-config only stores the token, and check-session checks the login a token stands in for, so nothing checks the token before it is used.
		if err = m.login(ctx); err == nil {
			done = "tma holds the token for " + m.appID + "; Douyin checks it on the first preview or upload"
		}
	default:
		// check-session prints "✅ 已登录(Logged in with <user>)" or "❌ 未登录(Not logged in, ...)" and exits 0 either way.
		err = m.expect(ctx, miniPublishTimeouts.check, "tma check-session", "已登录(Logged in", "check-session")
	}
	if err != nil {
		step.fail()
		return err
	}
	step.done(done, "")
	return nil
}

// checkKey previews a throwaway project of the target's kind with the key: WeChat checks the key and its IP allowlist before it looks at the code.
func (m *miniPublisher) checkKey(ctx context.Context) error {
	dir, err := os.MkdirTemp("", "nsgo-miniprogram-check-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	files := map[string]string{
		"project.config.json": fmt.Sprintf(`{"appid":%q,"compileType":%q}`, m.appID, m.t.compileType()),
	}
	if m.t.game {
		files["game.js"] = ""
		files["game.json"] = `{"deviceOrientation":"portrait"}`
	} else {
		files["app.js"] = "App({})"
		files["app.json"] = `{"pages":["pages/index/index"]}`
		files["pages/index/index.js"] = "Page({})"
		files["pages/index/index.json"] = "{}"
		files["pages/index/index.wxml"] = "<view></view>"
	}
	for name, body := range files {
		if err := writeFile(filepath.Join(dir, filepath.FromSlash(name)), []byte(body)); err != nil {
			return err
		}
	}
	args := append(m.ciArgs("preview", dir, 2), "--qrcode-format", "image", "--qrcode-output-dest", filepath.Join(dir, "qr.png"))
	_, err = m.run(ctx, miniPublishTimeouts.check, "miniprogram-ci preflight", args...)
	return err
}

// previewTo uploads a preview and writes its QR code to png, then prints the image's file URL, which the game editor shows.
func (m *miniPublisher) previewTo(ctx context.Context, png string) error {
	abs, err := filepath.Abs(png)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		return err
	}
	os.Remove(abs) // A QR code left from an earlier run must not pass for this one's.
	if err := m.login(ctx); err != nil {
		return err
	}
	var args []string
	switch {
	case m.ci:
		args = append(m.ciArgs("preview", m.dir, 1), "--qrcode-format", "image", "--qrcode-output-dest", abs)
	case m.t.platform == "wechat":
		args = []string{"preview", "--project", m.dir, "--qr-format", "image", "--qr-output", abs, "--lang", "en"}
	case m.t.game:
		args = []string{"preview", m.dir, "--output", abs}
	default:
		args = []string{"preview", m.dir, "--qrcode-output", abs}
	}
	step := begin("previewing %s %s", m.t.title(), m.appID)
	what := m.t.title() + " preview"
	text, err := m.run(ctx, miniPublishTimeouts.preview, what, args...)
	if err == nil && !regularFile(abs) {
		// tmg and tma log a failed preview and still exit 0; the QR code they did not write is the sign.
		err = m.failed(what, text, "it wrote no QR code at "+rel(abs))
	}
	if err != nil {
		step.fail()
		return err
	}
	step.done("previewed "+m.t.title()+" "+m.appID, "")
	note("scan %s", rel(abs))
	fmt.Println((&url.URL{Scheme: "file", Path: fileURLPath(abs)}).String())
	return nil
}

// fileURLPath is abs as a file URL's path, with the leading slash a Windows drive needs.
func fileURLPath(abs string) string {
	p := filepath.ToSlash(abs)
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	return p
}

// upload uploads the built project as version, with its description, for the platform's review.
func (m *miniPublisher) upload(ctx context.Context) error {
	if err := m.login(ctx); err != nil {
		return err
	}
	var args []string
	switch {
	case m.ci:
		args = m.ciArgs("upload", m.dir, 1)
	case m.t.platform == "wechat":
		args = []string{"upload", "--project", m.dir, "-v", m.version, "-d", m.desc, "--lang", "en"}
	default:
		args = []string{"upload", m.dir, "-v", m.version, "-c", m.desc}
	}
	step := begin("uploading %s %s %s", m.t.title(), m.appID, m.version)
	what := m.t.title() + " upload"
	var err error
	if m.t.platform == "douyin" {
		// tmg and tma log a failed upload, a rejected package or a missing login, and still exit 0.
		err = m.expect(ctx, miniPublishTimeouts.upload, what, "Upload success", args...)
	} else {
		_, err = m.run(ctx, miniPublishTimeouts.upload, what, args...)
	}
	if err != nil {
		step.fail()
		return err
	}
	step.done("uploaded "+m.t.title()+" "+m.appID+" "+m.version, "")
	return nil
}
