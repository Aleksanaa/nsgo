package diagram

import (
	"github.com/nsgo-dev/nsgo/base/textview"
	"github.com/nsgo-dev/nsgo/core"
)

// Plugin draws a text view's mermaid code blocks, in any case, as Mermaid's own Markdown writes them, for textview.TextView{Plugins: []textview.Plugin{diagram.Plugin()}} or textview.Provide. Each lays out to its block's width, centered, keeping a sideways scroll for a diagram limu cannot fit, and a copy takes its source between ```mermaid fences. A diagram that fails shows its source in the monospaced font. An app that themes its diagrams or gives them icons sets the plugin's RenderCode to a View of its own.
func Plugin() textview.Plugin {
	return textview.Plugin{CodeLanguage: "mermaid", RenderCode: func(cx *core.Scope, code textview.CodeBlock) core.Node {
		return View{Source: code.Code, ErrorStyle: core.Style{FontFamily: core.FontMonospace}}
	}}
}
