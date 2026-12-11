package editor

import (
	"bytes"
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestSlotItemMapping(t *testing.T) {
	// Invalid / empty inputs always return -1.
	for _, tc := range [][4]int{
		{0, 0, 0, 10},
		{-1, 5, 0, 5},
		{5, 5, 0, 5},
		{0, 5, 10, 10},
		{0, 5, 12, 10},
	} {
		if got := slotItem(tc[0], tc[1], tc[2], tc[3]); got != -1 {
			t.Fatalf("slotItem(%v) = %d, want -1", tc, got)
		}
	}

	// Verify 1-to-1 coverage and stability of overlapping rows across shifts.
	const count = 16
	prev := make(map[int]int) // row -> slot
	for _, w := range [][2]int{{0, 12}, {0, 16}, {5, 21}, {1000, 1016}, {1004, 1020}, {5000, 5010}, {0, 16}} {
		seen := make(map[int]int) // row -> slot
		for slot := range count {
			r := slotItem(slot, count, w[0], w[1])
			if r == -1 {
				continue
			}
			if r < w[0] || r >= w[1] {
				t.Fatalf("window %v slot %d mapped to out-of-range row %d", w, slot, r)
			}
			if r%count != slot {
				t.Fatalf("window %v slot %d mapped to row %d (mod %d = %d)", w, slot, r, count, r%count)
			}
			if oldSlot, dup := seen[r]; dup {
				t.Fatalf("window %v row %d assigned to both slot %d and %d", w, r, oldSlot, slot)
			}
			seen[r] = slot
			if oldSlot, ok := prev[r]; ok && oldSlot != slot {
				t.Fatalf("row %d moved from slot %d to slot %d across shift to %v", r, oldSlot, slot, w)
			}
		}
		if len(seen) != w[1]-w[0] {
			t.Fatalf("window %v covered %d rows, want %d", w, len(seen), w[1]-w[0])
		}
		prev = seen
	}
}

func collectRowViewIDs(root *nsgotest.View) map[driver.NodeID]bool {
	ids := map[driver.NodeID]bool{}
	var walk func(v *nsgotest.View)
	walk = func(v *nsgotest.View) {
		ids[v.ID] = true
		for _, c := range v.Children {
			walk(c)
		}
	}
	walk(root)
	return ids
}

func traceHasViewLifecycleOps(trace string) (bool, string) {
	for line := range strings.SplitSeq(trace, "\n") {
		trimmed := strings.TrimSpace(line)
		for _, op := range []string{"create ", "insert ", "remove ", "delete "} {
			if strings.HasPrefix(trimmed, op) {
				return true, trimmed
			}
		}
	}
	return false, ""
}

func TestLargeScrollJumpsRecycleRowViewsWithoutChurn(t *testing.T) {
	const totalLines = 15_000
	var b strings.Builder
	b.Grow(totalLines * 36)
	for i := range totalLines {
		fmt.Fprintf(&b, "line %05d payload value_%d\n", i, i)
	}

	var traceBuf bytes.Buffer
	ref := &Ref{}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return Editor{
			Ref:            ref,
			TestID:         "editor",
			DefaultValue:   b.String(),
			LineHeight:     20,
			NoHighlighting: true,
			Style:          core.Style{Width: core.Pt(500), Height: core.Pt(400)},
		}
	}, nsgotest.Size(500, 400), nsgotest.Trace(&traceBuf))
	app.Settle()

	editorScroll := app.Find("id:editor-scroll")
	rowContainer := editorScroll.Children[0]
	gutterView := rowContainer.Children[0]
	textView := app.Find("id:editor-text")

	initialGutterIDs := collectRowViewIDs(gutterView)
	initialTextIDs := collectRowViewIDs(textView)

	// Scroll past line 0 first so the active-line rect on line 0 is offscreen,
	// warming the steady-state scroll window.
	ref.SetScrollOffset(core.Point{Y: 2000 * 20})
	app.Settle()

	traceBuf.Reset()

	// Perform repeated large (>1000-line, 0% key overlap) thumb-drag jumps.
	jumps := []int{6000, 12000, 3000, 14000, 500, 9000, 13500, 1500, 10500, 4500}
	for _, targetLine := range jumps {
		ref.SetScrollOffset(core.Point{Y: core.Points(targetLine * 20)})
		app.Settle()

		// Verify rendered line text and gutter line number at targetLine.
		wantText := fmt.Sprintf("line %05d payload value_%d", targetLine, targetLine)
		tv := app.Find("text:" + wantText)
		if gotY := tv.Parent.Frame.Origin.Y; math.Abs(float64(gotY-core.Points(targetLine*20))) > 0.5 {
			t.Fatalf("jump to line %d: text row Y = %v, want %v", targetLine, gotY, targetLine*20)
		}
		ln := app.Find(fmt.Sprintf(`text:"%d"`, targetLine+1))
		if gotY := ln.Parent.Frame.Origin.Y; math.Abs(float64(gotY-core.Points(targetLine*20))) > 0.5 {
			t.Fatalf("jump to line %d: gutter row Y = %v, want %v", targetLine, gotY, targetLine*20)
		}

		// Every mounted gutter and text row view must come from the initial pool.
		for id := range collectRowViewIDs(gutterView) {
			if !initialGutterIDs[id] {
				t.Fatalf("jump to line %d created new gutter view ID %v outside initial pool", targetLine, id)
			}
		}
		for id := range collectRowViewIDs(textView) {
			if !initialTextIDs[id] {
				t.Fatalf("jump to line %d created new text view ID %v outside initial pool", targetLine, id)
			}
		}
	}

	if hasOps, sample := traceHasViewLifecycleOps(traceBuf.String()); hasOps {
		t.Fatalf("expected zero view create/insert/remove/delete ops across large scroll jumps, saw: %s", sample)
	}

	// Incremental scroll: rows that stay visible keep their exact same View.ID.
	ref.SetScrollOffset(core.Point{Y: 4500 * 20})
	app.Settle()
	keptLine := 4508
	keptQuery := fmt.Sprintf("text:line %05d payload value_%d", keptLine, keptLine)
	idBefore := app.Find(keptQuery).ID
	gutterBefore := app.Find(fmt.Sprintf(`text:"%d"`, keptLine+1)).ID

	ref.SetScrollOffset(core.Point{Y: 4505 * 20})
	app.Settle()
	if idAfter := app.Find(keptQuery).ID; idAfter != idBefore {
		t.Fatalf("still-visible text row %d changed View.ID from %v to %v", keptLine, idBefore, idAfter)
	}
	if gutterAfter := app.Find(fmt.Sprintf(`text:"%d"`, keptLine+1)).ID; gutterAfter != gutterBefore {
		t.Fatalf("still-visible gutter row %d changed View.ID from %v to %v", keptLine, gutterBefore, gutterAfter)
	}
}

func TestRecycledRowsEditFoldMarksAndGutterPress(t *testing.T) {
	const totalLines = 6000
	var b strings.Builder
	for i := range totalLines {
		switch i {
		case 0:
			b.WriteString("item_0000 value // wide baseline so row-local edits stay within widest\n")
		case 4000:
			b.WriteString("func target() {\n")
		case 4001:
			b.WriteString("\tinnerOne()\n")
		case 4002:
			b.WriteString("\tinnerTwo()\n")
		case 4003:
			b.WriteString("}\n")
		default:
			fmt.Fprintf(&b, "item_%04d value\n", i)
		}
	}

	bar := core.Style{Background: core.RGB(0x22cc44)}
	var pressedLines []int
	ref := &Ref{}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return Editor{
			Ref:               ref,
			TestID:            "ed",
			DefaultValue:      b.String(),
			Language:          "go",
			LineHeight:        20,
			OnLineNumberPress: func(line int) { pressedLines = append(pressedLines, line) },
			Decorations: func() []Decoration {
				return []Decoration{
					{Range: Range{Start: Position{Line: 5}, End: Position{Line: 5}}, Gutter: &GutterMark{Style: bar}},
					{Range: Range{Start: Position{Line: 4005}, End: Position{Line: 4005}}, Gutter: &GutterMark{Style: bar}},
				}
			},
			Style: core.Style{Width: core.Pt(500), Height: core.Pt(300)},
		}
	}, nsgotest.Size(500, 300))
	app.Settle()

	countGreenBars := func() int {
		n := 0
		var walk func(v *nsgotest.View)
		walk = func(v *nsgotest.View) {
			if v.Style.Background == bar.Background {
				n++
			}
			for _, c := range v.Children {
				walk(c)
			}
		}
		walk(app.Find("id:ed"))
		return n
	}

	// Near top: line 5's gutter mark is present.
	if got := countGreenBars(); got != 1 {
		t.Fatalf("at top: green gutter bars = %d, want 1", got)
	}

	// Jump to line 4000: recycled slots must reflect line 4000..4014 accurately.
	ref.SetScrollOffset(core.Point{Y: 4000 * 20})
	app.Settle()

	app.Find("text:func target() {")
	app.Find("text:innerOne()")
	if got := countGreenBars(); got != 1 {
		t.Fatalf("at line 4000: green gutter bars = %d, want 1 (line 4005)", got)
	}

	// Press recycled gutter line number "4001" -> must report line 4000.
	app.Press(`text:"4001"`)
	if len(pressedLines) != 1 || pressedLines[0] != 4000 {
		t.Fatalf("OnLineNumberPress after recycle = %v, want [4000]", pressedLines)
	}

	// Row-local edit on recycled slot at line 4005 must update text in place without bumping textRev.
	e := ref.e
	ref.SetSelections([]Selection{{Anchor: Position{Line: 4005, Column: 10}, Head: Position{Line: 4005, Column: 10}}})
	app.Settle()
	revBefore := e.textRev.GetUntracked()
	e.typeText("XYZ")
	app.Settle()
	if got := e.textRev.GetUntracked(); got != revBefore {
		t.Fatalf("row-local edit on recycled slot bumped textRev from %d to %d", revBefore, got)
	}
	app.Find("text:item_4005 XYZvalue")

	// Fold line 4000 while scrolled, verify inner lines hide and fold placeholder shows, then unfold.
	ref.Fold(4000)
	app.Settle()
	if app.Exists("text:innerOne()") {
		t.Fatal("folded line innerOne() still visible on recycled slot")
	}
	app.Find("text:⋯")
	ref.Unfold(4000)
	app.Settle()
	app.Find("text:innerOne()")

	// Jump back to line 0 and verify top rows are restored cleanly.
	ref.SetScrollOffset(core.Point{})
	app.Settle()
	app.Find("text:item_0000 value")
	app.Find(`text:"1"`)
	if got := countGreenBars(); got != 1 {
		t.Fatalf("back at top: green gutter bars = %d, want 1", got)
	}
}

func TestRecycledRowsSoftWrapBlocksAndResize(t *testing.T) {
	var b strings.Builder
	for i := range 800 {
		if i%50 == 0 {
			fmt.Fprintf(&b, "wrapped_%03d alpha beta gamma delta epsilon zeta eta theta iota kappa\n", i)
		} else {
			fmt.Fprintf(&b, "plain_%03d short\n", i)
		}
	}

	var setHeight func(core.Points)
	var setDecoMode func(int) // 0=normal blocks+tall, 1=none, 2=hideAll
	ref := &Ref{}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		h := core.NewSignal(cx, core.Points(240))
		decoMode := core.NewSignal(cx, 0)
		setHeight = h.Set
		setDecoMode = decoMode.Set
		return Editor{
			Ref:          ref,
			TestID:       "ed",
			DefaultValue: b.String(),
			SoftWrap:     true,
			LineHeight:   20,
			Decorations: func() []Decoration {
				switch decoMode.Get() {
				case 1:
					return nil
				case 2:
					last := max(ref.LineCount()-1, 0)
					return []Decoration{{
						Range:  Range{Start: Position{0, 0}, End: Position{last, len(ref.Line(last))}},
						Block:  true,
						Hidden: true,
					}}
				}
				return []Decoration{
					{
						Range:   Range{Start: Position{Line: 300}, End: Position{Line: 302}},
						Block:   true,
						Height:  80,
						Replace: core.View{TestID: "mid-block", Style: core.Style{Height: core.Pt(80)}},
					},
					{
						Range:     Range{Start: Position{Line: 305}, End: Position{Line: 305}},
						LineStyle: core.Style{LineHeight: 36},
					},
				}
			},
			StyleFunc: func() core.Style { return core.Style{Width: core.Pt(320), Height: core.Pt(h.Get())} },
		}
	}, nsgotest.Size(320, 1200))
	app.Settle()

	e := ref.e

	// Jump to the middle block & tall line under SoftWrap.
	blockRow := e.st.disp.lineRow(300)
	ref.SetScrollOffset(core.Point{Y: core.Points(e.rowTop(blockRow))})
	app.Settle()

	app.Find("id:mid-block")
	if app.Exists("text:plain_301 short") {
		t.Fatal("line replaced by block decoration should not show in recycled text row")
	}
	tallView := app.Find("text:plain_305 short")
	if gotH := tallView.Parent.Frame.Size.Height; math.Abs(float64(gotH-36)) > 0.5 {
		t.Fatalf("recycled tall line height = %v, want 36", gotH)
	}

	// Jump to a wrapped line: its continuation row must have no line number.
	wrapRow := e.st.disp.lineRow(500)
	ref.SetScrollOffset(core.Point{Y: core.Points(e.rowTop(wrapRow))})
	app.Settle()
	app.Find(`text:"501"`)
	app.Find("text:wrapped_500")
	// Verify continuation row exists directly below line 500 with empty gutter text.
	if wrapRow+1 >= e.st.disp.count() || e.st.disp.row(wrapRow+1, e.st.r()).line != 500 {
		t.Fatalf("expected line 500 to wrap across multiple display rows")
	}
	if len(app.Query(`text:"501"`)) != 1 {
		t.Fatalf("line 500 continuation row duplicated line number 501")
	}

	// Dynamic viewport resize: grow pool to 1000px, then shrink back to 160px.
	setHeight(1000)
	app.Settle()
	grownPool := e.rowSlots.count.GetUntracked()
	if grownPool < 100 {
		t.Fatalf("expected pool to grow for 1000px viewport, got %d", grownPool)
	}

	setHeight(160)
	app.Settle()
	shrunkPool := e.rowSlots.count.GetUntracked()
	if shrunkPool >= grownPool {
		t.Fatalf("expected pool to shrink when viewport shrank (grown=%d, shrunk=%d)", grownPool, shrunkPool)
	}
	app.Find("text:wrapped_500")

	// Shrink document to a short 3-line document: pool shrinks cleanly to 3.
	setDecoMode(1)
	ref.SetValue("one\ntwo\nthree")
	ref.SetScrollOffset(core.Point{})
	app.Settle()
	if got := e.rowSlots.count.GetUntracked(); got != 3 {
		t.Fatalf("short 3-line doc pool = %d, want 3", got)
	}
	app.Find("text:one")
	app.Find("text:two")
	app.Find("text:three")

	// 0 display rows (all lines hidden by a block) shrinks the pool to 0 without panic.
	setDecoMode(2)
	app.Settle()
	if got := e.rowSlots.count.GetUntracked(); got != 0 {
		t.Fatalf("all-hidden doc pool = %d, want 0", got)
	}
	// Restoring onto an empty doc (1 empty line) sets pool to 1 with no stale text.
	ref.SetValue("")
	setDecoMode(1)
	app.Settle()
	if got := e.rowSlots.count.GetUntracked(); got != 1 {
		t.Fatalf("empty doc pool = %d, want 1", got)
	}
	if app.Exists("text:one") || app.Exists("text:two") || app.Exists(`text:"2"`) {
		t.Fatal("stale text or line number remained visible after clearing document")
	}
	app.Find(`text:"1"`)
	ref.SetValue("restored")
	app.Settle()
	app.Find("text:restored")
}

func BenchmarkLargeScrollJump(b *testing.B) {
	const totalLines = 67_772
	var sb strings.Builder
	sb.Grow(totalLines * 44)
	for i := range totalLines {
		fmt.Fprintf(&sb, "func line_%05d(x int) int { return x + %d }\n", i, i)
	}
	ref := &Ref{}
	app := nsgotest.Start(b, func(cx *core.Scope) core.Node {
		return Editor{
			Ref:            ref,
			DefaultValue:   sb.String(),
			LineHeight:     20,
			NoHighlighting: true,
			Style:          core.Style{Width: core.Pt(800), Height: core.Pt(600)},
		}
	}, nsgotest.Size(800, 600))
	app.Settle()
	ref.SetScrollOffset(core.Point{Y: 2000 * 20})
	app.Settle()

	offsets := []core.Points{5000 * 20, 25000 * 20, 50000 * 20, 10000 * 20, 60000 * 20}
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		ref.SetScrollOffset(core.Point{Y: offsets[i%len(offsets)]})
		app.Settle()
	}
}
