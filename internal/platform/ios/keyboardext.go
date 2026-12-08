//go:build ios

package ios

import (
	"errors"
	"sync"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// KeyboardExtensionPrincipalClass is the NSExtensionPrincipalClass declared in
// Keyboard.appex's Info.plist and registered at run time by StartKeyboardExtension.
const KeyboardExtensionPrincipalClass = "NSGoKeyboardController"

type keyboardSessionFactory func(driver.KeyboardProxy) (engine.App, engine.HostOptions, driver.KeyboardSessionHandler)

type keyboardControllerState struct {
	self             objc.ID
	surface          *surface
	handler          driver.KeyboardSessionHandler
	proxy            *iosKeyboardProxy
	heightConstraint objc.ID
	active           bool
}

var (
	keyboardStartOnce sync.Once
	keyboardReady     = make(chan struct{})
	keyboardMu        sync.Mutex
	keyboardFactory   keyboardSessionFactory
	keyboardOpts      driver.KeyboardRuntimeOptions
	keyboardStarted   bool
	keyboardRegOnce   sync.Once
	keyboardStates    = map[objc.ID]*keyboardControllerState{}
)

// StartKeyboardExtension runs mainFn on a goroutine until it calls keyboard.Run,
// then registers NSGoKeyboardController (UIInputViewController) before
// NSExtensionMain instantiates it.
func StartKeyboardExtension(mainFn func()) {
	keyboardStartOnce.Do(func() {
		keyboardMu.Lock()
		keyboardStarted = true
		keyboardMu.Unlock()
		go mainFn()
		select {
		case <-keyboardReady:
		case <-time.After(10 * time.Second):
			panic("nsgo: keyboard extension main has not called keyboard.Run")
		}
		registerKeyboardController()
	})
}

// RunKeyboard stores the keyboard factory and options and registers
// NSGoKeyboardController. Inside a Keyboard.appex extension started via
// StartKeyboardExtension, RunKeyboard signals readiness and blocks while
// NSExtensionMain runs UIKit on the main thread.
func RunKeyboard(makeSession keyboardSessionFactory, opts driver.KeyboardRuntimeOptions) error {
	if makeSession == nil {
		return errors.New("nsgo: nil keyboard factory")
	}
	keyboardMu.Lock()
	keyboardFactory = makeSession
	keyboardOpts = opts
	inExtension := keyboardStarted
	keyboardMu.Unlock()

	if inExtension {
		select {
		case <-keyboardReady:
		default:
			close(keyboardReady)
		}
		select {}
	}
	registerKeyboardController()
	return nil
}

func registerKeyboardController() {
	keyboardRegOnce.Do(func() {
		loadUIKit()
		keyboardMu.Lock()
		fonts := append([]string(nil), keyboardOpts.Fonts...)
		keyboardMu.Unlock()
		apple.RegisterFonts(fonts)

		parent := apple.Class("UIInputViewController")
		if parent == 0 {
			parent = apple.Class("UIViewController")
		}
		register(KeyboardExtensionPrincipalClass, parent, nil, []objc.MethodDef{
			{Cmd: sel("viewDidLoad"), Fn: keyboardViewDidLoad},
			{Cmd: sel("viewWillAppear:"), Fn: keyboardViewWillAppear},
			{Cmd: sel("viewDidLayoutSubviews"), Fn: keyboardViewDidLayoutSubviews},
			{Cmd: sel("viewWillDisappear:"), Fn: keyboardViewWillDisappear},
			{Cmd: sel("textWillChange:"), Fn: keyboardContextChanged},
			{Cmd: sel("textDidChange:"), Fn: keyboardContextChanged},
			{Cmd: sel("selectionWillChange:"), Fn: keyboardContextChanged},
			{Cmd: sel("selectionDidChange:"), Fn: keyboardContextChanged},
			{Cmd: sel("dealloc"), Fn: keyboardDealloc},
		})
	})
}

func keyboardViewDidLoad(self objc.ID, cmd objc.SEL) {
	apple.Super(self, cmd)
	keyboardMu.Lock()
	factory := keyboardFactory
	opts := keyboardOpts
	keyboardMu.Unlock()
	if factory == nil {
		return
	}

	st := &keyboardControllerState{self: self}
	proxy := &iosKeyboardProxy{controller: self, state: st}
	st.proxy = proxy
	keyboardStates[self] = st

	app, hostOpts, handler := factory(proxy)
	st.handler = handler

	root := self.Send(sel("view"))
	if root != 0 && opts.DefaultHeight > 0 {
		anchor := root.Send(sel("heightAnchor"))
		if anchor != 0 {
			c := anchor.Send(sel("constraintEqualToConstant:"), float64(opts.DefaultHeight))
			if c != 0 {
				// Priority 999 prevents AutoLayout conflicts with UIKit's temporary zero-height pass.
				c.Send(sel("setPriority:"), float32(999))
				c.Send(sel("setActive:"), true)
				c.Send(sel("retain"))
				st.heightConstraint = c
			}
		}
	}

	if app != nil && root != 0 {
		bounds := objc.Send[apple.CGRect](root, sel("bounds"))
		if bounds.Size.Height <= 0 {
			bounds.Size.Height = float64(opts.DefaultHeight)
		}
		if bounds.Size.Width <= 0 {
			bounds.Size.Width = 375
		}
		s := newSurface(app, Options{ID: opts.ID, Appearance: opts.Appearance, Fonts: opts.Fonts})
		s.embedded = true
		s.host = hostOpts
		s.native = objc.ID(classSurface).Send(selAlloc).Send(selInitWithFrame, bounds)
		const (
			uiViewAutoresizingFlexibleWidth  = 1 << 1
			uiViewAutoresizingFlexibleHeight = 1 << 4
		)
		s.native.Send(sel("setAutoresizingMask:"), uint(uiViewAutoresizingFlexibleWidth|uiViewAutoresizingFlexibleHeight))
		views[s.native] = &view{surface: s}
		root.Send(sel("addSubview:"), s.native)
		st.surface = s
		if s.uiWindow() != 0 {
			s.watch()
			s.env = s.environmentLazy()
			s.startEngine(nil)
		}
	}
}

func keyboardViewWillAppear(self objc.ID, cmd objc.SEL, animated bool) {
	apple.Super(self, cmd, animated)
	st := keyboardStates[self]
	if st == nil {
		return
	}
	ensureKeyboardSurfaceStarted(st)
	if !st.active {
		st.active = true
		if st.handler.OnActivate != nil {
			st.handler.OnActivate()
		}
	}
	if st.handler.OnContextChange != nil {
		st.handler.OnContextChange()
	}
}

func keyboardViewDidLayoutSubviews(self objc.ID, cmd objc.SEL) {
	apple.Super(self, cmd)
	st := keyboardStates[self]
	if st == nil {
		return
	}
	ensureKeyboardSurfaceStarted(st)
}

func ensureKeyboardSurfaceStarted(st *keyboardControllerState) {
	s := st.surface
	if s == nil || s.closed || s.uiWindow() == 0 {
		return
	}
	if s.engine == nil {
		s.watch()
		s.env = s.environmentLazy()
		s.startEngine(nil)
		return
	}
	s.refresh()
	if s.frameWanted.Load() || len(s.motions) > 0 {
		s.startTicking()
	}
}

func keyboardViewWillDisappear(self objc.ID, cmd objc.SEL, animated bool) {
	apple.Super(self, cmd, animated)
	st := keyboardStates[self]
	if st == nil {
		return
	}
	if st.surface != nil {
		st.surface.dropLink()
	}
	if st.active {
		st.active = false
		if st.handler.OnDeactivate != nil {
			st.handler.OnDeactivate()
		}
	}
}

func keyboardContextChanged(self objc.ID, cmd objc.SEL, textInput objc.ID) {
	apple.Super(self, cmd, textInput)
	st := keyboardStates[self]
	if st != nil && st.handler.OnContextChange != nil {
		st.handler.OnContextChange()
	}
}

func keyboardDealloc(self objc.ID, cmd objc.SEL) {
	if st := keyboardStates[self]; st != nil {
		delete(keyboardStates, self)
		if st.active {
			st.active = false
			if st.handler.OnDeactivate != nil {
				st.handler.OnDeactivate()
			}
		}
		if st.surface != nil {
			native := st.surface.native
			st.surface.close()
			delete(views, native)
			st.surface = nil
		}
		if st.heightConstraint != 0 {
			st.heightConstraint.Send(selRelease)
			st.heightConstraint = 0
		}
	}
	apple.Super(self, cmd)
}

type iosKeyboardProxy struct {
	controller objc.ID
	state      *keyboardControllerState
}

func (p *iosKeyboardProxy) docProxy() objc.ID {
	if p.controller == 0 {
		return 0
	}
	return p.controller.Send(sel("textDocumentProxy"))
}

func (p *iosKeyboardProxy) Mode() driver.KeyboardMode { return driver.KeyboardModeEmbedded }

func (p *iosKeyboardProxy) InsertText(text string) {
	apple.OnMain(func() {
		if dp := p.docProxy(); dp != 0 {
			dp.Send(sel("insertText:"), apple.NSString(text))
		}
	})
}

func (p *iosKeyboardProxy) DeleteBackward(count int) {
	apple.OnMain(func() {
		dp := p.docProxy()
		if dp == 0 {
			return
		}
		for range count {
			dp.Send(sel("deleteBackward"))
		}
	})
}

func (p *iosKeyboardProxy) SetMarkedText(text string, selectedLocation, selectedLength int) {
	loc, length := driver.ClampMarkedSelection(text, selectedLocation, selectedLength)
	apple.OnMain(func() {
		dp := p.docProxy()
		if dp == 0 || !objc.Send[bool](dp, sel("respondsToSelector:"), sel("setMarkedText:selectedRange:")) {
			return
		}
		dp.Send(sel("setMarkedText:selectedRange:"), apple.NSString(text), apple.NSRange{Location: uint(loc), Length: uint(length)})
	})
}

func (p *iosKeyboardProxy) UnmarkText() {
	apple.OnMain(func() {
		dp := p.docProxy()
		if dp == 0 || !objc.Send[bool](dp, sel("respondsToSelector:"), sel("unmarkText")) {
			return
		}
		dp.Send(sel("unmarkText"))
	})
}

func (p *iosKeyboardProxy) AdjustCursor(offset int) {
	apple.OnMain(func() {
		if dp := p.docProxy(); dp != 0 {
			dp.Send(sel("adjustTextPositionByCharacterOffset:"), offset)
		}
	})
}

func (p *iosKeyboardProxy) DocumentContext() driver.KeyboardDocumentContext {
	var ctx driver.KeyboardDocumentContext
	apple.OnMainSync(func() {
		dp := p.docProxy()
		if dp == 0 {
			return
		}
		ctx.Before = apple.GoString(dp.Send(sel("documentContextBeforeInput")))
		ctx.After = apple.GoString(dp.Send(sel("documentContextAfterInput")))
		if objc.Send[bool](dp, sel("respondsToSelector:"), sel("selectedText")) {
			ctx.Selected = apple.GoString(dp.Send(sel("selectedText")))
		}
		ctx.HasText = objc.Send[bool](dp, sel("hasText"))
	})
	return ctx
}

func (p *iosKeyboardProxy) Traits() driver.KeyboardTraits {
	var tr driver.KeyboardTraits
	apple.OnMainSync(func() {
		if p.controller == 0 {
			return
		}
		dp := p.docProxy()
		var kbType, retType, autocap, appear int
		var secure bool
		if dp != 0 {
			if objc.Send[bool](dp, sel("respondsToSelector:"), sel("keyboardType")) {
				kbType = objc.Send[int](dp, sel("keyboardType"))
			}
			if objc.Send[bool](dp, sel("respondsToSelector:"), sel("returnKeyType")) {
				retType = objc.Send[int](dp, sel("returnKeyType"))
			}
			if objc.Send[bool](dp, sel("respondsToSelector:"), sel("autocapitalizationType")) {
				autocap = objc.Send[int](dp, sel("autocapitalizationType"))
			}
			if objc.Send[bool](dp, sel("respondsToSelector:"), sel("keyboardAppearance")) {
				appear = objc.Send[int](dp, sel("keyboardAppearance"))
			}
			if objc.Send[bool](dp, sel("respondsToSelector:"), sel("isSecureTextEntry")) {
				secure = objc.Send[bool](dp, sel("isSecureTextEntry"))
			}
		}
		fullAccess := objc.Send[bool](p.controller, sel("hasFullAccess"))
		needsSwitch := objc.Send[bool](p.controller, sel("needsInputModeSwitchKey"))
		tr = mapKeyboardTraits(kbType, retType, autocap, appear, secure, fullAccess, needsSwitch)
	})
	return tr
}

func (p *iosKeyboardProxy) CursorRect() driver.Bounds { return driver.Bounds{} }

func (p *iosKeyboardProxy) SetHeight(height driver.Points) {
	apple.OnMain(func() {
		if p.state != nil && p.state.heightConstraint != 0 {
			p.state.heightConstraint.Send(sel("setConstant:"), float64(height))
		}
	})
}

func (p *iosKeyboardProxy) ShowPanel(driver.Size) {}
func (p *iosKeyboardProxy) HidePanel()            {}

func (p *iosKeyboardProxy) AdvanceToNextInputMode() {
	apple.OnMain(func() {
		if p.controller != 0 {
			p.controller.Send(sel("advanceToNextInputMode"))
		}
	})
}

func (p *iosKeyboardProxy) Dismiss() {
	apple.OnMain(func() {
		if p.controller != 0 {
			p.controller.Send(sel("dismissKeyboard"))
		}
	})
}
