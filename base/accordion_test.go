package base_test

import (
	"slices"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// accordionItem is an item whose trigger and panel carry its value.
func accordionItem(value string, disabled func() bool, panel base.AccordionPanel) core.Node {
	panel.Children = []core.Node{core.View{TestID: value + "-inside", Style: core.Style{Height: core.Pt(30)}}}
	panel.TestID = value + "-panel"
	return base.AccordionItem{Value: value, Disabled: disabled, Children: []core.Node{
		base.AccordionHeader{Children: []core.Node{base.AccordionTrigger{TestID: value, Label: value, Style: core.Style{Height: core.Pt(20)}}}},
		panel,
	}}
}

func TestAccordionArrowsMoveBetweenItsTriggers(t *testing.T) {
	for _, tc := range []struct {
		name               string
		horizontal, rtl    bool
		next, prev, ignore string
	}{
		{name: "vertical", next: "down", prev: "up", ignore: "right"},
		{name: "horizontal", horizontal: true, next: "right", prev: "left", ignore: "down"},
		{name: "horizontal right to left", horizontal: true, rtl: true, next: "left", prev: "right", ignore: "down"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				off := func() bool { return true }
				return core.View{Children: []core.Node{
					base.Accordion{Horizontal: tc.horizontal, Value: func() []string { return nil }, Children: []core.Node{
						accordionItem("a", nil, base.AccordionPanel{}), accordionItem("off", off, base.AccordionPanel{}),
						accordionItem("b", nil, base.AccordionPanel{}), accordionItem("c", nil, base.AccordionPanel{}),
					}},
				}}
			}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop, RTL: tc.rtl}))
			ids := []string{"a", "off", "b", "c"}
			app.Key("Tab")
			if got := focused(app, ids...); got != "a" {
				t.Fatalf("Tab entered at %q, want a", got)
			}
			app.Key(tc.next)
			if got := focused(app, ids...); got != "b" {
				t.Fatalf("%s reached %q, want b past the disabled trigger", tc.next, got)
			}
			app.Key(tc.ignore)
			if got := focused(app, ids...); got != "b" {
				t.Fatalf("%s across the accordion moved to %q", tc.ignore, got)
			}
			app.Key("end")
			if got := focused(app, ids...); got != "c" {
				t.Fatalf("End reached %q, want c", got)
			}
			app.Key(tc.next)
			if got := focused(app, ids...); got != "a" {
				t.Fatalf("%s from the last reached %q, want a around the end", tc.next, got)
			}
			app.Key(tc.prev)
			if got := focused(app, ids...); got != "c" {
				t.Fatalf("%s from the first reached %q, want c around the start", tc.prev, got)
			}
			app.Key("home")
			if got := focused(app, ids...); got != "a" {
				t.Fatalf("Home reached %q, want a", got)
			}
			// Each trigger stays a Tab stop of its own.
			app.Key("Tab")
			if got := focused(app, ids...); got != "b" {
				t.Fatalf("Tab went to %q, want the next trigger", got)
			}
		})
	}
}

func TestAccordionNoCollapseAndItsPress(t *testing.T) {
	var value *core.Signal[[]string]
	var presses []core.PressEvent
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		value = core.NewSignalFunc(cx, []string{"a"}, slices.Equal[[]string])
		return base.Accordion{Value: value.Get, NoCollapse: func() bool { return true },
			OnChange: func(v []string, e core.PressEvent) { presses = append(presses, e); value.Set(v) },
			Children: []core.Node{accordionItem("a", nil, base.AccordionPanel{}), accordionItem("b", nil, base.AccordionPanel{})}}
	}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
	app.Press("id:a")
	if len(presses) != 0 || !slices.Equal(value.GetUntracked(), []string{"a"}) {
		t.Fatalf("pressing the open trigger changed the value to %v", value.GetUntracked())
	}
	app.Press("id:b")
	if !slices.Equal(value.GetUntracked(), []string{"b"}) || len(presses) != 1 || presses[0].Keyboard {
		t.Fatalf("pressing b gave %v with %+v, want [b] by a press", value.GetUntracked(), presses)
	}
	app.Key("Tab")
	app.Key("Space")
	if !slices.Equal(value.GetUntracked(), []string{"a"}) || len(presses) != 2 || !presses[1].Keyboard {
		t.Fatalf("Space on a gave %v with %+v, want [a] by the keyboard", value.GetUntracked(), presses)
	}
}

func TestAccordionPanelStaysThroughItsEndingTransition(t *testing.T) {
	var value *core.Signal[[]string]
	var sizes []core.Size
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		value = core.NewSignalFunc(cx, []string{"a"}, slices.Equal[[]string])
		return core.View{Style: core.Style{Width: core.Pt(200)}, Children: []core.Node{
			base.Accordion{Value: value.Get, Children: []core.Node{accordionItem("a", nil, base.AccordionPanel{
				Style:         core.Style{Transition: core.Transition{Duration: 200 * time.Millisecond, Properties: core.TransitionOpacity}},
				EndingStyle:   core.Style{Opacity: core.Alpha(0.5)},
				OnContentSize: func(s core.Size) { sizes = append(sizes, s) },
			})}},
		}}
	})
	if !app.Exists("id:a-inside") {
		t.Fatal("the open panel's content is not shown")
	}
	if len(sizes) == 0 || sizes[len(sizes)-1].Height != 30 {
		t.Fatalf("content sizes %v, want its 30 points high", sizes)
	}
	value.Set(nil)
	app.Settle()
	if !app.Exists("id:a-inside") || app.Find("id:a-panel").Style.Opacity != 0.5 {
		t.Fatal("the closing panel hid before its ending transition")
	}
	if !app.FindMounted("id:a-panel").Props.ElementsHidden {
		t.Error("the closing panel's content is still heard")
	}
	app.Advance(300 * time.Millisecond)
	if app.Exists("id:a-panel") || len(app.QueryMounted("id:a-inside")) != 0 {
		t.Fatal("the panel stayed after its ending transition")
	}
}

func TestCollapsibleTriggerAndPanel(t *testing.T) {
	var changes []bool
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.View{Children: []core.Node{
			base.Collapsible{OnOpenChange: func(open bool, e core.PressEvent) {
				if !e.Keyboard {
					changes = append(changes, open)
				}
			}, Children: []core.Node{
				base.CollapsiblePanel{TestID: "panel", Children: []core.Node{core.View{TestID: "inside", Style: core.Style{Height: core.Pt(30)}}}},
				base.CollapsiblePanel{TestID: "kept", KeepMounted: func() bool { return true }, Children: []core.Node{core.View{TestID: "kept-inside"}}},
				base.CollapsibleTrigger{TestID: "trigger", Label: "More", Style: core.Style{Height: core.Pt(20)}},
			}},
		}}
	})
	if len(app.QueryMounted("id:inside")) != 0 || app.Exists("id:panel") {
		t.Fatal("the closed panel's content is in the tree")
	}
	if len(app.QueryMounted("id:kept-inside")) != 1 || app.Exists("id:kept") {
		t.Fatal("KeepMounted's content is not kept, out of sight, while closed")
	}
	app.Press("id:trigger")
	if !app.Exists("id:inside") || !app.Find("id:trigger").Props.Expanded || !slices.Equal(changes, []bool{true}) {
		t.Fatalf("the trigger opened nothing: changes %v", changes)
	}
	if panel, trigger := app.Find("id:panel"), app.Find("id:trigger"); panel.Frame.Origin.Y >= trigger.Frame.Origin.Y {
		t.Error("the panel is not where it stands, before the trigger")
	}
	app.Press("id:trigger")
	if app.Exists("id:inside") || !slices.Equal(changes, []bool{true, false}) {
		t.Fatalf("the trigger closed nothing: changes %v", changes)
	}
}

// TestKeptPanelRevealsToItsContent opens a revealing panel whose content
// stays in the tree while closed, measured already.
func TestKeptPanelRevealsToItsContent(t *testing.T) {
	var open *core.Signal[bool]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		open = core.NewSignal(cx, false)
		return core.View{Style: core.Style{Width: core.Pt(200)}, Children: []core.Node{
			base.Collapsible{Open: open.Get, Children: []core.Node{base.CollapsiblePanel{Reveal: true, KeepMounted: func() bool { return true }, TestID: "panel",
				Children: []core.Node{core.View{TestID: "tall", Style: core.Style{Height: core.Pt(80)}}}}}},
		}}
	})
	if got := app.FindMounted("id:panel").Frame.Size.Height; got != 0 || len(app.QueryMounted("id:tall")) != 1 {
		t.Fatalf("closed, the panel is %v high: want 0 with its content kept", got)
	}
	open.Set(true)
	app.Settle()
	app.FastForward(time.Second)
	if got := app.Find("id:panel").Frame.Size.Height; got != 80 {
		t.Fatalf("opened to %v high, want the content's 80", got)
	}
}
