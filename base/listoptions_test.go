package base_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// keysAre fails unless sel holds want, in any order.
func keysAre(t *testing.T, sel *base.Selection, want ...any) {
	t.Helper()
	got := sel.Keys()
	if len(got) != len(want) {
		t.Fatalf("the selection is %v, want %v", got, want)
	}
	for _, k := range want {
		if !slices.Contains(got, k) {
			t.Fatalf("the selection is %v, want %v", got, want)
		}
	}
}

// cursorIs fails unless sel's cursor is on want.
func cursorIs(t *testing.T, sel *base.Selection, want any) {
	t.Helper()
	if got := sel.Cursor(); got != want {
		t.Fatalf("the cursor is on %v, want %v", got, want)
	}
}

// TestListDisabledRows passes over disabled rows with the keys, never
// chooses them, and reports them disabled; FocusableWhenDisabled lets the
// cursor rest there without choosing them.
func TestListDisabledRows(t *testing.T) {
	disabled := func(i int) bool { return listRows[i] == "Apricot" || listRows[i] == "Blueberry" }
	t.Run("skipped", func(t *testing.T) {
		var sel *base.Selection
		app := startDesktop(t, func(cx *core.Scope) core.Node {
			sel = base.NewSelection(cx, true)
			l := rowsOf(sel, nil)
			l.Disabled = disabled
			return l
		})
		if !app.Find("label:Apricot").Props.Disabled || app.Find("label:Apple").Props.Disabled {
			t.Fatal("the rows do not report which are disabled")
		}
		app.Press("label:Apple")
		app.Key("down")
		keysAre(t, sel, "Banana")
		app.Key("shift+down")
		keysAre(t, sel, "Banana", "Cherry")
		app.Key("shift+home")
		keysAre(t, sel, "Apple", "Banana")
		app.Key("mod+a")
		keysAre(t, sel, "Apple", "Banana", "Cherry")
		app.Key("end")
		app.Advance(time.Second)
		app.Key("b")
		app.Key("l")
		keysAre(t, sel, "Banana")
	})
	t.Run("focusable", func(t *testing.T) {
		var sel *base.Selection
		app := startDesktop(t, func(cx *core.Scope) core.Node {
			sel = base.NewSelection(cx, false)
			l := rowsOf(sel, nil)
			l.Disabled, l.FocusableWhenDisabled = disabled, true
			return l
		})
		app.Press("label:Apple")
		app.Key("down")
		cursorIs(t, sel, "Apricot")
		keysAre(t, sel, "Apple")
		app.Key("space")
		app.Key("enter")
		keysAre(t, sel, "Apple")
		app.Key("down")
		keysAre(t, sel, "Banana")
	})
}

// groupRows are a grouped list's rows and what each is.
var groupRows = []struct {
	label string
	kind  base.ListRowKind
}{
	{"Fruits", base.ListRowGroup}, {"Apple", base.ListRowOption}, {"Apricot", base.ListRowOption},
	{"Rule", base.ListRowSeparator}, {"Berries", base.ListRowGroup}, {"Banana", base.ListRowOption}, {"Blueberry", base.ListRowOption},
}

// grouped is a List of groupRows.
func grouped(sel *base.Selection) base.List {
	return base.List{TestID: "list", Label: "Fruits", Count: func() int { return len(groupRows) }, Key: func(i int) any { return groupRows[i].label },
		RowLabel: func(i int) string { return groupRows[i].label }, RowKind: func(i int) base.ListRowKind { return groupRows[i].kind }, Selection: sel,
		Row: func(_ *core.Scope, r core.ListRow) core.Node {
			return core.Text{ContentFunc: func() string { return groupRows[r.Index()].label }}
		}, Style: core.Style{Height: core.Pt(300)}, ItemStyle: core.Style{Height: core.Pt(30)}}
}

// TestListGroups has headings and separators no key or press chooses,
// headings read as headings, separators not at all, and the options
// count only themselves.
func TestListGroups(t *testing.T) {
	var sel *base.Selection
	app := startDesktop(t, func(cx *core.Scope) core.Node {
		sel = base.NewSelection(cx, false)
		return grouped(sel)
	})
	if v := app.Find("label:Berries"); v.Props.Role != core.RoleHeader {
		t.Fatalf("a heading's role is %v", v.Props.Role)
	}
	if v := app.Find("label:Rule"); v.Props.Role == core.RoleOption || v.Events.Pressable() {
		t.Fatal("a separator is an option")
	}
	if p := app.Find("label:Banana").Props.Position; p.PosInSet != 3 || p.SetSize != 4 {
		t.Fatalf("Banana is %d of %d, want 3 of 4", p.PosInSet, p.SetSize)
	}
	app.Press("label:Apricot")
	app.Key("down")
	keysAre(t, sel, "Banana")
	app.Key("home")
	keysAre(t, sel, "Apple")
	app.Key("b")
	keysAre(t, sel, "Banana")
	app.Advance(time.Second)
	app.Key("f")
	keysAre(t, sel, "Banana")
}

// manyRows is a List of n rows labelled "Row i", 30 high in 300.
func manyRows(sel *base.Selection, n int) base.List {
	return base.List{TestID: "list", Label: "Rows", Count: func() int { return n }, Key: func(i int) any { return i },
		RowLabel: func(i int) string { return fmt.Sprint("Row ", i) }, Selection: sel,
		Row: func(_ *core.Scope, r core.ListRow) core.Node {
			return core.Text{ContentFunc: func() string { return fmt.Sprint("Row ", r.Index()) }}
		}, Style: core.Style{Height: core.Pt(300)}, ItemStyle: core.Style{Height: core.Pt(30)}}
}

// TestListFocusRows gives the keyboard focus to the rows: the chosen row
// is the one Tab stop, the focus follows the keys, and the focused row
// stays built while scrolled far away.
func TestListFocusRows(t *testing.T) {
	var sel *base.Selection
	ref := new(core.Ref)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		sel = base.NewSelection(cx, false)
		sel.Set(2)
		l := manyRows(sel, 200)
		l.FocusRows, l.Ref = true, ref
		return core.View{Style: core.Style{FlexGrow: 1}, Children: []core.Node{
			core.View{TestID: "before", Style: core.Style{Height: core.Pt(20)}, OnPress: func(core.PressEvent) {}}, l}}
	}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
	if app.Find("id:list").Props.Focusable || !app.Find("label:Row 2").Props.Focusable || app.Find("label:Row 0").Props.Focusable {
		t.Fatal("the chosen row is not the list's one stop")
	}
	app.Focus("id:before")
	app.Key("tab")
	if !app.Find("label:Row 2").Focused {
		t.Fatal("Tab did not reach the chosen row")
	}
	app.Key("down")
	if !app.Find("label:Row 3").Focused || sel.Cursor() != 3 {
		t.Fatalf("down left the focus off row 3, the cursor on %v", sel.Cursor())
	}
	ref.ScrollToIndex(150, false)
	app.Settle()
	if v := app.FindMounted("label:Row 3"); v == nil || !v.Focused {
		t.Fatal("scrolled away, the focused row is gone or lost the focus")
	}
	app.Key("down")
	if !app.Find("label:Row 4").Focused {
		t.Fatal("down from the kept row did not focus row 4")
	}
}

// TestListOrientationLoopAndPages moves a horizontal list with Left and
// Right, traded in a right-to-left layout, loops at its ends, and pages
// by PageSize.
func TestListOrientationLoopAndPages(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		t.Run(fmt.Sprint("rtl ", rtl), func(t *testing.T) {
			var sel *base.Selection
			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				sel = base.NewSelection(cx, false)
				l := manyRows(sel, 20)
				l.Horizontal, l.Loop, l.PageSize = true, true, 5
				l.Style = core.Style{Width: core.Pt(300), Height: core.Pt(40)}
				l.ItemStyle = core.Style{Width: core.Pt(30)}
				return l
			}, nsgotest.Environment(core.Environment{Idiom: core.IdiomDesktop, RTL: rtl}))
			forward, back := "right", "left"
			if rtl {
				forward, back = back, forward
			}
			app.Press("label:Row 0")
			app.Key(forward)
			keysAre(t, sel, 1)
			app.Key("down")
			keysAre(t, sel, 1)
			app.Key(back)
			app.Key(back)
			keysAre(t, sel, 19)
			app.Key(forward)
			keysAre(t, sel, 0)
			app.Key("pagedown")
			keysAre(t, sel, 5)
		})
	}
}

// TestListDeselectable clears a selection of one with a press, Space or
// Enter on its row.
func TestListDeselectable(t *testing.T) {
	var sel *base.Selection
	app := startDesktop(t, func(cx *core.Scope) core.Node {
		sel = base.NewSelection(cx, false)
		l := rowsOf(sel, nil)
		l.Deselectable = true
		return l
	})
	app.Press("label:Apple")
	app.Advance(time.Second)
	app.Press("label:Apple")
	keysAre(t, sel)
	cursorIs(t, sel, "Apple")
	app.Key("space")
	keysAre(t, sel, "Apple")
	app.Key("enter")
	keysAre(t, sel)
	app.Key("enter")
	keysAre(t, sel, "Apple")
}

// TestListCursorApart moves only the cursor of a CursorApart list with
// the arrows, toggles with a press, Space and Enter, extends with Shift,
// and has Mod+A choose every row or none, reporting why.
func TestListCursorApart(t *testing.T) {
	var sel *base.Selection
	var heard []string
	app := startDesktop(t, func(cx *core.Scope) core.Node {
		sel = base.NewSelection(cx, true)
		l := rowsOf(sel, nil)
		l.CursorApart = true
		l.OnSelectionChange = func(s *base.Selection, c base.ListChange) {
			heard = append(heard, fmt.Sprint("selection ", c.Reason, " ", len(s.Keys())))
		}
		l.OnCursorChange = func(key any, c base.ListChange) { heard = append(heard, fmt.Sprint("cursor ", c.Reason, " ", key)) }
		return l
	})
	app.Press("label:Apple")
	app.Key("down")
	app.Key("down")
	keysAre(t, sel, "Apple")
	cursorIs(t, sel, "Banana")
	app.Key("space")
	app.Key("down")
	app.Key("enter")
	keysAre(t, sel, "Apple", "Banana", "Blueberry")
	app.Press("label:Banana")
	keysAre(t, sel, "Apple", "Blueberry")
	app.Key("shift+down")
	keysAre(t, sel, "Banana", "Blueberry")
	app.Key("mod+a")
	keysAre(t, sel, listRows[0], listRows[1], listRows[2], listRows[3], listRows[4])
	app.Key("mod+a")
	keysAre(t, sel)
	app.Advance(time.Second)
	app.Key("a")
	keysAre(t, sel)
	cursorIs(t, sel, "Apple")
	n, k, p, ty, all := base.ListChangeNavigate, base.ListChangeKey, base.ListChangePress, base.ListChangeTypeahead, base.ListChangeSelectAll
	want := []string{
		fmt.Sprint("selection ", p, " 1"), fmt.Sprint("cursor ", n, " Apricot"), fmt.Sprint("cursor ", n, " Banana"),
		fmt.Sprint("selection ", k, " 2"), fmt.Sprint("cursor ", n, " Blueberry"), fmt.Sprint("selection ", k, " 3"),
		fmt.Sprint("selection ", p, " 2"), fmt.Sprint("selection ", n, " 2"), fmt.Sprint("selection ", all, " 5"),
		fmt.Sprint("selection ", all, " 0"), fmt.Sprint("cursor ", ty, " Apple"),
	}
	if !slices.Equal(heard, want) {
		t.Fatalf("heard\n%q\nwant\n%q", heard, want)
	}
}

// TestListChangeReasons tells a press, the keys and typeahead apart, with
// the device, and runs OnLoadMore as the keys reach the last row.
func TestListChangeReasons(t *testing.T) {
	var changes []base.ListChange
	loads := 0
	app := startDesktop(t, func(cx *core.Scope) core.Node {
		l := rowsOf(base.NewSelection(cx, false), nil)
		l.OnSelectionChange = func(_ *base.Selection, c base.ListChange) { changes = append(changes, c) }
		l.OnLoadMore = func() { loads++ }
		return l
	})
	loads = 0
	app.Press("label:Apple")
	app.Key("down")
	app.Key("c")
	app.Key("end")
	app.Key("end")
	want := []base.ListChangeReason{base.ListChangePress, base.ListChangeNavigate, base.ListChangeTypeahead}
	if len(changes) != len(want) {
		t.Fatalf("heard %d changes, want %d", len(changes), len(want))
	}
	for i, c := range changes {
		if c.Reason != want[i] {
			t.Errorf("change %d's reason is %v, want %v", i, c.Reason, want[i])
		}
	}
	if changes[0].Press.Keyboard || !changes[1].Press.Keyboard {
		t.Error("the changes do not tell the press from the key")
	}
	if loads != 1 {
		t.Errorf("reaching the last row loaded %d times, want once", loads)
	}
}

// TestListPassesViewability hands the app's viewability to core.List and
// still scrolls the cursor's row into view whole.
func TestListPassesViewability(t *testing.T) {
	var sel *base.Selection
	var viewable []core.ViewToken
	app := startDesktop(t, func(cx *core.Scope) core.Node {
		sel = base.NewSelection(cx, false)
		l := manyRows(sel, 50)
		l.ViewabilityConfig = core.ViewabilityConfig{ItemVisiblePercentThreshold: 1}
		l.OnViewableItemsChange = func(v core.ViewableItems) { viewable = v.Viewable }
		return l
	})
	if len(viewable) == 0 || viewable[0].Index != 0 {
		t.Fatalf("the app heard %v as viewable", viewable)
	}
	app.Press("label:Row 0")
	for range 12 {
		app.Key("down")
	}
	row := app.Find("label:Row 12")
	if row.Frame.Size.Height == 0 || len(viewable) == 0 || viewable[len(viewable)-1].Index < 12 {
		t.Fatalf("row 12 is not in view: the app hears %v", viewable)
	}
}
