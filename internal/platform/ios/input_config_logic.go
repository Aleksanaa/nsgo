package ios

import "github.com/nsgo-dev/nsgo/internal/driver"

// inputConfigContentOnly reports whether next differs from prev only in Content
// (the layout rect inside the input view), so an already-configured native
// editor only needs its frame laid out again without re-applying text
// attributes or keyboard traits that could disturb an active IME or dictation
// session.
func inputConfigContentOnly(configured bool, prev, next driver.InputConfig) bool {
	if !configured {
		return false
	}
	prev.Content = next.Content
	return prev.Equal(next)
}

// inputTintColor resolves the UIKit tintColor for an input's UITextField or
// UITextView, or 0 to keep UIKit's default tint. UIKit drives the caret,
// selection handles (automatically fading tintColor for selection highlights),
// and the iPadOS hardware-keyboard floating IME candidate capsule from
// tintColor. Explicit non-zero CaretColor on normal inputs (HideCaret == false)
// is preserved verbatim to honor CSS caret-color semantics; implicit
// SelectionColor fallbacks and hidden-caret sinks resolve to an opaque visible
// color (falling back to AccentColor) so the IME candidate capsule stays
// readable.
func inputTintColor(c driver.InputConfig) driver.Color {
	if c.HideCaret {
		col := c.CaretColor
		if col&0xff == 0 {
			col = c.AccentColor
		}
		if col&0xff == 0 {
			return 0
		}
		return col | 0xff
	}
	if c.CaretColor != 0 {
		return c.CaretColor
	}
	col := c.SelectionColor
	if col&0xff == 0 {
		col = c.AccentColor
	}
	if col&0xff == 0 {
		return 0
	}
	return col | 0xff
}
