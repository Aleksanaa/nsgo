package websource_test

import (
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// inputPage reports the trusted input it takes, as kind:isTrusted:detail.
const inputPage = `<!doctype html>
<style>
body { margin: 0; }
#target { width: 240px; height: 100px; }
#scroller { width: 240px; height: 60px; overflow: auto; }
#scroller div { height: 600px; }
</style>
<div id="target"></div>
<div id="scroller"><div></div></div>
<script>
const post = (kind, e, detail) => window.nsgo.postMessage(kind + ':' + e.isTrusted + ':' + detail);
const mods = e => (e.ctrlKey ? 'c' : '') + (e.altKey ? 'a' : '') + (e.shiftKey ? 's' : '') + (e.metaKey ? 'm' : '');
const target = document.getElementById('target');
target.addEventListener('contextmenu', e => { e.preventDefault(); post('contextmenu', e, e.button); });
target.addEventListener('mousedown', e => { if (e.button === 1) post('middle', e, e.button); });
target.addEventListener('dblclick', e => post('dblclick', e, e.detail));
target.addEventListener('click', e => { if (mods(e)) post('click', e, mods(e)); });
target.addEventListener('mouseenter', e => post('mouseenter', e, e.buttons));
let down = false;
// Mouse events rather than pointer events, which fold a press into a move while the system reports another button held.
target.addEventListener('mousedown', e => { if (e.button === 0) { down = true; post('down', e, e.button); } });
target.addEventListener('mousemove', e => { if (down) post('drag', e, e.button); });
target.addEventListener('mouseup', e => { if (e.button === 0) { down = false; post('up', e, e.button); } });
document.addEventListener('keydown', e => { if (e.key.toLowerCase() === 'a') post('keydown', e, mods(e)); });
document.getElementById('scroller').addEventListener('wheel', e => { e.preventDefault(); post('wheel', e, Math.sign(e.deltaY)); }, { passive: false });
window.nsgo.postMessage('ready');
</script>`

func TestWebTrustedInputKinds(t *testing.T) {
	switch nsgotest.Target() {
	case "macos", "linux", "windows":
	default:
		t.Skip("checks the desktop web views' trusted pointer and key input")
	}
	var mu sync.Mutex
	var messages []string
	var ref core.Ref
	var scope *core.Scope
	web := core.WebView{
		Ref: &ref, Source: core.WebHTML(inputPage, ""), TestID: "page",
		Style: core.Style{Width: core.Pt(240), Height: core.Pt(160)},
		OnMessage: func(message string) {
			mu.Lock()
			defer mu.Unlock()
			messages = append(messages, message)
		},
	}
	a := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		scope = cx
		return core.View{OnPress: func(core.PressEvent) {}, Children: []core.Node{web}}
	}, nsgotest.Size(240, 160))
	wait := func(want string) {
		t.Helper()
		// Give up after a while, so a missing report names what the page did report.
		deadline := time.Now().Add(10 * time.Second)
		a.WaitUntil(15*time.Second, func() bool {
			mu.Lock()
			defer mu.Unlock()
			return slices.Contains(messages, want) || time.Now().After(deadline)
		})
		mu.Lock()
		defer mu.Unlock()
		if !slices.Contains(messages, want) {
			t.Errorf("the page did not report %q; it reported %v", want, messages)
		}
	}
	wait("ready")
	var supported bool
	a.Post(func() { supported = scope.Env().CanSendInput() })
	a.Settle()
	if !supported {
		t.Skip("this session cannot send trusted input")
	}
	send := func(in core.WebInput) {
		t.Helper()
		var given bool
		a.Post(func() {
			given = scope.Env().CanSendWebInput(in)
			ref.SendInput(in)
		})
		a.Settle()
		if !given {
			t.Fatalf("CanSendWebInput(%+v) = false on a desktop", in)
		}
	}

	key := core.WebKey("a")
	key.Modifiers = core.Modifiers{Control: true, Shift: true}
	send(key)
	wait("keydown:true:cs")

	// WebKit, as browsers do, moves the hover only in the active window, which a macOS test app run beside other apps is not.
	if nsgotest.Target() != "macos" {
		send(core.WebMove(120, 130))
		send(core.WebMove(120, 50))
		wait("mouseenter:true:0")
	}

	secondary := core.WebClick(20, 20)
	secondary.Button = core.MouseButtonRight
	send(secondary)
	wait("contextmenu:true:2")

	middle := core.WebClick(20, 20)
	middle.Button = core.MouseButtonMiddle
	send(middle)
	wait("middle:true:1")

	double := core.WebClick(40, 40)
	double.Clicks = 2
	send(double)
	wait("dblclick:true:2")

	shifted := core.WebClick(60, 40)
	shifted.Modifiers.Shift = true
	send(shifted)
	wait("click:true:s")


	// The clicks above went down and up too: the drag's must be its own.
	mu.Lock()
	messages = nil
	mu.Unlock()
	send(core.WebDown(20, 50))
	send(core.WebMove(60, 50))
	send(core.WebMove(100, 50))
	send(core.WebUp(100, 50))
	wait("down:true:0")
	wait("drag:true:0")
	wait("up:true:0")

	send(core.WebWheel(120, 130, 0, 80))
	wait("wheel:true:1")

	mu.Lock()
	defer mu.Unlock()
	for _, m := range messages {
		if strings.Contains(m, ":false:") {
			t.Errorf("the page took untrusted input: %s", m)
		}
	}
}
