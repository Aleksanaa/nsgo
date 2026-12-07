package core

import (
	"errors"
	"image"
	"slices"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

const waveWGSL = `struct Uniforms { tint: vec3f, speed: f32 }
fn shade(uv: vec2f) -> vec4f {
	return vec4f(uniforms.tint * (0.5 + 0.5 * sin(uv.x + nsh.time * uniforms.speed)), 1.0);
}`

const blurWGSL = `fn shade(uv: vec2f) -> vec4f {
	return (sample_content(uv - 0.01) + sample_content(uv + 0.01)) * 0.5 * nsh.progress;
}`

func shaderItemOf(b *driver.MountBatch, id NodeID) *driver.Shader {
	for _, it := range b.Items {
		if it.Kind == driver.ItemShader && it.ID == id {
			return it.Shader()
		}
	}
	return nil
}

func countItems(b *driver.MountBatch, kind driver.ItemKind, id NodeID) int {
	n := 0
	for _, it := range b.Items {
		if it.Kind == kind && it.ID == id {
			n++
		}
	}
	return n
}

// finish reports the end of the runs batch b started that move value.
func finish(h *host, b *driver.MountBatch, value *AnimatedValue) {
	for _, it := range b.Items {
		for _, op := range it.Animation() {
			if op.Kind == driver.AnimStart && op.Animation != nil && op.Animation.Value == value.id {
				h.tree.Dispatch(driver.Event{Kind: driver.EventAnimation, Count: op.ID, Finished: true})
			}
		}
	}
}

func TestCompileWGSLCaches(t *testing.T) {
	a, err := CompileWGSL(waveWGSL)
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := CompileWGSL(waveWGSL); b != a {
		t.Error("the same source compiled twice")
	}
	if _, err := CompileWGSL("fn shade(uv: vec2f) -> vec4f { return 1.0; }"); err == nil {
		t.Error("a wrong source compiled")
	}
}

// A WGSL program's first lanes are the built-ins: its clock, which runs
// on the platform's frame clock until paused, the progress and the
// overflow.
func TestWGSLShaderLanes(t *testing.T) {
	prog := MustCompileWGSL(waveWGSL)
	var paused *Signal[bool]
	h := newHost(t, Size{Width: 200, Height: 100}, func(cx *Scope) Node {
		paused = NewSignal(cx, false)
		return Shader{Program: prog, Style: Style{Height: Pt(40)}, TestID: "s",
			Uniforms: Uniforms{"tint": RGB(0xff0000), "speed": 2}, PausedFunc: paused.Get}
	})
	b := h.commit()
	sh := shaderItem(b)
	if sh == nil || !sh.Program.WGSL {
		t.Fatalf("no WGSL shader: %+v", sh)
	}
	if want := []float64{0, 0, 0, 1, 0, 0, 2}; !slices.Equal(sh.Lanes, want) {
		t.Errorf("lanes = %v, want %v", sh.Lanes, want)
	}
	if len(sh.Nodes) != 1 || sh.Nodes[0].Lane != 0 {
		t.Fatalf("nodes = %v, want the clock in lane 0", sh.Nodes)
	}
	clock := sh.Nodes[0].Node
	started := false
	for _, it := range b.Items {
		for _, op := range it.Animation() {
			if op.Kind == driver.AnimStart && op.Animation.Value == clock && op.Animation.To == 3600 {
				started = true
			}
		}
	}
	if !started {
		t.Error("the clock does not run")
	}
	h.clock.Advance(1500 * time.Millisecond)
	paused.Set(true)
	b = h.commit()
	set := false
	for _, it := range b.Items {
		for _, op := range it.Animation() {
			if op.Kind == driver.AnimSet && op.Node == clock && op.Value == 1.5 {
				set = true
			}
		}
	}
	if !set {
		t.Error("pausing does not hold the clock at the time it ran")
	}
}

// An effect is a view with children that sends its shader with its role
// and what it pictures, and says when its children changed.
func TestShaderEffect(t *testing.T) {
	prog := MustCompileWGSL(blurWGSL)
	var label *Signal[string]
	var progress *AnimatedValue
	h := newHost(t, Size{Width: 200, Height: 100}, func(cx *Scope) Node {
		label = NewSignal(cx, "a")
		progress = NewAnimatedValue(cx, 0)
		return View{Children: []Node{
			ShaderEffect{Program: prog, ProgressNode: progress, MaxSampleOffset: 4, TestID: "fx", Children: []Node{
				Text{ContentFunc: label.Get},
			}},
			Text{Content: "outside", TestID: "out"},
		}}
	})
	b := h.commit()
	fx := h.find("fx")
	sh := shaderItemOf(b, fx.id)
	if sh == nil || sh.Role != driver.ShaderEffect || sh.Pictures != driver.PictureContent || sh.Overflow != 4 || sh.Lanes[2] != 4 {
		t.Fatalf("effect shader = %+v", sh)
	}
	if !slices.Contains(sh.Nodes, driver.ShaderNode{Lane: 1, Node: progress.id}) {
		t.Errorf("nodes = %v, want the progress in lane 1", sh.Nodes)
	}
	label.Set("b")
	if b := h.commit(); countItems(b, driver.ItemShaderInput, fx.id) != 1 {
		t.Error("a change in the children does not picture them again")
	}
}

// A transition runs as its value changes: its start comes first in the
// batch, its shader runs, and its end shows the children as they are.
func TestShaderTransition(t *testing.T) {
	var page *Signal[int]
	h := newHost(t, Size{Width: 200, Height: 100}, func(cx *Scope) Node {
		page = NewSignal(cx, 0)
		return ShaderTransition{Value: func() any { return page.Get() }, Duration: 200 * time.Millisecond, TestID: "tr",
			Children: []Node{Text{ContentFunc: func() string { return []string{"one", "two"}[page.Get()] }}}}
	})
	b := h.commit()
	tr := h.find("tr")
	sh := shaderItemOf(b, tr.id)
	if sh == nil || sh.Role != driver.ShaderTransition || sh.Running || sh.Pictures != driver.PictureFrom|driver.PictureTo {
		t.Fatalf("idle transition = %+v", sh)
	}
	if countItems(b, driver.ItemShaderTransition, tr.id) != 0 {
		t.Error("the first value ran a transition")
	}
	page.Set(1)
	b = h.commit()
	if b.Items[0].Kind != driver.ItemShaderTransition || b.Items[0].ID != tr.id {
		t.Fatalf("the transition does not start first in its batch: %v", b.Items[0])
	}
	if sh := shaderItemOf(b, tr.id); sh == nil || !sh.Running || sh.Backwards {
		t.Fatalf("running transition = %+v", sh)
	}
	finish(h, b, tr.fx.value)
	if sh := shaderItemOf(h.commit(), tr.id); sh == nil || sh.Running {
		t.Errorf("the ended transition = %+v", sh)
	}
}

// Screen shaders take no space and picture the surface on any change.
func TestScreenEffect(t *testing.T) {
	prog := MustCompileWGSL(blurWGSL)
	var label *Signal[string]
	h := newHost(t, Size{Width: 200, Height: 100}, func(cx *Scope) Node {
		label = NewSignal(cx, "a")
		return View{Children: []Node{Text{ContentFunc: label.Get}, ScreenEffect{Program: prog, Progress: 0.5}}}
	})
	b := h.commit()
	var fx *node
	for _, n := range h.tree.nodes {
		if n != nil && n.fx != nil {
			fx = n
		}
	}
	sh := shaderItemOf(b, fx.id)
	if sh == nil || sh.Role != driver.ShaderScreen || sh.Lanes[1] != 0.5 {
		t.Fatalf("screen shader = %+v", sh)
	}
	if r := fx.roundedLayout().Size; r.Width != 0 || r.Height != 0 {
		t.Errorf("the screen effect takes %v", r)
	}
	label.Set("b")
	if b := h.commit(); countItems(b, driver.ItemShaderInput, fx.id) != 1 {
		t.Error("a change does not picture the surface again")
	}
}

// A page's transitionShader runs over its stack as it is pushed, and
// backward as it is popped.
func TestNavShader(t *testing.T) {
	prog := MustCompileWGSL(`fn shade(uv: vec2f) -> vec4f { return select(sample_from(uv), sample_to(uv), uv.x < nsh.progress); }`)
	var pages *Signal[[]string]
	h := newHost(t, Size{Width: 200, Height: 100}, func(cx *Scope) Node {
		pages = NewSignalFunc(cx, []string{"home"}, nil)
		return Stack{TestID: "stack", Children: []Node{Each(pages.Get, func(p string) string { return p },
			func(cx *Scope, p func() string, _ func() int) Node {
				return Screen{Title: p(), TransitionShader: &TransitionShader{Program: prog}, Children: []Node{Text{Content: p()}}}
			})}}
	})
	h.commit()
	stack := h.find("stack")
	pages.Set([]string{"home", "detail"})
	b := h.commit()
	if b.Items[0].Kind != driver.ItemShaderTransition || b.Items[0].ID != stack.id {
		t.Fatalf("a push does not start the shader first: %v", b.Items[0])
	}
	sh := shaderItemOf(b, stack.id)
	if sh == nil || sh.Role != driver.ShaderNav || !sh.Running || sh.Backwards {
		t.Fatalf("push shader = %+v", sh)
	}
	finish(h, b, stack.fx.value)
	h.commit()
	pages.Set([]string{"home"})
	b = h.commit()
	if sh := shaderItemOf(b, stack.id); sh == nil || !sh.Running || !sh.Backwards {
		t.Fatalf("pop shader = %+v", sh)
	}
}

// A dialog's transitionShader runs over the surface it covers as it comes
// and as it goes.
func TestModalShader(t *testing.T) {
	prog := MustCompileWGSL(wgslFade)
	var open *Signal[bool]
	h := newHost(t, Size{Width: 200, Height: 100}, func(cx *Scope) Node {
		open = NewSignal(cx, false)
		return View{Children: []Node{Show{When: open.Get, Then: func(cx *Scope) Node {
			return Modal{TransitionShader: &TransitionShader{Program: prog, Duration: time.Second}, Children: []Node{Text{Content: "hi"}}}
		}}}}
	})
	h.commit()
	open.Set(true)
	b := h.commit()
	root := h.tree.view
	if b.Items[0].Kind != driver.ItemShaderTransition || b.Items[0].ID != root.id {
		t.Fatalf("presenting does not start the shader on the surface first: %v", b.Items[0])
	}
	if sh := shaderItemOf(b, root.id); sh == nil || !sh.Running || sh.Backwards {
		t.Fatalf("present shader = %+v", sh)
	}
	open.Set(false)
	if sh := shaderItemOf(h.commit(), root.id); sh == nil || !sh.Running || !sh.Backwards {
		t.Fatalf("dismiss shader = %+v", sh)
	}
}

const wgslFade = `fn shade(uv: vec2f) -> vec4f { return mix(sample_from(uv), sample_to(uv), nsh.progress); }`

const kageGrayscale = `package main

var Amount float
var Progress float

func Fragment(dst vec4, pos vec2) vec4 {
	c := image0At(pos * image0Size() / rectSize())
	y := dot(c.rgb, vec3(0.2126, 0.7152, 0.0722))
	return mix(c, vec4(y, y, y, c.a), Amount*Progress)
}
`

const kagePalette = `package main

var Amount float

func Fragment(dst vec4, pos vec2) vec4 {
	c := image0At(pos * image0Size() / rectSize())
	p := image1At(vec2(c.r*image1Size().x, 0.5))
	m := image2At(vec2(0.5, 0.5))
	return mix(c, p*m.a, Amount)
}
`

const kageFade = `package main

var Progress float
var Tint float

func Fragment(dst vec4, pos vec2) vec4 {
	uv := pos / rectSize()
	from := image0At(uv * image0Size())
	to := image1At(uv * image1Size())
	return mix(from, to, Progress) * Tint
}
`

func TestKageShaderEffect(t *testing.T) {
	prog := MustCompileShader(kageGrayscale)
	var label *Signal[string]
	var progress *AnimatedValue
	h := newHost(t, Size{Width: 200, Height: 100}, func(cx *Scope) Node {
		label = NewSignal(cx, "a")
		progress = NewAnimatedValue(cx, 0)
		return View{Children: []Node{
			ShaderEffect{
				Program:         prog,
				Uniforms:        Uniforms{"Amount": 0.75},
				ProgressNode:    progress,
				MaxSampleOffset: 4,
				TestID:          "fx",
				Children:        []Node{Text{ContentFunc: label.Get}},
			},
		}}
	})
	b := h.commit()
	fx := h.find("fx")
	sh := shaderItemOf(b, fx.id)
	if sh == nil || sh.Program.WGSL || sh.Role != driver.ShaderEffect || sh.Pictures != driver.PictureContent || sh.Overflow != 4 {
		t.Fatalf("kage effect shader = %+v", sh)
	}
	amountLane, _, ok := prog.UniformLanes("Amount")
	if !ok || sh.Lanes[amountLane] != 0.75 {
		t.Errorf("Amount lane = %v, want 0.75", sh.Lanes)
	}
	progressLane, _, ok := prog.UniformLanes("Progress")
	if !ok || !slices.Contains(sh.Nodes, driver.ShaderNode{Lane: progressLane, Node: progress.id}) {
		t.Errorf("nodes = %v, want Progress lane %d bound to %d", sh.Nodes, progressLane, progress.id)
	}
	label.Set("b")
	if b := h.commit(); countItems(b, driver.ItemShaderInput, fx.id) != 1 {
		t.Error("a change in the children does not picture them again")
	}
}

func TestKageEffectAuxiliaryImages(t *testing.T) {
	prog := MustCompileShader(kagePalette)
	pal := image.NewRGBA(image.Rect(0, 0, 4, 1))
	mask := ImageSource{URI: "mask.png"}
	var version *Signal[uint64]
	var screenVersion *Signal[uint64]
	h := newHost(t, Size{Width: 200, Height: 100}, func(cx *Scope) Node {
		version = NewSignal(cx, uint64(1))
		screenVersion = NewSignal(cx, uint64(1))
		return View{Children: []Node{
			ShaderEffect{
				Program:  prog,
				Uniforms: Uniforms{"Amount": 1.0},
				ImagesFunc: func() []ImageSource {
					return []ImageSource{{Pixels: pal, Version: version.Get()}, mask}
				},
				TestID:   "fx",
				Children: []Node{Text{Content: "child"}},
			},
			ScreenEffect{
				Program:  prog,
				Uniforms: Uniforms{"Amount": 0.5},
				ImagesFunc: func() []ImageSource {
					return []ImageSource{{Pixels: pal, Version: screenVersion.Get()}}
				},
			},
		}}
	})
	b := h.commit()
	fx := h.find("fx")
	sh := shaderItemOf(b, fx.id)
	if sh == nil || sh.Role != driver.ShaderEffect || sh.Pictures != driver.PictureContent {
		t.Fatalf("fx shader = %+v", sh)
	}
	if len(sh.Images) != 3 || !sh.Images[0].Empty() || sh.Images[1].Pixels == nil || sh.Images[1].Pixels == pal || sh.Images[1].Version != 1 || sh.Images[2].URI != "mask.png" {
		t.Fatalf("fx images = %+v, want [empty, copied pixels v1, mask.png]", sh.Images)
	}
	firstCopy := sh.Images[1].Pixels
	version.Set(2)
	b = h.commit()
	sh = shaderItemOf(b, fx.id)
	if sh == nil || len(sh.Images) != 3 || sh.Images[1].Version != 2 || sh.Images[1].Pixels == nil || sh.Images[1].Pixels == firstCopy {
		t.Fatalf("v2 fx images = %+v, want new pixel copy", sh)
	}

	var screenNode *node
	for _, n := range h.tree.nodes {
		if n != nil && n.fx != nil && n.fx.role == driver.ShaderScreen {
			screenNode = n
		}
	}
	if screenNode == nil {
		t.Fatal("missing screen effect node")
	}
	screenVersion.Set(2)
	b = h.commit()
	ssh := shaderItemOf(b, screenNode.id)
	if ssh == nil || ssh.Role != driver.ShaderScreen || ssh.Pictures != driver.PictureContent ||
		len(ssh.Images) != 2 || !ssh.Images[0].Empty() || ssh.Images[1].Version != 2 || ssh.Images[1].Pixels == nil || ssh.Images[1].Pixels == pal {
		t.Fatalf("screen effect shader = %+v", ssh)
	}
}

func TestKageEffectProgressPrecedence(t *testing.T) {
	prog := MustCompileShader(kageGrayscale)
	progressLane, _, _ := prog.UniformLanes("Progress")
	var dyn *Signal[float64]
	h := newHost(t, Size{Width: 100, Height: 100}, func(cx *Scope) Node {
		dyn = NewSignal(cx, 0.0)
		return View{Children: []Node{
			ShaderEffect{Program: prog, Uniforms: Uniforms{"Amount": 1, "Progress": 0.75}, TestID: "u"},
			ShaderEffect{Program: prog, Uniforms: Uniforms{"Amount": 1, "Progress": 0.75}, ProgressFunc: dyn.Get, TestID: "f"},
		}}
	})
	b := h.commit()
	if sh := shaderItemOf(b, h.find("u").id); sh == nil || sh.Lanes[progressLane] != 0.75 {
		t.Fatalf("uniform Progress = %+v, want 0.75", sh)
	}
	if sh := shaderItemOf(b, h.find("f").id); sh == nil || sh.Lanes[progressLane] != 0 {
		t.Fatalf("ProgressFunc(0) = %+v, want 0", sh)
	}
	dyn.Set(0.4)
	if sh := shaderItemOf(h.commit(), h.find("f").id); sh == nil || sh.Lanes[progressLane] != 0.4 {
		t.Fatalf("ProgressFunc(0.4) = %+v, want 0.4", sh)
	}
}

func TestKageShaderTransitionAndScreenTransition(t *testing.T) {
	prog := MustCompileShader(kageFade)
	progressLane, _, _ := prog.UniformLanes("Progress")
	tintLane, _, _ := prog.UniformLanes("Tint")
	var page *Signal[int]
	h := newHost(t, Size{Width: 200, Height: 100}, func(cx *Scope) Node {
		page = NewSignal(cx, 0)
		return View{Children: []Node{
			ShaderTransition{
				Program:  prog,
				Uniforms: Uniforms{"Tint": 0.9},
				Value:    func() any { return page.Get() },
				Duration: 200 * time.Millisecond,
				TestID:   "tr",
				Children: []Node{Text{Content: "a"}},
			},
			ScreenTransition{
				Program:  prog,
				Uniforms: Uniforms{"Tint": 0.8},
				Value:    func() any { return page.Get() },
				Duration: 200 * time.Millisecond,
			},
		}}
	})
	b := h.commit()
	tr := h.find("tr")
	sh := shaderItemOf(b, tr.id)
	if sh == nil || sh.Program.WGSL || sh.Role != driver.ShaderTransition || sh.Running ||
		sh.Pictures != driver.PictureFrom|driver.PictureTo || sh.Lanes[tintLane] != 0.9 {
		t.Fatalf("idle kage transition = %+v", sh)
	}
	if !slices.Contains(sh.Nodes, driver.ShaderNode{Lane: progressLane, Node: tr.fx.value.id}) {
		t.Errorf("nodes = %v, want Progress lane %d bound to %d", sh.Nodes, progressLane, tr.fx.value.id)
	}
	page.Set(1)
	b = h.commit()
	if b.Items[0].Kind != driver.ItemShaderTransition || b.Items[0].ID != tr.id {
		t.Fatalf("first item = %+v, want ItemShaderTransition for tr", b.Items[0])
	}
	if sh := shaderItemOf(b, tr.id); sh == nil || !sh.Running || sh.Backwards {
		t.Fatalf("running kage transition = %+v", sh)
	}
	finish(h, b, tr.fx.value)
	if sh := shaderItemOf(h.commit(), tr.id); sh == nil || sh.Running {
		t.Fatalf("ended kage transition = %+v", sh)
	}
}

func TestKageNavAndModalTransitionShader(t *testing.T) {
	prog := MustCompileShader(kageFade)
	progressLane, _, _ := prog.UniformLanes("Progress")
	var pages *Signal[[]string]
	var open *Signal[bool]
	h := newHost(t, Size{Width: 200, Height: 100}, func(cx *Scope) Node {
		pages = NewSignalFunc(cx, []string{"home"}, nil)
		open = NewSignal(cx, false)
		return View{Children: []Node{
			Stack{TestID: "stack", Children: []Node{Each(pages.Get, func(p string) string { return p },
				func(cx *Scope, p func() string, _ func() int) Node {
					return Screen{
						Title:            p(),
						TransitionShader: &TransitionShader{Program: prog, Uniforms: Uniforms{"Tint": 1.0}},
						Children:         []Node{Text{Content: p()}},
					}
				})}},
			Show{When: open.Get, Then: func(cx *Scope) Node {
				return Modal{
					TransitionShader: &TransitionShader{Program: prog, Uniforms: Uniforms{"Tint": 1.0}, Duration: time.Second},
					Children:         []Node{Text{Content: "dialog"}},
				}
			}},
		}}
	})
	h.commit()
	stack := h.find("stack")
	pages.Set([]string{"home", "detail"})
	b := h.commit()
	if b.Items[0].Kind != driver.ItemShaderTransition || b.Items[0].ID != stack.id {
		t.Fatalf("kage push did not start transition first: %+v", b.Items[0])
	}
	sh := shaderItemOf(b, stack.id)
	if sh == nil || sh.Program.WGSL || sh.Role != driver.ShaderNav || !sh.Running || sh.Backwards ||
		sh.Pictures != driver.PictureFrom|driver.PictureTo {
		t.Fatalf("kage push shader = %+v", sh)
	}
	if !slices.Contains(sh.Nodes, driver.ShaderNode{Lane: progressLane, Node: stack.fx.value.id}) {
		t.Errorf("kage nav nodes = %v, want Progress bound to %d", sh.Nodes, stack.fx.value.id)
	}
	finish(h, b, stack.fx.value)
	h.commit()
	pages.Set([]string{"home"})
	b = h.commit()
	if sh := shaderItemOf(b, stack.id); sh == nil || !sh.Running || !sh.Backwards {
		t.Fatalf("kage pop shader = %+v", sh)
	}

	// Modal with Kage TransitionShader.
	open.Set(true)
	b = h.commit()
	root := h.tree.view
	if sh := shaderItemOf(b, root.id); sh == nil || sh.Program.WGSL || !sh.Running || sh.Backwards {
		t.Fatalf("kage modal present shader = %+v", sh)
	}
	open.Set(false)
	if sh := shaderItemOf(h.commit(), root.id); sh == nil || sh.Program.WGSL || !sh.Running || !sh.Backwards {
		t.Fatalf("kage modal dismiss shader = %+v", sh)
	}
}

func TestShaderEffectOnErrorAndInvalidProgram(t *testing.T) {
	prog := MustCompileShader(kageGrayscale)
	invalid := &ShaderProgram{}
	var invalidErr, platformErr, screenErr, navErr error
	var pages *Signal[[]string]
	h := newHost(t, Size{Width: 200, Height: 100}, func(cx *Scope) Node {
		pages = NewSignalFunc(cx, []string{"home"}, nil)
		return View{Children: []Node{
			ShaderEffect{Program: invalid, OnError: func(err error) { invalidErr = err }, TestID: "bad"},
			ShaderEffect{Program: prog, OnError: func(err error) { platformErr = err }, TestID: "ok"},
			ScreenEffect{Program: prog, OnError: func(err error) { screenErr = err }},
			Stack{TestID: "stack", Children: []Node{Each(pages.Get, func(p string) string { return p },
				func(cx *Scope, p func() string, _ func() int) Node {
					return Screen{
						Title:            p(),
						TransitionShader: &TransitionShader{Program: invalid, OnError: func(err error) { navErr = err }},
						Children:         []Node{Text{Content: p()}},
					}
				})}},
		}}
	})
	h.commit()
	if ErrorCode(invalidErr) != CodeUnavailable || !errors.Is(invalidErr, errors.ErrUnsupported) {
		t.Fatalf("invalid program OnError = %v (code=%q), want CodeUnavailable/ErrUnsupported", invalidErr, ErrorCode(invalidErr))
	}
	okNode := h.find("ok")
	if okNode.events()&maskOf(driver.EventError) == 0 {
		t.Error("ShaderEffect with OnError did not subscribe to EventError")
	}
	h.tree.Dispatch(driver.Event{Kind: driver.EventError, ID: okNode.id, Text: "no shaders", Data: errors.ErrUnsupported})
	if ErrorCode(platformErr) != CodeUnavailable || !errors.Is(platformErr, errors.ErrUnsupported) {
		t.Fatalf("platform EventError on ShaderEffect = %v, want CodeUnavailable/ErrUnsupported", platformErr)
	}
	for _, n := range h.tree.nodes {
		if n != nil && n.fx != nil && n.fx.role == driver.ShaderScreen {
			h.tree.Dispatch(driver.Event{Kind: driver.EventError, ID: n.id, Text: "no shaders", Data: errors.ErrUnsupported})
		}
	}
	if ErrorCode(screenErr) != CodeUnavailable || !errors.Is(screenErr, errors.ErrUnsupported) {
		t.Fatalf("platform EventError on ScreenEffect = %v, want CodeUnavailable/ErrUnsupported", screenErr)
	}
	pages.Set([]string{"home", "detail"})
	h.commit()
	if ErrorCode(navErr) != CodeUnavailable || !errors.Is(navErr, errors.ErrUnsupported) {
		t.Fatalf("invalid TransitionShader OnError = %v, want CodeUnavailable/ErrUnsupported", navErr)
	}
}
