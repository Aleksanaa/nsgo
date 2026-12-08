//go:build nsgo_nobuttonbusy

package ui

import "github.com/nsgo-dev/nsgo/core"

// busyContent is omitted in release builds where no package sets Button.Busy
// (nsgo_nobuttonbusy), keeping Spinner, ProgressRing, base.Progress, Canvas
// and CSS Grid out of plain-button apps.
func (b Button) busyContent(children []core.Node, _ core.Style, _ func() core.Style, _ bool) []core.Node {
	return children
}
