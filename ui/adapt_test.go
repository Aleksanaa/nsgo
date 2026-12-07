package ui

import (
	"fmt"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// adaptEnv is a device an Adapt is tested on, and whether it takes touches.
type adaptEnv struct {
	name  string
	env   core.Environment
	touch bool
}

func adaptEnvs() []adaptEnv {
	return []adaptEnv{
		{"ios", core.Environment{OS: core.OSIOS, Idiom: core.IdiomPhone}, true},
		{"android", core.Environment{OS: core.OSAndroid, Idiom: core.IdiomPhone}, true},
		{"ipad", core.Environment{OS: core.OSIOS, Idiom: core.IdiomTablet}, true},
		{"android-tablet", core.Environment{OS: core.OSAndroid, Idiom: core.IdiomTablet}, true},
		{"macos", core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}, false},
		{"windows", core.Environment{OS: core.OSWindows, Idiom: core.IdiomDesktop}, false},
		{"linux", core.Environment{OS: core.OSLinux, Idiom: core.IdiomDesktop}, false},
		{"web", core.Environment{OS: core.OSWeb, Idiom: core.IdiomDesktop}, false},
		{"web-phone", core.Environment{OS: core.OSWeb, Idiom: core.IdiomPhone}, true},
		{"tv", core.Environment{OS: core.OSAndroid, Idiom: core.IdiomTV}, false},
	}
}

// eachAdapt runs fn for every Adapt on every device, with whether its
// controls take the touch form.
func eachAdapt(t *testing.T, fn func(t *testing.T, e core.Environment, a Adapt, touch bool)) {
	for _, a := range []Adapt{AdaptNone, AdaptAuto, AdaptTouch} {
		for _, d := range adaptEnvs() {
			touch := a == AdaptTouch || a == AdaptAuto && d.touch
			t.Run(fmt.Sprintf("%d/%s", a, d.name), func(t *testing.T) { fn(t, d.env, a, touch) })
		}
	}
}

// TestAdaptSizes lays out the controls whose size the touch form changes,
// on every device under every Adapt: buttons, single-line fields as tall
// as the default button, OTP cells and form rows, each still taking
// presses and typing, with a multiline field's floor and the app's
// heights left alone.
func TestAdaptSizes(t *testing.T) {
	headless(t)
	eachAdapt(t, func(t *testing.T, e core.Environment, a Adapt, touch bool) {
		large, field, cell, row := core.Points(32), ButtonHeight, core.Points(36), core.Points(40)
		if touch {
			large, field, cell, row = 48, 44, 44, 48
		}
		pressed := 0
		completed := ""
		app, _ := start(t, e, func(cx *core.Scope) core.Node {
			SetAdapt(cx, a)
			return core.View{TestID: "column", Style: core.Style{Width: core.Pt(320), AlignItems: core.AlignStart, Gap: 8}, Children: []core.Node{
				Button{Text: "Action", Size: SizeLarge, Style: core.Style{Width: core.Pct(100)}, TestID: "button", OnPress: func() { pressed++ }},
				core.View{Style: core.Style{Direction: core.Row, Width: core.Pct(100), AlignItems: core.AlignStart, Gap: 8}, Children: []core.Node{
					Input{TestID: "search", Label: "Search", Style: core.Style{FlexGrow: 1}},
					Button{TestID: "search-button", Text: "Search"},
				}},
				Input{TestID: "notes", Label: "Notes", Multiline: true},
				Select[string]{TestID: "select", Label: "Fruit", Options: fruitOptions()},
				Combobox[string]{TestID: "combobox", Label: "Fruits", Options: fruitOptions()},
				DatePicker{TestID: "date", Label: "Date"},
				NumberInput{TestID: "number", Label: "Count", IncrementLabel: "Increase", DecrementLabel: "Decrease"},
				TagInput{TestID: "tags", Label: "Tags", Tags: func() []string { return []string{"Go"} }},
				TagInput{TestID: "short-tags", Label: "Short tags", Style: core.Style{Height: core.Pt(36)}},
				OtpInput{Length: 6, Groups: 2, TestID: "otp", Label: "Code", OnComplete: func(code string) { completed = code }},
				OtpInput{Length: 4, Size: 50, TestID: "custom-otp", Label: "Custom code"},
				FormRow{Title: "Setting", OnPress: func() { pressed++ }, TestID: "row"},
				FormRow{Title: "Read only", TestID: "plain-row"},
				FormField{Title: "Name", TestID: "field", Input: base.Input{TestID: "name"}},
				FormField{Title: "Alias", Input: base.Input{TestID: "alias", Style: core.Style{Height: core.Pt(36)}}},
			}}
		}, nsgotest.Size(400, 1200))
		button := app.Find("button")
		if got := button.Frame.Size; got.Width != 320 || got.Height != large || button.Children[0].Frame.Size != got {
			t.Fatalf("button and face = %v, %v; want 320 x %v", got, button.Children[0].Frame.Size, large)
		}
		for _, id := range []string{"search", "search-button", "select", "combobox", "date", "number", "tags", "name"} {
			if got := app.Find("id:" + id).Frame.Size.Height; got != field {
				t.Errorf("%s is %v tall, want %v, a default button's", id, got, field)
			}
		}
		if got, want := app.Find("id:notes").Frame.Size.Height, ButtonHeight+2*TypeBody.LineHeight; got != want {
			t.Errorf("a multiline field is %v tall, want its three-line %v", got, want)
		}
		for _, id := range []string{"short-tags", "alias"} {
			if got := app.Find("id:" + id).Frame.Size.Height; got != 36 {
				t.Errorf("%s is %v tall, want its style's 36", id, got)
			}
		}
		tags, chip := app.Find("id:tags"), app.Find("text:Go")
		for chip.Parent != tags {
			chip = chip.Parent
		}
		if top, bottom := chip.Frame.Origin.Y, tags.Frame.Size.Height-chip.Frame.Origin.Y-chip.Frame.Size.Height; top-bottom > 1 || bottom-top > 1 {
			t.Errorf("a tag sits %v from the field's top and %v from its bottom, want it centered", top, bottom)
		}
		otp := app.Find("otp")
		for _, group := range otp.Children[:len(otp.Children)-1] {
			for _, c := range group.Children {
				if got := c.Frame.Size; got.Width != cell || got.Height != cell {
					t.Fatalf("OTP cell = %v, want a %v square", got, cell)
				}
			}
		}
		if got := otp.Frame.Size.Width; got > 320 {
			t.Fatalf("six OTP digits overflow the column: %v > 320", got)
		}
		if got := app.Find("custom-otp").Children[0].Children[0].Frame.Size; got.Width != 50 || got.Height != 50 {
			t.Fatalf("custom OTP cell = %v, want a 50 point square", got)
		}
		for _, id := range []string{"row", "plain-row", "field"} {
			if got := app.Find(id).Frame.Size.Height; got != row {
				t.Errorf("%s is %v tall, want %v", id, got, row)
			}
		}
		app.Press("button")
		app.Press("row")
		app.Type("label:Code", "123456")
		if pressed != 2 || completed != "123456" {
			t.Fatal("the form lost a press or OTP editing")
		}
	})
}

// TestAdaptForms opens what the touch form presents another way on every
// device under every Adapt: a dialog as a bottom sheet, a command dialog
// of no fixed width, a NumberInput's minus and plus, and menus and
// dropdowns as sheets of taller rows.
func TestAdaptForms(t *testing.T) {
	headless(t)
	eachAdapt(t, func(t *testing.T, e core.Environment, a Adapt, touch bool) {
		open := func(content func(cx *core.Scope) core.Node) *nsgotest.App {
			app, _ := start(t, e, func(cx *core.Scope) core.Node {
				SetAdapt(cx, a)
				return content(cx)
			})
			return app
		}
		app := open(func(*core.Scope) core.Node {
			return Dialog{Open: func() bool { return true }, Title: "Rename", TestID: "dialog"}
		})
		d := app.Find("dialog")
		if sheet := d.Style.Corners.TopLeft != 0 && d.Style.Corners.BottomLeft == 0; sheet != touch {
			t.Errorf("the dialog is a sheet: %v, want %v", sheet, touch)
		}

		if e.Idiom == core.IdiomDesktop {
			app = open(func(*core.Scope) core.Node {
				return CommandDialog{Open: func() bool { return true }, TestID: "palette", Command: Command{Style: core.Style{Height: core.Pt(200)},
					Items: func() []base.CommandItem { return []base.CommandItem{{ID: "a", Label: "Alpha"}} }}}
			})
			if fixed := app.Find("palette").Frame.Size.Width == 640; fixed == touch {
				t.Errorf("the command dialog is 640 points wide: %v, want %v", fixed, !touch)
			}
		}

		app = open(func(*core.Scope) core.Node {
			return NumberInput{Label: "Count", IncrementLabel: "Increase", DecrementLabel: "Decrease"}
		})
		inc, dec := app.Find("label:Increase"), app.Find("label:Decrease")
		if row := inc.Frame.Origin.Y == dec.Frame.Origin.Y; row != touch {
			t.Errorf("the steppers sit in a row, a minus and a plus: %v, want %v", row, touch)
		}

		rowHeight := menuRowHeight
		if touch {
			rowHeight = sheetRowHeight
		}
		for name, content := range map[string]func(*core.Scope) core.Node{
			"menu": func(*core.Scope) core.Node {
				return Menu{Trigger: Button{Text: "More"}, TestID: "open", Children: []core.Node{MenuItem{Text: "Apple"}}}
			},
			"context menu": func(*core.Scope) core.Node {
				return ContextMenu{Trigger: core.Text{Content: "Target"}, TestID: "open", Children: []core.Node{MenuItem{Text: "Apple"}}}
			},
			"select": func(*core.Scope) core.Node {
				return Select[string]{TestID: "open", Label: "Fruit", Options: fruitOptions()}
			},
			"combobox": func(*core.Scope) core.Node {
				return Combobox[string]{TestID: "open", Label: "Fruits", Options: fruitOptions()}
			},
		} {
			app = open(content)
			switch name {
			case "context menu":
				app.RightClick("open")
			case "combobox":
				app.Press("role:button")
			default:
				app.Press("open")
			}
			row := app.Find("Apple")
			for row.Parent != nil && row.Frame.Size.Height < rowHeight && row.Props.Role != core.RoleMenuItem && row.Props.Role != core.RoleOption {
				row = row.Parent
			}
			if got := row.Frame.Size.Height; got != rowHeight {
				t.Errorf("a %s's row is %v tall, want %v", name, got, rowHeight)
			}
		}

		app = open(func(*core.Scope) core.Node {
			return DatePicker{TestID: "open", Label: "Date", Value: func() base.DateValue {
				return base.DateValue{Start: time.Date(2026, 5, 15, 0, 0, 0, 0, time.UTC)}
			}}
		})
		app.Press("open")
		days := app.Query("text:15")
		if sheet := len(days) > 0 && inSheet(days[len(days)-1]); sheet != touch {
			t.Errorf("the date picker opens a sheet: %v, want %v", sheet, touch)
		}
	})
}

// inSheet reports whether v is on a bottom sheet's panel: rounded where it
// meets the app alone.
func inSheet(v *nsgotest.View) bool {
	for ; v != nil; v = v.Parent {
		if c := v.Style.Corners; c.TopLeft != 0 && c.BottomLeft == 0 {
			return true
		}
	}
	return false
}

// TestAdaptDefaultAndNesting gives an app that sets nothing the default
// form on a phone, and lets a nested SetAdapt override its ancestor's for
// its subtree alone.
func TestAdaptDefaultAndNesting(t *testing.T) {
	headless(t)
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return Button{Text: "Plain", TestID: "plain"}
	}, nsgotest.Environment(phoneEnv), size(phoneEnv))
	if got := app.Find("plain").Frame.Size.Height; got != ButtonHeight {
		t.Fatalf("with no SetAdapt a phone's button is %v tall, want %v", got, ButtonHeight)
	}

	app = nsgotest.Start(t, func(cx *core.Scope) core.Node {
		SetAdapt(cx, AdaptTouch)
		return core.View{Style: core.Style{AlignItems: core.AlignStart}, Children: []core.Node{
			Button{Text: "Before", TestID: "before"},
			core.Func(func(cx *core.Scope) core.Node {
				SetAdapt(cx, AdaptNone)
				return core.View{Style: core.Style{AlignItems: core.AlignStart}, Children: []core.Node{
					Button{Text: "Inner", TestID: "inner"},
					Input{Label: "Inner field", TestID: "inner-field"},
					core.Func(func(cx *core.Scope) core.Node {
						SetAdapt(cx, AdaptAuto)
						return Button{Text: "Innermost", TestID: "innermost"}
					}),
				}}
			}),
			Button{Text: "After", TestID: "after", Icon: lucide.Plus},
		}}
	}, nsgotest.Environment(desktopEnv), size(desktopEnv))
	for id, want := range map[string]core.Points{"before": 44, "inner": ButtonHeight, "inner-field": ButtonHeight, "innermost": ButtonHeight, "after": 44} {
		if got := app.Find(id).Frame.Size.Height; got != want {
			t.Errorf("%s is %v tall, want %v", id, got, want)
		}
	}
}
