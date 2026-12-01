package driver

import (
	"math"
	"slices"
	"testing"
)

// shapeCase is a shape op and the plain ops it stands for, as appendEllipseArc and appendRoundRect expand it.
type shapeCase struct {
	name     string
	op       DrawOp
	expanded func(has bool) []DrawOp
}

func shapeCases() []shapeCase {
	return []shapeCase{
		{"arc", DrawOp{Kind: DrawArc, X: 40, Y: 30, R: 25, A0: 0.3, A1: 4.1}, func(has bool) []DrawOp {
			return appendEllipseArc(nil, has, 40, 30, 25, 25, 0, 0.3, 4.1, false)
		}},
		{"arc ccw", DrawOp{Kind: DrawArc, X: 40, Y: 30, R: 25, A0: 0.3, A1: 4.1, CCW: true}, func(has bool) []DrawOp {
			return appendEllipseArc(nil, has, 40, 30, 25, 25, 0, 0.3, 4.1, true)
		}},
		{"full arc", DrawOp{Kind: DrawArc, X: 10, Y: 10, R: 8, A0: 0, A1: 2 * math.Pi}, func(has bool) []DrawOp {
			return appendEllipseArc(nil, has, 10, 10, 8, 8, 0, 0, 2*math.Pi, false)
		}},
		{"ellipse", DrawOp{Kind: DrawEllipse, X: 50, Y: 40, R: 30, RY: 12}, func(bool) []DrawOp {
			ops := []DrawOp{{Kind: DrawMoveTo, X: 80, Y: 40}}
			ops = append(ops, appendEllipseArc(nil, true, 50, 40, 30, 12, 0, 0, 2*math.Pi, false)[1:]...)
			return append(ops, DrawOp{Kind: DrawClosePath})
		}},
		{"negative arc", DrawOp{Kind: DrawArc, X: 10, Y: 10, R: -8, A1: 2 * math.Pi}, func(bool) []DrawOp { return nil }},
		{"negative ellipse x", DrawOp{Kind: DrawEllipse, X: 50, Y: 40, R: -30, RY: 12}, func(bool) []DrawOp { return nil }},
		{"negative ellipse y", DrawOp{Kind: DrawEllipse, X: 50, Y: 40, R: 30, RY: -12}, func(bool) []DrawOp { return nil }},
		{"round rect", DrawOp{Kind: DrawRoundRect, X: 5, Y: 6, W: 70, H: 40, R: 9}, func(bool) []DrawOp {
			return appendRoundRect(nil, 5, 6, 70, 40, [4]float32{9, 9, 9, 9})
		}},
		{"round rect clamped", DrawOp{Kind: DrawRoundRect, X: 80, Y: 50, W: -30, H: 20, R: 40}, func(bool) []DrawOp {
			return appendRoundRect(nil, 80, 50, -30, 20, [4]float32{40, 40, 40, 40})
		}},
	}
}

// TestTrackedShapesMatchTheirExpansion checks that tracking a shape op gives the same geometry as tracking the plain ops it expands to, with and without a current point and under a transform.
func TestTrackedShapesMatchTheirExpansion(t *testing.T) {
	for _, c := range shapeCases() {
		for _, lead := range []bool{false, true} {
			record := func(d *Drawing, shape []DrawOp) {
				d.Save().Translate(7, -3).Rotate(0.4).Scale(1.5, 0.75)
				d.BeginPath()
				if lead {
					d.MoveTo(-5, -5)
				}
				d.Ops = append(d.Ops, shape...)
				d.LineTo(90, 90)
			}
			got, want := &Drawing{}, &Drawing{}
			record(got, []DrawOp{c.op})
			record(want, c.expanded(lead))
			gt, wt := got.tracked(), want.tracked()
			if !slices.Equal(gt.segs, wt.segs) {
				t.Fatalf("%s (lead %v): segments\n got %v\nwant %v", c.name, lead, gt.segs, wt.segs)
			}
			if gt.cur != wt.cur || gt.start != wt.start || gt.has != wt.has || gt.st != wt.st {
				t.Fatalf("%s (lead %v): state differs: got cur %v start %v has %v, want cur %v start %v has %v", c.name, lead, gt.cur, gt.start, gt.has, wt.cur, wt.start, wt.has)
			}
			for y := float32(-20); y <= 120; y += 7 {
				for x := float32(-20); x <= 120; x += 7 {
					if got.IsPointInPath(x, y, NonZero) != want.IsPointInPath(x, y, NonZero) || got.IsPointInStroke(x, y) != want.IsPointInStroke(x, y) {
						t.Fatalf("%s (lead %v): hit test differs at (%v, %v)", c.name, lead, x, y)
					}
				}
			}
		}
	}
}

// TestPathShapeSegmentsMatchTheirExpansion checks the same for a path's segments and its segments under a drawing's transform.
func TestPathShapeSegmentsMatchTheirExpansion(t *testing.T) {
	for _, c := range shapeCases() {
		for _, lead := range []bool{false, true} {
			got, want := &Path{}, &Path{}
			if lead {
				got.MoveTo(-5, -5)
				want.MoveTo(-5, -5)
			}
			got.op(c.op)
			want.ops = append(want.ops, c.expanded(lead)...)
			if g, w := slices.Collect(got.Segments()), slices.Collect(want.Segments()); !slices.Equal(g, w) {
				t.Fatalf("%s (lead %v): path segments\n got %v\nwant %v", c.name, lead, g, w)
			}
			d := &Drawing{}
			d.Rotate(0.7).Scale(2, 1)
			if g, w := d.pathSegs(got), d.pathSegs(want); !slices.Equal(g, w) {
				t.Fatalf("%s (lead %v): transformed segments\n got %v\nwant %v", c.name, lead, g, w)
			}
		}
	}
}

func TestNegativeRadiiLeavePathsUnchanged(t *testing.T) {
	for _, name := range []string{"empty", "current", "aside"} {
		t.Run(name, func(t *testing.T) {
			d, p := &Drawing{}, &Path{}
			if name != "empty" {
				d.MoveTo(0, 0).LineTo(10, 0)
				p.MoveTo(0, 0).LineTo(10, 0)
			}
			if name == "aside" {
				d.FillRect(20, 20, 5, 5)
			}
			before := len(d.Ops)
			d.Ellipse(50, 40, -10, 8).Ellipse(50, 40, 10, -8).
				Arc(50, 40, -10, 0, math.Pi, false).
				EllipseArc(50, 40, -10, 8, 0, 0, math.Pi, false).
				EllipseArc(50, 40, 10, -8, 0, 0, math.Pi, false).
				ArcTo(50, 40, 60, 40, -10)
			if len(d.Ops) != before {
				t.Error("negative radii changed the drawing sent to players")
			}
			p.Ellipse(50, 40, -10, 8).Ellipse(50, 40, 10, -8).
				Arc(50, 40, -10, 0, math.Pi, false).
				EllipseArc(50, 40, -10, 8, 0, 0, math.Pi, false).
				EllipseArc(50, 40, 10, -8, 0, 0, math.Pi, false).
				ArcTo(50, 40, 60, 40, -10)
			p.LineTo(20, 0)
			var want float32
			if name != "empty" {
				want = 20
			}
			if got := p.Length(); got != want {
				t.Errorf("path length after LineTo = %v, want %v", got, want)
			}
			// Reusing the path in a drawing must not reintroduce a negative shape.
			before = len(d.Ops)
			d.StrokePath((&Path{}).AddPath(p))
			for _, op := range d.Ops[before:] {
				if op.Kind == DrawEllipse || op.Kind == DrawArc {
					t.Errorf("negative-radius shape was sent to players via StrokePath: %v", op.Kind)
				}
			}
			d.LineTo(20, 0)
			if d.IsPointInStroke(15, 0) != (name != "empty") {
				t.Error("LineTo did not continue the unchanged current path")
			}
		})
	}
}

func TestNegativeRadiiSkipChainedBind(t *testing.T) {
	for _, c := range []struct {
		name string
		skip func(*Drawing)
	}{
		{"arc", func(d *Drawing) { d.Arc(20, 30, -1, 0, math.Pi, false) }},
		{"ellipse rx", func(d *Drawing) { d.Ellipse(20, 30, -1, 5) }},
		{"ellipse ry", func(d *Drawing) { d.Ellipse(20, 30, 5, -1) }},
		{"arcTo", func(d *Drawing) { d.ArcTo(20, 30, 40, 30, -1) }},
		{"ellipseArc", func(d *Drawing) { d.EllipseArc(20, 30, -1, 5, 0, 0, math.Pi, false) }},
	} {
		t.Run(c.name, func(t *testing.T) {
			d := (&Drawing{}).Rect(0, 0, 10, 10)
			c.skip(d)
			d.Bind(ArgX, testNode(1)).Bind(ArgR, testNode(2))
			if len(d.Ops) != 1 {
				t.Fatalf("ops = %d, want 1", len(d.Ops))
			}
			if len(d.Slots) != 0 {
				t.Fatalf("slots = %+v, want none bound to preceding Rect", d.Slots)
			}
			// A subsequent valid op binds normally.
			d.Arc(20, 30, 5, 0, math.Pi, false).Bind(ArgR, testNode(3))
			if len(d.Slots) != 1 || d.Slots[0].Op != 1 || d.Slots[0].Arg != ArgR || d.Slots[0].Node != 3 {
				t.Fatalf("slots after valid arc = %+v, want Op 1 ArgR Node 3", d.Slots)
			}
		})
	}
}

func TestZeroRadiiKeepDegenerateGeometry(t *testing.T) {
	for _, c := range []struct {
		name         string
		rx, ry       float32
		testX, testY float32
	}{
		{"horizontal ellipse", 10, 0, 25, 30},
		{"vertical ellipse", 0, 10, 20, 35},
	} {
		t.Run(c.name, func(t *testing.T) {
			d := (&Drawing{}).Ellipse(20, 30, c.rx, c.ry)
			if !d.IsPointInStroke(c.testX, c.testY) {
				t.Error("degenerate ellipse lost its line")
			}
			p := (&Path{}).Ellipse(20, 30, c.rx, c.ry)
			if got := p.Length(); !within(got, 40, 1e-3) {
				t.Errorf("degenerate ellipse length = %v, want 40", got)
			}
		})
	}
	// A zero-size ellipse begins a subpath at the center. A zero-radius
	// arc instead connects the existing subpath to the center.
	for _, c := range []struct {
		name string
		draw func(*Drawing)
		path func(*Path)
		want float32
	}{
		{"point ellipse", func(d *Drawing) { d.Ellipse(10, 0, 0, 0) }, func(p *Path) { p.Ellipse(10, 0, 0, 0) }, 10},
		{"zero arc", func(d *Drawing) { d.Arc(10, 0, 0, 0, math.Pi, false) }, func(p *Path) { p.Arc(10, 0, 0, 0, math.Pi, false) }, 20},
		{"zero ellipse arc", func(d *Drawing) { d.EllipseArc(10, 0, 0, 0, 0, 0, math.Pi, false) }, func(p *Path) { p.EllipseArc(10, 0, 0, 0, 0, 0, math.Pi, false) }, 20},
		{"zero arc to", func(d *Drawing) { d.ArcTo(10, 0, 10, 10, 0) }, func(p *Path) { p.ArcTo(10, 0, 10, 10, 0) }, 20},
	} {
		t.Run(c.name, func(t *testing.T) {
			d := (&Drawing{}).MoveTo(0, 0)
			c.draw(d)
			d.LineTo(10, 10)
			if !d.IsPointInStroke(10, 5) || d.IsPointInStroke(5, 0) != (c.want == 20) {
				t.Error("wrong connection from the degenerate shape")
			}
			p := (&Path{}).MoveTo(0, 0)
			c.path(p)
			p.LineTo(10, 10)
			if got := p.Length(); got != c.want {
				t.Errorf("length = %v, want %v", got, c.want)
			}
		})
	}
}

// drawShapeFrame records a frame of 1,002 arcs, ellipses and round rects, each in a path of its own, and tracks it.
func drawShapeFrame(d *Drawing, frame int) {
	d.Reset()
	shift := float32(frame % 32)
	for i := range 334 {
		x, y := float32(i%20)*24+shift, float32(i/20)*24
		d.BeginPath().Arc(x, y, 10, 0, 5, false).Fill()
		d.BeginPath().Ellipse(x, y, 10, 6).Fill()
		d.BeginPath().RoundRect(x, y, 20, 14, 4).Stroke()
	}
	d.tracked()
}

func TestTrackedShapesZeroAllocInReusedDrawing(t *testing.T) {
	d := NewDrawing(nil)
	drawShapeFrame(d, 0)
	frame := 1
	allocs := testing.AllocsPerRun(20, func() {
		drawShapeFrame(d, frame)
		frame++
	})
	if allocs != 0 {
		t.Fatalf("tracking a reused Drawing's shapes allocated %.2f times per frame, want 0", allocs)
	}
}

func BenchmarkTrackedShapesReused(b *testing.B) {
	d := NewDrawing(nil)
	drawShapeFrame(d, 0)
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		drawShapeFrame(d, i+1)
	}
}
