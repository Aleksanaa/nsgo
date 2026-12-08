package base_test

import (
	"slices"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestSwipeActionsTrailingRevealPressAndBounce(t *testing.T) {
	var events []string
	var openSide *core.Signal[base.SwipeSide]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		openSide = core.NewSignal(cx, base.SwipeClosed)
		return core.View{Style: core.Style{Width: core.Pt(390)}, Children: []core.Node{
			base.SwipeActions{
				TestID:       "row",
				OnOpenChange: func(side base.SwipeSide) { openSide.Set(side) },
				Trailing: []base.SwipeAction{
					{Label: "Delete", Role: base.SwipeActionDestructive, OnPress: func() { events = append(events, "delete") }},
					{Label: "Archive", OnPress: func() { events = append(events, "archive") }},
				},
				Child: core.View{
					TestID:  "body",
					Style:   core.Style{Height: core.Pt(52), Padding: core.All(12)},
					OnPress: func(core.PressEvent) { events = append(events, "body") },
					Children: []core.Node{
						core.Text{Content: "report.pdf"},
					},
				},
			},
		}}
	})

	// At rest, pressing the body fires body's OnPress.
	app.Press("id:body")
	if !slices.Equal(events, []string{"body"}) {
		t.Fatalf("at rest press events = %v, want [body]", events)
	}
	events = nil

	// Short drag below threshold bounces closed (use Pan so velocity is 0).
	app.Pan("id:row", core.Point{X: -12}, core.Point{X: -20})
	if openSide.Get() != base.SwipeClosed {
		t.Fatalf("short swipe opened %v, want SwipeClosed", openSide.Get())
	}

	// Swipe left past open threshold (0.4 * 148 = 59.2) and below full swipe (0.55 * 390 = 214.5).
	app.Pan("id:row", core.Point{X: -20}, core.Point{X: -100})
	if openSide.Get() != base.SwipeTrailing {
		t.Fatalf("swipe left openSide = %v, want SwipeTrailing", openSide.Get())
	}

	// Tapping the foreground row while open closes it without triggering body's OnPress.
	app.PressAt("id:row", core.Point{X: 40, Y: 26})
	if openSide.Get() != base.SwipeClosed {
		t.Fatalf("tap on open row left %v, want SwipeClosed", openSide.Get())
	}
	if len(events) != 0 {
		t.Fatalf("dismiss tap triggered %v, want none", events)
	}

	// Reveal again and press Archive.
	app.SwipeAction("id:row", "Archive")
	if !slices.Equal(events, []string{"archive"}) {
		t.Fatalf("SwipeAction Archive events = %v, want [archive]", events)
	}
	if openSide.Get() != base.SwipeClosed {
		t.Fatalf("after action press openSide = %v, want SwipeClosed", openSide.Get())
	}
}

func TestSwipeActionsFullSwipeDestructiveAndCustom(t *testing.T) {
	var events []string
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.View{Style: core.Style{Width: core.Pt(390)}, Children: []core.Node{
			// Default: destructive first trailing action supports full swipe.
			base.SwipeActions{
				TestID: "destructive",
				Trailing: []base.SwipeAction{
					{Label: "Delete", Role: base.SwipeActionDestructive, OnPress: func() { events = append(events, "delete") }},
				},
				Child: core.View{Style: core.Style{Height: core.Pt(48)}, Children: []core.Node{core.Text{Content: "Download.zip"}}},
			},
			// Default: non-destructive action does NOT full-swipe unless opted in.
			base.SwipeActions{
				TestID: "normal",
				Trailing: []base.SwipeAction{
					{Label: "Archive", OnPress: func() { events = append(events, "archive") }},
				},
				Child: core.View{Style: core.Style{Height: core.Pt(48)}, Children: []core.Node{core.Text{Content: "Notes.txt"}}},
			},
			// Triage row: left swipe snoozes, right swipe marks done (both full-swipe enabled).
			base.SwipeActions{
				TestID:            "triage",
				FullSwipeLeading:  true,
				FullSwipeTrailing: true,
				Leading: []base.SwipeAction{
					{Name: "done", Label: "Done", OnPress: func() { events = append(events, "done") }},
				},
				Trailing: []base.SwipeAction{
					{Name: "snooze", Label: "Snooze", OnPress: func() { events = append(events, "snooze") }},
				},
				Child: core.View{Style: core.Style{Height: core.Pt(48)}, Children: []core.Node{core.Text{Content: "Triage item"}}},
			},
			// FullSwipeDisabled blocks full swipe even on destructive actions.
			base.SwipeActions{
				TestID:            "nodel",
				FullSwipeDisabled: true,
				Trailing: []base.SwipeAction{
					{Label: "Delete", Role: base.SwipeActionDestructive, OnPress: func() { events = append(events, "nodel") }},
				},
				Child: core.View{Style: core.Style{Height: core.Pt(48)}, Children: []core.Node{core.Text{Content: "Protected"}}},
			},
		}}
	})

	// Full swipe left past 0.55 * 390 = 214.5 triggers destructive Delete.
	app.Pan("id:destructive", core.Point{X: -40}, core.Point{X: -260})
	if !slices.Equal(events, []string{"delete"}) {
		t.Fatalf("full swipe destructive events = %v, want [delete]", events)
	}
	events = nil

	// Full swipe on non-destructive action only reveals, does not run.
	app.Pan("id:normal", core.Point{X: -40}, core.Point{X: -260})
	if len(events) != 0 {
		t.Fatalf("full swipe non-destructive ran %v, want none", events)
	}

	// FullSwipeDisabled prevents destructive full swipe.
	app.Pan("id:nodel", core.Point{X: -40}, core.Point{X: -260})
	if len(events) != 0 {
		t.Fatalf("FullSwipeDisabled ran %v, want none", events)
	}

	// Triage: full swipe left snoozes, full swipe right marks done.
	app.Pan("id:triage", core.Point{X: -40}, core.Point{X: -260})
	app.Advance(time.Second)
	app.Pan("id:triage", core.Point{X: 40}, core.Point{X: 260})
	app.Advance(time.Second)
	if !slices.Equal(events, []string{"snooze", "done"}) {
		t.Fatalf("triage full swipes = %v, want [snooze done]", events)
	}
}

func TestSwipeActionsAccessibilityAndProps(t *testing.T) {
	var ran []string
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.View{Style: core.Style{Width: core.Pt(390)}, Children: []core.Node{
			base.SwipeActions{
				TestID: "row",
				Leading: []base.SwipeAction{
					{Name: "mark-done", Label: "Mark Done", OnPress: func() { ran = append(ran, "done") }},
					{Name: "skip-disabled", Label: "Disabled Action", Disabled: true, OnPress: func() { ran = append(ran, "bad") }},
				},
				Trailing: []base.SwipeAction{
					{Label: "Delete", Role: base.SwipeActionDestructive, OnPress: func() { ran = append(ran, "delete") }},
				},
				Child: core.View{Style: core.Style{Height: core.Pt(48)}, Children: []core.Node{
					core.Text{Content: "Quarterly Report"},
				}},
			},
		}}
	})

	row := app.Find("id:row")
	if row.Props.Accessible != core.AccessibleYes {
		t.Fatalf("row Accessible = %v, want AccessibleYes", row.Props.Accessible)
	}
	// Hidden trays must not pollute the row's auto-collected accessible label.
	if row.Props.Label != "Quarterly Report" {
		t.Fatalf("row Label = %q, want %q", row.Props.Label, "Quarterly Report")
	}
	wantActions := []core.AccessibilityAction{
		{Name: "mark-done", Label: "Mark Done"},
		{Name: "Delete", Label: "Delete"},
	}
	if got := row.Props.ActionList(); !slices.Equal(got, wantActions) {
		t.Fatalf("row ActionList = %+v, want %+v", got, wantActions)
	}

	// VoiceOver / TalkBack invoke actions directly without swiping.
	app.AccessibilityAction("id:row", "mark-done")
	app.AccessibilityAction("id:row", "Delete")
	if !slices.Equal(ran, []string{"done", "delete"}) {
		t.Fatalf("accessibility actions ran = %v, want [done delete]", ran)
	}
}

func TestSwipeActionLabelFuncUpdatesInPlace(t *testing.T) {
	var pinned *core.Signal[bool]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		pinned = core.NewSignal(cx, false)
		return core.View{Style: core.Style{Width: core.Pt(390)}, Children: []core.Node{
			base.SwipeActions{
				TestID: "row",
				Leading: []base.SwipeAction{{
					Name: "pin",
					LabelFunc: func() string {
						if pinned.Get() {
							return "Unpin"
						}
						return "Pin"
					},
					OnPress: func() { pinned.Set(!pinned.GetUntracked()) },
				}},
				Child: core.View{Style: core.Style{Height: core.Pt(48)}, Children: []core.Node{core.Text{Content: "Note"}}},
			},
		}}
	})

	if got := app.Find("id:row").Props.ActionList(); len(got) != 1 || got[0] != (core.AccessibilityAction{Name: "pin", Label: "Pin"}) {
		t.Fatalf("initial ActionList = %+v, want [{pin Pin}]", got)
	}
	app.SwipeAction("id:row", "Pin")
	if !pinned.Get() {
		t.Fatal("pin did not toggle on")
	}
	if got := app.Find("id:row").Props.ActionList(); len(got) != 1 || got[0] != (core.AccessibilityAction{Name: "pin", Label: "Unpin"}) {
		t.Fatalf("updated ActionList = %+v, want [{pin Unpin}]", got)
	}
	app.SwipeAction("id:row", "Unpin")
	if pinned.Get() {
		t.Fatal("pin did not toggle off")
	}
}

func TestSwipeActionsNsgotestStepLeadingTrailingAndChildSelector(t *testing.T) {
	var ran []string
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.View{Style: core.Style{Width: core.Pt(390)}, Children: []core.Node{
			base.SwipeActions{
				TestID: "row",
				Leading: []base.SwipeAction{
					{Name: "pin", Label: "Pin", OnPress: func() { ran = append(ran, "pin") }},
				},
				Trailing: []base.SwipeAction{
					{Label: "Delete", Role: base.SwipeActionDestructive, OnPress: func() { ran = append(ran, "delete") }},
					{Label: "Snooze", OnPress: func() { ran = append(ran, "snooze") }},
				},
				Child: core.View{Style: core.Style{Height: core.Pt(48)}, Children: []core.Node{
					core.Text{Content: "Inbox message"},
				}},
			},
		}}
	})

	// Trigger by Name on leading side.
	app.SwipeAction("id:row", "pin")
	// Trigger by Label on trailing side via a child text selector.
	app.SwipeAction("text:Inbox message", "Snooze")
	app.SwipeAction("id:row", "Delete")
	if !slices.Equal(ran, []string{"pin", "snooze", "delete"}) {
		t.Fatalf("SwipeAction ran = %v, want [pin snooze delete]", ran)
	}
}

func TestSwipeActionsRTL(t *testing.T) {
	var ran []string
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.View{Style: core.Style{Width: core.Pt(390)}, Children: []core.Node{
			base.SwipeActions{
				TestID: "row",
				Trailing: []base.SwipeAction{
					{Label: "Delete", Role: base.SwipeActionDestructive, OnPress: func() { ran = append(ran, "delete") }},
				},
				Leading: []base.SwipeAction{
					{Label: "Pin", OnPress: func() { ran = append(ran, "pin") }},
				},
				Child: core.View{Style: core.Style{Height: core.Pt(48)}, Children: []core.Node{core.Text{Content: "RTL row"}}},
			},
		}}
	}, nsgotest.Environment(core.Environment{RTL: true}))

	// In RTL, trailing is on the physical left, so a full swipe RIGHT (+X) runs Delete.
	app.Pan("id:row", core.Point{X: 40}, core.Point{X: 260})
	if !slices.Equal(ran, []string{"delete"}) {
		t.Fatalf("RTL full swipe right = %v, want [delete]", ran)
	}
	ran = nil

	// nsgotest.SwipeAction automatically follows RTL tray placement.
	app.SwipeAction("id:row", "Delete")
	app.SwipeAction("id:row", "Pin")
	if !slices.Equal(ran, []string{"delete", "pin"}) {
		t.Fatalf("RTL SwipeAction = %v, want [delete pin]", ran)
	}
}

func TestSwipeActionsGroupContextMenuAndEscape(t *testing.T) {
	var ran []string
	var open0, open1 *core.Signal[base.SwipeSide]
	var group *base.SwipeActionsGroup
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		open0 = core.NewSignal(cx, base.SwipeClosed)
		open1 = core.NewSignal(cx, base.SwipeClosed)
		group = base.NewSwipeActionsGroup()
		row := func(id, title string, sig *core.Signal[base.SwipeSide]) core.Node {
			return base.SwipeActions{
				TestID:       id,
				Group:        group,
				OnOpenChange: sig.Set,
				Trailing: []base.SwipeAction{
					{Label: "Delete", Role: base.SwipeActionDestructive, OnPress: func() { ran = append(ran, id+":delete") }},
				},
				Child: core.View{Style: core.Style{Height: core.Pt(48)}, Children: []core.Node{core.Text{Content: title}}},
			}
		}
		return core.View{Style: core.Style{Width: core.Pt(390)}, Children: []core.Node{
			row("r0", "First", open0),
			row("r1", "Second", open1),
		}}
	}, nsgotest.Idiom(core.IdiomDesktop))

	// Open r0, then open r1: group closes r0.
	app.Pan("id:r0", core.Point{X: -20}, core.Point{X: -90})
	if open0.Get() != base.SwipeTrailing {
		t.Fatalf("r0 open = %v, want SwipeTrailing", open0.Get())
	}
	app.Pan("id:r1", core.Point{X: -20}, core.Point{X: -90})
	if open0.Get() != base.SwipeClosed || open1.Get() != base.SwipeTrailing {
		t.Fatalf("after opening r1: r0=%v r1=%v, want Closed/Trailing", open0.Get(), open1.Get())
	}

	// Escape closes the open row.
	app.Key("escape")
	if open1.Get() != base.SwipeClosed {
		t.Fatalf("after Escape: r1=%v, want SwipeClosed", open1.Get())
	}

	// Secondary click opens context menu with the swipe action.
	app.RightClick("id:r0")
	app.Press("role:menuitem Delete")
	if !slices.Equal(ran, []string{"r0:delete"}) {
		t.Fatalf("context menu ran = %v, want [r0:delete]", ran)
	}
}

func TestSwipeActionsInCoreListWithResetKey(t *testing.T) {
	type item struct {
		id    string
		title string
	}
	var items *core.Signal[[]item]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		items = core.NewSignalFunc(cx, []item{
			{id: "a", title: "archive.tar.gz"},
			{id: "b", title: "manual.pdf"},
			{id: "c", title: "photo.png"},
		}, slices.Equal)
		group := base.NewSwipeActionsGroup()
		return core.List{
			Style:         core.Style{Height: core.Pt(240)},
			EstimatedSize: 48,
			Count:         func() int { return len(items.Get()) },
			Key:           func(i int) any { return items.Get()[i].id },
			Row: func(cx *core.Scope, row core.ListRow) core.Node {
				current := func() (item, bool) {
					list := items.Get()
					i := row.Index()
					if i < 0 || i >= len(list) {
						return item{}, false
					}
					return list[i], true
				}
				return base.SwipeActions{
					Group: group,
					ResetKey: func() any {
						if it, ok := current(); ok {
							return it.id
						}
						return ""
					},
					TrailingFunc: func() []base.SwipeAction {
						it, ok := current()
						if !ok {
							return nil
						}
						return []base.SwipeAction{{
							Label: "Delete",
							Role:  base.SwipeActionDestructive,
							OnPress: func() {
								items.Update(func(list []item) []item {
									return slices.DeleteFunc(slices.Clone(list), func(x item) bool { return x.id == it.id })
								})
							},
						}}
					},
					Child: core.View{
						Style: core.Style{Height: core.Pt(48), Padding: core.All(12)},
						Children: []core.Node{
							core.Text{ContentFunc: func() string {
								if it, ok := current(); ok {
									return it.title
								}
								return ""
							}},
						},
					},
				}
			},
		}
	})

	app.SwipeAction("text:manual.pdf", "Delete")
	if app.Exists("text:manual.pdf") {
		t.Fatal("manual.pdf still shown after SwipeAction Delete")
	}
	if !app.Exists("text:archive.tar.gz") || !app.Exists("text:photo.png") {
		t.Fatal("remaining rows missing after delete")
	}

	// Full swipe removes another row cleanly.
	app.Pan("text:archive.tar.gz", core.Point{X: -40}, core.Point{X: -260})
	if app.Exists("text:archive.tar.gz") {
		t.Fatal("archive.tar.gz still shown after full swipe")
	}
	if got := len(items.Get()); got != 1 {
		t.Fatalf("items len = %d, want 1", got)
	}
}

func TestSwipeActionsControlledDisabledKeepOpenAndNoContextMenu(t *testing.T) {
	var open *core.Signal[base.SwipeSide]
	var disabled *core.Signal[bool]
	var allowOpen bool
	var events []string

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		open = core.NewSignal(cx, base.SwipeClosed)
		disabled = core.NewSignal(cx, false)
		return core.View{Style: core.Style{Width: core.Pt(390)}, Children: []core.Node{
			base.SwipeActions{
				TestID:        "controlled",
				Open:          open.Get,
				Disabled:      disabled.Get,
				NoContextMenu: true,
				OnOpenChange: func(side base.SwipeSide) {
					if allowOpen || side == base.SwipeClosed {
						open.Set(side)
					}
				},
				Trailing: []base.SwipeAction{
					{Label: "Pin", KeepOpen: true, OnPress: func() { events = append(events, "pin") }},
				},
				Child: core.View{Style: core.Style{Height: core.Pt(48)}, Children: []core.Node{core.Text{Content: "Controlled"}}},
			},
		}}
	}, nsgotest.Idiom(core.IdiomDesktop))

	// NoContextMenu leaves EventContextMenu unset on the root.
	if app.Find("id:controlled").Events.Has(nsgotest.EventContextMenu) {
		t.Fatal("NoContextMenu row still registers EventContextMenu")
	}

	// Controlled refusal: swipe does not stay open when allowOpen is false.
	app.Drag("id:controlled", core.Point{X: -100})
	if open.Get() != base.SwipeClosed {
		t.Fatalf("refused controlled open = %v, want SwipeClosed", open.Get())
	}

	// Programmatic Open reveals the button; KeepOpen leaves it open after press.
	allowOpen = true
	open.Set(base.SwipeTrailing)
	app.Settle()
	app.SwipeAction("id:controlled", "Pin")
	if !slices.Equal(events, []string{"pin"}) {
		t.Fatalf("KeepOpen action events = %v, want [pin]", events)
	}
	if open.Get() != base.SwipeTrailing {
		t.Fatalf("KeepOpen left open = %v, want SwipeTrailing", open.Get())
	}

	// Turning Disabled on closes the open row and removes accessibility actions.
	disabled.Set(true)
	app.Settle()
	if open.Get() != base.SwipeClosed {
		t.Fatalf("disabled left open = %v, want SwipeClosed", open.Get())
	}
	if got := app.Find("id:controlled").Props.ActionList(); len(got) != 0 {
		t.Fatalf("disabled ActionList = %+v, want empty", got)
	}
}

func TestSwipeActionsDragAndVerticalScrollCoexistence(t *testing.T) {
	var deleted []int
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.List{
			TestID:        "list",
			Style:         core.Style{Height: core.Pt(160)},
			EstimatedSize: 48,
			Count:         func() int { return 20 },
			Key:           func(i int) any { return i },
			Row: func(cx *core.Scope, row core.ListRow) core.Node {
				return base.SwipeActions{
					TrailingFunc: func() []base.SwipeAction {
						idx := row.Index()
						return []base.SwipeAction{{
							Label:   "Delete",
							Role:    base.SwipeActionDestructive,
							OnPress: func() { deleted = append(deleted, idx) },
						}}
					},
					Child: core.View{
						Style:    core.Style{Height: core.Pt(48), Padding: core.All(12)},
						Children: []core.Node{core.Text{ContentFunc: func() string { return "Row" }}},
					},
				}
			},
		}
	})

	// Vertical drag scrolls the list without activating a row's horizontal swipe.
	app.Drag("id:list", core.Point{Y: -120})
	if len(deleted) != 0 {
		t.Fatalf("vertical drag triggered swipe actions: %v", deleted)
	}
	if app.Find("id:list").Offset.Y <= 0 {
		t.Fatal("vertical drag did not scroll the list")
	}
}
