package gpu_test

import (
	"errors"
	"image"
	"image/color"
	"sync"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gpu"
)

// layerWGSL draws a texture on a quad placed by an affine transform, times a tint that carries its alpha, as a compositor of cached layers does.
const layerWGSL = `
struct Layer {
	xform: vec4<f32>,
	offset: vec4<f32>,
	tint: vec4<f32>,
}

@group(0) @binding(0) var<uniform> layer: Layer;
@group(0) @binding(1) var tex: texture_2d<f32>;
@group(0) @binding(2) var samp: sampler;

struct VertexOut {
	@builtin(position) pos: vec4<f32>,
	@location(0) uv: vec2<f32>,
}

@vertex
fn vs_main(@location(0) corner: vec2<f32>) -> VertexOut {
	var out: VertexOut;
	let p = vec2<f32>(layer.xform.x * corner.x + layer.xform.z * corner.y, layer.xform.y * corner.x + layer.xform.w * corner.y) + layer.offset.xy;
	out.pos = vec4<f32>(p, 0.0, 1.0);
	out.uv = corner;
	return out;
}

@fragment
fn fs_main(in: VertexOut) -> @location(0) vec4<f32> {
	return textureSample(tex, samp, in.uv) * layer.tint;
}
`

// compositor draws textured layers into an offscreen target with premultiplied source-over blending.
type compositor struct {
	dev    *gpu.Device
	target *gpu.RenderTarget
	layout *gpu.BindGroupLayout
	pipe   *gpu.Pipeline
	samp   *gpu.Sampler
	quad   *gpu.Buffer
}

func newCompositor(t testing.TB, dev *gpu.Device, width, height int) *compositor {
	t.Helper()
	c := &compositor{dev: dev}
	var err error
	if c.target, err = dev.CreateRenderTarget(nil, gpu.RenderTargetDesc{Width: uint32(width), Height: uint32(height), ColorFormat: gpu.FormatRGBA8Unorm}); err != nil {
		t.Fatalf("CreateRenderTarget: %v", err)
	}
	if c.layout, err = dev.CreateBindGroupLayout(nil, []gpu.BindGroupLayoutEntry{
		{Binding: 0, Visibility: gpu.StageVertex | gpu.StageFragment, Type: gpu.BindingUniform},
		{Binding: 1, Visibility: gpu.StageFragment, Type: gpu.BindingTexture},
		{Binding: 2, Visibility: gpu.StageFragment, Type: gpu.BindingSampler},
	}); err != nil {
		t.Fatalf("CreateBindGroupLayout: %v", err)
	}
	mod := gpu.MustCompileWGSL(layerWGSL)
	if c.pipe, err = dev.CreatePipeline(nil, gpu.PipelineDesc{
		Vertex:   gpu.ShaderStage{Module: mod, EntryPoint: "vs_main"},
		Fragment: gpu.ShaderStage{Module: mod, EntryPoint: "fs_main"},
		Layouts:  []*gpu.BindGroupLayout{c.layout},
		VertexBuffers: []gpu.VertexBufferLayout{{
			Stride:     2 * 4,
			Attributes: []gpu.VertexAttribute{{Location: 0, Format: gpu.VertexFloat32x2}},
		}},
		Targets: []gpu.ColorTargetState{{Format: gpu.FormatRGBA8Unorm, Blend: gpu.BlendPremultipliedAlpha()}},
	}); err != nil {
		t.Fatalf("CreatePipeline: %v", err)
	}
	if c.samp, err = dev.CreateSampler(nil, gpu.SamplerDesc{MinFilter: gpu.FilterLinear, MagFilter: gpu.FilterLinear}); err != nil {
		t.Fatalf("CreateSampler: %v", err)
	}
	if c.quad, err = dev.CreateBuffer(nil, gpu.BufferDesc{Usage: gpu.UsageVertex, Data: packFloat32s(0, 0, 1, 0, 1, 1, 0, 0, 1, 1, 0, 1)}); err != nil {
		t.Fatalf("CreateBuffer: %v", err)
	}
	return c
}

// compositeLayer is a texture placed in clip space: its unit square maps to (x0, y0)-(x1, y1), tinted by alpha.
type compositeLayer struct {
	tex            *gpu.Texture
	x0, y0, x1, y1 float32
	alpha          float32
}

func (c *compositor) bind(t testing.TB, l compositeLayer) *gpu.BindGroup {
	t.Helper()
	a := l.alpha
	uniforms, err := c.dev.CreateBuffer(nil, gpu.BufferDesc{Usage: gpu.UsageUniform, Data: packFloat32s(
		l.x1-l.x0, 0, 0, l.y1-l.y0,
		l.x0, l.y0, 0, 0,
		a, a, a, a,
	)})
	if err != nil {
		t.Fatalf("CreateBuffer uniforms: %v", err)
	}
	g, err := c.dev.CreateBindGroup(nil, c.layout, []gpu.BindGroupEntry{{Binding: 0, Buffer: uniforms}, {Binding: 1, Texture: l.tex}, {Binding: 2, Sampler: c.samp}})
	if err != nil {
		t.Fatalf("CreateBindGroup: %v", err)
	}
	return g
}

func (c *compositor) draw(groups []*gpu.BindGroup) {
	enc := c.dev.BeginEncoder()
	p := enc.BeginRenderPass(gpu.RenderPassDesc{ColorAttachments: []gpu.ColorAttachment{{Texture: c.target.Color, LoadOp: gpu.LoadClear, StoreOp: gpu.StoreStore}}})
	p.SetPipeline(c.pipe)
	p.SetVertexBuffer(0, c.quad, 0)
	for _, g := range groups {
		p.SetBindGroup(0, g)
		p.Draw(6, 0)
	}
	p.End()
	c.dev.Submit(enc.Finish())
}

func solidTexture(t testing.TB, dev *gpu.Device, size int, c color.RGBA) *gpu.Texture {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = c.R, c.G, c.B, c.A
	}
	tex, err := dev.CreateTextureFromImage(nil, core.ImageSource{Pixels: img}, gpu.TextureDesc{Format: gpu.FormatRGBA8Unorm, Usage: gpu.TextureSampled | gpu.TextureCopyDst})
	if err != nil {
		t.Fatalf("CreateTextureFromImage: %v", err)
	}
	return tex
}

// compositeScene draws an opaque red layer over the left half and a blue one at half alpha over the right three quarters of a 64 by 48 target, and reads it back, waiting with wait.
func compositeScene(t testing.TB, dev *gpu.Device, wait func()) []byte {
	t.Helper()
	c := newCompositor(t, dev, 64, 48)
	red := solidTexture(t, dev, 8, color.RGBA{255, 0, 0, 255})
	blue := solidTexture(t, dev, 8, color.RGBA{0, 0, 255, 255})
	c.draw([]*gpu.BindGroup{
		c.bind(t, compositeLayer{tex: red, x0: -1, y0: -1, x1: 0, y1: 1, alpha: 1}),
		c.bind(t, compositeLayer{tex: blue, x0: -0.5, y0: -1, x1: 1, y1: 1, alpha: 0.5}),
	})
	var (
		pixels []byte
		err    error
	)
	dev.ReadTexture(c.target.Color, gpu.TextureRegion{}, func(rgba []byte, e error) { pixels, err = rgba, e })
	wait()
	if err != nil {
		t.Fatalf("ReadTexture: %v", err)
	}
	if len(pixels) != 64*48*4 {
		t.Fatalf("ReadTexture read %d bytes, want %d", len(pixels), 64*48*4)
	}
	return pixels
}

func newHardwareRenderer(t testing.TB, width, height int) *gpu.HardwareRenderer {
	t.Helper()
	r, err := gpu.NewHardwareRenderer(width, height, gpu.FormatUndefined)
	if errors.Is(err, gpu.ErrUnsupported) {
		t.Skipf("no hardware GPU: %v", err)
	}
	if err != nil {
		t.Fatalf("NewHardwareRenderer: %v", err)
	}
	t.Cleanup(r.Close)
	return r
}

func TestHardwareRendererCompositesOffscreenLikeSoftware(t *testing.T) {
	r := newHardwareRenderer(t, 16, 16)
	got := compositeScene(t, r.Device(), r.WaitIdle)
	if err := r.LastError(); err != nil {
		t.Fatalf("LastError: %v", err)
	}
	sr := gpu.NewSoftwareRenderer(16, 16, gpu.FormatUndefined)
	defer sr.Close()
	want := compositeScene(t, sr.Device(), func() {})

	at := func(px []byte, x, y int) color.RGBA {
		i := (y*64 + x) * 4
		return color.RGBA{px[i], px[i+1], px[i+2], px[i+3]}
	}
	near := func(a, b color.RGBA) bool {
		d := func(x, y uint8) bool { return x-y <= 2 || y-x <= 2 }
		return d(a.R, b.R) && d(a.G, b.G) && d(a.B, b.B) && d(a.A, b.A)
	}
	for _, p := range []struct {
		x, y int
		want color.RGBA
	}{
		{4, 24, color.RGBA{255, 0, 0, 255}},    // red alone
		{24, 24, color.RGBA{128, 0, 128, 255}}, // blue at half alpha over red
		{56, 24, color.RGBA{0, 0, 128, 128}},   // blue at half alpha over nothing
	} {
		if g := at(got, p.x, p.y); !near(g, p.want) {
			t.Errorf("hardware pixel (%d, %d) = %v, want %v", p.x, p.y, g, p.want)
		}
		if s := at(want, p.x, p.y); !near(s, p.want) {
			t.Errorf("software pixel (%d, %d) = %v, want %v", p.x, p.y, s, p.want)
		}
	}
}

func TestHardwareRendererSurfaceImage(t *testing.T) {
	r := newHardwareRenderer(t, 8, 4)
	dev := r.Device()
	if w, h := dev.SurfaceSize(); w != 8 || h != 4 {
		t.Fatalf("SurfaceSize = %dx%d, want 8x4", w, h)
	}
	enc := dev.BeginEncoder()
	p := enc.BeginRenderPass(gpu.RenderPassDesc{})
	p.ClearColor(core.RGB(0x336699))
	p.End()
	dev.Submit(enc.Finish())
	img, err := r.Image()
	if err != nil {
		t.Fatalf("Image: %v", err)
	}
	if got := img.RGBAAt(5, 2); got != (color.RGBA{0x33, 0x66, 0x99, 0xff}) {
		t.Errorf("surface pixel = %v, want {51 102 153 255}", got)
	}
}

func TestHardwareRendererPerGoroutine(t *testing.T) {
	newHardwareRenderer(t, 1, 1) // skips without a hardware GPU
	var wg sync.WaitGroup
	results := make([][]byte, 3)
	for i := range results {
		wg.Go(func() {
			r, err := gpu.NewHardwareRenderer(16, 16, gpu.FormatUndefined)
			if err != nil {
				t.Errorf("NewHardwareRenderer: %v", err)
				return
			}
			defer r.Close()
			results[i] = compositeScene(t, r.Device(), r.WaitIdle)
		})
	}
	wg.Wait()
	for i := 1; i < len(results); i++ {
		if string(results[i]) != string(results[0]) {
			t.Errorf("renderer %d drew differently from renderer 0", i)
		}
	}
}

func TestHardwareRendererClose(t *testing.T) {
	r := newHardwareRenderer(t, 4, 4)
	dev := r.Device()
	tex := solidTexture(t, dev, 4, color.RGBA{1, 2, 3, 4})
	var got []byte
	dev.ReadTexture(tex, gpu.TextureRegion{}, func(rgba []byte, err error) { got = rgba })
	r.Close()
	if len(got) != 4*4*4 || got[0] != 1 || got[1] != 2 || got[2] != 3 || got[3] != 4 {
		t.Errorf("readback pending at Close = %v, want the texture's pixels", got[:min(len(got), 4)])
	}
	r.Close()
	if !dev.IsLost() {
		t.Error("the device of a closed renderer is not lost")
	}
	var err error
	dev.ReadTexture(tex, gpu.TextureRegion{}, func(_ []byte, e error) { err = e })
	if !errors.Is(err, gpu.ErrDeviceLost) {
		t.Errorf("ReadTexture after Close = %v, want ErrDeviceLost", err)
	}
}

func TestNewHardwareRendererRejectsBadSizes(t *testing.T) {
	if _, err := gpu.NewHardwareRenderer(0, 4, gpu.FormatUndefined); !errors.Is(err, gpu.ErrInvalidDescriptor) {
		t.Errorf("NewHardwareRenderer(0, 4) = %v, want ErrInvalidDescriptor", err)
	}
	if _, err := gpu.NewHardwareRenderer(4, 4, gpu.FormatRGBA8Unorm); !errors.Is(err, gpu.ErrInvalidDescriptor) {
		t.Errorf("NewHardwareRenderer with a color depth format = %v, want ErrInvalidDescriptor", err)
	}
}

// BenchmarkHardwareRendererComposite composites 30 layers of 1440 by 1440 pixels into a 1080 by 1512 frame and reads it back, a video frame of cached layers.
func BenchmarkHardwareRendererComposite(b *testing.B) {
	const width, height = 1080, 1512
	r := newHardwareRenderer(b, width, height)
	dev := r.Device()
	c := newCompositor(b, dev, width, height)
	var groups []*gpu.BindGroup
	for i := range 30 {
		tex := solidTexture(b, dev, 1440, color.RGBA{uint8(i * 8), 64, 128, 255})
		f := float32(i) / 30
		groups = append(groups, c.bind(b, compositeLayer{tex: tex, x0: -1 + f, y0: -1, x1: 0.5 + f, y1: 1 - f, alpha: 0.5}))
	}
	r.WaitIdle()
	var pixels []byte
	for b.Loop() {
		c.draw(groups)
		dev.ReadTexture(c.target.Color, gpu.TextureRegion{}, func(rgba []byte, err error) { pixels = rgba })
		r.WaitIdle()
	}
	if len(pixels) != width*height*4 {
		b.Fatalf("read %d bytes, want %d", len(pixels), width*height*4)
	}
	if err := r.LastError(); err != nil {
		b.Fatal(err)
	}
}
