//go:build darwin && !ios

package macos

import (
	"errors"
	"runtime"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// KeyboardIMKControllerClass is the InputMethodServerControllerClass declared in
// macOS Input Method Info.plist files and registered by RunKeyboard.
const KeyboardIMKControllerClass = "NSGoIMKController"

type keyboardSessionFactory func(driver.KeyboardProxy) (engine.App, engine.HostOptions, driver.KeyboardSessionHandler)

type macKeyboardController struct {
	self    objc.ID
	client  objc.ID
	proxy   *macKeyboardProxy
	handler driver.KeyboardSessionHandler
	panel   *macKeyboardPanel
	active  bool
}

var (
	macKeyboardMu          sync.Mutex
	macKeyboardFactory     keyboardSessionFactory
	macKeyboardOpts        driver.KeyboardRuntimeOptions
	macKeyboardRegOnce     sync.Once
	macKeyboardControllers = map[objc.ID]*macKeyboardController{}
	classKeyboardPanel     objc.Class
	macKeyboardServer      objc.ID
)

// RunKeyboard loads InputMethodKit, registers NSGoIMKController, starts an
// IMKServer using Info.plist's InputMethodConnectionName (or opts.ID +
// "_Connection"), and runs the AppKit main loop.
func RunKeyboard(makeSession keyboardSessionFactory, opts driver.KeyboardRuntimeOptions) error {
	if makeSession == nil {
		return errors.New("nsgo: nil keyboard factory")
	}
	runtime.LockOSThread()
	loadAppKit()
	apple.RegisterFonts(opts.Fonts)
	if _, err := purego.Dlopen("/System/Library/Frameworks/InputMethodKit.framework/InputMethodKit", purego.RTLD_NOW|purego.RTLD_GLOBAL); err != nil {
		return err
	}
	imkServerClass := apple.Class("IMKServer")
	imkControllerClass := apple.Class("IMKInputController")
	if imkServerClass == 0 || imkControllerClass == 0 {
		return errors.New("nsgo: InputMethodKit classes unavailable")
	}

	macKeyboardMu.Lock()
	macKeyboardFactory = makeSession
	macKeyboardOpts = opts
	macKeyboardMu.Unlock()

	registerMacKeyboardClasses(imkControllerClass)

	bundle := objc.ID(apple.Class("NSBundle")).Send(sel("mainBundle"))
	connName := ""
	bundleID := ""
	if bundle != 0 {
		if info := bundle.Send(sel("infoDictionary")); info != 0 {
			connName = apple.GoString(info.Send(sel("objectForKey:"), apple.NSString("InputMethodConnectionName")))
		}
		bundleID = apple.GoString(bundle.Send(sel("bundleIdentifier")))
	}
	if bundleID == "" {
		bundleID = opts.ID
	}
	if connName == "" {
		if bundleID != "" {
			connName = bundleID + "_Connection"
		} else {
			connName = "NSGoKeyboard_Connection"
		}
	}

	nsApp := objc.ID(apple.Class("NSApplication")).Send(sel("sharedApplication"))
	server := objc.ID(imkServerClass).Send(selAlloc).Send(
		sel("initWithName:bundleIdentifier:"),
		apple.NSString(connName),
		apple.NSString(bundleID),
	)
	if server == 0 {
		return errors.New("nsgo: failed to initialize IMKServer")
	}
	macKeyboardServer = server
	nsApp.Send(sel("run"))
	return nil
}

func registerMacKeyboardClasses(imkControllerClass objc.Class) {
	macKeyboardRegOnce.Do(func() {
		no := func(objc.ID, objc.SEL) bool { return false }
		classKeyboardPanel = register("NsgoKeyboardPanel", apple.Class("NSPanel"), nil, []objc.MethodDef{
			{Cmd: sel("canBecomeKeyWindow"), Fn: no},
			{Cmd: sel("canBecomeMainWindow"), Fn: no},
		})
		register(KeyboardIMKControllerClass, imkControllerClass, nil, []objc.MethodDef{
			{Cmd: sel("initWithServer:delegate:client:"), Fn: macIMKInit},
			{Cmd: sel("activateServer:"), Fn: macIMKActivate},
			{Cmd: sel("deactivateServer:"), Fn: macIMKDeactivate},
			{Cmd: sel("handleEvent:client:"), Fn: macIMKHandleEvent},
			{Cmd: sel("commitComposition:"), Fn: macIMKCommitComposition},
			{Cmd: sel("recognizedEvents:"), Fn: macIMKRecognizedEvents},
			{Cmd: sel("dealloc"), Fn: macIMKDealloc},
		})
	})
}

func macIMKInit(self objc.ID, cmd objc.SEL, server, delegate, client objc.ID) objc.ID {
	self = apple.SendSuper[objc.ID](self, cmd, server, delegate, client)
	if self == 0 {
		return 0
	}
	macKeyboardMu.Lock()
	factory := macKeyboardFactory
	opts := macKeyboardOpts
	macKeyboardMu.Unlock()
	if factory == nil {
		return self
	}

	ctrl := &macKeyboardController{self: self, client: client}
	proxy := &macKeyboardProxy{ctrl: ctrl, panelSize: opts.DefaultPanelSize}
	ctrl.proxy = proxy

	app, hostOpts, handler := factory(proxy)
	ctrl.handler = handler
	if app != nil {
		ctrl.panel = newMacKeyboardPanel(app, hostOpts, opts)
	}
	macKeyboardControllers[self] = ctrl
	return self
}

func macIMKActivate(self objc.ID, _ objc.SEL, sender objc.ID) {
	ctrl := macKeyboardControllers[self]
	if ctrl == nil {
		return
	}
	if sender != 0 {
		ctrl.client = sender
	}
	ctrl.active = true
	if rect := ctrl.queryCursorRect(); rect != (driver.Bounds{}) {
		ctrl.proxy.setCursorRect(rect)
	}
	if ctrl.handler.OnActivate != nil {
		ctrl.handler.OnActivate()
	}
}

func macIMKDeactivate(self objc.ID, _ objc.SEL, sender objc.ID) {
	ctrl := macKeyboardControllers[self]
	if ctrl == nil {
		return
	}
	if sender != 0 {
		ctrl.client = sender
	}
	ctrl.active = false
	if ctrl.panel != nil {
		ctrl.panel.hide()
	}
	if ctrl.handler.OnDeactivate != nil {
		ctrl.handler.OnDeactivate()
	}
}

func macIMKRecognizedEvents(objc.ID, objc.SEL, objc.ID) uint {
	const (
		nsKeyDownMask      = 1 << 10
		nsKeyUpMask        = 1 << 11
		nsFlagsChangedMask = 1 << 12
	)
	return nsKeyDownMask | nsKeyUpMask | nsFlagsChangedMask
}

func macIMKHandleEvent(self objc.ID, _ objc.SEL, event, sender objc.ID) bool {
	ctrl := macKeyboardControllers[self]
	if ctrl == nil || event == 0 || ctrl.handler.OnKey == nil {
		return false
	}
	if sender != 0 {
		ctrl.client = sender
	}
	if rect := ctrl.queryCursorRect(); rect != (driver.Bounds{}) {
		prev := ctrl.proxy.CursorRect()
		ctrl.proxy.setCursorRect(rect)
		if rect != prev {
			if ctrl.panel != nil && ctrl.panel.visible {
				ctrl.panel.reposition(rect)
			}
			if ctrl.handler.OnCursorRectChange != nil {
				ctrl.handler.OnCursorRectChange(rect)
			}
		}
	}

	const (
		nsEventTypeKeyDown      = 10
		nsEventTypeKeyUp        = 11
		nsEventTypeFlagsChanged = 12
	)
	typ := objc.Send[uint](event, sel("type"))
	if typ != nsEventTypeKeyDown && typ != nsEventTypeKeyUp && typ != nsEventTypeFlagsChanged {
		return false
	}
	code := objc.Send[uint16](event, sel("keyCode"))
	flags := objc.Send[uint](event, sel("modifierFlags"))
	var unshifted, chars string
	var repeat bool
	release := typ == nsEventTypeKeyUp
	if typ == nsEventTypeKeyDown || typ == nsEventTypeKeyUp {
		unshifted = apple.GoString(event.Send(sel("charactersByApplyingModifiers:"), uint(0)))
		chars = apple.GoString(event.Send(sel("characters")))
		repeat = objc.Send[bool](event, sel("isARepeat"))
	} else {
		// FlagsChanged: treat release when the key's modifier bit is cleared.
		mods := macEventModifiers(flags)
		switch macKeyboardKeyNames[code] {
		case "shift":
			release = !mods.Shift
		case "ctrl":
			release = !mods.Control
		case "alt":
			release = !mods.Alt
		case "meta":
			release = !mods.Platform
		}
	}
	ev := buildMacKeyboardKeyEvent(code, unshifted, chars, flags, repeat, release)
	return ctrl.handler.OnKey(ev)
}

func macIMKCommitComposition(self objc.ID, _ objc.SEL, sender objc.ID) {
	ctrl := macKeyboardControllers[self]
	if ctrl == nil {
		return
	}
	if sender != 0 {
		ctrl.client = sender
	}
	if ctrl.handler.OnCommitComposition != nil {
		ctrl.handler.OnCommitComposition()
	}
}

func macIMKDealloc(self objc.ID, cmd objc.SEL) {
	if ctrl := macKeyboardControllers[self]; ctrl != nil {
		delete(macKeyboardControllers, self)
		if ctrl.panel != nil {
			ctrl.panel.close()
			ctrl.panel = nil
		}
	}
	apple.Super(self, cmd)
}

func (c *macKeyboardController) activeClient() objc.ID {
	if c.client != 0 {
		return c.client
	}
	if c.self != 0 && objc.Send[bool](c.self, sel("respondsToSelector:"), sel("client")) {
		return c.self.Send(sel("client"))
	}
	return 0
}

func (c *macKeyboardController) queryCursorRect() driver.Bounds {
	client := c.activeClient()
	if client == 0 || !objc.Send[bool](client, sel("respondsToSelector:"), sel("firstRectForCharacterRange:actualRange:")) {
		return driver.Bounds{}
	}
	loc := uint(0)
	if objc.Send[bool](client, sel("respondsToSelector:"), sel("selectedRange")) {
		sr := objc.Send[apple.NSRange](client, sel("selectedRange"))
		if sr.Location != nsNotFound {
			loc = sr.Location
		}
	}
	var actual apple.NSRange
	rect := objc.Send[apple.CGRect](client, sel("firstRectForCharacterRange:actualRange:"), apple.NSRange{Location: loc, Length: 0}, unsafe.Pointer(&actual))
	if rect.Size.Width == 0 && rect.Size.Height == 0 && rect.Origin.X == 0 && rect.Origin.Y == 0 {
		return driver.Bounds{}
	}
	return appKitToTopLeft(rect.Origin.X, rect.Origin.Y, rect.Size.Width, rect.Size.Height, primaryScreenHeight())
}

func primaryScreenHeight() float64 {
	screens := objc.ID(apple.Class("NSScreen")).Send(sel("screens"))
	if screens != 0 && objc.Send[uint](screens, sel("count")) > 0 {
		first := screens.Send(sel("objectAtIndex:"), uint(0))
		return objc.Send[apple.CGRect](first, sel("frame")).Size.Height
	}
	if main := objc.ID(apple.Class("NSScreen")).Send(sel("mainScreen")); main != 0 {
		return objc.Send[apple.CGRect](main, sel("frame")).Size.Height
	}
	return 900
}

func visibleScreenBoundsForPoint(pt driver.Point) driver.Bounds {
	primaryH := primaryScreenHeight()
	screens := objc.ID(apple.Class("NSScreen")).Send(sel("screens"))
	if screens != 0 {
		n := objc.Send[uint](screens, sel("count"))
		for i := range n {
			scr := screens.Send(sel("objectAtIndex:"), i)
			vf := objc.Send[apple.CGRect](scr, sel("visibleFrame"))
			b := appKitToTopLeft(vf.Origin.X, vf.Origin.Y, vf.Size.Width, vf.Size.Height, primaryH)
			if pt.X >= b.Origin.X && pt.X <= b.Origin.X+b.Size.Width && pt.Y >= b.Origin.Y && pt.Y <= b.Origin.Y+b.Size.Height {
				return b
			}
		}
	}
	if main := objc.ID(apple.Class("NSScreen")).Send(sel("mainScreen")); main != 0 {
		vf := objc.Send[apple.CGRect](main, sel("visibleFrame"))
		return appKitToTopLeft(vf.Origin.X, vf.Origin.Y, vf.Size.Width, vf.Size.Height, primaryH)
	}
	return driver.Bounds{}
}

type macKeyboardPanel struct {
	panel   objc.ID
	view    *View
	size    driver.Size
	visible bool
}

func newMacKeyboardPanel(app engine.App, hostOpts engine.HostOptions, opts driver.KeyboardRuntimeOptions) *macKeyboardPanel {
	size := opts.DefaultPanelSize
	if size.Width <= 0 {
		size.Width = 320
	}
	if size.Height <= 0 {
		size.Height = 48
	}
	const (
		nsWindowStyleMaskBorderless         = 0
		nsWindowStyleMaskNonactivatingPanel = 1 << 7
		nsBackingStoreBuffered              = 2
		nsPopUpMenuWindowLevel              = 101
		nsWindowCollectionCanJoinAllSpaces  = 1 << 0
		nsWindowCollectionFullScreenAux     = 1 << 8
	)
	frame := apple.Rect(0, 0, float64(size.Width), float64(size.Height))
	panel := objc.ID(classKeyboardPanel).Send(selAlloc).Send(
		sel("initWithContentRect:styleMask:backing:defer:"),
		frame,
		uint(nsWindowStyleMaskBorderless|nsWindowStyleMaskNonactivatingPanel),
		uint(nsBackingStoreBuffered),
		false,
	)
	panel.Send(sel("setLevel:"), int(nsPopUpMenuWindowLevel))
	panel.Send(sel("setHidesOnDeactivate:"), false)
	panel.Send(sel("setOpaque:"), false)
	panel.Send(sel("setHasShadow:"), true)
	panel.Send(sel("setBackgroundColor:"), objc.ID(apple.Class("NSColor")).Send(sel("clearColor")))
	panel.Send(sel("setCollectionBehavior:"), uint(nsWindowCollectionCanJoinAllSpaces|nsWindowCollectionFullScreenAux))

	v := NewView(app, Options{
		Title:      opts.Name,
		ID:         opts.ID,
		Width:      size.Width,
		Height:     size.Height,
		Fonts:      opts.Fonts,
		Appearance: opts.Appearance,
		Host:       hostOpts,
	})
	native := objc.ID(v.Handle())
	native.Send(selSetFrame, frame)
	const (
		nsViewWidthSizable  = 2
		nsViewHeightSizable = 16
	)
	native.Send(selSetAutoresizingMask, uint(nsViewWidthSizable|nsViewHeightSizable))
	panel.Send(sel("setContentView:"), native)
	return &macKeyboardPanel{panel: panel, view: v, size: size}
}

func (p *macKeyboardPanel) show(cursor driver.Bounds, size driver.Size) {
	if p == nil || p.panel == 0 {
		return
	}
	if size.Width > 0 {
		p.size.Width = size.Width
	}
	if size.Height > 0 {
		p.size.Height = size.Height
	}
	p.reposition(cursor)
	p.panel.Send(sel("orderFrontRegardless"))
	p.visible = true
}

func (p *macKeyboardPanel) reposition(cursor driver.Bounds) {
	if p == nil || p.panel == 0 {
		return
	}
	screen := visibleScreenBoundsForPoint(cursor.Origin)
	placed := driver.PlaceKeyboardPanel(cursor, screen, p.size, 6)
	x, y, w, h := topLeftToAppKit(placed, primaryScreenHeight())
	p.panel.Send(sel("setFrame:display:"), apple.Rect(x, y, w, h), true)
}

func (p *macKeyboardPanel) hide() {
	if p == nil || p.panel == 0 || !p.visible {
		return
	}
	p.panel.Send(sel("orderOut:"), objc.ID(0))
	p.visible = false
}

func (p *macKeyboardPanel) close() {
	if p == nil {
		return
	}
	p.hide()
	if p.view != nil {
		p.view.Close()
		p.view = nil
	}
	if p.panel != 0 {
		p.panel.Send(sel("close"))
		p.panel.Send(selRelease)
		p.panel = 0
	}
}

type macKeyboardProxy struct {
	ctrl *macKeyboardController

	mu         sync.Mutex
	marked     string
	cursorRect driver.Bounds
	panelSize  driver.Size
}

func (p *macKeyboardProxy) Mode() driver.KeyboardMode { return driver.KeyboardModePanel }

func (p *macKeyboardProxy) setCursorRect(r driver.Bounds) {
	p.mu.Lock()
	p.cursorRect = r
	p.mu.Unlock()
}

func (p *macKeyboardProxy) InsertText(text string) {
	p.mu.Lock()
	p.marked = ""
	p.mu.Unlock()
	apple.OnMain(func() {
		client := p.ctrl.activeClient()
		if client == 0 {
			return
		}
		client.Send(sel("insertText:replacementRange:"), apple.NSString(text), apple.NSRange{Location: nsNotFound, Length: 0})
	})
}

func (p *macKeyboardProxy) DeleteBackward(count int) {
	if count <= 0 {
		return
	}
	apple.OnMain(func() {
		client := p.ctrl.activeClient()
		if client == 0 || !objc.Send[bool](client, sel("respondsToSelector:"), sel("selectedRange")) {
			return
		}
		sr := objc.Send[apple.NSRange](client, sel("selectedRange"))
		if sr.Location == nsNotFound {
			return
		}
		var before string
		if start, want, need := macDeleteBackwardWindow(sr.Location, sr.Length, count); need && objc.Send[bool](client, sel("respondsToSelector:"), sel("attributedSubstringFromRange:")) {
			if attr := client.Send(sel("attributedSubstringFromRange:"), apple.NSRange{Location: start, Length: want}); attr != 0 {
				if nsStr := attr.Send(sel("string")); nsStr != 0 {
					if n := objc.Send[uint](nsStr, sel("length")); n > 0 {
						first := objc.Send[uint16](nsStr, sel("characterAtIndex:"), uint(0))
						if first >= 0xDC00 && first <= 0xDFFF {
							nsStr = nsStr.Send(sel("substringFromIndex:"), uint(1))
						}
					}
					before = apple.GoString(nsStr)
				}
			}
		}
		loc, length, ok := macDeleteBackwardRange(sr.Location, sr.Length, count, before)
		if !ok {
			return
		}
		client.Send(sel("insertText:replacementRange:"), apple.NSString(""), apple.NSRange{Location: loc, Length: length})
	})
}

func (p *macKeyboardProxy) SetMarkedText(text string, selectedLocation, selectedLength int) {
	loc, length := driver.ClampMarkedSelection(text, selectedLocation, selectedLength)
	p.mu.Lock()
	p.marked = text
	p.mu.Unlock()
	apple.OnMain(func() {
		client := p.ctrl.activeClient()
		if client == 0 {
			return
		}
		client.Send(
			sel("setMarkedText:selectionRange:replacementRange:"),
			apple.NSString(text),
			apple.NSRange{Location: uint(loc), Length: uint(length)},
			apple.NSRange{Location: nsNotFound, Length: 0},
		)
	})
}

func (p *macKeyboardProxy) UnmarkText() {
	p.mu.Lock()
	text := p.marked
	p.marked = ""
	p.mu.Unlock()
	apple.OnMain(func() {
		client := p.ctrl.activeClient()
		if client == 0 {
			return
		}
		if text != "" {
			client.Send(sel("insertText:replacementRange:"), apple.NSString(text), apple.NSRange{Location: nsNotFound, Length: 0})
		} else {
			client.Send(sel("setMarkedText:selectionRange:replacementRange:"), apple.NSString(""), apple.NSRange{}, apple.NSRange{Location: nsNotFound, Length: 0})
		}
	})
}

func (p *macKeyboardProxy) AdjustCursor(offset int) {
	apple.OnMain(func() {
		client := p.ctrl.activeClient()
		if client == 0 || !objc.Send[bool](client, sel("respondsToSelector:"), sel("selectedRange")) {
			return
		}
		sr := objc.Send[apple.NSRange](client, sel("selectedRange"))
		if sr.Location == nsNotFound {
			return
		}
		target := max(int(sr.Location)+offset, 0)
		if objc.Send[bool](client, sel("respondsToSelector:"), sel("setSelectedRange:")) {
			client.Send(sel("setSelectedRange:"), apple.NSRange{Location: uint(target), Length: 0})
		}
	})
}

func (p *macKeyboardProxy) DocumentContext() driver.KeyboardDocumentContext {
	var ctx driver.KeyboardDocumentContext
	apple.OnMainSync(func() {
		client := p.ctrl.activeClient()
		if client == 0 ||
			!objc.Send[bool](client, sel("respondsToSelector:"), sel("selectedRange")) ||
			!objc.Send[bool](client, sel("respondsToSelector:"), sel("attributedSubstringFromRange:")) {
			return
		}
		sr := objc.Send[apple.NSRange](client, sel("selectedRange"))
		if sr.Location == nsNotFound {
			return
		}
		const maxContext = uint(64)
		if sr.Location > 0 {
			start := uint(0)
			if sr.Location > maxContext {
				start = sr.Location - maxContext
			}
			if attr := client.Send(sel("attributedSubstringFromRange:"), apple.NSRange{Location: start, Length: sr.Location - start}); attr != 0 {
				ctx.Before = apple.GoString(attr.Send(sel("string")))
			}
		}
		if sr.Length > 0 {
			if attr := client.Send(sel("attributedSubstringFromRange:"), sr); attr != 0 {
				ctx.Selected = apple.GoString(attr.Send(sel("string")))
			}
		}
		if attr := client.Send(sel("attributedSubstringFromRange:"), apple.NSRange{Location: sr.Location + sr.Length, Length: maxContext}); attr != 0 {
			ctx.After = apple.GoString(attr.Send(sel("string")))
		}
		ctx.HasText = ctx.Before != "" || ctx.Selected != "" || ctx.After != "" || sr.Location > 0
	})
	return ctx
}

func (p *macKeyboardProxy) Traits() driver.KeyboardTraits {
	var dark bool
	apple.OnMainSync(func() {
		nsApp := objc.ID(apple.Class("NSApplication")).Send(sel("sharedApplication"))
		if nsApp != 0 {
			app := nsApp.Send(sel("effectiveAppearance"))
			if app != 0 {
				name := apple.GoString(app.Send(sel("name")))
				dark = name == "NSAppearanceNameDarkAqua" || name == "NSAppearanceNameVibrantDark"
			}
		}
	})
	return driver.KeyboardTraits{
		DarkAppearance: dark,
		HasFullAccess:  true,
	}
}

func (p *macKeyboardProxy) CursorRect() driver.Bounds {
	p.mu.Lock()
	r := p.cursorRect
	p.mu.Unlock()
	return r
}

func (p *macKeyboardProxy) SetHeight(driver.Points) {}

func (p *macKeyboardProxy) ShowPanel(size driver.Size) {
	p.mu.Lock()
	if size.Width > 0 {
		p.panelSize.Width = size.Width
	}
	if size.Height > 0 {
		p.panelSize.Height = size.Height
	}
	sz := p.panelSize
	cursor := p.cursorRect
	p.mu.Unlock()
	apple.OnMain(func() {
		if c := p.ctrl.queryCursorRect(); c != (driver.Bounds{}) {
			p.setCursorRect(c)
			cursor = c
		}
		if p.ctrl.panel != nil {
			p.ctrl.panel.show(cursor, sz)
		}
	})
}

func (p *macKeyboardProxy) HidePanel() {
	apple.OnMain(func() {
		if p.ctrl.panel != nil {
			p.ctrl.panel.hide()
		}
	})
}

func (p *macKeyboardProxy) AdvanceToNextInputMode() {}

func (p *macKeyboardProxy) Dismiss() { p.HidePanel() }
