// Package caption is the window controls NSGo draws in a hidden title bar
// on Windows and Linux: where the minimize, maximize and close buttons sit
// and the colors they show in, so both backends draw the same buttons.
package caption

import "github.com/nsgo-dev/nsgo/internal/driver"

// Button is one of the window controls.
type Button uint8

const (
	None Button = iota
	Minimize
	Maximize
	Close
)

// Buttons are the controls from the right edge leftward.
var Buttons = [3]Button{Close, Maximize, Minimize}

// NSGo's buttons are 32 point squares 4 apart, their glyphs 10, as
// Windows' own are at 96 DPI, centered in the app's bar and 8 points in
// from the right edge; the bar is 32 tall unless the app says otherwise.
// WindowControlsSystem's are Windows 11's: full-height rectangles 46
// points wide, flush with the edge.
const (
	DefaultHeight driver.Points = 32
	ButtonSize    driver.Points = 32
	ButtonGap     driver.Points = 4
	Margin        driver.Points = 8
	GlyphSize     driver.Points = 10
	SystemWidth   driver.Points = 46
)

// Height is the bar a hidden title bar of the app's height keeps for the
// buttons: at least DefaultHeight.
func Height(app driver.Points) driver.Points { return max(app, DefaultHeight) }

// Right is how far the buttons reach in from the right edge in style.
func Right(style driver.WindowControlsStyle) driver.Points {
	if style == driver.WindowControlsSystem {
		return 3 * SystemWidth
	}
	return Margin + 3*ButtonSize + 2*ButtonGap
}

// Geometry is the size of each button and where the row sits in a bar
// height tall, in any unit: points, or pixels scaled by the backend.
type Geometry[T int32 | driver.Points] struct {
	Width, Height, Top, Gap, Margin T
}

// Layout is style's buttons in a bar height tall, scale turning each of
// NSGo's lengths into the backend's unit.
func Layout[T int32 | driver.Points](style driver.WindowControlsStyle, height T, scale func(driver.Points) T) Geometry[T] {
	if style == driver.WindowControlsSystem {
		return Geometry[T]{Width: scale(SystemWidth), Height: height}
	}
	size := scale(ButtonSize)
	return Geometry[T]{Width: size, Height: size, Top: (height - size) / 2, Gap: scale(ButtonGap), Margin: scale(Margin)}
}

// Left is the left edge of the i-th button of Buttons in a bar width wide.
func (g Geometry[T]) Left(i int, width T) T {
	return width - g.Margin - T(i)*(g.Width+g.Gap) - g.Width
}

// At is the button of Buttons under p in a bar width wide, or None.
func (g Geometry[T]) At(x, y, width T) Button {
	if y < g.Top || y >= g.Top+g.Height {
		return None
	}
	for i, b := range Buttons {
		if left := g.Left(i, width); x >= left && x < left+g.Width {
			return b
		}
	}
	return None
}

// Background is the fill behind b, transparent unless it is hovered:
// red for close, a faint gray of the text's color for the others.
func Background(b Button, style driver.WindowControlsStyle, hovered, pressed, dark bool) driver.Color {
	system := style == driver.WindowControlsSystem
	switch {
	case !hovered:
		return 0
	case b == Close && pressed:
		return 0xc42b1cff
	case b == Close:
		return 0xe81123ff
	case system && pressed && !dark:
		return 0x00000024
	case system && pressed:
		return 0xffffff24
	case system && !dark:
		return 0x00000014
	case system:
		return 0xffffff14
	case !dark && pressed:
		return 0x33333324
	case !dark:
		return 0x33333314
	case pressed:
		return 0xeaeaea24
	default:
		return 0xeaeaea14
	}
}

// Foreground is the color of b's glyph: dimmer when the window's
// constraints disable it or the window is inactive, white on a hovered
// close button.
func Foreground(b Button, hovered, enabled, inactive, dark bool) driver.Color {
	fg := driver.Color(0x717171ff)
	if dark {
		fg = 0xb7b7b7ff
	}
	switch {
	case !enabled:
		return fg&^0xff | 0x48
	case b == Close && hovered:
		return 0xffffffff
	case inactive && !hovered:
		return fg&^0xff | 0x70
	}
	return fg
}

// Enabled reports whether constraints leave b.
func Enabled(b Button, c driver.WindowConstraints) bool {
	return !(b == Minimize && c.NoMinimize || b == Maximize && c.NoMaximize)
}
