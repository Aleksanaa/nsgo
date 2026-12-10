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

// inputTintColor resolves the opaque UIKit tintColor for an input's UITextField
// or UITextView, or 0 to keep UIKit's default tint. UIKit draws the caret,
// selection handles (automatically fading tintColor for the selection highlight),
// and the iPadOS hardware-keyboard IME candidate capsule from tintColor, so a
// translucent color washes out the capsule and a zero-alpha color (such as a
// hidden sink's transparent SelectionColor) makes the selected candidate
// invisible.
func inputTintColor(c driver.InputConfig) driver.Color {
	col := c.Caret()
	if c.HideCaret {
		if c.CaretColor&0xff != 0 {
			col = c.CaretColor
		} else {
			col = c.AccentColor
		}
	} else if col&0xff == 0 {
		col = c.AccentColor
	}
	if col&0xff == 0 {
		return 0
	}
	return col | 0xff
}
