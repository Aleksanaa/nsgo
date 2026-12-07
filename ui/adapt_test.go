package ui

import (
	"fmt"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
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

// mode is one of a way's three modes, off, automatic and on, whichever
// way: TouchMode, CompactMode or SystemMode.
type mode uint8

const (
	off mode = iota
	auto
	on
)

// eachMode runs fn for every mode on every device, with whether the device
// takes touches and whether its window is narrower than CompactWidth.
func eachMode(t *testing.T, fn func(t *testing.T, e core.Environment, m mode, touch, narrow bool)) {
	for _, m := range []mode{off, auto, on} {
		for _, d := range adaptEnvs() {
			// size gives every idiom but the desktop a phone's window.
			narrow := d.env.Idiom != core.IdiomDesktop
			t.Run(fmt.Sprintf("%d/%s", m, d.name), func(t *testing.T) { fn(t, d.env, m, d.touch, narrow) })
		}
	}
}

// TestAdaptTouch lays out the controls Adapt.Touch makes for a finger, on
// every device in every mode: buttons, menus' and popovers' triggers and
// pickers' fields keep their size and take presses TouchTarget across, a
// press in that slop pressing them; OTP cells and form rows grow, and a
// NumberInput shows a minus and a plus. Fields stay as tall as a default
// button, a multiline field keeps its floor and the app's heights stay.
func TestAdaptTouch(t *testing.T) {
	headless(t)
	eachMode(t, func(t *testing.T, e core.Environment, m mode, device, _ bool) {
		touch := m == on || m == auto && device
		large, field, cell, row := core.Points(32), ButtonHeight, core.Points(36), core.Points(40)
		// slop is a control's hit slop of height h.
		slop := func(h core.Points) core.Edges {
			if !touch {
				return core.Edges{}
			}
			d := (TouchTarget - h) / 2
			return core.Edges{Top: d, Right: d, Bottom: d, Left: d}
		}
		if touch {
			cell, row = 44, 48
		}
		pressed := 0
		completed := ""
		app, _ := start(t, e, func(cx *core.Scope) core.Node {
			SetAdapt(cx, Adapt{Touch: TouchMode(m)})
			return core.View{TestID: "column", Style: core.Style{Width: core.Pt(320), AlignItems: core.AlignStart, Gap: 8}, Children: []core.Node{
				Button{Text: "Action", Size: SizeLarge, Style: core.Style{Width: core.Pct(100)}, TestID: "button", OnPress: func() { pressed++ }},
				core.View{Style: core.Style{Direction: core.Row, Gap: 8}, Children: []core.Node{
					Button{Icon: lucide.Plus, Label: "Add", Size: SizeSmall, TestID: "icon"},
					Button{Text: "Tall", TestID: "tall", Style: core.Style{Height: core.Pt(36)}},
					Menu{Trigger: Button{Text: "More"}, TestID: "menu", Children: []core.Node{MenuItem{Text: "Apple"}}},
					Popover{Trigger: Button{Text: "Info"}, TestID: "popover"},
				}},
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
		for id, want := range map[string]core.Edges{"button": slop(32), "icon": slop(24), "tall": {}, "search-button": slop(28),
			"menu": slop(28), "popover": slop(28), "select": slop(28), "date": slop(28)} {
			if got := app.Find("id:" + id).Props.HitSlop; got != want {
				t.Errorf("%s takes presses %v past its look, want %v", id, got, want)
			}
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
		inc, dec := app.Find("label:Increase"), app.Find("label:Decrease")
		if row := inc.Frame.Origin.Y == dec.Frame.Origin.Y; row != touch {
			t.Errorf("the steppers sit in a row, a minus and a plus: %v, want %v", row, touch)
		}
		app.Press("button")
		if touch {
			// Above the button, in its slop.
			app.PressAt("button", driver.Point{X: 160, Y: -4})
			pressed--
		}
		app.Press("row")
		app.Type("label:Code", "123456")
		if pressed != 2 || completed != "123456" {
			t.Fatal("the form lost a press or OTP editing")
		}
	})
}

// TestAdaptCompact opens what Adapt.Compact presents another way, on every
// device in every mode: a dialog as a bottom sheet, a command dialog of no
// fixed width, and menus and dropdowns as sheets of taller rows.
func TestAdaptCompact(t *testing.T) {
	headless(t)
	eachMode(t, func(t *testing.T, e core.Environment, m mode, _, narrow bool) {
		touch := m == on || m == auto && narrow
		open := func(content func(cx *core.Scope) core.Node) *nsgotest.App {
			app, _ := start(t, e, func(cx *core.Scope) core.Node {
				SetAdapt(cx, Adapt{Compact: CompactMode(m)})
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

// TestAdaptCompactFollowsTheWindow takes a small window's forms as a
// desktop's window narrows past CompactWidth under CompactAuto, and leaves
// them as it widens again.
func TestAdaptCompactFollowsTheWindow(t *testing.T) {
	headless(t)
	app, _ := start(t, desktopEnv, func(cx *core.Scope) core.Node {
		SetAdapt(cx, Adapt{Compact: CompactAuto})
		return Select[string]{TestID: "fruit", Label: "Fruit", Options: fruitOptions()}
	})
	rowOf := func() core.Points {
		app.Press("fruit")
		row := app.Find("role:option Apple")
		app.Key("Escape")
		app.Advance(time.Second)
		return row.Frame.Size.Height
	}
	for _, c := range []struct {
		width core.Points
		row   core.Points
	}{{1000, menuRowHeight}, {CompactWidth - 1, sheetRowHeight}, {CompactWidth, menuRowHeight}} {
		app.Resize(c.width, 760)
		if got := rowOf(); got != c.row {
			t.Errorf("in a window %v wide a row is %v tall, want %v", c.width, got, c.row)
		}
	}
}

// TestAdaptSystem shows the platform's switch as Adapt.System says: never
// with SystemOff, on Apple's platforms with SystemAuto, and wherever the
// platform has one with SystemOn; ui's own elsewhere.
func TestAdaptSystem(t *testing.T) {
	headless(t)
	for _, c := range []struct {
		os    core.OS
		idiom core.Idiom
		// native is whether SystemAuto and SystemOn show the platform's.
		auto, on bool
	}{
		{core.OSMacOS, core.IdiomDesktop, true, true}, {core.OSIOS, core.IdiomPhone, true, true}, {core.OSIOS, core.IdiomWatch, false, false},
		{core.OSAndroid, core.IdiomPhone, false, true},
		{core.OSWindows, core.IdiomDesktop, false, false}, {core.OSLinux, core.IdiomDesktop, false, false}, {core.OSWeb, core.IdiomDesktop, false, false},
	} {
		for m, want := range map[SystemMode]bool{SystemOff: false, SystemAuto: c.auto, SystemOn: c.on} {
			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				SetAdapt(cx, Adapt{System: m})
				return Switch{Checked: func() bool { return true }, Label: "Wi-Fi"}
			}, nsgotest.Environment(core.Environment{OS: c.os, Idiom: c.idiom}))
			if native := app.FindMounted("label:Wi-Fi").Component != ""; native != want {
				t.Errorf("%v %v with System %d: native %v, want %v", c.os, c.idiom, m, native, want)
			}
		}
	}
}

// TestAdaptDefaultAndNesting gives an app that sets nothing the same
// sizes and forms on a phone as on a desktop, and lets a nested SetAdapt
// override its ancestor's for its subtree alone, one way at a time.
func TestAdaptDefaultAndNesting(t *testing.T) {
	headless(t)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		open := core.NewSignal(cx, true)
		return core.View{Children: []core.Node{
			Button{Text: "Plain", TestID: "plain"},
			Dialog{Open: open.Get, Title: "Rename", TestID: "dialog"},
		}}
	}, nsgotest.Environment(phoneEnv), size(phoneEnv))
	if got := app.Find("plain").Frame.Size.Height; got != ButtonHeight {
		t.Fatalf("with no SetAdapt a phone's button is %v tall, want %v", got, ButtonHeight)
	}
	if inSheet(app.Find("text:Rename")) {
		t.Fatal("with no SetAdapt a phone's dialog is a sheet")
	}

	app = nsgotest.Start(t, func(cx *core.Scope) core.Node {
		SetAdapt(cx, Adapt{Touch: TouchOn, Compact: CompactOn})
		return core.View{Style: core.Style{AlignItems: core.AlignStart}, Children: []core.Node{
			Button{Text: "Before", TestID: "before"},
			core.Func(func(cx *core.Scope) core.Node {
				a := AdaptOf(cx)
				a.Touch = TouchOff
				SetAdapt(cx, a)
				return core.View{Style: core.Style{AlignItems: core.AlignStart}, Children: []core.Node{
					Button{Text: "Inner", TestID: "inner"},
					Dialog{Open: func() bool { return true }, Title: "Inner dialog"},
					core.Func(func(cx *core.Scope) core.Node {
						SetAdapt(cx, Adapt{Touch: TouchAuto})
						return Button{Text: "Innermost", TestID: "innermost"}
					}),
				}}
			}),
			Button{Text: "After", TestID: "after", Icon: lucide.Plus},
		}}
	}, nsgotest.Environment(desktopEnv), size(desktopEnv))
	finger := core.Edges{Top: 8, Right: 8, Bottom: 8, Left: 8}
	for id, want := range map[string]core.Edges{"before": finger, "inner": {}, "innermost": {}, "after": finger} {
		if got := app.Find(id).Props.HitSlop; got != want {
			t.Errorf("%s takes presses %v past its look, want %v", id, got, want)
		}
	}
	if !inSheet(app.Find("text:Inner dialog")) {
		t.Error("a subtree that changed Touch alone lost its ancestor's Compact")
	}
}
