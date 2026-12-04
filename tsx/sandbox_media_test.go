//go:build !js

package tsx_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"testing/fstest"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/nsgo-dev/nsgo/tsx"
	"github.com/nsgo-dev/nsgo/tsx/bundler"
	"github.com/nsgo-dev/nsgo/tsx/pkg"
)

func compileTSX(t *testing.T, source string) string {
	t.Helper()
	b, err := bundler.Compile(fstest.MapFS{"App.tsx": {Data: []byte(source)}}, "App.tsx")
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestSandboxedMediaUnderFSReadAndNetworkGrants(t *testing.T) {
	base := t.TempDir()
	allowedDir := filepath.Join(base, "allowed")
	outsideDir := filepath.Join(base, "outside")
	if err := os.MkdirAll(allowedDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(outsideDir, 0o755); err != nil {
		t.Fatal(err)
	}
	imgFile := filepath.Join(allowedDir, "photo.png")
	vidFile := filepath.Join(allowedDir, "clip.mp4")
	outsideFile := filepath.Join(outsideDir, "secret.png")
	for _, f := range []string{imgFile, vidFile, outsideFile} {
		if err := os.WriteFile(f, []byte("media-bytes"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	escapeLink := filepath.Join(allowedDir, "escape.png")
	_ = os.Symlink(outsideFile, escapeLink)

	win := runtime.GOOS == "windows"
	realImg, err := filepath.EvalSymlinks(imgFile)
	if err != nil {
		t.Fatal(err)
	}
	realVid, err := filepath.EvalSymlinks(vidFile)
	if err != nil {
		t.Fatal(err)
	}
	wantImgURL := fileURL(realImg, win)
	wantVidURL := fileURL(realVid, win)

	var evilHits atomic.Int32
	evilSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		evilHits.Add(1)
		w.Write([]byte("evil-img"))
	}))
	defer evilSrv.Close()

	allowedSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/redirect-evil" {
			http.Redirect(w, r, evilSrv.URL+"/steal.png", http.StatusFound)
			return
		}
		w.Write([]byte("good-img"))
	}))
	defer allowedSrv.Close()

	allowedURL, _ := url.Parse(allowedSrv.URL)

	bundle := compileTSX(t, fmt.Sprintf(`
import { mount, signal, View, Text, Image, Video } from "nsgo";
import { Menu } from "nsgo/desktop";

mount(() => {
  const denied = signal<string[]>([]);
  const addErr = (tag: string) => () => denied.set([...denied(), tag]);

  Menu.setApplicationMenu([
    { label: "Allowed", icon: %q },
    { label: "Denied", icon: %q },
    { label: "Escape", icon: %q },
  ]);

  return (
    <View>
      <Image testID="local-ok" src={%q} style={{ width: 20, height: 20 }} />
      <Image testID="local-bad" src={%q} style={{ width: 20, height: 20 }} onError={addErr("img-bad")} />
      <Image testID="local-esc" src={%q} style={{ width: 20, height: 20 }} onError={addErr("img-esc")} />
      <Image testID="net-redirect" src={%q} style={{ width: 20, height: 20 }} />
      <Video testID="vid-ok" src={%q} style={{ width: 20, height: 20 }} />
      <Video testID="vid-bad" src={%q} style={{ width: 20, height: 20 }} onError={addErr("vid-bad")} />
      <Text testID="errors">{denied().join(",")}</Text>
    </View>
  );
});
`, imgFile, outsideFile, escapeLink,
		imgFile, outsideFile, escapeLink,
		allowedSrv.URL+"/redirect-evil",
		vidFile, outsideFile))

	caps := &pkg.Capabilities{
		FS: &pkg.FS{Read: []string{allowedDir}},
		Network: &pkg.Network{
			HTTP: []pkg.HTTPRule{
				{Host: allowedURL.Hostname(), Port: mustPort(t, allowedURL)},
			},
		},
	}

	app := nsgotest.Start(t, tsx.Sandboxed("media-plugin", bundle, tsx.Sandbox{
		Capabilities:  caps,
		Modules:       []string{"nsgo/desktop"},
		WebUnisolated: true,
	}), nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))

	app.Settle()
	app.WaitFor("id:errors", 2*time.Second)
	errText := app.Find("id:errors").Text
	for _, want := range []string{"img-bad", "img-esc", "vid-bad"} {
		if !strings.Contains(errText, want) {
			t.Errorf("errors = %q, missing %q", errText, want)
		}
	}

	if got := app.Find("id:local-ok").Image.Source.URI; got != wantImgURL {
		t.Errorf("local-ok URI = %q, want %q", got, wantImgURL)
	}
	if got := app.Find("id:local-bad").Image.Source.URI; got != "" {
		t.Errorf("local-bad URI = %q, want empty", got)
	}
	if got := app.Find("id:local-esc").Image.Source.URI; got != "" {
		t.Errorf("local-esc URI = %q, want empty", got)
	}
	if got := app.Find("id:vid-ok").Video.Source; got != wantVidURL {
		t.Errorf("vid-ok URI = %q, want %q", got, wantVidURL)
	}
	if got := app.Find("id:vid-bad").Video.Source; got != "" {
		t.Errorf("vid-bad URI = %q, want empty", got)
	}

	// Menu item icons: allowed kept as canonical file:/// URL, denied & escape stripped.
	if len(app.Menu) != 3 {
		t.Fatalf("menu items = %d, want 3", len(app.Menu))
	}
	if app.Menu[0].Icon.Source.URI != wantImgURL {
		t.Errorf("menu[0] icon URI = %q, want %q", app.Menu[0].Icon.Source.URI, wantImgURL)
	}
	if !app.Menu[1].Icon.Empty() || !app.Menu[2].Icon.Empty() {
		t.Errorf("denied menu icons leaked: [1]=%+v [2]=%+v", app.Menu[1].Icon, app.Menu[2].Icon)
	}

	// The redirecting server is granted, so its image mounts; core checks each redirect against the grant as the image loads (internal/platform/imageload's tests).
	if got := app.Find("id:net-redirect").Image.Source.URI; got != allowedSrv.URL+"/redirect-evil" {
		t.Errorf("net-redirect URI = %q, want %q", got, allowedSrv.URL+"/redirect-evil")
	}
	if evilHits.Load() != 0 {
		t.Fatalf("the ungranted server was contacted %d times", evilHits.Load())
	}
}

// fileURL is the canonical file: URL of absolute path p, as core mounts it.
func fileURL(p string, windows bool) string {
	slash := filepath.ToSlash(p)
	if windows && !strings.HasPrefix(slash, "/") {
		slash = "/" + slash
	}
	return (&url.URL{Scheme: "file", Path: slash}).String()
}

func mustPort(t *testing.T, u *url.URL) int {
	t.Helper()
	var p int
	if _, err := fmt.Sscanf(u.Port(), "%d", &p); err != nil || p == 0 {
		t.Fatalf("invalid port in %q", u.String())
	}
	return p
}
