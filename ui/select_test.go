package ui

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestSelect shows the placeholder until a choice, then the chosen
// option's label, selected without a check in the menu it is chosen from.
func TestSelect(t *testing.T) {
	each(t, func(t *testing.T, e core.Environment) {
		var fruit *core.Signal[string]
		app, _ := start(t, e, func(cx *core.Scope) core.Node {
			fruit = core.NewSignal(cx, "")
			return core.View{Style: core.Style{AlignItems: core.AlignStart}, Children: []core.Node{
				Select[string]{TestID: "fruit", Label: "Fruit", Placeholder: "Pick a fruit", Value: fruit.Get, OnChange: fruit.Set,
					Options: []Option[string]{{Value: "apple", Label: "Apple"}, {Value: "pear", Label: "Pear"}}},
			}}
		})
		if !app.Exists("text:Pick a fruit") {
			t.Fatal("no placeholder before a choice")
		}
		app.Press("fruit")
		app.Press("role:option Pear")
		if fruit.Get() != "pear" || !app.Exists("text:Pear") || app.Exists("text:Pick a fruit") {
			t.Fatalf("chose %q, want pear shown in the field", fruit.Get())
		}
		app.Press("fruit")
		if !app.Find("role:option Pear").Props.Selected || app.Find("role:option Apple").Props.Selected {
			t.Fatal("the chosen option's row is not selected")
		}
		if n := len(app.Find("fruit-1").Children); n != 1 {
			t.Fatalf("a row has %d children, want its text, with no check", n)
		}
	})
}

func TestSelectPlaceholderFollowsLocaleInPlace(t *testing.T) {
	var scope *core.Scope
	app, _ := start(t, desktopEnv, func(cx *core.Scope) core.Node {
		scope = cx
		value := core.NewSignal(cx, "")
		return Select[string]{TestID: "fruit", Options: fruitOptions(), Value: value.Get, OnChange: value.Set,
			PlaceholderFunc: func() string {
				if cx.Env().Locale() == "fr" {
					return "Choisir un fruit"
				}
				return "Pick a fruit"
			}}
	})
	app.Focus("id:fruit")
	field := app.Find("id:fruit")
	placeholder := app.Find(`text:"Pick a fruit"`)
	if !field.Focused || field.Props.Label != "Pick a fruit" {
		t.Fatalf("initial focus = %v, accessible name = %q", field.Focused, field.Props.Label)
	}
	app.Key("Down")
	list := app.Find("role:listbox")
	app.Post(func() { scope.SetLocale("fr") })
	app.Settle()

	after := app.Find("id:fruit")
	if after.ID != field.ID || !after.Focused || after.Props.Label != "Choisir un fruit" {
		t.Fatalf("after changing locale: same field = %v, focus = %v, accessible name = %q", after.ID == field.ID, after.Focused, after.Props.Label)
	}
	if app.Find(`text:"Choisir un fruit"`).ID != placeholder.ID || app.Exists(`text:"Pick a fruit"`) {
		t.Fatal("the existing placeholder did not update in place")
	}
	if app.Find("role:listbox").ID != list.ID {
		t.Fatal("changing the placeholder recreated the open list")
	}
	app.Key("Return")
	app.Find(`text:"Apple"`)
	app.Post(func() { scope.SetLocale("en-US") })
	app.Settle()
	app.Find(`text:"Apple"`)
	if app.Exists(`text:"Pick a fruit"`) || app.Exists(`text:"Choisir un fruit"`) {
		t.Fatal("the placeholder replaced the chosen option's text")
	}
}

func TestSelectPlaceholderDoesNotOverrideExplicitLabel(t *testing.T) {
	headless(t)
	var label, placeholder *core.Signal[string]
	app, _ := start(t, desktopEnv, func(cx *core.Scope) core.Node {
		label = core.NewSignal(cx, "Dynamic name")
		placeholder = core.NewSignal(cx, "Pick a fruit")
		return core.Group{
			Select[string]{TestID: "static", Label: "Static name", PlaceholderFunc: placeholder.Get},
			Select[string]{TestID: "dynamic", Label: "Unused name", LabelFunc: label.Get, Placeholder: "Old prompt", PlaceholderFunc: placeholder.Get},
		}
	})
	if got := app.Find("id:dynamic").Props.Label; got != "Dynamic name" {
		t.Fatalf("name = %q, want the explicit label function", got)
	}
	app.Post(func() { label.Set(""); placeholder.Set("Choose again") })
	app.Settle()
	if got := app.Find("id:static").Props.Label; got != "Static name" {
		t.Fatalf("name = %q, want the explicit static label", got)
	}
	if got := app.Find("id:dynamic").Props.Label; got != "Choose again" {
		t.Fatalf("name = %q, want the live placeholder after clearing the explicit label", got)
	}
	app.Post(func() { placeholder.Set("") })
	app.Settle()
	if got := app.Find("id:dynamic").Props.Label; got != "" {
		t.Fatalf("name = %q, want no label when both functions are empty", got)
	}
	if app.Exists(`text:"Old prompt"`) || app.Exists(`text:"Choose again"`) {
		t.Fatal("an empty placeholder function did not clear the rendered text")
	}
}

func TestSelectLabelFuncKeepsFocus(t *testing.T) {
	var label *core.Signal[string]
	app, _ := start(t, core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}, func(cx *core.Scope) core.Node {
		label = core.NewSignal(cx, "Language")
		return Select[string]{TestID: "language", LabelFunc: label.Get, Placeholder: "Pick a language"}
	})
	app.Focus("language")
	before := app.Find("language")
	if before.Props.Label != "Language" {
		t.Fatalf("initial label = %q, want Language", before.Props.Label)
	}
	for _, change := range []struct{ label, want string }{{"Langue", "Langue"}, {"", "Pick a language"}} {
		app.Post(func() { label.Set(change.label) })
		app.Settle()
		after := app.Find("language")
		if after.Props.Label != change.want || after.ID != before.ID || !after.Focused {
			t.Fatalf("after setting %q: label = %q, same view = %t, focused = %t", change.label, after.Props.Label, after.ID == before.ID, after.Focused)
		}
	}
}

// TestSelectOptionGroups shows adjacent options of a group under a header that cannot be chosen or focused, and options with no group under none.
func TestSelectOptionGroups(t *testing.T) {
	each(t, func(t *testing.T, e core.Environment) {
		var selected *core.Signal[string]
		app, _ := start(t, e, func(cx *core.Scope) core.Node {
			selected = core.NewSignal(cx, "")
			return Select[string]{TestID: "service", Label: "Service", Value: selected.Get, OnChange: selected.Set,
				Options: []Option[string]{{Value: "one", Label: "One"}, {Value: "two", Label: "Two", Group: "Built in"}, {Value: "three", Label: "Three", Group: "Built in"}, {Value: "four", Label: "Four", Group: "Plugins"}}}
		})
		app.Press("service")
		if n := len(app.Query("role:header")); n != 2 {
			t.Fatalf("%d headers, want Built in and Plugins", n)
		}
		header := app.Find("role:header Plugins")
		if header.Props.Focusable || header.Events.Has(driver.EventPress) {
			t.Fatal("a group's header can be focused or pressed")
		}
		app.Press("role:option Four")
		if selected.Get() != "four" {
			t.Fatalf("selected %q, want four", selected.Get())
		}
	})
}

// TestSelectOptionSlots shows an option's Leading in its row and in the
// field while chosen, and its Trailing only in its row, where a button
// leaves the choice and the menu alone.
func TestSelectOptionSlots(t *testing.T) {
	each(t, func(t *testing.T, e core.Environment) {
		var sound *core.Signal[string]
		played := ""
		option := func(id string) Option[string] {
			return Option[string]{Value: id, Label: id, Leading: core.View{TestID: "mark-" + id, Style: core.Style{Width: core.Pt(14), Height: core.Pt(14)}},
				Trailing: IconButton{Icon: lucide.Play, Label: "Play " + id, Size: 24, TestID: "play-" + id, OnPress: func() { played = id }}}
		}
		app, _ := start(t, e, func(cx *core.Scope) core.Node {
			sound = core.NewSignal(cx, "bell")
			return core.View{Style: core.Style{AlignItems: core.AlignStart}, Children: []core.Node{
				Select[string]{TestID: "sound", Label: "Sound", Value: sound.Get, OnChange: sound.Set,
					Options: []Option[string]{option("bell"), option("chime")}},
			}}
		})
		if !app.Exists("mark-bell") || app.Exists("mark-chime") || app.Exists("play-bell") {
			t.Fatal("the field does not show just the chosen option's Leading")
		}
		app.Press("sound")
		if !app.Exists("mark-chime") {
			t.Fatal("no Leading in the menu")
		}
		if n := len(app.Find("sound-1").Children); n != 3 {
			t.Fatalf("a row has %d children, want Leading, text and Trailing", n)
		}
		app.Press("play-chime")
		if played != "chime" || sound.Get() != "bell" || !app.Exists("role:option chime") {
			t.Fatalf("played %q with %q chosen, want chime played, bell chosen and the menu open", played, sound.Get())
		}
		app.Press("role:option chime")
		if sound.Get() != "chime" || !app.Exists("mark-chime") || app.Exists("mark-bell") {
			t.Fatalf("chose %q, want chime's Leading in the field", sound.Get())
		}
	})
}
