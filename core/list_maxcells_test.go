package core

import "testing"

func TestListMaxCellsBoundsSparePool(t *testing.T) {
	var ref Ref
	disposed := 0
	s := NewRoot(RootOptions{})
	tr := NewTree(s, nil)
	tr.Mount(func(cx *Scope) Node {
		return List{
			Count:         func() int { return 120 },
			EstimatedSize: 60,
			MaxCells:      4,
			Ref:           &ref,
			Row: func(cx *Scope, row ListRow) Node {
				cx.Cleanup(func() { disposed++ })
				return View{Style: Style{Height: Pt(60)}}
			},
		}
	})
	tr.Resize(Size{Width: 400, Height: 600}, Geometry{})
	tr.Commit()
	ln := ref.n.list
	before := len(ln.cells.children)
	// A shorter viewport leaves more cells spare than MaxCells keeps.
	tr.Resize(Size{Width: 400, Height: 120}, Geometry{})
	tr.Commit()
	if got := len(ln.free); got != 4 {
		t.Fatalf("len(free) = %d, want 4", got)
	}
	if want := before - len(ln.byIndex) - 4; disposed != want || disposed == 0 {
		t.Fatalf("disposed %d rows, want %d", disposed, want)
	}
	if got, want := len(ln.cells.children), len(ln.byIndex)+4; got != want {
		t.Fatalf("%d cells, want %d", got, want)
	}
	for _, c := range ln.cells.children {
		if c.deleted {
			t.Fatal("a disposed cell stays among the cells")
		}
	}
	// The list builds cells again as the viewport grows.
	tr.Resize(Size{Width: 400, Height: 1200}, Geometry{})
	for range 3 {
		tr.Commit()
	}
	if got := len(ln.byIndex); got <= before {
		t.Fatalf("%d rows bound after growing, want more than %d", got, before)
	}
}
