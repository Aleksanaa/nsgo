package diff

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

const oldGo = `package main

import "fmt"

func main() {
	fmt.Println("hello")
	x := 1
	fmt.Println(x)
}
`

const newGo = `package main

import "fmt"

func main() {
	fmt.Println("hello, world")
	y := 2
	fmt.Println(y)
	fmt.Println("done")
}
`

func TestModelPairsAlikeLinesAndMarksWords(t *testing.T) {
	m := newModel(oldGo, newGo)
	if len(m.hunks) != 1 {
		t.Fatalf("%d hunks, want one", len(m.hunks))
	}
	h := m.hunks[0]
	if h.oldEnd-h.oldStart != 3 || h.newEnd-h.newStart != 4 || len(h.pairs) != 3 {
		t.Fatalf("hunk %+v", h)
	}
	old, new := inline(m.old[h.pairs[0][0]], m.new[h.pairs[0][1]], InlineWordAlt)
	if len(old) != 0 || len(new) != 1 || m.new[h.pairs[0][1]][new[0][0]:new[0][1]] != ", world" {
		t.Fatalf("inline %v %v", old, new)
	}
	o, n := m.revert(h)
	if o != oldGo || n != oldGo {
		t.Fatalf("revert gave %q", n)
	}
	o, _ = m.accept(h)
	if o != newGo {
		t.Fatalf("accept gave %q", o)
	}
	// A missing final line break is a change.
	if m := newModel("a\nb\n", "a\nb"); len(m.hunks) != 1 {
		t.Fatalf("final line break: %d hunks", len(m.hunks))
	}
}

const patch = `From 1234 Mon Sep 17 00:00:00 2001
Subject: [PATCH] greet

diff --git a/main.go b/main.go
index 111..222 100644
--- a/main.go
+++ b/main.go
@@ -4,4 +4,4 @@ import "fmt"

 func main() {
-	fmt.Println("hello")
+	fmt.Println("hello, world")
 	x := 1
diff --git a/old.txt b/new.txt
similarity index 90%
rename from old.txt
rename to new.txt
--- a/old.txt
+++ b/new.txt
@@ -1 +1,2 @@
 one
+two
\ No newline at end of file
`

func TestPatchFilesAndTexts(t *testing.T) {
	files, err := parsePatch(patch)
	if err != nil || len(files) != 2 {
		t.Fatalf("files %d, err %v", len(files), err)
	}
	if f := files[1]; f.status != FileRenamed || f.oldPath != "old.txt" || f.path != "new.txt" {
		t.Fatalf("rename: %+v", f)
	}
	old, new, on, nn := files[0].texts()
	if !strings.Contains(old, `"hello")`) || !strings.Contains(new, "hello, world") || on[0] != 4 || nn[0] != 4 {
		t.Fatalf("texts %q %q %v %v", old, new, on, nn)
	}
	_, new, _, _ = files[1].texts()
	if new != "one\ntwo" {
		t.Fatalf("no final line break: %q", new)
	}
}

func TestDiffViewShowsChangesAndSeparators(t *testing.T) {
	var stats Stats
	ref := &Ref{}
	var lines strings.Builder
	for i := range 40 {
		lines.WriteString("line " + string(rune('a'+i%26)) + "\n")
	}
	oldText := lines.String()
	newText := strings.Replace(oldText, "line t\n", "line T\n", 1)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return DiffView{
			Ref: ref, OldValue: func() string { return oldText }, NewValue: func() string { return newText },
			OnStatsChange: func(s Stats) { stats = s },
			OnChange:      func(Change) {},
			Style:         core.Style{Width: core.Pt(600), Height: core.Pt(400)},
		}
	})
	if stats != (Stats{Added: 1, Deleted: 1, Hunks: 1}) {
		t.Fatalf("stats %+v", stats)
	}
	app.Find("text:⋯ 16 unchanged lines")
	app.Find("text:⋯ 17 unchanged lines")
	app.Find("text:line T")
	app.Press("text:⋯ 16 unchanged lines")
	if app.Exists("text:⋯ 16 unchanged lines") {
		t.Error("a pressed separator still hides its lines")
	}
	if h := ref.Hunks(); len(h) != 1 || h[0].OldStart != 20 {
		t.Errorf("hunks %+v", h)
	}
	ref.RevertHunk(0)
	app.Settle()
	if ref.Stats().Hunks != 0 {
		t.Errorf("reverted: %+v", ref.Stats())
	}
}

func TestDiffViewShowsAPatchByFile(t *testing.T) {
	var toggled []File
	ref := &Ref{}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return DiffView{Ref: ref, Patch: func() string { return patch }, Unified: true,
			OnFileToggle: func(f File) { toggled = append(toggled, f) },
			Style:        core.Style{Width: core.Pt(600), Height: core.Pt(400)}}
	})
	app.Find(`text:import "fmt"`)
	app.Find("text:old.txt → new.txt")
	files := ref.Files()
	if len(files) != 2 || files[0].Added != 1 || files[1].Added != 1 {
		t.Fatalf("files %+v", files)
	}
	app.Press("label:main.go")
	if len(toggled) != 1 || !toggled[0].Collapsed || app.Exists("text:hello, world") {
		t.Fatalf("collapse: %+v", toggled)
	}
	if !slices.ContainsFunc(app.Texts(), func(s string) bool { return s == "two" }) {
		t.Error("the other file's lines are gone")
	}
}

func TestDiffViewSelectsLinesAndAnnotates(t *testing.T) {
	var selections []*LineRange
	ref := &Ref{}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		notes := core.NewSignalFunc(cx, []Annotation(nil), slices.Equal)
		return DiffView{
			Ref: ref, OldValue: func() string { return oldGo }, NewValue: func() string { return newGo },
			Annotations:           notes.Get,
			OnLineSelectionChange: func(r *LineRange) { selections = append(selections, r) },
			RenderAnnotation: func(cx *core.Scope, a Annotation) core.Node {
				return core.Text{Content: "Note on " + a.ID, Style: core.Style{Height: core.Pt(30)}}
			},
			RenderAddAnnotation: func(cx *core.Scope, lines LineRange) core.Node {
				return core.View{Role: core.RoleButton, Label: "Add note", Style: core.Style{Width: core.Pt(12), Height: core.Pt(12)}, OnPress: func(core.PressEvent) {
					notes.Set(append(notes.Get(), Annotation{ID: "n1", Side: lines.Side, Line: lines.End}))
				}}
			},
			Style: core.Style{Width: core.Pt(800), Height: core.Pt(400)},
		}
	})
	// The new side's number 7 is `y := 2`.
	app.Press("text:7 >> nth=1")
	if len(selections) != 1 || *selections[0] != (LineRange{Side: New, Start: 6, End: 6}) {
		t.Fatalf("selections %+v", selections)
	}
	ref.v.selectLine(New, 7, true)
	app.Settle()
	if got := ref.SelectedText(); got != "\ty := 2\n\tfmt.Println(y)" {
		t.Fatalf("selected %q", got)
	}
	top := func() float32 { return ref.v.tops[ref.v.rowOfLine(New, 8)] }
	below := top()
	app.Press("label:Add note")
	app.Find("text:Note on n1")
	if moved := top(); moved != below+30 {
		t.Errorf("the row under the note at %v, was %v", moved, below)
	}
	ref.SetSelectedLines(nil)
	if _, ok := ref.SelectedLines(); ok || len(selections) != 2 {
		t.Errorf("cleared silently: %+v", selections)
	}
}

const twoFiles = "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -10,2 +10,2 @@\n x\n-y\n+z\n" +
	"diff --git a/b.go b/b.go\n--- a/b.go\n+++ b/b.go\n@@ -1,1 +1,1 @@\n-p\n+q\n"

// With a patch of several files, lines are a file's as its numbers show them, so an annotation stays on its line whatever the other files do.
func TestDiffViewAnnotatesAPatchByFile(t *testing.T) {
	var pressed []Line
	var selections []LineRange
	var adds []LineRange
	ref := &Ref{}
	var text *core.Signal[string]
	note := Annotation{ID: "c1", File: "b.go", Side: New, Line: 0}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		text = core.NewSignal(cx, twoFiles)
		return DiffView{
			Ref: ref, Patch: text.Get,
			Annotations:       func() []Annotation { return []Annotation{note} },
			RenderAnnotation:  func(cx *core.Scope, a Annotation) core.Node { return core.Text{Content: "comment " + a.ID} },
			OnLineNumberPress: func(l Line) { pressed = append(pressed, l) },
			OnLineSelectionChange: func(r *LineRange) {
				if r != nil {
					selections = append(selections, *r)
				}
			},
			RenderAddAnnotation: func(cx *core.Scope, lines LineRange) core.Node {
				adds = append(adds, lines)
				return core.Group{}
			},
			Style: core.Style{Width: core.Pt(800), Height: core.Pt(400)},
		}
	})
	app.Find("text:comment c1")
	// q is the new side's third line: after a.go's x and z.
	under := func(at int) {
		t.Helper()
		if row := ref.v.annotationRow(note); row < 0 || row != ref.v.newRow[at] {
			t.Fatalf("the note under row %d, want %d", row, ref.v.newRow[at])
		}
	}
	under(2)

	app.Press("text:/^1$/ >> nth=1")
	if len(pressed) != 1 || pressed[0] != (Line{File: "b.go", Side: New, Line: 0}) {
		t.Fatalf("pressed %+v", pressed)
	}
	if len(selections) != 1 || selections[0] != (LineRange{File: "b.go", Side: New, Start: 0, End: 0}) {
		t.Fatalf("selections %+v", selections)
	}
	if len(adds) == 0 || adds[len(adds)-1] != (LineRange{File: "b.go", Side: New, Start: 0, End: 0}) {
		t.Fatalf("add controls %+v", adds)
	}
	app.Press("text:/^10$/ >> nth=0")
	if l := pressed[len(pressed)-1]; l != (Line{File: "a.go", Side: Old, Line: 9}) {
		t.Fatalf("pressed %+v", l)
	}

	// A selection stays in its file.
	ref.v.selectLine(New, 0, false)
	ref.v.selectLine(New, 2, true)
	if got, _ := ref.SelectedLines(); got != (LineRange{File: "a.go", Side: New, Start: 9, End: 10}) {
		t.Fatalf("extended into the next file: %+v", got)
	}
	ref.SetSelectedLines(&LineRange{File: "b.go", Side: New, Start: 0, End: 5})
	if got, _ := ref.SelectedLines(); got != (LineRange{File: "b.go", Side: New, Start: 0, End: 0}) {
		t.Fatalf("set %+v", got)
	}
	ref.SetSelectedLines(&LineRange{File: "a.go", Side: New, Start: 0, End: 5})
	if _, ok := ref.SelectedLines(); ok {
		t.Fatal("lines the view does not show selected")
	}

	// The control on the hovered line names that line's file, before and after the text moves another file's line under it.
	app.Post(func() { ref.v.hover(New, 2) })
	app.Settle()
	if got := adds[len(adds)-1]; got != (LineRange{File: "b.go", Side: New, Start: 0, End: 0}) {
		t.Fatalf("hovered control %+v", got)
	}

	// a.go gains a hunk before the note's file.
	app.Post(func() {
		text.Set("diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -1,1 +1,1 @@\n-m\n+n\n@@ -10,2 +10,2 @@\n x\n-y\n+z\n" +
			"diff --git a/b.go b/b.go\n--- a/b.go\n+++ b/b.go\n@@ -1,1 +1,1 @@\n-p\n+q\n")
	})
	app.Settle()
	under(3)
	if got := adds[len(adds)-1]; got != (LineRange{File: "a.go", Side: New, Start: 10, End: 10}) {
		t.Fatalf("hovered control after the patch changed %+v", got)
	}

	ref.CollapseFile("b.go")
	app.Settle()
	if _, ok := ref.v.annotationTop(0); ok {
		t.Fatal("the note shows on a collapsed file")
	}
	ref.ExpandFile("b.go")
	app.Settle()
	under(3)
	if _, ok := ref.v.annotationTop(0); !ok {
		t.Fatal("the note did not come back")
	}
}

// Git lists a type change as a deleted entry and an added one of the same path; each side's lines are the entry's that has them.
func TestDiffViewAddressesAPathListedTwice(t *testing.T) {
	ref := &Ref{}
	patch := "diff --git a/x b/x\ndeleted file mode 120000\n--- a/x\n+++ /dev/null\n@@ -1 +0,0 @@\n-t\n" +
		"diff --git a/x b/x\nnew file mode 100644\n--- /dev/null\n+++ b/x\n@@ -0,0 +1,2 @@\n+u\n+v\n"
	note := Annotation{ID: "c1", File: "x", Side: New, Line: 1}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return DiffView{
			Ref: ref, Patch: func() string { return patch },
			Annotations:      func() []Annotation { return []Annotation{note} },
			RenderAnnotation: func(cx *core.Scope, a Annotation) core.Node { return core.Text{Content: "comment " + a.ID} },
			Style:            core.Style{Width: core.Pt(800), Height: core.Pt(400)},
		}
	})
	app.Find("text:comment c1")
	ref.SetSelectedLines(&LineRange{File: "x", Side: New, Start: 0, End: 1})
	if got, ok := ref.SelectedLines(); !ok || got != (LineRange{File: "x", Side: New, Start: 0, End: 1}) {
		t.Fatalf("new side %+v %v", got, ok)
	}
	ref.SetSelectedLines(&LineRange{File: "x", Side: Old, Start: 0, End: 0})
	if got, ok := ref.SelectedLines(); !ok || got != (LineRange{File: "x", Side: Old, Start: 0, End: 0}) {
		t.Fatalf("old side %+v %v", got, ok)
	}
}

func TestDiffViewWrapsLongLines(t *testing.T) {
	long := strings.Repeat("word ", 40)
	ref := &Ref{}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return DiffView{Ref: ref, OldValue: func() string { return "a\n" }, NewValue: func() string { return "a\n" + long + "\nb\n" },
			SoftWrap: true, Unified: true, Style: core.Style{Width: core.Pt(400), Height: core.Pt(400)}}
	})
	if n := len(app.Query("text:word word")); n < 3 {
		t.Errorf("the long line in %d rows", n)
	}
	if y := ref.v.tops[ref.v.rowOfLine(New, 2)]; y < 80 {
		t.Errorf("the line after the wrapped one at %v", y)
	}
}

// Wrapping reads a deleted line from the old text, which may have more
// lines than the new one or the only lines, as a deleted file's.
func TestDiffViewWrapsDeletedLines(t *testing.T) {
	for _, unified := range []bool{true, false} {
		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			return DiffView{OldValue: func() string { return "a\nb\n" }, NewValue: func() string { return "" },
				SoftWrap: true, Unified: unified, Style: core.Style{Width: core.Pt(400), Height: core.Pt(400)}}
		})
		app.Find("text:b")
	}
}

func TestWrapStartsBreakAfterSpaces(t *testing.T) {
	if got := wrapStarts("aaa bbb ccc", 5); !slices.Equal(got, []int{0, 4, 8}) {
		t.Errorf("starts %v", got)
	}
	if got := wrapStarts("abcdefghij", 4); !slices.Equal(got, []int{0, 4, 8}) {
		t.Errorf("hard breaks %v", got)
	}
}

func TestDiffViewDrawsTheAppsSeparatorsAndHeaders(t *testing.T) {
	ref := &Ref{}
	var lines strings.Builder
	for i := range 60 {
		lines.WriteString("line " + strings.Repeat("x", i%7) + string(rune('a'+i%26)) + "\n")
	}
	oldText := lines.String()
	ls := strings.Split(oldText, "\n")
	ls[10], ls[45] = "changed ten", "changed forty-five"
	newText := strings.Join(ls, "\n")
	var seps []Separator
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return DiffView{Ref: ref, TestID: "diff", OldValue: func() string { return oldText }, NewValue: func() string { return newText },
			Unified: true, Style: core.Style{Width: core.Pt(600), Height: core.Pt(1400)},
			RenderSeparator: func(cx *core.Scope, s Separator) core.Node {
				seps = append(seps, s)
				return core.Text{Content: "sep " + strconv.Itoa(s.Gap) + " of " + strconv.Itoa(s.Lines)}
			}}
	}, nsgotest.Size(600, 1400))
	if len(seps) == 0 || seps[0] != (Separator{Gap: 0, Lines: 7, First: true}) {
		t.Fatalf("separators %+v", seps)
	}
	if !app.Exists("text:sep 1 of 28") {
		t.Fatalf("the second separator is not the app's: %q", app.Texts())
	}
	ref.Expand(1, ExpandUp, 5)
	app.Settle()
	if !app.Exists("text:sep 1 of 23") {
		t.Errorf("after five lines up: %q", app.Texts())
	}
	ref.Expand(1, ExpandDown, 0)
	app.Settle()
	if !app.Exists("text:sep 1 of 3") {
		t.Errorf("after twenty lines down: %q", app.Texts())
	}
	ref.Expand(1, ExpandEvery, 0)
	app.Settle()
	if app.Exists("text:sep 1 of 3") {
		t.Error("the gap still shows a separator after expanding all of it")
	}
	if h := hunkOf(ref.CurrentHunk()); h != 0 {
		t.Errorf("current change %d at the top, want 0", h)
	}
	// From the top, the first change below it; then on from the change
	// gone to.
	if h := hunkOf(ref.NextHunk()); h != 0 {
		t.Errorf("next change from the top %d, want 0", h)
	}
	if h := hunkOf(ref.NextHunk()); h != 1 || hunkOf(ref.CurrentHunk()) != 1 {
		t.Errorf("next change %d, current %d, want 1", h, hunkOf(ref.CurrentHunk()))
	}
	if h := hunkOf(ref.NextHunk()); h != 0 {
		t.Errorf("after the last change %d, want the first", h)
	}
	if h := hunkOf(ref.PreviousHunk()); h != 1 {
		t.Errorf("before the first change %d, want the last", h)
	}
}

func TestDiffViewDrawsTheAppsFileHeaders(t *testing.T) {
	ref := &Ref{}
	var toggled []File
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return DiffView{Ref: ref, Patch: func() string { return patch }, Style: core.Style{Width: core.Pt(600), Height: core.Pt(400)},
			OnFileToggle: func(f File) { toggled = append(toggled, f) },
			RenderFileHeader: func(cx *core.Scope, f File) core.Node {
				mark := "open"
				if f.Collapsed {
					mark = "shut"
				}
				return core.Text{Content: strconv.Itoa(f.Index) + " " + f.Path + " " + mark}
			}}
	}, nsgotest.Size(600, 400))
	if !app.Exists("text:0 main.go open") || !app.Exists("text:1 new.txt open") {
		t.Fatalf("headers %q", app.Texts())
	}
	ref.CollapseFile("new.txt")
	app.Settle()
	ref.CollapseFile("new.txt")
	app.Settle()
	if !app.Exists("text:1 new.txt shut") || len(toggled) != 1 || app.Exists("text:two") {
		t.Errorf("collapsing: %q, toggles %d", app.Texts(), len(toggled))
	}
	ref.ExpandFile("new.txt")
	app.Settle()
	if !app.Exists("text:1 new.txt open") || !app.Exists("text:two") || len(toggled) != 2 {
		t.Errorf("expanding: %q, toggles %d", app.Texts(), len(toggled))
	}
}

// hunkOf is a change's index, -1 for none.
func hunkOf(i int, ok bool) int {
	if !ok {
		return -1
	}
	return i
}

// A selectable diff makes its text column a selection area, its numbers
// outside it.
func TestDiffViewSelectable(t *testing.T) {
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return DiffView{OldValue: func() string { return "one\ntwo\n" }, NewValue: func() string { return "one\nthree\n" }, Unified: true, Selectable: true,
			Style: core.Style{Width: core.Pt(400), Height: core.Pt(200)}}
	}, nsgotest.Size(400, 200))
	inArea := func(selector string) bool {
		for v := app.Find(selector); v != nil; v = v.Parent {
			if v.Props.SelectionArea {
				return true
			}
		}
		return false
	}
	if !inArea("text:three") || inArea(`text:"2" >> nth=0`) {
		t.Fatalf("text in an area: %v, number: %v\n%s", inArea("text:three"), inArea(`text:"2" >> nth=0`), app.Dump())
	}
}

// Lines deleted past the new text's end show, as all of a deleted file's do.
func TestDiffViewShowsLinesPastTheNewText(t *testing.T) {
	for _, unified := range []bool{true, false} {
		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			return DiffView{OldValue: func() string { return "alpha\nbeta\n" }, NewValue: func() string { return "" }, Unified: unified,
				Style: core.Style{Width: core.Pt(400), Height: core.Pt(200)}}
		}, nsgotest.Size(400, 200))
		app.Find("text:alpha")
		app.Find("text:beta")
	}
}

// What the values read changing leaves the rows alone while the values stay,
// as making them again would end a text selection.
func TestDiffViewKeepsItsRowsWhileItsTextsStay(t *testing.T) {
	var tick, text *core.Signal[string]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		tick, text = core.NewSignal(cx, ""), core.NewSignal(cx, "two\n")
		return DiffView{OldValue: func() string { return "one\n" + tick.Get()[:0] }, NewValue: text.Get, Unified: true,
			Style: core.Style{Width: core.Pt(400), Height: core.Pt(200)}}
	}, nsgotest.Size(400, 200))
	line := app.Find("text:two").ID
	tick.Set("again")
	app.Settle()
	if app.Find("text:two").ID != line {
		t.Fatal("the rows were made again")
	}
	text.Set("three\n")
	app.Settle()
	app.Find("text:three")
}

func TestRegionActsOnTheChangeUnderThePointerOrTheLinesDragged(t *testing.T) {
	ref := &Ref{}
	var got Change
	var regions []Region
	oldText := "a\nb\nc\nd\ne\nf\ng\nh\ni\nj\n"
	newText := "a\nb\nc\nD\nE\nf\ng\nh\ni\nj\n"
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return DiffView{Ref: ref, TestID: "diff", Unified: true, OldValue: func() string { return oldText }, NewValue: func() string { return newText },
			OnChange: func(c Change) { got = c },
			RenderRegionActions: func(cx *core.Scope, r Region) core.Node {
				regions = append(regions, r)
				return core.View{TestID: "actions", Role: core.RoleButton, Style: core.Style{Width: core.Pt(40), Height: core.Pt(16)},
					OnPress: func(core.PressEvent) { ref.AcceptRegion(r) }}
			},
			Style: core.Style{Width: core.Pt(600), Height: core.Pt(400)}}
	}, nsgotest.Environment(core.Environment{Idiom: core.IdiomDesktop}), nsgotest.Size(600, 400))
	app.Settle()
	if app.Exists("id:actions") {
		t.Fatal("actions before the pointer is on a change")
	}
	// Unchanged lines next to the change hold it; those further do not.
	app.Hover("text:b")
	app.Settle()
	if !app.Exists("id:actions") {
		t.Fatal(app.Dump())
	}
	r := regions[len(regions)-1]
	if !slices.Equal(r.Old, []int{3, 4}) || !slices.Equal(r.New, []int{3, 4}) || r.Selected {
		t.Fatalf("hovered %+v", r)
	}
	app.Hover("text:a >> nth=0")
	app.Advance(hoverLeave * 2)
	app.Settle()
	if app.Exists("id:actions") {
		t.Fatal("actions two lines past the frame")
	}
	// A selection from the old d to the new D frames those rows whole.
	app.SelectText("id:diff-rows", driver.Bounds{Origin: driver.Point{X: 12, Y: 70}, Size: driver.Size{Width: 8, Height: 40}})
	app.Settle()
	r = regions[len(regions)-1]
	if !slices.Equal(r.Old, []int{3, 4}) || !slices.Equal(r.New, []int{3}) || !r.Selected {
		t.Fatalf("selected %+v", r)
	}
	// A press on the actions clears the selection around them first.
	app.Hover("id:actions")
	app.SelectText("id:diff-rows", driver.Bounds{})
	app.Settle()
	app.Press("id:actions")
	app.Settle()
	if want := "a\nb\nc\nD\nf\ng\nh\ni\nj\n"; got.OldValue != want || got.NewValue != newText {
		t.Fatalf("staged %q %q", got.OldValue, got.NewValue)
	}
}

func TestLinesRevertAndAcceptApart(t *testing.T) {
	m := newModel("a\nb\nc\n", "a\nB\nC\nD\n")
	o, n := m.acceptLines([]int{1}, []int{1})
	if o != "a\nB\nc\n" || n != "a\nB\nC\nD\n" {
		t.Fatalf("accept %q %q", o, n)
	}
	o, n = m.revertLines([]int{1}, []int{2})
	if o != "a\nb\nc\n" || n != "a\nb\nB\nD\n" {
		t.Fatalf("revert %q %q", o, n)
	}
}

func TestDiffViewReportsItsPosition(t *testing.T) {
	var old, new strings.Builder
	for i := range 200 {
		line := "line " + strconv.Itoa(i) + "\n"
		old.WriteString(line)
		if i%50 == 25 {
			line = "changed " + strconv.Itoa(i) + "\n"
		}
		new.WriteString(line)
	}
	oldText, newText := old.String(), new.String()
	ref := &Ref{}
	var scrolled []core.ScrollEvent
	var bounds [][]HunkBounds
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return DiffView{OldValue: func() string { return oldText }, NewValue: func() string { return newText }, Ref: ref, LineHeight: 20,
			OnScroll:           func(e core.ScrollEvent) { scrolled = append(scrolled, e) },
			OnHunkBoundsChange: func(b []HunkBounds) { bounds = append(bounds, b) },
			Style:              core.Style{Width: core.Pt(400), Height: core.Pt(200)}}
	})
	app.Settle()
	if len(scrolled) == 0 || scrolled[len(scrolled)-1].Size.Height != 200 || scrolled[len(scrolled)-1].ContentSize.Height <= 200 {
		t.Fatalf("scroll reports %+v", scrolled)
	}
	if len(bounds) != 1 || len(bounds[0]) != 4 {
		t.Fatalf("bounds reports %+v", bounds)
	}
	first := bounds[0][1]
	if first.Index != 1 || first.Bounds.Size.Width != 400 || first.Bounds.Size.Height != 20 {
		t.Fatalf("change 1's box is %+v", first)
	}
	if got := ref.HunkBounds(); !slices.Equal(got, bounds[0]) {
		t.Fatalf("HunkBounds is %+v, want the report", got)
	}
	reports := len(scrolled)
	ref.SetScrollOffset(100)
	app.Settle()
	if ref.ScrollOffset() != 100 || len(scrolled) != reports+1 || scrolled[reports].Offset.Y != 100 {
		t.Fatalf("after SetScrollOffset: %v, %+v", ref.ScrollOffset(), scrolled[reports:])
	}
	ref.SetScrollOffset(1e6)
	if want := scrolled[0].ContentSize.Height - 200; ref.ScrollOffset() != want {
		t.Fatalf("clamped to %v, want %v", ref.ScrollOffset(), want)
	}
	if len(bounds) != 1 {
		t.Fatal("a scroll reported the changes' boxes again")
	}
}

func TestDiffReactiveLanguageAndUnified(t *testing.T) {
	var lang *core.Signal[string]
	var unified *core.Signal[bool]
	var seen []string
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		lang = core.NewSignal(cx, "go")
		unified = core.NewSignal(cx, false)
		return DiffView{
			OldValue:     func() string { return "a\nb\nc\n" },
			NewValue:     func() string { return "a\nB\nc\n" },
			LanguageFunc: lang.Get,
			UnifiedFunc:  unified.Get,
			Highlighter: func(name string) Highlighter {
				seen = append(seen, name)
				return nil
			},
			TestID: "dv",
			Style:  core.Style{Width: core.Pt(400), Height: core.Pt(200)},
		}
	})
	app.Settle()
	if len(seen) != 1 || seen[0] != "go" {
		t.Fatalf("initial highlighter calls = %v, want [go]", seen)
	}
	if got := len(app.Query("id:diff-rows")); got != 2 {
		t.Fatalf("split diff-rows = %d, want 2", got)
	}
	// Switch language reactively.
	app.Post(func() { lang.Set("rust") })
	app.Settle()
	if len(seen) != 2 || seen[1] != "rust" {
		t.Fatalf("highlighter calls after LanguageFunc update = %v, want [go rust]", seen)
	}
	// Toggle split -> unified -> split reactively and verify rendered columns.
	app.Post(func() { unified.Set(true) })
	app.Settle()
	if got := len(app.Query("id:diff-rows")); got != 1 {
		t.Fatalf("unified diff-rows = %d, want 1", got)
	}
	app.Find("text:b")
	app.Find("text:B")
	app.Post(func() { unified.Set(false) })
	app.Settle()
	if got := len(app.Query("id:diff-rows")); got != 2 {
		t.Fatalf("restored split diff-rows = %d, want 2", got)
	}
	app.Find("text:B")
}

func TestDiffReactiveLanguagePreservesStateAndClearsToPlaintext(t *testing.T) {
	var b strings.Builder
	for i := range 30 {
		fmt.Fprintf(&b, "func line%d() { return }\n", i)
	}
	oldText := b.String()
	newText := strings.Replace(oldText, "func line15() { return }\n", "func line15() { changed() }\n", 1)
	var lang *core.Signal[string]
	ref := &Ref{}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		lang = core.NewSignal(cx, "go")
		return DiffView{
			Ref:          ref,
			OldValue:     func() string { return oldText },
			NewValue:     func() string { return newText },
			LanguageFunc: lang.Get,
			LineHeight:   20,
			TestID:       "dv",
			Style:        core.Style{Width: core.Pt(600), Height: core.Pt(200)},
		}
	})
	app.Settle()
	// Wait for Go syntax highlighting (Light[Keyword] = #8250df).
	keywordColor := core.RGB(0x8250df)
	app.WaitUntil(5*time.Second, func() bool {
		return app.SpanStyle("text:/func line15/ >> nth=0").Color == keywordColor
	})
	// Expand gap 0, select a line, and scroll down.
	ref.Expand(0, ExpandEvery, 0)
	app.Settle()
	if app.Exists("text:⋯ 12 unchanged lines") {
		t.Fatal("gap 0 did not expand")
	}
	ref.v.selectLine(New, 15, false)
	ref.SetScrollOffset(80)
	app.Settle()
	wantSel, ok := ref.SelectedLines()
	if !ok || wantSel != (LineRange{Side: New, Start: 15, End: 15}) {
		t.Fatalf("initial selection = %+v (ok=%v)", wantSel, ok)
	}
	wantScroll := ref.ScrollOffset()
	if wantScroll != 80 {
		t.Fatalf("initial scroll = %v, want 80", wantScroll)
	}
	// Switch to plaintext: tokens clear immediately, state is preserved.
	app.Post(func() { lang.Set("") })
	app.Settle()
	if got := app.SpanStyle("text:/func line15/ >> nth=0").Color; got == keywordColor {
		t.Fatalf("plaintext still has Go keyword color %#x", got)
	}
	if gotSel, ok := ref.SelectedLines(); !ok || gotSel != wantSel {
		t.Fatalf("selection after language change = %+v (ok=%v), want %+v", gotSel, ok, wantSel)
	}
	if app.Exists("text:⋯ 12 unchanged lines") {
		t.Fatal("expanded gap collapsed after language change")
	}
	if gotScroll := ref.ScrollOffset(); gotScroll != wantScroll {
		t.Fatalf("scroll after language change = %v, want %v", gotScroll, wantScroll)
	}
	// Switch back to Go: syntax highlighting returns, state stays preserved.
	app.Post(func() { lang.Set("go") })
	app.WaitUntil(5*time.Second, func() bool {
		return app.SpanStyle("text:/func line15/ >> nth=0").Color == keywordColor
	})
	if gotSel, ok := ref.SelectedLines(); !ok || gotSel != wantSel {
		t.Fatalf("selection after re-highlighting = %+v (ok=%v), want %+v", gotSel, ok, wantSel)
	}
}

func TestDiffSoftWrapWithUnifiedFunc(t *testing.T) {
	long := strings.Repeat("word ", 40)
	var unified *core.Signal[bool]
	ref := &Ref{}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		unified = core.NewSignal(cx, false)
		return DiffView{
			Ref:         ref,
			OldValue:    func() string { return "a\n" },
			NewValue:    func() string { return "a\n" + long + "\nb\n" },
			SoftWrap:    true,
			UnifiedFunc: unified.Get,
			Style:       core.Style{Width: core.Pt(400), Height: core.Pt(400)},
		}
	})
	app.Settle()
	if got := len(app.Query("id:diff-rows")); got != 2 {
		t.Fatalf("split diff-rows = %d, want 2", got)
	}
	splitCols, splitHeight := ref.v.wrapCols, ref.v.height()
	if splitCols <= 0 {
		t.Fatalf("split wrapCols = %d, want > 0", splitCols)
	}
	// Unified gives the full width, so wrapCols widens and total height shrinks.
	app.Post(func() { unified.Set(true) })
	app.Settle()
	if got := len(app.Query("id:diff-rows")); got != 1 {
		t.Fatalf("unified diff-rows = %d, want 1", got)
	}
	if ref.v.wrapCols <= splitCols {
		t.Fatalf("unified wrapCols = %d, want > split %d", ref.v.wrapCols, splitCols)
	}
	if ref.v.height() >= splitHeight {
		t.Fatalf("unified height = %v, want < split %v", ref.v.height(), splitHeight)
	}
	// Back to split restores wrapCols and height.
	app.Post(func() { unified.Set(false) })
	app.Settle()
	if got := len(app.Query("id:diff-rows")); got != 2 {
		t.Fatalf("restored split diff-rows = %d, want 2", got)
	}
	if ref.v.wrapCols != splitCols || ref.v.height() != splitHeight {
		t.Fatalf("restored wrapCols=%d height=%v, want %d %v", ref.v.wrapCols, ref.v.height(), splitCols, splitHeight)
	}
}

func TestDiffPatchWithLanguageFunc(t *testing.T) {
	var lang *core.Signal[string]
	var seen []string
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		lang = core.NewSignal(cx, "")
		return DiffView{
			Patch:        func() string { return patch },
			LanguageFunc: lang.Get,
			Highlighter: func(name string) Highlighter {
				seen = append(seen, name)
				return nil
			},
			Style: core.Style{Width: core.Pt(600), Height: core.Pt(400)},
		}
	})
	app.Settle()
	if !slices.Equal(seen, []string{"main.go", "new.txt"}) {
		t.Fatalf("initial patch languages = %v, want [main.go new.txt]", seen)
	}
	seen = nil
	app.Post(func() { lang.Set("python") })
	app.Settle()
	if !slices.Equal(seen, []string{"python", "python"}) {
		t.Fatalf("override patch languages = %v, want [python python]", seen)
	}
	seen = nil
	app.Post(func() { lang.Set("") })
	app.Settle()
	if !slices.Equal(seen, []string{"main.go", "new.txt"}) {
		t.Fatalf("restored patch path languages = %v, want [main.go new.txt]", seen)
	}
}

// A fitted view is as tall as its rows and leaves scrolling to the scroll
// view around it: two stack in one scroll, which the wheel then moves.
func TestDiffViewFitContentStacksInAnOuterScroll(t *testing.T) {
	file := func(name, changed string) core.Node {
		return DiffView{OldValue: func() string { return "a\nb\nc\nd\ne\nf\n" }, NewValue: func() string { return "a\nb\n" + changed + "\nd\ne\nf\n" },
			Unified: true, FitContent: true, TestID: name}
	}
	outer := &core.Ref{}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.Scroll{Ref: outer, TestID: "files", Style: core.Style{Height: core.Pt(100)}, Children: []core.Node{
			file("first", "c1"), file("second", "c2")}}
	}, nsgotest.Size(400, 100))
	first, second := app.Find("id:first").Bounds(), app.Find("id:second").Bounds()
	if first.Size.Height != 140 || second.Size.Height != 140 {
		t.Fatalf("the files are %v and %v tall, want their seven rows' 140", first.Size.Height, second.Size.Height)
	}
	if first.Origin.Y != 0 || second.Origin.Y != 140 {
		t.Fatalf("the files are at %v and %v", first.Origin.Y, second.Origin.Y)
	}
	if y := app.Find("id:files").Offset.Y; y != 0 {
		t.Fatalf("the scroll starts at %v", y)
	}
	// Nothing in a fitted view scrolls itself, so the wheel reaches the
	// view around it, which holds the two files' 280 points in its 100.
	var scrollers int
	var walk func(v *nsgotest.View)
	walk = func(v *nsgotest.View) {
		if v.Kind == nsgotest.KindScroll && !v.Scroll.Horizontal {
			scrollers++
		}
		for _, c := range v.Children {
			walk(c)
		}
	}
	walk(app.Find("id:first"))
	if scrollers != 0 {
		t.Fatalf("a fitted file has %d scroll views of its own", scrollers)
	}
	outer.ScrollTo(core.Point{Y: 180}, false)
	app.Settle()
	if y, top := app.Find("id:files").Offset.Y, app.Find("id:second").Bounds().Origin.Y; y != 180 || top != -40 {
		t.Fatalf("the scroll is at %v, the second file at %v, want 180 and -40", y, top)
	}
}

// A fitted view takes its annotations' and its expanded gaps' height, and
// its rows' changes show in its height as they happen.
func TestDiffViewFitContentFollowsAnnotationsAndExpandedGaps(t *testing.T) {
	var lines strings.Builder
	for i := range 40 {
		lines.WriteString("line " + strconv.Itoa(i) + "\n")
	}
	oldText := lines.String()
	newText := strings.Replace(oldText, "line 30\n", "changed 30\n", 1)
	ref := &Ref{}
	var notes *core.Signal[[]Annotation]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		notes = core.NewSignalFunc(cx, []Annotation{{ID: "n1", Side: New, Line: 30}}, slices.Equal)
		return core.Scroll{Style: core.Style{Height: core.Pt(100)}, Children: []core.Node{DiffView{Ref: ref, FitContent: true, Unified: true, TestID: "fit",
			OldValue: func() string { return oldText }, NewValue: func() string { return newText },
			Annotations: notes.Get,
			RenderAnnotation: func(cx *core.Scope, a Annotation) core.Node {
				return core.Text{Content: "Note " + a.ID, Style: core.Style{Height: core.Pt(30)}}
			}}}}
	}, nsgotest.Size(400, 100))
	app.Settle()
	laid := func() core.Points { return app.Find("id:fit").Bounds().Size.Height }
	app.Find("text:Note n1")
	withNote := ref.v.height()
	if laid() != core.Points(withNote) {
		t.Fatalf("the view is %v tall, its rows %v", laid(), withNote)
	}
	notes.Set(nil)
	app.Settle()
	if withNote-ref.v.height() != 30 || laid() != core.Points(ref.v.height()) {
		t.Errorf("without the note the view is %v tall, its rows %v, with it %v", laid(), ref.v.height(), withNote)
	}
	before := ref.v.height()
	ref.ExpandAll()
	app.Settle()
	if ref.v.height() <= before || laid() != core.Points(ref.v.height()) {
		t.Errorf("with every gap expanded the rows are %v tall, were %v, the view %v", ref.v.height(), before, laid())
	}
}

// A fitted view takes the height its wrapped lines need, at the width the
// view around it gives it.
func TestDiffViewFitContentCountsWrappedLines(t *testing.T) {
	long := strings.Repeat("word ", 40)
	ref := &Ref{}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.Scroll{Style: core.Style{Height: core.Pt(100)}, Children: []core.Node{
			DiffView{Ref: ref, FitContent: true, SoftWrap: true, Unified: true, TestID: "fit",
				OldValue: func() string { return "a\n" }, NewValue: func() string { return "a\n" + long + "\nb\n" }}}}
	}, nsgotest.Size(400, 100))
	app.Settle()
	if laid := float32(app.Find("id:fit").Bounds().Size.Height); laid != ref.v.height() {
		t.Fatalf("the view is %v tall, its rows %v", laid, ref.v.height())
	}
	// The long line wraps into several rows, a row each side of it.
	if h := ref.v.height(); h < 5*20 {
		t.Fatalf("the wrapped rows are %v tall, want at least five rows'", h)
	}
}

// A fitted view's navigation and scroll position reveal their row in the
// scroll view around it.
func TestDiffViewFitContentRevealsInTheOuterScroll(t *testing.T) {
	ref := &Ref{}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.Scroll{TestID: "page", Style: core.Style{Height: core.Pt(100)}, Children: []core.Node{
			DiffView{Ref: ref, Patch: func() string { return patch }, Unified: true, FitContent: true, TestID: "fit"}}}
	}, nsgotest.Size(600, 100))
	app.Settle()
	if h := float32(app.Find("id:fit").Bounds().Size.Height); h != ref.v.height() || h <= 100 {
		t.Fatalf("the view is %v tall, its rows %v", h, ref.v.height())
	}
	page := func() core.Points { return app.Find("id:page").Offset.Y }
	if page() != 0 {
		t.Fatalf("the scroll starts at %v", page())
	}
	// The second file's header is 140 points down, past the 120 the rows
	// leave to scroll.
	ref.ScrollToFile("new.txt")
	app.Settle()
	if y := page(); y != 120 || ref.ScrollOffset() == 0 {
		t.Fatalf("after ScrollToFile the scroll is at %v, the view reports %v", y, ref.ScrollOffset())
	}
	ref.GoToHunk(0)
	app.Settle()
	if y, h := page(), hunkOf(ref.CurrentHunk()); y != 80 || h != 0 {
		t.Fatalf("after GoToHunk the scroll is at %v, the change %d", y, h)
	}
	// A thumb's move reveals its row too.
	ref.SetScrollOffset(200)
	app.Settle()
	if y := page(); y != 120 {
		t.Fatalf("after SetScrollOffset(200) the scroll is at %v", y)
	}
}

func TestPatchContextLineWithoutFinalLineBreak(t *testing.T) {
	files, err := parsePatch("diff --git a/x.txt b/x.txt\n--- a/x.txt\n+++ b/x.txt\n@@ -1,3 +1,3 @@\n a\n-b\n+c\n d\n\\ No newline at end of file\n")
	if err != nil || len(files) != 1 {
		t.Fatalf("files %d, err %v", len(files), err)
	}
	old, new, _, _ := files[0].texts()
	if old != "a\nb\nd" || new != "a\nc\nd" {
		t.Fatalf("texts %q %q", old, new)
	}
}

func TestPatchOldSideNoNewlineBeforeAddedLines(t *testing.T) {
	cases := []struct {
		name      string
		patch     string
		wantOld   string
		wantNew   string
		wantHunks int
		wantAdd   int
		wantDel   int
	}{
		{
			name:      "add-final-newline",
			patch:     "diff --git a/x.txt b/x.txt\n--- a/x.txt\n+++ b/x.txt\n@@ -1 +1 @@\n-a\n\\ No newline at end of file\n+a\n",
			wantOld:   "a",
			wantNew:   "a\n",
			wantHunks: 1,
			wantAdd:   1,
			wantDel:   1,
		},
		{
			name:      "append-line-after-missing-newline",
			patch:     "diff --git a/x.txt b/x.txt\n--- a/x.txt\n+++ b/x.txt\n@@ -1 +1,2 @@\n-a\n\\ No newline at end of file\n+a\n+b\n",
			wantOld:   "a",
			wantNew:   "a\nb\n",
			wantHunks: 1,
			wantAdd:   2,
			wantDel:   1,
		},
		{
			name:      "both-sides-lack-final-newline",
			patch:     "diff --git a/x.txt b/x.txt\n--- a/x.txt\n+++ b/x.txt\n@@ -1 +1 @@\n-a\n\\ No newline at end of file\n+b\n\\ No newline at end of file\n",
			wantOld:   "a",
			wantNew:   "b",
			wantHunks: 1,
			wantAdd:   1,
			wantDel:   1,
		},
		{
			name:      "trailing-deleted-line-without-newline",
			patch:     "diff --git a/x.txt b/x.txt\n--- a/x.txt\n+++ b/x.txt\n@@ -1,2 +1 @@\n a\n-b\n\\ No newline at end of file\n",
			wantOld:   "a\nb",
			wantNew:   "a\n",
			wantHunks: 1,
			wantAdd:   0,
			wantDel:   1,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			files, err := parsePatch(tc.patch)
			if err != nil || len(files) != 1 {
				t.Fatalf("parsePatch: files=%d err=%v", len(files), err)
			}
			oldT, newT, _, _ := files[0].texts()
			if oldT != tc.wantOld || newT != tc.wantNew {
				t.Fatalf("texts = (%q, %q), want (%q, %q)", oldT, newT, tc.wantOld, tc.wantNew)
			}
			if m := newModel(oldT, newT); len(m.hunks) != tc.wantHunks {
				t.Fatalf("newModel hunks = %d, want %d", len(m.hunks), tc.wantHunks)
			}

			var stats Stats
			ref := &Ref{}
			app := nsgotest.Start(t, func(*core.Scope) core.Node {
				return DiffView{
					Ref:           ref,
					Patch:         func() string { return tc.patch },
					OnStatsChange: func(s Stats) { stats = s },
					Style:         core.Style{Width: core.Pt(600), Height: core.Pt(300)},
				}
			}, nsgotest.Size(600, 300))
			app.Settle()

			if stats.Hunks != tc.wantHunks || stats.Added != tc.wantAdd || stats.Deleted != tc.wantDel {
				t.Fatalf("Patch DiffView stats = %+v, want {Hunks:%d Added:%d Deleted:%d}", stats, tc.wantHunks, tc.wantAdd, tc.wantDel)
			}
			if gotOld := strings.Join(ref.v.m.old, ""); gotOld != tc.wantOld {
				t.Fatalf("DiffView old text = %q, want %q", gotOld, tc.wantOld)
			}
			if gotNew := strings.Join(ref.v.m.new, ""); gotNew != tc.wantNew {
				t.Fatalf("DiffView new text = %q, want %q", gotNew, tc.wantNew)
			}
			if tc.name == "append-line-after-missing-newline" {
				// Side-by-side rows must show 'a' as modified and 'b' as added.
				var kinds []rowKind
				for _, r := range ref.v.rows {
					if r.kind != rowSeparator && r.kind != rowFile {
						kinds = append(kinds, r.kind)
					}
				}
				if len(kinds) != 2 || kinds[0] != rowModified || kinds[1] != rowAdded {
					t.Fatalf("rows = %v, want [rowModified, rowAdded]", kinds)
				}
			}
		})
	}
}

// Annotations on one line stack in order, each below those before it.
func TestAnnotationTopsStackInOrder(t *testing.T) {
	notes := []Annotation{{ID: "first", Side: New, Line: 0}, {ID: "second", Side: New, Line: 0}}
	heights := map[string]core.Points{"first": 10, "second": 30}
	ref := &Ref{}
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return DiffView{
			Ref: ref, Unified: true,
			OldValue:    func() string { return "a\n" },
			NewValue:    func() string { return "a\nb\n" },
			Annotations: func() []Annotation { return notes },
			RenderAnnotation: func(_ *core.Scope, a Annotation) core.Node {
				return core.View{Style: core.Style{Height: core.Pt(heights[a.ID])}}
			},
			Style: core.Style{Width: core.Pt(600), Height: core.Pt(300)},
		}
	}, nsgotest.Size(600, 300))
	app.Settle()
	v := ref.v
	row := v.annotationRow(notes[0])
	if row < 0 {
		t.Fatal("the annotation's line hides")
	}
	base := v.tops[row] + float32(v.lineCount(v.rows[row]))*v.lh
	first, ok := v.annotationTop(0)
	if !ok || first != base {
		t.Fatalf("first top = %v %v, want %v", first, ok, base)
	}
	second, ok := v.annotationTop(1)
	if want := base + 10; !ok || second != want {
		t.Fatalf("second top = %v %v, want %v", second, ok, want)
	}
}

// The line-number gutter is as wide as the widest number the text shows,
// read once when the text changes.
func TestDiffViewTracksTheWidestLineNumber(t *testing.T) {
	patch := "diff --git a/x b/x\n--- a/x\n+++ b/x\n@@ -12345,1 +12345,1 @@\n-a\n+b\n"
	ref := &Ref{}
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return DiffView{Ref: ref, Patch: func() string { return patch }, Style: core.Style{Width: core.Pt(600), Height: core.Pt(300)}}
	}, nsgotest.Size(600, 300))
	app.Settle()
	if got := ref.v.maxNum; got != 12345 {
		t.Fatalf("widest line number = %d, want 12345", got)
	}
}
