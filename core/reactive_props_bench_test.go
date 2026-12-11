package core

import (
	"fmt"
	"strconv"
	"testing"
	"time"
	"unsafe"
)

// Self-contained prototype and benchmark suite for issue #3768:
// evaluating alternatives to NSGo's dual-field X / XFunc component property idiom.
//
// All four candidates run against the real core reactive graph (Scope, Signal,
// renderEffect) and Tree/Commit pipeline without modifying any public API.

// ---------------------------------------------------------------------------
// Candidate A: Baseline — twin fields (X T + XFunc func() T)
// ---------------------------------------------------------------------------

type protoTextTwin struct {
	Class       string
	ClassFunc   func() string
	Content     string
	ContentFunc func() string
	Style       Style
	StyleFunc   func() Style
	Label       string
	LabelFunc   func() string
	Hint        string
	HintFunc    func() string
	TestID      string
	TestIDFunc  func() string
}

type protoViewTwin struct {
	Class      string
	ClassFunc  func() string
	Style      Style
	StyleFunc  func() Style
	Label      string
	LabelFunc  func() string
	Hint       string
	HintFunc   func() string
	TestID     string
	TestIDFunc func() string
	Children   []Node
}

type protoButtonTwin struct {
	Text          string
	TextFunc      func() string
	Label         string
	LabelFunc     func() string
	BusyLabel     string
	BusyLabelFunc func() string
	Style         Style
	StyleFunc     func() Style
	Disabled      func() bool
	Busy          func() bool
	TestID        string
	OnPress       func()
}

func (p protoTextTwin) mountIn(t *Tree, cx *Scope, parent *node) {
	t.mountText(cx, parent, Text{
		Class:       p.Class,
		ClassFunc:   p.ClassFunc,
		Content:     p.Content,
		ContentFunc: p.ContentFunc,
		Style:       p.Style,
		StyleFunc:   p.StyleFunc,
		Label:       p.Label,
		LabelFunc:   p.LabelFunc,
		Hint:        p.Hint,
		HintFunc:    p.HintFunc,
		TestID:      p.TestID,
		TestIDFunc:  p.TestIDFunc,
	})
}

func (p protoTextTwin) Render(*Scope) Node { return p }

func (p protoViewTwin) mountIn(t *Tree, cx *Scope, parent *node) {
	t.mountView(cx, parent, View{
		Class:      p.Class,
		ClassFunc:  p.ClassFunc,
		Style:      p.Style,
		StyleFunc:  p.StyleFunc,
		Label:      p.Label,
		LabelFunc:  p.LabelFunc,
		Hint:       p.Hint,
		HintFunc:   p.HintFunc,
		TestID:     p.TestID,
		TestIDFunc: p.TestIDFunc,
		Children:   p.Children,
	})
}

func (p protoViewTwin) Render(*Scope) Node { return p }

func (p protoButtonTwin) Render(*Scope) Node {
	label, labelFunc := p.Label, p.LabelFunc
	if label == "" && labelFunc == nil {
		label, labelFunc = p.Text, p.TextFunc
	}
	return View{
		Style:     p.Style,
		StyleFunc: p.StyleFunc,
		Label:     label,
		LabelFunc: labelFunc,
		Disabled:  p.Disabled,
		Busy:      p.Busy,
		TestID:    p.TestID,
		Children:  []Node{Text{Content: p.Text, ContentFunc: p.TextFunc}},
	}
}

// ---------------------------------------------------------------------------
// Candidate B: Generic Value[T] struct ({static T; fn func() T})
// ---------------------------------------------------------------------------

// protoValue unifies a static value and a reactive getter in one generic struct.
// Unexported fields prevent setting both static and dynamic at compile time.
type protoValue[T any] struct {
	static T
	fn     func() T
}

func protoConst[T any](v T) protoValue[T]        { return protoValue[T]{static: v} }
func protoBind[T any](fn func() T) protoValue[T] { return protoValue[T]{fn: fn} }
func protoSig[T any](s *Signal[T]) protoValue[T] { return protoValue[T]{fn: s.Get} }

// protoMergedValue is required for styles/classes that compose a static base
// with a dynamic delta rather than replacing the static value.
type protoMergedValue[T any] struct {
	base T
	dyn  func() T
}

func protoBase[T any](v T) protoMergedValue[T]        { return protoMergedValue[T]{base: v} }
func protoDyn[T any](fn func() T) protoMergedValue[T] { return protoMergedValue[T]{dyn: fn} }
func protoMerge[T any](v T, fn func() T) protoMergedValue[T] {
	return protoMergedValue[T]{base: v, dyn: fn}
}

type protoTextValue struct {
	Class   protoMergedValue[string]
	Content protoValue[string]
	Style   protoMergedValue[Style]
	Label   protoValue[string]
	Hint    protoValue[string]
	TestID  protoValue[string]
}

type protoViewValue struct {
	Class    protoMergedValue[string]
	Style    protoMergedValue[Style]
	Label    protoValue[string]
	Hint     protoValue[string]
	TestID   protoValue[string]
	Children []Node
}

type protoButtonValue struct {
	Text      protoValue[string]
	Label     protoValue[string]
	BusyLabel protoValue[string]
	Style     protoMergedValue[Style]
	Disabled  protoValue[bool]
	Busy      protoValue[bool]
	TestID    protoValue[string]
	OnPress   func()
}

func (p protoTextValue) mountIn(t *Tree, cx *Scope, parent *node) {
	t.mountText(cx, parent, Text{
		Class:       p.Class.base,
		ClassFunc:   p.Class.dyn,
		Content:     p.Content.static,
		ContentFunc: p.Content.fn,
		Style:       p.Style.base,
		StyleFunc:   p.Style.dyn,
		Label:       p.Label.static,
		LabelFunc:   p.Label.fn,
		Hint:        p.Hint.static,
		HintFunc:    p.Hint.fn,
		TestID:      p.TestID.static,
		TestIDFunc:  p.TestID.fn,
	})
}

func (p protoTextValue) Render(*Scope) Node { return p }

func (p protoViewValue) mountIn(t *Tree, cx *Scope, parent *node) {
	t.mountView(cx, parent, View{
		Class:      p.Class.base,
		ClassFunc:  p.Class.dyn,
		Style:      p.Style.base,
		StyleFunc:  p.Style.dyn,
		Label:      p.Label.static,
		LabelFunc:  p.Label.fn,
		Hint:       p.Hint.static,
		HintFunc:   p.Hint.fn,
		TestID:     p.TestID.static,
		TestIDFunc: p.TestID.fn,
		Children:   p.Children,
	})
}

func (p protoViewValue) Render(*Scope) Node { return p }

func (p protoButtonValue) Render(*Scope) Node {
	lbl := p.Label
	if lbl.fn == nil && lbl.static == "" {
		lbl = p.Text
	}
	return View{
		Style:      p.Style.base,
		StyleFunc:  p.Style.dyn,
		Label:      lbl.static,
		LabelFunc:  lbl.fn,
		Disabled:   p.Disabled.fn,
		Busy:       p.Busy.fn,
		TestID:     p.TestID.static,
		TestIDFunc: p.TestID.fn,
		Children:   []Node{Text{Content: p.Text.static, ContentFunc: p.Text.fn}},
	}
}

// ---------------------------------------------------------------------------
// Candidate C: Prop[T] interface (Const[T] / Func[T] / *Signal[T])
// ---------------------------------------------------------------------------

type protoProp[T any] interface {
	protoPropKind() uint8 // 0 = static, 1 = dynamic
	protoRead() T
}

type protoPropConst[T any] struct{ v T }

func (c protoPropConst[T]) protoPropKind() uint8 { return 0 }
func (c protoPropConst[T]) protoRead() T         { return c.v }

type protoPropFunc[T any] func() T

func (f protoPropFunc[T]) protoPropKind() uint8 { return 1 }
func (f protoPropFunc[T]) protoRead() T         { return f() }

// protoPropSignal simulates *Signal[T] implementing Prop[T] directly:
// allocated once when the signal is created, passed to components as an
// interface pointer without allocating a closure.
type protoPropSignal[T any] struct{ s *Signal[T] }

func (p *protoPropSignal[T]) protoPropKind() uint8 { return 1 }
func (p *protoPropSignal[T]) protoRead() T         { return p.s.Get() }

func pConst[T any](v T) protoProp[T]        { return protoPropConst[T]{v: v} }
func pFunc[T any](fn func() T) protoProp[T] { return protoPropFunc[T](fn) }

// protoStyleProp supports static-base + dynamic-delta merging under Prop[Style].
type protoPropMerged[T any] struct {
	base T
	dyn  protoProp[T]
}

func (m protoPropMerged[T]) protoPropKind() uint8 { return 2 }
func (m protoPropMerged[T]) protoRead() T         { return m.base }

func unpackProp[T any](p protoProp[T]) (T, func() T) {
	var zero T
	if p == nil {
		return zero, nil
	}
	switch v := p.(type) {
	case protoPropConst[T]:
		return v.v, nil
	case protoPropFunc[T]:
		return zero, v
	case *protoPropSignal[T]:
		return zero, v.s.Get
	case protoPropMerged[T]:
		_, fn := unpackProp(v.dyn)
		return v.base, fn
	default:
		if p.protoPropKind() == 0 {
			return p.protoRead(), nil
		}
		return zero, p.protoRead
	}
}

type protoTextProp struct {
	Class   protoProp[string]
	Content protoProp[string]
	Style   protoProp[Style]
	Label   protoProp[string]
	Hint    protoProp[string]
	TestID  protoProp[string]
}

type protoViewProp struct {
	Class    protoProp[string]
	Style    protoProp[Style]
	Label    protoProp[string]
	Hint     protoProp[string]
	TestID   protoProp[string]
	Children []Node
}

type protoButtonProp struct {
	Text      protoProp[string]
	Label     protoProp[string]
	BusyLabel protoProp[string]
	Style     protoProp[Style]
	Disabled  protoProp[bool]
	Busy      protoProp[bool]
	TestID    protoProp[string]
	OnPress   func()
}

func (p protoTextProp) mountIn(t *Tree, cx *Scope, parent *node) {
	cls, clsFn := unpackProp(p.Class)
	cnt, cntFn := unpackProp(p.Content)
	sty, styFn := unpackProp(p.Style)
	lbl, lblFn := unpackProp(p.Label)
	hnt, hntFn := unpackProp(p.Hint)
	tid, tidFn := unpackProp(p.TestID)
	t.mountText(cx, parent, Text{
		Class:       cls,
		ClassFunc:   clsFn,
		Content:     cnt,
		ContentFunc: cntFn,
		Style:       sty,
		StyleFunc:   styFn,
		Label:       lbl,
		LabelFunc:   lblFn,
		Hint:        hnt,
		HintFunc:    hntFn,
		TestID:      tid,
		TestIDFunc:  tidFn,
	})
}

func (p protoTextProp) Render(*Scope) Node { return p }

func (p protoViewProp) mountIn(t *Tree, cx *Scope, parent *node) {
	cls, clsFn := unpackProp(p.Class)
	sty, styFn := unpackProp(p.Style)
	lbl, lblFn := unpackProp(p.Label)
	hnt, hntFn := unpackProp(p.Hint)
	tid, tidFn := unpackProp(p.TestID)
	t.mountView(cx, parent, View{
		Class:      cls,
		ClassFunc:  clsFn,
		Style:      sty,
		StyleFunc:  styFn,
		Label:      lbl,
		LabelFunc:  lblFn,
		Hint:       hnt,
		HintFunc:   hntFn,
		TestID:     tid,
		TestIDFunc: tidFn,
		Children:   p.Children,
	})
}

func (p protoViewProp) Render(*Scope) Node { return p }

func (p protoButtonProp) Render(*Scope) Node {
	txt, txtFn := unpackProp(p.Text)
	lbl, lblFn := unpackProp(p.Label)
	if lbl == "" && lblFn == nil {
		lbl, lblFn = txt, txtFn
	}
	sty, styFn := unpackProp(p.Style)
	_, disFn := unpackProp(p.Disabled)
	_, busyFn := unpackProp(p.Busy)
	tid, tidFn := unpackProp(p.TestID)
	return View{
		Style:      sty,
		StyleFunc:  styFn,
		Label:      lbl,
		LabelFunc:  lblFn,
		Disabled:   disFn,
		Busy:       busyFn,
		TestID:     tid,
		TestIDFunc: tidFn,
		Children:   []Node{Text{Content: txt, ContentFunc: txtFn}},
	}
}

// ---------------------------------------------------------------------------
// Candidate D1: Typed Functional Options
// ---------------------------------------------------------------------------

type protoTextOpt func(*Text)
type protoViewOpt func(*View)

func optTextContent(s string) protoTextOpt {
	return func(t *Text) { t.Content = s; t.ContentFunc = nil }
}
func optTextContentFunc(fn func() string) protoTextOpt {
	return func(t *Text) { t.Content = ""; t.ContentFunc = fn }
}
func optTextStyle(s Style) protoTextOpt             { return func(t *Text) { t.Style = s } }
func optTextStyleFunc(fn func() Style) protoTextOpt { return func(t *Text) { t.StyleFunc = fn } }
func optTextLabel(s string) protoTextOpt            { return func(t *Text) { t.Label = s; t.LabelFunc = nil } }
func optTextTestID(s string) protoTextOpt           { return func(t *Text) { t.TestID = s; t.TestIDFunc = nil } }

func newProtoTextOpts(opts ...protoTextOpt) Text {
	var t Text
	for _, opt := range opts {
		opt(&t)
	}
	return t
}

func optViewStyle(s Style) protoViewOpt             { return func(v *View) { v.Style = s } }
func optViewStyleFunc(fn func() Style) protoViewOpt { return func(v *View) { v.StyleFunc = fn } }
func optViewChildren(kids ...Node) protoViewOpt     { return func(v *View) { v.Children = kids } }
func optViewTestID(s string) protoViewOpt           { return func(v *View) { v.TestID = s; v.TestIDFunc = nil } }

func newProtoViewOpts(opts ...protoViewOpt) View {
	var v View
	for _, opt := range opts {
		opt(&v)
	}
	return v
}

// ---------------------------------------------------------------------------
// Candidate D2: Fluent Builder (pointer receiver & value receiver)
// ---------------------------------------------------------------------------

type protoTextPtrBuilder struct{ t Text }

func buildTextPtr() *protoTextPtrBuilder { return &protoTextPtrBuilder{} }
func (b *protoTextPtrBuilder) Content(s string) *protoTextPtrBuilder {
	b.t.Content = s
	b.t.ContentFunc = nil
	return b
}
func (b *protoTextPtrBuilder) ContentFunc(fn func() string) *protoTextPtrBuilder {
	b.t.Content = ""
	b.t.ContentFunc = fn
	return b
}
func (b *protoTextPtrBuilder) Style(s Style) *protoTextPtrBuilder { b.t.Style = s; return b }
func (b *protoTextPtrBuilder) StyleFunc(fn func() Style) *protoTextPtrBuilder {
	b.t.StyleFunc = fn
	return b
}
func (b *protoTextPtrBuilder) Label(s string) *protoTextPtrBuilder  { b.t.Label = s; return b }
func (b *protoTextPtrBuilder) TestID(s string) *protoTextPtrBuilder { b.t.TestID = s; return b }
func (b *protoTextPtrBuilder) Build() Text                          { return b.t }

type protoTextValBuilder struct{ t Text }

func buildTextVal() protoTextValBuilder { return protoTextValBuilder{} }
func (b protoTextValBuilder) Content(s string) protoTextValBuilder {
	b.t.Content = s
	b.t.ContentFunc = nil
	return b
}
func (b protoTextValBuilder) Style(s Style) protoTextValBuilder   { b.t.Style = s; return b }
func (b protoTextValBuilder) Label(s string) protoTextValBuilder  { b.t.Label = s; return b }
func (b protoTextValBuilder) TestID(s string) protoTextValBuilder { b.t.TestID = s; return b }
func (b protoTextValBuilder) Build() Text                         { return b.t }

// ---------------------------------------------------------------------------
// Direct reactive-binding sink (isolates pure prop-binding & signal-update
// cost from full Tree layout/commit overhead)
// ---------------------------------------------------------------------------

type protoSink struct {
	content     string
	baseStyle   Style
	dynStyle    Style
	hasDynStyle bool
	contentRuns int
	styleRuns   int
}

func bindSinkTwin(cx *Scope, sink *protoSink, p *protoTextTwin) {
	if p.Content != "" && p.ContentFunc != nil {
		panic("both Content and ContentFunc set")
	}
	sink.baseStyle = p.Style
	if p.ContentFunc != nil {
		fn := p.ContentFunc
		cx.renderEffect(func() {
			sink.content = fn()
			sink.contentRuns++
		})
	} else {
		sink.content = p.Content
	}
	if p.StyleFunc != nil {
		fn := p.StyleFunc
		cx.renderEffect(func() {
			sink.dynStyle = fn()
			sink.hasDynStyle = true
			sink.styleRuns++
		})
	}
}

func bindSinkValue(cx *Scope, sink *protoSink, p *protoTextValue) {
	sink.baseStyle = p.Style.base
	if p.Content.fn != nil {
		fn := p.Content.fn
		cx.renderEffect(func() {
			sink.content = fn()
			sink.contentRuns++
		})
	} else {
		sink.content = p.Content.static
	}
	if p.Style.dyn != nil {
		fn := p.Style.dyn
		cx.renderEffect(func() {
			sink.dynStyle = fn()
			sink.hasDynStyle = true
			sink.styleRuns++
		})
	}
}

// bindSinkProp consumes Prop[T] directly in renderEffect without converting
// *protoPropSignal to a method-value closure, giving Prop[T] its best-case
// zero-closure signal path.
func bindSinkProp(cx *Scope, sink *protoSink, p *protoTextProp) {
	if p.Content != nil {
		switch v := p.Content.(type) {
		case protoPropConst[string]:
			sink.content = v.v
		case *protoPropSignal[string]:
			sig := v.s
			cx.renderEffect(func() {
				sink.content = sig.Get()
				sink.contentRuns++
			})
		case protoPropFunc[string]:
			fn := v
			cx.renderEffect(func() {
				sink.content = fn()
				sink.contentRuns++
			})
		}
	}
	if p.Style != nil {
		switch v := p.Style.(type) {
		case protoPropConst[Style]:
			sink.baseStyle = v.v
		case protoPropMerged[Style]:
			sink.baseStyle = v.base
			if v.dyn != nil {
				switch d := v.dyn.(type) {
				case *protoPropSignal[Style]:
					sig := d.s
					cx.renderEffect(func() {
						sink.dynStyle = sig.Get()
						sink.hasDynStyle = true
						sink.styleRuns++
					})
				case protoPropFunc[Style]:
					fn := d
					cx.renderEffect(func() {
						sink.dynStyle = fn()
						sink.hasDynStyle = true
						sink.styleRuns++
					})
				}
			}
		case *protoPropSignal[Style]:
			sig := v.s
			cx.renderEffect(func() {
				sink.dynStyle = sig.Get()
				sink.hasDynStyle = true
				sink.styleRuns++
			})
		case protoPropFunc[Style]:
			fn := v
			cx.renderEffect(func() {
				sink.dynStyle = fn()
				sink.hasDynStyle = true
				sink.styleRuns++
			})
		}
	}
}

// ---------------------------------------------------------------------------
// Correctness, Struct-Size & Fine-Grained Reactivity Verification Tests
// ---------------------------------------------------------------------------

func TestReactivePropsPrototype(t *testing.T) {
	t.Run("StructSizes", func(t *testing.T) {
		t.Logf("Real core types:")
		t.Logf("  sizeof(Style)            = %d B", unsafe.Sizeof(Style{}))
		t.Logf("  sizeof(View)             = %d B", unsafe.Sizeof(View{}))
		t.Logf("  sizeof(Text)             = %d B", unsafe.Sizeof(Text{}))
		t.Logf("Single string prop representation:")
		t.Logf("  Twin (string + func())   = %d B", unsafe.Sizeof(struct {
			s string
			f func() string
		}{}))
		t.Logf("  Value[string]            = %d B", unsafe.Sizeof(protoValue[string]{}))
		t.Logf("  Prop[string] (interface) = %d B (plus heap boxing of non-zero Const)", unsafe.Sizeof(protoProp[string](nil)))
		t.Logf("Single Style prop representation:")
		t.Logf("  Twin (Style + func())    = %d B", unsafe.Sizeof(struct {
			s Style
			f func() Style
		}{}))
		t.Logf("  MergedValue[Style]       = %d B", unsafe.Sizeof(protoMergedValue[Style]{}))
		t.Logf("  Prop[Style] (interface)  = %d B (plus %d B heap box per static Style!)", unsafe.Sizeof(protoProp[Style](nil)), unsafe.Sizeof(protoPropConst[Style]{}))
		t.Logf("Prototype Text structs (6 props: Class, Content, Style, Label, Hint, TestID):")
		t.Logf("  protoTextTwin            = %d B (12 fields)", unsafe.Sizeof(protoTextTwin{}))
		t.Logf("  protoTextValue           = %d B (6 fields)", unsafe.Sizeof(protoTextValue{}))
		t.Logf("  protoTextProp            = %d B (6 interface fields)", unsafe.Sizeof(protoTextProp{}))
		t.Logf("Prototype View structs (5 props + Children):")
		t.Logf("  protoViewTwin            = %d B (11 fields)", unsafe.Sizeof(protoViewTwin{}))
		t.Logf("  protoViewValue           = %d B (6 fields)", unsafe.Sizeof(protoViewValue{}))
		t.Logf("  protoViewProp            = %d B (6 fields)", unsafe.Sizeof(protoViewProp{}))
		t.Logf("Prototype Button structs (7 props + OnPress):")
		t.Logf("  protoButtonTwin          = %d B (12 fields)", unsafe.Sizeof(protoButtonTwin{}))
		t.Logf("  protoButtonValue         = %d B (8 fields)", unsafe.Sizeof(protoButtonValue{}))
		t.Logf("  protoButtonProp          = %d B (8 fields)", unsafe.Sizeof(protoButtonProp{}))

		// Sanity assertions on layout invariants.
		if got, want := unsafe.Sizeof(protoValue[string]{}), unsafe.Sizeof(struct {
			s string
			f func() string
		}{}); got != want {
			t.Fatalf("Value[string] size = %d, want %d", got, want)
		}
		if unsafe.Sizeof(protoTextProp{}) >= unsafe.Sizeof(protoTextTwin{}) {
			t.Fatalf("expected interface-based protoTextProp (%d B) to be smaller on stack than protoTextTwin (%d B)",
				unsafe.Sizeof(protoTextProp{}), unsafe.Sizeof(protoTextTwin{}))
		}
	})

	t.Run("FineGrainedReactivityAndDisposal", func(t *testing.T) {
		type candidate struct {
			name string
			bind func(cx *Scope, sink *protoSink, textSig *Signal[string], colorSig *Signal[Color], staticBase Style)
		}
		candidates := []candidate{
			{
				name: "Baseline_Twin",
				bind: func(cx *Scope, sink *protoSink, textSig *Signal[string], colorSig *Signal[Color], staticBase Style) {
					p := protoTextTwin{
						ContentFunc: textSig.Get,
						Style:       staticBase,
						StyleFunc:   func() Style { return Style{Color: colorSig.Get()} },
					}
					bindSinkTwin(cx, sink, &p)
				},
			},
			{
				name: "Value_Struct",
				bind: func(cx *Scope, sink *protoSink, textSig *Signal[string], colorSig *Signal[Color], staticBase Style) {
					p := protoTextValue{
						Content: protoSig(textSig),
						Style:   protoMerge(staticBase, func() Style { return Style{Color: colorSig.Get()} }),
					}
					bindSinkValue(cx, sink, &p)
				},
			},
			{
				name: "Prop_Interface",
				bind: func(cx *Scope, sink *protoSink, textSig *Signal[string], colorSig *Signal[Color], staticBase Style) {
					sigProp := &protoPropSignal[string]{s: textSig}
					p := protoTextProp{
						Content: sigProp,
						Style: protoPropMerged[Style]{
							base: staticBase,
							dyn:  pFunc(func() Style { return Style{Color: colorSig.Get()} }),
						},
					}
					bindSinkProp(cx, sink, &p)
				},
			},
			{
				name: "Option_Builder",
				bind: func(cx *Scope, sink *protoSink, textSig *Signal[string], colorSig *Signal[Color], staticBase Style) {
					txt := newProtoTextOpts(
						optTextContentFunc(textSig.Get),
						optTextStyle(staticBase),
						optTextStyleFunc(func() Style { return Style{Color: colorSig.Get()} }),
					)
					p := protoTextTwin{
						Content:     txt.Content,
						ContentFunc: txt.ContentFunc,
						Style:       txt.Style,
						StyleFunc:   txt.StyleFunc,
					}
					bindSinkTwin(cx, sink, &p)
				},
			},
		}

		baseStyle := Style{FontSize: 14, Padding: All(8)}
		for _, tc := range candidates {
			t.Run(tc.name, func(t *testing.T) {
				root := NewRoot(RootOptions{Post: func(func()) {}, Clock: NewManualClock(time.Unix(0, 0)), RequestFrame: func() {}})
				child := root.Child()
				textSig := NewSignal(root, "initial")
				colorSig := NewSignal(root, RGB(0x112233))
				var sink protoSink

				tc.bind(child, &sink, textSig, colorSig, baseStyle)

				if sink.content != "initial" || sink.contentRuns != 1 || sink.styleRuns != 1 {
					t.Fatalf("after mount: content=%q contentRuns=%d styleRuns=%d", sink.content, sink.contentRuns, sink.styleRuns)
				}
				if sink.baseStyle.FontSize != 14 || sink.dynStyle.Color != RGB(0x112233) {
					t.Fatalf("after mount: base=%v dyn=%v", sink.baseStyle.FontSize, sink.dynStyle.Color)
				}

				// Updating textSig must ONLY re-run content effect, not style effect.
				textSig.Set("updated")
				if sink.content != "updated" || sink.contentRuns != 2 || sink.styleRuns != 1 {
					t.Fatalf("after textSig.Set: content=%q contentRuns=%d styleRuns=%d (want 2, 1)",
						sink.content, sink.contentRuns, sink.styleRuns)
				}

				// Updating colorSig must ONLY re-run style effect, preserving static baseStyle.
				colorSig.Set(RGB(0x445566))
				if sink.dynStyle.Color != RGB(0x445566) || sink.baseStyle.FontSize != 14 || sink.contentRuns != 2 || sink.styleRuns != 2 {
					t.Fatalf("after colorSig.Set: color=%v base=%v contentRuns=%d styleRuns=%d",
						sink.dynStyle.Color, sink.baseStyle.FontSize, sink.contentRuns, sink.styleRuns)
				}

				// Disposing child scope must stop both effects.
				child.Dispose()
				textSig.Set("after-dispose")
				colorSig.Set(RGB(0x778899))
				if sink.contentRuns != 2 || sink.styleRuns != 2 {
					t.Fatalf("effects ran after dispose: contentRuns=%d styleRuns=%d", sink.contentRuns, sink.styleRuns)
				}
				root.Dispose()
			})
		}
	})

	t.Run("EndToEndTreeMountAllCandidates", func(t *testing.T) {
		baseStyle := Style{FontSize: 14}
		for _, name := range []string{"Baseline", "Value", "Prop", "Options", "Builder"} {
			t.Run(name, func(t *testing.T) {
				var count *Signal[int]
				h := newHost(t, Size{Width: 300, Height: 200}, func(cx *Scope) Node {
					count = NewSignal(cx, 1)
					countText := func() string { return fmt.Sprintf("Count: %d", count.Get()) }
					switch name {
					case "Baseline":
						return protoViewTwin{
							Style: Style{Direction: Row, Gap: 8},
							Children: []Node{
								protoTextTwin{Content: "Static", Style: baseStyle, TestID: "static"},
								protoTextTwin{ContentFunc: countText, Style: baseStyle, StyleFunc: func() Style {
									return Style{Color: RGB(uint32(count.Get()))}
								}, TestID: "dyn"},
							},
						}
					case "Value":
						return protoViewValue{
							Style: protoBase(Style{Direction: Row, Gap: 8}),
							Children: []Node{
								protoTextValue{Content: protoConst("Static"), Style: protoBase(baseStyle), TestID: protoConst("static")},
								protoTextValue{Content: protoBind(countText), Style: protoMerge(baseStyle, func() Style {
									return Style{Color: RGB(uint32(count.Get()))}
								}), TestID: protoConst("dyn")},
							},
						}
					case "Prop":
						return protoViewProp{
							Style: pConst(Style{Direction: Row, Gap: 8}),
							Children: []Node{
								protoTextProp{Content: pConst("Static"), Style: pConst(baseStyle), TestID: pConst("static")},
								protoTextProp{Content: pFunc(countText), Style: protoPropMerged[Style]{
									base: baseStyle,
									dyn:  pFunc(func() Style { return Style{Color: RGB(uint32(count.Get()))} }),
								}, TestID: pConst("dyn")},
							},
						}
					case "Options":
						return newProtoViewOpts(
							optViewStyle(Style{Direction: Row, Gap: 8}),
							optViewChildren(
								newProtoTextOpts(optTextContent("Static"), optTextStyle(baseStyle), optTextTestID("static")),
								newProtoTextOpts(optTextContentFunc(countText), optTextStyle(baseStyle), optTextStyleFunc(func() Style {
									return Style{Color: RGB(uint32(count.Get()))}
								}), optTextTestID("dyn")),
							),
						)
					case "Builder":
						return View{
							Style: Style{Direction: Row, Gap: 8},
							Children: []Node{
								buildTextPtr().Content("Static").Style(baseStyle).TestID("static").Build(),
								buildTextPtr().ContentFunc(countText).Style(baseStyle).StyleFunc(func() Style {
									return Style{Color: RGB(uint32(count.Get()))}
								}).TestID("dyn").Build(),
							},
						}
					}
					return nil
				})
				h.commit()
				if got := h.find("static").text.content; got != "Static" {
					t.Fatalf("static content = %q, want Static", got)
				}
				if got := h.find("dyn").text.content; got != "Count: 1" {
					t.Fatalf("dyn content = %q, want Count: 1", got)
				}
				count.Set(2)
				h.commit()
				if got := h.find("dyn").text.content; got != "Count: 2" {
					t.Fatalf("dyn content after tick = %q, want Count: 2", got)
				}
			})
		}
	})
}

// ---------------------------------------------------------------------------
// Benchmarks: Mount Static, Mount Dynamic, Signal Updates, Style Merge
// ---------------------------------------------------------------------------

// BenchmarkReactivePropsConstructStatic measures constructing 100 static Text
// elements and storing them into []Node (as every View{Children: []Node{...}}
// does in real NSGo apps, where ~78% of prop assignments are static).
func BenchmarkReactivePropsConstructStatic(b *testing.B) {
	const n = 100
	style := Style{FontSize: 14, Padding: All(8), Background: RGB(0xf4f4f5), CornerRadius: 6}
	labels := make([]string, n)
	for i := range labels {
		labels[i] = "Row " + strconv.Itoa(i)
	}

	b.Run("Baseline_TwinFields", func(b *testing.B) {
		b.ReportAllocs()
		var out []Node
		for range b.N {
			kids := make([]Node, n)
			for i := range n {
				kids[i] = protoTextTwin{Content: labels[i], Style: style, TestID: labels[i]}
			}
			out = kids
		}
		_ = out
		b.ReportMetric(float64(unsafe.Sizeof(protoTextTwin{})), "struct-B")
	})

	b.Run("Baseline_RealText", func(b *testing.B) {
		b.ReportAllocs()
		var out []Node
		for range b.N {
			kids := make([]Node, n)
			for i := range n {
				kids[i] = Text{Content: labels[i], Style: style, TestID: labels[i]}
			}
			out = kids
		}
		_ = out
		b.ReportMetric(float64(unsafe.Sizeof(Text{})), "struct-B")
		b.ReportMetric(float64(unsafe.Sizeof(Style{})), "style-B")
	})

	b.Run("Value_GenericStruct", func(b *testing.B) {
		b.ReportAllocs()
		var out []Node
		for range b.N {
			kids := make([]Node, n)
			for i := range n {
				kids[i] = protoTextValue{
					Content: protoConst(labels[i]),
					Style:   protoBase(style),
					TestID:  protoConst(labels[i]),
				}
			}
			out = kids
		}
		_ = out
		b.ReportMetric(float64(unsafe.Sizeof(protoTextValue{})), "struct-B")
	})

	b.Run("Prop_Interface", func(b *testing.B) {
		b.ReportAllocs()
		var out []Node
		for range b.N {
			kids := make([]Node, n)
			for i := range n {
				kids[i] = protoTextProp{
					Content: pConst(labels[i]),
					Style:   pConst(style),
					TestID:  pConst(labels[i]),
				}
			}
			out = kids
		}
		_ = out
		b.ReportMetric(float64(unsafe.Sizeof(protoTextProp{})), "struct-B")
	})

	b.Run("Option_Functional", func(b *testing.B) {
		b.ReportAllocs()
		var out []Node
		for range b.N {
			kids := make([]Node, n)
			for i := range n {
				kids[i] = newProtoTextOpts(
					optTextContent(labels[i]),
					optTextStyle(style),
					optTextTestID(labels[i]),
				)
			}
			out = kids
		}
		_ = out
		b.ReportMetric(float64(unsafe.Sizeof(Text{})), "struct-B")
	})

	b.Run("Builder_Pointer", func(b *testing.B) {
		b.ReportAllocs()
		var out []Node
		for range b.N {
			kids := make([]Node, n)
			for i := range n {
				kids[i] = buildTextPtr().Content(labels[i]).Style(style).TestID(labels[i]).Build()
			}
			out = kids
		}
		_ = out
		b.ReportMetric(float64(unsafe.Sizeof(protoTextPtrBuilder{})), "struct-B")
	})

	b.Run("Builder_Value", func(b *testing.B) {
		b.ReportAllocs()
		var out []Node
		for range b.N {
			kids := make([]Node, n)
			for i := range n {
				kids[i] = buildTextVal().Content(labels[i]).Style(style).TestID(labels[i]).Build()
			}
			out = kids
		}
		_ = out
		b.ReportMetric(float64(unsafe.Sizeof(protoTextValBuilder{})), "struct-B")
	})
}

// BenchmarkReactivePropsBindMount isolates mounting & binding 100 elements
// (static and dynamic) onto the real core reactive graph (Scope + renderEffect).
func BenchmarkReactivePropsBindMount(b *testing.B) {
	const n = 100
	baseStyle := Style{FontSize: 14, Padding: All(8)}
	labels := make([]string, n)
	for i := range labels {
		labels[i] = "Row " + strconv.Itoa(i)
	}

	b.Run("Static100/Baseline_TwinFields", func(b *testing.B) {
		root := NewRoot(RootOptions{Post: func(func()) {}, Clock: NewManualClock(time.Unix(0, 0)), RequestFrame: func() {}})
		defer root.Dispose()
		sinks := make([]protoSink, n)
		b.ReportAllocs()
		b.ResetTimer()
		for range b.N {
			child := root.Child()
			for i := range n {
				p := protoTextTwin{Content: labels[i], Style: baseStyle, TestID: labels[i]}
				bindSinkTwin(child, &sinks[i], &p)
			}
			child.Dispose()
		}
	})

	b.Run("Static100/Baseline_WithReflectCheckTwins", func(b *testing.B) {
		root := NewRoot(RootOptions{Post: func(func()) {}, Clock: NewManualClock(time.Unix(0, 0)), RequestFrame: func() {}})
		defer root.Dispose()
		tree := NewTree(root, ApproxTextEngine{})
		sinks := make([]protoSink, n)
		// Warm type cache once, matching steady-state app behavior.
		tree.checkTwins(Text{})
		b.ReportAllocs()
		b.ResetTimer()
		for range b.N {
			child := root.Child()
			for i := range n {
				el := Text{Content: labels[i], Style: baseStyle, TestID: labels[i]}
				tree.checkTwins(el)
				p := protoTextTwin{Content: el.Content, Style: el.Style, TestID: el.TestID}
				bindSinkTwin(child, &sinks[i], &p)
			}
			child.Dispose()
		}
	})

	b.Run("Static100/Value_GenericStruct", func(b *testing.B) {
		root := NewRoot(RootOptions{Post: func(func()) {}, Clock: NewManualClock(time.Unix(0, 0)), RequestFrame: func() {}})
		defer root.Dispose()
		sinks := make([]protoSink, n)
		b.ReportAllocs()
		b.ResetTimer()
		for range b.N {
			child := root.Child()
			for i := range n {
				p := protoTextValue{Content: protoConst(labels[i]), Style: protoBase(baseStyle), TestID: protoConst(labels[i])}
				bindSinkValue(child, &sinks[i], &p)
			}
			child.Dispose()
		}
	})

	b.Run("Static100/Prop_Interface", func(b *testing.B) {
		root := NewRoot(RootOptions{Post: func(func()) {}, Clock: NewManualClock(time.Unix(0, 0)), RequestFrame: func() {}})
		defer root.Dispose()
		sinks := make([]protoSink, n)
		b.ReportAllocs()
		b.ResetTimer()
		for range b.N {
			child := root.Child()
			for i := range n {
				p := protoTextProp{Content: pConst(labels[i]), Style: pConst(baseStyle), TestID: pConst(labels[i])}
				bindSinkProp(child, &sinks[i], &p)
			}
			child.Dispose()
		}
	})

	b.Run("Dynamic100_DirectSignal/Baseline_TwinFields", func(b *testing.B) {
		root := NewRoot(RootOptions{Post: func(func()) {}, Clock: NewManualClock(time.Unix(0, 0)), RequestFrame: func() {}})
		defer root.Dispose()
		sig := NewSignal(root, "hello")
		sinks := make([]protoSink, n)
		b.ReportAllocs()
		b.ResetTimer()
		for range b.N {
			child := root.Child()
			for i := range n {
				p := protoTextTwin{ContentFunc: sig.Get, Style: baseStyle}
				bindSinkTwin(child, &sinks[i], &p)
			}
			child.Dispose()
		}
	})

	b.Run("Dynamic100_DirectSignal/Value_GenericStruct", func(b *testing.B) {
		root := NewRoot(RootOptions{Post: func(func()) {}, Clock: NewManualClock(time.Unix(0, 0)), RequestFrame: func() {}})
		defer root.Dispose()
		sig := NewSignal(root, "hello")
		sinks := make([]protoSink, n)
		b.ReportAllocs()
		b.ResetTimer()
		for range b.N {
			child := root.Child()
			for i := range n {
				p := protoTextValue{Content: protoSig(sig), Style: protoBase(baseStyle)}
				bindSinkValue(child, &sinks[i], &p)
			}
			child.Dispose()
		}
	})

	b.Run("Dynamic100_DirectSignal/Prop_Interface", func(b *testing.B) {
		root := NewRoot(RootOptions{Post: func(func()) {}, Clock: NewManualClock(time.Unix(0, 0)), RequestFrame: func() {}})
		defer root.Dispose()
		sig := NewSignal(root, "hello")
		sigProp := &protoPropSignal[string]{s: sig}
		sinks := make([]protoSink, n)
		b.ReportAllocs()
		b.ResetTimer()
		for range b.N {
			child := root.Child()
			for i := range n {
				p := protoTextProp{Content: sigProp, Style: pConst(baseStyle)}
				bindSinkProp(child, &sinks[i], &p)
			}
			child.Dispose()
		}
	})
}

// BenchmarkReactivePropsSignalUpdate measures steady-state reactive signal
// updates (hot path) across all four approaches, both isolated (pure reactive
// graph) and end-to-end (full Tree.Commit).
func BenchmarkReactivePropsSignalUpdate(b *testing.B) {
	baseStyle := Style{FontSize: 14, Padding: All(8)}
	vals := [2]string{"tick-a", "tick-b"}
	colors := [2]Color{RGB(0x2563eb), RGB(0xdc2626)}

	b.Run("Isolated_DirectSignal/Baseline_TwinFields", func(b *testing.B) {
		root := NewRoot(RootOptions{Post: func(func()) {}, Clock: NewManualClock(time.Unix(0, 0)), RequestFrame: func() {}})
		defer root.Dispose()
		sig := NewSignal(root, vals[0])
		var sink protoSink
		p := protoTextTwin{ContentFunc: sig.Get, Style: baseStyle}
		bindSinkTwin(root, &sink, &p)
		b.ReportAllocs()
		b.ResetTimer()
		for i := range b.N {
			sig.Set(vals[i&1])
		}
	})

	b.Run("Isolated_DirectSignal/Value_GenericStruct", func(b *testing.B) {
		root := NewRoot(RootOptions{Post: func(func()) {}, Clock: NewManualClock(time.Unix(0, 0)), RequestFrame: func() {}})
		defer root.Dispose()
		sig := NewSignal(root, vals[0])
		var sink protoSink
		p := protoTextValue{Content: protoSig(sig), Style: protoBase(baseStyle)}
		bindSinkValue(root, &sink, &p)
		b.ReportAllocs()
		b.ResetTimer()
		for i := range b.N {
			sig.Set(vals[i&1])
		}
	})

	b.Run("Isolated_DirectSignal/Prop_Interface", func(b *testing.B) {
		root := NewRoot(RootOptions{Post: func(func()) {}, Clock: NewManualClock(time.Unix(0, 0)), RequestFrame: func() {}})
		defer root.Dispose()
		sig := NewSignal(root, vals[0])
		sigProp := &protoPropSignal[string]{s: sig}
		var sink protoSink
		p := protoTextProp{Content: sigProp, Style: pConst(baseStyle)}
		bindSinkProp(root, &sink, &p)
		b.ReportAllocs()
		b.ResetTimer()
		for i := range b.N {
			sig.Set(vals[i&1])
		}
	})

	// End-to-end Tree.Commit benchmark comparing Style+StyleFunc delta merge
	// against a unified single-prop StyleFunc that rebuilds the whole Style on
	// every tick (what a mutually-exclusive Value[Style]/Prop[Style] forces).
	b.Run("EndToEnd_StyleMerge_vs_FullRebuild/DeltaMerge_StylePlusStyleFunc", func(b *testing.B) {
		var colorSig *Signal[Color]
		tree := benchTree(b, Size{Width: 400, Height: 800}, func(cx *Scope) Node {
			colorSig = NewSignal(cx, colors[0])
			kids := make([]Node, 40)
			for i := range kids {
				kids[i] = Text{
					Content: "Price 100.00",
					Style: Style{
						FontSize: 14, Padding: All(8), Background: RGB(0xf4f4f5),
						CornerRadius: 6, BorderWidth: 1, BorderColor: RGB(0xe4e4e7),
					},
					StyleFunc: func() Style {
						return Style{Color: colorSig.Get()}
					},
				}
			}
			return View{Children: kids}
		})
		commitEach(b, tree, func(i int) { colorSig.Set(colors[i&1]) })
	})

	b.Run("EndToEnd_StyleMerge_vs_FullRebuild/SingleProp_FullStyleRebuild", func(b *testing.B) {
		var colorSig *Signal[Color]
		tree := benchTree(b, Size{Width: 400, Height: 800}, func(cx *Scope) Node {
			colorSig = NewSignal(cx, colors[0])
			kids := make([]Node, 40)
			for i := range kids {
				kids[i] = Text{
					Content: "Price 100.00",
					StyleFunc: func() Style {
						return Style{
							FontSize: 14, Padding: All(8), Background: RGB(0xf4f4f5),
							CornerRadius: 6, BorderWidth: 1, BorderColor: RGB(0xe4e4e7),
							Color: colorSig.Get(),
						}
					},
				}
			}
			return View{Children: kids}
		})
		commitEach(b, tree, func(i int) { colorSig.Set(colors[i&1]) })
	})

	// End-to-end full Tree.Mount + Commit of 100 static + 20 dynamic nodes.
	// All candidates use the host mounter fast path (no extra child Scope).
	b.Run("EndToEnd_TreeMount120/Baseline_RealTextView", func(b *testing.B) {
		b.ReportAllocs()
		for range b.N {
			tree := benchTree(b, Size{Width: 400, Height: 800}, func(cx *Scope) Node {
				sig := NewSignal(cx, "live")
				kids := make([]Node, 120)
				for i := range 100 {
					kids[i] = Text{Content: "static", Style: baseStyle}
				}
				for i := 100; i < 120; i++ {
					kids[i] = Text{ContentFunc: sig.Get, Style: baseStyle}
				}
				return View{Children: kids}
			})
			tree.root.Dispose()
		}
	})

	b.Run("EndToEnd_TreeMount120/Baseline_TwinFields", func(b *testing.B) {
		b.ReportAllocs()
		for range b.N {
			tree := benchTree(b, Size{Width: 400, Height: 800}, func(cx *Scope) Node {
				sig := NewSignal(cx, "live")
				kids := make([]Node, 120)
				for i := range 100 {
					kids[i] = protoTextTwin{Content: "static", Style: baseStyle}
				}
				for i := 100; i < 120; i++ {
					kids[i] = protoTextTwin{ContentFunc: sig.Get, Style: baseStyle}
				}
				return protoViewTwin{Children: kids}
			})
			tree.root.Dispose()
		}
	})

	b.Run("EndToEnd_TreeMount120/Value_GenericStruct", func(b *testing.B) {
		b.ReportAllocs()
		for range b.N {
			tree := benchTree(b, Size{Width: 400, Height: 800}, func(cx *Scope) Node {
				sig := NewSignal(cx, "live")
				kids := make([]Node, 120)
				for i := range 100 {
					kids[i] = protoTextValue{Content: protoConst("static"), Style: protoBase(baseStyle)}
				}
				for i := 100; i < 120; i++ {
					kids[i] = protoTextValue{Content: protoSig(sig), Style: protoBase(baseStyle)}
				}
				return protoViewValue{Children: kids}
			})
			tree.root.Dispose()
		}
	})

	b.Run("EndToEnd_TreeMount120/Prop_Interface", func(b *testing.B) {
		b.ReportAllocs()
		for range b.N {
			tree := benchTree(b, Size{Width: 400, Height: 800}, func(cx *Scope) Node {
				sig := NewSignal(cx, "live")
				sigProp := &protoPropSignal[string]{s: sig}
				kids := make([]Node, 120)
				for i := range 100 {
					kids[i] = protoTextProp{Content: pConst("static"), Style: pConst(baseStyle)}
				}
				for i := 100; i < 120; i++ {
					kids[i] = protoTextProp{Content: sigProp, Style: pConst(baseStyle)}
				}
				return protoViewProp{Children: kids}
			})
			tree.root.Dispose()
		}
	})

	b.Run("EndToEnd_TreeMount120/Option_Functional", func(b *testing.B) {
		b.ReportAllocs()
		for range b.N {
			tree := benchTree(b, Size{Width: 400, Height: 800}, func(cx *Scope) Node {
				sig := NewSignal(cx, "live")
				kids := make([]Node, 120)
				for i := range 100 {
					kids[i] = newProtoTextOpts(optTextContent("static"), optTextStyle(baseStyle))
				}
				for i := 100; i < 120; i++ {
					kids[i] = newProtoTextOpts(optTextContentFunc(sig.Get), optTextStyle(baseStyle))
				}
				return newProtoViewOpts(optViewChildren(kids...))
			})
			tree.root.Dispose()
		}
	})

	b.Run("EndToEnd_TreeMount120/Builder_Pointer", func(b *testing.B) {
		b.ReportAllocs()
		for range b.N {
			tree := benchTree(b, Size{Width: 400, Height: 800}, func(cx *Scope) Node {
				sig := NewSignal(cx, "live")
				kids := make([]Node, 120)
				for i := range 100 {
					kids[i] = buildTextPtr().Content("static").Style(baseStyle).Build()
				}
				for i := 100; i < 120; i++ {
					kids[i] = buildTextPtr().ContentFunc(sig.Get).Style(baseStyle).Build()
				}
				return View{Children: kids}
			})
			tree.root.Dispose()
		}
	})
}
