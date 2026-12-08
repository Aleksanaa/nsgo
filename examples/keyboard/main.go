// Command keyboard is a companion app for the NSGo Keyboard example input method.
package main

import (
	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

func main() {
	nsgo.Run(Root, nsgo.WindowSize(420, 320))
}

func Root(cx *core.Scope) core.Node {
	draft := core.NewSignal(cx, "")
	colors := ui.ColorsOf(cx)
	return core.View{
		StyleFunc: func() core.Style {
			return core.Style{
				Width:      core.Pct(100),
				Height:     core.Pct(100),
				Padding:    core.All(20),
				Gap:        12,
				Background: cx.Palette().Background,
				Color:      colors.Text(),
			}
		},
		Children: []core.Node{
			core.Text{
				Content: "NSGo Keyboard",
				Style:   ui.TypeHeading.Merge(core.Style{FontSize: 24, LineHeight: 30}),
			},
			core.Text{
				Content: "Enable NSGo Keyboard in system input settings, then switch to it and type below.",
				StyleFunc: func() core.Style {
					return ui.TypeBody.Merge(core.Style{Color: colors.Muted()})
				},
			},
			ui.Input{
				Placeholder: "Type with NSGo Keyboard…",
				Value:       draft.Get,
				OnChange:    draft.Set,
				TestID:      "draft",
			},
		},
	}
}
