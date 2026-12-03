package formula

import (
	"github.com/nsgo-dev/nsgo/base/textview"
	"github.com/nsgo-dev/nsgo/core"
)

// Plugin typesets a text view's formulas with r, for textview.TextView{Plugins: []textview.Plugin{r.Plugin()}} or textview.Provide: an inline one, or a display one with Display's larger operators and limits, wrapped to its block's padded width. TextView centers its lines and scrolls any unbreakable overflow. A copy takes them as their TeX between $ and $$.
func (r *Renderer) Plugin() textview.Plugin {
	return textview.Plugin{RenderMath: func(cx *core.Scope, m textview.Math) core.Node {
		return View{Source: m.TeX, Display: m.Display, Renderer: r}
	}}
}

// Plugin is Default().Plugin(), for textview.TextView{Plugins: []textview.Plugin{formula.Plugin()}}.
func Plugin() textview.Plugin { return Default().Plugin() }
