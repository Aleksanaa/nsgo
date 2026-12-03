package main

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

const (
	miniTestWeChatAppID = "wx0123456789abcdef"
	miniTestDouyinAppID = "tt0123456789abcdef"
	miniTestPEM         = "-----BEGIN PRIVATE KEY-----\nMIIEvQIBADANBgkqhkiG9w0BAQEFAASCtestonly\n-----END PRIVATE KEY-----"
)

// miniTestTool is a vendor tool stand-in: it logs each argument on a line and "--" after them, writes a QR code where it is told to, copies the key file it is given beside the log, prints the success lines tmg and tma print, and fails as NSGO_MP_TEST_MODE asks. Its login and fail modes exit 0 after printing tmg's and tma's own messages, as those tools do; only tmg version sets a failing exit status.
const miniTestTool = `#!/bin/sh
printf '%s\n' "$@" -- >> "$NSGO_MP_TEST_LOG"
prev= key= qr=yes
case "$NSGO_MP_TEST_MODE" in login|fail) qr= ;; esac
for a in "$@"; do
	case "$prev" in
	--qrcode-output-dest|--qr-output|--output|--qrcode-output) [ -n "$qr" ] && printf png > "$a" ;;
	--pkp) key="$a" ;;
	esac
	prev="$a"
done
if [ -n "$key" ]; then
	cp "$key" "$NSGO_MP_TEST_LOG.key"
	ls -l "$key" | cut -c1-10 > "$NSGO_MP_TEST_LOG.mode"
	printf '%s\n' "$NODE_OPTIONS" > "$NSGO_MP_TEST_LOG.node"
fi
case "$NSGO_MP_TEST_MODE" in
ip)
	echo "read $key from $(dirname "$key")"
	head -c 40 "$key"
	echo
	echo 'Error: {"errCode":-10008,"errMsg":"invalid ip: 203.0.113.7, reference: https://developers.weixin.qq.com/community/develop/doc/"}' >&2
	exit 1 ;;
login)
	case "$1" in
	check-session) echo '❌ 未登录(Not logged in, reason: session expired)' ;;
	set-app-config) echo '🎉 Set app config success' ;;
	version) echo '检测到本地无 Cookie，请重新登录' >&2; exit 1 ;;
	*) echo '检测到本地无 Cookie，请重新登录' >&2 ;;
	esac
	exit 0 ;;
fail)
	echo 'Error: the package was rejected' >&2
	exit 0 ;;
echo)
	printf '%s\n' "$@" >&2
	exit 1 ;;
slow)
	exec sleep 5 ;;
esac
case "$1" in
upload) echo '🎉 Upload success' ;;
set-app-config) echo '🎉 Set app config success' ;;
check-session) echo '✅ 已登录(Logged in with tester)' ;;
esac
`

type miniTestEnv struct {
	dir, log string
}

// setupMiniPublish puts the stand-in tools on PATH and in place of WeChat DevTools, and an NSGo project in a temporary directory.
func setupMiniPublish(t *testing.T) miniTestEnv {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("fake vendor tools use a shell script")
	}
	dir := t.TempDir()
	bin := filepath.Join(dir, "bin")
	for _, name := range []string{"miniprogram-ci", "tmg", "tma", "cli"} {
		makeItchFile(t, filepath.Join(bin, name), miniTestTool)
		if err := os.Chmod(filepath.Join(bin, name), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	project := filepath.Join(dir, "game")
	makeItchFile(t, filepath.Join(project, "nsgo.yaml"), `name: TestGame
version: 1.2.3
miniprogram:
  appid:
    wechat: `+miniTestWeChatAppID+`
    douyin: `+miniTestDouyinAppID+`
`)
	env := miniTestEnv{dir: project, log: filepath.Join(dir, "tool-log")}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("NSGO_MP_TEST_LOG", env.log)
	t.Setenv("NSGO_MP_TEST_MODE", "")
	t.Setenv("NSGO_MINIPROGRAM_UPLOAD_KEY", "")
	t.Setenv("NSGO_MINIPROGRAM_APP_ID", "")
	t.Setenv("NODE_OPTIONS", "")
	old := wechatDevToolsCLI
	wechatDevToolsCLI = func() string { return filepath.Join(bin, "cli") }
	t.Cleanup(func() { wechatDevToolsCLI = old })
	return env
}

// built writes the project nsgo build would leave for target, and returns its directory.
func (e miniTestEnv) built(t *testing.T, target, appID string) string {
	t.Helper()
	p, err := load(e.dir)
	if err != nil {
		t.Fatal(err)
	}
	mt, ok := miniPublishTargetOf(target)
	if !ok {
		t.Fatalf("no target %s", target)
	}
	dir := filepath.Join(p.releaseDir(), filepath.FromSlash(mt.release()))
	makeItchFile(t, filepath.Join(dir, "project.config.json"), `{"appid":"`+appID+`","compileType":"`+mt.compileType()+`"}`)
	return dir
}

// calls reads the tool log as one argument list per run, and removes it.
func (e miniTestEnv) calls(t *testing.T) [][]string {
	t.Helper()
	raw, err := os.ReadFile(e.log)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	os.Remove(e.log)
	var out [][]string
	var cur []string
	for line := range strings.SplitSeq(strings.TrimSuffix(string(raw), "\n"), "\n") {
		if line == "--" {
			out = append(out, cur)
			cur = nil
			continue
		}
		cur = append(cur, line)
	}
	return out
}

func sameArgs(got, want []string) bool {
	return strings.Join(got, "\x00") == strings.Join(want, "\x00")
}

// captureStdout returns what f prints to standard output.
func captureStdout(t *testing.T, f func() error) (string, error) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stdout
	os.Stdout = w
	runErr := f()
	os.Stdout = old
	w.Close()
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	return string(out), runErr
}

func TestMiniPublishTargets(t *testing.T) {
	for _, tc := range []struct{ target, release, compile string }{
		{"minigame_wechat", "minigame/wechat", "game"},
		{"minigame_douyin", "minigame/douyin", "game"},
		{"miniprogram_wechat", "miniprogram/wechat", "miniprogram"},
		{"miniprogram_douyin", "miniprogram/douyin", "miniprogram"},
	} {
		mt, ok := miniPublishTargetOf(tc.target)
		if !ok || mt.release() != tc.release || mt.compileType() != tc.compile {
			t.Errorf("%s = %+v, release %q, compileType %q", tc.target, mt, mt.release(), mt.compileType())
		}
	}
	for _, target := range []string{"", "miniprogram_qq", "miniprogram_alipay", "web"} {
		if _, err := prepareMiniPublish(t.Context(), miniPublishOptions{target: target, version: "1.0.0"}, t.TempDir(), "", ""); err == nil || !strings.Contains(err.Error(), "minigame_wechat") {
			t.Errorf("target %q error = %v", target, err)
		}
	}
}

func TestMiniPublishRefusesBeforeRunning(t *testing.T) {
	e := setupMiniPublish(t)
	opts := miniPublishOptions{target: "minigame_wechat"}
	if _, err := prepareMiniPublish(t.Context(), opts, e.dir, miniTestPEM, ""); err == nil || !strings.Contains(err.Error(), "needs a completed nsgo build -target minigame_wechat") {
		t.Errorf("missing build error = %v", err)
	}
	if _, err := prepareMiniPublish(t.Context(), opts, filepath.Join(e.dir, "nowhere.zip"), miniTestPEM, ""); err == nil || !strings.Contains(err.Error(), "neither an NSGo project nor a built") {
		t.Errorf("missing path error = %v", err)
	}
	built := e.built(t, "minigame_wechat", "touristappid")
	versioned := miniPublishOptions{target: "minigame_wechat", version: "1.0.0"}
	for _, tc := range []struct {
		name, path, env, want string
		opts                  miniPublishOptions
	}{
		{"tourist", built, "", "tourist AppID", versioned},
		{"tourist from env", e.dir, "touristappid", "tourist AppID", opts},
		{"douyin AppID for WeChat", e.dir, miniTestDouyinAppID, "starts with wx", opts},
		{"built directory has no version", built, miniTestWeChatAppID, "set -version", opts},
		{"version", e.dir, "", "not major.minor.patch", miniPublishOptions{target: "minigame_wechat", version: "1.2"}},
		{"description", e.dir, "", "at most 200", miniPublishOptions{target: "minigame_wechat", desc: strings.Repeat("长", 201)}},
		{"kind", e.dir, "", "compileType \"game\"", miniPublishOptions{target: "miniprogram_wechat"}},
		{"both modes", e.dir, "", "-check and -preview", miniPublishOptions{target: "minigame_wechat", check: true, preview: "qr.png"}},
	} {
		if tc.name == "kind" {
			// A mini game's project passed as a mini program's.
			e.built(t, "minigame_wechat", miniTestWeChatAppID)
			tc.path = built
		}
		if _, err := prepareMiniPublish(t.Context(), tc.opts, tc.path, miniTestPEM, tc.env); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: error = %v, want %q", tc.name, err, tc.want)
		}
	}
	e.built(t, "minigame_douyin", miniTestDouyinAppID)
	if _, err := prepareMiniPublish(t.Context(), miniPublishOptions{target: "minigame_douyin"}, e.dir, "", "tt9999999999999999"); err == nil || !strings.Contains(err.Error(), "was built for AppID") {
		t.Errorf("AppID mismatch error = %v", err)
	}
	if calls := e.calls(t); calls != nil {
		t.Errorf("a tool ran before the checks passed: %q", calls)
	}
}

// A mini game's AppID is the one nsgo build gives its project: minigame.appid, else the AppID the built project.config.json keeps, else miniprogram.appid; a mini program's stays miniprogram.appid.
func TestMiniPublishResolvesAGamesAppIDAsBuildDoes(t *testing.T) {
	e := setupMiniPublish(t)
	const game, kept = "wx1111111111111111", "wx2222222222222222"
	yaml := func(minigame string) {
		text := "name: TestGame\nversion: 1.2.3\nminiprogram:\n  appid:\n    wechat: " + miniTestWeChatAppID + "\n"
		if minigame != "" {
			text += "minigame:\n  appid:\n    wechat: " + minigame + "\n"
		}
		makeItchFile(t, filepath.Join(e.dir, "nsgo.yaml"), text)
	}
	for _, tc := range []struct {
		name, minigame, built, key, want string
	}{
		{"minigame.appid", game, game, "", game},
		{"minigame.appid with a key", game, kept, miniTestPEM, game},
		{"kept by a developer tool", "", kept, miniTestPEM, kept},
		{"miniprogram.appid", "", miniTestWeChatAppID, "", miniTestWeChatAppID},
	} {
		yaml(tc.minigame)
		e.built(t, "minigame_wechat", tc.built)
		m, err := prepareMiniPublish(t.Context(), miniPublishOptions{target: "minigame_wechat"}, e.dir, tc.key, "")
		if err != nil {
			t.Errorf("%s: %v", tc.name, err)
			continue
		}
		if m.appID != tc.want {
			t.Errorf("%s: AppID %s, want %s", tc.name, m.appID, tc.want)
		}
		m.close()
	}
	// A mini program's built project with another AppID is refused, naming its key.
	yaml(game)
	e.built(t, "miniprogram_wechat", game)
	if _, err := prepareMiniPublish(t.Context(), miniPublishOptions{target: "miniprogram_wechat"}, e.dir, "", ""); err == nil || !strings.Contains(err.Error(), "miniprogram.appid.wechat") {
		t.Errorf("mini program AppID mismatch error = %v", err)
	}
	e.built(t, "minigame_wechat", kept)
	if _, err := prepareMiniPublish(t.Context(), miniPublishOptions{target: "minigame_wechat"}, e.dir, "", ""); err == nil || !strings.Contains(err.Error(), "minigame.appid.wechat") {
		t.Errorf("mini game AppID mismatch error = %v", err)
	}
	if calls := e.calls(t); calls != nil {
		t.Errorf("a tool ran: %q", calls)
	}
}

func TestMiniPublishWeChatWithKey(t *testing.T) {
	e := setupMiniPublish(t)
	built := e.built(t, "minigame_wechat", "touristappid")
	t.Setenv("NSGO_MINIPROGRAM_UPLOAD_KEY", miniTestPEM)
	t.Setenv("NSGO_MINIPROGRAM_APP_ID", miniTestWeChatAppID)
	t.Setenv("NODE_OPTIONS", "--max-old-space-size=4096")

	if err := publishMiniProgram(context.Background(), []string{"-target", "minigame_wechat", "-version", "1.2.4", "-desc", "first build", e.dir}); err != nil {
		t.Fatal(err)
	}
	calls := e.calls(t)
	if len(calls) != 1 || len(calls[0]) < 5 {
		t.Fatalf("calls = %q", calls)
	}
	keyPath := calls[0][4]
	want := []string{"upload", "--pp", built, "--pkp", keyPath, "--appid", miniTestWeChatAppID, "--pt", "miniGame",
		"--uv", "1.2.4", "--ud", "first build", "-r", "1", "--use-project-config", "--locales", "en"}
	if !sameArgs(calls[0], want) {
		t.Errorf("upload args = %q, want %q", calls[0], want)
	}
	if _, err := os.Stat(keyPath); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the key file outlived the command: %v", err)
	}
	if key, _ := os.ReadFile(e.log + ".key"); strings.TrimSpace(string(key)) != miniTestPEM {
		t.Errorf("key file = %q", key)
	}
	if mode, _ := os.ReadFile(e.log + ".mode"); strings.TrimSpace(string(mode)) != "-rw-------" {
		t.Errorf("key file mode = %q", mode)
	}
	if node, _ := os.ReadFile(e.log + ".node"); strings.TrimSpace(string(node)) != "--max-old-space-size=4096 --dns-result-order=ipv4first" {
		t.Errorf("NODE_OPTIONS = %q", node)
	}

	png := filepath.Join(e.dir, "out", "qr.png")
	out, err := captureStdout(t, func() error {
		return publishMiniProgram(context.Background(), []string{"-target", "minigame_wechat", "-preview", png, built})
	})
	if err == nil || !strings.Contains(err.Error(), "set -version") {
		t.Errorf("a built directory without -version: %v", err)
	}
	out, err = captureStdout(t, func() error {
		return publishMiniProgram(context.Background(), []string{"-target", "minigame_wechat", "-version", "1.2.4", "-preview", png, built})
	})
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(out) != "file://"+filepath.ToSlash(png) {
		t.Errorf("preview printed %q, want the QR code's file URL", out)
	}
	calls = e.calls(t)
	if len(calls) != 1 || !sameArgs(calls[0][len(calls[0])-4:], []string{"--qrcode-format", "image", "--qrcode-output-dest", png}) || calls[0][0] != "preview" || calls[0][2] != built {
		t.Errorf("preview args = %q", calls)
	}

	if err := publishMiniProgram(context.Background(), []string{"-target", "minigame_wechat", "-check", e.dir}); err != nil {
		t.Fatal(err)
	}
	calls = e.calls(t)
	if len(calls) != 1 || calls[0][0] != "preview" || calls[0][2] == built || !strings.Contains(strings.Join(calls[0], " "), "-r 2") {
		t.Errorf("preflight args = %q, want a preview of a throwaway project with robot 2", calls)
	}

	t.Setenv("NSGO_MP_TEST_MODE", "ip")
	err = publishMiniProgram(context.Background(), []string{"-target", "minigame_wechat", "-check", e.dir})
	if err == nil || !strings.Contains(err.Error(), "from 203.0.113.7") || !strings.Contains(err.Error(), "IP allowlist") {
		t.Fatalf("refusal error = %v", err)
	}
	for _, secret := range []string{"BEGIN", "MIIEvQ", "nsgo-miniprogram-key-", os.TempDir()} {
		if strings.Contains(err.Error(), secret) {
			t.Errorf("refusal error shows %q: %v", secret, err)
		}
	}
	err = publishMiniProgram(context.Background(), []string{"-target", "minigame_wechat", e.dir})
	if err == nil || !strings.Contains(err.Error(), "from 203.0.113.7") || strings.Contains(err.Error(), "MIIEvQ") {
		t.Errorf("upload refusal error = %v", err)
	}
}

func TestMiniPublishKeyPath(t *testing.T) {
	e := setupMiniPublish(t)
	e.built(t, "miniprogram_wechat", miniTestWeChatAppID)
	keyDir := filepath.Join(t.TempDir(), "secret-keys")
	keyPath := filepath.Join(keyDir, "private.key")
	makeItchFile(t, keyPath, miniTestPEM)
	t.Setenv("NSGO_MINIPROGRAM_UPLOAD_KEY", keyPath)
	t.Setenv("NSGO_MP_TEST_MODE", "ip")
	err := publishMiniProgram(context.Background(), []string{"-target", "miniprogram_wechat", e.dir})
	if err == nil || strings.Contains(err.Error(), keyDir) || strings.Contains(err.Error(), "MIIEvQ") || !strings.Contains(err.Error(), "[redacted key path]") {
		t.Errorf("error = %v, want the key's path and body redacted", err)
	}
	calls := e.calls(t)
	if len(calls) != 1 || !sameArgs(calls[0][3:9], []string{"--pkp", keyPath, "--appid", miniTestWeChatAppID, "--pt", "miniProgram"}) {
		t.Errorf("args = %q", calls)
	}
	if _, err := os.Stat(keyPath); err != nil {
		t.Errorf("the key the user gave was removed: %v", err)
	}
	t.Setenv("NSGO_MINIPROGRAM_UPLOAD_KEY", "not a key")
	if err := publishMiniProgram(context.Background(), []string{"-target", "miniprogram_wechat", e.dir}); err == nil || strings.Contains(err.Error(), "not a key") || !strings.Contains(err.Error(), "neither a PEM private key") {
		t.Errorf("bad key error = %v", err)
	}
}

func TestMiniPublishWeChatDevTools(t *testing.T) {
	e := setupMiniPublish(t)
	built := e.built(t, "minigame_wechat", miniTestWeChatAppID)
	if err := publishMiniProgram(context.Background(), []string{"-target", "minigame_wechat", e.dir}); err != nil {
		t.Fatal(err)
	}
	png := filepath.Join(e.dir, "qr.png")
	if _, err := captureStdout(t, func() error {
		return publishMiniProgram(context.Background(), []string{"-target", "minigame_wechat", "-preview", png, e.dir})
	}); err != nil {
		t.Fatal(err)
	}
	if err := publishMiniProgram(context.Background(), []string{"-target", "minigame_wechat", "-check", e.dir}); err != nil {
		t.Fatal(err)
	}
	want := [][]string{
		{"upload", "--project", built, "-v", "1.2.3", "-d", "nsgo 1.2.3", "--lang", "en"},
		{"preview", "--project", built, "--qr-format", "image", "--qr-output", png, "--lang", "en"},
		{"islogin", "--lang", "en"},
	}
	calls := e.calls(t)
	if len(calls) != len(want) {
		t.Fatalf("calls = %q, want %q", calls, want)
	}
	for i := range want {
		if !sameArgs(calls[i], want[i]) {
			t.Errorf("call %d = %q, want %q", i, calls[i], want[i])
		}
	}
	old := wechatDevToolsCLI
	wechatDevToolsCLI = func() string { return "" }
	defer func() { wechatDevToolsCLI = old }()
	if err := publishMiniProgram(context.Background(), []string{"-target", "minigame_wechat", e.dir}); err == nil || !strings.Contains(err.Error(), "NSGO_MINIPROGRAM_UPLOAD_KEY") {
		t.Errorf("no DevTools error = %v", err)
	}
}

func TestMiniPublishDouyin(t *testing.T) {
	e := setupMiniPublish(t)
	game := e.built(t, "minigame_douyin", miniTestDouyinAppID)
	program := e.built(t, "miniprogram_douyin", miniTestDouyinAppID)
	// tmg has no token login, so the key is not passed to it.
	t.Setenv("NSGO_MINIPROGRAM_UPLOAD_KEY", "douyin-test-token")
	if err := publishMiniProgram(context.Background(), []string{"-target", "minigame_douyin", e.dir}); err != nil {
		t.Fatal(err)
	}
	png := filepath.Join(e.dir, "qr.png")
	if _, err := captureStdout(t, func() error {
		return publishMiniProgram(context.Background(), []string{"-target", "minigame_douyin", "-preview", png, game})
	}); err == nil || !strings.Contains(err.Error(), "set -version") {
		t.Errorf("built directory without -version: %v", err)
	}
	if _, err := captureStdout(t, func() error {
		return publishMiniProgram(context.Background(), []string{"-target", "minigame_douyin", "-version", "2.0.0", "-preview", png, game})
	}); err != nil {
		t.Fatal(err)
	}
	if err := publishMiniProgram(context.Background(), []string{"-target", "miniprogram_douyin", "-desc", "notes", e.dir}); err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{"minigame_douyin", "miniprogram_douyin"} {
		if err := publishMiniProgram(context.Background(), []string{"-target", target, "-check", e.dir}); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("NSGO_MINIPROGRAM_UPLOAD_KEY", "")
	if err := publishMiniProgram(context.Background(), []string{"-target", "miniprogram_douyin", "-check", e.dir}); err != nil {
		t.Fatal(err)
	}
	want := [][]string{
		{"upload", game, "-v", "1.2.3", "-c", "nsgo 1.2.3"},
		{"preview", game, "--output", png},
		{"set-app-config", miniTestDouyinAppID, "--token", "douyin-test-token"},
		{"upload", program, "-v", "1.2.3", "-c", "notes"},
		{"version", game},
		{"set-app-config", miniTestDouyinAppID, "--token", "douyin-test-token"},
		{"check-session"},
	}
	calls := e.calls(t)
	if len(calls) != len(want) {
		t.Fatalf("calls = %q, want %q", calls, want)
	}
	for i := range want {
		if !sameArgs(calls[i], want[i]) {
			t.Errorf("call %d = %q, want %q", i, calls[i], want[i])
		}
	}

	// tmg and tma exit 0 after a failed step, so the output decides.
	t.Setenv("NSGO_MP_TEST_MODE", "login")
	for _, tc := range []struct {
		name, want string
		args       []string
	}{
		{"tmg upload", "run tmg login", []string{"-target", "minigame_douyin", e.dir}},
		{"tmg preview", "run tmg login", []string{"-target", "minigame_douyin", "-preview", png, e.dir}},
		{"tmg check", "run tmg login", []string{"-target", "minigame_douyin", "-check", e.dir}},
		{"tma check", "run tma login", []string{"-target", "miniprogram_douyin", "-check", e.dir}},
	} {
		if _, err := captureStdout(t, func() error { return publishMiniProgram(context.Background(), tc.args) }); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s without a login: error = %v, want %q", tc.name, err, tc.want)
		}
	}
	// A token stands in for tma's login, so the preflight does not ask check-session.
	t.Setenv("NSGO_MINIPROGRAM_UPLOAD_KEY", "douyin-test-token")
	if err := publishMiniProgram(context.Background(), []string{"-target", "miniprogram_douyin", "-check", e.dir}); err != nil {
		t.Errorf("tma check with a token and no login: %v", err)
	}
	t.Setenv("NSGO_MP_TEST_MODE", "fail")
	if err := publishMiniProgram(context.Background(), []string{"-target", "minigame_douyin", e.dir}); err == nil || !strings.Contains(err.Error(), `"Upload success"`) || !strings.Contains(err.Error(), "the package was rejected") {
		t.Errorf("failed upload error = %v, want the missing success line and the tool's output", err)
	}
	if _, err := captureStdout(t, func() error {
		return publishMiniProgram(context.Background(), []string{"-target", "minigame_douyin", "-preview", png, e.dir})
	}); err == nil || strings.Contains(err.Error(), "succeeded") || !strings.Contains(err.Error(), "wrote no QR code") || !strings.Contains(err.Error(), "the package was rejected") {
		t.Errorf("failed preview error = %v, want the missing QR code and the tool's output", err)
	}
	e.calls(t)
	t.Setenv("NSGO_MP_TEST_MODE", "echo")
	err := publishMiniProgram(context.Background(), []string{"-target", "miniprogram_douyin", e.dir})
	if err == nil || strings.Contains(err.Error(), "douyin-test-token") || !strings.Contains(err.Error(), "[redacted key]") {
		t.Errorf("token error = %v, want the token redacted", err)
	}
	if calls := e.calls(t); len(calls) != 1 || calls[0][0] != "set-app-config" {
		t.Errorf("the upload ran after tma set-app-config failed: %q", calls)
	}
}

func TestMiniPublishTimesOut(t *testing.T) {
	e := setupMiniPublish(t)
	e.built(t, "minigame_douyin", miniTestDouyinAppID)
	old := miniPublishTimeouts
	miniPublishTimeouts.upload = 200 * time.Millisecond
	defer func() { miniPublishTimeouts = old }()
	t.Setenv("NSGO_MP_TEST_MODE", "slow")
	start := time.Now()
	err := publishMiniProgram(context.Background(), []string{"-target", "minigame_douyin", e.dir})
	if err == nil || !strings.Contains(err.Error(), "timed out after 200ms") {
		t.Errorf("error = %v", err)
	}
	if d := time.Since(start); d > 4*time.Second {
		t.Errorf("the timeout took %s", d)
	}
}

func TestScrubMiniPublish(t *testing.T) {
	text := strings.Join([]string{
		`key at C:\Users\me\keys\private.key in C:\Users\me\keys`,
		`json "C:\\Users\\me\\keys\\private.key"`,
		`slashed C:/Users/me/keys/private.key`,
		"token abc123secret",
		"-----BEGIN PRIVATE KEY-----\\nMIIEtruncated",
	}, "\n")
	got := scrubMiniPublish(text, "abc123secret", `C:\Users\me\keys\private.key`)
	for _, secret := range []string{`me\keys`, "me/keys", `me\\keys`, "abc123secret", "MIIE", "BEGIN"} {
		if strings.Contains(got, secret) {
			t.Errorf("scrubbed text shows %q:\n%s", secret, got)
		}
	}
	if !strings.Contains(got, "token [redacted key]") {
		t.Errorf("scrubbed text = %q", got)
	}
	if got := scrubMiniPublish("at /private.key", "", "/private.key"); got != "at [redacted key path]" {
		t.Errorf("a key at the root scrubbed to %q; the root itself must stay", got)
	}
}
