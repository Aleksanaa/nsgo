package core

import "testing"

func TestListMaxCellsBoundsSparePool(t *testing.T) {
	var ref Ref
	s := NewRoot(RootOptions{})
	tr := NewTree(s, nil)
	tr.Mount(func(cx *Scope) Node {
		return List{
			Count:         func() int { return 120 },
			EstimatedSize: 60,
			MaxCells:      4,
			Ref:           &ref,
			Row: func(cx *Scope, row ListRow) Node {
				return View{Style: Style{Height: Pt(60)}}
			},
		}
	})
	tr.Resize(Size{Width: 400, Height: 600}, Geometry{})
	tr.Commit()
	ref.ScrollToEnd(false)
	tr.Commit()
	ref.ScrollTo(Point{Y: 0}, false)
	tr.Commit()
	if got := len(ref.n.list.free); got > 4 {
		t.Fatalf("len(free) = %d, want <= 4", got)
	}
}
