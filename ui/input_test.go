package ui

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestTouchFollowsPointer verifies that ui.Touch follows Env.Pointer() rather
// than hard-coding device idioms: false on desktops, Mac-idiom runs, TVs, and
// non-desktop idioms with a fine pointer; true on phones and tablets with a
// coarse pointer (#4044).
func TestTouchFollowsPointer(t *testing.T) {
	headless(t)
	cases := []struct {
		name string
		env  core.Environment
		want bool
	}{
		{"desktop", core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}, false},
		{"ios-on-mac", core.Environment{OS: core.OSIOS, Idiom: core.IdiomMac}, false},
		{"tv", core.Environment{OS: core.OSAndroid, Idiom: core.IdiomTV}, false},
		{"tablet-fine-pointer", core.Environment{OS: core.OSIOS, Idiom: core.IdiomTablet, Pointer: core.PointerFine}, false},
		{"phone-fine-pointer", core.Environment{OS: core.OSIOS, Idiom: core.IdiomPhone, Pointer: core.PointerFine}, false},
		{"phone", core.Environment{OS: core.OSIOS, Idiom: core.IdiomPhone}, true},
		{"tablet", core.Environment{OS: core.OSIOS, Idiom: core.IdiomTablet}, true},
		{"desktop-coarse-pointer", core.Environment{OS: core.OSLinux, Idiom: core.IdiomDesktop, Pointer: core.PointerCoarse}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var got bool
			nsgotest.Start(t, func(cx *core.Scope) core.Node {
				got = Touch(cx)
				return core.View{}
			}, nsgotest.Environment(tc.env))
			if got != tc.want {
				t.Fatalf("Touch(%s) = %v, want %v", tc.name, got, tc.want)
			}
		})
	}
}

// TestShortcutHintsFollowHardwareKeyboard verifies that shortcut hints across
// Button, SidebarButton, IconButton tooltips, popup MenuItem and CommandRow
// follow Env.HardwareKeyboard() and update reactively when a physical keyboard
// connects or disconnects (#4044).
func TestShortcutHintsFollowHardwareKeyboard(t *testing.T) {
	headless(t)
	tabletNoKB := core.Environment{OS: core.OSIOS, Idiom: core.IdiomTablet, HardwareKeyboard: false, Locale: "en-US"}
	tabletWithKB := core.Environment{OS: core.OSIOS, Idiom: core.IdiomTablet, HardwareKeyboard: true, Locale: "en-US"}

	build := func(cx *core.Scope) core.Node {
		return core.View{Style: core.Style{Gap: 12, AlignItems: core.AlignStart}, Children: []core.Node{
			Button{Text: "Send", Shortcut: "mod+enter", TestID: "send"},
			SidebarButton{Text: "Search", Shortcut: "mod+k", TestID: "search"},
			IconButton{Icon: lucide.Plus, Label: "Zoom in", Shortcut: "mod+=", TestID: "zoom"},
			Menu{TestID: "menu", Trigger: Button{Text: "Edit"}, Children: []core.Node{
				MenuItem{Text: "Copy", Shortcut: "mod+c"},
			}},
			Command{Style: core.Style{Width: core.Pt(320), Height: core.Pt(160)}, Items: func() []base.CommandItem {
				return []base.CommandItem{{ID: "a", Label: "Alpha", Shortcut: "mod+a"}}
			}},
		}}
	}

	// Tablet with a hardware keyboard shows every shortcut hint.
	withKB, _ := start(t, tabletWithKB, build, nsgotest.Size(1000, 760))
	if !withKB.Exists("send-shortcut") {
		t.Fatal("tablet with hardware keyboard did not show Button shortcut")
	}
	if !withKB.Exists("text:⌘K") {
		t.Fatal("tablet with hardware keyboard did not show SidebarButton shortcut")
	}
	if !withKB.Exists("text:⌘A") {
		t.Fatal("tablet with hardware keyboard did not show CommandRow shortcut")
	}
	withKB.Press("menu")
	if !withKB.Exists("text:⌘C") {
		t.Fatal("tablet with hardware keyboard did not show popup MenuItem shortcut")
	}
	withKB.Key("Escape")
	withKB.Settle()

	// Tablet without a hardware keyboard hides every shortcut hint, popup menus included.
	noKB, _ := start(t, tabletNoKB, build, nsgotest.Size(1000, 760))
	if noKB.Exists("send-shortcut") {
		t.Fatal("tablet without hardware keyboard showed Button shortcut")
	}
	if noKB.Exists("text:⌘K") {
		t.Fatal("tablet without hardware keyboard showed SidebarButton shortcut")
	}
	if noKB.Exists("text:⌘A") {
		t.Fatal("tablet without hardware keyboard showed CommandRow shortcut")
	}
	noKB.Press("menu")
	if noKB.Exists("text:⌘C") {
		t.Fatal("tablet without hardware keyboard showed popup MenuItem shortcut")
	}
	noKB.Key("Escape")
	noKB.Settle()

	// Attaching a physical keyboard updates shortcut hints in place, and detaching hides them again.
	noKB.SetEnvironment(tabletWithKB)
	if !noKB.Exists("send-shortcut") {
		t.Fatal("attaching hardware keyboard did not show Button shortcut")
	}
	if !noKB.Exists("text:⌘K") {
		t.Fatal("attaching hardware keyboard did not show SidebarButton shortcut")
	}
	if !noKB.Exists("text:⌘A") {
		t.Fatal("attaching hardware keyboard did not show CommandRow shortcut")
	}
	noKB.Press("menu")
	if !noKB.Exists("text:⌘C") {
		t.Fatal("attaching hardware keyboard did not show popup MenuItem shortcut")
	}
	noKB.SetEnvironment(tabletNoKB)
	if noKB.Exists("send-shortcut") || noKB.Exists("text:⌘K") || noKB.Exists("text:⌘A") || noKB.Exists("text:⌘C") {
		t.Fatal("detaching hardware keyboard did not hide shortcut hints")
	}

	// Tooltip shortcut follows Env.HardwareKeyboard() reactively on a hoverable desktop.
	webNoKB := core.Environment{OS: core.OSWeb, Idiom: core.IdiomDesktop, HardwareKeyboard: false, Locale: "en-US"}
	webWithKB := core.Environment{OS: core.OSWeb, Idiom: core.IdiomDesktop, HardwareKeyboard: true, Locale: "en-US"}
	tipApp, _ := start(t, webNoKB, func(cx *core.Scope) core.Node {
		return core.View{Style: core.Style{AlignItems: core.AlignStart, Padding: core.All(40)}, Children: []core.Node{
			IconButton{Icon: lucide.Plus, Label: "Zoom in", Shortcut: "mod+=", TestID: "zoom"},
		}}
	}, nsgotest.Size(1000, 760))
	tipApp.Hover("id:zoom")
	tipApp.Advance(600 * time.Millisecond)
	tipApp.Find("text:Zoom in")
	if tipApp.Exists("text:Ctrl+=") || tipApp.Exists("text:⌘=") {
		t.Fatal("tooltip showed shortcut without hardware keyboard")
	}
	tipApp.SetEnvironment(webWithKB)
	if !tipApp.Exists("text:Ctrl+=") {
		t.Fatal("attaching hardware keyboard did not show IconButton tooltip shortcut")
	}
	tipApp.SetEnvironment(webNoKB)
	if tipApp.Exists("text:Ctrl+=") {
		t.Fatal("detaching hardware keyboard did not hide IconButton tooltip shortcut")
	}
}

// TestIdiomMacPointerAndAdapt verifies that an iPhone/iPad app running on a
// Mac (IdiomMac: fine pointer, hardware keyboard) shows AvatarGroup's hover
// fan, hides Sidebar's collapsible arrow until hover, shows shortcut hints,
// and keeps default (non-touch) button heights under TouchAuto (#4044).
func TestIdiomMacPointerAndAdapt(t *testing.T) {
	headless(t)
	macIdiom := core.Environment{OS: core.OSIOS, Idiom: core.IdiomMac, Locale: "en-US"}
	app, _ := start(t, macIdiom, func(cx *core.Scope) core.Node {
		var members []AvatarGroupMember
		for _, name := range []string{"Ada", "Grace", "Alan", "Edsger"} {
			members = append(members, AvatarGroupMember{Name: name})
		}
		sections := sidebarSections(nil, nil)
		return core.View{Style: core.Style{Gap: 12, AlignItems: core.AlignStart}, Children: []core.Node{
			Button{Text: "Send", Shortcut: "mod+enter", TestID: "send"},
			AvatarGroup{TestID: "team", Label: "Team", Max: 3, Members: members},
			core.View{Style: core.Style{Width: core.Pt(220), Height: core.Pt(300)}, Children: []core.Node{
				Sidebar{Sections: sections},
			}},
		}}
	}, nsgotest.Size(1000, 760))

	if got := app.Find("send").Frame.Size.Height; got != ButtonHeight {
		t.Fatalf("IdiomMac button height under TouchAuto = %v, want %v", got, ButtonHeight)
	}
	if !app.Exists("send-shortcut") {
		t.Fatal("IdiomMac did not show Button shortcut hint")
	}
	first := app.Find("role:image Ada").Parent.Parent
	app.Hover("team")
	if got := first.Style.Transform.TranslateX; got >= 0 {
		t.Fatalf("IdiomMac AvatarGroup hovered first slot TranslateX = %v, want < 0", got)
	}
	app.HoverOut()

	arrow := app.Find("role:button Projects").Children[2]
	if got := float32(arrow.Style.Opacity); got != 0 {
		t.Fatalf("IdiomMac sidebar arrow opacity at rest = %v, want 0", got)
	}
	app.Hover("role:button Projects")
	if got := float32(app.Find("role:button Projects").Children[2].Style.Opacity); got != 1 {
		t.Fatalf("IdiomMac sidebar arrow opacity on hover = %v, want 1", got)
	}

	// A TV has PointerNone: TouchAuto keeps non-touch heights, while hover-only UI stays off.
	tvEnv := core.Environment{OS: core.OSAndroid, Idiom: core.IdiomTV, Locale: "en-US"}
	tvApp, _ := start(t, tvEnv, func(cx *core.Scope) core.Node {
		var members []AvatarGroupMember
		for _, name := range []string{"Ada", "Grace", "Alan"} {
			members = append(members, AvatarGroupMember{Name: name})
		}
		sections := sidebarSections(nil, nil)
		return core.View{Style: core.Style{Gap: 12, AlignItems: core.AlignStart}, Children: []core.Node{
			Button{Text: "OK", TestID: "ok"},
			AvatarGroup{TestID: "team", Label: "Team", Max: 3, Members: members},
			core.View{Style: core.Style{Width: core.Pt(220), Height: core.Pt(300)}, Children: []core.Node{
				Sidebar{Sections: sections},
			}},
		}}
	}, nsgotest.Size(1000, 760))
	if got := tvApp.Find("ok").Frame.Size.Height; got != ButtonHeight {
		t.Fatalf("TV button height under TouchAuto = %v, want %v", got, ButtonHeight)
	}
	if got := float32(tvApp.Find("role:button Projects").Children[2].Style.Opacity); got != 1 {
		t.Fatalf("TV sidebar arrow opacity = %v, want 1 (always visible without fine pointer)", got)
	}
	tvFirst := tvApp.Find("role:image Ada").Parent
	tvApp.Hover("team")
	if got := tvFirst.Style.Transform.TranslateX; got != 0 {
		t.Fatalf("TV AvatarGroup hovered first slot TranslateX = %v, want 0", got)
	}
}
