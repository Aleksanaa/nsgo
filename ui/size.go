package ui

import "github.com/nsgo-dev/nsgo/core"

// Size is a control's size. Its zero value is the standard size. The measures below are the default form's; a Button is taller in the touch form (SetAdapt).
type Size uint8

const (
	// SizeDefault is the standard size, 28 pt tall in 13 pt text.
	SizeDefault Size = iota
	// SizeSmall is 24 pt tall in 12 pt text, for dense rows.
	SizeSmall
	// SizeLarge is 32 pt tall in 14 pt text, for what leads a page.
	SizeLarge
)

// sized picks a value by the size.
func sized[T any](s Size, standard, small, large T) T {
	switch s {
	case SizeSmall:
		return small
	case SizeLarge:
		return large
	}
	return standard
}

// Height is the height of a control of the size in the default form, to line others up with it. In the touch form (SetAdapt) a Button is 44, 40 and 48 points tall instead.
func (s Size) Height() core.Points { return sized[core.Points](s, ButtonHeight, 24, 32) }

// heightFor is a Button's height at the size, taller with Adapt.Touch, to meet the platforms' 44-point targets, which its padding gives it there. The larger target belongs to ui: core and base keep one size on every device.
func (s Size) heightFor(touch bool) core.Points {
	if !touch {
		return s.Height()
	}
	return sized[core.Points](s, 44, 40, 48)
}

// text is the type of a control of the size.
func (s Size) text() core.Style {
	return sized(s, TypeBody, TypeCaption, core.Style{FontSize: 14, LineHeight: 20})
}

// glyph is an icon's size in a button of the size.
func (s Size) glyph() core.Points { return sized[core.Points](s, 14, 12, 16) }

// mark is an icon's size beside text of the size, and a selection
// control's.
func (s Size) mark() core.Points { return sized(s, iconSize, 14, 18) }

// inset is what a control of the size keeps either side of its text.
func (s Size) inset() core.Points { return sized[core.Points](s, 14, 10, 18) }

// touchInset is inset with Adapt.Touch, roomier for a finger.
func (s Size) touchInset() core.Points { return sized[core.Points](s, 20, 16, 24) }
