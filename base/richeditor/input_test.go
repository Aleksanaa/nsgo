package richeditor

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestWordDragKeepsTheInitialWord(t *testing.T) {
	s, err := NewSession(SessionConfig{Extensions: StarterKit(StarterOptions{}), Markdown: "foo:bar baz\n"})
	if err != nil {
		t.Fatal(err)
	}
	var ref Ref
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return View{Editor: s, Ref: &ref, Style: core.Style{Width: core.Pt(500), Height: core.Pt(300)}}
	}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
	app.Settle()
	point := func(pos int, dx float64) core.Point {
		t.Helper()
		c, ok := s.CoordsAtPos(pos)
		if !ok {
			t.Fatalf("no coords at %d", pos)
		}
		return core.Point{X: core.Points(c.X + dx), Y: core.Points(c.Y + c.Height/2)}
	}
	checkSelection := func(want string) {
		t.Helper()
		st := s.State()
		if got := st.Doc.TextBetween(st.Selection.From(), st.Selection.To(), "\n", ""); got != want {
			t.Fatalf("selected %q, want %q", got, want)
		}
	}
	bar, colon := point(7, 1), point(5, -1)
	ref.v.pressDown(bar, 2, core.Modifiers{})
	checkSelection("bar")
	ref.v.extendTo(colon)
	checkSelection(":bar")
	ref.v.extendTo(bar)
	checkSelection("bar")
}
