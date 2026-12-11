// Package caption is the window controls NSGo draws in a hidden title bar
// on Windows and Linux: where the minimize, maximize and close buttons sit
// and the colors they show in, so both backends draw the same buttons.
package caption

import (
	"slices"
	"strings"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// Button is one of the window controls.
type Button uint8

const (
	None Button = iota
	Minimize
	Maximize
	Close
)

// Buttons are the default controls from the right edge leftward.
var Buttons = [3]Button{Close, Maximize, Minimize}

// Placement is which window controls sit on the left and right edges of a
// hidden title bar, each side listed left to right.
type Placement struct {
	Left       [3]Button
	LeftCount  int
	Right      [3]Button
	RightCount int
	// Set distinguishes an explicit empty placement (such as ":") from the
	// zero value, which falls back to DefaultPlacement.
	Set bool
}

// DefaultPlacement puts minimize, maximize and close on the right edge,
// matching Windows and GTK's default decoration layout.
func DefaultPlacement() Placement {
	return Placement{
		Right:      [3]Button{Minimize, Maximize, Close},
		RightCount: 3,
		Set:        true,
	}
}

// LeftButtons returns the buttons on the left edge, left to right.
func (p Placement) LeftButtons() []Button { return p.Left[:p.LeftCount] }

// RightButtons returns the buttons on the right edge, left to right.
func (p Placement) RightButtons() []Button { return p.Right[:p.RightCount] }

// Contains reports whether b appears on either side of p.
func (p Placement) Contains(b Button) bool {
	if b == None {
		return false
	}
	return slices.Contains(p.LeftButtons(), b) || slices.Contains(p.RightButtons(), b)
}

// ParsePlacement parses a desktop decoration-layout string such as GTK's
// gtk-decoration-layout or GNOME's button-layout ("appmenu:close", "close:",
// ":minimize,maximize,close") into left and right button lists. Unknown tokens
// (appmenu, menu, icon, spacer, ...) and duplicate button names are ignored.
// An empty or whitespace-only string falls back to DefaultPlacement; an
// explicit empty layout such as ":" produces no buttons on either side.
func ParsePlacement(layout string) Placement {
	if strings.TrimSpace(layout) == "" {
		return DefaultPlacement()
	}
	leftRaw, rightRaw, _ := strings.Cut(layout, ":")
	var seen [4]bool
	p := Placement{Set: true}
	parseSide := func(raw string, dst *[3]Button, count *int) {
		for tok := range strings.SplitSeq(raw, ",") {
			var b Button
			switch strings.ToLower(strings.TrimSpace(tok)) {
			case "minimize":
				b = Minimize
			case "maximize":
				b = Maximize
			case "close":
				b = Close
			default:
				continue
			}
			if seen[b] || *count >= len(dst) {
				continue
			}
			seen[b] = true
			dst[*count] = b
			*count++
		}
	}
	parseSide(leftRaw, &p.Left, &p.LeftCount)
	parseSide(rightRaw, &p.Right, &p.RightCount)
	return p
}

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

// Span is how far count buttons reach in from one edge in style.
func Span(style driver.WindowControlsStyle, count int) driver.Points {
	if count <= 0 {
		return 0
	}
	if style == driver.WindowControlsSystem {
		return driver.Points(count) * SystemWidth
	}
	return Margin + driver.Points(count)*ButtonSize + driver.Points(count-1)*ButtonGap
}

// Right is how far the default three buttons reach in from the right edge in style.
func Right(style driver.WindowControlsStyle) driver.Points {
	return Span(style, len(Buttons))
}

// Insets reports how far p's left and right buttons reach in from their edges in style.
func Insets(style driver.WindowControlsStyle, p Placement) (left, right driver.Points) {
	if !p.Set {
		p = DefaultPlacement()
	}
	return Span(style, p.LeftCount), Span(style, p.RightCount)
}

// Geometry is the size of each button and where the rows sit in a bar
// height tall, in any unit: points, or pixels scaled by the backend.
type Geometry[T int32 | driver.Points] struct {
	Width, Height, Top, Gap, Margin T
	// Placement holds the buttons on each side of the bar. The zero value
	// uses DefaultPlacement (minimize, maximize, close on the right).
	Placement Placement
}

// Layout is style's buttons in a bar height tall, scale turning each of
// NSGo's lengths into the backend's unit, using DefaultPlacement.
func Layout[T int32 | driver.Points](style driver.WindowControlsStyle, height T, scale func(driver.Points) T) Geometry[T] {
	if style == driver.WindowControlsSystem {
		return Geometry[T]{Width: scale(SystemWidth), Height: height}
	}
	size := scale(ButtonSize)
	return Geometry[T]{Width: size, Height: size, Top: (height - size) / 2, Gap: scale(ButtonGap), Margin: scale(Margin)}
}

// LayoutWith is Layout with an explicit left/right button placement.
func LayoutWith[T int32 | driver.Points](style driver.WindowControlsStyle, height T, scale func(driver.Points) T, p Placement) Geometry[T] {
	g := Layout(style, height, scale)
	g.Placement = p
	return g
}

func (g Geometry[T]) placement() Placement {
	if !g.Placement.Set {
		return DefaultPlacement()
	}
	return g.Placement
}

// Left is the left edge of the i-th button of Buttons from the right edge in a bar width wide.
func (g Geometry[T]) Left(i int, width T) T {
	return width - g.Margin - T(i)*(g.Width+g.Gap) - g.Width
}

// LeftSideX is the left edge of the i-th button on the left side (left to right).
func (g Geometry[T]) LeftSideX(i int) T {
	return g.Margin + T(i)*(g.Width+g.Gap)
}

// RightSideX is the left edge of the i-th button on the right side (left to right)
// in a bar width wide.
func (g Geometry[T]) RightSideX(i int, width T) T {
	return g.Left(g.placement().RightCount-1-i, width)
}

// ButtonX returns the left edge of b in a bar width wide and whether b is present.
func (g Geometry[T]) ButtonX(b Button, width T) (T, bool) {
	if b == None {
		return 0, false
	}
	p := g.placement()
	for i, btn := range p.LeftButtons() {
		if btn == b {
			return g.LeftSideX(i), true
		}
	}
	for i, btn := range p.RightButtons() {
		if btn == b {
			return g.RightSideX(i, width), true
		}
	}
	return 0, false
}

// ForEach visits every placed button (left side left-to-right, then right side
// left-to-right) with its left edge in a bar width wide.
func (g Geometry[T]) ForEach(width T, fn func(b Button, left T)) {
	p := g.placement()
	for i, b := range p.LeftButtons() {
		fn(b, g.LeftSideX(i))
	}
	for i, b := range p.RightButtons() {
		fn(b, g.RightSideX(i, width))
	}
}

// SideInset is how far count buttons reach in from an edge in g's unit.
func (g Geometry[T]) SideInset(count int) T {
	if count <= 0 {
		return 0
	}
	return g.Margin + T(count)*g.Width + T(count-1)*g.Gap
}

// LeftInset is how far g's left-side buttons reach in from the left edge.
func (g Geometry[T]) LeftInset() T { return g.SideInset(g.placement().LeftCount) }

// RightInset is how far g's right-side buttons reach in from the right edge.
func (g Geometry[T]) RightInset() T { return g.SideInset(g.placement().RightCount) }

// At is the button under (x, y) in a bar width wide, or None.
func (g Geometry[T]) At(x, y, width T) Button {
	if y < g.Top || y >= g.Top+g.Height {
		return None
	}
	p := g.placement()
	for i, b := range p.LeftButtons() {
		if left := g.LeftSideX(i); x >= left && x < left+g.Width {
			return b
		}
	}
	for i, b := range p.RightButtons() {
		if left := g.RightSideX(i, width); x >= left && x < left+g.Width {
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
