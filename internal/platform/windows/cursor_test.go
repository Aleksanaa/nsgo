//go:build windows

package windows

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestCursorAtTakesASpansCursorAheadOfItsText finds a span's cursor over its characters, the text's own over the others, and none off the text.
func TestCursorAtTakesASpansCursorAheadOfItsText(t *testing.T) {
	w := testWindow()
	style := driver.TextStyle{Font: driver.Font{Family: "Segoe UI", Size: 16, Weight: 400}, Color: driver.RGB(0)}
	at := &driver.AttributedText{Text: "plain link", Style: style, Spans: []driver.TextSpan{
		{Start: 0, End: 6, Style: style},
		{Start: 6, End: 10, Style: style, Cursor: driver.CursorPointer},
	}}
	p := w.Prepare(at)
	defer p.Release()
	size := p.Measure(driver.Auto)
	l := p.Layout(size).(*textLayout)
	defer l.Release()

	shown := driver.ViewStyle{Opacity: 1}
	root := &view{id: 1, kind: driver.KindView, style: shown, frame: driver.Bounds{Size: driver.Size{Width: 400, Height: 200}}}
	content := driver.Bounds{Origin: driver.Point{X: 2, Y: 3}, Size: size}
	text := &view{id: 2, kind: driver.KindText, parent: root, style: shown, text: l, content: content, spans: at.Spans,
		frame: driver.Bounds{Origin: driver.Point{X: 10, Y: 20}, Size: driver.Size{Width: size.Width + 4, Height: size.Height + 6}}}
	text.style.Cursor = driver.CursorHelp
	root.children = []*view{text}
	w.root, w.views = 1, []*view{nil, root, text}

	y := 20 + 3 + size.Height/2
	if c, _, ok := w.cursorAt(driver.Point{X: 10 + 2 + 2, Y: y}); c != driver.CursorHelp || !ok {
		t.Errorf("over the plain span: %v, %v; want the text's help cursor", c, ok)
	}
	if c, _, ok := w.cursorAt(driver.Point{X: 10 + 2 + size.Width - 2, Y: y}); c != driver.CursorPointer || !ok {
		t.Errorf("over the link: %v, %v; want the span's pointer", c, ok)
	}
	if c, _, ok := w.cursorAt(driver.Point{X: 300, Y: 150}); ok {
		t.Errorf("off the text: %v; want none", c)
	}
}
// TestSystemCursorCoversAllCursors verifies systemCursor returns a non-zero
// handle for every driver.Cursor except CursorNone and never panics on diagonal
// resize or out-of-range values.
func TestSystemCursorCoversAllCursors(t *testing.T) {
	for c := driver.CursorAuto; c < driver.CursorCount; c++ {
		h := systemCursor(c)
		if c == driver.CursorNone {
			if h != 0 {
				t.Errorf("systemCursor(CursorNone) = %#x, want 0", h)
			}
			continue
		}
		if h == 0 {
			t.Errorf("systemCursor(%v) = 0, want non-zero handle", c)
		}
	}
	if h := systemCursor(driver.CursorCount); h == 0 {
		t.Errorf("systemCursor(CursorCount) = 0, want fallback handle")
	}
	if h := systemCursor(driver.Cursor(255)); h == 0 {
		t.Errorf("systemCursor(255) = 0, want fallback handle")
	}
}

// TestVideoControlBarKeepsArrowCursor verifies hovering the video control bar's
// play/pause button does not select IDC_HAND (or leak an underlying web view's
// cursor), leaving the platform arrow.
func TestVideoControlBarKeepsArrowCursor(t *testing.T) {
	w := testWindow()
	shown := driver.ViewStyle{Opacity: 1}
	frame := driver.Bounds{Size: driver.Size{Width: 320, Height: 180}}
	root := &view{id: 1, kind: driver.KindView, style: shown, frame: frame}
	wv := &webView{
		portal: &portal{},
		at:     &placement{m: identity},
		cursor: systemCursor(driver.CursorPointer),
	}
	web := &view{id: 2, kind: driver.KindWeb, parent: root, style: shown, frame: frame, web: wv}
	vd := &video{config: driver.VideoConfig{Controls: true}}
	vid := &view{id: 3, kind: driver.KindVideo, parent: root, style: shown, frame: frame, video: vd}
	root.children = []*view{web, vid}
	w.root, w.views = 1, []*view{nil, root, web, vid}

	x := int32(videoButton / 2)
	y := int32(frame.Size.Height - videoBar/2)
	gotVid, lx, _ := w.barAt(x, y)
	if gotVid != vd || lx >= videoButton {
		t.Fatalf("barAt(%d, %d) = (%v, %v), want video play button (lx < %v)", x, y, gotVid, lx, videoButton)
	}
	if w.hostedCursorAt(x, y) {
		t.Fatalf("hostedCursorAt(%d, %d) = true over video play button, want false so the arrow stays", x, y)
	}
	if c, custom, ok := w.cursorAt(w.point(x, y)); ok || c != driver.CursorAuto || custom != nil {
		t.Fatalf("cursorAt over video play button = (%v, %v, %v), want (auto, nil, false)", c, custom, ok)
	}
}

// TestCursorAtShowsIBeamOnlyOverSelectableGlyphs shows CursorText over glyphs of
// a selectable text, span cursors ahead of it, and nothing in trailing blank
// space, over attachments, or inside pressable buttons.
func TestCursorAtShowsIBeamOnlyOverSelectableGlyphs(t *testing.T) {
	w := testWindow()
	style := driver.TextStyle{Font: driver.Font{Family: "Segoe UI", Size: 16, Weight: 400}, Color: driver.RGB(0)}
	at := &driver.AttributedText{Text: "plain link", Style: style, Spans: []driver.TextSpan{
		{Start: 0, End: 6, Style: style},
		{Start: 6, End: 10, Style: style, Link: true, Cursor: driver.CursorPointer},
	}}
	p := w.Prepare(at)
	defer p.Release()
	size := p.Measure(driver.Auto)
	l := p.Layout(size).(*textLayout)
	defer l.Release()

	shown := driver.ViewStyle{Opacity: 1}
	area := &view{id: 1, kind: driver.KindView, props: driver.ViewProps{SelectionArea: true}, style: shown,
		frame: driver.Bounds{Size: driver.Size{Width: 500, Height: 200}}}
	content := driver.Bounds{Origin: driver.Point{X: 2, Y: 3}, Size: size}
	text := &view{id: 2, kind: driver.KindText, parent: area, events: 1 << driver.EventPress, style: shown, text: l, content: content, spans: at.Spans,
		frame: driver.Bounds{Origin: driver.Point{X: 10, Y: 20}, Size: driver.Size{Width: size.Width + 120, Height: size.Height + 6}}}
	attach := &view{id: 3, kind: driver.KindView, parent: text, style: shown,
		frame: driver.Bounds{Origin: driver.Point{X: 2, Y: 3}, Size: driver.Size{Width: 10, Height: size.Height}}}
	text.children = []*view{attach}
	area.children = []*view{text}
	w.root, w.views = 1, []*view{nil, area, text, attach}

	y := 20 + 3 + size.Height/2
	if c, _, ok := w.cursorAt(driver.Point{X: 10 + 2 + 14, Y: y}); c != driver.CursorText || !ok {
		t.Errorf("over plain glyphs: %v, %v; want CursorText", c, ok)
	}
	if c, _, ok := w.cursorAt(driver.Point{X: 10 + 2 + size.Width - 2, Y: y}); c != driver.CursorPointer || !ok {
		t.Errorf("over link glyphs: %v, %v; want CursorPointer", c, ok)
	}
	if c, _, ok := w.cursorAt(driver.Point{X: 10 + 2 + size.Width + 60, Y: y}); ok {
		t.Errorf("over trailing blank space: %v; want none", c)
	}
	if c, _, ok := w.cursorAt(driver.Point{X: 10 + 2 + 4, Y: y}); ok {
		t.Errorf("over inline attachment: %v; want none", c)
	}
	area.events = 1 << driver.EventPress
	if c, _, ok := w.cursorAt(driver.Point{X: 10 + 2 + 14, Y: y}); ok {
		t.Errorf("inside pressable view: %v; want none", c)
	}
}
