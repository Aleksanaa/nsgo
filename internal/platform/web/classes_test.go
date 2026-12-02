//go:build js && wasm

package web

import (
	"strconv"
	"strings"
	"syscall/js"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// Run in a browser, which has style sheets: nsgo test -target web.
func TestClassSheetDropsClassesNoElementHolds(t *testing.T) {
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		t.Skip("no document here: run with nsgo test -target web")
	}
	s := &surface{doc: doc}
	defer s.classes.close(doc)
	rules := func() int { return s.classes.sheet.Get("cssRules").Length() }
	inSheet := func(name string) bool {
		list := s.classes.sheet.Get("cssRules")
		for i := range list.Length() {
			if list.Index(i).Get("selectorText").String() == "."+name+"."+name {
				return true
			}
		}
		return false
	}
	var keep classSlot
	s.setClass(doc.Call("createElement", "div"), &keep, cssText("color:red;"))
	for i := range 4 * keepUnused {
		var slot classSlot
		s.setClass(doc.Call("createElement", "div"), &slot, cssText("width:"+strconv.Itoa(i)+"px;"))
		s.freeClass(&slot)
	}
	if n := rules(); n > keepUnused+1 {
		t.Errorf("views' classes: %d rules, want at most %d", n, keepUnused+1)
	}
	style := driver.TextStyle{Font: driver.Font{Size: 16}}
	el := doc.Call("createElement", "div")
	var held spanClasses
	for i := range 4 * keepUnused {
		span := style
		span.Font.Size = 16 + driver.Points(i)/100
		s.Prepare(&driver.AttributedText{Text: "text", Style: style, Spans: []driver.TextSpan{
			{Start: 0, End: 4, Style: span},
		}}).(*preparedText).fill(s, el, false, &held)
	}
	if n := rules(); n > keepUnused+2 {
		t.Errorf("spans' classes: %d rules, want at most %d", n, keepUnused+2)
	}
	if len(held) != 1 || !inSheet(held[0].name) {
		t.Errorf("the shown span's class was deleted")
	}
	if !inSheet(keep.name) {
		t.Errorf("a held class was deleted")
	}
}

func TestClassStylesWithAndWithoutConstructableSheets(t *testing.T) {
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		t.Skip("run with nsgo test -target web")
	}
	for _, tc := range []struct {
		name          string
		allowInline   bool
		constructable bool
	}{
		{name: "constructable under CSP", constructable: true},
		{name: "fallback element", allowInline: true},
		{name: "fallback blocked by CSP"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame := doc.Call("createElement", "iframe")
			var ls listeners
			defer ls.release()
			loaded := make(chan struct{}, 1)
			ls.on(frame, "load", func(js.Value) { loaded <- struct{}{} })
			page := `<!doctype html><html><head>`
			if !tc.allowInline {
				page += `<meta http-equiv="Content-Security-Policy" content="style-src 'none'">`
			}
			frame.Set("srcdoc", page+`</head><body></body></html>`)
			doc.Get("body").Call("appendChild", frame)
			defer frame.Call("remove")
			select {
			case <-loaded:
			case <-time.After(5 * time.Second):
				t.Fatal("the browser did not load the test frame")
			}
			win := frame.Get("contentWindow")
			doc := win.Get("document")
			if !tc.constructable {
				win.Set("CSSStyleSheet", js.Undefined())
			}
			console := js.Global().Get("console")
			var warnings []string
			warn := js.FuncOf(func(_ js.Value, args []js.Value) any {
				warnings = append(warnings, args[0].String())
				return nil
			})
			original := console.Get("warn")
			console.Set("warn", warn)
			defer func() {
				console.Set("warn", original)
				warn.Release()
			}()
			s := &surface{doc: doc}
			defer s.classes.close(doc)
			probe := doc.Call("createElement", "div")
			doc.Get("body").Call("appendChild", probe)
			var slot classSlot
			for i := range ownRulesAfter + 2 {
				s.setClass(probe, &slot, cssText("width:"+strconv.Itoa(31+i)+"px;"))
			}
			width := func() float64 { return probe.Call("getBoundingClientRect").Get("width").Float() }
			if !tc.constructable && !tc.allowInline {
				if width() == 32+ownRulesAfter || !strings.Contains(strings.Join(warnings, "\n"), "nsgo-classes is unavailable (no CSSOM access)") {
					t.Fatalf("blocked fallback: width=%g, warnings=%v", width(), warnings)
				}
				return
			}
			if width() != 32+ownRulesAfter || len(warnings) != 0 {
				t.Fatalf("updated style: width=%g, warnings=%v", width(), warnings)
			}
			s.classes.close(doc)
			if width() == 32+ownRulesAfter {
				t.Fatal("the closed surface's style still applies")
			}
		})
	}
}
