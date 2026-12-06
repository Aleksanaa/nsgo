package miniprogram

import (
	"slices"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// fieldConfig is a 10px field whose text goes in a 100 × 20 box at 5, 5.
func fieldConfig() *driver.InputConfig {
	return &driver.InputConfig{Placeholder: "name", Style: driver.TextStyle{Font: driver.Font{Size: 10, Weight: 400}, Color: driver.RGB(0x000000)},
		Content: driver.Bounds{Origin: driver.Point{X: 5, Y: 5}, Size: driver.Size{Width: 100, Height: 20}}}
}

// fieldLines are the painter's lines from the field's font on, which the recording measures at 6 points a byte.
func fieldLines(r *recording) []string {
	i := slices.IndexFunc(r.log, func(s string) bool { return strings.HasPrefix(s, "font=") })
	if i < 0 {
		return nil
	}
	return r.log[i:]
}

func TestScreenDrawsAFieldsPlaceholderTextAndCaret(t *testing.T) {
	m, _, _, _ := fields(fieldConfig(), fieldConfig())
	_, r := painted(m)
	if lines := strings.Join(fieldLines(r), "\n"); !strings.Contains(lines, "fillStyle=rgba(0,0,0,0.4980392156862745)") || !strings.Contains(lines, "fillText(name 5 15)") ||
		strings.Contains(lines, "fillRect(") {
		t.Fatalf("an unfocused empty field draws its placeholder at half strength, without a caret:\n%s", lines)
	}

	// Focused and empty: the placeholder and a caret at the start, in the caret's color.
	cfg := fieldConfig()
	cfg.CaretColor = driver.RGB(0xff0000)
	m.mount(&driver.MountBatch{Items: []driver.MountItem{{Kind: driver.ItemInput, ID: 4, Payload: cfg}}})
	m.field(4, driver.EventFocus, "")
	_, r = painted(m)
	if !r.has("fillText(name 5 15)", "fillStyle=rgba(255,0,0,1)", "fillRect(5 9 2 12)") {
		t.Fatalf("focused empty field:\n%s", strings.Join(fieldLines(r), "\n"))
	}

	// Its text, the caret after it.
	m.edited(4, "abc")
	_, r = painted(m)
	if !r.has("fillStyle=rgba(0,0,0,1)", "fillText(abc 5 15)", "fillRect(23 9 2 12)") {
		t.Fatalf("focused field with text:\n%s", strings.Join(fieldLines(r), "\n"))
	}

	// A line wider than the box shows its end.
	m.edited(4, strings.Repeat("x", 20))
	_, r = painted(m)
	if !r.has("fillText("+strings.Repeat("x", 20)+" -17 15)", "fillRect(103 9 2 12)") {
		t.Fatalf("long line:\n%s", strings.Join(fieldLines(r), "\n"))
	}

	// Hidden caret, then a readonly field: no caret.
	cfg.HideCaret = true
	m.mount(&driver.MountBatch{Items: []driver.MountItem{{Kind: driver.ItemInput, ID: 4, Payload: cfg}}})
	if _, r = painted(m); slices.ContainsFunc(fieldLines(r), func(s string) bool { return strings.HasPrefix(s, "fillRect(") }) {
		t.Fatalf("a hidden caret was drawn:\n%s", strings.Join(fieldLines(r), "\n"))
	}
}

func TestScreenPutsTheCaretAfterAlignedAndMultilineText(t *testing.T) {
	right := fieldConfig()
	right.Style.Align = driver.TextAlignRight
	multi := fieldConfig()
	multi.Multiline = true
	multi.Style.LineHeight = 14
	multi.Style.Align = driver.TextAlignCenter
	m, _, _, _ := fields(right, multi)
	m.edited(4, "ab")
	m.field(4, driver.EventFocus, "")
	_, r := painted(m)
	if !r.has("textAlign=right", "fillText(ab 103 15)", "fillRect(103 9 2 12)") {
		t.Fatalf("right-aligned:\n%s", strings.Join(fieldLines(r), "\n"))
	}
	m.edited(5, "one\nfour")
	m.field(5, driver.EventFocus, "")
	_, r = painted(m)
	if !r.has("textAlign=center", "fillText(one 55 5)", "fillText(four 55 19)", "fillRect(67 20 2 12)") {
		t.Fatalf("multiline:\n%s", strings.Join(r.log, "\n"))
	}
}

func TestHostFamiliesNameLoadedFonts(t *testing.T) {
	t.Cleanup(func() { hostFamilies.Store(nil) })
	font := driver.Font{Size: 12, Weight: 400, Family: "Orbit Sans"}
	if got := canvasFont(font); !strings.Contains(got, `"Orbit Sans", `) {
		t.Fatalf("before loading: %s", got)
	}
	setHostFamily("Orbit Sans", "wxfont_1")
	setHostFamily("Other", "wxfont_2")
	if got := canvasFont(font); !strings.Contains(got, ` "wxfont_1", `) || strings.Contains(got, "Orbit Sans") {
		t.Fatalf("after loading: %s", got)
	}
	if got := fontCSS(driver.Font{Size: 12, Weight: 400, Family: "Other"}); !strings.Contains(got, `font-family:"wxfont_2", `) {
		t.Fatalf("css: %s", got)
	}
}

func TestFontFileNameFollowsContent(t *testing.T) {
	a, b := fontFileName([]byte("OTTOaaaa")), fontFileName([]byte("OTTObbbb"))
	if a == b || a != fontFileName([]byte("OTTOaaaa")) || !strings.HasPrefix(a, "nsgo-font-") || !strings.HasSuffix(a, ".otf") {
		t.Fatalf("names %s, %s", a, b)
	}
	if got := fontFileName([]byte("wOF2....")); !strings.HasSuffix(got, ".woff2") {
		t.Fatalf("woff2: %s", got)
	}
	if got := fontFileName([]byte{0, 1, 0, 0}); !strings.HasSuffix(got, ".ttf") {
		t.Fatalf("ttf: %s", got)
	}
}
