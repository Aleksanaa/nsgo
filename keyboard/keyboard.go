// Package keyboard defines the cross-platform types, session proxy and options
// for building system-level keyboard extensions and input methods (IMEs) with
// NSGo. Start a keyboard extension from main with nsgo.RunKeyboard, and test
// it headlessly with nsgotest.StartKeyboard.
//
// Supported targets:
//   - iOS / iPadOS: Custom Keyboard Extension (com.apple.keyboard-service,
//     UIInputViewController) packaged in PlugIns/Keyboard.appex.
//   - macOS: InputMethodKit server (IMKServer / IMKInputController) with an
//     NSGo floating non-activating candidate or keyboard panel.
//   - Linux: IBus input method engine over D-Bus with an NSGo GTK 4 floating
//     candidate or keyboard panel.
//
// Other targets (Windows, Android, HarmonyOS, Web, tvOS, watchOS and terminal
// builds) return ErrUnsupported from nsgo.RunKeyboard.
//
// Experimental: this package's API may change without a deprecation window
// while cross-platform keyboard extension support settles (see api-stability.yaml).
package keyboard

import (
	"sync"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// ErrUnsupported is returned by nsgo.RunKeyboard on targets that do not
// support system keyboard extensions.
var ErrUnsupported = driver.ErrKeyboardUnsupported

// Build-time metadata set by the nsgo tool with -ldflags -X.
var (
	id         = ""
	name       = ""
	appearance = ""
)

func startAppearance() core.Appearance {
	switch appearance {
	case "light":
		return core.AppearanceLight
	case "dark":
		return core.AppearanceDark
	default:
		return core.AppearanceSystem
	}
}

// Mode describes the host platform's system keyboard presentation model.
type Mode uint8

const (
	// ModePanel is a desktop system input method (macOS InputMethodKit,
	// Linux IBus): it intercepts hardware key events and optionally shows
	// a floating non-activating candidate or keyboard panel near the caret.
	ModePanel Mode = iota
	// ModeEmbedded is a mobile keyboard extension (iOS UIInputViewController):
	// the system hosts the keyboard view directly in the on-screen keyboard
	// area and drives text edits through the document proxy.
	ModeEmbedded
)

// InputKind classifies the focused host text field's expected content.
type InputKind uint8

const (
	InputDefault InputKind = iota
	InputASCII
	InputNumbersAndPunctuation
	InputURL
	InputNumberPad
	InputPhonePad
	InputEmail
	InputDecimalPad
	InputWebSearch
)

// ReturnKey describes the action label requested by the focused host field.
type ReturnKey uint8

const (
	ReturnDefault ReturnKey = iota
	ReturnGo
	ReturnJoin
	ReturnNext
	ReturnRoute
	ReturnSearch
	ReturnSend
	ReturnDone
	ReturnContinue
)

// Autocapitalization describes the focused host field's capitalization hint.
type Autocapitalization uint8

const (
	AutocapNone Autocapitalization = iota
	AutocapWords
	AutocapSentences
	AutocapAllCharacters
)

// Traits describes the focused host text field and extension capabilities.
type Traits struct {
	Kind                    InputKind
	ReturnKey               ReturnKey
	Autocapitalization      Autocapitalization
	Secure                  bool
	DarkAppearance          bool
	HasFullAccess           bool
	NeedsInputModeSwitchKey bool
}

// DocumentContext is a snapshot of the text around the host field's caret.
type DocumentContext struct {
	Before   string
	After    string
	Selected string
	HasText  bool
}

// KeyEvent is a hardware key event intercepted by a system input method.
type KeyEvent struct {
	Key       string
	Text      string
	Code      string
	Modifiers core.Modifiers
	Repeat    bool
	Release   bool
}

// Session connects one input-method instance to the host system's active text
// client. All methods are safe to call from both Handler callbacks and UI
// event handlers (such as button OnPress callbacks).
type Session struct {
	proxy driver.KeyboardProxy
	id    string
	name  string

	mu      sync.Mutex
	post    func(func())
	pending []func()
	closed  bool
}

func newSession(proxy driver.KeyboardProxy, extID, extName string) *Session {
	return &Session{
		proxy: proxy,
		id:    extID,
		name:  extName,
	}
}

// ID returns the keyboard extension's configured bundle or engine identifier.
func (s *Session) ID() string { return s.id }

// Name returns the keyboard extension's configured display name.
func (s *Session) Name() string { return s.name }

// Mode returns ModeEmbedded on iOS and ModePanel on macOS and Linux.
func (s *Session) Mode() Mode {
	if s.proxy == nil {
		return ModePanel
	}
	return Mode(s.proxy.Mode())
}

// InsertText commits text at the caret, replacing any active marked text or
// current selection.
func (s *Session) InsertText(text string) {
	if s.proxy == nil || text == "" {
		return
	}
	s.proxy.InsertText(text)
}

// DeleteBackward deletes count characters before the caret. Values <= 0 delete
// one character.
func (s *Session) DeleteBackward(count int) {
	if s.proxy == nil {
		return
	}
	if count <= 0 {
		count = 1
	}
	s.proxy.DeleteBackward(count)
}

// SetMarkedText sets the active composition (preedit) string and its selection
// range in UTF-16 code units. Passing a negative selectedLocation or
// selectedLength places the caret at the end of text.
func (s *Session) SetMarkedText(text string, selectedLocation, selectedLength int) {
	if s.proxy == nil {
		return
	}
	s.proxy.SetMarkedText(text, selectedLocation, selectedLength)
}

// UnmarkText ends the current composition while keeping the composed text in
// the host field.
func (s *Session) UnmarkText() {
	if s.proxy == nil {
		return
	}
	s.proxy.UnmarkText()
}

// AdjustCursor moves the host caret by offset characters relative to its
// current position.
func (s *Session) AdjustCursor(offset int) {
	if s.proxy == nil || offset == 0 {
		return
	}
	s.proxy.AdjustCursor(offset)
}

// Context returns a snapshot of the host field's surrounding text and selection.
func (s *Session) Context() DocumentContext {
	if s.proxy == nil {
		return DocumentContext{}
	}
	dc := s.proxy.DocumentContext()
	return DocumentContext{
		Before:   dc.Before,
		After:    dc.After,
		Selected: dc.Selected,
		HasText:  dc.HasText,
	}
}

// Traits returns the focused host field's input traits and extension flags.
func (s *Session) Traits() Traits {
	if s.proxy == nil {
		return Traits{}
	}
	tr := s.proxy.Traits()
	return Traits{
		Kind:                    InputKind(tr.Kind),
		ReturnKey:               ReturnKey(tr.ReturnKey),
		Autocapitalization:      Autocapitalization(tr.Autocapitalization),
		Secure:                  tr.Secure,
		DarkAppearance:          tr.DarkAppearance,
		HasFullAccess:           tr.HasFullAccess,
		NeedsInputModeSwitchKey: tr.NeedsInputModeSwitchKey,
	}
}

// CursorRect returns the host caret's screen bounds (in points) on desktop
// input methods, or a zero Bounds when unavailable.
func (s *Session) CursorRect() core.Bounds {
	if s.proxy == nil {
		return core.Bounds{}
	}
	return s.proxy.CursorRect()
}

// SetHeight requests a preferred on-screen keyboard height (in points) on
// mobile extensions such as iOS. Desktop hosts ignore it.
func (s *Session) SetHeight(height core.Points) {
	if s.proxy == nil || height <= 0 {
		return
	}
	s.proxy.SetHeight(height)
}

// ShowPanel shows the desktop floating candidate or keyboard panel sized to
// size (or the last configured size when width or height is <= 0) and anchored
// near the active caret. Mobile extensions ignore it.
func (s *Session) ShowPanel(size core.Size) {
	if s.proxy == nil {
		return
	}
	s.proxy.ShowPanel(size)
}

// HidePanel hides the desktop floating candidate or keyboard panel. Mobile
// extensions ignore it.
func (s *Session) HidePanel() {
	if s.proxy == nil {
		return
	}
	s.proxy.HidePanel()
}

// NextInputMode switches to the next system keyboard or input source (such as
// the globe key on iOS).
func (s *Session) NextInputMode() {
	if s.proxy == nil {
		return
	}
	s.proxy.AdvanceToNextInputMode()
}

// Dismiss dismisses the on-screen keyboard on mobile or hides the panel on
// desktop.
func (s *Session) Dismiss() {
	if s.proxy == nil {
		return
	}
	s.proxy.Dismiss()
}

// Post schedules fn to run on the keyboard view's reactive engine goroutine.
// Use Post from Handler callbacks (such as OnKey) before updating core.Signal
// values. Calls made before the view mounts are queued and run in order once
// mounted; calls after the view closes are ignored.
func (s *Session) Post(fn func()) {
	if fn == nil {
		return
	}
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	post := s.post
	if post == nil {
		s.pending = append(s.pending, fn)
		s.mu.Unlock()
		return
	}
	s.mu.Unlock()
	post(fn)
}

func (s *Session) bindPost(post func(func())) {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	s.post = post
	pending := s.pending
	s.pending = nil
	s.mu.Unlock()
	if post != nil {
		for _, fn := range pending {
			post(fn)
		}
	}
}

func (s *Session) closePost() {
	s.mu.Lock()
	s.closed = true
	s.post = nil
	s.pending = nil
	s.mu.Unlock()
}

// Handler receives system input-method lifecycle, context and hardware-key
// events for a Session. All fields are optional.
type Handler struct {
	// OnActivate runs when a host text client activates this input method.
	OnActivate func(s *Session)
	// OnDeactivate runs when the host text client loses focus or switches away.
	OnDeactivate func(s *Session)
	// OnContextChange runs when surrounding text, selection or Traits change.
	OnContextChange func(s *Session)
	// OnCursorRectChange runs when the desktop client caret moves.
	OnCursorRectChange func(s *Session, rect core.Bounds)
	// OnKey runs for hardware key events on desktop input methods. Return true
	// to consume the key inside the input method, or false to pass it through
	// to the host application.
	OnKey func(s *Session, ev KeyEvent) bool
	// OnCommitComposition runs when the system asks the input method to commit
	// any pending marked/preedit text (for example on focus loss).
	OnCommitComposition func(s *Session)
	// OnReset runs when the system asks the input method to reset its
	// composition state.
	OnReset func(s *Session)
}

// Instance is returned by a Factory for one Session.
type Instance struct {
	// View renders the keyboard's NSGo UI: the on-screen keyboard area on iOS,
	// or the floating candidate/keyboard panel on macOS and Linux.
	// View may be nil for a panel-less desktop input method.
	View func(cx *core.Scope) core.Node
	// Handler receives lifecycle, context and hardware-key events.
	Handler Handler
}

// Factory creates one input-method Instance for each system Session.
type Factory func(s *Session) Instance

// Option configures nsgo.RunKeyboard.
type Option func(*options)

type options struct {
	rt driver.KeyboardRuntimeOptions
}

// Appearance forces the keyboard view's light or dark appearance instead of
// following the system.
func Appearance(a core.Appearance) Option {
	return func(o *options) { o.rt.Appearance = a }
}

// DefaultHeight sets the initial preferred keyboard height (in points) for
// mobile extensions (260 points by default).
func DefaultHeight(h core.Points) Option {
	return func(o *options) { o.rt.DefaultHeight = h }
}

// DefaultPanelSize sets the initial size (in points) of the desktop floating
// candidate or keyboard panel (320 by 48 points by default).
func DefaultPanelSize(width, height core.Points) Option {
	return func(o *options) {
		o.rt.DefaultPanelSize = core.Size{Width: width, Height: height}
	}
}

// Fonts registers font files at paths under the bundle's resources directory
// before the first view mounts.
func Fonts(paths ...string) Option {
	return func(o *options) { o.rt.Fonts = append(o.rt.Fonts, paths...) }
}

// DataDir sets the storage directory used by the keyboard's reactive engine.
func DataDir(dir string) Option {
	return func(o *options) { o.rt.DataDir = dir }
}

// OnError sets an error callback for runtime errors in the keyboard engine.
func OnError(fn func(error)) Option {
	return func(o *options) { o.rt.OnError = fn }
}

func resolveOptions(opts []Option) driver.KeyboardRuntimeOptions {
	o := options{
		rt: driver.KeyboardRuntimeOptions{
			ID:               id,
			Name:             name,
			Appearance:       startAppearance(),
			DefaultHeight:    260,
			DefaultPanelSize: core.Size{Width: 320, Height: 48},
		},
	}
	for _, fn := range opts {
		if fn != nil {
			fn(&o)
		}
	}
	if o.rt.DefaultHeight <= 0 {
		o.rt.DefaultHeight = 260
	}
	if o.rt.DefaultPanelSize.Width <= 0 {
		o.rt.DefaultPanelSize.Width = 320
	}
	if o.rt.DefaultPanelSize.Height <= 0 {
		o.rt.DefaultPanelSize.Height = 48
	}
	return o.rt
}

func bindSession(factory Factory, proxy driver.KeyboardProxy, opts driver.KeyboardRuntimeOptions) (func(*core.Scope) core.Node, driver.KeyboardSessionHandler, *Session) {
	s := newSession(proxy, opts.ID, opts.Name)
	var inst Instance
	if factory != nil {
		inst = factory(s)
	}
	var view func(*core.Scope) core.Node
	if inst.View != nil {
		viewFn := inst.View
		view = func(cx *core.Scope) core.Node {
			s.bindPost(cx.Post)
			cx.Cleanup(s.closePost)
			return viewFn(cx)
		}
	}
	h := inst.Handler
	handler := driver.KeyboardSessionHandler{
		OnActivate: func() {
			if h.OnActivate != nil {
				h.OnActivate(s)
			}
		},
		OnDeactivate: func() {
			if h.OnDeactivate != nil {
				h.OnDeactivate(s)
			}
		},
		OnContextChange: func() {
			if h.OnContextChange != nil {
				h.OnContextChange(s)
			}
		},
		OnCursorRectChange: func(rect driver.Bounds) {
			if h.OnCursorRectChange != nil {
				h.OnCursorRectChange(s, rect)
			}
		},
		OnKey: func(ev driver.KeyboardKeyEvent) bool {
			if h.OnKey != nil {
				return h.OnKey(s, KeyEvent{
					Key:       ev.Key,
					Text:      ev.Text,
					Code:      ev.Code,
					Modifiers: ev.Modifiers,
					Repeat:    ev.Repeat,
					Release:   ev.Release,
				})
			}
			return false
		},
		OnCommitComposition: func() {
			if h.OnCommitComposition != nil {
				h.OnCommitComposition(s)
			}
		},
		OnReset: func() {
			if h.OnReset != nil {
				h.OnReset(s)
			}
		},
	}
	return view, handler, s
}

func init() {
	driver.RegisterKeyboardBinder(
		func(raw any, proxy driver.KeyboardProxy) (driver.KeyboardBindResult, bool) {
			factory, ok := raw.(Factory)
			if !ok {
				return driver.KeyboardBindResult{}, false
			}
			view, handler, s := bindSession(factory, proxy, resolveOptions(nil))
			var viewAny any
			if view != nil {
				viewAny = view
			}
			return driver.KeyboardBindResult{
				View:     viewAny,
				Handler:  handler,
				BindPost: s.bindPost,
			}, true
		},
		func(raw any, proxy driver.KeyboardProxy, opts driver.KeyboardRuntimeOptions) (driver.KeyboardBindResult, bool) {
			factory, ok := raw.(Factory)
			if !ok {
				return driver.KeyboardBindResult{}, false
			}
			view, handler, s := bindSession(factory, proxy, opts)
			var viewAny any
			if view != nil {
				viewAny = view
			}
			return driver.KeyboardBindResult{
				View:     viewAny,
				Handler:  handler,
				BindPost: s.bindPost,
			}, true
		},
	)
	driver.RegisterKeyboardOptionsResolver(func(rawOpts any) (driver.KeyboardRuntimeOptions, bool) {
		opts, ok := rawOpts.([]Option)
		if !ok {
			return driver.KeyboardRuntimeOptions{}, false
		}
		return resolveOptions(opts), true
	})
}
