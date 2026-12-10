package textview_test

import (
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/base/textview"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestTextViewStreamsNestedListItemsInPlace(t *testing.T) {
	const initial = "> - Completed outer\n> - Active outer\n>   - Completed middle\n>   - Active middle\n>\n>     7. Completed inner\n>     8. Current"
	var md *core.Signal[string]
	var selection core.TextSelection
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		md = core.NewSignal(cx, initial)
		return textview.TextView{
			TestID:          "report",
			MarkdownFunc:    md.Get,
			Options:         textview.Options{Streaming: true},
			Selectable:      true,
			OnTextSelection: func(s core.TextSelection) { selection = s },
			StreamingCaret:  core.View{TestID: "caret", Style: core.Style{Width: core.Pt(6), Height: core.Pt(12)}},
		}
	}, nsgotest.Offscreen())

	type mountedItem struct{ text, row *nsgotest.View }
	findItem := func(label string) mountedItem {
		v := app.Find("text:/^" + label + "/")
		return mountedItem{v, v.Parent.Parent}
	}
	resident := map[string]mountedItem{}
	for _, label := range []string{"Completed outer", "Active outer", "Completed middle", "Active middle", "Completed inner", "Current"} {
		resident[label] = findItem(label)
	}
	update := func(next, tail string) {
		t.Helper()
		app.Post(func() { md.Set(next) })
		app.Settle()
		for label, want := range resident {
			got := findItem(label)
			if got != want || got.text.ID != want.text.ID || got.row.ID != want.row.ID {
				t.Errorf("%q was remounted: text %d → %d, row %d → %d", label, want.text.ID, got.text.ID, want.row.ID, got.row.ID)
			}
		}
		carets := app.Query("id:caret")
		if len(carets) != 1 || carets[0].Parent.Parent != findItem(tail).text {
			t.Fatalf("want one caret at %q, got %d carets\n%s", tail, len(carets), app.Dump())
		}
	}

	continued := initial + " text continues"
	update(continued, "Current text continues")
	app.Find("text:7.")
	app.Find("text:8.")

	unchecked := continued + "\n>     9. [ ] Check item"
	update(unchecked, "Check item")
	if app.Find("role:checkbox").Props.Checked {
		t.Fatal("new task is checked")
	}
	resident["Check item"] = findItem("Check item")

	checked := continued + "\n>     9. [x] Check item"
	update(checked, "Check item")
	if !app.Find("role:checkbox").Props.Checked {
		t.Fatal("updated task is unchecked")
	}
	app.Find("text:✓")

	appended := checked + "\n>     10. Last item"
	update(appended, "Last item")
	app.Find("text:10.")
	app.SelectTextRange("id:report", "text:Check item", 0, "text:/^Last item/", len("Last item"))
	if !strings.Contains(selection.Markdown, "- [x] Check item") || !strings.Contains(selection.Markdown, "10. Last item") {
		t.Errorf("selection lost task state or numbering: %q", selection.Markdown)
	}

	resident["Last item"] = findItem("Last item")
	update(appended+"\n\nAfter list", "After list")
	delete(resident, "Last item")
	update(checked, "Check item")
	if app.Exists("text:/^Last item/") {
		t.Fatal("removed list item stayed mounted")
	}
}

func TestTextViewStreamsTightToLooseListInPlace(t *testing.T) {
	const initial = "- First ![icon](https://example.com/a.png)\n- Second"
	var md *core.Signal[string]
	var selection core.TextSelection
	renderImages := 0
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		md = core.NewSignal(cx, initial)
		return textview.TextView{
			TestID:          "report",
			MarkdownFunc:    md.Get,
			Options:         textview.Options{Streaming: true},
			Selectable:      true,
			OnTextSelection: func(s core.TextSelection) { selection = s },
			RenderImage: func(_ *core.Scope, img textview.Image) core.Node {
				renderImages++
				return core.View{TestID: "img", Style: core.Style{Width: core.Pt(16), Height: core.Pt(16)}}
			},
			StreamingCaret: core.View{TestID: "caret", Style: core.Style{Width: core.Pt(6), Height: core.Pt(12)}},
		}
	}, nsgotest.Offscreen())

	firstText := app.Find("text:/^First/")
	secondText := app.Find("text:/^Second/")
	imgView := app.Find("id:img")
	if renderImages != 1 {
		t.Fatalf("initial RenderImage calls = %d, want 1", renderImages)
	}

	app.SelectTextRange("id:report", "text:/^First/", 0, "text:/^Second/", len("Second"))
	if strings.Contains(selection.Markdown, "\n\n") || !strings.Contains(selection.HTML, "<li>Second</li>") {
		t.Fatalf("tight list selection unexpectedly loose: md=%q html=%q", selection.Markdown, selection.HTML)
	}

	// Appending an item after a blank line flips List.Loose from false to true.
	app.Post(func() { md.Set(initial + "\n\n- Third") })
	app.Settle()

	if got := app.Find("text:/^First/"); got != firstText || got.ID != firstText.ID {
		t.Fatalf("first item text remounted on tight->loose transition: %d -> %d", firstText.ID, got.ID)
	}
	if got := app.Find("text:/^Second/"); got != secondText || got.ID != secondText.ID {
		t.Fatalf("second item text remounted on tight->loose transition: %d -> %d", secondText.ID, got.ID)
	}
	if got := app.Find("id:img"); got != imgView || got.ID != imgView.ID {
		t.Fatalf("inline image remounted on tight->loose transition: %d -> %d", imgView.ID, got.ID)
	}
	if renderImages != 1 {
		t.Fatalf("RenderImage called again on tight->loose transition: %d, want 1", renderImages)
	}
	carets := app.Query("id:caret")
	if len(carets) != 1 || carets[0].Parent.Parent != app.Find("text:/^Third/") {
		t.Fatalf("want one caret at Third, got %d\n%s", len(carets), app.Dump())
	}

	app.SelectTextRange("id:report", "text:/^First/", 0, "text:/^Third/", len("Third"))
	if !strings.Contains(selection.Markdown, "\n\n- Second\n\n- Third") {
		t.Fatalf("loose list selection lost loose Markdown spacing: %q", selection.Markdown)
	}
	if !strings.Contains(selection.HTML, "<li>\n<p>Second</p>\n</li>") {
		t.Fatalf("loose list selection lost loose HTML paragraphs: %q", selection.HTML)
	}
}
