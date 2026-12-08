//go:build js && wasm && nsgotest

package web

import (
	"errors"
	"syscall/js"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

func TestExplicitFullScreenFollowsBrowser(t *testing.T) {
	doc := js.Global().Get("document")
	if !doc.Truthy() || !doc.Get("fullscreenEnabled").Truthy() {
		t.Skip("requires browser full screen")
	}
	mount := doc.Call("createElement", "div")
	mount.Set("id", "nsgo-fullscreen-test")
	mount.Get("style").Set("height", "240px")
	doc.Get("body").Call("appendChild", mount)
	defer mount.Call("remove")
	s := open(func(cx *core.Scope) core.Node {
		button := func(id string, action func()) core.Node {
			return core.View{TestID: id, Style: core.Style{Width: core.Pt(160), Height: core.Pt(40)},
				OnPress: func(core.PressEvent) { action() }, Children: []core.Node{core.Text{Content: id}}}
		}
		return core.View{Children: []core.Node{
			button("enter", func() {
				cx.SetFullScreen(true, "desktop-id")
				cx.SetFullScreen(true)
			}),
			button("exit", func() { cx.SetFullScreen(false) }),
			core.Text{TestID: "state", ContentFunc: func() string {
				if cx.Env().FullScreen() {
					return "full screen"
				}
				return "windowed"
			}},
		}}
	}, Options{Mount: "#nsgo-fullscreen-test"}, nil)
	defer s.engine.Close()
	defer s.setBrowserFullscreen(false)
	find := func(id string) js.Value { return mount.Call("querySelector", "[data-testid="+id+"]") }
	wait := func(label string, ready func() bool) {
		t.Helper()
		for limit := time.Now().Add(4 * time.Second); !ready(); time.Sleep(10 * time.Millisecond) {
			if time.Now().After(limit) {
				t.Fatalf("timed out waiting for %s", label)
			}
		}
	}
	stateIs := func(label string) bool {
		return find("state").Truthy() && find("state").Get("textContent").String() == label
	}
	test := &testSurface{s: s}
	press := func(id string) {
		t.Helper()
		rect := find(id).Call("getBoundingClientRect")
		if err := test.do(map[string]any{"op": "press", "x": rect.Get("left").Float() + 12, "y": rect.Get("top").Float() + 12, "hold": 0}); err != nil {
			t.Fatal(err)
		}
	}
	wait("initial windowed state", func() bool { return stateIs("windowed") })
	press("enter")
	wait("press handler entering full screen", func() bool { return s.browserFullscreen() && stateIs("full screen") })
	press("enter")
	if !s.browserFullscreen() {
		t.Fatal("repeated entry left full screen")
	}
	press("exit")
	wait("explicit exit", func() bool { return !s.browserFullscreen() && stateIs("windowed") })
	press("enter")
	wait("second entry", func() bool { return s.browserFullscreen() && stateIs("full screen") })
	if err := test.Key("Escape"); err != nil {
		t.Fatal(err)
	}
	wait("Escape reaching Env", func() bool { return !s.browserFullscreen() && stateIs("windowed") })
	press("enter")
	wait("third entry", func() bool { return s.browserFullscreen() && stateIs("full screen") })
	// Simulate the browser ending the session outside NSGo's commands.
	doc.Call("exitFullscreen")
	wait("browser exit reaching Env", func() bool { return !s.browserFullscreen() && stateIs("windowed") })
}

func TestFullScreenIframeWithoutAllowReportsNotAllowed(t *testing.T) {
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		t.Skip("requires browser document")
	}
	iframe := doc.Call("createElement", "iframe")
	// Permissions Policy defaults fullscreen to 'self', so same-origin iframes inherit it unless denied (as cross-origin iframes without allow="fullscreen" are).
	iframe.Call("setAttribute", "allow", "fullscreen 'none'")
	loaded := make(chan struct{}, 1)
	onLoad := js.FuncOf(func(js.Value, []js.Value) any {
		select {
		case loaded <- struct{}{}:
		default:
		}
		return nil
	})
	defer onLoad.Release()
	iframe.Call("addEventListener", "load", onLoad)
	iframe.Set("srcdoc", "<!doctype html><html><body></body></html>")
	doc.Get("body").Call("appendChild", iframe)
	defer iframe.Call("remove")
	select {
	case <-loaded:
	case <-time.After(4 * time.Second):
		t.Fatal("timed out waiting for iframe load")
	}

	iframeDoc := iframe.Get("contentDocument")
	if !iframeDoc.Truthy() {
		t.Skip("requires accessible iframe contentDocument")
	}
	fe := iframeDoc.Get("fullscreenEnabled")
	if fe.Type() != js.TypeBoolean {
		t.Skip("requires document.fullscreenEnabled")
	}
	if fe.Bool() {
		t.Fatalf("iframe with fullscreen denied reported fullscreenEnabled=true, want false")
	}

	mount := doc.Call("createElement", "div")
	mount.Set("id", "nsgo-iframe-fullscreen-test")
	mount.Get("style").Set("height", "120px")
	doc.Get("body").Call("appendChild", mount)
	defer mount.Call("remove")

	fsErrs := make(chan error, 4)
	var scope *core.Scope
	s := open(func(cx *core.Scope) core.Node {
		scope = cx
		cx.OnFullScreenError(func(err error) {
			select {
			case fsErrs <- err:
			default:
			}
		})
		return core.View{TestID: "can", Children: []core.Node{
			core.Text{ContentFunc: func() string {
				if cx.Env().CanFullScreen() {
					return "yes"
				}
				return "no"
			}},
		}}
	}, Options{Mount: "#nsgo-iframe-fullscreen-test"}, nil)
	defer s.engine.Close()

	// Point the surface's document at the iframe document without allow="fullscreen".
	s.doc = iframeDoc
	s.updateEnv()

	find := func(id string) js.Value { return mount.Call("querySelector", "[data-testid="+id+"]") }
	for limit := time.Now().Add(4 * time.Second); !find("can").Truthy() || find("can").Get("textContent").String() != "no"; time.Sleep(10 * time.Millisecond) {
		if time.Now().After(limit) {
			t.Fatalf("CanFullScreen did not become false in iframe without allow=\"fullscreen\" (got %q)", find("can").Get("textContent").String())
		}
	}

	scope.Post(func() { scope.SetFullScreen(true) })
	select {
	case err := <-fsErrs:
		if !errors.Is(err, core.ErrFullScreenNotAllowed) {
			t.Fatalf("iframe full screen error = %v, want ErrFullScreenNotAllowed", err)
		}
	case <-time.After(4 * time.Second):
		t.Fatal("timed out waiting for ErrFullScreenNotAllowed in iframe")
	}
}

func TestWebDeviceHintsMatchNavigator(t *testing.T) {
	doc := js.Global().Get("document")
	mount := doc.Call("createElement", "div")
	mount.Set("id", "nsgo-device-hints-test")
	mount.Get("style").Set("height", "80px")
	doc.Get("body").Call("appendChild", mount)
	defer mount.Call("remove")

	type hints struct {
		cores int
		memGB float32
	}
	gotCh := make(chan hints, 1)
	s := open(func(cx *core.Scope) core.Node {
		gotCh <- hints{
			cores: cx.Env().HardwareConcurrency(),
			memGB: cx.Env().DeviceMemoryGB(),
		}
		return core.View{}
	}, Options{Mount: "#nsgo-device-hints-test"}, nil)
	defer s.engine.Close()

	var got hints
	select {
	case got = <-gotCh:
	case <-time.After(4 * time.Second):
		t.Fatal("timed out reading web device hints")
	}

	nav := js.Global().Get("navigator")
	if v := nav.Get("hardwareConcurrency"); v.Type() == js.TypeNumber {
		if want := int(v.Float()); got.cores != want || got.cores <= 0 {
			t.Fatalf("HardwareConcurrency = %d, want %d (> 0)", got.cores, want)
		}
	}
	if v := nav.Get("deviceMemory"); v.Type() == js.TypeNumber {
		if want := float32(v.Float()); got.memGB != want {
			t.Fatalf("DeviceMemoryGB = %v, want %v", got.memGB, want)
		}
	} else if got.memGB != 0 {
		t.Fatalf("DeviceMemoryGB = %v when navigator.deviceMemory absent, want 0", got.memGB)
	}
}
