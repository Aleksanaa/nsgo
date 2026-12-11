//go:build darwin

package apple

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"unicode/utf16"
	"unicode/utf8"
	"unsafe"

	"github.com/ebitengine/purego"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestFittedColumnKeepsWrappedTextAboveNextItem(t *testing.T) {
	root := core.NewRoot(core.RootOptions{})
	t.Cleanup(root.Dispose)
	tree := core.NewTree(root, TextEngine{})
	tree.SetEnvironment(core.Environment{PixelRatio: 2})
	tree.Resize(core.Size{Width: 240, Height: 300}, core.Geometry{})

	var text, next core.Ref
	tree.Mount(func(*core.Scope) core.Node {
		return core.View{Style: core.Style{AlignItems: core.AlignEnd}, Children: []core.Node{
			core.View{Style: core.Style{MaxWidth: core.Pt(62.5)}, Children: []core.Node{
				core.View{Children: []core.Node{
					core.Text{Ref: &text, Content: strings.Repeat("A\u3002\u7532\u4e59\uff0c\u4e19\u4e01", 4) + "\u4e0b\uff1f",
						Style: core.Style{Language: "zh-Hans", FontSize: 14.5, LineHeight: 23.2}},
				}},
			}},
			core.View{Ref: &next, Style: core.Style{Width: core.Pt(10), Height: core.Pt(10)}},
		}}
	})
	for _, item := range tree.Commit().Items {
		if item.Kind == driver.ItemText {
			t.Cleanup(item.Text.Layout.(*Layout).Release)
		}
	}
	textBox, textOK := text.Bounds()
	nextBox, nextOK := next.Bounds()
	if !textOK || !nextOK {
		t.Fatal("text and next item should both have bounds")
	}
	if bottom := textBox.Origin.Y + textBox.Size.Height; bottom > nextBox.Origin.Y {
		t.Fatalf("wrapped text ends at %v, next item starts at %v", bottom, nextBox.Origin.Y)
	}
}

func TestAttachmentUsesBaselineOfFallbackText(t *testing.T) {
	root := core.NewRoot(core.RootOptions{})
	t.Cleanup(root.Dispose)
	tree := core.NewTree(root, TextEngine{})
	tree.Resize(core.Size{Width: 300, Height: 150}, core.Geometry{})

	var outer, inner core.Ref
	tree.Mount(func(*core.Scope) core.Node {
		return core.Text{Ref: &outer, Style: core.Style{FontFamily: "Menlo", FontSize: 22}, Spans: []core.Span{
			{Content: "AB "},
			{Attachment: core.View{Children: []core.Node{
				core.Text{Ref: &inner, Content: "漢字"},
			}}},
		}}
	})
	var outside, inside *Layout
	for _, it := range tree.Commit().Items {
		if it.Kind != driver.ItemText {
			continue
		}
		l := it.Text.Layout.(*Layout)
		t.Cleanup(l.Release)
		if it.Text.Text == "漢字" {
			inside = l
		} else {
			outside = l
		}
	}
	if outside == nil || inside == nil {
		t.Fatal("both texts should be mounted")
	}
	fallback := inside.TextLines()[0].Descender
	plain := TextEngine{}.Prepare(&driver.AttributedText{
		Text: "AB", Style: driver.TextStyle{Font: driver.Font{Family: "Menlo", Size: 22}},
	})
	defer plain.Release()
	plainLayout := plain.Layout(core.Size{Width: 300, Height: 30}).(*Layout)
	defer plainLayout.Release()
	if fallback == plainLayout.TextLines()[0].Descender {
		t.Fatalf("CJK fallback has the same descent as Menlo (%v)", fallback)
	}
	_, outerLines, _ := outside.placed()
	_, innerLines, _ := inside.placed()
	outerBox, outerOK := outer.Bounds()
	innerBox, innerOK := inner.Bounds()
	if !outerOK || !innerOK {
		t.Fatal("both texts should have bounds")
	}
	want := float64(outerBox.Origin.Y) + outerLines[0].Y
	got := float64(innerBox.Origin.Y) + innerLines[0].Y
	if got < want-0.01 || got > want+0.01 {
		t.Fatalf("fallback text baseline = %v, surrounding line baseline = %v", got, want)
	}
}

var (
	cgBitmapOnce     sync.Once
	cgDeviceRGB      func() uintptr
	cgBitmapCtxNew   func(data unsafe.Pointer, w, h, bits, row, space uintptr, info uint32) uintptr
	cgDeviceRGBSpace uintptr
)

func initCGBitmap() {
	cgBitmapOnce.Do(func() {
		cg := load("/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics")
		purego.RegisterLibFunc(&cgDeviceRGB, cg, "CGColorSpaceCreateDeviceRGB")
		purego.RegisterLibFunc(&cgBitmapCtxNew, cg, "CGBitmapContextCreate")
		cgDeviceRGBSpace = cgDeviceRGB()
	})
}

// render draws text laid out at size into a white RGBA bitmap, as a
// flipped view's drawing does.
func render(t *testing.T, text *driver.AttributedText, size driver.Size) (*image.RGBA, *Layout) {
	t.Helper()
	p := TextEngine{}.Prepare(text)
	defer p.Release()
	return renderWith(t, p, size)
}

// renderWith is render of a text prepared already.
func renderWith(t *testing.T, p driver.PreparedText, size driver.Size) (*image.RGBA, *Layout) {
	t.Helper()
	initCGBitmap()
	w, h := int(size.Width), int(size.Height)
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := range img.Pix {
		img.Pix[i] = 0xff
	}
	const premultipliedLast = 1
	ctx := cgBitmapCtxNew(unsafe.Pointer(&img.Pix[0]), uintptr(w), uintptr(h), 8, uintptr(img.Stride), cgDeviceRGBSpace, premultipliedLast)
	defer Release(ctx)
	return draw(t, ctx, img, p, size)
}

func draw(t *testing.T, ctx uintptr, img *image.RGBA, p driver.PreparedText, size driver.Size) (*image.RGBA, *Layout) {
	t.Helper()
	w, h := int(size.Width), int(size.Height)
	l := p.Layout(size).(*Layout)
	t.Cleanup(l.Release)
	// The bitmap's rows go top down in memory but its space is y up:
	// flip it as a flipped view's is.
	cgContextTranslateCTM(ctx, 0, float64(h))
	cgContextScaleCTM(ctx, 1, -1)
	l.DrawBackgrounds(ctx, Rect(0, 0, 0, 0))
	l.Draw(ctx, float64(h), Rect(0, 0, float64(w), float64(h)), true)
	if dir := os.Getenv("NSGO_TEXT_PNG"); dir != "" {
		f, err := os.Create(dir + "/" + strings.ReplaceAll(t.Name(), "/", "-") + ".png")
		if err == nil {
			png.Encode(f, img)
			f.Close()
		}
	}
	return img, l
}

// inked counts the pixels in r darker than white, and those that are red.
func inked(img *image.RGBA, r image.Rectangle) (dark, red int) {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			c := img.RGBAAt(x, y)
			if c.R < 200 || c.G < 200 || c.B < 200 {
				dark++
			}
			if c.R > 180 && c.G < 120 && c.B < 120 {
				red++
			}
		}
	}
	return dark, red
}

func TestTextEllipsizeModes(t *testing.T) {
	text := "Lorem ipsum dolor sit amet, consectetur adipiscing elit, sed do eiusmod tempor"
	for name, mode := range map[string]driver.EllipsizeMode{"tail": driver.EllipsizeTail, "head": driver.EllipsizeHead,
		"middle": driver.EllipsizeMiddle, "clip": driver.EllipsizeClip} {
		t.Run(name, func(t *testing.T) {
			at := driver.AttributedText{Text: text, Style: driver.TextStyle{Font: driver.Font{Size: 14, Weight: 400}, Color: driver.RGB(0)},
				MaxLines: 2, Ellipsize: mode}
			_, l := render(t, &at, driver.Size{Width: 200, Height: 40})
			lines := l.TextLines()
			if len(lines) != 2 {
				t.Fatalf("%d lines, want 2", len(lines))
			}
			if w := lines[1].Bounds.Size.Width; w > 201 {
				t.Errorf("last line %v wide, want within 200", w)
			}
			if lines[1].End != len(text) {
				t.Errorf("last line ends at %d, want the text's end", lines[1].End)
			}
			if lines[0].CapHeight <= 0 || lines[0].XHeight <= 0 || lines[0].Ascender <= 0 {
				t.Errorf("metrics %+v", lines[0])
			}
		})
	}
}

func TestLimitedTextUsesAvailableWidth(t *testing.T) {
	const width driver.Points = 72
	for _, tc := range []struct {
		name, text string
		lines      int
	}{
		{"one line", "Earth Science Weekly", 1},
		{"two lines", "Short line\nA Supercalifragilisticexpialidocious", 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := TextEngine{}.Prepare(&driver.AttributedText{Text: tc.text, MaxLines: tc.lines,
				Style: driver.TextStyle{Font: driver.Font{Size: 13}, Color: driver.RGB(0)}})
			defer p.Release()
			size := p.Measure(width)
			fitted := p.Layout(size).(*Layout)
			defer fitted.Release()
			fixed := p.Layout(driver.Size{Width: width, Height: size.Height}).(*Layout)
			defer fixed.Release()
			got, want := fitted.TextLines(), fixed.TextLines()
			if len(got) != tc.lines || len(want) != tc.lines {
				t.Fatalf("got %d lines at measured size %v and %d at width %v, want %d", len(got), size, len(want), width, tc.lines)
			}
			if g, w := got[tc.lines-1].Bounds.Size.Width, want[tc.lines-1].Bounds.Size.Width; g < w-0.5 {
				t.Errorf("last line is %v points wide in the measured %v-point box, want %v as in the %v-point box", g, size.Width, w, width)
			}
		})
	}
}

func TestLimitedTextKeepsWidthAtHardBreak(t *testing.T) {
	p := TextEngine{}.Prepare(&driver.AttributedText{Text: "Short\nline", MaxLines: 1,
		Style: driver.TextStyle{Font: driver.Font{Size: 13}, Color: driver.RGB(0)}})
	defer p.Release()
	if bounded, intrinsic := p.Measure(200), p.Measure(driver.Auto); bounded != intrinsic {
		t.Errorf("text cut at a hard break measures %v with room to spare, want intrinsic size %v", bounded, intrinsic)
	}
}

func TestLimitedTextAlignsEllipsis(t *testing.T) {
	const width driver.Points = 72
	for _, tc := range []struct {
		name  string
		align driver.TextAlign
		rtl   bool
		flush driver.Points
	}{
		{"center", driver.TextAlignCenter, false, 0.5},
		{"end", driver.TextAlignEnd, false, 1},
		{"RTL start", driver.TextAlignStart, true, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			at := driver.AttributedText{Text: "Earth Science Weekly", MaxLines: 1, Style: driver.TextStyle{
				Font: driver.Font{Size: 13}, Color: driver.RGB(0), Align: tc.align, RTL: tc.rtl,
			}}
			_, l := render(t, &at, driver.Size{Width: width, Height: 24})
			lines := l.TextLines()
			if len(lines) != 1 {
				t.Fatalf("got %d lines, want 1", len(lines))
			}
			b := lines[0].Bounds
			want := (width - b.Size.Width) * tc.flush
			if b.Size.Width <= 0 || b.Size.Width > width || b.Origin.X < want-0.5 || b.Origin.X > want+0.5 {
				t.Errorf("truncated line at x=%v, width=%v: want x=%v within %v points", b.Origin.X, b.Size.Width, want, width)
			}
		})
	}
}

func TestTextDecorationsAndShadow(t *testing.T) {
	red := driver.RGB(0xff0000)
	at := driver.AttributedText{Text: "Wavy", Style: driver.TextStyle{Font: driver.Font{Size: 20, Weight: 400}, Color: driver.RGB(0x000000),
		Decoration: driver.TextDecorationUnderline, DecorationStyle: driver.DecorationWavy, DecorationColor: red}}
	img, _ := render(t, &at, driver.Size{Width: 80, Height: 30})
	if _, r := inked(img, img.Rect); r < 10 {
		t.Errorf("a wavy red underline drew %d red pixels", r)
	}
	plain := driver.AttributedText{Text: "Shadow", Style: driver.TextStyle{Font: driver.Font{Size: 20, Weight: 400}, Color: driver.RGB(0xffffff)}}
	img, _ = render(t, &plain, driver.Size{Width: 90, Height: 30})
	if d, _ := inked(img, img.Rect); d != 0 {
		t.Fatalf("white text drew %d dark pixels", d)
	}
	plain.Shadow = driver.TextShadow{Color: driver.RGB(0x000000), Offset: driver.Point{X: 2, Y: 2}}
	img, _ = render(t, &plain, driver.Size{Width: 90, Height: 30})
	if d, _ := inked(img, img.Rect); d < 20 {
		t.Errorf("a black shadow drew %d dark pixels", d)
	}
}

func TestTextJustified(t *testing.T) {
	at := driver.AttributedText{Text: "aa bb cc dd ee ff gg hh ii jj kk ll mm nn oo pp", Style: driver.TextStyle{
		Font: driver.Font{Size: 14, Weight: 400}, Color: driver.RGB(0), Align: driver.TextAlignJustify}}
	_, l := render(t, &at, driver.Size{Width: 120, Height: 80})
	lines := l.TextLines()
	if len(lines) < 2 {
		t.Fatalf("%d lines, want several", len(lines))
	}
	if w := lines[0].Bounds.Size.Width; w < 118 {
		t.Errorf("first line %v wide, want stretched to 120", w)
	}
	if lines[1].Start != lines[0].End {
		t.Errorf("lines %+v do not follow each other", lines[:2])
	}
}

func TestLayoutsHitTestTheirCharacters(t *testing.T) {
	style := driver.TextStyle{Font: driver.Font{Size: 20}, Color: driver.RGB(0), Align: driver.TextAlignStart}
	text := &driver.AttributedText{Text: "abc def\nghi", Style: style}
	p := TextEngine{}.Prepare(text)
	defer p.Release()
	size := p.Measure(driver.Auto)
	l := p.Layout(size).(*Layout)
	defer l.Release()
	lines := l.TextLines()
	if len(lines) != 2 {
		t.Fatalf("%d lines, want 2", len(lines))
	}
	first := lines[0].Bounds
	// Past the first line's end: before its break, on that line.
	if c := l.HitTest(driver.Point{X: first.Size.Width + 50, Y: first.Origin.Y + 2}); c.Offset != 7 {
		t.Fatalf("past the first line: %+v, want 7", c)
	}
	if c := l.HitTest(driver.Point{X: -5, Y: first.Size.Height + 4}); c.Offset != 8 {
		t.Fatalf("the second line's start: %+v, want 8", c)
	}
	a, ok := l.CaretRect(driver.Caret{Offset: 1})
	b, _ := l.CaretRect(driver.Caret{Offset: 2})
	if !ok || a.Origin.X <= 0 || b.Origin.X <= a.Origin.X || a.Size.Height < 20 {
		t.Fatalf("carets %v and %v should step right, line high", a, b)
	}
	if c := l.HitTest(driver.Point{X: (a.Origin.X+b.Origin.X)/2 + 1, Y: 2}); c.Offset != 2 {
		t.Fatalf("right of the middle of b: %+v, want 2", c)
	}
	rects := l.RangeRects(5, 9, nil)
	if len(rects) != 2 || rects[1].Origin.Y <= rects[0].Origin.Y || rects[0].Origin.X+rects[0].Size.Width < first.Size.Width-0.5 {
		t.Fatalf("a range across the break covers %v, want the rest of the first line and the second's start", rects)
	}
	// Mixed directions: the Hebrew is drawn right to left after "ab".
	mixed := TextEngine{}.Prepare(&driver.AttributedText{Text: "ab אבג cd", Style: style})
	defer mixed.Release()
	ml := mixed.Layout(mixed.Measure(driver.Auto)).(*Layout)
	defer ml.Release()
	if r := ml.RangeRects(1, 5, nil); len(r) != 2 {
		t.Fatalf("a range from b into the Hebrew covers %v, want two boxes", r)
	}
	// A run's last character ends where the next run starts.
	bold := style
	bold.Font.Weight = 700
	styled := TextEngine{}.Prepare(&driver.AttributedText{Text: "NSGo runs apps", Style: style,
		Spans: []driver.TextSpan{{Start: 0, End: 4, Style: bold}}})
	defer styled.Release()
	sl := styled.Layout(styled.Measure(driver.Auto)).(*Layout)
	defer sl.Release()
	apps, _ := sl.CaretRect(driver.Caret{Offset: 10})
	if r := sl.RangeRects(10, 14, nil); len(r) != 1 || r[0].Origin.X < apps.Origin.X-0.5 {
		t.Fatalf("the range of apps covers %v, want one box from x %v", r, apps.Origin.X)
	}
	empty := TextEngine{}.Prepare(&driver.AttributedText{Style: style})
	defer empty.Release()
	el := empty.Layout(empty.Measure(driver.Auto)).(*Layout)
	if r, ok := el.CaretRect(driver.Caret{}); !ok || r.Size.Height <= 0 || el.HitTest(driver.Point{X: 5, Y: 5}).Offset != 0 {
		t.Fatalf("an empty text's caret %v %v", r, ok)
	}
	el.Release()
	unread := p.Layout(size).(*Layout)
	unread.Release()
	if c := unread.HitTest(driver.Point{X: 10, Y: 2}); c != (driver.Caret{}) {
		t.Fatalf("a layout released unread answered %+v", c)
	}
}

func TestHiddenSpansSkipped(t *testing.T) {
	black := driver.RGB(0x000000)
	red := driver.RGB(0xff0000)
	base := driver.TextStyle{Font: driver.Font{Family: "Menlo", Size: 20, Weight: 400}, Color: black}

	// 1. A hidden span keeps its layout advance while skipping glyphs,
	//    decorations, background and shadow, and visible spans around it
	//    stay at the exact same positions.
	text := "AAA   BBB   CCC"
	shown := &driver.AttributedText{
		Text:  text,
		Style: base,
		Spans: []driver.TextSpan{
			{Start: 0, End: 6, Style: base},
			{Start: 6, End: 9, Style: base},
			{Start: 9, End: len(text), Style: base},
		},
	}
	hiddenStyle := base
	hiddenStyle.Decoration = driver.TextDecorationUnderline | driver.TextDecorationLineThrough
	hiddenStyle.DecorationColor = red
	withHidden := &driver.AttributedText{
		Text:  text,
		Style: base,
		Spans: []driver.TextSpan{
			{Start: 0, End: 6, Style: base},
			{Start: 6, End: 9, Style: hiddenStyle, Hidden: true, Background: driver.TextBackground{Color: red}},
			{Start: 9, End: len(text), Style: base},
		},
	}
	ps := TextEngine{}.Prepare(shown)
	defer ps.Release()
	ph := TextEngine{}.Prepare(withHidden)
	defer ph.Release()
	sizeS, sizeH := ps.Measure(driver.Auto), ph.Measure(driver.Auto)
	if sizeS != sizeH {
		t.Fatalf("measured size changed: visible %v, hidden %v", sizeS, sizeH)
	}
	canvas := driver.Size{Width: 240, Height: 40}
	imgS, layS := renderWith(t, ps, canvas)
	imgH, layH := renderWith(t, ph, canvas)
	caretStartS, _ := layS.CaretRect(driver.Caret{Offset: 6})
	caretEndS, _ := layS.CaretRect(driver.Caret{Offset: 9})
	caretEndH, _ := layH.CaretRect(driver.Caret{Offset: 9})
	if caretEndS.Origin.X != caretEndH.Origin.X {
		t.Fatalf("trailing span x = %v, want %v", caretEndH.Origin.X, caretEndS.Origin.X)
	}
	midRect := image.Rect(int(caretStartS.Origin.X)+1, 0, int(caretEndS.Origin.X)-1, int(canvas.Height))
	if d, _ := inked(imgS, midRect); d < 20 {
		t.Fatalf("control visible middle span drew only %d dark pixels", d)
	}
	if d, r := inked(imgH, midRect); d != 0 || r != 0 {
		t.Errorf("hidden middle span drew %d dark and %d red pixels", d, r)
	}
	// Visible left and right spans still draw.
	leftRect := image.Rect(0, 0, int(caretStartS.Origin.X)-2, int(canvas.Height))
	rightRect := image.Rect(int(caretEndS.Origin.X)+2, 0, int(canvas.Width), int(canvas.Height))
	if d, _ := inked(imgH, leftRect); d < 20 {
		t.Errorf("left visible span drew only %d dark pixels", d)
	}
	if d, _ := inked(imgH, rightRect); d < 20 {
		t.Errorf("right visible span drew only %d dark pixels", d)
	}

	// 2. Hidden color emoji, decorations and shadow draw nothing at all.
	allHidden := &driver.AttributedText{
		Text:   "😀 Hide",
		Style:  base,
		Shadow: driver.TextShadow{Color: black, Offset: driver.Point{X: 3, Y: 3}, Radius: 2},
		Spans: []driver.TextSpan{{
			Start: 0, End: len("😀 Hide"), Hidden: true,
			Style: driver.TextStyle{
				Font:            base.Font,
				Color:           black,
				Decoration:      driver.TextDecorationUnderline | driver.TextDecorationLineThrough,
				DecorationStyle: driver.DecorationWavy,
				DecorationColor: red,
			},
			Background: driver.TextBackground{Color: red},
		}},
	}
	imgAll, _ := render(t, allHidden, driver.Size{Width: 160, Height: 48})
	if d, r := inked(imgAll, imgAll.Rect); d != 0 || r != 0 {
		t.Errorf("all-hidden emoji+deco+shadow drew %d dark and %d red pixels", d, r)
	}

	// 3. Visible span keeps its solid underline and shadow alongside a hidden span.
	underlined := base
	underlined.Decoration = driver.TextDecorationUnderline
	underlined.DecorationColor = red
	mixed := &driver.AttributedText{
		Text:   "Show     Hide",
		Style:  base,
		Shadow: driver.TextShadow{Color: black, Offset: driver.Point{X: 2, Y: 2}},
		Spans: []driver.TextSpan{
			{Start: 0, End: 4, Style: underlined},
			{Start: 4, End: 9, Style: base},
			{Start: 9, End: 13, Style: underlined, Hidden: true},
		},
	}
	imgMix, layMix := render(t, mixed, driver.Size{Width: 220, Height: 48})
	showEnd, _ := layMix.CaretRect(driver.Caret{Offset: 4})
	hideStart, _ := layMix.CaretRect(driver.Caret{Offset: 9})
	if _, r := inked(imgMix, image.Rect(0, 0, int(showEnd.Origin.X)+4, 48)); r < 10 {
		t.Errorf("visible span alongside hidden span drew only %d red underline pixels", r)
	}
	if d, r := inked(imgMix, image.Rect(int(hideStart.Origin.X), 0, 220, 48)); d != 0 || r != 0 {
		t.Errorf("hidden span with underline and shadow drew %d dark and %d red pixels", d, r)
	}
}

// TestTextWrapsWhereItMeasures checks that a text measured at a width draws on as many lines as it measured there, where a line of it is a little wider than the box but within the half point Layout wraps past it (#2733).
func TestTextWrapsWhereItMeasures(t *testing.T) {
	base := driver.TextStyle{Font: driver.Font{Size: 16}, Color: driver.RGB(0), LineHeight: 23}
	heavy := base
	heavy.Font.Weight = 900
	// A line with a heavy, backgrounded word, twice: the box is a hair narrower than the line, which Layout fits twice and Measure, without the same slack, fits a character fewer of on each of three lines.
	line := "この俺を差し置いた剣聖の名を目指す者は全て弓矢"
	a, b := len("この俺を"), len("この俺を差し置いた")
	mark := func(at int) driver.TextSpan {
		return driver.TextSpan{Start: at + a, End: at + b, Style: heavy, Background: driver.TextBackground{Color: driver.RGB(0xffd60a), Radius: 3}}
	}
	for _, tc := range []struct {
		name       string
		line, text driver.AttributedText
	}{
		{"framed", driver.AttributedText{Text: line, Style: base, Spans: []driver.TextSpan{mark(0)}},
			driver.AttributedText{Text: line + line, Style: base, Spans: []driver.TextSpan{mark(0), mark(len(line))}}},
		{"one line", driver.AttributedText{Text: "Earth Science Weekly", Style: driver.TextStyle{Font: driver.Font{Size: 13}, Color: driver.RGB(0)}},
			driver.AttributedText{Text: "Earth Science Weekly", Style: driver.TextStyle{Font: driver.Font{Size: 13}, Color: driver.RGB(0)}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			one := TextEngine{}.Prepare(&tc.line)
			width := one.Measure(driver.Auto).Width - 0.25
			one.Release()
			p := TextEngine{}.Prepare(&tc.text)
			defer p.Release()
			size := p.Measure(width)
			l := p.Layout(driver.Size{Width: width, Height: size.Height}).(*Layout)
			defer l.Release()
			lines := l.TextLines()
			last := lines[len(lines)-1].Bounds
			if bottom := last.Origin.Y + last.Size.Height; bottom < size.Height-1 {
				t.Errorf("measures %v at width %v, draws %d lines ending at %v", size, width, len(lines), bottom)
			}
			if size.Width > width {
				t.Errorf("measures %v wide at width %v", size.Width, width)
			}
		})
	}
}

// TestEmptyLineAfterHangingPunctuation lays out a paragraph whose last character, a CJK full stop, CoreText hangs past the frame's edge, then an empty line: the framesetter takes both breaks into the hanging line unless the empty line holds a character. At the paragraph's own width, as a text sized to its content is laid, and at the widths around it, the empty line stays a line of its own that the caret reaches, and spans and selections across it keep the text's offsets.
func TestEmptyLineAfterHangingPunctuation(t *testing.T) {
	const first = "今天天气很好，我们在公园里散步，还顺路去街角书店买了几本新书。"
	const second = "晚上回家以后泡了一壶热茶，坐在窗边慢慢翻看。"
	style := driver.TextStyle{Font: driver.Font{Size: 14.5}, LineHeight: 23.2, Color: driver.RGB(0)}
	p := TextEngine{}.Prepare(&driver.AttributedText{Text: first, Style: style})
	fits := p.Measure(driver.Auto).Width
	p.Release()
	units := len(utf16.Encode([]rune(first)))
	for _, sep := range []string{"\n", "\r\n", "\u2029"} {
		sepUnits := len(utf16.Encode([]rune(sep)))
		for _, extra := range []driver.Points{0, 0.5, 3, 7, 20} {
			text := first + sep + sep + second
			p := TextEngine{}.Prepare(&driver.AttributedText{Text: text, Style: style})
			size := p.Measure(fits + extra)
			// A box sized to its content gets no wider than the width it had.
			l := p.Layout(driver.Size{Width: min(size.Width, fits+extra), Height: size.Height}).(*Layout)
			lines := l.TextLines()
			blank := -1
			for i, line := range lines {
				if text[line.Start:line.End] == sep {
					blank = i
				}
			}
			name := fmt.Sprintf("%q at %v+%v points", sep, fits, extra)
			if blank != 1 || lines[len(lines)-1].End != len(text) {
				t.Errorf("%s: lines %+v of %d bytes, want the empty line second and the text to its end", name, lines, len(text))
			} else if want := driver.Points(23.2 * float64(len(lines))); size.Height < want-1 {
				t.Errorf("%s: %d lines measure %v points tall, want %v", name, len(lines), size.Height, want)
			} else {
				b := lines[1].Bounds
				// The empty line's break is at the text's UTF-16 offset past the paragraph and its break.
				if c := l.HitTest(driver.Point{X: b.Origin.X + 40, Y: b.Origin.Y + b.Size.Height/2}); c.Offset != units+sepUnits {
					t.Errorf("%s: a press on the empty line puts the caret at %+v, want offset %d", name, c, units+sepUnits)
				}
				// A selection crossing the empty line covers all three lines with the text's UTF-16 offsets.
				rects := l.RangeRects(units-1, units+2*sepUnits+1, nil)
				if len(rects) < 3 || rects[len(rects)-1].Origin.Y < lines[2].Bounds.Origin.Y-1 || rects[len(rects)-1].Size.Width <= 0 {
					t.Errorf("%s: selection across the empty line gave rects %+v, want rects covering line 2 at y=%v", name, rects, lines[2].Bounds.Origin.Y)
				}
			}
			l.Release()
			p.Release()
		}
	}
	// A span crossing the empty line maps its byte offsets past the pad onto the second paragraph.
	text := first + "\n\n" + second
	p = TextEngine{}.Prepare(&driver.AttributedText{
		Text:  text,
		Style: style,
		Spans: []driver.TextSpan{{
			Start:      len(first) - len("。"),
			End:        len(first) + 2 + len("晚"),
			Style:      style,
			Background: driver.TextBackground{Color: driver.RGB(0xeeeeee)},
		}},
	})
	size := p.Measure(fits)
	l := p.Layout(driver.Size{Width: min(size.Width, fits), Height: size.Height}).(*Layout)
	lines := l.TextLines()
	var onSecond bool
	for _, u := range l.under {
		if len(lines) >= 3 && u.rect.Origin.Y >= float64(lines[2].Bounds.Origin.Y)-1 && u.rect.Size.Width > 0 {
			onSecond = true
		}
	}
	if !onSecond {
		t.Errorf("span across the empty line placed no background on line 2 (lines=%d, under=%+v)", len(lines), l.under)
	}
	l.Release()
	p.Release()
}

func TestTruncatedLineDecorations(t *testing.T) {
	red := driver.RGB(0xff0000)
	black := driver.RGB(0x000000)
	base := driver.TextStyle{Font: driver.Font{Size: 11.5}, Color: black}
	text := "…Issue 查看](https://git.example.org/nice/workspace/src"
	niceAt := strings.Index(text, "nice")
	niceEnd := niceAt + len("nice")

	// Measure where "nice" starts on the untruncated single line so we can verify
	// that tail truncation never flips a straddling span back onto [0, x0].
	full := TextEngine{}.Prepare(&driver.AttributedText{Text: text, Style: base})
	fullLayout := full.Layout(full.Measure(driver.Auto)).(*Layout)
	niceStartCaret, ok := fullLayout.CaretRect(driver.Caret{Offset: len(utf16.Encode([]rune(text[:niceAt])))})
	if !ok {
		t.Fatal("failed to locate 'nice' on untruncated line")
	}
	niceEndCaret, ok := fullLayout.CaretRect(driver.Caret{Offset: len(utf16.Encode([]rune(text[:niceEnd])))})
	if !ok {
		t.Fatal("failed to locate end of 'nice' on untruncated line")
	}
	niceX0 := float64(niceStartCaret.Origin.X)
	niceX1 := float64(niceEndCaret.Origin.X)
	fullLayout.Release()
	full.Release()

	t.Run("tail straddling span highlights only kept prefix", func(t *testing.T) {
		// Pick a width that keeps "ni" and drops "ce…" right inside "nice".
		w := driver.Points(niceX0 + 20)
		at := &driver.AttributedText{
			Text: text, Style: base, MaxLines: 1, Ellipsize: driver.EllipsizeTail,
			Spans: []driver.TextSpan{{
				Start: niceAt, End: niceEnd,
				Style:      base,
				Background: driver.TextBackground{Color: red},
			}},
		}
		img, l := render(t, at, driver.Size{Width: w, Height: 20})
		if len(l.under) != 1 {
			t.Fatalf("got %d background boxes %+v, want 1", len(l.under), l.under)
		}
		box := l.under[0].rect
		if box.Origin.X < niceX0-1 || box.Origin.X > niceX0+1 {
			t.Fatalf("straddling background starts at x=%.2f (width=%.2f), want ~%.2f (must not flip to x=0)", box.Origin.X, box.Size.Width, niceX0)
		}
		if box.Size.Width <= 0 || box.Origin.X+box.Size.Width >= float64(w) {
			t.Fatalf("straddling background width=%.2f at x=%.2f exceeds line width %v", box.Size.Width, box.Origin.X, w)
		}
		if _, r := inked(img, image.Rect(0, 0, int(niceX0)-2, 20)); r != 0 {
			t.Errorf("prefix before 'nice' painted %d red pixels, want 0", r)
		}
		if _, r := inked(img, image.Rect(int(box.Origin.X), 0, int(box.Origin.X+box.Size.Width), 20)); r < 10 {
			t.Errorf("visible prefix of 'nice' painted only %d red pixels", r)
		}
	})

	t.Run("tail span ending at cutoff keeps its own box", func(t *testing.T) {
		// Keep all of "nice" while truncating the suffix immediately after it.
		w := driver.Points(niceX1 + 12)
		at := &driver.AttributedText{
			Text: text, Style: base, MaxLines: 1, Ellipsize: driver.EllipsizeTail,
			Spans: []driver.TextSpan{{
				Start: niceAt, End: niceEnd,
				Style:      base,
				Background: driver.TextBackground{Color: red},
			}},
		}
		img, l := render(t, at, driver.Size{Width: w, Height: 20})
		if len(l.under) != 1 {
			t.Fatalf("got %d background boxes %+v, want 1", len(l.under), l.under)
		}
		box := l.under[0].rect
		if box.Origin.X < niceX0-1 || box.Size.Width < (niceX1-niceX0)-2 {
			t.Fatalf("box = %+v, want [%.2f, %.2f]", box, niceX0, niceX1)
		}
		if _, r := inked(img, image.Rect(0, 0, int(niceX0)-2, 20)); r != 0 {
			t.Errorf("prefix before 'nice' painted %d red pixels, want 0", r)
		}
	})

	t.Run("tail span completely truncated draws nothing", func(t *testing.T) {
		w := driver.Points(niceX0 - 25)
		strike := base
		strike.Decoration = driver.TextDecorationLineThrough
		strike.DecorationColor = red
		at := &driver.AttributedText{
			Text: text, Style: base, MaxLines: 1, Ellipsize: driver.EllipsizeTail,
			Spans: []driver.TextSpan{{
				Start: niceAt, End: niceEnd,
				Style:      strike,
				Background: driver.TextBackground{Color: red},
			}},
		}
		img, l := render(t, at, driver.Size{Width: w, Height: 20})
		if len(l.under) != 0 || len(l.over) != 0 {
			t.Fatalf("fully truncated span produced under=%+v over=%+v, want none", l.under, l.over)
		}
		if _, r := inked(img, img.Rect); r != 0 {
			t.Errorf("fully truncated span painted %d red pixels, want 0", r)
		}
	})

	t.Run("head truncation skips omitted prefix and ellipsis", func(t *testing.T) {
		// Span completely inside omitted head must draw nothing.
		atDropped := &driver.AttributedText{
			Text: text, Style: base, MaxLines: 1, Ellipsize: driver.EllipsizeHead,
			Spans: []driver.TextSpan{{
				Start: 0, End: len("…Issue"),
				Style:      base,
				Background: driver.TextBackground{Color: red},
			}},
		}
		img, l := render(t, atDropped, driver.Size{Width: 140, Height: 20})
		if len(l.under) != 0 {
			t.Fatalf("omitted head span produced under=%+v, want none", l.under)
		}
		if _, r := inked(img, img.Rect); r != 0 {
			t.Errorf("omitted head span painted %d red pixels, want 0", r)
		}
		// Span straddling the head cutoff must paint only to the right of the ellipsis token.
		atStraddle := &driver.AttributedText{
			Text: text, Style: base, MaxLines: 1, Ellipsize: driver.EllipsizeHead,
			Spans: []driver.TextSpan{{
				Start: 0, End: niceEnd,
				Style:      base,
				Background: driver.TextBackground{Color: red},
			}},
		}
		_, ls := render(t, atStraddle, driver.Size{Width: 155, Height: 20})
		if len(ls.under) != 1 || ls.under[0].rect.Origin.X < 4 || ls.under[0].rect.Size.Width <= 0 {
			t.Fatalf("head-straddling span under=%+v, want one box starting after the ellipsis", ls.under)
		}
	})

	t.Run("middle truncation splits straddling span around ellipsis and drops omitted middle", func(t *testing.T) {
		atOmitted := &driver.AttributedText{
			Text: text, Style: base, MaxLines: 1, Ellipsize: driver.EllipsizeMiddle,
			Spans: []driver.TextSpan{{
				Start: niceAt, End: niceEnd,
				Style:      base,
				Background: driver.TextBackground{Color: red},
			}},
		}
		img, lo := render(t, atOmitted, driver.Size{Width: 155, Height: 20})
		if len(lo.under) != 0 {
			t.Fatalf("omitted middle span produced under=%+v, want none", lo.under)
		}
		if _, r := inked(img, img.Rect); r != 0 {
			t.Errorf("omitted middle span painted %d red pixels, want 0", r)
		}
		atAcross := &driver.AttributedText{
			Text: text, Style: base, MaxLines: 1, Ellipsize: driver.EllipsizeMiddle,
			Spans: []driver.TextSpan{{
				Start: len("…"), End: len(text),
				Style:      base,
				Background: driver.TextBackground{Color: red},
			}},
		}
		_, la := render(t, atAcross, driver.Size{Width: 155, Height: 20})
		if len(la.under) != 2 {
			t.Fatalf("span spanning middle ellipsis produced %d boxes %+v, want 2 (left and right of ellipsis)", len(la.under), la.under)
		}
		gap := la.under[1].rect.Origin.X - (la.under[0].rect.Origin.X + la.under[0].rect.Size.Width)
		if gap < 4 {
			t.Fatalf("middle ellipsis gap=%.2f between %+v and %+v, want unhighlighted ellipsis gap", gap, la.under[0].rect, la.under[1].rect)
		}
	})

	t.Run("clip mode clamps background to clip width", func(t *testing.T) {
		w := driver.Points(niceX0 + 8)
		at := &driver.AttributedText{
			Text: text, Style: base, MaxLines: 1, Ellipsize: driver.EllipsizeClip,
			Spans: []driver.TextSpan{{
				Start: niceAt, End: niceEnd,
				Style:      base,
				Background: driver.TextBackground{Color: red},
			}},
		}
		_, lc := render(t, at, driver.Size{Width: w, Height: 20})
		if len(lc.under) != 1 {
			t.Fatalf("clipped span produced %d boxes %+v, want 1", len(lc.under), lc.under)
		}
		if right := lc.under[0].rect.Origin.X + lc.under[0].rect.Size.Width; right > float64(w)+0.01 {
			t.Fatalf("clipped box right=%.2f exceeds clip width %v", right, w)
		}
	})

	t.Run("multiline truncated last line keeps non-zero base offset", func(t *testing.T) {
		twoLine := "First line\n" + text
		secondNice := strings.Index(twoLine, "nice")
		w := driver.Points(niceX0 + 20)
		at := &driver.AttributedText{
			Text: twoLine, Style: base, MaxLines: 2, Ellipsize: driver.EllipsizeTail,
			Spans: []driver.TextSpan{{
				Start: secondNice, End: secondNice + len("nice"),
				Style:      base,
				Background: driver.TextBackground{Color: red},
			}},
		}
		_, l2 := render(t, at, driver.Size{Width: w, Height: 40})
		if len(l2.under) != 1 || l2.under[0].rect.Origin.X < niceX0-1 {
			t.Fatalf("second-line straddling span produced under=%+v, want x>=%.2f", l2.under, niceX0-1)
		}
	})
}

func TestDrawDirectMatchesDrawTopDown(t *testing.T) {
	cases := []struct {
		name   string
		text   string
		align  driver.TextAlign
		viewW  float64
		viewH  float64
		layerH float64
		ox, oy float64
	}{
		{"left-exact", "Row 42", driver.TextAlignStart, 120, 20, 20, 0, 0},
		{"right-halfpoint", "+12.34%", driver.TextAlignEnd, 80, 15.5, 16, 0, 0},
		{"center-offset", "Streaming · tick 7", driver.TextAlignCenter, 220, 22.5, 26, -2, -1},
		{"cjk-singleline", "你好 · 世界", driver.TextAlignStart, 160, 20, 20, 0, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			at := &driver.AttributedText{
				Text: tc.text,
				Style: driver.TextStyle{
					Font:  driver.Font{Size: 13},
					Color: driver.RGB(0x111111),
					Align: tc.align,
				},
			}
			prep := TextEngine{}.Prepare(at)
			defer prep.Release()
			l := prep.Layout(driver.Size{Width: driver.Points(tc.viewW), Height: driver.Points(tc.viewH)}).(*Layout)
			defer l.Release()

			initCGBitmap()
			pw, ph := int(tc.viewW-tc.ox)+4, int(tc.layerH)
			box := Rect(0, 0, tc.viewW, tc.viewH)
			render := func(direct bool) []byte {
				img := image.NewRGBA(image.Rect(0, 0, pw, ph))
				ctx := cgBitmapCtxNew(unsafe.Pointer(&img.Pix[0]), uintptr(pw), uintptr(ph), 8, uintptr(img.Stride), cgDeviceRGBSpace, 1)
				if ctx == 0 {
					t.Fatal("CGBitmapContextCreate failed")
				}
				defer Release(ctx)
				if direct {
					if !l.DrawDirect(ctx, tc.layerH, tc.ox, tc.oy, box) {
						t.Fatalf("DrawDirect returned false: oneLine=%v frame=%x str=%x shown=%d trunc=%x", prep.(*prepared).oneLine, l.frame, l.str, l.shown, l.truncated)
					}
				} else {
					DrawTopDown(ctx, tc.layerH, true, func(baseUp bool) {
						if tc.ox != 0 || tc.oy != 0 {
							TranslateCTM(ctx, -tc.ox, -tc.oy)
						}
						l.Draw(ctx, tc.viewH, box, baseUp)
					})
				}
				return img.Pix
			}
			got := render(true)
			want := render(false)
			for i := range got {
				if got[i] != want[i] {
					t.Fatalf("pixel byte %d = %d, want %d", i, got[i], want[i])
				}
			}
		})
	}
}

func TestUTF16OffsetsValidAndInvalidUTF8(t *testing.T) {
	cases := []struct {
		name        string
		text        string
		wantLaid    string
		wantToUTF16 []int
		wantToUTF8  []int
		wantPads    []int
	}{
		{
			name:        "empty",
			text:        "",
			wantLaid:    "",
			wantToUTF16: []int{0},
			wantToUTF8:  []int{0},
		},
		{
			name:        "ascii",
			text:        "abc",
			wantLaid:    "abc",
			wantToUTF16: []int{0, 1, 2, 3},
			wantToUTF8:  []int{0, 1, 2, 3},
		},
		{
			name:        "cjk",
			text:        "测试",
			wantLaid:    "测试",
			wantToUTF16: []int{0, 0, 0, 1, 1, 1, 2},
			wantToUTF8:  []int{0, 3, 6},
		},
		{
			name:        "surrogate pair emoji",
			text:        "a😀b",
			wantLaid:    "a😀b",
			wantToUTF16: []int{0, 1, 1, 1, 1, 3, 4},
			wantToUTF8:  []int{0, 1, 1, 5, 6},
		},
		{
			name:        "valid replacement rune",
			text:        "\xef\xbf\xbd",
			wantLaid:    "\uFFFD",
			wantToUTF16: []int{0, 0, 0, 1},
			wantToUTF8:  []int{0, 3},
		},
		{
			name:        "empty line",
			text:        "a\n\nb",
			wantLaid:    "a\n\u200b\nb",
			wantToUTF16: []int{0, 1, 3, 4, 5},
			wantToUTF8:  []int{0, 1, 2, 2, 3, 4},
			wantPads:    []int{2},
		},
		{
			name:        "single trailing invalid byte",
			text:        "\xe4",
			wantLaid:    "\uFFFD",
			wantToUTF16: []int{0, 1},
			wantToUTF8:  []int{0, 1},
		},
		{
			name:        "two trailing invalid bytes",
			text:        "\xe4\xb8",
			wantLaid:    "\uFFFD\uFFFD",
			wantToUTF16: []int{0, 1, 2},
			wantToUTF8:  []int{0, 1, 2},
		},
		{
			name:        "truncated cjk",
			text:        "测试"[:4],
			wantLaid:    "测\uFFFD",
			wantToUTF16: []int{0, 0, 0, 1, 2},
			wantToUTF8:  []int{0, 3, 4},
		},
		{
			name:        "truncated 4-byte emoji",
			text:        "😀"[:3],
			wantLaid:    "\uFFFD\uFFFD\uFFFD",
			wantToUTF16: []int{0, 1, 2, 3},
			wantToUTF8:  []int{0, 1, 2, 3},
		},
		{
			name:        "lone continuation byte in middle",
			text:        "a\x80b",
			wantLaid:    "a\uFFFDb",
			wantToUTF16: []int{0, 1, 2, 3},
			wantToUTF8:  []int{0, 1, 2, 3},
		},
		{
			name:        "overlong encoding",
			text:        "\xc0\xaf",
			wantLaid:    "\uFFFD\uFFFD",
			wantToUTF16: []int{0, 1, 2},
			wantToUTF8:  []int{0, 1, 2},
		},
		{
			name:        "surrogate half in utf8",
			text:        "\xed\xa0\x80",
			wantLaid:    "\uFFFD\uFFFD\uFFFD",
			wantToUTF16: []int{0, 1, 2, 3},
			wantToUTF8:  []int{0, 1, 2, 3},
		},
		{
			name:        "empty line before trailing invalid byte",
			text:        "\n\n\xe4",
			wantLaid:    "\n\u200b\n\uFFFD",
			wantToUTF16: []int{0, 2, 3, 4},
			wantToUTF8:  []int{0, 1, 1, 2, 3},
			wantPads:    []int{1},
		},
		{
			name:        "invalid byte before empty line",
			text:        "\xe4\n\n",
			wantLaid:    "\uFFFD\n\u200b\n",
			wantToUTF16: []int{0, 1, 3, 4},
			wantToUTF8:  []int{0, 1, 2, 2, 3},
			wantPads:    []int{2},
		},
	}

	style := driver.TextStyle{Font: driver.Font{Size: 14}, Color: driver.RGB(0)}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			laid, toUTF16, toUTF8, pads := utf16Offsets(tc.text)
			if !utf8.ValidString(laid) {
				t.Fatalf("laid %q is not valid UTF-8", laid)
			}
			if laid != tc.wantLaid {
				t.Errorf("laid = %q, want %q", laid, tc.wantLaid)
			}
			if !slices.Equal(toUTF16, tc.wantToUTF16) {
				t.Errorf("toUTF16 = %v, want %v", toUTF16, tc.wantToUTF16)
			}
			if !slices.Equal(toUTF8, tc.wantToUTF8) {
				t.Errorf("toUTF8 = %v, want %v", toUTF8, tc.wantToUTF8)
			}
			if !slices.Equal(pads, tc.wantPads) {
				t.Errorf("pads = %v, want %v", pads, tc.wantPads)
			}
			wantUnits := len(utf16.Encode([]rune(laid)))
			if got := toUTF16[len(tc.text)]; got != wantUnits {
				t.Errorf("toUTF16[end] = %d, want %d UTF-16 units", got, wantUnits)
			}
			if len(toUTF8) != wantUnits+1 || toUTF8[wantUnits] != len(tc.text) {
				t.Errorf("toUTF8 = %v (len %d), want len %d ending at %d", toUTF8, len(toUTF8), wantUnits+1, len(tc.text))
			}

			// Verify Prepare/Measure/Layout succeeds end-to-end through CoreText.
			p := TextEngine{}.Prepare(&driver.AttributedText{Text: tc.text, Style: style})
			defer p.Release()
			sz := p.Measure(driver.Auto)
			l := p.Layout(sz).(*Layout)
			defer l.Release()
		})
	}
}
