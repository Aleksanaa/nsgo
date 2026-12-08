//go:build darwin && !ios

package macos

import (
	"log"
	"math"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// Event types and modifier flags, from NSEvent.h.
const (
	evLeftDown, evLeftUp, evRightDown, evRightUp, evMoved, evLeftDragged, evRightDragged = 1, 2, 3, 4, 5, 6, 7
	evKeyDown, evKeyUp                                                                   = 10, 11
	evOtherDown, evOtherUp, evOtherDragged                                               = 25, 26, 27
	flagShift, flagControl, flagOption, flagCommand                                      = 1 << 17, 1 << 18, 1 << 19, 1 << 20
)

func uptime() float64 {
	return objc.Send[float64](objc.ID(apple.Class("NSProcessInfo")).Send(sel("processInfo")), sel("systemUptime"))
}

// keyCodes are the virtual key codes of the US layout's keys by what
// they type unshifted, and of the keys tests and web input name, from
// Carbon's Events.h.
var keyCodes = map[string]uint16{
	"enter": 36, "return": 36, "tab": 48, "space": 49, "backspace": 51, "escape": 53, "delete": 117,
	"left": 123, "right": 124, "down": 125, "up": 126, "home": 115, "end": 119, "pageup": 116, "pagedown": 121,
	"a": 0, "s": 1, "d": 2, "f": 3, "h": 4, "g": 5, "z": 6, "x": 7, "c": 8, "v": 9, "b": 11, "q": 12, "w": 13,
	"e": 14, "r": 15, "y": 16, "t": 17, "1": 18, "2": 19, "3": 20, "4": 21, "6": 22, "5": 23, "9": 25, "7": 26,
	"8": 28, "0": 29, "o": 31, "u": 32, "i": 34, "p": 35, "l": 37, "j": 38, "k": 40, "n": 45, "m": 46,
	"=": 24, "-": 27, "]": 30, "[": 33, "'": 39, ";": 41, "\\": 42, ",": 43, "/": 44, ".": 47, "`": 50, " ": 49,
	"+":  69, // kVK_ANSI_KeypadPlus
	"f1": 122, "f2": 120, "f3": 99, "f4": 118, "f5": 96, "f6": 97,
	"f7": 98, "f8": 100, "f9": 101, "f10": 109, "f11": 103, "f12": 111,
}

// usShifted are the US layout's characters Shift types, by the key's
// unshifted one.
var usShifted = map[rune]string{
	'!': "1", '@': "2", '#': "3", '$': "4", '%': "5", '^': "6", '&': "7", '*': "8", '(': "9", ')': "0",
	'_': "-", '+': "=", '{': "[", '}': "]", '|': "\\", ':': ";", '"': "'", '<': ",", '>': ".", '?': "/", '~': "`",
}

// keyChars are what the named keys type, as AppKit reports them: the keys with no character type NSEvent.h's function key characters.
var keyChars = map[string]string{
	"enter": "\r", "return": "\r", "tab": "\t", "space": " ", "backspace": "\x7f", "escape": "\x1b",
	"delete": "\uf728", "left": "\uf702", "right": "\uf703", "down": "\uf701", "up": "\uf700",
	"home": "\uf729", "end": "\uf72b", "pageup": "\uf72c", "pagedown": "\uf72d",
	"f1": "\uf704", "f2": "\uf705", "f3": "\uf706", "f4": "\uf707", "f5": "\uf708", "f6": "\uf709",
	"f7": "\uf70a", "f8": "\uf70b", "f9": "\uf70c", "f10": "\uf70d", "f11": "\uf70e", "f12": "\uf70f",
}

// noKey is the code of a key no US key types, which pages read as
// "Unidentified".
const noKey = 0xffff

// webKeyName is the keyChars name of a KeyboardEvent.key name.
func webKeyName(key string) string {
	name := strings.ToLower(key)
	switch name {
	case "esc":
		return "escape"
	case "arrowleft", "arrowright", "arrowup", "arrowdown":
		return name[len("arrow"):]
	}
	return name
}

// charKey is the US layout's key for r: what it types, what it types unshifted, its code and whether Shift types it. A line break is Return, and what no US key types no key at all.
func charKey(r rune) (chars, plain string, code uint16, shift bool) {
	chars = string(r)
	if r == '\n' {
		chars = "\r"
	}
	plain, shift = strings.ToLower(chars), r >= 'A' && r <= 'Z'
	if base, ok := usShifted[r]; ok {
		plain, shift = base, true
	}
	code, ok := keyCodes[plain]
	if chars == "\r" {
		code, ok = 36, true
	}
	if !ok {
		code, plain = noKey, chars
	}
	return chars, plain, code, shift
}

// webModifierFlags are NSEvent's flags for m, which CGEventFlags share.
func webModifierFlags(m driver.Modifiers) uint {
	var flags uint
	if m.Shift {
		flags |= flagShift
	}
	if m.Control {
		flags |= flagControl
	}
	if m.Alt {
		flags |= flagOption
	}
	if m.Platform {
		flags |= flagCommand
	}
	return flags
}

// mouseButton is a button's AppKit event types and the WKWebView methods that take them.
type mouseButton struct {
	down, up, dragged       uint
	onDown, onUp, onDragged string
}

func mouseButtonOf(b driver.MouseButton) mouseButton {
	switch b {
	case driver.MouseButtonRight:
		return mouseButton{evRightDown, evRightUp, evRightDragged, "rightMouseDown:", "rightMouseUp:", "rightMouseDragged:"}
	case driver.MouseButtonMiddle:
		return mouseButton{evOtherDown, evOtherUp, evOtherDragged, "otherMouseDown:", "otherMouseUp:", "otherMouseDragged:"}
	}
	return mouseButton{evLeftDown, evLeftUp, evLeftDragged, "mouseDown:", "mouseUp:", "mouseDragged:"}
}

// webScale is how many of web's points a CSS pixel is, at the page's zoom and magnification.
func webScale(web objc.ID) float64 {
	return objc.Send[float64](web, sel("pageZoom")) * objc.Send[float64](web, sel("magnification"))
}

// sendWebInput gives web, a WKWebView, input as the user's own: AppKit
// events handed to it, whose page events are trusted. It takes the
// keyboard focus first, as a click would.
func sendWebInput(web objc.ID, in driver.WebInput) {
	window := web.Send(sel("window"))
	if window == 0 {
		return
	}
	if window.Send(sel("firstResponder")) != web {
		window.Send(sel("makeFirstResponder:"), web)
	}
	number := objc.Send[int](window, sel("windowNumber"))
	scale := webScale(web)
	at := objc.Send[apple.CGPoint](web, sel("convertPoint:toView:"),
		apple.CGPoint{X: float64(in.Point.X) * scale, Y: float64(in.Point.Y) * scale}, objc.ID(0))
	flags := webModifierFlags(in.Modifiers)
	button := mouseButtonOf(in.Button)
	mouse := func(kind uint, method string, clicks int, pressure float32) {
		if in.Button == driver.MouseButtonMiddle {
			webOtherMouse(web, window, at, kind, method, flags, clicks)
			return
		}
		webMouse(web, number, at, kind, method, flags, clicks, pressure)
	}
	switch in.Kind {
	case driver.WebInputClick:
		for n := 1; n <= max(in.Clicks, 1); n++ {
			mouse(button.down, button.onDown, n, 1)
			mouse(button.up, button.onUp, n, 0)
		}
	case driver.WebInputDown:
		mouse(button.down, button.onDown, 1, 1)
	case driver.WebInputUp:
		mouse(button.up, button.onUp, 1, 0)
	case driver.WebInputMove:
		if in.Button == driver.MouseButtonNone {
			webHover(web, number, at, flags)
		} else {
			mouse(button.dragged, button.onDragged, 0, 1)
		}
	case driver.WebInputWheel:
		webWheel(web, window, at, float64(in.Delta.X)*scale, float64(in.Delta.Y)*scale, flags)
	case driver.WebInputText:
		// The US layout's key for each character, so the page's
		// KeyboardEvent.code names the key a user would press.
		for _, r := range in.Text {
			chars, plain, code, shift := charKey(r)
			var flags uint
			if shift {
				flags = flagShift
			}
			webKey(web, number, chars, plain, code, flags)
		}
	case driver.WebInputKey:
		name := webKeyName(in.Key)
		if chars, ok := keyChars[name]; ok {
			webKey(web, number, chars, chars, keyCodes[name], flags)
			return
		}
		r, size := utf8.DecodeRuneInString(in.Key)
		if size == 0 || size != len(in.Key) {
			log.Printf("nsgo: macOS web views have no key %q", in.Key)
			return
		}
		chars, plain, code, shift := charKey(r)
		if shift {
			flags |= flagShift
		}
		if flags&flagControl != 0 && len(plain) == 1 && plain[0] >= 'a' && plain[0] <= 'z' {
			// Control types the letter's control character, as AppKit reports it.
			chars = string(rune(plain[0] - 'a' + 1))
		}
		webKey(web, number, chars, plain, code, flags)
	}
}

// webMouse hands web a mouse event of kind at, a point in its window, through method.
func webMouse(web objc.ID, window int, at apple.CGPoint, kind uint, method string, flags uint, clicks int, pressure float32) {
	ev := objc.ID(apple.Class("NSEvent")).Send(
		sel("mouseEventWithType:location:modifierFlags:timestamp:windowNumber:context:eventNumber:clickCount:pressure:"),
		kind, at, flags, uptime(), window, objc.ID(0), 0, clicks, pressure)
	web.Send(sel(method), ev)
}

// webHover hands a pointer move with no button held to the owners of web's tracking areas, which take a WKWebView's moves, as AppKit does: the web view itself ignores them.
func webHover(web objc.ID, window int, at apple.CGPoint, flags uint) {
	ev := objc.ID(apple.Class("NSEvent")).Send(
		sel("mouseEventWithType:location:modifierFlags:timestamp:windowNumber:context:eventNumber:clickCount:pressure:"),
		uint(evMoved), at, flags, uptime(), window, objc.ID(0), 0, 0, float32(0))
	areas := web.Send(sel("trackingAreas"))
	delivered := false
	for i, n := uint(0), objc.Send[uint](areas, sel("count")); i < n; i++ {
		owner := areas.Send(sel("objectAtIndex:"), i).Send(sel("owner"))
		if owner != 0 && owner != web && objc.Send[bool](owner, sel("respondsToSelector:"), sel("mouseMoved:")) {
			owner.Send(sel("mouseMoved:"), ev)
			delivered = true
		}
	}
	if !delivered {
		web.Send(sel("mouseMoved:"), ev)
	}
}

// eventCG is the CoreGraphics that makes mouse and scroll wheel events, nil where it did not load.
var (
	eventCGOnce sync.Once
	eventCGVal  *struct {
		mouse       func(source uintptr, kind uint32, at apple.CGPoint, button uint32) uintptr
		scroll      func(source uintptr, units, count uint32, w1, w2, w3 int32) uintptr
		setField    func(event uintptr, field uint32, value int64)
		setLocation func(event uintptr, p apple.CGPoint)
		setFlags    func(event uintptr, flags uint64)
	}
)

func eventCG() *struct {
	mouse       func(source uintptr, kind uint32, at apple.CGPoint, button uint32) uintptr
	scroll      func(source uintptr, units, count uint32, w1, w2, w3 int32) uintptr
	setField    func(event uintptr, field uint32, value int64)
	setLocation func(event uintptr, p apple.CGPoint)
	setFlags    func(event uintptr, flags uint64)
} {
	eventCGOnce.Do(func() {
		eventCGVal = func() *struct {
			mouse       func(source uintptr, kind uint32, at apple.CGPoint, button uint32) uintptr
			scroll      func(source uintptr, units, count uint32, w1, w2, w3 int32) uintptr
			setField    func(event uintptr, field uint32, value int64)
			setLocation func(event uintptr, p apple.CGPoint)
			setFlags    func(event uintptr, flags uint64)
		} {
			lib, err := purego.Dlopen("/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics", purego.RTLD_NOW|purego.RTLD_LOCAL)
			if err != nil {
				return nil
			}
			cg := &struct {
				mouse       func(source uintptr, kind uint32, at apple.CGPoint, button uint32) uintptr
				scroll      func(source uintptr, units, count uint32, w1, w2, w3 int32) uintptr
				setField    func(event uintptr, field uint32, value int64)
				setLocation func(event uintptr, p apple.CGPoint)
				setFlags    func(event uintptr, flags uint64)
			}{}
			purego.RegisterLibFunc(&cg.mouse, lib, "CGEventCreateMouseEvent")
			purego.RegisterLibFunc(&cg.scroll, lib, "CGEventCreateScrollWheelEvent2")
			purego.RegisterLibFunc(&cg.setField, lib, "CGEventSetIntegerValueField")
			purego.RegisterLibFunc(&cg.setLocation, lib, "CGEventSetLocation")
			purego.RegisterLibFunc(&cg.setFlags, lib, "CGEventSetFlags")
			return cg
		}()
	})
	return eventCGVal
}

// eventFromCG is ev, a CoreGraphics event, as an NSEvent at at, a point in window. AppKit may give such an event no window, its location in the window then being its location on the screen, so it is put where the window's point is.
func eventFromCG(ev uintptr, window objc.ID, at apple.CGPoint, flags uint) objc.ID {
	cg := eventCG()
	// kCGMouseEventWindowUnderMousePointer(ThatCanHandleThisEvent) from CGEventTypes.h.
	const fieldWindow, fieldWindowHandling = 91, 92
	number := int64(objc.Send[int](window, sel("windowNumber")))
	cg.setField(ev, fieldWindow, number)
	cg.setField(ev, fieldWindowHandling, number)
	cg.setFlags(ev, uint64(flags))
	// CoreGraphics' screen points start at the top left of the main screen, AppKit's at its bottom left.
	main := objc.ID(apple.Class("NSScreen")).Send(sel("screens")).Send(sel("objectAtIndex:"), uint(0))
	height := objc.Send[apple.CGRect](main, sel("frame")).Size.Height
	screen := objc.Send[apple.CGPoint](window, sel("convertPointToScreen:"), at)
	cg.setLocation(ev, apple.CGPoint{X: screen.X, Y: height - screen.Y})
	ns := objc.ID(apple.Class("NSEvent")).Send(sel("eventWithCGEvent:"), ev)
	if ns.Send(sel("window")) == 0 {
		cg.setLocation(ev, apple.CGPoint{X: at.X, Y: height - at.Y})
		ns = objc.ID(apple.Class("NSEvent")).Send(sel("eventWithCGEvent:"), ev)
	}
	return ns
}

// webOtherMouse hands web a middle button event of kind at at, a point in window, through method: only CoreGraphics names the button an NSEvent of another button has.
func webOtherMouse(web, window objc.ID, at apple.CGPoint, kind uint, method string, flags uint, clicks int) {
	cg := eventCG()
	if cg == nil {
		return
	}
	// kCGMouseButtonCenter and kCGMouseEventClickState from CGEventTypes.h.
	const buttonCenter, fieldClickState = 2, 1
	ev := cg.mouse(0, uint32(kind), apple.CGPoint{}, buttonCenter)
	if ev == 0 {
		return
	}
	defer apple.Release(ev)
	cg.setField(ev, fieldClickState, int64(clicks))
	web.Send(sel(method), eventFromCG(ev, window, at, flags))
}

// webWheel hands web a continuous scroll of dx, dy points at at, a point in window, as a trackpad gives it: AppKit makes scroll wheel events only from CoreGraphics'.
func webWheel(web, window objc.ID, at apple.CGPoint, dx, dy float64, flags uint) {
	cg := eventCG()
	if cg == nil {
		return
	}
	// kCGScrollEventUnitPixel, whose positive deltas scroll toward the top and left, and kCGScrollWheelEventIsContinuous from CGEventTypes.h.
	const unitPixel, fieldContinuous = 0, 88
	ev := cg.scroll(0, unitPixel, 2, int32(math.Round(-dy)), int32(math.Round(-dx)), 0)
	if ev == 0 {
		return
	}
	defer apple.Release(ev)
	cg.setField(ev, fieldContinuous, 1)
	web.Send(sel("scrollWheel:"), eventFromCG(ev, window, at, flags))
}

// webKey hands web a key's down and up typing chars, plain without modifiers. A Command key goes down as a key equivalent, as AppKit sends it, so the page sees it before the menu does.
func webKey(web objc.ID, window int, chars, plain string, code uint16, flags uint) {
	for _, kind := range []uint{evKeyDown, evKeyUp} {
		ev := apple.KeyEvent(kind, flags, uptime(), window, chars, plain, false, code)
		switch {
		case kind == evKeyUp:
			web.Send(sel("keyUp:"), ev)
		case flags&flagCommand != 0 && objc.Send[bool](web, sel("performKeyEquivalent:"), ev):
		default:
			web.Send(sel("keyDown:"), ev)
		}
	}
}
