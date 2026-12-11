//go:build js && wasm

package web

import (
	"syscall/js"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestOpenURLUsesNewTabForMixedCaseHTTP(t *testing.T) {
	g := js.Global()
	origOpen := g.Get("open")
	defer g.Set("open", origOpen)

	type openCall struct {
		url, target string
		win         js.Value
	}
	var openCalls []openCall
	blockPopup := false
	stubOpen := js.FuncOf(func(_ js.Value, args []js.Value) any {
		var u, target string
		if len(args) > 0 {
			u = args[0].String()
		}
		if len(args) > 1 {
			target = args[1].String()
		}
		if blockPopup {
			openCalls = append(openCalls, openCall{url: u, target: target})
			return js.Null()
		}
		win := g.Get("Object").New()
		win.Set("opener", g)
		openCalls = append(openCalls, openCall{url: u, target: target, win: win})
		return win
	})
	defer stubOpen.Release()
	g.Set("open", stubOpen)

	var anchorClicks []string
	createElement := js.FuncOf(func(_ js.Value, args []js.Value) any {
		el := g.Get("Object").New()
		click := js.FuncOf(func(this js.Value, _ []js.Value) any {
			anchorClicks = append(anchorClicks, this.Get("href").String())
			return nil
		})
		t.Cleanup(click.Release)
		el.Set("click", click)
		return el
	})
	defer createElement.Release()
	fakeDoc := g.Get("Object").New()
	fakeDoc.Set("createElement", createElement)

	var events []driver.Event
	dispatch := func(ev driver.Event) { events = append(events, ev) }

	// Mixed-case HTTP(S) schemes must open via window.open(u, "_blank") and clear opener, never clicking an <a>.
	for i, u := range []string{"HTTPS://example.com/a", "Http://example.com/b", "hTtPs://example.com/c", "https://example.com/d"} {
		openURLWith(fakeDoc, u, uint32(i+1), dispatch)
	}
	if len(anchorClicks) != 0 {
		t.Fatalf("HTTP(S) URLs clicked anchor elements: %v", anchorClicks)
	}
	if len(openCalls) != 4 {
		t.Fatalf("window.open calls = %d, want 4", len(openCalls))
	}
	for i, c := range openCalls {
		if c.target != "_blank" {
			t.Errorf("call %d target = %q, want _blank", i, c.target)
		}
		if !c.win.Get("opener").IsNull() {
			t.Errorf("call %d did not clear window.opener", i)
		}
		if ev := events[i]; ev.Kind != driver.EventOpenURL || ev.Count != uint32(i+1) || !ev.Finished {
			t.Errorf("event %d = %+v, want Finished=true", i, ev)
		}
	}

	// Popup blocker returning null reports Finished=false.
	blockPopup = true
	openURLWith(fakeDoc, "HTTPS://blocked.example", 5, dispatch)
	if ev := events[len(events)-1]; ev.Count != 5 || ev.Finished {
		t.Errorf("blocked popup event = %+v, want Finished=false", ev)
	}
	blockPopup = false

	// Non-web schemes still use the anchor click path and do not call window.open.
	prevOpen := len(openCalls)
	openURLWith(fakeDoc, "mailto:ada@example.com", 6, dispatch)
	openURLWith(fakeDoc, "MAILTO:ada@example.com", 7, dispatch)
	if len(openCalls) != prevOpen {
		t.Fatalf("mailto: unexpectedly called window.open (%d -> %d)", prevOpen, len(openCalls))
	}
	if len(anchorClicks) != 2 || anchorClicks[0] != "mailto:ada@example.com" || anchorClicks[1] != "MAILTO:ada@example.com" {
		t.Fatalf("anchor clicks = %v, want both mailto: URLs", anchorClicks)
	}
	if ev := events[len(events)-1]; ev.Count != 7 || !ev.Finished {
		t.Errorf("mailto event = %+v, want Finished=true", ev)
	}
}
