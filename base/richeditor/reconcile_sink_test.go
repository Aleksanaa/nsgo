package richeditor

import (
	"fmt"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func makeLargeMarkdown(paragraphs int) string {
	var sb strings.Builder
	for i := range paragraphs {
		if i > 0 {
			sb.WriteString("\n\n")
		}
		fmt.Fprintf(&sb, "Paragraph %04d: sample body text for editing", i)
	}
	sb.WriteByte('\n')
	return sb.String()
}

func paragraphStartPos(doc *Node, index int) int {
	pos := 0
	for i := range index {
		pos += doc.Child(i).NodeSize()
	}
	return pos + 1
}

func assertBlockPositionsMatchDoc(t *testing.T, v *rv, doc *Node) {
	t.Helper()
	var want []struct {
		node *Node
		pos  int
	}
	doc.Descendants(func(n *Node, pos int, _ *Node, _ int) bool {
		if n.IsTextblock() {
			want = append(want, struct {
				node *Node
				pos  int
			}{n, pos})
			return false
		}
		return true
	})
	if len(v.textblocks) != len(want) {
		t.Fatalf("textblocks count = %d, want %d", len(v.textblocks), len(want))
	}
	for i, w := range want {
		b := v.textblocks[i]
		if b.nowNode != w.node {
			t.Fatalf("textblock %d node mismatch", i)
		}
		if b.pos != w.pos {
			t.Fatalf("textblock %d pos = %d, want %d", i, b.pos, w.pos)
		}
	}
}

func TestReconcileBuildTextCountIsO1(t *testing.T) {
	const count = 1000
	s, err := NewSession(SessionConfig{
		Extensions: StarterKit(StarterOptions{}),
		Markdown:   makeLargeMarkdown(count),
	})
	if err != nil {
		t.Fatal(err)
	}
	var ref Ref
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return View{Editor: s, Ref: &ref, AutoFocus: true, Style: core.Style{Width: core.Pt(600), Height: core.Pt(400)}}
	}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
	app.Settle()

	if ref.v.buildTextCount != count {
		t.Fatalf("initial buildTextCount = %d, want %d", ref.v.buildTextCount, count)
	}

	// Selection-only moves should trigger 0 buildText calls.
	for _, idx := range []int{0, 500, 999} {
		before := ref.v.buildTextCount
		app.Post(func() {
			pos := paragraphStartPos(s.State().Doc, idx) + 5
			s.Dispatch(s.State().Tr().SetSelection(TextSelectionAt(s.State().Doc, pos, pos)))
		})
		app.Settle()
		if delta := ref.v.buildTextCount - before; delta != 0 {
			t.Fatalf("selection move to paragraph %d triggered %d buildText calls, want 0", idx, delta)
		}
	}

	// Single-character typing at start (shifts 999 blocks), middle, and end
	// must each invoke buildText exactly once.
	for _, idx := range []int{0, 500, 999} {
		app.Post(func() {
			pos := paragraphStartPos(s.State().Doc, idx) + 5
			s.Dispatch(s.State().Tr().SetSelection(TextSelectionAt(s.State().Doc, pos, pos)).ScrollIntoView())
		})
		app.Settle()

		before := ref.v.buildTextCount
		app.Type("role:textbox", "Z")
		if delta := ref.v.buildTextCount - before; delta != 1 {
			t.Fatalf("typing in paragraph %d triggered %d buildText calls, want 1", idx, delta)
		}
		assertBlockPositionsMatchDoc(t, ref.v, s.State().Doc)
	}
}

func TestReconcileDecorationsAndComposition(t *testing.T) {
	var activeDecos []Decoration
	decoPlugin := &Plugin{
		Key: "test-decos",
		Decorations: func(*State) []Decoration {
			return activeDecos
		},
	}
	exts := append(StarterKit(StarterOptions{}), Extension{
		Name: "test-decos",
		Plugins: func(*Schema) []*Plugin {
			return []*Plugin{decoPlugin}
		},
	})
	md := "para zero\n\npara one\n\npara two\n\npara three\n\n> quoted text\n\n---\n\npara last\n"
	s, err := NewSession(SessionConfig{Extensions: exts, Markdown: md})
	if err != nil {
		t.Fatal(err)
	}
	var ref Ref
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return View{Editor: s, Ref: &ref, AutoFocus: true, Style: core.Style{Width: core.Pt(600), Height: core.Pt(400)}}
	}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
	app.Settle()

	p1Start := paragraphStartPos(s.State().Doc, 1)
	p2Start := paragraphStartPos(s.State().Doc, 2)
	p3NodePos := paragraphStartPos(s.State().Doc, 3) - 1

	// Add a cross-block inline decoration covering paragraph 1 and paragraph 2,
	// a keyed widget in paragraph 2, and a node decoration on paragraph 3.
	activeDecos = []Decoration{
		{From: p1Start + 2, To: p2Start + 4, Class: "hl"},
		{From: p2Start + 1, To: p2Start + 1, Key: "pin", Class: "pin-cls", Widget: func(*core.Scope) core.Node {
			return core.View{TestID: "pin-widget", Style: core.Style{Width: core.Pt(10), Height: core.Pt(10)}}
		}},
		{From: p3NodePos, To: p3NodePos + s.State().Doc.Child(3).NodeSize(), Node: true, Class: "node-hi"},
	}
	before := ref.v.buildTextCount
	app.Post(func() {
		s.Dispatch(s.State().Tr().SetSelection(TextSelectionAt(s.State().Doc, p1Start, p1Start)))
	})
	app.Settle()
	// Only paragraphs 1 and 2 have inline/widget decos.
	if delta := ref.v.buildTextCount - before; delta != 2 {
		t.Fatalf("adding decos on 2 paragraphs triggered %d buildText calls, want 2", delta)
	}
	hasClass := func(b *block, cls string) bool {
		for _, p := range b.pieces {
			for _, c := range p.classes {
				if c == cls {
					return true
				}
			}
		}
		return false
	}
	if !hasClass(ref.v.textblocks[1], "hl") || !hasClass(ref.v.textblocks[2], "hl") {
		t.Fatalf("expected inline decoration class 'hl' on paragraphs 1 and 2")
	}
	if got := ref.v.textblocks[3].decoClass.GetUntracked(); got != "node-hi" {
		t.Fatalf("paragraph 3 node decoClass = %q, want %q", got, "node-hi")
	}

	// Typing in paragraph 0 shifts paragraph 1, 2, 3 positions by +1;
	// update decorations to follow by +1 so relative offsets stay identical.
	app.Post(func() {
		pos := paragraphStartPos(s.State().Doc, 0) + 2
		s.Dispatch(s.State().Tr().SetSelection(TextSelectionAt(s.State().Doc, pos, pos)))
	})
	app.Settle()
	for i := range activeDecos {
		activeDecos[i].From++
		activeDecos[i].To++
	}
	before = ref.v.buildTextCount
	app.Type("role:textbox", "X")
	if delta := ref.v.buildTextCount - before; delta != 1 {
		t.Fatalf("typing in paragraph 0 with shifted decos triggered %d buildText calls, want 1", delta)
	}
	if got := ref.v.textblocks[3].decoClass.GetUntracked(); got != "node-hi" {
		t.Fatalf("paragraph 3 node decoClass after shift = %q, want %q", got, "node-hi")
	}

	// Clearing all decorations rebuilds only paragraphs 1 and 2 and clears paragraph 3's node deco.
	activeDecos = nil
	before = ref.v.buildTextCount
	app.Post(func() {
		pos := paragraphStartPos(s.State().Doc, 0) + 1
		s.Dispatch(s.State().Tr().SetSelection(TextSelectionAt(s.State().Doc, pos, pos)))
	})
	app.Settle()
	if delta := ref.v.buildTextCount - before; delta != 2 {
		t.Fatalf("clearing decos on 2 paragraphs triggered %d buildText calls, want 2", delta)
	}
	if hasClass(ref.v.textblocks[1], "hl") || hasClass(ref.v.textblocks[2], "hl") {
		t.Fatalf("inline decoration class 'hl' was not cleared")
	}
	if got := ref.v.textblocks[3].decoClass.GetUntracked(); got != "" {
		t.Fatalf("paragraph 3 node decoClass after clear = %q, want empty", got)
	}

	// Composition inside a nested container (blockquote > paragraph) must clear
	// cleanly even if selection jumps out of the container when composition ends.
	quoteBlock := ref.v.textblocks[4]
	quotePos := quoteBlock.pos + 2
	app.Post(func() {
		s.Dispatch(s.State().Tr().SetSelection(TextSelectionAt(s.State().Doc, quotePos, quotePos)))
		ref.v.setComposing("nihao")
	})
	app.Settle()
	hasComp := func(b *block) bool {
		for _, p := range b.pieces {
			if p.composition {
				return true
			}
		}
		return false
	}
	if !hasComp(quoteBlock) {
		t.Fatalf("expected composition piece inside blockquote paragraph")
	}
	app.Post(func() {
		ref.v.composing.Set("")
		s.Dispatch(s.State().Tr().SetSelection(TextSelectionAt(s.State().Doc, 1, 1)))
	})
	app.Settle()
	if hasComp(quoteBlock) {
		t.Fatalf("stale composition piece remained inside blockquote paragraph")
	}

	// NodeSelection on horizontalRule toggles block.selected signal cleanly.
	hrBlock := ref.v.leaves[0]
	app.Post(func() {
		s.Dispatch(s.State().Tr().SetSelection(NodeSelectionAt(s.State().Doc, hrBlock.pos)))
	})
	app.Settle()
	if !hrBlock.selected.GetUntracked() {
		t.Fatalf("expected horizontalRule block.selected to be true")
	}
	app.Post(func() {
		s.Dispatch(s.State().Tr().SetSelection(TextSelectionAt(s.State().Doc, 1, 1)))
	})
	app.Settle()
	if hrBlock.selected.GetUntracked() {
		t.Fatalf("expected horizontalRule block.selected to be false after deselecting")
	}
}

func TestReconcileContainerSubtreePruningAndDuplicateNodes(t *testing.T) {
	exts := append(StarterKit(StarterOptions{}), TableKit(TableOptions{}))
	md := "head\n\n> quote one\n>\n> quote two\n\n- item a\n- item b\n\n| c1 | c2 |\n| --- | --- |\n| c3 | c4 |\n\ntail\n"
	s, err := NewSession(SessionConfig{Extensions: exts, Markdown: md})
	if err != nil {
		t.Fatal(err)
	}
	var ref Ref
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return View{Editor: s, Ref: &ref, AutoFocus: true, Style: core.Style{Width: core.Pt(600), Height: core.Pt(400)}}
	}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
	app.Settle()

	// Edit paragraph 0 before blockquote, bulletList, and table:
	// only paragraph 0 should call buildText, yet every descendant block pos must shift by +1.
	app.Post(func() {
		s.Dispatch(s.State().Tr().SetSelection(TextSelectionAt(s.State().Doc, 2, 2)))
	})
	app.Settle()
	before := ref.v.buildTextCount
	app.Type("role:textbox", "!")
	if delta := ref.v.buildTextCount - before; delta != 1 {
		t.Fatalf("typing before nested containers triggered %d buildText calls, want 1", delta)
	}
	assertBlockPositionsMatchDoc(t, ref.v, s.State().Doc)

	// Duplicate identical *Node pointers inserted/reordered/deleted in the same parent.
	app.Post(func() {
		schema := s.State().Schema
		shared := schema.Nodes["paragraph"].Create(nil, FragmentFrom(schema.Text("dup")), nil)
		other := schema.Nodes["paragraph"].Create(nil, FragmentFrom(schema.Text("mid")), nil)
		tr := s.State().Tr().ReplaceWith(0, s.State().Doc.Content.Size, shared, other, shared, shared)
		s.Dispatch(tr)
	})
	app.Settle()
	assertBlockPositionsMatchDoc(t, ref.v, s.State().Doc)
	idsBefore := []int{ref.v.textblocks[0].id, ref.v.textblocks[1].id, ref.v.textblocks[2].id, ref.v.textblocks[3].id}

	// Delete the first duplicate and move `other` to the end.
	app.Post(func() {
		doc := s.State().Doc
		shared := doc.Child(0)
		other := doc.Child(1)
		tr := s.State().Tr().ReplaceWith(0, doc.Content.Size, shared, shared, other)
		s.Dispatch(tr)
	})
	app.Settle()
	assertBlockPositionsMatchDoc(t, ref.v, s.State().Doc)
	if ref.v.textblocks[2].id != idsBefore[1] {
		t.Fatalf("reordered unique block got new id %d, want preserved id %d", ref.v.textblocks[2].id, idsBefore[1])
	}
}

func TestScopedSinkWindowAndCrossBlockEditing(t *testing.T) {
	const count = 100
	var sb strings.Builder
	for i := range count {
		if i > 0 {
			sb.WriteString("\n\n")
		}
		fmt.Fprintf(&sb, "p%04d", i)
	}
	sb.WriteByte('\n')

	s, err := NewSession(SessionConfig{
		Extensions: StarterKit(StarterOptions{}),
		Markdown:   sb.String(),
	})
	if err != nil {
		t.Fatal(err)
	}
	var ref Ref
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return View{Editor: s, Ref: &ref, AutoFocus: true, Style: core.Style{Width: core.Pt(600), Height: core.Pt(400)}}
	}, nsgotest.Environment(core.Environment{OS: core.OSIOS, Idiom: core.IdiomPhone}))
	app.Settle()

	// Move caret to paragraph 50: sink window must hold only [p0049, p0050, p0051].
	p50 := paragraphStartPos(s.State().Doc, 50)
	app.Post(func() {
		s.Dispatch(s.State().Tr().SetSelection(TextSelectionAt(s.State().Doc, p50+5, p50+5)).ScrollIntoView())
	})
	app.Settle()

	if len(ref.v.sinkBlocks) != 3 {
		t.Fatalf("len(sinkBlocks) = %d, want 3", len(ref.v.sinkBlocks))
	}
	if want := "p0049\u2029p0050\u2029p0051"; ref.v.sinkText != want {
		t.Fatalf("sinkText = %q, want %q", ref.v.sinkText, want)
	}
	if wantSel := (core.TextRange{Start: 11, End: 11}); ref.v.sinkSel != wantSel {
		t.Fatalf("sinkSel = %v, want %v", ref.v.sinkSel, wantSel)
	}

	// Typing keeps sink alive without resetting and updates only p0050.
	app.Type("role:textbox", "X")
	if got := s.State().Doc.Child(50).TextContent(); got != "p0050X" {
		t.Fatalf("paragraph 50 = %q, want p0050X", got)
	}
	if want := "p0049\u2029p0050X\u2029p0051"; ref.v.sinkText != want || ref.v.typed != want {
		t.Fatalf("sink after typing: sinkText=%q typed=%q, want %q", ref.v.sinkText, ref.v.typed, want)
	}

	// Collaborator edit in paragraph 0 shifts p0050's document pos, but must keep
	// the local sink text intact and remap sinkBlocks so typing still lands in p0050.
	app.Post(func() {
		s.Dispatch(s.State().Tr().InsertText("!", 1, 1))
	})
	app.Settle()
	if want := "p0049\u2029p0050X\u2029p0051"; ref.v.sinkText != want || ref.v.typed != want {
		t.Fatalf("collaborator edit in p0000 changed p0050 sink: %q", ref.v.sinkText)
	}
	app.Type("role:textbox", "Y")
	if got := s.State().Doc.Child(50).TextContent(); got != "p0050XY" {
		t.Fatalf("paragraph 50 after collaborator shift + type = %q, want p0050XY", got)
	}

	// Cross-block Backspace at the start of paragraph 50 joins it into paragraph 49.
	app.Post(func() {
		p50Now := paragraphStartPos(s.State().Doc, 50)
		s.Dispatch(s.State().Tr().SetSelection(TextSelectionAt(s.State().Doc, p50Now, p50Now)))
	})
	app.Settle()
	// Simulate native input deleting the paragraph break before p0050XY.
	app.Post(func() {
		ref.v.sinkChanged("p0049p0050XY\u2029p0051")
	})
	app.Settle()
	if got := s.State().Doc.Child(49).TextContent(); got != "p0049p0050XY" {
		t.Fatalf("after cross-block Backspace, paragraph 49 = %q, want p0049p0050XY", got)
	}
	if want := "p0048\u2029p0049p0050XY\u2029p0051"; ref.v.sinkText != want {
		t.Fatalf("re-centered sinkText after join = %q, want %q", ref.v.sinkText, want)
	}

	// Cross-block forward Delete at the end of merged paragraph 49 joins paragraph 50 (p0051).
	app.Post(func() {
		p49End := paragraphStartPos(s.State().Doc, 49) + s.State().Doc.Child(49).Content.Size
		s.Dispatch(s.State().Tr().SetSelection(TextSelectionAt(s.State().Doc, p49End, p49End)))
	})
	app.Settle()
	app.Post(func() {
		ref.v.sinkChanged("p0048\u2029p0049p0050XYp0051")
	})
	app.Settle()
	if got := s.State().Doc.Child(49).TextContent(); got != "p0049p0050XYp0051" {
		t.Fatalf("after cross-block Delete, paragraph 49 = %q, want p0049p0050XYp0051", got)
	}

	// Block split (Enter) and Undo/Redo keep the sink window in sync.
	app.Post(func() {
		p49Mid := paragraphStartPos(s.State().Doc, 49) + 5
		s.Dispatch(s.State().Tr().SetSelection(TextSelectionAt(s.State().Doc, p49Mid, p49Mid)))
		s.HandleKey("Enter")
	})
	app.Settle()
	if got := s.State().Doc.Child(49).TextContent(); got != "p0049" {
		t.Fatalf("after Enter split, paragraph 49 = %q, want p0049", got)
	}
	if got := s.State().Doc.Child(50).TextContent(); got != "p0050XYp0051" {
		t.Fatalf("after Enter split, paragraph 50 = %q, want p0050XYp0051", got)
	}
	if want := "p0049\u2029p0050XYp0051\u2029p0052"; ref.v.sinkText != want {
		t.Fatalf("sinkText after split = %q, want %q", ref.v.sinkText, want)
	}
	app.Post(func() { s.Run(Undo) })
	app.Settle()
	if got := s.State().Doc.Child(49).TextContent(); got != "p0049p0050XYp0051" {
		t.Fatalf("after Undo, paragraph 49 = %q, want p0049p0050XYp0051", got)
	}

	// Stale queued sinkMoved across window re-centering must be ignored.
	app.Post(func() {
		p60 := paragraphStartPos(s.State().Doc, 60)
		s.Dispatch(s.State().Tr().SetSelection(TextSelectionAt(s.State().Doc, p60+2, p60+2)))
	})
	app.Settle()
	p10 := paragraphStartPos(s.State().Doc, 10) + 3
	app.Post(func() {
		// Queue a sinkMoved for the p60 window, then move selection to p10
		// before the posted callback executes.
		ref.v.sinkMoved(core.TextRange{Start: 1, End: 1})
		s.Dispatch(s.State().Tr().SetSelection(TextSelectionAt(s.State().Doc, p10, p10)))
	})
	app.Settle()
	if got := s.State().Selection.Head(); got != p10 {
		t.Fatalf("stale sinkMoved after window re-center overwrote head: got %d, want %d", got, p10)
	}

	// Multi-block selection and Select All replace cleanly via typing.
	app.Post(func() {
		s.Dispatch(s.State().Tr().SetSelection(NewAllSelection(s.State().Doc)).ScrollIntoView())
	})
	app.Settle()
	if ref.v.held || ref.v.typed != "" {
		t.Fatalf("Select All should leave sink unheld and empty, got held=%v typed=%q", ref.v.held, ref.v.typed)
	}
	app.Type("role:textbox", "fresh")
	if got := s.Text(); got != "fresh" {
		t.Fatalf("after Select All + type, doc = %q, want fresh", got)
	}
	if !ref.v.held || ref.v.sinkText != "fresh" {
		t.Fatalf("sink after Select All + type: held=%v sinkText=%q", ref.v.held, ref.v.sinkText)
	}
}

func TestScopedSinkNestedNeighborsAndWindowsSeparator(t *testing.T) {
	exts := append(StarterKit(StarterOptions{}), TableKit(TableOptions{}))
	md := "before\n\n---\n\n> - list item\n\n| cell1 | cell2 |\n| --- | --- |\n| cell3 | cell4 |\n"
	s, err := NewSession(SessionConfig{Extensions: exts, Markdown: md})
	if err != nil {
		t.Fatal(err)
	}
	var ref Ref
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return View{Editor: s, Ref: &ref, AutoFocus: true, Style: core.Style{Width: core.Pt(600), Height: core.Pt(400)}}
	}, nsgotest.Environment(core.Environment{OS: core.OSWindows, Idiom: core.IdiomDesktop}))
	app.Settle()

	// Find "list item" textblock inside blockquote > bulletList > listItem > paragraph.
	var listItemPos int
	for _, b := range ref.v.textblocks {
		if b.nowNode.TextContent() == "list item" {
			listItemPos = b.pos + 1
			break
		}
	}
	if listItemPos == 0 {
		t.Fatal("could not find list item textblock")
	}
	app.Post(func() {
		s.Dispatch(s.State().Tr().SetSelection(TextSelectionAt(s.State().Doc, listItemPos, listItemPos)))
	})
	app.Settle()

	// Previous textblock skips horizontalRule -> "before";
	// next textblock descends into table -> "cell1";
	// Windows uses space separator instead of \u2029.
	if want := "before list item cell1"; ref.v.sinkText != want {
		t.Fatalf("Windows nested sinkText = %q, want %q", ref.v.sinkText, want)
	}
	if wantSel := (core.TextRange{Start: 7, End: 7}); ref.v.sinkSel != wantSel {
		t.Fatalf("Windows nested sinkSel = %v, want %v", ref.v.sinkSel, wantSel)
	}
}

func BenchmarkRichEditorType1000Paragraphs(b *testing.B) {
	const count = 1000
	md := makeLargeMarkdown(count)

	runCase := func(b *testing.B, paraIdx int, withDecos bool) {
		exts := StarterKit(StarterOptions{})
		if withDecos {
			p := &Plugin{
				Key: "bench-decos",
				Init: func(st *State) any {
					// Place 200 inline decorations across untouched paragraphs.
					var decos []Decoration
					for i := 0; i < count; i += 5 {
						if i == paraIdx {
							continue
						}
						stPos := paragraphStartPos(st.Doc, i)
						decos = append(decos, Decoration{From: stPos + 1, To: stPos + 8, Class: "hl"})
					}
					return decos
				},
				Apply: func(tr *Transaction, val any, _, _ *State) any {
					prev := val.([]Decoration)
					if !tr.DocChanged() {
						return prev
					}
					next := make([]Decoration, len(prev))
					for i, d := range prev {
						d.From = tr.Mapping.Map(d.From, 1)
						d.To = tr.Mapping.Map(d.To, -1)
						next[i] = d
					}
					return next
				},
				Decorations: func(st *State) []Decoration {
					decos, _ := st.PluginState("bench-decos").([]Decoration)
					return decos
				},
			}
			exts = append(exts, Extension{
				Name:    "bench-decos",
				Plugins: func(*Schema) []*Plugin { return []*Plugin{p} },
			})
		}
		s, err := NewSession(SessionConfig{Extensions: exts, Markdown: md})
		if err != nil {
			b.Fatal(err)
		}
		var ref Ref
		app := nsgotest.Start(b, func(*core.Scope) core.Node {
			return View{Editor: s, Ref: &ref, AutoFocus: true, Style: core.Style{Width: core.Pt(600), Height: core.Pt(400)}}
		}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
		app.Settle()

		pos := paragraphStartPos(s.State().Doc, paraIdx) + 10
		app.Post(func() {
			s.Dispatch(s.State().Tr().SetSelection(TextSelectionAt(s.State().Doc, pos, pos)).ScrollIntoView())
		})
		app.Settle()

		baseSink := ref.v.sinkText
		caret := ref.v.sinkSel.Start
		insertedSink := baseSink[:byteAt(baseSink, caret)] + "a" + baseSink[byteAt(baseSink, caret):]

		b.ReportAllocs()
		app.Post(func() {
			b.ResetTimer()
			for i := range b.N {
				target := insertedSink
				if i%2 == 1 {
					target = baseSink
				}
				ref.v.sinkChanged(target)
			}
			b.StopTimer()
		})
		app.Settle()
	}

	b.Run("Middle", func(b *testing.B) { runCase(b, 500, false) })
	b.Run("Start", func(b *testing.B) { runCase(b, 0, false) })
	b.Run("End", func(b *testing.B) { runCase(b, 999, false) })
	b.Run("With200Decos", func(b *testing.B) { runCase(b, 500, true) })
}
