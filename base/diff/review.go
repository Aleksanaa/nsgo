package diff

import (
	"slices"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

// What a reviewer does: selecting lines on the numbers, the app's
// annotations under lines and its control to add one.

// LineRange is lines Start to End (both included, from 0) of a side's text: the lines selected on the numbers, or those an annotation is added to. With Patch, File is the path of the file they are in (its File.Path) and the lines are that file's, as the numbers show them less one; with OldValue and NewValue, File is empty.
type LineRange struct {
	File       string
	Side       Side
	Start, End int
}

// Annotation is the app's content under a line (a review comment, a thread), drawn by RenderAnnotation across its side, as tall as it lays out. ID tells it apart from the others; File and Line are as a LineRange's, so with Patch it stays on its file's line whatever other files or hunks do. It shows while its line does.
type Annotation struct {
	ID   string
	File string
	Side Side
	Line int
}

// hoverLeave is how long after the pointer leaves a line its add control
// stays, so moving onto the control keeps it.
const hoverLeave = 16 * time.Millisecond

// lineOf is the line row r shows on side, -1 for none.
func (r row) lineOf(side Side) int {
	if r.kind == rowSeparator || r.kind == rowFile {
		return -1
	}
	if side == Old {
		return r.old
	}
	return r.new
}

// selectLine selects line on side from a press: extending from the
// anchor with shift.
func (v *dv) selectLine(side Side, line int, extend bool) {
	if line < 0 {
		return
	}
	if !extend || v.sel == nil || v.sel.Side != side {
		v.anchor = line
	} else {
		// A selection stays in one file: extending past it stops at its edge.
		lo, hi := v.segLines(side, v.anchor)
		line = min(max(line, lo), hi-1)
	}
	v.rowSel.Set(noRows)
	v.setSelection(&LineRange{Side: side, Start: min(v.anchor, line), End: max(v.anchor, line)}, true)
}

// setSelection sets the selected lines, reporting a change with report.
func (v *dv) setSelection(r *LineRange, report bool) {
	same := r == nil && v.sel == nil || r != nil && v.sel != nil && *r == *v.sel
	if same {
		return
	}
	if r != nil {
		c := *r
		v.sel = &c
	} else {
		v.sel = nil
	}
	v.selRev.Update(func(n int) int { return n + 1 })
	if report && v.p.OnLineSelectionChange != nil {
		if v.sel == nil {
			v.p.OnLineSelectionChange(nil)
		} else {
			r := v.public(*v.sel)
			v.p.OnLineSelectionChange(&r)
		}
	}
}

// The view holds every file's shown lines in one text per side, so inside it a line is an index into that text, with File empty. What the app gets and gives names the file and the line in it.

// segLines are the indices of the shown lines of side's file that line at is in: lo to hi, hi excluded.
func (v *dv) segLines(side Side, at int) (lo, hi int) {
	for _, s := range v.segs {
		start, n := s.newAt, s.newLen
		if side == Old {
			start, n = s.oldAt, s.oldLen
		}
		if at >= start && at < start+n {
			return start, start + n
		}
	}
	return at, at + 1
}

// fileLine is the file and line as LineRange counts them of index at on side.
func (v *dv) fileLine(side Side, at int) (string, int) {
	for _, s := range v.segs {
		start, n, nums := s.newAt, s.newLen, s.newNums
		if side == Old {
			start, n, nums = s.oldAt, s.oldLen, s.oldNums
		}
		if at >= start && at < start+n {
			if nums != nil {
				return s.file.Path, nums[at-start] - 1
			}
			return s.file.Path, at - start
		}
	}
	return "", at
}

// public is r, held as indices, as the app gets it.
func (v *dv) public(r LineRange) LineRange {
	file, start := v.fileLine(r.Side, r.Start)
	_, end := v.fileLine(r.Side, r.End)
	return LineRange{File: file, Side: r.Side, Start: start, End: end}
}

// fileLines are side's shown lines of file: the index of the first, and the file's line of each (nil when they are its lines from 0 to n); ok is false when no file of that path has lines on side.
func (v *dv) fileLines(file string, side Side) (start, n int, lines []int, ok bool) {
	for _, s := range v.segs {
		start, n, nums := s.newAt, s.newLen, s.newNums
		if side == Old {
			start, n, nums = s.oldAt, s.oldLen, s.oldNums
		}
		// A patch may list a path twice, as git does a type change: a deleted entry, then an added one. Each has lines on one side only, so the one with lines on side is the file.
		if s.file.Path == file && n > 0 {
			return start, n, nums, true
		}
	}
	return 0, 0, nil, false
}

// lineAt is the index of line of side in file, -1 while the view does not show it.
func (v *dv) lineAt(file string, side Side, line int) int {
	start, n, nums, ok := v.fileLines(file, side)
	if !ok || line < 0 {
		return -1
	}
	if nums == nil {
		if line >= n {
			return -1
		}
		return start + line
	}
	if k, found := slices.BinarySearch(nums, line+1); found {
		return start + k
	}
	return -1
}

// held is r as indices, held to the file's shown lines: from the first at or after Start to the last at or before End; ok is false when none is.
func (v *dv) held(r LineRange) (LineRange, bool) {
	start, n, nums, ok := v.fileLines(r.File, r.Side)
	if !ok || n == 0 {
		return LineRange{}, false
	}
	var lo, hi int
	if nums == nil {
		lo, hi = min(max(r.Start, 0), n-1), min(max(r.End, 0), n-1)
	} else {
		lo, _ = slices.BinarySearch(nums, r.Start+1)
		hi, _ = slices.BinarySearch(nums, r.End+2)
		hi--
	}
	if lo > hi {
		return LineRange{}, false
	}
	return LineRange{Side: r.Side, Start: start + lo, End: start + hi}, true
}

// annotationRow is the row annotation a shows under, -1 while its line hides.
func (v *dv) annotationRow(a Annotation) int {
	return v.rowOfLine(a.Side, v.lineAt(a.File, a.Side, a.Line))
}

// selected reports whether line on side is selected (tracked).
func (v *dv) selected(side Side, line int) bool {
	v.selRev.Get()
	return line >= 0 && v.sel != nil && v.sel.Side == side && v.sel.Start <= line && line <= v.sel.End
}

// dragLines extends the selection to the line on its side at height y
// of the rows; rows without a line there keep the last one.
func (v *dv) dragLines(y float32) {
	if v.sel == nil {
		return
	}
	if line := v.rows[v.rowAt(y)].lineOf(v.sel.Side); line >= 0 {
		v.selectLine(v.sel.Side, line, true)
	}
}

// selectedText is the selected lines' text.
func (v *dv) selectedText() string {
	if v.sel == nil {
		return ""
	}
	lines := v.m.new
	if v.sel.Side == Old {
		lines = v.m.old
	}
	var b strings.Builder
	for i := max(v.sel.Start, 0); i <= v.sel.End && i < len(lines); i++ {
		b.WriteString(lines[i])
	}
	return strings.TrimSuffix(b.String(), "\n")
}

// hover is the pointer over line on side (line -1: off the lines); the
// hover ends a moment after the last view reporting it leaves.
func (v *dv) hover(side Side, line int) {
	if v.hoverStop != nil {
		v.hoverStop()
		v.hoverStop = nil
	}
	if line >= 0 {
		v.hovered.Set(LineRange{Side: side, Start: line, End: line})
		return
	}
	v.hoverStop = v.cx.AfterFunc(hoverLeave, func() {
		v.hoverStop = nil
		v.hovered.Set(LineRange{Start: -1, End: -1})
	})
}

// annotationPlace is an annotation's row, -1 while its line hides, and
// the stack it joins: its side's, or the unified stack.
type annotationPlace struct {
	row int
	key [2]int
}

// annotationPlaces reads each annotation's row once, so the row heights
// and the stacked tops below both use the same rows.
func (v *dv) annotationPlaces() []annotationPlace {
	places := make([]annotationPlace, len(v.annotations))
	for i, a := range v.annotations {
		row := v.annotationRow(a)
		key := [2]int{row, int(a.Side)}
		if v.unified {
			key[1] = 0
		}
		places[i] = annotationPlace{row: row, key: key}
	}
	return places
}

// annotationsByRow is the height the annotations add under each row: the
// taller side's stack in split, all of them unified.
func (v *dv) annotationsByRow(places []annotationPlace) map[int]float32 {
	if len(places) == 0 {
		return nil
	}
	stacks := map[[2]int]float32{}
	out := map[int]float32{}
	for i, p := range places {
		if p.row < 0 {
			continue
		}
		stacks[p.key] += v.annH[v.annotations[i].ID]
		out[p.row] = max(out[p.row], stacks[p.key])
	}
	return out
}

// stackAnnotations records where each annotation starts, after the rows
// and their annotations' heights are known: under its row's lines, after
// those before it in its stack, -1 while its line hides.
func (v *dv) stackAnnotations(places []annotationPlace) {
	if cap(v.annTops) < len(places) {
		v.annTops = make([]float32, len(places))
	} else {
		v.annTops = v.annTops[:len(places)]
	}
	if len(places) == 0 {
		return
	}
	offsets := map[[2]int]float32{}
	for i, p := range places {
		if p.row < 0 || p.row >= len(v.rows) {
			v.annTops[i] = -1
			continue
		}
		y := v.tops[p.row] + float32(v.lineCount(v.rows[p.row]))*v.lh + offsets[p.key]
		v.annTops[i] = y
		offsets[p.key] += v.annH[v.annotations[i].ID]
	}
}

// rowOfLine is the row showing line on side, -1 when none does.
func (v *dv) rowOfLine(side Side, line int) int {
	m := v.newRow
	if side == Old {
		m = v.oldRow
	}
	if line < 0 || line >= len(m) {
		return -1
	}
	return m[line]
}

// annotationTop is where annotation i starts, as stackAnnotations laid it
// out after the last layout; ok is false while its line hides.
func (v *dv) annotationTop(i int) (float32, bool) {
	if i < 0 || i >= len(v.annTops) || v.annTops[i] < 0 {
		return 0, false
	}
	return v.annTops[i], true
}

// annotationsView is every annotation, under its line across its side
// (the view unified), each reporting its height as it lays out.
func (v *dv) annotationsView() core.Node {
	if v.p.RenderAnnotation == nil {
		return core.Group{}
	}
	return core.Each(func() []string {
		v.geo.Get()
		ids := make([]string, len(v.annotations))
		for i, a := range v.annotations {
			ids[i] = a.ID
		}
		return ids
	}, func(id string) string { return id }, func(cx *core.Scope, id func() string, i func() int) core.Node {
		a := v.annotations[core.Untracked(cx, i)]
		return core.View{
			StyleFunc: func() core.Style {
				v.geo.Get()
				v.viewport.Get()
				at := i()
				if at >= len(v.annotations) {
					return core.Style{Display: core.DisplayNone}
				}
				top, ok := v.annotationTop(at)
				if !ok {
					return core.Style{Display: core.DisplayNone}
				}
				left, width := float32(0), v.viewWidth()
				if !v.unified {
					width = v.halfWidth()
					if v.annotations[at].Side == New {
						left = width
					}
				}
				return merge(core.Style{Position: core.Absolute, Top: core.Pt(core.Points(top)), Left: core.Pt(core.Points(left)),
					Width: core.Pt(core.Points(width))}, v.styles().Annotation)
			},
			Class: v.p.Classes.Annotation,
			OnLayout: func(b core.Bounds) {
				key := id()
				if h := float32(b.Size.Height); v.annH[key] != h {
					v.annH[key] = h
					v.relayout()
				}
			},
			Children: []core.Node{v.p.RenderAnnotation(cx, a)},
		}
	})
}

// addControls are the app's controls to add an annotation: at the line
// the pointer is over and at the last selected line, the gutter's width
// and a line tall, the control at its right. A control gets the selected
// lines when its line is one of them, else its line.
func (v *dv) addControls() core.Node {
	if v.p.RenderAddAnnotation == nil {
		return core.Group{}
	}
	return core.Each(func() []LineRange {
		v.selRev.Get()
		v.rev.Get()
		h := v.hovered.Get()
		var out []LineRange
		if v.sel != nil {
			out = append(out, LineRange{Side: v.sel.Side, Start: v.sel.End, End: v.sel.End})
		}
		if h.Start >= 0 && (len(out) == 0 || out[0] != h) {
			out = append(out, h)
		}
		return out
	}, func(r LineRange) [2]LineRange {
		// Keyed by what the app is given too: once the rows are built again (v.rev), the same index may be another file's line, and its control must be built anew.
		return [2]LineRange{r, v.public(r)}
	}, func(cx *core.Scope, at func() LineRange, _ func() int) core.Node {
		place := core.Untracked(cx, at)
		rng := place
		if v.sel != nil && v.sel.Side == place.Side && v.sel.Start <= place.Start && place.Start <= v.sel.End {
			rng = *v.sel
		}
		return core.View{
			StyleFunc: func() core.Style {
				v.geo.Get()
				v.viewport.Get()
				row := v.rowOfLine(place.Side, place.Start)
				if row < 0 || row >= len(v.rows) {
					return core.Style{Display: core.DisplayNone}
				}
				left := float32(0)
				if !v.unified && place.Side == New {
					left = v.halfWidth()
				}
				return merge(core.Style{Position: core.Absolute, Top: core.Pt(core.Points(v.tops[row])), Left: core.Pt(core.Points(left)),
					Width: core.Pt(core.Points(v.gutterWidth())), Height: core.Pt(core.Points(v.lh)), Direction: core.Row,
					AlignItems: core.AlignCenter, JustifyContent: core.JustifyEnd}, v.styles().AddAnnotation)
			},
			Class:        v.p.Classes.AddAnnotation,
			OnMouseEnter: func(core.MouseEvent) { v.hover(place.Side, place.Start) },
			OnMouseLeave: func(core.MouseEvent) { v.hover(place.Side, -1) },
			Children:     []core.Node{v.p.RenderAddAnnotation(cx, v.public(rng))},
		}
	})
}

// SelectedLines returns the lines selected on the numbers; ok is false
// for none.
func (r *Ref) SelectedLines() (LineRange, bool) {
	if r.v == nil || r.v.sel == nil {
		return LineRange{}, false
	}
	return r.v.public(*r.v.sel), true
}

// SetSelectedLines selects lines of a side, of a file with Patch, nil for none, without OnLineSelectionChange. They are held to the lines the view shows, as NSH's are to the side's; lines it shows none of select none.
func (r *Ref) SetSelectedLines(lines *LineRange) {
	if r.v != nil {
		if lines != nil {
			l, ok := r.v.held(*lines)
			if !ok {
				r.v.setSelection(nil, false)
				return
			}
			lines = &l
			r.v.anchor = lines.Start
		}
		r.v.setSelection(lines, false)
	}
}

// SelectedText returns the selected lines' text.
func (r *Ref) SelectedText() string {
	if r.v == nil {
		return ""
	}
	return r.v.selectedText()
}
