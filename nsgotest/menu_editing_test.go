package nsgotest_test

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestEditingRoleMenuShortcutsReachOnSelectOnDesktops(t *testing.T) {
	for _, tc := range []struct {
		name string
		os   core.OS
	}{
		{"macos", core.OSMacOS},
		{"windows", core.OSWindows},
		{"linux", core.OSLinux},
	} {
		t.Run(tc.name, func(t *testing.T) {
			undone := 0
			copied := 0
			cut := 0
			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				desktop.SetApplicationMenu(cx, []desktop.MenuItem{{
					Label: "Edit",
					Items: []desktop.MenuItem{
						{Role: desktop.MenuUndo, OnSelect: func() { undone++ }},
						{Role: desktop.MenuCopy, OnSelect: func() { copied++ }},
						{Role: desktop.MenuCut, OnSelect: func() { cut++ }},
						{Role: desktop.MenuRedo}, // no OnSelect
					},
				}})
				val := core.NewSignal(cx, "hello")
				return core.View{Children: []core.Node{
					core.Input{TestID: "field", Value: val.Get, OnChange: val.Set},
					core.View{TestID: "canvas", Role: core.RoleButton, Label: "Canvas"},
				}}
			}, nsgotest.Environment(core.Environment{OS: tc.os, Idiom: core.IdiomDesktop}))

			// With no field focused, Ctrl+Z / Cmd+Z, Ctrl+C / Cmd+C and Ctrl+X / Cmd+X run OnSelect.
			app.Key("mod+z")
			if undone != 1 {
				t.Fatalf("mod+z unfocused: undone = %d, want 1", undone)
			}
			app.Key("mod+c")
			if copied != 1 {
				t.Fatalf("mod+c unfocused: copied = %d, want 1", copied)
			}
			app.Key("mod+x")
			if cut != 1 {
				t.Fatalf("mod+x unfocused: cut = %d, want 1", cut)
			}
			// Role without OnSelect behaves as before.
			app.Key("mod+y")

			// With a text field focused, editing shortcuts go to the field and do not run OnSelect.
			app.Focus("id:field")
			app.Key("mod+a")
			app.Key("mod+c")
			if copied != 1 || app.Clipboard != "hello" {
				t.Fatalf("mod+c while editing: copied = %d, clipboard = %q, want 1 and %q", copied, app.Clipboard, "hello")
			}
			app.Key("mod+x")
			if cut != 1 || app.Find("id:field").Text != "" {
				t.Fatalf("mod+x while editing: cut = %d, field = %q, want 1 and empty", cut, app.Find("id:field").Text)
			}
		})
	}
}
