//go:build darwin && !ios

package macos

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

// TestWebSubresourcesBlocksWhatTheyLeaveOut loads one page in two views, each with an image, a script, a fetch and a WebSocket of a local server and a data: image: one view allows only data:, the other the server's host too. The first view's page reaches the server with none of them and shows the data: image; the second's reaches it. Run ends a process's app for good, so the test runs in a process of its own.
func TestWebSubresourcesBlocksWhatTheyLeaveOut(t *testing.T) {
	if os.Getenv("NSGO_TEST_WEB_PROCESS") != t.Name() {
		cmd := exec.Command(os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v")
		cmd.Env = append(os.Environ(), "NSGO_TEST_WEB_PROCESS="+t.Name(), "HOME="+t.TempDir())
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		return
	}
	var mu sync.Mutex
	hits := map[string]int{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		hits[r.URL.Query().Get("view")+r.URL.Path]++
		mu.Unlock()
		w.Header().Set("Access-Control-Allow-Origin", "*")
		if r.URL.Path == "/x.js" {
			w.Header().Set("Content-Type", "text/javascript")
		}
	}))
	defer server.Close()
	page := func(view string) string {
		q := "?view=" + view
		return `<!doctype html><img id="data" src="data:image/gif;base64,R0lGODlhAQABAIAAAAAAAP///yH5BAEAAAAALAAAAAABAAEAAAIBRAA7">
<img src="` + server.URL + `/p.png` + q + `"><script src="` + server.URL + `/x.js` + q + `"></script>
<script>
fetch("` + server.URL + `/fetch` + q + `").catch(() => {});
try { new WebSocket("` + "ws" + server.URL[len("http"):] + `/ws` + q + `"); } catch (e) {}
addEventListener("load", () => setTimeout(() => window.nsgo.postMessage(String(document.getElementById("data").naturalWidth)), 500));
</script>`
	}
	widths := map[string]string{}
	app := func(cx *core.Scope) core.Node {
		heard := func(view string) func(string) {
			return func(width string) {
				widths[view] = width
				if len(widths) == 2 {
					cx.Quit()
				}
			}
		}
		size := core.Style{Width: core.Pt(200), Height: core.Pt(150)}
		return core.View{Style: core.Style{Direction: core.Row}, Children: []core.Node{
			core.WebView{Source: core.WebHTML(page("held"), ""), Style: size, OnMessage: heard("held"),
				Subresources: &core.WebSubresources{Schemes: []string{"data"}}},
			core.WebView{Source: core.WebHTML(page("open"), ""), Style: size, OnMessage: heard("open"),
				Subresources: &core.WebSubresources{Hosts: []string{"127.0.0.1"}, Schemes: []string{"data"}}},
		}}
	}
	watchdog := time.AfterFunc(30*time.Second, func() { panic("the pages did not answer") })
	defer watchdog.Stop()
	onMain(func() { Run(app, Options{Title: "Web subresources", Width: 400, Height: 150}) })
	mu.Lock()
	defer mu.Unlock()
	for _, path := range []string{"/p.png", "/x.js", "/fetch"} {
		if n := hits["held"+path]; n != 0 {
			t.Errorf("the held page requested %s %d times", path, n)
		}
		if hits["open"+path] == 0 {
			t.Errorf("the open page never requested %s", path)
		}
	}
	if n := hits["held/ws"]; n != 0 {
		t.Errorf("the held page opened %d WebSockets", n)
	}
	for view, width := range widths {
		if width != "1" {
			t.Errorf("the %s page's data: image is %s pixels wide, want 1", view, width)
		}
	}
}
