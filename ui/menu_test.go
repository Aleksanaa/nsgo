package ui

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
)

// TestMenu chooses items of a menu and its submenu: in a popup on
// desktops, in a sheet on phones.
func TestMenu(t *testing.T) {
	each(t, func(t *testing.T, e core.Environment) {
		var chosen string
		app, _ := start(t, e, func(cx *core.Scope) core.Node {
			wrap := core.NewSignal(cx, false)
			return core.View{Style: core.Style{AlignItems: core.AlignStart}, Children: []core.Node{
				Menu{TestID: "menu", Trigger: Button{Text: "Edit"}, Children: []core.Node{
					MenuItem{Text: "Copy", Shortcut: "⌘C", OnSelect: func() { chosen = "copy" }},
					MenuItem{Text: "Word wrap", Checked: wrap.Get, OnSelect: func() { wrap.Set(!wrap.Get()) }},
					MenuSeparator{},
					Submenu{Text: "Share", Back: "Back", Children: []core.Node{
						MenuItem{Text: "Email", OnSelect: func() { chosen = "email" }},
					}},
					MenuItem{Text: "Delete", Variant: MenuItemDanger, OnSelect: func() { chosen = "delete" }},
				}},
			}}
		})
		app.Press("menu")
		app.Press("role:menuitem Copy")
		if chosen != "copy" || app.Exists("role:menuitem Copy") {
			t.Fatalf("chose %q, want copy and the menu closed", chosen)
		}
		app.Press("menu")
		app.Press("role:menuitem Share")
		app.Press("role:menuitem Email")
		if chosen != "email" {
			t.Fatalf("chose %q from the submenu, want email", chosen)
		}
	})
}

// TestMenuFace draws the trigger from Face, which shows the app's state,
// and scrolls the items past MaxHeight.
func TestMenuFace(t *testing.T) {
	each(t, func(t *testing.T, e core.Environment) {
		app, _ := start(t, e, func(cx *core.Scope) core.Node {
			zone := core.NewSignal(cx, "UTC")
			return core.View{Style: core.Style{AlignItems: core.AlignStart}, Children: []core.Node{
				Menu{TestID: "menu", Label: "Zone", MaxHeight: 100, Face: Textf(zone.Get, 13, Regular, ColorsOf(cx).Text), Children: []core.Node{
					MenuItem{Text: "Tokyo", OnSelect: func() { zone.Set("Tokyo") }},
				}},
			}}
		})
		if trigger, face := app.Find("menu"), app.Find("text:UTC"); trigger.Frame.Size != face.Frame.Size {
			t.Fatalf("custom face = %v in trigger %v; the trigger must fit its face", face.Frame.Size, trigger.Frame.Size)
		}
		app.Press("menu")
		app.Press("role:menuitem Tokyo")
		app.Find("text:Tokyo")
	})
}

// TestSubmenuTextFunc follows its text while open without rendering the submenu again, so it stays open (#3362). It is a popup's: a sheet's submenu takes its menu's place, the row with the text gone.
func TestSubmenuTextFunc(t *testing.T) {
	each(t, func(t *testing.T, e core.Environment) {
		var mode *core.Signal[string]
		app, _ := start(t, e, func(cx *core.Scope) core.Node {
			SetAdapt(cx, Adapt{})
			mode = core.NewSignal(cx, "Mode: plan")
			return core.View{Style: core.Style{AlignItems: core.AlignStart}, Children: []core.Node{
				Menu{TestID: "menu", Trigger: Button{Text: "Config"}, Children: []core.Node{
					Submenu{TextFunc: mode.Get, Back: "Back", Children: []core.Node{
						MenuItem{Text: "Fast", OnSelect: func() { mode.Set("Mode: fast") }, NoCloseOnSelect: true},
					}},
				}},
			}}
		})
		app.Press("menu")
		app.Press("role:menuitem Mode: plan")
		app.Press("role:menuitem Fast")
		if !app.Exists("role:menuitem Fast") {
			t.Fatal("the submenu closed as its text changed")
		}
		if !app.Exists("text:Mode: fast") && !app.Exists("label:Mode: fast") {
			t.Fatal("the submenu's text did not follow TextFunc")
		}
	})
}
