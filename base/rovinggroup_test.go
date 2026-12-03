package base_test

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// rovingApp is a group of views a, b, c and d, d disabled, with a button
// after them, each view reporting its activations.
func rovingApp(t *testing.T, opts base.RovingOptions, activated *[]string, group **base.RovingGroup) (*nsgotest.App, map[string]*core.Ref) {
	t.Helper()
	refs := map[string]*core.Ref{}
	return nsgotest.Start(t, func(cx *core.Scope) core.Node {
		var items []core.Node
		for _, name := range []string{"a", "b", "c", "d"} {
			items = append(items, core.Func(func(cx *core.Scope) core.Node {
				g := base.UseRovingGroup(cx)
				refs[name] = new(core.Ref)
				return g.Join(cx, core.View{Ref: refs[name], TestID: name, Style: core.Style{Width: core.Pt(20), Height: core.Pt(20)}, OnPress: func(core.PressEvent) { *activated = append(*activated, "press "+name) },
					Disabled: func() bool { return name == "d" }},
					base.RovingItem{Current: func() bool { return name == "b" }, Activate: func() { *activated = append(*activated, name) }})
			}))
		}
		return core.View{Children: []core.Node{
			core.Func(func(cx *core.Scope) core.Node {
				*group = base.NewRovingGroup(cx, opts)
				return core.View{Children: append(items, (*group).Keys())}
			}),
			base.Button{TestID: "after", OnPress: func(core.PressEvent) {}, Style: core.Style{Width: core.Pt(20), Height: core.Pt(20)}},
		}}
	}, onDesktop), refs
}

var rovingIDs = []string{"a", "b", "c", "d", "after"}

func TestRovingGroupOrientationHomeEndAndLoop(t *testing.T) {
	var activated []string
	var g *base.RovingGroup
	app, _ := rovingApp(t, base.RovingOptions{Orientation: base.OrientationVertical, HomeEnd: true, NoLoop: true}, &activated, &g)
	app.Key("Tab")
	if got := focused(app, rovingIDs...); got != "b" || g.Stop() == nil || g.Focused() != g.Stop() || g.Current() != g.Stop() {
		t.Fatalf("Tab enters at %q, want the current view, the stop", got)
	}
	app.Key("right")
	if got := focused(app, rovingIDs...); got != "b" {
		t.Fatalf("right moved a vertical group to %q", got)
	}
	app.Key("down")
	app.Key("down")
	if got := focused(app, rovingIDs...); got != "c" || !slices.Equal(activated, []string{"c"}) {
		t.Fatalf("down past the end reached %q and activated %v, want c once, stopping at the end", got, activated)
	}
	app.Key("home")
	app.Key("up")
	if got := focused(app, rovingIDs...); got != "a" {
		t.Fatalf("up at the start reached %q, want to stop at a", got)
	}
	app.Key("end")
	if got := focused(app, rovingIDs...); got != "c" {
		t.Fatalf("end reached %q, want the last enabled view", got)
	}
}

func TestRovingGroupManualActivationRememberLastAndFocus(t *testing.T) {
	var activated []string
	var g *base.RovingGroup
	app, refs := rovingApp(t, base.RovingOptions{ManualActivation: true, RememberLast: true}, &activated, &g)
	app.Key("Tab")
	if got := focused(app, rovingIDs...); got != "a" {
		t.Fatalf("Tab enters at %q, want the first view, the current one aside", got)
	}
	app.Key("right")
	if got := focused(app, rovingIDs...); got != "b" || len(activated) != 0 {
		t.Fatalf("right reached %q and activated %v, want b with nothing activated", got, activated)
	}
	app.Key("Space")
	if !slices.Equal(activated, []string{"press b"}) {
		t.Fatalf("Space activated %v, want b's press", activated)
	}
	app.Key("Tab")
	app.Key("shift+Tab")
	if got := focused(app, rovingIDs...); got != "b" {
		t.Fatalf("shift+Tab came back to %q, want the view left last", got)
	}
	g.Focus(refs["c"])
	app.Settle()
	if got := focused(app, rovingIDs...); got != "c" || len(activated) != 1 {
		t.Fatalf("Focus reached %q and activated %v", got, activated)
	}
	g.Move(base.RovingNext)
	app.Settle()
	if got := focused(app, rovingIDs...); got != "a" {
		t.Fatalf("Move(RovingNext) reached %q, want around the end past the disabled view", got)
	}
}

func TestRovingGroupFocusableWhenDisabled(t *testing.T) {
	var activated []string
	var g *base.RovingGroup
	app, _ := rovingApp(t, base.RovingOptions{FocusableWhenDisabled: true}, &activated, &g)
	app.Key("Tab")
	app.Key("right")
	app.Key("right")
	if got := focused(app, rovingIDs...); got != "d" || !slices.Equal(activated, []string{"c"}) {
		t.Fatalf("the arrows reached %q and activated %v, want d without activating it", got, activated)
	}
	app.Key("Space")
	app.Press("id:d")
	if len(activated) != 1 {
		t.Fatalf("a disabled view took a press: %v", activated)
	}
	if v := app.FindMounted("id:d"); v.Props.Disabled {
		t.Fatal("the focusable disabled view is disabled in the core, which focuses none")
	}
}

func TestRovingGroupOfDisabledItemsKeepsAStop(t *testing.T) {
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		radio := func(name string) core.Node {
			return base.Radio{TestID: name, Label: name, Disabled: func() bool { return true }, Style: core.Style{Width: core.Pt(20), Height: core.Pt(20)}}
		}
		return base.RadioGroup{FocusableWhenDisabled: true, Children: []core.Node{radio("a"), radio("b")}}
	}, onDesktop)
	app.Key("Tab")
	app.Key("down")
	if got := focused(app, "a", "b"); got != "b" {
		t.Fatalf("the focus is on %q, want the arrows moving among disabled radios", got)
	}
}

// TestRovingItemKeepsItsOwnStop puts a view keeping its own Tab stop
// among a toolbar's buttons, which moves on in the toolbar's group.
func TestRovingItemKeepsItsOwnStop(t *testing.T) {
	var field *base.RovingGroup
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		button := func(name string) core.Node {
			return base.Button{TestID: name, Label: name, OnPress: func(core.PressEvent) {}, Style: core.Style{Width: core.Pt(20), Height: core.Pt(20)}}
		}
		return base.Toolbar{Children: []core.Node{
			core.Func(func(cx *core.Scope) core.Node {
				field = base.UseRovingGroup(cx)
				return field.Join(cx, core.View{TestID: "field", Focusable: func() bool { return true }, Style: core.Style{Width: core.Pt(20), Height: core.Pt(20)}},
					base.RovingItem{KeepFocusable: true})
			}),
			button("a"), button("b"),
		}}
	}, onDesktop)
	ids := []string{"field", "a", "b"}
	app.Key("Tab")
	if got := focused(app, ids...); got != "field" {
		t.Fatalf("Tab went to %q, want the field's own stop", got)
	}
	app.Key("Tab")
	if got := focused(app, ids...); got != "a" {
		t.Fatalf("Tab went to %q, want the toolbar's stop", got)
	}
	app.Key("left")
	if got := focused(app, ids...); got != "field" {
		t.Fatalf("left went to %q, want the field", got)
	}
	field.Move(base.RovingNext)
	app.Settle()
	if got := focused(app, ids...); got != "a" {
		t.Fatalf("a move from the field went to %q", got)
	}
}

func TestActivationTellsAPressFromTheArrows(t *testing.T) {
	type change struct {
		name     string
		keyboard bool
		reason   base.ActivationReason
	}
	var changes []change
	var tab, plan *core.Signal[string]
	var bold *core.Signal[bool]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		tab, plan, bold = core.NewSignal(cx, "t1"), core.NewSignal(cx, "r1"), core.NewSignal(cx, false)
		return core.View{Children: []core.Node{
			base.Tabs{Children: []core.Node{
				base.Tab{TestID: "t1", Style: core.Style{Width: core.Pt(20), Height: core.Pt(20)}, Selected: func() bool { return tab.Get() == "t1" }, OnActivate: func(e core.PressEvent, r base.ActivationReason) {
					tab.Set("t1")
					changes = append(changes, change{"t1", e.Keyboard, r})
				}},
				base.Tab{TestID: "t2", Style: core.Style{Width: core.Pt(20), Height: core.Pt(20)}, Selected: func() bool { return tab.Get() == "t2" }, OnActivate: func(e core.PressEvent, r base.ActivationReason) {
					tab.Set("t2")
					changes = append(changes, change{"t2", e.Keyboard, r})
				}},
			}},
			base.RadioGroup{Children: []core.Node{
				base.Radio{TestID: "r1", Style: core.Style{Width: core.Pt(20), Height: core.Pt(20)}, Checked: func() bool { return plan.Get() == "r1" }, OnChangeEvent: func(_ bool, e core.PressEvent, r base.ActivationReason) {
					plan.Set("r1")
					changes = append(changes, change{"r1", e.Keyboard, r})
				}},
				base.Radio{TestID: "r2", Style: core.Style{Width: core.Pt(20), Height: core.Pt(20)}, Checked: func() bool { return plan.Get() == "r2" }, OnChangeEvent: func(_ bool, e core.PressEvent, r base.ActivationReason) {
					plan.Set("r2")
					changes = append(changes, change{"r2", e.Keyboard, r})
				}},
			}},
			base.Toggle{TestID: "bold", Style: core.Style{Width: core.Pt(20), Height: core.Pt(20)}, Pressed: bold.Get, OnChangeEvent: func(on bool, e core.PressEvent, r base.ActivationReason) {
				bold.Set(on)
				changes = append(changes, change{"bold", e.Keyboard, r})
			}},
		}}
	}, onDesktop)
	app.Press("id:t1")
	app.Key("Tab")
	app.Key("right")
	app.Key("Space")
	app.Key("Tab")
	app.Key("down")
	app.Press("id:bold")
	want := []change{{"t1", false, base.ActivationPress}, {"t2", true, base.ActivationNavigation}, {"t2", true, base.ActivationPress},
		{"r2", true, base.ActivationNavigation}, {"bold", false, base.ActivationPress}}
	if !slices.Equal(changes, want) {
		t.Fatalf("heard %v, want %v", changes, want)
	}
	if !bold.GetUntracked() {
		t.Fatal("the toggle's press did not ask for on")
	}
}

func TestTabsOrientationAndManualActivation(t *testing.T) {
	var current *core.Signal[string]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		current = core.NewSignal(cx, "a")
		tab := func(name string, disabled bool) core.Node {
			return base.Tab{TestID: name, Label: name, Style: core.Style{Width: core.Pt(20), Height: core.Pt(20)}, Disabled: func() bool { return disabled },
				Selected: func() bool { return current.Get() == name }, OnPress: func(core.PressEvent) { current.Set(name) }}
		}
		return base.Tabs{Orientation: base.OrientationVertical, ManualActivation: true, FocusableWhenDisabled: true,
			Children: []core.Node{tab("a", false), tab("off", true), tab("c", false)}}
	}, onDesktop)
	ids := []string{"a", "off", "c"}
	app.Key("Tab")
	app.Key("right")
	if got := focused(app, ids...); got != "a" {
		t.Fatalf("right moved vertical tabs to %q", got)
	}
	app.Key("down")
	if got := focused(app, ids...); got != "off" || current.GetUntracked() != "a" {
		t.Fatalf("down reached %q and selected %q, want the disabled tab focused and nothing selected", got, current.GetUntracked())
	}
	app.Key("Return")
	app.Key("down")
	if got := focused(app, ids...); got != "c" || current.GetUntracked() != "a" {
		t.Fatalf("down reached %q and selected %q, want c focused without selecting it", got, current.GetUntracked())
	}
	app.Key("Space")
	if current.GetUntracked() != "c" {
		t.Fatalf("Space selected %q, want c", current.GetUntracked())
	}
}

func TestRadioGroupAndToolbarNoLoop(t *testing.T) {
	var plan *core.Signal[string]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		plan = core.NewSignal(cx, "r2")
		radio := func(name string) core.Node {
			return base.Radio{TestID: name, Style: core.Style{Width: core.Pt(20), Height: core.Pt(20)}, Checked: func() bool { return plan.Get() == name }, OnChange: func(bool) { plan.Set(name) }}
		}
		button := func(name string) core.Node {
			return base.Button{TestID: name, OnPress: func(core.PressEvent) {}, Style: core.Style{Width: core.Pt(20), Height: core.Pt(20)}}
		}
		return core.View{Children: []core.Node{
			base.RadioGroup{NoLoop: true, Children: []core.Node{radio("r1"), radio("r2")}},
			base.Toolbar{NoLoop: true, FocusableWhenDisabled: true, Disabled: func() bool { return plan.Get() == "r1" }, Children: []core.Node{button("b1"), button("b2")}},
		}}
	}, onDesktop)
	ids := []string{"r1", "r2", "b1", "b2"}
	app.Key("Tab")
	app.Key("down")
	if got := focused(app, ids...); got != "r2" || plan.GetUntracked() != "r2" {
		t.Fatalf("down at the last radio reached %q, want to stay", got)
	}
	app.Key("up")
	app.Key("Tab")
	app.Key("left")
	if got := focused(app, ids...); got != "b1" {
		t.Fatalf("left at the first item reached %q, want to stay on the disabled toolbar's first item", got)
	}
	app.Key("right")
	if got := focused(app, ids...); got != "b2" {
		t.Fatalf("right reached %q, want the disabled toolbar's next item", got)
	}
}

func TestToggleGroupSingle(t *testing.T) {
	var align *core.Signal[string]
	var reasons []base.ActivationReason
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		align = core.NewSignal(cx, "center")
		toggle := func(name string) core.Node {
			return base.Toggle{TestID: name, Label: name, Style: core.Style{Width: core.Pt(20), Height: core.Pt(20)}, Pressed: func() bool { return align.Get() == name },
				OnChangeEvent: func(on bool, _ core.PressEvent, r base.ActivationReason) {
					if on {
						align.Set(name)
					}
					reasons = append(reasons, r)
				}}
		}
		return base.ToggleGroup{TestID: "group", Single: true, Orientation: base.OrientationHorizontal, NoLoop: true,
			Children: []core.Node{toggle("left"), toggle("center"), toggle("right")}}
	}, onDesktop)
	ids := []string{"left", "center", "right"}
	if g := app.Find("id:group"); g.Props.Role != core.RoleRadioGroup {
		t.Fatalf("the group's role is %v, want a radio group", g.Props.Role)
	}
	if v := app.Find("id:center"); v.Props.Role != core.RoleRadio || !v.Props.Checked || v.Props.Pressed {
		t.Fatalf("the pressed toggle is %v checked %v pressed %v, want a checked radio", v.Props.Role, v.Props.Checked, v.Props.Pressed)
	}
	app.Press("id:center")
	if len(reasons) != 0 || align.GetUntracked() != "center" {
		t.Fatal("a press of the toggle that is on turned it off")
	}
	app.Key("Tab")
	if got := focused(app, ids...); got != "center" {
		t.Fatalf("Tab entered at %q, want the toggle that is on", got)
	}
	app.Key("down")
	app.Key("right")
	app.Key("right")
	if got := focused(app, ids...); got != "right" || align.GetUntracked() != "right" || !slices.Equal(reasons, []base.ActivationReason{base.ActivationNavigation}) {
		t.Fatalf("the arrows reached %q, chose %q, heard %v", got, align.GetUntracked(), reasons)
	}
}

func TestToggleGroupSingleManualActivation(t *testing.T) {
	var align *core.Signal[string]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		align = core.NewSignal(cx, "a")
		toggle := func(name string) core.Node {
			return base.Toggle{TestID: name, Style: core.Style{Width: core.Pt(20), Height: core.Pt(20)}, Pressed: func() bool { return align.Get() == name },
				OnChange: func(bool) { align.Set(name) }}
		}
		return base.ToggleGroup{Single: true, ManualActivation: true, Children: []core.Node{toggle("a"), toggle("b")}}
	}, onDesktop)
	app.Key("Tab")
	app.Key("right")
	if got := focused(app, "a", "b"); got != "b" || align.GetUntracked() != "a" {
		t.Fatalf("right reached %q and chose %q, want b focused only", got, align.GetUntracked())
	}
	app.Key("Space")
	if align.GetUntracked() != "b" {
		t.Fatalf("Space chose %q", align.GetUntracked())
	}
}

func TestToggleGroupDefaultsUnchanged(t *testing.T) {
	var on *core.Signal[bool]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		on = core.NewSignal(cx, true)
		return base.ToggleGroup{TestID: "group", Children: []core.Node{
			base.Toggle{TestID: "a", Pressed: on.Get, OnChange: on.Set, Style: core.Style{Width: core.Pt(20), Height: core.Pt(20)}},
			base.Toggle{TestID: "b", Style: core.Style{Width: core.Pt(20), Height: core.Pt(20)}},
		}}
	}, onDesktop)
	if app.Find("id:group").Props.Role != core.RoleToolbar || app.Find("id:a").Props.Role != core.RoleButton || !app.Find("id:a").Props.Pressed {
		t.Fatal("a toggle group is no longer a toolbar of pressed buttons")
	}
	app.Press("id:a")
	if on.GetUntracked() {
		t.Fatal("a press did not turn the toggle off")
	}
	app.Key("Tab")
	app.Key("down")
	if got := focused(app, "a", "b"); got != "b" || on.GetUntracked() {
		t.Fatalf("down reached %q, want b without pressing it", got)
	}
}

var onDesktop = nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop})
