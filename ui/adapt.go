package ui

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
)

// Adapt is whether a subtree's controls take their touch sizes and
// forms: taller buttons and fields, larger OTP cells and form rows,
// dialogs as bottom sheets, a NumberInput's minus and plus, and menus
// and dropdowns as sheets. Its zero value keeps one size and form on
// every device; an app chooses another with SetAdapt.
type Adapt uint8

const (
	// AdaptNone gives every device the same sizes and forms.
	AdaptNone Adapt = iota
	// AdaptAuto gives touch devices, as Touch reports them, the touch
	// sizes and forms.
	AdaptAuto
	// AdaptTouch gives every device the touch sizes and forms, such as a
	// touch kiosk, or sheets on a desktop.
	AdaptTouch
)

// adaptKey holds the Adapt SetAdapt gave a subtree.
var adaptKey = core.NewKey("ui.adapt", AdaptNone)

// SetAdapt gives cx and everything it builds from now on a: called at the
// app's root it is the app's, and a deeper call wins for its subtree.
func SetAdapt(cx *core.Scope, a Adapt) { adaptKey.Provide(cx, a) }

// touchForm reports whether cx's controls take their touch sizes and
// forms, as the nearest SetAdapt says.
func touchForm(cx *core.Scope) bool {
	switch adaptKey.Use(cx) {
	case AdaptTouch:
		return true
	case AdaptAuto:
		return Touch(cx)
	}
	return false
}

// presentation is how cx's menus and dropdowns open: as sheets in the
// touch form, else as popups.
func presentation(cx *core.Scope) base.Presentation {
	if touchForm(cx) {
		return base.PresentSheet
	}
	return base.PresentPopup
}

// fieldHeight is a single-line field's height: the default button's, so
// the two line up in either form.
func fieldHeight(cx *core.Scope) core.Points { return SizeDefault.heightFor(touchForm(cx)) }
