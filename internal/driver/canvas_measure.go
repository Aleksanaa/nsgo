package driver

import (
	"iter"
	"math"
)

// PathSegmentKind is what a PathSegment draws.
type PathSegmentKind uint8

const (
	// PathMoveTo starts a subpath at (X, Y).
	PathMoveTo PathSegmentKind = iota
	// PathLineTo draws a line to (X, Y).
	PathLineTo
	// PathQuadTo draws a quadratic curve through control point (X1, Y1)
	// to (X, Y).
	PathQuadTo
	// PathCubicTo draws a cubic curve through control points (X1, Y1)
	// and (X2, Y2) to (X, Y).
	PathCubicTo
	// PathClose closes the subpath with a line back to its start, (X, Y).
	PathClose
)

// PathSegment is a piece of a path in the path's own coordinates, as
// Path.Segments reads it.
type PathSegment struct {
	Kind           PathSegmentKind
	X1, Y1, X2, Y2 float32
	X, Y           float32
}

// Segments returns p's segments as players draw them: moves, lines,
// quadratic and cubic curves and closes, with arcs, ellipses and
// rectangles turned into lines and cubic curves. Each subpath begins
// with a move, made explicit where p draws on after a close or without
// one, and a close holds the start it returns to. A path made of the
// segments draws the same as p.
func (p *Path) Segments() iter.Seq[PathSegment] {
	segs := p.measured().segs
	return func(yield func(PathSegment) bool) {
		for _, s := range segs {
			if !yield(s) {
				return
			}
		}
	}
}

// Length returns the length of p's subpaths, their closing lines
// included.
func (p *Path) Length() float32 { return float32(p.measured().total) }

// PointAt returns the point length along p, clamped to its ends. A path
// that draws nothing has its first move as its point, or the origin.
func (p *Path) PointAt(length float32) (x, y float32) {
	m := p.measured()
	pc, t, ok := m.at(float64(length))
	if !ok {
		return float32(m.origin.x), float32(m.origin.y)
	}
	q := pc.point(t)
	return float32(q.x), float32(q.y)
}

// TangentAt returns the unit direction p runs in length along it,
// clamped to its ends, or (0, 0) where p draws nothing.
func (p *Path) TangentAt(length float32) (dx, dy float32) {
	pc, t, ok := p.measured().at(float64(length))
	if !ok {
		return 0, 0
	}
	d := pc.tangent(t)
	return float32(d.x), float32(d.y)
}

// Trim returns the part of p between lengths from and to along it,
// clamped to its ends, as a dash from from to to strokes it. Each
// subpath keeps its part from a move of its own, curves are split
// exactly, and a subpath kept whole keeps its close. When from is past
// to, the part wraps: it runs from from to p's end and on from p's start
// to to, as one stroke where p is a single closed subpath.
func (p *Path) Trim(from, to float32) *Path {
	m := p.measured()
	out := &Path{}
	a := min(max(float64(from), 0), m.total)
	b := min(max(float64(to), 0), m.total)
	if math.IsNaN(a) || math.IsNaN(b) {
		return out
	}
	if a <= b {
		m.trim(out, a, b, false)
		return out
	}
	// The subpaths that draw, those of no more than a move left out.
	first, last := -1, -1
	for i, s := range m.subs {
		if s.piece1 > s.piece0 {
			if first < 0 {
				first = i
			}
			last = i
		}
	}
	joined := first >= 0 && first == last && m.subs[first].closed
	m.trim(out, a, m.total, false)
	m.trim(out, 0, b, joined && a < m.total)
	return out
}

// pathMeasure is a path's segments and the pieces they draw, measured.
type pathMeasure struct {
	n      int // the ops measured
	segs   []PathSegment
	pieces []measurePiece
	subs   []measureSub
	total  float64
	origin cpoint // the first move
}

// measurePiece is a line or a curve of degree deg through p[:deg+1],
// start along the path.
type measurePiece struct {
	deg        int
	p          [4]cpoint
	start, len float64
}

// measureSub is a subpath: segs[seg0:seg1] and pieces[piece0:piece1],
// from start to end along the path.
type measureSub struct {
	seg0, seg1     int
	piece0, piece1 int
	start, end     float64
	closed         bool
}

// measured returns p's measure, made again when p has grown.
func (p *Path) measured() *pathMeasure {
	if p == nil {
		return &pathMeasure{}
	}
	if p.measure == nil || p.measure.n != len(p.ops) {
		p.measure = measurePath(p.ops)
	}
	return p.measure
}

func measurePath(ops []DrawOp) *pathMeasure {
	m := &pathMeasure{n: len(ops)}
	var w segWriter
	for i := range ops {
		w.add(&ops[i])
	}
	m.segs = w.segs
	var cur, start cpoint
	sub := -1
	endSub := func() {
		if sub >= 0 {
			s := &m.subs[sub]
			s.end, s.piece1 = m.total, len(m.pieces)
		}
	}
	addPiece := func(deg int, pts ...cpoint) {
		pc := measurePiece{deg: deg, start: m.total}
		pc.p[0] = cur
		copy(pc.p[1:], pts)
		pc.len = pc.length(0, 1)
		m.pieces = append(m.pieces, pc)
		m.total += pc.len
		cur = pts[len(pts)-1]
	}
	for i, s := range m.segs {
		pt := cpoint{float64(s.X), float64(s.Y)}
		switch s.Kind {
		case PathMoveTo:
			endSub()
			if sub < 0 {
				m.origin = pt
			}
			m.subs = append(m.subs, measureSub{seg0: i, piece0: len(m.pieces), start: m.total})
			sub = len(m.subs) - 1
			cur, start = pt, pt
		case PathLineTo:
			addPiece(1, pt)
		case PathQuadTo:
			addPiece(2, cpoint{float64(s.X1), float64(s.Y1)}, pt)
		case PathCubicTo:
			addPiece(3, cpoint{float64(s.X1), float64(s.Y1)}, cpoint{float64(s.X2), float64(s.Y2)}, pt)
		case PathClose:
			addPiece(1, start)
			m.subs[sub].closed = true
		}
		if sub >= 0 {
			m.subs[sub].seg1 = i + 1
		}
	}
	endSub()
	return m
}

// at returns the piece and its parameter length l along the path,
// clamped to its ends, preferring pieces that have a length.
func (m *pathMeasure) at(l float64) (*measurePiece, float64, bool) {
	if len(m.pieces) == 0 || math.IsNaN(l) {
		return nil, 0, false
	}
	l = min(max(l, 0), m.total)
	var last *measurePiece
	for i := range m.pieces {
		pc := &m.pieces[i]
		if pc.len <= 0 {
			continue
		}
		last = pc
		if l <= pc.start+pc.len {
			return pc, pc.paramAt(l - pc.start), true
		}
	}
	if last != nil {
		return last, 1, true
	}
	return &m.pieces[0], 0, true
}

// trim adds to out the part of the path from a to b, the first part
// continuing out's last subpath when join is set.
func (m *pathMeasure) trim(out *Path, a, b float64, join bool) {
	for _, s := range m.subs {
		if s.piece1 == s.piece0 {
			continue
		}
		if !join && s.start >= a && s.end <= b {
			for _, seg := range m.segs[s.seg0:s.seg1] {
				out.segment(seg)
			}
			join = false
			continue
		}
		lo, hi := max(a, s.start), min(b, s.end)
		if hi <= lo {
			continue
		}
		moved := false
		for i := s.piece0; i < s.piece1; i++ {
			pc := &m.pieces[i]
			pa, pb := max(lo, pc.start), min(hi, pc.start+pc.len)
			if pb <= pa {
				continue
			}
			part := pc.split(pc.paramAt(pa-pc.start), pc.paramAt(pb-pc.start))
			if !moved && !join {
				out.MoveTo(float32(part.p[0].x), float32(part.p[0].y))
			}
			moved = true
			out.piece(&part)
		}
		join = false
	}
}

// segment adds s to p.
func (p *Path) segment(s PathSegment) {
	switch s.Kind {
	case PathMoveTo:
		p.MoveTo(s.X, s.Y)
	case PathLineTo:
		p.LineTo(s.X, s.Y)
	case PathQuadTo:
		p.QuadTo(s.X1, s.Y1, s.X, s.Y)
	case PathCubicTo:
		p.CubicTo(s.X1, s.Y1, s.X2, s.Y2, s.X, s.Y)
	case PathClose:
		p.ClosePath()
	}
}

// piece adds pc, from the current point, to p.
func (p *Path) piece(pc *measurePiece) {
	f := func(i int) (float32, float32) { return float32(pc.p[i].x), float32(pc.p[i].y) }
	switch pc.deg {
	case 1:
		p.LineTo(f(1))
	case 2:
		x1, y1 := f(1)
		x, y := f(2)
		p.QuadTo(x1, y1, x, y)
	case 3:
		x1, y1 := f(1)
		x2, y2 := f(2)
		x, y := f(3)
		p.CubicTo(x1, y1, x2, y2, x, y)
	}
}

func (pc *measurePiece) point(t float64) cpoint {
	var q [4]cpoint
	copy(q[:], pc.p[:pc.deg+1])
	for n := pc.deg; n > 0; n-- {
		for i := range n {
			q[i] = cpoint{q[i].x + (q[i+1].x-q[i].x)*t, q[i].y + (q[i+1].y-q[i].y)*t}
		}
	}
	return q[0]
}

// derivative returns the curve's derivative at t.
func (pc *measurePiece) derivative(t float64) cpoint {
	n := pc.deg
	var q [3]cpoint
	for i := range n {
		q[i] = cpoint{float64(n) * (pc.p[i+1].x - pc.p[i].x), float64(n) * (pc.p[i+1].y - pc.p[i].y)}
	}
	for k := n - 1; k > 0; k-- {
		for i := range k {
			q[i] = cpoint{q[i].x + (q[i+1].x-q[i].x)*t, q[i].y + (q[i+1].y-q[i].y)*t}
		}
	}
	return q[0]
}

func (pc *measurePiece) speed(t float64) float64 {
	d := pc.derivative(t)
	return math.Hypot(d.x, d.y)
}

// tangent returns the unit direction at t; where the derivative
// vanishes, as at a control point on an end, it looks a little along.
func (pc *measurePiece) tangent(t float64) cpoint {
	for _, dt := range [...]float64{0, 1e-6, 1e-3} {
		u := t
		if t > 0.5 {
			u -= dt
		} else {
			u += dt
		}
		d := pc.derivative(u)
		if l := math.Hypot(d.x, d.y); l > 1e-12 {
			return cpoint{d.x / l, d.y / l}
		}
	}
	d := cpoint{pc.p[pc.deg].x - pc.p[0].x, pc.p[pc.deg].y - pc.p[0].y}
	if l := math.Hypot(d.x, d.y); l > 0 {
		return cpoint{d.x / l, d.y / l}
	}
	return cpoint{}
}

// gauss are the nodes and weights of 8-point Gauss–Legendre quadrature
// on [-1, 1], in pairs ±x.
var gauss = [...][2]float64{
	{0.1834346424956498, 0.3626837833783620},
	{0.5255324099163290, 0.3137066458778873},
	{0.7966664774136267, 0.2223810344533745},
	{0.9602898564975363, 0.1012285362903763},
}

// length returns the piece's length from t0 to t1, splitting the span
// until the quadrature agrees with its halves.
func (pc *measurePiece) length(t0, t1 float64) float64 {
	if pc.deg == 1 {
		return (t1 - t0) * math.Hypot(pc.p[1].x-pc.p[0].x, pc.p[1].y-pc.p[0].y)
	}
	return pc.adaptive(t0, t1, pc.quad(t0, t1), 0)
}

func (pc *measurePiece) quad(t0, t1 float64) float64 {
	h, c := (t1-t0)/2, (t1+t0)/2
	var s float64
	for _, g := range gauss {
		s += g[1] * (pc.speed(c-h*g[0]) + pc.speed(c+h*g[0]))
	}
	return s * h
}

func (pc *measurePiece) adaptive(t0, t1, whole float64, depth int) float64 {
	mid := (t0 + t1) / 2
	l, r := pc.quad(t0, mid), pc.quad(mid, t1)
	if depth >= 16 || math.Abs(l+r-whole) <= 1e-9*max(1, whole) {
		return l + r
	}
	return pc.adaptive(t0, mid, l, depth+1) + pc.adaptive(mid, t1, r, depth+1)
}

// paramAt returns the parameter at length l along the piece.
func (pc *measurePiece) paramAt(l float64) float64 {
	if l <= 0 || pc.len <= 0 {
		return 0
	}
	if l >= pc.len {
		return 1
	}
	if pc.deg == 1 {
		return l / pc.len
	}
	// Newton's method on the length from 0, kept inside a bracket that
	// bisection narrows where a step leaves it.
	lo, hi := 0.0, 1.0
	t := l / pc.len
	for range 32 {
		f := pc.length(0, t) - l
		if math.Abs(f) <= 1e-9*max(1, pc.len) {
			break
		}
		if f > 0 {
			hi = t
		} else {
			lo = t
		}
		next := t - f/pc.speed(t)
		if !(next > lo && next < hi) {
			next = (lo + hi) / 2
		}
		t = next
	}
	return t
}

// split returns the piece from t0 to t1, by de Casteljau's algorithm.
func (pc *measurePiece) split(t0, t1 float64) measurePiece {
	right := pc.splitAt(t0, false)
	if t0 < 1 {
		t1 = (t1 - t0) / (1 - t0)
	} else {
		t1 = 1
	}
	part := right.splitAt(t1, true)
	// Keep the ends exactly on the path's points.
	part.p[0] = pc.point(t0)
	if t1 >= 1 {
		part.p[pc.deg] = pc.p[pc.deg]
	}
	return part
}

// splitAt returns the piece before t, or after it with !left.
func (pc *measurePiece) splitAt(t float64, left bool) measurePiece {
	out := measurePiece{deg: pc.deg}
	n := pc.deg
	var q [4]cpoint
	copy(q[:], pc.p[:n+1])
	if left {
		out.p[0] = q[0]
	} else {
		out.p[n] = q[n]
	}
	for k := 1; k <= n; k++ {
		for i := range n - k + 1 {
			q[i] = cpoint{q[i].x + (q[i+1].x-q[i].x)*t, q[i].y + (q[i+1].y-q[i].y)*t}
		}
		if left {
			out.p[k] = q[0]
		} else {
			out.p[n-k] = q[n-k]
		}
	}
	return out
}

// segWriter turns a path's ops into its segments.
type segWriter struct {
	segs   []PathSegment
	start  [2]float32
	has    bool
	closed bool // whether the subpath was closed with nothing after
	// expanded holds the plain ops an arc, ellipse or round rect expands to while add writes them, reused across shapes.
	expanded []DrawOp
}

func (w *segWriter) emit(s PathSegment) {
	if s.Kind != PathMoveTo && w.closed {
		w.segs = append(w.segs, PathSegment{Kind: PathMoveTo, X: w.start[0], Y: w.start[1]})
	}
	w.closed = false
	w.segs = append(w.segs, s)
}

func (w *segWriter) moveTo(x, y float32) {
	w.emit(PathSegment{Kind: PathMoveTo, X: x, Y: y})
	w.start, w.has = [2]float32{x, y}, true
}

// begin starts a subpath at (x, y) where there is no current point.
func (w *segWriter) begin(x, y float32) {
	if !w.has {
		w.moveTo(x, y)
	}
}

func (w *segWriter) add(op *DrawOp) {
	switch op.Kind {
	case DrawMoveTo:
		w.moveTo(op.X, op.Y)
	case DrawLineTo:
		if !w.has {
			w.moveTo(op.X, op.Y)
			return
		}
		w.emit(PathSegment{Kind: PathLineTo, X: op.X, Y: op.Y})
	case DrawQuadTo:
		w.begin(op.X1, op.Y1)
		w.emit(PathSegment{Kind: PathQuadTo, X1: op.X1, Y1: op.Y1, X: op.X, Y: op.Y})
	case DrawCubicTo:
		w.begin(op.X1, op.Y1)
		w.emit(PathSegment{Kind: PathCubicTo, X1: op.X1, Y1: op.Y1, X2: op.X2, Y2: op.Y2, X: op.X, Y: op.Y})
	case DrawArc:
		w.expanded = appendEllipseArc(w.expanded[:0], w.has, op.X, op.Y, op.R, op.R, 0, op.A0, op.A1, op.CCW)
		w.addAll(w.expanded)
	case DrawRect:
		x, y, wd, h := op.X, op.Y, op.W, op.H
		w.moveTo(x, y)
		w.emit(PathSegment{Kind: PathLineTo, X: x + wd, Y: y})
		w.emit(PathSegment{Kind: PathLineTo, X: x + wd, Y: y + h})
		w.emit(PathSegment{Kind: PathLineTo, X: x, Y: y + h})
		w.closePath()
		w.moveTo(x, y)
	case DrawRoundRect:
		r := op.R
		w.expanded = appendRoundRect(w.expanded[:0], op.X, op.Y, op.W, op.H, [4]float32{r, r, r, r})
		w.addAll(w.expanded)
	case DrawEllipse:
		w.expanded = appendEllipse(w.expanded[:0], op.X, op.Y, op.R, op.RY)
		w.addAll(w.expanded)
	case DrawClosePath:
		w.closePath()
	}
}

// addAll writes ops by index, as drawTrack.addAll adds them.
func (w *segWriter) addAll(ops []DrawOp) {
	for i := range ops {
		w.add(&ops[i])
	}
}

func (w *segWriter) closePath() {
	if !w.has || w.closed {
		return
	}
	w.emit(PathSegment{Kind: PathClose, X: w.start[0], Y: w.start[1]})
	w.closed = true
}
