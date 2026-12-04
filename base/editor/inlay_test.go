package editor

import (
	"math"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func at0(line, col int) Range { return rng(line, col, col) }

// inlayEditor is an editor of text whose decorations a signal holds.
func inlayEditor(t *testing.T, text string, wrap bool, width core.Points, decos []Decoration) (*nsgotest.App, *Ref, func([]Decoration), *string) {
	t.Helper()
	var ref Ref
	var set func([]Decoration)
	value := text
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		list := core.NewSignalFunc(cx, decos, func(a, b []Decoration) bool { return false })
		set = list.Set
		return Editor{
			Ref: &ref, TestID: "editor", Label: "Code", DefaultValue: text, SoftWrap: wrap, NoFolding: true, NoLineNumbers: true,
			Style:       core.Style{Width: core.Pt(width), Height: core.Pt(200)},
			Decorations: list.Get,
			OnChange:    func(s string) { value = s },
		}
	}, nsgotest.Size(600, 400))
	app.Settle()
	return app, &ref, set, &value
}

// charBox is the box of the character at col of line.
func charBox(t *testing.T, ref *Ref, line, col int) core.Bounds {
	t.Helper()
	b := ref.RangeBounds(rng(line, col, col+1))
	if len(b) != 1 {
		t.Fatalf("%d boxes for the character at %d:%d", len(b), line, col)
	}
	return b[0].Bounds
}

func caretX(t *testing.T, ref *Ref) core.Points {
	t.Helper()
	b, ok := ref.CaretBounds()
	if !ok {
		t.Fatal("no caret box")
	}
	return b.Bounds.Origin.X
}

func near(a, b core.Points) bool { return math.Abs(float64(a-b)) < 0.5 }

func TestInlayTakesItsWidthAndKeepsTheText(t *testing.T) {
	text := "x := foo(1)\n"
	app, ref, _, value := inlayEditor(t, text, false, 400, []Decoration{
		{Range: at0(0, 1), Inlay: ": int"},
		{Range: at0(0, 9), Inlay: "a:", InlaySide: InlayBefore},
	})
	e := ref.e
	in := e.inlaysIn(0)
	if len(in) != 2 || in[0].at != 1 || in[0].before || in[1].at != 9 || !in[1].before {
		t.Fatalf("inlays %+v", in)
	}
	cw := charBox(t, ref, 0, 0).Size.Width
	typeCols, nameCols := in[0].cols, in[1].cols
	if float32(typeCols)*float32(cw) < e.cx.MeasureText(": int", e.font).Width {
		t.Fatalf("the type takes %d columns of %v, narrower than its text", typeCols, cw)
	}

	// The text after each inlay moves right by its columns.
	x0 := charBox(t, ref, 0, 0).Origin.X
	if x := charBox(t, ref, 0, 1).Origin.X; !near(x, x0+core.Points(1+typeCols)*cw) {
		t.Fatalf("the space after x at %v, want %v", x, x0+core.Points(1+typeCols)*cw)
	}
	if x := charBox(t, ref, 0, 9).Origin.X; !near(x, x0+core.Points(9+typeCols+nameCols)*cw) {
		t.Fatalf("the argument at %v, want %v", x, x0+core.Points(9+typeCols+nameCols)*cw)
	}
	// The views show the texts in the columns, and the row keeps them as
	// spaces, so copying sees only the text.
	hint := app.Find("text:: int")
	if b := hint.Bounds(); b.Origin.X < x0+cw-0.5 || b.Origin.X+b.Size.Width > x0+core.Points(1+typeCols)*cw+0.5 {
		t.Fatalf("the type's view at %v, want within its columns", b)
	}
	app.Find("text:a:")
	app.Find("text:x" + strings.Repeat(" ", typeCols) + " := foo(" + strings.Repeat(" ", nameCols) + "1)")
	ref.Run(SelectAll)
	if got := ref.SelectedText(); got != text {
		t.Fatalf("copied %q", got)
	}
	if *value != text || ref.Value() != text {
		t.Fatalf("the text became %q", ref.Value())
	}

	// A caret at an inlay's place stands on its side: before a type, after
	// a parameter's name.
	ref.Focus()
	ref.SetSelections([]Selection{{Anchor: Position{0, 1}, Head: Position{0, 1}}})
	app.Settle()
	if x := caretX(t, ref); !near(x, x0+cw) {
		t.Fatalf("caret after x at %v, want %v, before the type", x, x0+cw)
	}
	ref.Run(MoveRight)
	app.Settle()
	if got := ref.Selections()[0].Head; got != (Position{0, 2}) {
		t.Fatalf("one step right went to %+v, want over the type to 0:2", got)
	}
	ref.SetSelections([]Selection{{Anchor: Position{0, 9}, Head: Position{0, 9}}})
	app.Settle()
	if x := caretX(t, ref); !near(x, x0+core.Points(9+typeCols+nameCols)*cw) {
		t.Fatalf("caret before the argument at %v, want after the name", x)
	}

	// A press on an inlay places the caret at its place, and reports no
	// character.
	var pressed []Position
	e.p.OnTextPress = func(ev TextPressEvent) { pressed = append(pressed, ev.Position) }
	hb := hint.Bounds()
	app.PressAt("id:editor", driver.Point{X: driver.Points(hb.Origin.X + hb.Size.Width*0.7), Y: driver.Points(hb.Origin.Y + hb.Size.Height/2)})
	if got := ref.Selections(); len(got) != 1 || got[0].Head != (Position{0, 1}) {
		t.Fatalf("the press on the type left %+v, want the caret at 0:1", got)
	}
	if len(pressed) != 0 {
		t.Fatalf("the press on the type reported characters %+v", pressed)
	}

	// The selection passes behind the inlays in one box per row.
	if boxes := ref.RangeBounds(rng(0, 0, 11)); len(boxes) != 1 || !near(boxes[0].Bounds.Size.Width, core.Points(11+typeCols+nameCols)*cw) {
		t.Fatalf("selection boxes %+v", boxes)
	}
}

func TestInlaysFollowTheirPlacesThroughEdits(t *testing.T) {
	app, ref, _, value := inlayEditor(t, "x := foo(1)\n", false, 400, []Decoration{
		{Range: at0(0, 1), Inlay: ": int"},
		{Range: at0(0, 9), Inlay: "a:", InlaySide: InlayBefore},
	})
	e := ref.e
	ref.Focus()
	// Typed at a type's place, text goes before it.
	ref.SetSelections([]Selection{{Anchor: Position{0, 1}, Head: Position{0, 1}}})
	app.Type("label:Code", "y")
	app.Settle()
	// Typed at a name's place, text goes after it.
	ref.SetSelections([]Selection{{Anchor: Position{0, 10}, Head: Position{0, 10}}})
	app.Type("label:Code", "2")
	app.Settle()
	if *value != "xy := foo(21)\n" {
		t.Fatalf("typed %q", *value)
	}
	in := e.inlaysIn(0)
	if len(in) != 2 || in[0].at != 2 || in[1].at != 10 {
		t.Fatalf("inlays at %+v, want 2 and 10", in)
	}
	app.Find("text:xy" + strings.Repeat(" ", in[0].cols) + " := foo(" + strings.Repeat(" ", in[1].cols) + "21)")

	// Undo takes the text back and the places with it.
	app.Key("ctrl+z")
	app.Key("ctrl+z")
	app.Settle()
	if in := e.inlaysIn(0); *value != "x := foo(1)\n" || len(in) != 2 || in[0].at != 1 || in[1].at != 9 {
		t.Fatalf("undone to %q with inlays %+v", *value, in)
	}

	// Deleting the text around a place drops its inlay; deleting next to
	// it keeps it.
	ref.SetSelections([]Selection{{Anchor: Position{0, 8}, Head: Position{0, 11}}})
	app.Key("backspace")
	app.Settle()
	if in := e.inlaysIn(0); *value != "x := foo\n" || len(in) != 1 || in[0].at != 1 {
		t.Fatalf("after deleting (1) %q has inlays %+v, want only the type's", *value, in)
	}
	ref.SetSelections([]Selection{{Anchor: Position{0, 0}, Head: Position{0, 1}}})
	app.Key("backspace")
	app.Settle()
	if in := e.inlaysIn(0); len(in) != 1 || in[0].at != 0 {
		t.Fatalf("after deleting x the inlays are %+v, want the type at 0", in)
	}
	if n := len(app.Query("text:a:")); n != 0 {
		t.Fatalf("the dropped name still shows")
	}
}

func TestInlaysAtOnePlaceShowInOrder(t *testing.T) {
	app, ref, _, _ := inlayEditor(t, "ab\n", false, 400, []Decoration{
		{Range: at0(0, 1), Inlay: "A1"},
		{Range: at0(0, 1), Inlay: "B1", InlaySide: InlayBefore},
		{Range: at0(0, 1), Inlay: "A2"},
		{Range: at0(0, 1), Inlay: "B2", InlaySide: InlayBefore},
	})
	var xs []core.Points
	for _, s := range []string{"B1", "B2", "A1", "A2"} {
		xs = append(xs, app.Find("text:"+s).Bounds().Origin.X)
	}
	for i := 1; i < len(xs); i++ {
		if xs[i] <= xs[i-1] {
			t.Fatalf("inlays at %v, want B1, B2, A1, A2 left to right", xs)
		}
	}
	ref.Focus()
	ref.SetSelections([]Selection{{Anchor: Position{0, 1}, Head: Position{0, 1}}})
	app.Settle()
	b2 := app.Find("text:B2").Bounds()
	a1 := app.Find("text:A1").Bounds()
	if b, _ := ref.CaretBounds(); b.PageBounds.Origin.X < b2.Origin.X+b2.Size.Width || b.PageBounds.Origin.X > a1.Origin.X {
		t.Fatalf("caret at %v, want between B2 (%v) and A1 (%v)", b.PageBounds.Origin.X, b2, a1)
	}
}

func TestSoftWrapAndScrollingTakeInlays(t *testing.T) {
	line := strings.Repeat("a", 30)
	app, ref, set, _ := inlayEditor(t, line+"\n", true, 300, nil)
	e := ref.e
	if n := e.st.disp.count(); n != 2 {
		t.Fatalf("%d rows without inlays, want the line and the empty one", n)
	}
	wrap := e.st.wrap
	if wrap <= 30 {
		t.Fatalf("wrap at %d columns, want the line to fit", wrap)
	}
	// A wide inlay in the middle pushes the line's end onto a second row.
	set([]Decoration{{Range: at0(0, 15), Inlay: strings.Repeat("m", wrap-20)}})
	app.Settle()
	if n := e.st.disp.count(); n != 3 {
		t.Fatalf("%d rows with the inlay, want the line wrapped in two", n)
	}
	first, last := charBox(t, ref, 0, 0), charBox(t, ref, 0, 29)
	if last.Origin.Y <= first.Origin.Y {
		t.Fatalf("the line's end at %v, want on the row below %v", last, first)
	}

	// Without soft wrap the widest line, and so the scroll width, takes it.
	app2, ref2, _, _ := inlayEditor(t, line+"\n", false, 300, []Decoration{{Range: at0(0, 15), Inlay: strings.Repeat("m", 40)}})
	_ = app2
	e2 := ref2.e
	if want := 30 + e2.inlaySum(0); e2.widest != want || e2.inlaySum(0) < 40 {
		t.Fatalf("widest %d columns, want %d with the inlay", e2.widest, want)
	}
}

func TestFoldsHideTheInlaysOfHiddenLines(t *testing.T) {
	var ref Ref
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return Editor{
			Ref: &ref, TestID: "editor", Label: "Code", Language: "go", DefaultValue: "func f() {\n\tx := 1\n}\n",
			Style: core.Style{Width: core.Pt(400), Height: core.Pt(200)},
			Decorations: func() []Decoration {
				return []Decoration{{Range: at0(0, 6), Inlay: "first"}, {Range: at0(1, 2), Inlay: "inner"}}
			},
		}
	}, nsgotest.Size(600, 400))
	app.Settle()
	app.Find("text:first")
	app.Find("text:inner")
	ref.Fold(0)
	app.Settle()
	app.Find("text:first")
	if n := len(app.Query("text:inner")); n != 0 {
		t.Fatalf("the folded line's inlay still shows")
	}
}

func TestInlaysInsideHiddenRangesDoNotShow(t *testing.T) {
	_, ref, _, _ := inlayEditor(t, "a **b** c\n", false, 400, []Decoration{
		{Range: rng(0, 2, 4), Hidden: true},
		{Range: at0(0, 3), Inlay: "inside"},
		{Range: at0(0, 2), Inlay: "edge"},
	})
	in := ref.e.inlaysIn(0)
	if len(in) != 1 || in[0].deco.Inlay != "edge" {
		t.Fatalf("inlays %+v, want the one at the hidden range's edge", in)
	}
}

func TestWrapLineGivesInlaysTheirColumns(t *testing.T) {
	inlays := []inlay{{at: 4, cols: 3}}
	got := wrapLine("aaaa bbbb", 10, 4, inlays)
	want := [][2]int{{0, 5}, {5, 9}}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("rows %v, want %v", got, want)
	}
	// Inlays at the end that overflow take a row of their own.
	got = wrapLine("aaaa", 6, 4, []inlay{{at: 4, cols: 3}})
	if len(got) != 2 || got[1] != [2]int{4, 4} {
		t.Fatalf("rows %v, want the end's inlays on a row of their own", got)
	}
}

func TestInlayTakesTheWidthItsClassesGiveIt(t *testing.T) {
	app, ref, set, _ := inlayEditor(t, "ab\n", false, 400, []Decoration{{Range: at0(0, 1), Inlay: "x"}})
	plain := ref.e.inlaysIn(0)[0].cols
	set([]Decoration{{Range: at0(0, 1), Inlay: "x", Class: "px-8"}})
	app.Settle()
	cw := charBox(t, ref, 0, 0).Size.Width
	in := ref.e.inlaysIn(0)
	if len(in) != 1 || float32(in[0].cols)*float32(cw) < 64 || in[0].cols <= plain {
		t.Fatalf("the padded inlay takes %+v columns of %v, want 64 points or more", in, cw)
	}
	b := app.Find("text:x").Bounds()
	if after := charBox(t, ref, 0, 1).Origin.X; after < b.Origin.X+b.Size.Width-0.5 {
		t.Fatalf("the b at %v starts inside the inlay %v", after, b)
	}
}
