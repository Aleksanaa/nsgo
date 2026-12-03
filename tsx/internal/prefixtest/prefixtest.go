// Package prefixtest is a component package of tsx's tests, whose types TypePrefix declares after it.
package prefixtest

import "github.com/nsgo-dev/nsgo/core"

// Size is a chip's size.
type Size string

// Theme is a chip's colors.
type Theme struct{ Fill core.Color }

// Chip is a component of the package.
type Chip struct {
	Size  Size
	Theme *Theme
}

// Render draws nothing of its own.
func (Chip) Render(cx *core.Scope) core.Node { return core.View{} }

// ChipKind keeps its name, which starts with the prefix.
type ChipKind string

// Badge is a second component of the package, with a type named after the prefix already.
type Badge struct{ Kind ChipKind }

// Render draws nothing of its own.
func (Badge) Render(cx *core.Scope) core.Node { return core.View{} }
