package textview_test

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base/textview"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestTextViewStreamsTableRowsAndCellsInPlace(t *testing.T) {
	const initial = "Intro\n\n| Name | Role | Notes |\n| :--- | :---: | ---: |\n| Alpha | Lead | First row |\n| Beta | Dev | Growing"
	var md *core.Signal[string]
	var selection core.TextSelection
	var actionRows int
	var traceBuf bytes.Buffer
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		md = core.NewSignal(cx, initial)
		return textview.TextView{
			TestID:          "report",
			MarkdownFunc:    md.Get,
			Options:         textview.Options{Streaming: true},
			Selectable:      true,
			OnTextSelection: func(s core.TextSelection) { selection = s },
			StreamingCaret:  core.View{TestID: "caret", Style: core.Style{Width: core.Pt(6), Height: core.Pt(12)}},
			RenderTableActions: func(_ *core.Scope, tbl textview.Table) core.Node {
				actionRows = len(tbl.Rows)
				return core.Text{TestID: "tbl-action", Content: fmt.Sprintf("rows:%d", len(tbl.Rows))}
			},
		}
	}, nsgotest.Offscreen(), nsgotest.Trace(&traceBuf))

	headCell := app.Find("text:Name")
	row1Cell := app.Find("text:Alpha")
	row1Note := app.Find("text:First row")
	row2Name := app.Find("text:Beta")
	row2Note := app.Find("text:/^Growing/")
	grid := row1Cell.Parent

	assertKept := func(label string, want *nsgotest.View, selector string) {
		t.Helper()
		got := app.Find(selector)
		if got != want || got.ID != want.ID {
			t.Fatalf("%s remounted: %p(id=%d) -> %p(id=%d)", label, want, want.ID, got, got.ID)
		}
	}
	assertCaretIn := func(cell *nsgotest.View) {
		t.Helper()
		carets := app.Query("id:caret")
		if len(carets) != 1 || carets[0].Parent.Parent != cell {
			t.Fatalf("want one caret in %q, got %d carets\n%s", cell.Text, len(carets), app.Dump())
		}
	}
	assertCaretIn(row2Note)
	if actionRows != 2 {
		t.Fatalf("initial action rows = %d, want 2", actionRows)
	}

	// Continue text in the active cell: no views created or removed, prior rows stay mounted.
	traceBuf.Reset()
	continued := initial + " text"
	app.Post(func() { md.Set(continued) })
	app.Settle()

	assertKept("head", headCell, "text:Name")
	assertKept("row1", row1Cell, "text:Alpha")
	assertKept("row1 note", row1Note, "text:First row")
	assertKept("row2 name", row2Name, "text:Beta")
	assertKept("row2 note", row2Note, "text:/^Growing text/")
	if row1Cell.Parent != grid {
		t.Fatal("table grid remounted during cell continuation")
	}
	assertCaretIn(row2Note)

	// Append a new row: existing rows stay mounted, caret moves to the new last cell, actions update.
	appended := continued + " |\n| Gamma | QA | Third row"
	app.Post(func() { md.Set(appended) })
	app.Settle()

	assertKept("head", headCell, "text:Name")
	assertKept("row1", row1Cell, "text:Alpha")
	assertKept("row1 note", row1Note, "text:First row")
	assertKept("row2 name", row2Name, "text:Beta")
	assertKept("row2 note", row2Note, "text:Growing text")
	row3Note := app.Find("text:/^Third row/")
	assertCaretIn(row3Note)
	if actionRows != 3 {
		t.Fatalf("updated action rows = %d, want 3", actionRows)
	}
	app.Find("text:rows:3")

	// Multi-cell text selection still serializes as a Markdown/HTML table with alignments.
	app.SelectTextRange("id:report", "text:Name", 0, "text:/^Third row/", len("Third row"))
	if !strings.Contains(selection.Markdown, "| Name | Role | Notes |") || !strings.Contains(selection.Markdown, "| Gamma | QA | Third row |") {
		t.Errorf("selection lost table structure: %q", selection.Markdown)
	}
	if !strings.Contains(selection.HTML, "<table>") || !strings.Contains(selection.HTML, "text-align:right") {
		t.Errorf("selection lost table HTML/alignment: %q", selection.HTML)
	}

	// Stream a paragraph after the table: table cells stay mounted and caret moves out.
	after := appended + " |\n\nAfter table"
	app.Post(func() { md.Set(after) })
	app.Settle()
	assertKept("row1", row1Cell, "text:Alpha")
	assertKept("row3 note", row3Note, "text:Third row")
	assertCaretIn(app.Find("text:/^After table/"))

	// Shrink table back to 2 rows: removed row unmounts while remaining rows stay mounted.
	app.Post(func() { md.Set(continued) })
	app.Settle()
	assertKept("row1", row1Cell, "text:Alpha")
	assertKept("row2 note", row2Note, "text:/^Growing text/")
	if app.Exists("text:Gamma") {
		t.Fatal("removed table row stayed mounted")
	}
	assertCaretIn(row2Note)
}

func TestTextViewTableStreamingTraceAndFade(t *testing.T) {
	// 7x10 table matching a large streaming report workload.
	var sb strings.Builder
	sb.WriteString("| C1 | C2 | C3 | C4 | C5 | C6 | C7 |\n")
	sb.WriteString("| --- | --- | --- | --- | --- | --- | --- |\n")
	for r := 1; r <= 8; r++ {
		fmt.Fprintf(&sb, "| Row%d | Long cell content for column two %d | Medium col three %d | Detailed notes in column four %d | Score %d | Extra info six %d | Summary text for seventh column row %d |\n",
			r, r, r, r, r*10, r, r)
	}
	row9Base := "| Row9 | Long cell content for column two 9 | Medium col three 9 | Detailed notes in column four 9 | Score 90 | Extra info six 9 | Summary text for seventh column"
	initial := sb.String() + row9Base

	var traceBuf bytes.Buffer
	var md *core.Signal[string]
	clock := core.NewManualClock(time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC))
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		md = core.NewSignal(cx, initial)
		return textview.TextView{
			MarkdownFunc: md.Get,
			Options:      textview.Options{Streaming: true},
			FadeIn:       200 * time.Millisecond,
		}
	}, nsgotest.Offscreen(), nsgotest.Clock(clock), nsgotest.Trace(&traceBuf))

	app.Advance(25 * time.Millisecond)
	row1 := app.Find("text:Row1")
	traceBuf.Reset()

	app.Post(func() { md.Set(initial + " tail") })
	app.Settle()

	if got := app.Find("text:Row1"); got != row1 || got.ID != row1.ID {
		t.Fatalf("row1 remounted on row9 +4ch: %d -> %d", row1.ID, got.ID)
	}
	var creates, removes int
	for ln := range strings.SplitSeq(traceBuf.String(), "\n") {
		f := strings.Fields(ln)
		if len(f) == 0 {
			continue
		}
		switch f[0] {
		case "create":
			creates++
		case "remove":
			removes++
		}
	}
	if creates != 0 || removes != 0 {
		t.Fatalf("streaming cell continuation recreated views: create=%d remove=%d\n%s", creates, removes, traceBuf.String())
	}
	// Advance fade frames to completion without remounting.
	for range 20 {
		app.Advance(25 * time.Millisecond)
	}
	if got := app.Find("text:Row1"); got != row1 {
		t.Fatal("fade frame remounted row1")
	}
}

func TestTextViewStreamsTableUpdatesColumnTracksOnFontSizeChange(t *testing.T) {
	const initial = "| ColOneHeader20Chars! | ColTwoHeader20Chars! |\n| --- | --- |\n| AlphaValueTwentyChar | BetaValueTwentyChars |"
	var md *core.Signal[string]
	var fontSize *core.Signal[core.Points]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		md = core.NewSignal(cx, initial)
		fontSize = core.NewSignal(cx, core.Points(10))
		return core.View{
			Style: core.Style{Width: core.Pt(120)},
			Children: []core.Node{
				textview.TextView{
					MarkdownFunc: md.Get,
					Options:      textview.Options{Streaming: true},
					StyleOf: func(p textview.Part) core.Style {
						if p == textview.PartTableCell {
							return core.Style{FontSize: fontSize.Get()}
						}
						return core.Style{}
					},
				},
			},
		}
	}, nsgotest.Offscreen())

	head1 := app.Find("text:ColOneHeader20Chars!")
	row1 := app.Find("text:AlphaValueTwentyChar")
	grid := row1.Parent
	if got := grid.Frame.Size.Width; got != 200 {
		t.Fatalf("initial grid width at 10pt = %v, want 200", got)
	}

	// Grow PartTableCell font size from 10pt to 20pt and stream a short row:
	// column track floors must recompute (200pt -> 400pt) while mounted views stay in place.
	app.Post(func() {
		fontSize.Set(20)
		md.Set(initial + "\n| x | y |")
	})
	app.Settle()

	if got := app.Find("text:ColOneHeader20Chars!"); got != head1 || got.ID != head1.ID {
		t.Fatalf("header cell remounted on font size change: %d -> %d", head1.ID, got.ID)
	}
	if got := app.Find("text:AlphaValueTwentyChar"); got != row1 || got.ID != row1.ID {
		t.Fatalf("row1 cell remounted on font size change: %d -> %d", row1.ID, got.ID)
	}
	if row1.Parent != grid {
		t.Fatal("table grid remounted on font size change")
	}
	if got := grid.Frame.Size.Width; got != 400 {
		t.Fatalf("updated grid width at 20pt = %v, want 400", got)
	}

	// Resetting font size to 0 falls back to core.DefaultFontSize without remounting.
	app.Post(func() { fontSize.Set(0) })
	app.Settle()
	if got := app.Find("text:AlphaValueTwentyChar"); got != row1 || got.ID != row1.ID {
		t.Fatalf("row1 cell remounted on default font size fallback: %d -> %d", row1.ID, got.ID)
	}
	wantDefault := 20 * core.DefaultFontSize
	if got := grid.Frame.Size.Width; got != wantDefault {
		t.Fatalf("default font size grid width = %v, want %v", got, wantDefault)
	}
}
