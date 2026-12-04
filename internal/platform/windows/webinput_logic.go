package windows

import (
	"math"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// webCDPKeyEvent is the DevTools Input.dispatchKeyEvent payload sent to WebView2
// so keyboard and text input arrives in the page as trusted events with user
// activation.
type webCDPKeyEvent struct {
	Type                  string `json:"type"`
	Key                   string `json:"key,omitempty"`
	Code                  string `json:"code,omitempty"`
	Text                  string `json:"text,omitempty"`
	UnmodifiedText        string `json:"unmodifiedText,omitempty"`
	WindowsVirtualKeyCode int    `json:"windowsVirtualKeyCode,omitempty"`
	NativeVirtualKeyCode  int    `json:"nativeVirtualKeyCode,omitempty"`
	Modifiers             int    `json:"modifiers,omitempty"`
}

// CDP Input.dispatchKeyEvent and Input.dispatchMouseEvent modifier bits.
const (
	webCDPAlt     = 1
	webCDPControl = 2
	webCDPMeta    = 4
	webCDPShift   = 8
)

// webCDPModifiers are the CDP modifier bits of m.
func webCDPModifiers(m driver.Modifiers) int {
	var bits int
	if m.Alt {
		bits |= webCDPAlt
	}
	if m.Control {
		bits |= webCDPControl
	}
	if m.Platform {
		bits |= webCDPMeta
	}
	if m.Shift {
		bits |= webCDPShift
	}
	return bits
}

// webCDPMouseEvent is the DevTools Input.dispatchMouseEvent payload sent to WebView2 for pointer input holding Alt or the Windows key, which a composition controller's SendMouseInput cannot express.
type webCDPMouseEvent struct {
	Type       string  `json:"type"`
	X          float64 `json:"x"`
	Y          float64 `json:"y"`
	Modifiers  int     `json:"modifiers,omitempty"`
	Button     string  `json:"button,omitempty"`
	Buttons    int     `json:"buttons,omitempty"`
	ClickCount int     `json:"clickCount,omitempty"`
	DeltaX     float64 `json:"deltaX,omitempty"`
	DeltaY     float64 `json:"deltaY,omitempty"`
}

// webCDPButton is a button's CDP name and its bit in the buttons held.
func webCDPButton(b driver.MouseButton) (string, int) {
	switch b {
	case driver.MouseButtonRight:
		return "right", 2
	case driver.MouseButtonMiddle:
		return "middle", 4
	}
	return "left", 1
}

// The mouse event kinds of SendMouseInput.
const (
	mouseMove              = 512
	mouseLeftDown          = 513
	mouseLeftUp            = 514
	mouseLeftDoubleClick   = 515
	mouseRightDown         = 516
	mouseRightUp           = 517
	mouseRightDoubleClick  = 518
	mouseMiddleDown        = 519
	mouseMiddleUp          = 520
	mouseMiddleDoubleClick = 521
	mouseWheel             = 522
	mouseXDown             = 523
	mouseXUp               = 524
	mouseXDoubleClick      = 525
	mouseHorizontalWheel   = 526
	mouseLeave             = 675
)

// buttonEvent returns the mouse event of button (0 left, 1 right, 2
// middle, 3 back, 4 forward) going down, with its click count, or up, and
// its mouse data.
func buttonEvent(button int, down bool, clicks int) (kind, data uintptr) {
	// Windows sends a double click as the second press of a pair.
	double := down && clicks >= 2 && clicks%2 == 0
	kinds := [4][3]uintptr{
		{mouseLeftDown, mouseLeftDoubleClick, mouseLeftUp},
		{mouseRightDown, mouseRightDoubleClick, mouseRightUp},
		{mouseMiddleDown, mouseMiddleDoubleClick, mouseMiddleUp},
		{mouseXDown, mouseXDoubleClick, mouseXUp},
	}[min(button, 3)]
	switch {
	case !down:
		kind = kinds[2]
	case double:
		kind = kinds[1]
	default:
		kind = kinds[0]
	}
	switch button {
	case 3:
		data = 1 // XBUTTON1
	case 4:
		data = 2 // XBUTTON2
	}
	return kind, data
}

// webNativeMouse is one ICoreWebView2CompositionController::SendMouseInput call at the input's point: its event kind, virtual keys and mouse data.
type webNativeMouse struct {
	kind, keys, data uintptr
}

// webNativeMouseEvents translates pointer input into SendMouseInput calls, each at the input's point, after a move there: Windows' own mouse input, as the user's hand gives it. It reports false for input holding Alt or the Windows key, which SendMouseInput's virtual keys cannot carry.
func webNativeMouseEvents(in driver.WebInput) ([]webNativeMouse, bool) {
	if in.Modifiers.Alt || in.Modifiers.Platform {
		return nil, false
	}
	var keys uintptr
	if in.Modifiers.Shift {
		keys |= 0x4 // MK_SHIFT
	}
	if in.Modifiers.Control {
		keys |= 0x8 // MK_CONTROL
	}
	// buttonEvent's index of the button, and its MK_ bit.
	button, bit := 0, uintptr(0x1)
	switch in.Button {
	case driver.MouseButtonRight:
		button, bit = 1, 0x2
	case driver.MouseButtonMiddle:
		button, bit = 2, 0x10
	}
	press := func(down bool, clicks int) webNativeMouse {
		kind, data := buttonEvent(button, down, clicks)
		if down {
			return webNativeMouse{kind, keys | bit, data}
		}
		return webNativeMouse{kind, keys, data}
	}
	out := []webNativeMouse{{mouseMove, keys, 0}}
	switch in.Kind {
	case driver.WebInputClick:
		for n := 1; n <= max(in.Clicks, 1); n++ {
			out = append(out, press(true, n), press(false, n))
		}
	case driver.WebInputDown:
		out = append(out, press(true, 1))
	case driver.WebInputUp:
		// The button is still down as the pointer gets to where it lets go.
		out[0].keys |= bit
		out = append(out, press(false, 1))
	case driver.WebInputMove:
		if in.Button != driver.MouseButtonNone {
			out[0].keys |= bit
		}
	case driver.WebInputWheel:
		// WHEEL_DELTA (120) a notch, which Chromium scrolls by 100 CSS pixels at Windows' default of three lines a notch; a positive vertical delta scrolls up, a horizontal one right.
		if dy := math.Round(float64(in.Delta.Y) * -1.2); dy != 0 {
			out = append(out, webNativeMouse{mouseWheel, keys, uintptr(uint32(int32(dy)))})
		}
		if dx := math.Round(float64(in.Delta.X) * 1.2); dx != 0 {
			out = append(out, webNativeMouse{mouseHorizontalWheel, keys, uintptr(uint32(int32(dx)))})
		}
	default:
		return nil, false
	}
	return out, true
}

// webMouseEventsForInput translates pointer input into the ordered CDP Input.dispatchMouseEvent sequence WebView2 dispatches as trusted input, its points in the viewport's CSS pixels as CDP takes them.
func webMouseEventsForInput(in driver.WebInput) []webCDPMouseEvent {
	at := webCDPMouseEvent{X: float64(in.Point.X), Y: float64(in.Point.Y), Modifiers: webCDPModifiers(in.Modifiers)}
	button, held := webCDPButton(in.Button)
	with := func(kind string, clicks, buttons int) webCDPMouseEvent {
		ev := at
		ev.Type, ev.Button, ev.ClickCount, ev.Buttons = kind, button, clicks, buttons
		return ev
	}
	switch in.Kind {
	case driver.WebInputClick:
		var out []webCDPMouseEvent
		for n := 1; n <= max(in.Clicks, 1); n++ {
			out = append(out, with("mousePressed", n, held), with("mouseReleased", n, 0))
		}
		return out
	case driver.WebInputDown:
		return []webCDPMouseEvent{with("mousePressed", 1, held)}
	case driver.WebInputUp:
		return []webCDPMouseEvent{with("mouseReleased", 1, 0)}
	case driver.WebInputMove:
		if in.Button == driver.MouseButtonNone {
			ev := at
			ev.Type, ev.Button = "mouseMoved", "none"
			return []webCDPMouseEvent{ev}
		}
		return []webCDPMouseEvent{with("mouseMoved", 0, held)}
	case driver.WebInputWheel:
		ev := at
		ev.Type, ev.DeltaX, ev.DeltaY = "mouseWheel", float64(in.Delta.X), float64(in.Delta.Y)
		return []webCDPMouseEvent{ev}
	}
	return nil
}

type webKeySpec struct {
	key        string
	code       string
	text       string
	unmodified string
	vk         int
	modifiers  int
}

var webNamedKeys = map[string]webKeySpec{
	"enter":      {key: "Enter", code: "Enter", text: "\r", unmodified: "\r", vk: 0x0D},
	"return":     {key: "Enter", code: "Enter", text: "\r", unmodified: "\r", vk: 0x0D},
	"tab":        {key: "Tab", code: "Tab", vk: 0x09},
	"escape":     {key: "Escape", code: "Escape", vk: 0x1B},
	"esc":        {key: "Escape", code: "Escape", vk: 0x1B},
	"backspace":  {key: "Backspace", code: "Backspace", vk: 0x08},
	"delete":     {key: "Delete", code: "Delete", vk: 0x2E},
	"space":      {key: " ", code: "Space", text: " ", unmodified: " ", vk: 0x20},
	" ":          {key: " ", code: "Space", text: " ", unmodified: " ", vk: 0x20},
	"left":       {key: "ArrowLeft", code: "ArrowLeft", vk: 0x25},
	"arrowleft":  {key: "ArrowLeft", code: "ArrowLeft", vk: 0x25},
	"up":         {key: "ArrowUp", code: "ArrowUp", vk: 0x26},
	"arrowup":    {key: "ArrowUp", code: "ArrowUp", vk: 0x26},
	"right":      {key: "ArrowRight", code: "ArrowRight", vk: 0x27},
	"arrowright": {key: "ArrowRight", code: "ArrowRight", vk: 0x27},
	"down":       {key: "ArrowDown", code: "ArrowDown", vk: 0x28},
	"arrowdown":  {key: "ArrowDown", code: "ArrowDown", vk: 0x28},
	"home":       {key: "Home", code: "Home", vk: 0x24},
	"end":        {key: "End", code: "End", vk: 0x23},
	"pageup":     {key: "PageUp", code: "PageUp", vk: 0x21},
	"pagedown":   {key: "PageDown", code: "PageDown", vk: 0x22},
}

var webUSPunctuation = map[rune]webKeySpec{
	'`':  {key: "`", code: "Backquote", text: "`", unmodified: "`", vk: 0xC0},
	'~':  {key: "~", code: "Backquote", text: "~", unmodified: "`", vk: 0xC0, modifiers: webCDPShift},
	'-':  {key: "-", code: "Minus", text: "-", unmodified: "-", vk: 0xBD},
	'_':  {key: "_", code: "Minus", text: "_", unmodified: "-", vk: 0xBD, modifiers: webCDPShift},
	'=':  {key: "=", code: "Equal", text: "=", unmodified: "=", vk: 0xBB},
	'+':  {key: "+", code: "Equal", text: "+", unmodified: "=", vk: 0xBB, modifiers: webCDPShift},
	'[':  {key: "[", code: "BracketLeft", text: "[", unmodified: "[", vk: 0xDB},
	'{':  {key: "{", code: "BracketLeft", text: "{", unmodified: "[", vk: 0xDB, modifiers: webCDPShift},
	']':  {key: "]", code: "BracketRight", text: "]", unmodified: "]", vk: 0xDD},
	'}':  {key: "}", code: "BracketRight", text: "}", unmodified: "]", vk: 0xDD, modifiers: webCDPShift},
	'\\': {key: "\\", code: "Backslash", text: "\\", unmodified: "\\", vk: 0xDC},
	'|':  {key: "|", code: "Backslash", text: "|", unmodified: "\\", vk: 0xDC, modifiers: webCDPShift},
	';':  {key: ";", code: "Semicolon", text: ";", unmodified: ";", vk: 0xBA},
	':':  {key: ":", code: "Semicolon", text: ":", unmodified: ";", vk: 0xBA, modifiers: webCDPShift},
	'\'': {key: "'", code: "Quote", text: "'", unmodified: "'", vk: 0xDE},
	'"':  {key: "\"", code: "Quote", text: "\"", unmodified: "'", vk: 0xDE, modifiers: webCDPShift},
	',':  {key: ",", code: "Comma", text: ",", unmodified: ",", vk: 0xBC},
	'<':  {key: "<", code: "Comma", text: "<", unmodified: ",", vk: 0xBC, modifiers: webCDPShift},
	'.':  {key: ".", code: "Period", text: ".", unmodified: ".", vk: 0xBE},
	'>':  {key: ">", code: "Period", text: ">", unmodified: ".", vk: 0xBE, modifiers: webCDPShift},
	'/':  {key: "/", code: "Slash", text: "/", unmodified: "/", vk: 0xBF},
	'?':  {key: "?", code: "Slash", text: "?", unmodified: "/", vk: 0xBF, modifiers: webCDPShift},
	'!':  {key: "!", code: "Digit1", text: "!", unmodified: "1", vk: '1', modifiers: webCDPShift},
	'@':  {key: "@", code: "Digit2", text: "@", unmodified: "2", vk: '2', modifiers: webCDPShift},
	'#':  {key: "#", code: "Digit3", text: "#", unmodified: "3", vk: '3', modifiers: webCDPShift},
	'$':  {key: "$", code: "Digit4", text: "$", unmodified: "4", vk: '4', modifiers: webCDPShift},
	'%':  {key: "%", code: "Digit5", text: "%", unmodified: "5", vk: '5', modifiers: webCDPShift},
	'^':  {key: "^", code: "Digit6", text: "^", unmodified: "6", vk: '6', modifiers: webCDPShift},
	'&':  {key: "&", code: "Digit7", text: "&", unmodified: "7", vk: '7', modifiers: webCDPShift},
	'*':  {key: "*", code: "Digit8", text: "*", unmodified: "8", vk: '8', modifiers: webCDPShift},
	'(':  {key: "(", code: "Digit9", text: "(", unmodified: "9", vk: '9', modifiers: webCDPShift},
	')':  {key: ")", code: "Digit0", text: ")", unmodified: "0", vk: '0', modifiers: webCDPShift},
}

// webClickPoint converts a CSS-pixel viewport point into WebView2 physical
// pixels relative to the composition controller's top left.
func webClickPoint(pt driver.Point, rasterScale, zoomFactor float64) (int32, int32) {
	if rasterScale <= 0 || math.IsNaN(rasterScale) || math.IsInf(rasterScale, 0) {
		rasterScale = 1
	}
	if zoomFactor <= 0 || math.IsNaN(zoomFactor) || math.IsInf(zoomFactor, 0) {
		zoomFactor = 1
	}
	scale := rasterScale * zoomFactor
	return int32(math.Round(float64(pt.X) * scale)), int32(math.Round(float64(pt.Y) * scale))
}

// webKeyLookup resolves a KeyboardEvent.key name for WebInputKey.
func webKeyLookup(name string) (webKeySpec, bool) {
	if name == "" {
		return webKeySpec{}, false
	}
	lower := strings.ToLower(name)
	if spec, ok := webNamedKeys[lower]; ok {
		return spec, true
	}
	if strings.HasPrefix(lower, "f") {
		if n, err := strconv.Atoi(lower[1:]); err == nil && n >= 1 && n <= 12 {
			f := "F" + strconv.Itoa(n)
			return webKeySpec{key: f, code: f, vk: 0x6F + n}, true
		}
	}
	if utf8.RuneCountInString(name) == 1 {
		r, _ := utf8.DecodeRuneInString(name)
		return webRuneSpec(r), true
	}
	return webKeySpec{}, false
}

// webRuneSpec resolves one typed character to its US-layout key event metadata,
// falling back to a text-only event for characters not on the US layout.
func webRuneSpec(r rune) webKeySpec {
	switch {
	case r == '\n' || r == '\r':
		return webNamedKeys["enter"]
	case r == '\t':
		return webKeySpec{key: "Tab", code: "Tab", text: "\t", unmodified: "\t", vk: 0x09}
	case r == ' ':
		return webNamedKeys["space"]
	case r >= 'a' && r <= 'z':
		s := string(r)
		return webKeySpec{key: s, code: "Key" + strings.ToUpper(s), text: s, unmodified: s, vk: int('A' + (r - 'a'))}
	case r >= 'A' && r <= 'Z':
		s := string(r)
		return webKeySpec{key: s, code: "Key" + s, text: s, unmodified: strings.ToLower(s), vk: int(r), modifiers: webCDPShift}
	case r >= '0' && r <= '9':
		s := string(r)
		return webKeySpec{key: s, code: "Digit" + s, text: s, unmodified: s, vk: int(r)}
	}
	if spec, ok := webUSPunctuation[r]; ok {
		return spec
	}
	s := string(r)
	return webKeySpec{key: s, text: s, unmodified: s}
}

func webKeyEventPair(spec webKeySpec) (down, up webCDPKeyEvent) {
	downType := "rawKeyDown"
	if spec.text != "" {
		downType = "keyDown"
	}
	down = webCDPKeyEvent{
		Type:                  downType,
		Key:                   spec.key,
		Code:                  spec.code,
		Text:                  spec.text,
		UnmodifiedText:        spec.unmodified,
		WindowsVirtualKeyCode: spec.vk,
		NativeVirtualKeyCode:  spec.vk,
		Modifiers:             spec.modifiers,
	}
	up = webCDPKeyEvent{
		Type:                  "keyUp",
		Key:                   spec.key,
		Code:                  spec.code,
		WindowsVirtualKeyCode: spec.vk,
		NativeVirtualKeyCode:  spec.vk,
		Modifiers:             spec.modifiers,
	}
	return down, up
}

// webKeyEventsForInput translates a text or key WebInput into the ordered
// CDP Input.dispatchKeyEvent sequence WebView2 dispatches as trusted input.
func webKeyEventsForInput(in driver.WebInput) []webCDPKeyEvent {
	switch in.Kind {
	case driver.WebInputText:
		if in.Text == "" {
			return nil
		}
		var out []webCDPKeyEvent
		prevCR := false
		for _, r := range in.Text {
			if r == '\n' && prevCR {
				prevCR = false
				continue
			}
			prevCR = r == '\r'
			down, up := webKeyEventPair(webRuneSpec(r))
			out = append(out, down, up)
		}
		return out
	case driver.WebInputKey:
		spec, ok := webKeyLookup(in.Key)
		if !ok {
			return nil
		}
		mods := webCDPModifiers(in.Modifiers)
		if mods&webCDPShift != 0 && len(spec.key) == 1 && spec.key[0] >= 'a' && spec.key[0] <= 'z' {
			spec.key, spec.text = strings.ToUpper(spec.key), strings.ToUpper(spec.text)
		}
		spec.modifiers |= mods
		if mods&^webCDPShift != 0 {
			// A key with Control, Alt or the Windows key held runs a shortcut rather than typing, as Chromium's own keys do.
			spec.text, spec.unmodified = "", ""
		}
		down, up := webKeyEventPair(spec)
		return []webCDPKeyEvent{down, up}
	}
	return nil
}
