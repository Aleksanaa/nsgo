package ui

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
)

// Adapt is how a subtree's controls adapt to the device and the window,
// each way on its own. Its zero value adapts in none: the same sizes,
// forms and looks on every device and at any size. An app chooses with
// SetAdapt.
type Adapt struct {
	// Touch gives controls the sizes of touch targets: buttons 40, 44
	// and 48 points tall, single-line fields as tall as a default button,
	// larger OTP cells and form rows, and a NumberInput's minus and plus.
	// AdaptAuto takes them where Touch reports a touch device.
	Touch AdaptMode
	// Compact gives controls the forms of a small window: dialogs, menus,
	// context menus and dropdowns as sheets from the bottom, and a
	// CommandDialog of no fixed width. AdaptAuto takes them while the
	// window is narrower than CompactWidth, and leaves them as it widens.
	Compact AdaptMode
	// System gives controls the platform's own look where it has one: a
	// Switch is macOS's, iOS's or Android's (core.SystemSwitch).
	System bool
}

// AdaptMode is when one way of Adapt applies.
type AdaptMode uint8

const (
	// AdaptOff never applies it.
	AdaptOff AdaptMode = iota
	// AdaptAuto applies it where the device or the window calls for it.
	AdaptAuto
	// AdaptOn always applies it, such as touch targets on a kiosk or
	// sheets on a desktop.
	AdaptOn
)

// CompactWidth is the window's width below which Adapt.Compact's
// AdaptAuto takes the small window's forms.
const CompactWidth core.Points = 600

// adaptKey holds the Adapt SetAdapt gave a subtree.
var adaptKey = core.NewKey("ui.adapt", Adapt{})

// SetAdapt gives cx and everything it builds from now on a: called at the
// app's root it is the app's, and a deeper call wins for its subtree. To
// change one way alone, change AdaptOf's.
func SetAdapt(cx *core.Scope, a Adapt) { adaptKey.Provide(cx, a) }

// AdaptOf is the Adapt of cx's subtree: the nearest SetAdapt's, else the
// zero value.
func AdaptOf(cx *core.Scope) Adapt { return adaptKey.Use(cx) }

// touchForm reports whether cx's controls take the sizes of touch targets.
func touchForm(cx *core.Scope) bool {
	switch AdaptOf(cx).Touch {
	case AdaptOn:
		return true
	case AdaptAuto:
		return Touch(cx)
	}
	return false
}

// compactForms builds a control in the forms of a small window or not, as
// Adapt.Compact says: with AdaptAuto again as the window crosses
// CompactWidth, what build made mounting untracked.
func compactForms(cx *core.Scope, build func(cx *core.Scope, compact bool) core.Node) core.Node {
	switch AdaptOf(cx).Compact {
	case AdaptOn:
		return build(cx, true)
	case AdaptAuto:
		env := cx.Env()
		narrow := core.NewMemo(cx, func() bool { return env.Window().Width < CompactWidth })
		return core.Dynamic(func(cx *core.Scope) core.Node {
			compact := narrow.Get()
			return core.Func(func(cx *core.Scope) core.Node { return build(cx, compact) })
		})
	}
	return build(cx, false)
}

// presentation is how a menu or a dropdown opens: as a sheet in a small
// window's forms, else as a popup.
func presentation(compact bool) base.Presentation {
	if compact {
		return base.PresentSheet
	}
	return base.PresentPopup
}

// fieldHeight is a single-line field's height: the default button's, so
// the two line up at either size.
func fieldHeight(cx *core.Scope) core.Points { return SizeDefault.heightFor(touchForm(cx)) }
