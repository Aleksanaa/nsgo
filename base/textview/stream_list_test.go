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
