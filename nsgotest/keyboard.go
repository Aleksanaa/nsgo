package nsgotest

import (
	"strings"
	"sync"
	"testing"
	"unicode"
	"unicode/utf8"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/keyboard"
)

// KeyboardOption configures StartKeyboard.
type KeyboardOption func(*keyboardHostConfig)

type keyboardHostConfig struct {
	mode       keyboard.Mode
	before     string
	selected   string
	after      string
	traits     keyboard.Traits
	cursorRect core.Bounds
	appOpts    []Option
}

// KeyboardMode selects whether StartKeyboard simulates a desktop input method
// (keyboard.ModePanel, the default) or a mobile keyboard extension
// (keyboard.ModeEmbedded).
func KeyboardMode(mode keyboard.Mode) KeyboardOption {
	return func(c *keyboardHostConfig) { c.mode = mode }
}

// KeyboardInitialText sets the host field's initial text around the caret or
// selection.
func KeyboardInitialText(before, selected, after string) KeyboardOption {
	return func(c *keyboardHostConfig) {
		c.before = before
		c.selected = selected
		c.after = after
	}
}

// KeyboardTraits sets the host field's initial keyboard traits.
func KeyboardTraits(tr keyboard.Traits) KeyboardOption {
	return func(c *keyboardHostConfig) { c.traits = tr }
}

// KeyboardCursorRect sets the host field's initial caret screen bounds.
func KeyboardCursorRect(rect core.Bounds) KeyboardOption {
	return func(c *keyboardHostConfig) { c.cursorRect = rect }
}

// KeyboardAppOptions passes options through to the mounted nsgotest.App when
// the keyboard factory returns a View.
func KeyboardAppOptions(opts ...Option) KeyboardOption {
	return func(c *keyboardHostConfig) { c.appOpts = append(c.appOpts, opts...) }
}

// KeyboardHost drives a keyboard.Factory in headless tests, simulating a host
// text field, hardware key events, traits, cursor geometry and the mounted
// NSGo keyboard UI.
type KeyboardHost struct {
	tb      testing.TB
	proxy   *testKeyboardProxy
	handler driver.KeyboardSessionHandler
	app     *App
}

// StartKeyboard creates a KeyboardHost for factory, activates it, and mounts
// its View (when non-nil) into an nsgotest.App accessible through App.
func StartKeyboard(tb testing.TB, factory keyboard.Factory, opts ...KeyboardOption) *KeyboardHost {
	tb.Helper()
	if factory == nil {
		tb.Fatal("nsgotest.StartKeyboard: nil factory")
	}
	cfg := keyboardHostConfig{
		mode: keyboard.ModePanel,
		traits: keyboard.Traits{
			HasFullAccess: true,
		},
	}
	for _, fn := range opts {
		if fn != nil {
			fn(&cfg)
		}
	}
	proxy := &testKeyboardProxy{
		mode:       driver.KeyboardMode(cfg.mode),
		before:     cfg.before,
		selected:   cfg.selected,
		after:      cfg.after,
		traits:     toDriverTraits(cfg.traits),
		cursorRect: cfg.cursorRect,
		height:     260,
		panelSize:  core.Size{Width: 320, Height: 48},
	}
	res, ok := driver.BindKeyboardSession(factory, proxy)
	if !ok {
		tb.Fatal("nsgotest.StartKeyboard: keyboard session binder unavailable")
	}

	h := &KeyboardHost{
		tb:      tb,
		proxy:   proxy,
		handler: res.Handler,
	}
	if viewFn, ok := res.View.(func(*core.Scope) core.Node); ok && viewFn != nil {
		appOpts := append([]Option{}, cfg.appOpts...)
		if cfg.mode == keyboard.ModeEmbedded {
			appOpts = append([]Option{Size(390, 260)}, appOpts...)
		} else {
			appOpts = append([]Option{Size(320, 48)}, appOpts...)
		}
		h.app = Start(tb, viewFn, appOpts...)
	}
	h.Activate()
	return h
}

// App returns the nsgotest.App hosting the keyboard's View, or nil if the
// factory returned a nil View.
func (h *KeyboardHost) App() *App { return h.app }

func (h *KeyboardHost) settle() {
	if h.app != nil {
		h.app.Settle()
	}
}

// Activate delivers OnActivate to the input method and settles any posted UI updates.
func (h *KeyboardHost) Activate() {
	if h.handler.OnActivate != nil {
		h.handler.OnActivate()
	}
	h.settle()
}

// Deactivate delivers OnDeactivate and hides the floating panel.
func (h *KeyboardHost) Deactivate() {
	h.proxy.HidePanel()
	if h.handler.OnDeactivate != nil {
		h.handler.OnDeactivate()
	}
	h.settle()
}

// CommitComposition delivers OnCommitComposition and settles UI updates.
func (h *KeyboardHost) CommitComposition() {
	if h.handler.OnCommitComposition != nil {
		h.handler.OnCommitComposition()
	}
	h.settle()
}

// Reset delivers OnReset and settles UI updates.
func (h *KeyboardHost) Reset() {
	if h.handler.OnReset != nil {
		h.handler.OnReset()
	}
	h.settle()
}

// SetText replaces the simulated host document text and delivers OnContextChange.
func (h *KeyboardHost) SetText(before, selected, after string) {
	h.proxy.mu.Lock()
	h.proxy.before = before
	h.proxy.selected = selected
	h.proxy.after = after
	h.proxy.marked = ""
	h.proxy.markedLoc = 0
	h.proxy.markedLen = 0
	h.proxy.mu.Unlock()
	if h.handler.OnContextChange != nil {
		h.handler.OnContextChange()
	}
	h.settle()
}

// SetTraits updates the simulated host field traits and delivers OnContextChange.
func (h *KeyboardHost) SetTraits(tr keyboard.Traits) {
	h.proxy.mu.Lock()
	h.proxy.traits = toDriverTraits(tr)
	h.proxy.mu.Unlock()
	if h.handler.OnContextChange != nil {
		h.handler.OnContextChange()
	}
	h.settle()
}

// SetCursorRect updates the simulated caret screen rect and delivers OnCursorRectChange.
func (h *KeyboardHost) SetCursorRect(rect core.Bounds) {
	h.proxy.mu.Lock()
	h.proxy.cursorRect = rect
	h.proxy.mu.Unlock()
	if h.handler.OnCursorRectChange != nil {
		h.handler.OnCursorRectChange(rect)
	}
	h.settle()
}

// KeyDown sends a hardware key-down event to Handler.OnKey and returns whether
// the input method consumed it. Any Session.Post updates are settled before
// returning.
func (h *KeyboardHost) KeyDown(ev keyboard.KeyEvent) bool {
	ev.Release = false
	handled := false
	if h.handler.OnKey != nil {
		handled = h.handler.OnKey(driver.KeyboardKeyEvent{
			Key:       ev.Key,
			Text:      ev.Text,
			Code:      ev.Code,
			Modifiers: ev.Modifiers,
			Repeat:    ev.Repeat,
			Release:   false,
		})
	}
	h.settle()
	return handled
}

// KeyUp sends a hardware key-up event to Handler.OnKey and settles UI updates.
func (h *KeyboardHost) KeyUp(ev keyboard.KeyEvent) bool {
	ev.Release = true
	ev.Text = ""
	handled := false
	if h.handler.OnKey != nil {
		handled = h.handler.OnKey(driver.KeyboardKeyEvent{
			Key:       ev.Key,
			Code:      ev.Code,
			Modifiers: ev.Modifiers,
			Repeat:    ev.Repeat,
			Release:   true,
		})
	}
	h.settle()
	return handled
}

// TypeKey sends a key-down for key (such as "a", "1", "space", "enter",
// "backspace", "escape") and returns whether the input method consumed it.
func (h *KeyboardHost) TypeKey(key string) bool {
	ev := keyboard.KeyEvent{Key: strings.ToLower(key)}
	if key == "space" {
		ev.Text = " "
	} else if utf8.RuneCountInString(key) == 1 {
		r, _ := utf8.DecodeRuneInString(key)
		if unicode.IsPrint(r) {
			ev.Text = key
		}
	}
	return h.KeyDown(ev)
}

// Text returns the committed document text (Before + Selected + After).
func (h *KeyboardHost) Text() string {
	h.proxy.mu.Lock()
	defer h.proxy.mu.Unlock()
	return h.proxy.before + h.proxy.selected + h.proxy.after
}

// Context returns the simulated host document context snapshot.
func (h *KeyboardHost) Context() keyboard.DocumentContext {
	dc := h.proxy.DocumentContext()
	return keyboard.DocumentContext{
		Before:   dc.Before,
		After:    dc.After,
		Selected: dc.Selected,
		HasText:  dc.HasText,
	}
}

// MarkedText returns the currently active marked/preedit text.
func (h *KeyboardHost) MarkedText() string {
	h.proxy.mu.Lock()
	defer h.proxy.mu.Unlock()
	return h.proxy.marked
}

// MarkedSelection returns the active marked-text selection range (location, length)
// in UTF-16 code units.
func (h *KeyboardHost) MarkedSelection() (int, int) {
	h.proxy.mu.Lock()
	defer h.proxy.mu.Unlock()
	return h.proxy.markedLoc, h.proxy.markedLen
}

// Height returns the keyboard's requested height in points.
func (h *KeyboardHost) Height() core.Points {
	h.proxy.mu.Lock()
	defer h.proxy.mu.Unlock()
	return h.proxy.height
}

// PanelVisible reports whether the desktop floating panel is currently shown.
func (h *KeyboardHost) PanelVisible() bool {
	h.proxy.mu.Lock()
	defer h.proxy.mu.Unlock()
	return h.proxy.panelVisible
}

// PanelSize returns the desktop floating panel's current size in points.
func (h *KeyboardHost) PanelSize() core.Size {
	h.proxy.mu.Lock()
	defer h.proxy.mu.Unlock()
	return h.proxy.panelSize
}

// NextInputModeCount returns how many times Session.NextInputMode was called.
func (h *KeyboardHost) NextInputModeCount() int {
	h.proxy.mu.Lock()
	defer h.proxy.mu.Unlock()
	return h.proxy.nextModeCount
}

// DismissCount returns how many times Session.Dismiss was called.
func (h *KeyboardHost) DismissCount() int {
	h.proxy.mu.Lock()
	defer h.proxy.mu.Unlock()
	return h.proxy.dismissCount
}

func toDriverTraits(tr keyboard.Traits) driver.KeyboardTraits {
	return driver.KeyboardTraits{
		Kind:                    driver.KeyboardInputKind(tr.Kind),
		ReturnKey:               driver.KeyboardReturnKey(tr.ReturnKey),
		Autocapitalization:      driver.KeyboardAutocapitalization(tr.Autocapitalization),
		Secure:                  tr.Secure,
		DarkAppearance:          tr.DarkAppearance,
		HasFullAccess:           tr.HasFullAccess,
		NeedsInputModeSwitchKey: tr.NeedsInputModeSwitchKey,
	}
}

type testKeyboardProxy struct {
	mu            sync.Mutex
	mode          driver.KeyboardMode
	before        string
	selected      string
	after         string
	marked        string
	markedLoc     int
	markedLen     int
	traits        driver.KeyboardTraits
	cursorRect    core.Bounds
	height        core.Points
	panelVisible  bool
	panelSize     core.Size
	nextModeCount int
	dismissCount  int
}

func (p *testKeyboardProxy) Mode() driver.KeyboardMode { return p.mode }

func (p *testKeyboardProxy) InsertText(text string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.marked = ""
	p.markedLoc = 0
	p.markedLen = 0
	p.selected = ""
	p.before += text
}

func (p *testKeyboardProxy) DeleteBackward(count int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.selected != "" {
		p.selected = ""
		count--
	}
	if count <= 0 || p.before == "" {
		return
	}
	runes := []rune(p.before)
	if count >= len(runes) {
		p.before = ""
		return
	}
	p.before = string(runes[:len(runes)-count])
}

func (p *testKeyboardProxy) SetMarkedText(text string, selectedLocation, selectedLength int) {
	loc, length := driver.ClampMarkedSelection(text, selectedLocation, selectedLength)
	p.mu.Lock()
	defer p.mu.Unlock()
	p.selected = ""
	p.marked = text
	p.markedLoc = loc
	p.markedLen = length
}

func (p *testKeyboardProxy) UnmarkText() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.marked != "" {
		p.before += p.marked
		p.marked = ""
		p.markedLoc = 0
		p.markedLen = 0
	}
}

func (p *testKeyboardProxy) AdjustCursor(offset int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if offset == 0 {
		return
	}
	if p.selected != "" {
		if offset < 0 {
			p.after = p.selected + p.after
		} else {
			p.before += p.selected
		}
		p.selected = ""
	}
	if offset < 0 {
		runes := []rune(p.before)
		move := min(-offset, len(runes))
		p.after = string(runes[len(runes)-move:]) + p.after
		p.before = string(runes[:len(runes)-move])
		return
	}
	runes := []rune(p.after)
	move := min(offset, len(runes))
	p.before += string(runes[:move])
	p.after = string(runes[move:])
}

func (p *testKeyboardProxy) DocumentContext() driver.KeyboardDocumentContext {
	p.mu.Lock()
	defer p.mu.Unlock()
	return driver.KeyboardDocumentContext{
		Before:   p.before,
		After:    p.after,
		Selected: p.selected,
		HasText:  p.before != "" || p.selected != "" || p.after != "" || p.marked != "",
	}
}

func (p *testKeyboardProxy) Traits() driver.KeyboardTraits {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.traits
}

func (p *testKeyboardProxy) CursorRect() driver.Bounds {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.cursorRect
}

func (p *testKeyboardProxy) SetHeight(height driver.Points) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.height = height
}

func (p *testKeyboardProxy) ShowPanel(size driver.Size) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if size.Width > 0 {
		p.panelSize.Width = size.Width
	}
	if size.Height > 0 {
		p.panelSize.Height = size.Height
	}
	p.panelVisible = true
}

func (p *testKeyboardProxy) HidePanel() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.panelVisible = false
}

func (p *testKeyboardProxy) AdvanceToNextInputMode() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.nextModeCount++
}

func (p *testKeyboardProxy) Dismiss() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.dismissCount++
	p.panelVisible = false
}
