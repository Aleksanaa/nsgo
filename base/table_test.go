package base_test

import (
	"testing"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestTableGivesRowsATablesRoles(t *testing.T) {
	cell := func(s string) core.Node { return base.TableCell{Children: []core.Node{core.Text{Content: s}}} }
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return base.Table{Label: "Invoices", TestID: "table", Children: []core.Node{
			base.TableHeader{Children: []core.Node{base.TableRow{Children: []core.Node{
				base.TableHead{Children: []core.Node{core.Text{Content: "Invoice"}}},
				base.TableHead{Children: []core.Node{core.Text{Content: "Amount"}}},
			}}}},
			base.TableBody{Children: []core.Node{base.TableRow{TestID: "row", Children: []core.Node{cell("INV001"), cell("$250.00")}}}},
			base.TableCaption{Children: []core.Node{core.Text{Content: "Recent invoices"}}},
		}}
	})
	if v := app.Find("id:table"); v.Props.Role != core.RoleTable || v.Props.Label != "Invoices" {
		t.Fatalf("table role %v label %q", v.Props.Role, v.Props.Label)
	}
	if n := len(app.Query("role:columnheader")); n != 2 {
		t.Errorf("%d column headers, want 2", n)
	}
	row := app.Find("id:row")
	if row.Props.Role != core.RoleRow || len(row.Children) != 2 || row.Children[1].Frame.Origin.X == 0 {
		t.Errorf("a row lays its cells side by side as a row")
	}
	app.Find("role:cell INV001")
}

var desktop = nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop})

// gridRows names three rows of two cells each: r0, r0c0, r0c1 and so on.
func gridRows(n int, row func(i int, cells []core.Node) core.Node) []core.Node {
	var rows []core.Node
	for i := range n {
		id := "r" + string(rune('0'+i))
		rows = append(rows, row(i, []core.Node{
			base.TableRowHeader{TestID: id + "c0", Children: []core.Node{core.Text{Content: id}}},
			base.TableCell{TestID: id + "c1", Children: []core.Node{core.Text{Content: "value"}}},
		}))
	}
	return rows
}

func TestTableGridIsOneStopTheArrowsMoveThroughByRowAndCell(t *testing.T) {
	var selected *core.Signal[int]
	pressed := -1
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		selected = core.NewSignal(cx, 1)
		return core.View{Children: []core.Node{
			base.Button{TestID: "before", OnPress: func(core.PressEvent) {}, Style: core.Style{Height: core.Pt(20)}},
			base.Table{TestID: "grid", Label: "Files", Mode: base.TableGrid, MultiSelectable: true, Children: []core.Node{
				base.TableHeader{Children: []core.Node{base.TableRow{TestID: "head", Children: []core.Node{
					base.TableHead{Children: []core.Node{core.Text{Content: "Name"}}},
				}}}},
				base.TableBody{Children: gridRows(3, func(i int, cells []core.Node) core.Node {
					return base.TableRow{TestID: "r" + string(rune('0'+i)), Children: cells,
						Selected: func() bool { return selected.Get() == i },
						OnPress:  func() { pressed = i; selected.Set(i) }}
				})},
			}},
			base.Button{TestID: "after", OnPress: func(core.PressEvent) {}, Style: core.Style{Height: core.Pt(20)}},
		}}
	}, desktop)
	ids := []string{"before", "head", "r0", "r0c0", "r0c1", "r1", "r1c0", "r1c1", "r2", "r2c0", "r2c1", "after"}
	if p := app.Find("id:grid").Props; p.Role != core.RoleGrid || !p.MultiSelectable {
		t.Fatalf("grid role %v, multiselectable %v", p.Role, p.MultiSelectable)
	}
	if p := app.Find("id:r1").Props; !p.Selected || !p.SelectionItem || app.Find("id:r0").Props.Selected || !app.Find("id:r0").Props.SelectionItem {
		t.Errorf("rows report their selection: %+v", p)
	}
	if n := len(app.Query("role:rowheader")); n != 3 {
		t.Errorf("%d row headers, want 3", n)
	}
	app.Focus("id:before")
	app.Key("Tab")
	if got := focused(app, ids...); got != "r1" {
		t.Fatalf("Tab enters at %q, want the selected row", got)
	}
	steps := []struct{ key, want string }{
		{"down", "r2"}, {"down", "r2"}, {"right", "r2c0"}, {"right", "r2c1"}, {"right", "r2c1"},
		{"up", "r1c1"}, {"home", "r1c0"}, {"end", "r1c1"}, {"mod+home", "r0c1"}, {"left", "r0c0"},
		{"left", "r0"}, {"left", "r0"}, {"end", "r2"}, {"home", "r0"}, {"mod+end", "r2"},
	}
	for _, s := range steps {
		app.Key(s.key)
		if got := focused(app, ids...); got != s.want {
			t.Fatalf("%s reached %q, want %q", s.key, got, s.want)
		}
	}
	app.Key("Tab")
	if got := focused(app, ids...); got != "after" {
		t.Fatalf("Tab went to %q, want out of the grid", got)
	}
	app.Key("shift+Tab")
	if got := focused(app, ids...); got != "r2" {
		t.Fatalf("shift+Tab came back to %q, want the row the focus left", got)
	}
	app.Press("id:r0c1")
	if got := focused(app, ids...); got != "r0c1" || pressed != 0 || selected.GetUntracked() != 0 {
		t.Fatalf("a press on a cell focused %q and pressed row %d", got, pressed)
	}
	app.Key("down")
	app.Key("space")
	if pressed != 1 {
		t.Errorf("space on a cell pressed row %d, want 1", pressed)
	}
}

func TestTableTreeGridExpandsCollapsesAndGoesToTheParent(t *testing.T) {
	var open *core.Signal[bool]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		open = core.NewSignal(cx, false)
		row := func(id string, level, pos, size int, expanded func() bool, cells ...core.Node) core.Node {
			r := base.TableRow{TestID: id, Children: cells, Level: func() int { return level },
				SetPosition: func() (int, int) { return pos, size }}
			if expanded != nil {
				r.Expanded, r.OnExpandedChange = expanded, open.Set
			}
			return r
		}
		cell := func(id string) core.Node {
			return base.TableCell{TestID: id, Children: []core.Node{core.Text{Content: id}}}
		}
		return base.Table{TestID: "tree", Label: "Requests", Mode: base.TableTreeGrid, Children: []core.Node{
			row("page", 1, 1, 2, open.Get, cell("page-cell")),
			core.Show{When: open.Get, Then: func(*core.Scope) core.Node {
				return row("script", 2, 1, 1, nil, cell("script-cell"))
			}},
			row("font", 1, 2, 2, nil, cell("font-cell")),
		}}
	}, desktop)
	ids := []string{"page", "page-cell", "script", "script-cell", "font", "font-cell"}
	focused := func(app *nsgotest.App, ids ...string) string {
		for _, id := range ids {
			if v := app.Query("id:" + id); len(v) == 1 && v[0].Focused {
				return id
			}
		}
		return ""
	}
	if p := app.Find("id:tree").Props; p.Role != core.RoleTreeGrid {
		t.Fatalf("tree grid role %v", p.Role)
	}
	page := app.Find("id:page").Props
	if page.Level != 1 || !page.Expandable || page.Expanded || page.Position.PosInSet != 1 || page.Position.SetSize != 2 {
		t.Fatalf("branch row props %+v", page)
	}
	if p := app.Find("id:font").Props; p.Expandable {
		t.Errorf("a leaf row is expandable")
	}
	app.Key("Tab")
	app.Key("right")
	if !open.GetUntracked() || focused(app, ids...) != "page" {
		t.Fatalf("right on a collapsed row: open %v, focus on %q", open.GetUntracked(), focused(app, ids...))
	}
	app.Key("down")
	if got := focused(app, ids...); got != "script" || app.Find("id:script").Props.Level != 2 {
		t.Fatalf("down from the expanded row reached %q, want its child", got)
	}
	app.Key("left")
	if got := focused(app, ids...); got != "page" {
		t.Fatalf("left on a child reached %q, want its parent", got)
	}
	app.Key("right")
	if got := focused(app, ids...); got != "page-cell" || !open.GetUntracked() {
		t.Fatalf("right on an expanded row reached %q, want its first cell", got)
	}
	app.Key("left")
	app.Key("left")
	if got := focused(app, ids...); got != "page" || open.GetUntracked() {
		t.Fatalf("left on an expanded row: focus on %q, open %v", got, open.GetUntracked())
	}
	app.Key("down")
	if got := focused(app, ids...); got != "font" {
		t.Fatalf("down past the collapsed row reached %q", got)
	}
}

func TestTableGridMovesThroughAVirtualizedListsRows(t *testing.T) {
	const count = 200
	list := new(core.Ref)
	var spareRows int
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return base.Table{TestID: "grid", Label: "Log", Mode: base.TableGrid, Style: core.Style{Height: core.Pt(300)},
			RowCount:  func() int { return count },
			RevealRow: func(i int) { list.ScrollToIndex(i, false) },
			Children: []core.Node{
				base.TableHeader{Children: []core.Node{base.TableRow{TestID: "head", Children: []core.Node{
					base.TableHead{Children: []core.Node{core.Text{Content: "Line"}}},
				}}}},
				core.List{Ref: list, Count: func() int { return count }, EstimatedSize: 20, Style: core.Style{FlexGrow: 1},
					Row: func(cx *core.Scope, row core.ListRow) core.Node {
						cx.Cleanup(func() { spareRows++ })
						return base.TableRow{Index: row.Index, Style: core.Style{Height: core.Pt(20)}, Children: []core.Node{
							base.TableCell{Children: []core.Node{core.Text{ContentFunc: func() string { return "line " + itoa(row.Index()) }}}},
						}}
					}},
			}}
	}, desktop)
	if p := app.Find("id:grid").Props.Position; p.RowCount != count+1 {
		t.Fatalf("grid row count %d, want %d with its header", p.RowCount, count+1)
	}
	if p := app.Find("id:head").Props.Position; p.RowIndex != 1 {
		t.Errorf("header row index %d", p.RowIndex)
	}
	if p := app.Find("role:row line 0").Props.Position; p.RowIndex != 2 {
		t.Errorf("first body row index %d, want 2", p.RowIndex)
	}
	app.Key("Tab")
	app.Key("mod+end")
	app.Settle()
	last := app.Find("role:row line 199")
	if !last.Focused || last.Props.Position.RowIndex != count+1 {
		t.Fatalf("mod+end did not focus the last row as it rendered: focused %v, index %d", last.Focused, last.Props.Position.RowIndex)
	}
	app.Key("mod+home")
	app.Settle()
	if first := app.Find("role:row line 0"); !first.Focused {
		t.Fatal("mod+home did not focus the first row through a reused cell")
	}
	app.Key("up")
	if first := app.Find("role:row line 0"); !first.Focused {
		t.Fatal("up from the first row moved")
	}
	if spareRows != 0 {
		t.Errorf("%d rows were disposed rather than kept spare", spareRows)
	}
}

func TestTableGridLeavesOutTheRowsOfSpareCells(t *testing.T) {
	var count *core.Signal[int]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		count = core.NewSignal(cx, 5)
		return base.Table{Label: "Log", Mode: base.TableGrid, Style: core.Style{Height: core.Pt(300)}, RowCount: count.Get,
			Children: []core.Node{core.List{Count: count.Get, EstimatedSize: 20, Style: core.Style{FlexGrow: 1},
				Row: func(cx *core.Scope, row core.ListRow) core.Node {
					return base.TableRow{Index: row.Index, Style: core.Style{Height: core.Pt(20)}, Children: []core.Node{
						base.TableCell{Children: []core.Node{core.Text{ContentFunc: func() string { return "line " + itoa(row.Index()) }}}},
					}}
				}}}}
	}, desktop)
	app.Key("Tab")
	app.Key("mod+end")
	if !app.Find("role:row line 4").Focused {
		t.Fatal("mod+end did not reach the last row")
	}
	count.Set(2)
	app.Settle()
	// The spare cells stay mounted, hidden, as they wait to show rows.
	stops := 0
	for _, v := range app.Query("role:row") {
		if v.Props.Focusable {
			stops++
		}
	}
	if mounted := len(app.QueryMounted("role:row")); stops != 1 || mounted != 5 || !app.Find("role:row line 0").Props.Focusable {
		t.Fatalf("%d rows shown are stops with %d mounted, want the first row alone with the spare rows left out", stops, mounted)
	}
	app.Key("Tab")
	if !app.Find("role:row line 0").Focused {
		t.Fatal("Tab did not come back to the first row")
	}
	app.Key("down")
	app.Key("down")
	if !app.Find("role:row line 1").Focused {
		t.Fatal("down went past the list's last row")
	}
	if p := app.Find("role:row line 1").Props.Position; p.RowIndex != 2 {
		t.Errorf("row index %d", p.RowIndex)
	}
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	s := ""
	for ; i > 0; i /= 10 {
		s = string(rune('0'+i%10)) + s
	}
	return s
}
