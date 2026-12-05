//go:build ios && !tvos && nsgotest

package ios_test

import (
	"testing"
	"time"

	_ "github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/platform/ios"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestTitledScreenAccessibility(t *testing.T) {
	const wait = 5 * time.Second
	var rename, labelNote func(string)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		title := core.NewSignal(cx, "Details")
		note := core.NewSignal(cx, "")
		rename, labelNote = title.Set, note.Set
		nav := base.NewNav(cx, false)
		buttonStyle := core.Style{Width: core.Pt(160), Height: core.Pt(44)}
		return nav.Stack(core.Style{FlexGrow: 1}, func(_ *core.Scope, open bool, _ func() int) base.NavPage {
			if !open {
				return base.NavPage{Title: "Home", Children: []core.Node{
					base.Button{TestID: "open", Label: "Open details", Style: buttonStyle, OnPress: func(core.PressEvent) { nav.Push(true) }},
				}}
			}
			return base.NavPage{TestID: "details", TitleFunc: title.Get, Children: []core.Node{
				base.Button{TestID: "edit", Label: "Edit", Style: buttonStyle},
				base.Button{TestID: "share", Label: "Share", Style: buttonStyle},
				core.View{TestID: "note", LabelFunc: note.Get, Style: buttonStyle},
			}}
		})
	})
	app.Press("id:open")
	check := func(id, wantLabel string, wantExposed bool) {
		t.Helper()
		app.WaitUntil(wait, func() bool {
			label, exposed, ok := ios.ViewAccessibilityForTest(id)
			return ok && label == wantLabel && exposed == wantExposed
		})
	}
	check("details", "Details", false)
	check("edit", "Edit", true)
	check("share", "Share", true)
	check("note", "", false)

	app.Post(func() { rename("Détails"); labelNote("A note") })
	check("details", "Détails", false)
	check("edit", "Edit", true)
	check("share", "Share", true)
	check("note", "A note", true)
	app.Post(func() { labelNote("") })
	check("note", "", false)
}
