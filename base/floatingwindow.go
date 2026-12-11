package base

import (
	"strconv"

	"github.com/nsgo-dev/nsgo/core"
)

// DefaultFloatingPanActivation is the pan threshold FloatingWindow uses when
// PanActivation is left zero, so title-bar drags respond immediately without
// waiting for the full default touch slop.
var DefaultFloatingPanActivation = core.PanActivation{
	ActiveOffsetX: 2,
	ActiveOffsetY: 2,
}

const defaultFloatingZBase = 100

// WindowStack coordinates a group of non-blocking in-viewport FloatingWindows
// sharing one container: remembered drag positions, dynamic Z-order stacking,
// pointer hit occlusion against an underlying canvas or GPU surface, and
// topmost-first Escape dismissal.
type WindowStack struct {
	// ZBase is the base ZIndex assigned to windows in this stack. Zero defaults
	// to 100.
	ZBase int

	cx        *core.Scope
	viewportW core.Points
	viewportH core.Points
	nextZ     int
	anonSeq   int
	entries   map[string]*floatingWindowEntry
	// layout changes when the viewport or a window's size is first known,
	// so a window placed from them is placed again.
	layout *core.Signal[int]
}

type floatingWindowEntry struct {
	id              string
	open            bool
	noCloseOnEscape bool
	noClamp         bool
	inited          bool
	dragging        bool
	mountSeq        int
	onClose         func()
	offX            *core.Signal[core.Points]
	offY            *core.Signal[core.Points]
	zIndex          *core.Signal[int]
	startX          core.Points
	startY          core.Points
	w               core.Points
	h               core.Points
}

// NewWindowStack creates a WindowStack whose remembered window positions and
// stacking signals are scoped to cx.
func NewWindowStack(cx *core.Scope) *WindowStack {
	return &WindowStack{
		ZBase:   defaultFloatingZBase,
		cx:      cx,
		entries: make(map[string]*floatingWindowEntry),
		layout:  core.NewSignal(cx, 0),
	}
}

func (s *WindowStack) baseZ() int {
	if s.ZBase != 0 {
		return s.ZBase
	}
	return defaultFloatingZBase
}

func (s *WindowStack) nextAutoID() string {
	s.anonSeq++
	return "floating-window-" + strconv.Itoa(s.anonSeq)
}

func (s *WindowStack) entry(id string) *floatingWindowEntry {
	return s.entryIn(s.cx, id)
}

func (s *WindowStack) entryIn(scope *core.Scope, id string) *floatingWindowEntry {
	if e, ok := s.entries[id]; ok {
		return e
	}
	if s.nextZ == 0 {
		s.nextZ = s.baseZ()
	}
	s.nextZ++
	e := &floatingWindowEntry{
		id:     id,
		offX:   core.NewSignal(scope, core.Points(0)),
		offY:   core.NewSignal(scope, core.Points(0)),
		zIndex: core.NewSignal(scope, s.nextZ),
	}
	s.entries[id] = e
	return e
}

// SetViewport records the logical size of the container that holds the
// stack's windows. FloatingWindow updates this automatically from its layer's
// OnLayout; call SetViewport directly only when clamping before first layout.
func (s *WindowStack) SetViewport(size core.Size) {
	if size.Width > 0 && size.Height > 0 && (size.Width != s.viewportW || size.Height != s.viewportH) {
		s.viewportW = size.Width
		s.viewportH = size.Height
		s.sizeChanged()
	}
}

// sizeChanged has the windows placed from the viewport and their measured
// sizes placed again.
func (s *WindowStack) sizeChanged() {
	if s.layout != nil {
		s.layout.Update(func(n int) int { return n + 1 })
	}
}

func (s *WindowStack) clampOffset(e *floatingWindowEntry, x, y core.Points) (core.Points, core.Points) {
	if e.noClamp || s.viewportW <= 0 || s.viewportH <= 0 {
		return x, y
	}
	maxX := max(core.Points(0), (s.viewportW-e.w)*0.5)
	maxY := max(core.Points(0), (s.viewportH-e.h)*0.5)
	if x < -maxX {
		x = -maxX
	} else if x > maxX {
		x = maxX
	}
	if y < -maxY {
		y = -maxY
	} else if y > maxY {
		y = maxY
	}
	return x, y
}

func (s *WindowStack) originOf(e *floatingWindowEntry) core.Point {
	if s.layout != nil {
		s.layout.Get()
	}
	ox, oy := e.offX.Get(), e.offY.Get()
	if s.viewportW <= 0 || s.viewportH <= 0 {
		return core.Point{X: ox, Y: oy}
	}
	left := (s.viewportW-e.w)*0.5 + ox
	top := (s.viewportH-e.h)*0.5 + oy
	if !e.noClamp {
		maxLeft := max(core.Points(0), s.viewportW-e.w)
		maxTop := max(core.Points(0), s.viewportH-e.h)
		if left < 0 {
			left = 0
		} else if left > maxLeft {
			left = maxLeft
		}
		if top < 0 {
			top = 0
		} else if top > maxTop {
			top = maxTop
		}
	}
	return core.Point{X: left, Y: top}
}

// BringToFront raises window id above every other window in the stack.
func (s *WindowStack) BringToFront(id string) {
	e, ok := s.entries[id]
	if !ok {
		return
	}
	if s.nextZ == 0 {
		s.nextZ = s.baseZ()
	}
	if e.zIndex.Get() == s.nextZ {
		return
	}
	s.nextZ++
	e.zIndex.Set(s.nextZ)
}

// ZIndex returns the current stacking ZIndex assigned to window id, or 0 if not
// registered.
func (s *WindowStack) ZIndex(id string) int {
	if e, ok := s.entries[id]; ok {
		return e.zIndex.Get()
	}
	return 0
}

// Offset returns the remembered drag offset of window id relative to the
// viewport center.
func (s *WindowStack) Offset(id string) core.Point {
	e, ok := s.entries[id]
	if !ok {
		return core.Point{}
	}
	return core.Point{X: e.offX.Get(), Y: e.offY.Get()}
}

// SetOffset updates window id's drag offset relative to the viewport center,
// clamping it inside the viewport unless NoClamp is set on the window.
func (s *WindowStack) SetOffset(id string, off core.Point) {
	e, ok := s.entries[id]
	if !ok {
		return
	}
	x, y := s.clampOffset(e, off.X, off.Y)
	e.offX.Set(x)
	e.offY.Set(y)
}

// ResetPosition returns window id to the viewport center.
func (s *WindowStack) ResetPosition(id string) {
	if e, ok := s.entries[id]; ok {
		e.offX.Set(0)
		e.offY.Set(0)
	}
}

// ResetAll returns every window in the stack to the viewport center.
func (s *WindowStack) ResetAll() {
	for _, e := range s.entries {
		e.offX.Set(0)
		e.offY.Set(0)
	}
}

// Dragging reports whether any window in the stack is actively being dragged.
func (s *WindowStack) Dragging() bool {
	for _, e := range s.entries {
		if e.dragging {
			return true
		}
	}
	return false
}

// AnyOpen reports whether at least one window in the stack is currently open.
func (s *WindowStack) AnyOpen() bool {
	for _, e := range s.entries {
		if e.open {
			return true
		}
	}
	return false
}

// TopID returns the ID of the highest-Z currently open window, or "".
func (s *WindowStack) TopID() string {
	bestID := ""
	bestZ := -1
	for id, e := range s.entries {
		if !e.open {
			continue
		}
		if z := e.zIndex.Get(); z > bestZ {
			bestZ = z
			bestID = id
		}
	}
	return bestID
}

// ContainsPoint reports whether p, in viewport coordinates, lies inside any
// currently open window in the stack. Underlying canvases or 3D GPU views can
// consult this in OnMouseDown/OnWheel to keep floating windows non-blocking
// without leaking pointer events through them.
func (s *WindowStack) ContainsPoint(p core.Point) bool {
	for _, e := range s.entries {
		if !e.open || e.w <= 0 || e.h <= 0 {
			continue
		}
		o := s.originOf(e)
		if p.X >= o.X && p.X <= o.X+e.w && p.Y >= o.Y && p.Y <= o.Y+e.h {
			return true
		}
	}
	return false
}

// CloseTop invokes OnClose on the highest-Z currently open window that allows
// Escape dismissal, reporting whether a window was closed.
func (s *WindowStack) CloseTop() bool {
	var best *floatingWindowEntry
	bestZ := -1
	for _, e := range s.entries {
		if !e.open || e.noCloseOnEscape || e.onClose == nil {
			continue
		}
		if z := e.zIndex.Get(); z > bestZ {
			bestZ = z
			best = e
		}
	}
	if best == nil {
		return false
	}
	best.onClose()
	return true
}

// CloseAll invokes OnClose on every currently open window in the stack.
func (s *WindowStack) CloseAll() {
	var closers []func()
	for _, e := range s.entries {
		if e.open && e.onClose != nil {
			closers = append(closers, e.onClose)
		}
	}
	for _, fn := range closers {
		fn()
	}
}

// FloatingWindowHandle gives a FloatingWindow.Content builder access to the
// window's drag gesture, stacking, and position controls when the drag handle
// lives inside a custom layout.
type FloatingWindowHandle struct {
	OnPan         func(core.PanEvent)
	PanActivation core.PanActivation
	BringToFront  func()
	Offset        func() core.Point
	SetOffset     func(core.Point)
	ResetPosition func()
	Origin        func() core.Point
}

// FloatingWindow is an unstyled, non-blocking floating window positioned inside
// its parent viewport. Dragging its Header (or any descendant wired to
// FloatingWindowHandle.OnPan) moves it smoothly via core.View.OnPan, clamps it
// inside the viewport bounds unless NoClamp is set, and coordinates Z-order and
// hit-testing when attached to a WindowStack.
type FloatingWindow struct {
	// ID identifies this window within Stack for remembered position and
	// Z-order. When empty, TestID is used, or an automatic ID is assigned.
	// Only windows with an explicit ID or TestID remember their position
	// across unmounts; an automatic ID's entry is removed when the window
	// unmounts.
	ID string
	// Stack coordinates Z-order, remembered offsets, ContainsPoint, and
	// CloseTop across sibling FloatingWindows. When nil, the window manages its
	// own local drag state.
	Stack *WindowStack
	// Open controls visibility. When nil, the window stays open while mounted
	// (e.g. inside the caller's own core.Show).
	Open func() bool
	// OnClose runs when WindowStack.CloseTop or WindowStack.CloseAll dismisses
	// this window.
	OnClose         func()
	NoCloseOnEscape bool

	// InitialOffset places the window relative to the viewport center on its
	// first mount before the user drags it.
	InitialOffset core.Point
	// DefaultSize is used for initial centering and clamping before the first
	// layout pass reports the frame's measured size.
	DefaultSize core.Size
	// PanActivation overrides DefaultFloatingPanActivation for the drag handle.
	PanActivation core.PanActivation
	// NoClamp allows dragging the window past the viewport edges.
	NoClamp bool

	// OnDragStart, OnDrag, and OnDragEnd report the window's offset relative to
	// the viewport center as a drag begins, moves, and finishes.
	OnDragStart func(core.Point)
	OnDrag      func(core.Point)
	OnDragEnd   func(core.Point)

	// Header, when set (and Content is nil), is wrapped in a draggable title
	// bar container above Children. Pressable controls inside Header (such as a
	// close button) stay interactive.
	Header       core.Node
	HeaderClass  string
	HeaderStyle  core.Style
	HeaderTestID string
	Children     []core.Node

	// Content, when set, builds the frame's children with a FloatingWindowHandle
	// so complex layouts can bind h.OnPan and h.PanActivation to any nested
	// title bar.
	Content func(FloatingWindowHandle) core.Node

	// LayerClass and LayerStyle style the full-bleed PointerEventsBoxNone layer
	// that holds the positioned frame.
	LayerClass string
	LayerStyle core.Style

	// Class, Style, and StyleFunc style the floating frame itself. Position,
	// Left, and Top are applied over them.
	Class     string
	Style     core.Style
	StyleFunc func() core.Style

	Label     string
	LabelFunc func() string
	Role      core.Role
	TestID    string
}

// Render implements core.Node.
func (w FloatingWindow) Render(cx *core.Scope) core.Node {
	stack := w.Stack
	if stack == nil {
		stack = NewWindowStack(cx)
	}
	id := w.ID
	if id == "" {
		id = w.TestID
	}
	autoID := id == ""
	if autoID {
		id = stack.nextAutoID()
	}

	var e *floatingWindowEntry
	if autoID {
		e = stack.entryIn(cx, id)
	} else {
		e = stack.entry(id)
	}
	e.mountSeq++
	mountSeq := e.mountSeq
	e.noClamp = w.NoClamp
	e.noCloseOnEscape = w.NoCloseOnEscape
	e.onClose = w.OnClose
	cx.Cleanup(func() {
		if autoID {
			e.open = false
			e.dragging = false
			e.onClose = nil
			delete(stack.entries, id)
		} else if e.mountSeq == mountSeq {
			e.onClose = nil
		}
	})
	if !e.inited {
		e.inited = true
		if w.DefaultSize.Width > 0 {
			e.w = w.DefaultSize.Width
		}
		if w.DefaultSize.Height > 0 {
			e.h = w.DefaultSize.Height
		}
		if w.InitialOffset.X != 0 || w.InitialOffset.Y != 0 {
			x, y := stack.clampOffset(e, w.InitialOffset.X, w.InitialOffset.Y)
			e.offX.Set(x)
			e.offY.Set(y)
		}
	}

	activation := w.PanActivation
	if activation == (core.PanActivation{}) {
		activation = DefaultFloatingPanActivation
	}

	onPan := func(ev core.PanEvent) {
		switch ev.Phase {
		case core.GestureBegan:
			e.dragging = true
			stack.BringToFront(id)
			e.startX = e.offX.Get()
			e.startY = e.offY.Get()
			x, y := stack.clampOffset(e, e.startX+ev.Translation.X, e.startY+ev.Translation.Y)
			e.offX.Set(x)
			e.offY.Set(y)
			if w.OnDragStart != nil {
				w.OnDragStart(core.Point{X: x, Y: y})
			}
			if w.OnDrag != nil {
				w.OnDrag(core.Point{X: x, Y: y})
			}
		case core.GestureChanged:
			if !e.dragging {
				return
			}
			x, y := stack.clampOffset(e, e.startX+ev.Translation.X, e.startY+ev.Translation.Y)
			e.offX.Set(x)
			e.offY.Set(y)
			if w.OnDrag != nil {
				w.OnDrag(core.Point{X: x, Y: y})
			}
		case core.GestureEnded, core.GestureCancelled:
			if e.dragging {
				e.dragging = false
				if w.OnDragEnd != nil {
					w.OnDragEnd(core.Point{X: e.offX.Get(), Y: e.offY.Get()})
				}
			}
		}
	}

	handle := FloatingWindowHandle{
		OnPan:         onPan,
		PanActivation: activation,
		BringToFront:  func() { stack.BringToFront(id) },
		Offset:        func() core.Point { return stack.Offset(id) },
		SetOffset:     func(p core.Point) { stack.SetOffset(id, p) },
		ResetPosition: func() { stack.ResetPosition(id) },
		Origin:        func() core.Point { return stack.originOf(e) },
	}

	renderLayer := func(sc *core.Scope) core.Node {
		e.open = true
		stack.BringToFront(id)
		sc.Cleanup(func() {
			e.open = false
			e.dragging = false
		})

		var body []core.Node
		if w.Content != nil {
			if n := w.Content(handle); n != nil {
				body = []core.Node{n}
			}
		} else {
			if w.Header != nil {
				body = append(body, core.View{
					TestID:        w.HeaderTestID,
					Class:         w.HeaderClass,
					Style:         w.HeaderStyle,
					PanActivation: activation,
					OnPan:         onPan,
					Children:      []core.Node{w.Header},
				})
			}
			body = append(body, w.Children...)
		}

		role := w.Role
		if role == core.RoleNone && (w.Label != "" || w.LabelFunc != nil) {
			role = core.RoleDialog
		}

		frame := core.View{
			Class:     w.Class,
			Label:     w.Label,
			LabelFunc: w.LabelFunc,
			Role:      role,
			OnMouseDown: func(core.MouseButtonEvent) {
				stack.BringToFront(id)
			},
			OnLayout: func(b core.Bounds) {
				if b.Size.Width > 0 && b.Size.Height > 0 && (e.w != b.Size.Width || e.h != b.Size.Height) {
					e.w, e.h = b.Size.Width, b.Size.Height
					stack.sizeChanged()
				}
			},
			StyleFunc: func() core.Style {
				origin := stack.originOf(e)
				s := w.Style
				if w.StyleFunc != nil {
					s = s.Merge(w.StyleFunc())
				}
				s.Position = core.Absolute
				s.Left = core.Pt(origin.X)
				s.Top = core.Pt(origin.Y)
				return s
			},
			Children: body,
		}

		return core.View{
			TestID:        w.TestID,
			Class:         w.LayerClass,
			PointerEvents: core.PointerEventsBoxNone,
			OnLayout: func(b core.Bounds) {
				stack.SetViewport(b.Size)
			},
			StyleFunc: func() core.Style {
				s := core.Style{
					Position: core.Absolute,
					Top:      core.Pt(0),
					Right:    core.Pt(0),
					Bottom:   core.Pt(0),
					Left:     core.Pt(0),
				}.Merge(w.LayerStyle)
				s.ZIndex = e.zIndex.Get()
				return s
			},
			Children: []core.Node{frame},
		}
	}

	if w.Open == nil {
		return renderLayer(cx)
	}
	return core.Show{
		When: w.Open,
		Then: renderLayer,
	}
}
