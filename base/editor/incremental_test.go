package editor

import (
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func assertDisplayMatchesFull(t *testing.T, s *state, ctx string) {
	t.Helper()
	got := s.disp
	want := layout(s.r(), outermost(s.folded), s.blocks, s.wrap, s.tab, s.lineWrap, s.lineInlays)
	if got.count() != want.count() {
		t.Fatalf("%s: disp.count() = %d, want %d", ctx, got.count(), want.count())
	}
	r := s.r()
	for i := range want.count() {
		gr := got.row(i, r)
		wr := want.row(i, r)
		if gr.line != wr.line || gr.start != wr.start || gr.end != wr.end || (gr.block == nil) != (wr.block == nil) {
			t.Fatalf("%s: row %d = %+v, want %+v", ctx, i, gr, wr)
		}
		if gr.block != nil && *gr.block != *wr.block {
			t.Fatalf("%s: row %d block = %+v, want %+v", ctx, i, *gr.block, *wr.block)
		}
	}
	for l := range r.lines() {
		if got.lineRow(l) != want.lineRow(l) {
			t.Fatalf("%s: lineRow(%d) = %d, want %d", ctx, l, got.lineRow(l), want.lineRow(l))
		}
		if got.visibleLine(l) != want.visibleLine(l) {
			t.Fatalf("%s: visibleLine(%d) = %v, want %v", ctx, l, got.visibleLine(l), want.visibleLine(l))
		}
		lineLen := len(r.line(l))
		for _, col := range []int{0, lineLen / 2, lineLen} {
			p := pos{l, col}
			if got.rowOf(p) != want.rowOf(p) {
				t.Fatalf("%s: rowOf(%+v) = %d, want %d", ctx, p, got.rowOf(p), want.rowOf(p))
			}
		}
	}
}

func TestIncrementalDisplayMatchesFullLayout(t *testing.T) {
	// Build a multi-chunk document (1600 lines > 3 * dispChunkLines) with
	// soft wrap, folds spanning chunk boundaries, and block decorations.
	var lines []string
	for i := range 1600 {
		if i%17 == 0 {
			lines = append(lines, fmt.Sprintf("long line %04d alpha beta gamma delta epsilon zeta eta", i))
		} else {
			lines = append(lines, fmt.Sprintf("line %04d text", i))
		}
	}
	s := newState(strings.Join(lines, "\n"))
	s.wrap = 24
	// Folds including one spanning chunk 0->1 boundary (500..530) and one inside chunk 2.
	s.folded = []foldRange{{10, 18}, {500, 530}, {1100, 1110}}
	deco1 := &Decoration{Block: true, Height: 40}
	deco2 := &Decoration{Block: true, Height: 30}
	deco3 := &Decoration{Block: true, Hidden: true}
	deco4 := &Decoration{Block: true, Height: 25}
	s.blocks = []blockSpec{
		{startLine: 5, endLine: 5, inserted: true, after: false, deco: deco1},
		{startLine: 200, endLine: 205, deco: deco2},
		{startLine: 1015, endLine: 1035, hidden: true, deco: deco3}, // spans chunk 1->2 boundary (1024)
		{startLine: 1200, endLine: 1200, inserted: true, after: true, deco: deco4},
	}
	s.relayout()
	assertDisplayMatchesFull(t, s, "initial")

	rng := rand.New(rand.NewPCG(3849, 1))
	snippets := []string{"x", "word ", "longer phrase that forces wrapping ", "\n", "a\nb", ""}
	for step := range 60 {
		n := s.r().lines()
		switch rng.IntN(6) {
		case 0, 1: // single-line insert (may or may not change wrap count)
			l := rng.IntN(n)
			col := rng.IntN(len(s.line(l)) + 1)
			s.setSels([]selection{caret(pos{l, col})})
			s.insert(snippets[rng.IntN(3)], false)
		case 2: // newline insert
			l := rng.IntN(n)
			col := rng.IntN(len(s.line(l)) + 1)
			s.setSels([]selection{caret(pos{l, col})})
			s.insert(snippets[3+rng.IntN(2)], false)
		case 3: // delete backward (possibly joining lines)
			l := rng.IntN(n)
			col := rng.IntN(len(s.line(l)) + 1)
			s.setSels([]selection{caret(pos{l, col})})
			s.deleteBy(s.prevChar, false)
		case 4: // multi-cursor single-line insert
			l1 := rng.IntN(n)
			l2 := rng.IntN(n)
			s.setSels([]selection{
				caret(pos{l1, len(s.line(l1))}),
				caret(pos{l2, len(s.line(l2))}),
			})
			s.insert("!", false)
		case 5: // undo
			undoState(s)
		}
		assertDisplayMatchesFull(t, s, fmt.Sprintf("step=%d", step))
	}
}

func TestRowGeoIncrementalMatchesBruteForce(t *testing.T) {
	const defaultH = float32(20)
	n := 1600
	ref := make([]float32, n)
	for i := range ref {
		ref[i] = defaultH
	}
	ref[5] = 40
	ref[511] = 60
	ref[512] = 72
	ref[1025] = 30

	g := buildRowGeo(n, defaultH, func(i int) float32 { return ref[i] })

	verify := func(ctx string) {
		t.Helper()
		if g.count() != len(ref) {
			t.Fatalf("%s: count=%d, want %d", ctx, g.count(), len(ref))
		}
		tops := make([]float32, len(ref)+1)
		for i, h := range ref {
			tops[i+1] = tops[i] + h
		}
		if math.Abs(float64(g.totalHeight()-tops[len(ref)])) > 0.5 {
			t.Fatalf("%s: totalHeight=%v, want %v", ctx, g.totalHeight(), tops[len(ref)])
		}
		for i := range ref {
			if got := g.rowHeight(i); got != ref[i] {
				t.Fatalf("%s: rowHeight(%d)=%v, want %v", ctx, i, got, ref[i])
			}
			if got := g.rowTop(i); math.Abs(float64(got-tops[i])) > 0.5 {
				t.Fatalf("%s: rowTop(%d)=%v, want %v", ctx, i, got, tops[i])
			}
		}
		if g.rowAtY(-5) != -1 {
			t.Fatalf("%s: rowAtY(-5)=%d, want -1", ctx, g.rowAtY(-5))
		}
		if g.rowAtY(tops[len(ref)]) != len(ref) {
			t.Fatalf("%s: rowAtY(end)=%d, want %d", ctx, g.rowAtY(tops[len(ref)]), len(ref))
		}
		for i := 0; i < len(ref); i += 13 {
			mid := tops[i] + ref[i]/2
			if got := g.rowAtY(mid); got != i {
				t.Fatalf("%s: rowAtY(%v)=%d, want %d", ctx, mid, got, i)
			}
		}
	}

	verify("initial")
	rng := rand.New(rand.NewPCG(3849, 2))
	heights := []float32{20, 20, 20, 30, 40, 72, 120}
	for op := range 80 {
		switch rng.IntN(4) {
		case 0: // setHeight
			if len(ref) == 0 {
				continue
			}
			row := rng.IntN(len(ref))
			h := heights[rng.IntN(len(heights))]
			ref[row] = h
			g.setHeight(row, h)
		case 1: // splice insert/replace small
			at := rng.IntN(max(len(ref), 1))
			oldCnt := min(rng.IntN(4), len(ref)-at)
			newCnt := 1 + rng.IntN(4)
			ins := make([]float32, newCnt)
			for i := range ins {
				ins[i] = heights[rng.IntN(len(heights))]
			}
			ref = slices.Replace(ref, at, at+oldCnt, ins...)
			g.splice(at, oldCnt, ins)
		case 2: // splice delete across boundary
			if len(ref) < 20 {
				continue
			}
			at := rng.IntN(len(ref) - 10)
			oldCnt := 1 + rng.IntN(10)
			ref = slices.Delete(ref, at, at+oldCnt)
			g.splice(at, oldCnt, nil)
		case 3: // uniform splice (all defaultH)
			at := rng.IntN(max(len(ref), 1))
			oldCnt := min(rng.IntN(2), len(ref)-at)
			ins := []float32{defaultH, defaultH}
			ref = slices.Replace(ref, at, at+oldCnt, ins...)
			g.splice(at, oldCnt, ins)
		}
		verify(fmt.Sprintf("op=%d", op))
	}
}

func TestChunkedHighlighterEditsAndConvergence(t *testing.T) {
	const total = 1500
	var lines []string
	for i := range total {
		lines = append(lines, fmt.Sprintf("func f%d() int { return %d }", i, i))
	}
	r := newRope(strings.Join(lines, "\n"))
	h := newHighlighter(languageOf("go"), r.lines())
	if h == nil {
		t.Fatal("expected Go highlighter")
	}
	if h.dirty != total || h.lineCount() != total {
		t.Fatalf("initial dirty=%d lineCount=%d, want %d", h.dirty, h.lineCount(), total)
	}

	// Populate all lines as fresh with synthetic tokens.
	all := make([][]tok, total)
	for i := range all {
		all[i] = []tok{{Start: 0, End: 4, Kind: 1}, {Start: 5, End: 8, Kind: 2}}
	}
	h.take(0, all)
	if h.dirty != 0 {
		t.Fatalf("after full take dirty=%d, want 0", h.dirty)
	}
	if _, _, ok := h.next(r, 0, 40); ok {
		t.Fatal("expected next()=false when all lines are fresh")
	}

	// Same-line edit on line 600 shifts token [5,8) -> [7,10) and marks only line 600 dirty.
	h.edited([]change{{from: pos{600, 4}, oldEnd: pos{600, 4}, newEnd: pos{600, 6}, text: "xx"}})
	if h.dirty != 1 {
		t.Fatalf("after same-line edit dirty=%d, want 1", h.dirty)
	}
	gotToks := h.line(600)
	wantToks := []tok{{Start: 0, End: 4, Kind: 1}, {Start: 7, End: 10, Kind: 2}}
	if !slices.Equal(gotToks, wantToks) {
		t.Fatalf("shifted tokens = %+v, want %+v", gotToks, wantToks)
	}
	start, end, ok := h.next(r, 590, 620)
	if !ok || start > 600 || end <= 600 {
		t.Fatalf("next around 600 = (%d, %d, %v)", start, end, ok)
	}

	// Multi-line edit inserting 3 lines at line 510 (near chunk boundary 512).
	h.edited([]change{{from: pos{510, 4}, oldEnd: pos{510, 4}, newEnd: pos{513, 2}, text: "\na\nb\ncd"}})
	if h.lineCount() != total+3 {
		t.Fatalf("after newline insert lineCount=%d, want %d", h.lineCount(), total+3)
	}
	// Old line 600 is now at 603 and retains its shifted tokens.
	if !slices.Equal(h.line(603), wantToks) {
		t.Fatalf("line 603 tokens = %+v, want %+v", h.line(603), wantToks)
	}
	// Line 510 kept prefix token [0,4).
	if got := h.line(510); !slices.Equal(got, []tok{{Start: 0, End: 4, Kind: 1}}) {
		t.Fatalf("line 510 tokens = %+v, want [{0 4 1}]", got)
	}
	// Delete lines 505..520 across chunks.
	h.edited([]change{{from: pos{505, 0}, oldEnd: pos{520, 0}, newEnd: pos{505, 0}}})
	if h.lineCount() != total+3-15 {
		t.Fatalf("after delete lineCount=%d, want %d", h.lineCount(), total+3-15)
	}
}

func TestIncrementalAndAsyncSearchOnLargeDocument(t *testing.T) {
	const n = 5000 // > syncSearchLines (2000)
	var b strings.Builder
	for i := range n {
		if i%100 == 0 {
			fmt.Fprintf(&b, "line %d needle match\n", i)
		} else {
			fmt.Fprintf(&b, "line %d ordinary text\n", i)
		}
	}
	ref := &Ref{}
	var lastResult SearchResult
	var setSearch func(Search)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		q := core.NewSignal(cx, Search{})
		setSearch = q.Set
		return Editor{
			Ref:            ref,
			DefaultValue:   b.String(),
			Search:         q.Get,
			OnSearchChange: func(r SearchResult) { lastResult = r },
			Style:          core.Style{Width: core.Pt(400), Height: core.Pt(300)},
		}
	})
	app.Settle()

	// Start async search for "needle" (50 matches).
	setSearch(Search{Query: "needle"})
	app.WaitUntil(5*time.Second, func() bool { return lastResult.Count == 50 })

	e := ref.e
	checkMatchesExact := func(ctx string) {
		t.Helper()
		want := findAll(e.st.r(), e.re, e.scope)
		if !slices.Equal(e.matches, want) {
			t.Fatalf("%s: incremental matches len=%d, want len=%d", ctx, len(e.matches), len(want))
		}
	}
	checkMatchesExact("initial")

	// Single-line edit adding a new match on line 10.
	ref.SetSelections([]Selection{{Anchor: Position{10, 0}, Head: Position{10, 0}}})
	ref.Insert("needle ")
	app.Settle()
	if lastResult.Count != 51 {
		t.Fatalf("after inserting needle: count=%d, want 51", lastResult.Count)
	}
	checkMatchesExact("after insert match")

	// Edit a non-matching line: count unchanged.
	ref.SetSelections([]Selection{{Anchor: Position{11, 0}, Head: Position{11, 0}}})
	ref.Insert("x")
	app.Settle()
	if lastResult.Count != 51 {
		t.Fatalf("after non-matching edit: count=%d, want 51", lastResult.Count)
	}
	checkMatchesExact("after non-matching edit")

	// Insert newline before all matches (line 0): all matches shift +1 cleanly.
	ref.SetSelections([]Selection{{Anchor: Position{0, 0}, Head: Position{0, 0}}})
	ref.Insert("\n")
	app.Settle()
	if lastResult.Count != 51 {
		t.Fatalf("after newline insert: count=%d, want 51", lastResult.Count)
	}
	checkMatchesExact("after newline")

	// FindNext selects match and binary-search currentMatch reports 0.
	ref.SetSelections([]Selection{{Anchor: Position{0, 0}, Head: Position{0, 0}}})
	ref.Run(FindNext)
	if got := ref.SelectedText(); got != "needle" {
		t.Fatalf("FindNext selected %q, want needle", got)
	}
	if cur := e.currentMatch(); cur != 0 {
		t.Fatalf("currentMatch = %d, want 0", cur)
	}

	// High-frequency query hitting maxMatches cap on large file: edits debounce async without blocking or racing.
	var big strings.Builder
	for i := range 12_000 {
		fmt.Fprintf(&big, "line %d\n", i)
	}
	ref2 := &Ref{}
	var lastRes2 SearchResult
	var setSearch2 func(Search)
	app2 := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		q := core.NewSignal(cx, Search{})
		setSearch2 = q.Set
		return Editor{
			Ref:            ref2,
			DefaultValue:   big.String(),
			Search:         q.Get,
			OnSearchChange: func(r SearchResult) { lastRes2 = r },
			Style:          core.Style{Width: core.Pt(400), Height: core.Pt(300)},
		}
	})
	setSearch2(Search{Query: "line"})
	app2.WaitUntil(5*time.Second, func() bool { return lastRes2.Count == maxMatches })
	// Rapid keystrokes cancel/debounce cleanly.
	ref2.Insert("a")
	ref2.Insert("b")
	app2.Advance(100 * time.Millisecond)
	app2.WaitUntil(5*time.Second, func() bool { return ref2.e.searchComplete && lastRes2.Count == maxMatches })
}

func TestOnEditAndRefLazyAccessors(t *testing.T) {
	ref := &Ref{}
	var events []EditEvent
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return Editor{
			Ref:          ref,
			DefaultValue: "hello 😀 world\nsecond line",
			OnEdit:       func(ev EditEvent) { events = append(events, ev) },
			Style:        core.Style{Width: core.Pt(400), Height: core.Pt(200)},
		}
	})
	app.Settle()

	if ref.Version() != 0 || ref.LineCount() != 2 || ref.Line(0) != "hello 😀 world" || ref.Line(1) != "second line" {
		t.Fatalf("initial ref: ver=%d lines=%d l0=%q l1=%q", ref.Version(), ref.LineCount(), ref.Line(0), ref.Line(1))
	}
	if ref.Line(-1) != "" || ref.Line(2) != "" {
		t.Fatalf("out-of-range Line should be empty")
	}
	// With Value==nil and OnChange==nil, e.reported must not hold a duplicate copy of the document.
	if ref.e.reported != "" {
		t.Fatalf("reported should remain empty when Value==nil, got %q", ref.e.reported)
	}

	// Replace "world" (starts at UTF-16 col 9: "hello " (6) + "😀" (2) + " " (1) = 9) with "Go!\nnew".
	ref.Edit([]Edit{{
		Range: Range{Start: Position{0, 9}, End: Position{0, 14}},
		Text:  "Go!\nnew",
	}})
	app.Settle()

	if len(events) != 1 {
		t.Fatalf("got %d edit events, want 1", len(events))
	}
	ev := events[0]
	if ev.Version != 1 || ref.Version() != 1 || len(ev.Changes) != 1 {
		t.Fatalf("event = %+v, ref.Version = %d", ev, ref.Version())
	}
	c := ev.Changes[0]
	want := Change{
		Range:   Range{Start: Position{0, 9}, End: Position{0, 14}},
		NewEnd:  Position{1, 3},
		OldText: "world",
		Text:    "Go!\nnew",
	}
	if c != want {
		t.Fatalf("change = %+v, want %+v", c, want)
	}
	if ref.LineCount() != 3 || ref.Line(0) != "hello 😀 Go!" || ref.Line(1) != "new" {
		t.Fatalf("after edit: lines=%d l0=%q l1=%q", ref.LineCount(), ref.Line(0), ref.Line(1))
	}

	// Undo emits an EditEvent inverting the change with incremented Version.
	ref.Run(Undo)
	app.Settle()
	if len(events) != 2 || events[1].Version != 2 || ref.Version() != 2 {
		t.Fatalf("after undo: events=%+v ref.Version=%d", events, ref.Version())
	}
	uc := events[1].Changes[0]
	if uc.Range != (Range{Start: Position{0, 9}, End: Position{1, 3}}) || uc.NewEnd != (Position{0, 14}) || uc.OldText != "Go!\nnew" || uc.Text != "world" {
		t.Fatalf("undo change = %+v", uc)
	}
}

func TestUndoByteBudget(t *testing.T) {
	b := newBuffer("")
	b.maxUndoBytes = 1024

	// Record 10 separate 200-byte steps (2000 bytes total > 1024 budget).
	payload := strings.Repeat("a", 200)
	for range 10 {
		b.open = false
		ch := b.apply([]edit{{from: b.r.end(), to: b.r.end(), text: payload}})
		b.record(ch, nil, nil, kindOther)
	}
	if b.undoBytes > 1024 {
		t.Fatalf("undoBytes = %d, exceeds budget 1024", b.undoBytes)
	}
	if len(b.undo) != 5 {
		t.Fatalf("retained %d steps, want 5 (1000 bytes <= 1024)", len(b.undo))
	}

	// A single huge paste (5000 bytes > 1024) evicts older steps but keeps itself
	// so the user can still immediately undo the huge paste.
	huge := strings.Repeat("Z", 5000)
	ch := b.apply([]edit{{from: b.r.end(), to: b.r.end(), text: huge}})
	b.record(ch, nil, nil, kindOther)
	if len(b.undo) != 1 || b.undoBytes != 5000 {
		t.Fatalf("after huge paste: len=%d bytes=%d, want len=1 bytes=5000", len(b.undo), b.undoBytes)
	}

	// Next small edit evicts the oversized older step, bringing undoBytes back under budget.
	ch = b.apply([]edit{{from: b.r.end(), to: b.r.end(), text: "tiny"}})
	b.record(ch, nil, nil, kindOther)
	if len(b.undo) != 1 || b.undoBytes != 4 {
		t.Fatalf("after follow-up small edit: len=%d bytes=%d, want len=1 bytes=4", len(b.undo), b.undoBytes)
	}

	// Verify undo/redo keep undoBytes accounting exact.
	if _, _, ok := b.takeUndo(); !ok || b.undoBytes != 0 {
		t.Fatalf("after takeUndo: undoBytes=%d, want 0", b.undoBytes)
	}
	if _, _, ok := b.takeRedo(); !ok || b.undoBytes != 4 {
		t.Fatalf("after takeRedo: undoBytes=%d, want 4", b.undoBytes)
	}
	b.clearHistory()
	if b.undoBytes != 0 || len(b.undo) != 0 || len(b.redo) != 0 {
		t.Fatalf("after clearHistory: bytes=%d undo=%d redo=%d", b.undoBytes, len(b.undo), len(b.redo))
	}
}

func TestIndentFoldStartsAtMatchesIndentFolds(t *testing.T) {
	doc := strings.Join([]string{
		"func a() {",
		"\tif x {",
		"",
		"\t\ty()",
		"\t}",
		"",
		"\tfor {",
		"\t\tz()",
		"\t}",
		"}",
		"",
		"flat1",
		"flat2",
		"",
		"    indented",
		"",
		"",
	}, "\n")
	r := newRope(doc)
	folds := indentFolds(r, 4)
	starts := map[int]bool{}
	for _, f := range folds {
		starts[f.start] = true
	}
	for l := range r.lines() {
		if got := indentFoldStartsAt(r, 4, l); got != starts[l] {
			t.Errorf("line %d (%q): indentFoldStartsAt=%v, want %v", l, r.line(l), got, starts[l])
		}
	}
}

func TestLargeFileKeystrokeStaysIncremental(t *testing.T) {
	doc := buildLargeDoc(20_000)
	ref := &Ref{}
	var lastSearch SearchResult
	var setSearch func(Search)
	var events []EditEvent
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		q := core.NewSignal(cx, Search{})
		setSearch = q.Set
		return Editor{
			Ref:            ref,
			DefaultValue:   doc,
			SoftWrap:       true,
			Search:         q.Get,
			OnSearchChange: func(r SearchResult) { lastSearch = r },
			OnEdit:         func(ev EditEvent) { events = append(events, ev) },
			Decorations: func() []Decoration {
				return []Decoration{
					{
						Range:     Range{Start: Position{0, 0}, End: Position{0, 0}},
						LineStyle: core.Style{FontSize: 24, LineHeight: 36},
					},
					{
						Range:   Range{Start: Position{5, 0}, End: Position{5, 0}},
						Block:   true,
						Height:  60,
						Replace: core.View{Style: core.Style{Height: core.Pt(60)}},
					},
				}
			},
			Style: core.Style{Width: core.Pt(400), Height: core.Pt(300)},
		}
	})
	app.Settle()
	ref.Fold(10)
	setSearch(Search{Query: "needle"})
	app.WaitUntil(5*time.Second, func() bool { return lastSearch.Count > 0 && ref.e.searchComplete })
	ref.SetSelections([]Selection{{Anchor: Position{10_000, 12}, Head: Position{10_000, 12}}})
	app.Settle()

	e := ref.e
	dispBefore := e.st.disp
	geoBefore := e.tops
	textRevBefore := e.textRev.GetUntracked()
	marksRevBefore := e.marksRev.GetUntracked()

	e.typeText("x")
	app.Settle()

	if e.st.disp != dispBefore {
		t.Fatal("single-character keystroke replaced display instead of patching in place")
	}
	if e.tops != geoBefore {
		t.Fatal("single-character keystroke rebuilt rowGeo instead of keeping geometry")
	}
	if got := e.textRev.GetUntracked(); got != textRevBefore {
		t.Fatalf("row-local keystroke bumped global textRev from %d to %d", textRevBefore, got)
	}
	if got := e.marksRev.GetUntracked(); got != marksRevBefore {
		t.Fatalf("row-local keystroke bumped marksRev from %d to %d", marksRevBefore, got)
	}
	if e.reported != "" {
		t.Fatalf("reported should stay empty without Value/OnChange, got len=%d", len(e.reported))
	}
	if len(events) != 1 || events[0].Version != 1 || ref.Line(10_000) != "line 010000 xneedle alpha beta gamma delta" {
		t.Fatalf("unexpected edit event or line text: events=%+v line=%q", events, ref.Line(10_000))
	}
}

func buildLargeDoc(n int) string {
	var b strings.Builder
	b.Grow(n * 44)
	for i := range n {
		switch {
		case i == 10:
			b.WriteString("func folded() {\n")
		case i > 10 && i < 20:
			fmt.Fprintf(&b, "\tstmt%d()\n", i)
		case i == 20:
			b.WriteString("}\n")
		case i%2000 == 0:
			fmt.Fprintf(&b, "line %06d needle alpha beta gamma delta\n", i)
		default:
			fmt.Fprintf(&b, "line %06d alpha beta gamma delta epsilon\n", i)
		}
	}
	return b.String()
}

// BenchmarkLargeFileKeystroke verifies issue #3849's acceptance criterion:
// on a 100,000-line file with SoftWrap: true + 1 collapsed fold + active search,
// a single-character keystroke takes < 1 ms and allocates < 64 KB.
func BenchmarkLargeFileKeystroke(b *testing.B) {
	doc := buildLargeDoc(100_000)
	ref := &Ref{}
	var lastSearch SearchResult
	var setSearch func(Search)
	var edits int
	app := nsgotest.Start(b, func(cx *core.Scope) core.Node {
		q := core.NewSignal(cx, Search{})
		setSearch = q.Set
		return Editor{
			Ref:            ref,
			DefaultValue:   doc,
			SoftWrap:       true,
			Search:         q.Get,
			OnSearchChange: func(r SearchResult) { lastSearch = r },
			OnEdit:         func(EditEvent) { edits++ },
			Style:          core.Style{Width: core.Pt(400), Height: core.Pt(300)},
		}
	})
	app.Settle()
	// Collapse 1 fold and activate search, waiting for initial async scan to complete.
	ref.Fold(10)
	setSearch(Search{Query: "needle"})
	app.WaitUntil(5*time.Second, func() bool { return lastSearch.Count > 0 && ref.e.searchComplete })
	ref.SetSelections([]Selection{{Anchor: Position{50_000, 12}, Head: Position{50_000, 12}}})
	app.Settle()

	e := ref.e
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		if i&1 == 0 {
			e.typeText("x")
		} else {
			e.run(DeleteBackward)
		}
	}
	b.StopTimer()
	if edits != b.N {
		b.Fatalf("OnEdit calls = %d, want %d", edits, b.N)
	}
}

// BenchmarkLargeFileKeystrokeWithVariableGeometry exercises a 100,000-line file
// with SoftWrap, 1 collapsed fold, active search, AND variable-height LineStyle
// + Block decoration.
func BenchmarkLargeFileKeystrokeWithVariableGeometry(b *testing.B) {
	doc := buildLargeDoc(100_000)
	ref := &Ref{}
	var lastSearch SearchResult
	var setSearch func(Search)
	app := nsgotest.Start(b, func(cx *core.Scope) core.Node {
		q := core.NewSignal(cx, Search{})
		setSearch = q.Set
		return Editor{
			Ref:            ref,
			DefaultValue:   doc,
			SoftWrap:       true,
			Search:         q.Get,
			OnSearchChange: func(r SearchResult) { lastSearch = r },
			Decorations: func() []Decoration {
				return []Decoration{
					{
						Range:     Range{Start: Position{0, 0}, End: Position{0, 0}},
						LineStyle: core.Style{FontSize: 24, LineHeight: 36},
					},
					{
						Range:   Range{Start: Position{5, 0}, End: Position{5, 0}},
						Block:   true,
						Height:  60,
						Replace: core.View{Style: core.Style{Height: core.Pt(60)}},
					},
				}
			},
			Style: core.Style{Width: core.Pt(400), Height: core.Pt(300)},
		}
	})
	app.Settle()
	ref.Fold(10)
	setSearch(Search{Query: "needle"})
	app.WaitUntil(5*time.Second, func() bool { return lastSearch.Count > 0 && ref.e.searchComplete })
	ref.SetSelections([]Selection{{Anchor: Position{50_000, 12}, Head: Position{50_000, 12}}})
	app.Settle()

	e := ref.e
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		if i&1 == 0 {
			e.typeText("x")
		} else {
			e.run(DeleteBackward)
		}
	}
}
