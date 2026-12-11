//go:build darwin

package apple

import (
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/shader"
	"github.com/nsgo-dev/nsgo/internal/shader/wgsl"
	"github.com/nsgo-dev/nsgo/internal/shaderir"
	"github.com/nsgo-dev/nsgo/internal/shaderir/msl"
)

// TestWGSLCompilesForMetal compiles the WGSL compiler's test shaders with
// Metal, which checks the MSL they become.
func TestWGSLCompilesForMetal(t *testing.T) {
	if !loadMetal() {
		t.Skip("no Metal device")
	}
	files, _ := filepath.Glob(filepath.Join("..", "..", "shader", "wgsl", "testdata", "*.wgsl"))
	if len(files) == 0 {
		t.Fatal("no shaders")
	}
	srcs := map[string]string{"crossfade": wgsl.Crossfade}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		srcs[filepath.Base(f)] = string(b)
	}
	for name, src := range srcs {
		p, err := wgsl.Compile(src)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if state, msg := metalPipelineState(msl.Fragment(p.IR, "nsgoShader") + metalStage(p.IR.TextureCount)); state == 0 {
			t.Errorf("%s: %s", name, msg)
		}
	}
}

// drawMetal draws ir into a w by h target with lanes and textures, and
// returns its pixels, BGRA premultiplied.
func drawMetal(t *testing.T, ir *shaderir.Program, lanes []float64, textures []objc.ID, w, h int) []byte {
	t.Helper()
	state, msg := metalPipelineState(msl.Fragment(ir, "nsgoShader") + metalStage(ir.TextureCount))
	if state == 0 {
		t.Fatal(msg)
	}
	defer state.Send(selRelease)
	desc := objc.ID(objc.GetClass("MTLTextureDescriptor")).Send(
		sel("texture2DDescriptorWithPixelFormat:width:height:mipmapped:"), uint(mtlPixelFormatBGRA8Unorm), uint(w), uint(h), false)
	const usageRenderTarget, usageShaderRead = 4, 1
	desc.Send(sel("setUsage:"), uint(usageRenderTarget|usageShaderRead))
	target := mtlDevice.Send(sel("newTextureWithDescriptor:"), desc)
	if target == 0 {
		t.Fatal("no render target")
	}
	defer target.Send(selRelease)
	offsets, size := msl.UniformLanes(ir)
	buf := make([]byte, max(size, 16))
	shaderir.PutLanes(buf, offsets, ir.LaneTypes(), lanes, 1)
	pass := objc.ID(objc.GetClass("MTLRenderPassDescriptor")).Send(sel("renderPassDescriptor"))
	att := pass.Send(selColorAttachments).Send(selObjectAtIndexedSubscript, uint(0))
	att.Send(sel("setTexture:"), target)
	att.Send(sel("setLoadAction:"), uint(mtlLoadActionClear))
	att.Send(sel("setStoreAction:"), uint(mtlStoreActionStore))
	cb := mtlQueue.Send(sel("commandBuffer"))
	enc := cb.Send(sel("renderCommandEncoderWithDescriptor:"), pass)
	enc.Send(sel("setRenderPipelineState:"), state)
	enc.Send(sel("setFragmentBytes:length:atIndex:"), unsafe.Pointer(&buf[0]), uint(len(buf)), uint(0))
	for i, tex := range textures {
		enc.Send(sel("setFragmentTexture:atIndex:"), tex, uint(i))
	}
	enc.Send(sel("drawPrimitives:vertexStart:vertexCount:"), uint(mtlPrimitiveTypeTriangle), uint(0), uint(3))
	enc.Send(sel("endEncoding"))
	// Intel textures default to managed storage, whose CPU copy remains stale after a GPU write until a blit synchronizes it. Apple silicon uses shared storage, so only waiting for completion is needed there.
	const mtlStorageModeManaged = 1
	if objc.Send[uint](target, sel("storageMode")) == mtlStorageModeManaged {
		blit := cb.Send(sel("blitCommandEncoder"))
		blit.Send(sel("synchronizeResource:"), target)
		blit.Send(sel("endEncoding"))
	}
	cb.Send(sel("commit"))
	cb.Send(sel("waitUntilCompleted"))
	const mtlCommandBufferStatusCompleted = 4
	if status := objc.Send[uint](cb, sel("status")); status != mtlCommandBufferStatusCompleted {
		t.Fatalf("Metal command status %d: %s", status, GoString(cb.Send(sel("error")).Send(sel("localizedDescription"))))
	}
	pix := make([]byte, w*h*4)
	target.Send(sel("getBytes:bytesPerRow:fromRegion:mipmapLevel:"), unsafe.Pointer(&pix[0]), uint(w*4),
		mtlRegion{W: uint(w), H: uint(h), D: 1}, uint(0))
	return pix
}

// TestWGSLDraws draws WGSL programs: shade's straight color comes out
// premultiplied, uv runs over the box, and sample_from and sample_to read
// pictures between their pixels, mixed by nsh.progress.
func TestWGSLDraws(t *testing.T) {
	if !loadMetal() {
		t.Skip("no Metal device")
	}
	p, err := wgsl.Compile(`struct Uniforms { alpha: f32 }
fn shade(uv: vec2f) -> vec4f { return vec4f(uv.x, 0.0, 1.0, uniforms.alpha); }`)
	if err != nil {
		t.Fatal(err)
	}
	// The bridge's lanes, the built-ins' (time, progress, overflow), then alpha.
	pix := drawMetal(t, p.IR, []float64{8, 4, 1, 0, 0, 0, 0.5}, nil, 8, 4)
	right := pix[(1*8+7)*4:]
	if right[0] < 120 || right[0] > 135 || right[2] < 100 || right[3] < 120 || right[3] > 135 {
		t.Errorf("right pixel %v, want half blue and red (BGRA), premultiplied", right[:4])
	}

	cross, err := wgsl.Compile(wgsl.Crossfade)
	if err != nil {
		t.Fatal(err)
	}
	solid := func(b, g, r, a byte) objc.ID {
		desc := objc.ID(objc.GetClass("MTLTextureDescriptor")).Send(
			sel("texture2DDescriptorWithPixelFormat:width:height:mipmapped:"), uint(mtlPixelFormatBGRA8Unorm), uint(2), uint(2), false)
		tex := mtlDevice.Send(sel("newTextureWithDescriptor:"), desc)
		px := []byte{b, g, r, a, b, g, r, a, b, g, r, a, b, g, r, a}
		tex.Send(sel("replaceRegion:mipmapLevel:withBytes:bytesPerRow:"), mtlRegion{W: 2, H: 2, D: 1}, uint(0), unsafe.Pointer(&px[0]), uint(8))
		return tex
	}
	from, to := solid(0, 0, 255, 255), solid(255, 0, 0, 255) // red, blue
	// Four textures: content and backdrop unused, from and to.
	lanes := []float64{8, 4, 1, 0, 0, 0, 0, 2, 2, 2, 2, 0, 0.25, 0}
	pix = drawMetal(t, cross.IR, lanes, []objc.ID{blankTexture(), blankTexture(), from, to}, 8, 4)
	px := pix[(2*8+4)*4:]
	if px[2] < 180 || px[2] > 200 || px[0] < 55 || px[0] > 75 || px[3] != 255 {
		t.Errorf("a quarter through, pixel %v, want three quarters red (BGRA)", px[:4])
	}
}

// TestWGSLRestDraws executes var<private>, user structs, non-square matrices, bit-counting, packing/unpacking, modf and frexp on Metal and checks the computed values against exact expected results.
func TestWGSLRestDraws(t *testing.T) {
	if !loadMetal() {
		t.Skip("no Metal device")
	}
	src := `
struct Uniforms {
	bits: u32,
	sval: i32,
	fval: f32,
}
struct Accum {
	sum: f32,
	ok: bool,
}
var<private> g_state: Accum = Accum(0.25, true);
fn bump(delta: f32) {
	g_state.sum += delta;
}
fn shade(uv: vec2f) -> vec4f {
	// 1. var<private> + struct: 0.25 + 0.25 = 0.5
	bump(0.25);
	var r = 0.0;
	if (g_state.ok && abs(g_state.sum - 0.5) < 1e-4) {
		r += 0.25;
	}
	// 2. Non-square matrices: mat2x3 * vec2 -> vec3, transpose(mat2x3) -> mat3x2
	let m23 = mat2x3f(vec3f(1.0, 2.0, 3.0), vec3f(4.0, 5.0, 6.0));
	let v3 = m23 * vec2f(2.0, 3.0); // (14, 19, 24)
	let m32 = transpose(m23);
	let v2 = m32 * vec3f(1.0, 0.0, 1.0); // (4, 10)
	if (abs(v3.x - 14.0) < 1e-3 && abs(v3.y - 19.0) < 1e-3 && abs(v3.z - 24.0) < 1e-3 &&
		abs(v2.x - 4.0) < 1e-3 && abs(v2.y - 10.0) < 1e-3) {
		r += 0.25;
	}
	// 3. Bit-counting (runtime uniforms so not constant-folded):
	// bits = 0x00F01230u: clz=8, popcnt=8, ctz=4, flb=23, ftb=4, rev=0x0C480F00u extractBits(bits, 4u, 8u) = 0x23u, insertBits(bits, 0xABu, 8u, 8u) = 0x00F0AB30u sval = -12i (0xFFFFFFF4): flb(-12i)=3i, extractBits(-12i, 0u, 4u)=4i, extractBits(-12i, 2u, 4u)=-3i
	let u = uniforms.bits;
	let s = uniforms.sval;
	var g = 0.0;
	if (countLeadingZeros(u) == 8u && countOneBits(u) == 8u && countTrailingZeros(u) == 4u &&
		firstLeadingBit(u) == 23u && firstTrailingBit(u) == 4u && reverseBits(u) == 0x0C480F00u &&
		extractBits(u, 4u, 8u) == 0x23u && insertBits(u, 0xABu, 8u, 8u) == 0x00F0AB30u &&
		firstLeadingBit(s) == 3i && extractBits(s, 0u, 4u) == 4i && extractBits(s, 2u, 4u) == -3i) {
		g = 1.0;
	}
	// 4. Packing & unpacking round-trips + modf & frexp (runtime uniform fval = -3.25)
	let p8u = unpack4x8unorm(pack4x8unorm(vec4f(0.0, 1.0, 0.0, 1.0)));
	let p8s = unpack4x8snorm(pack4x8snorm(vec4f(-1.0, 0.0, 1.0, -1.0)));
	let p16u = unpack2x16unorm(pack2x16unorm(vec2f(0.0, 1.0)));
	let p16s = unpack2x16snorm(pack2x16snorm(vec2f(-1.0, 1.0)));
	let p16f = unpack2x16float(pack2x16float(vec2f(uniforms.fval, 1.5)));
	let mf = modf(uniforms.fval);
	let fx = frexp(uniforms.fval);
	var b = 0.0;
	if (abs(p8u.y - 1.0) < 1e-3 && abs(p8s.x + 1.0) < 1e-3 && abs(p8s.z - 1.0) < 1e-3 &&
		abs(p16u.y - 1.0) < 1e-3 && abs(p16s.x + 1.0) < 1e-3 &&
		abs(p16f.x - uniforms.fval) < 1e-3 && abs(p16f.y - 1.5) < 1e-3 &&
		abs(mf.whole + 3.0) < 1e-4 && abs(mf.fract + 0.25) < 1e-4 &&
		abs(fx.fract + 0.8125) < 1e-4 && fx.exp == 2i) {
		b = 1.0;
	}
	return vec4f(r * 2.0, g, b, 1.0);
}
`
	p, err := wgsl.Compile(src)
	if err != nil {
		t.Fatal(err)
	}
	// Bridge lanes (rectSize.x, rectSize.y, scale), built-ins (time, progress, overflow), then uniforms (bits, sval, fval).
	lanes := []float64{4, 4, 1, 0, 0, 0, float64(0x00F01230), -12, -3.25}
	pix := drawMetal(t, p.IR, lanes, nil, 4, 4)
	px := pix[(1*4+1)*4:]
	// BGRA: expect B=255 (pack/unpack/modf/frexp), G=255 (bit-counting), R=255 (privates+structs+matrices), A=255.
	if px[0] != 255 || px[1] != 255 || px[2] != 255 || px[3] != 255 {
		t.Errorf("pixel BGRA = %v, want [255 255 255 255]", px[:4])
	}
}

// TestPictureTakesLayers pictures a layer tree as it shows, top row
// first, with the overflow around it and its mask lifted.
func TestPictureTakesLayers(t *testing.T) {
	if !loadMetal() {
		t.Skip("no Metal device")
	}
	root := objc.ID(objc.GetClass("CALayer")).Send(selNew)
	root.Send(sel("setGeometryFlipped:"), true)
	root.Send(sel("setFrame:"), Rect(0, 0, 20, 10))
	top := objc.ID(objc.GetClass("CALayer")).Send(selNew)
	top.Send(sel("setFrame:"), Rect(0, 0, 20, 5))
	top.Send(sel("setBackgroundColor:"), CGColor(driver.RGB(0xff0000)))
	root.Send(sel("addSublayer:"), top)
	root.Send(sel("setMask:"), objc.ID(objc.GetClass("CALayer")).Send(selNew))
	var p Picture
	defer p.Release()
	if !p.Take(root, -2, -2, 24, 14, 2, 0) {
		t.Fatal("no picture")
	}
	if p.w != 48 || p.h != 28 {
		t.Fatalf("picture %dx%d", p.w, p.h)
	}
	data := cgBitmapContextGetData(p.ctx)
	px := unsafe.Slice(*(**byte)(unsafe.Pointer(&data)), p.w*p.h*4)
	at := func(x, y int) []byte { return px[(y*p.w+x)*4 : (y*p.w+x)*4+4] }
	if c := at(24, 8); c[2] != 255 || c[3] != 255 {
		t.Errorf("the top half is %v, want red (BGRA)", c)
	}
	if c := at(24, 22); c[3] != 0 {
		t.Errorf("the bottom half is %v, want clear", c)
	}
	if c := at(1, 8); c[3] != 0 {
		t.Errorf("the overflow is %v, want clear", c)
	}
	if root.Send(sel("mask")) == 0 {
		t.Error("the mask was not put back")
	}
}

// TestKageEffectMatchesWGSLTwinOnMetal verifies that a Kage grayscale effect,
// a Kage transition, and a Kage effect with an auxiliary image1 texture run on
// Metal and produce matching pixels against their WGSL twins.
func TestKageEffectMatchesWGSLTwinOnMetal(t *testing.T) {
	if !loadMetal() {
		t.Skip("no Metal device")
	}
	const w, h = 8, 4
	makeTex := func(fill func(x, y int) [4]byte) objc.ID {
		desc := objc.ID(objc.GetClass("MTLTextureDescriptor")).Send(
			sel("texture2DDescriptorWithPixelFormat:width:height:mipmapped:"), uint(mtlPixelFormatBGRA8Unorm), uint(w), uint(h), false)
		tex := mtlDevice.Send(sel("newTextureWithDescriptor:"), desc)
		px := make([]byte, w*h*4)
		for y := range h {
			for x := range w {
				c := fill(x, y)
				copy(px[(y*w+x)*4:], c[:])
			}
		}
		tex.Send(sel("replaceRegion:mipmapLevel:withBytes:bytesPerRow:"), mtlRegion{W: w, H: h, D: 1}, uint(0), unsafe.Pointer(&px[0]), uint(w*4))
		return tex
	}

	// 1. Grayscale: Kage vs WGSL over identical BGRA premultiplied content (red left, green right).
	content := makeTex(func(x, y int) [4]byte {
		if x < w/2 {
			return [4]byte{0, 0, 255, 255} // red in BGRA
		}
		return [4]byte{0, 255, 0, 255} // green in BGRA
	})
	defer content.Send(selRelease)

	wgslGray, err := wgsl.Compile(`fn shade(uv: vec2f) -> vec4f {
	let c = sample_content(uv);
	let y = dot(c.rgb, vec3f(0.2126, 0.7152, 0.0722));
	return vec4f(y, y, y, c.a);
}`)
	if err != nil {
		t.Fatal(err)
	}
	kageGray, err := shader.CompileFragment([]byte(`package main

func Fragment(dst vec4, pos vec2) vec4 {
	c := image0At(pos * image0Size() / rectSize())
	y := dot(c.rgb, vec3(0.2126, 0.7152, 0.0722))
	return vec4(y, y, y, c.a)
}
`))
	if err != nil {
		t.Fatal(err)
	}
	wgslPix := drawMetal(t, wgslGray.IR, []float64{w, h, 1, w, h, 0, 0, 0}, []objc.ID{content}, w, h)
	kagePix := drawMetal(t, kageGray, []float64{w, h, 1, w, h}, []objc.ID{content}, w, h)
	for _, pt := range [][2]int{{1, 1}, {2, 2}, {5, 1}, {6, 2}} {
		off := (pt[1]*w + pt[0]) * 4
		for c := range 4 {
			diff := int(wgslPix[off+c]) - int(kagePix[off+c])
			if diff < -1 || diff > 1 {
				t.Errorf("grayscale pixel (%d,%d) ch %d: kage=%d wgsl=%d", pt[0], pt[1], c, kagePix[off+c], wgslPix[off+c])
			}
		}
	}
	// Red luminance ≈ 0.2126*255 ≈ 54, green luminance ≈ 0.7152*255 ≈ 182.
	if rGray := kagePix[(1*w+1)*4]; rGray < 50 || rGray > 58 {
		t.Errorf("red half grayscale = %v, want ~54", kagePix[(1*w+1)*4:(1*w+1)*4+4])
	}
	if gGray := kagePix[(1*w+6)*4]; gGray < 178 || gGray > 186 {
		t.Errorf("green half grayscale = %v, want ~182", kagePix[(1*w+6)*4:(1*w+6)*4+4])
	}

	// 2. Kage effect with auxiliary image1 palette lookup: maps red -> blue, green -> yellow.
	palDesc := objc.ID(objc.GetClass("MTLTextureDescriptor")).Send(
		sel("texture2DDescriptorWithPixelFormat:width:height:mipmapped:"), uint(mtlPixelFormatRGBA8Unorm), uint(2), uint(1), false)
	palTex := mtlDevice.Send(sel("newTextureWithDescriptor:"), palDesc)
	defer palTex.Send(selRelease)
	// RGBA: texel 0 = yellow (255,255,0,255), texel 1 = blue (0,0,255,255).
	palPx := []byte{255, 255, 0, 255, 0, 0, 255, 255}
	palTex.Send(sel("replaceRegion:mipmapLevel:withBytes:bytesPerRow:"), mtlRegion{W: 2, H: 1, D: 1}, uint(0), unsafe.Pointer(&palPx[0]), uint(8))

	kageLut, err := shader.CompileFragment([]byte(`package main

func Fragment(dst vec4, pos vec2) vec4 {
	c := image0At(pos * image0Size() / rectSize())
	if c.r > 0.5 {
		return image1At(vec2(1.5, 0.5))
	}
	return image1At(vec2(0.5, 0.5))
}
`))
	if err != nil {
		t.Fatal(err)
	}
	lutPix := drawMetal(t, kageLut, []float64{w, h, 1, w, h, 2, 1}, []objc.ID{content, palTex}, w, h)
	left := lutPix[(1*w+1)*4:]
	right := lutPix[(1*w+6)*4:]
	// BGRA: left (was red) -> blue [255, 0, 0, 255]; right (was green) -> yellow [0, 255, 255, 255].
	if left[0] != 255 || left[1] != 0 || left[2] != 0 || left[3] != 255 {
		t.Errorf("auxiliary LUT left pixel = %v, want blue [255 0 0 255]", left[:4])
	}
	if right[0] != 0 || right[1] != 255 || right[2] != 255 || right[3] != 255 {
		t.Errorf("auxiliary LUT right pixel = %v, want yellow [0 255 255 255]", right[:4])
	}

	// 3. Kage transition (image0=from, image1=to, var Progress float) matches WGSL Crossfade.
	fromTex := makeTex(func(int, int) [4]byte { return [4]byte{0, 0, 255, 255} })
	toTex := makeTex(func(int, int) [4]byte { return [4]byte{255, 0, 0, 255} })
	defer fromTex.Send(selRelease)
	defer toTex.Send(selRelease)

	wgslCross, err := wgsl.Compile(wgsl.Crossfade)
	if err != nil {
		t.Fatal(err)
	}
	kageCross, err := shader.CompileFragment([]byte(`package main

var Progress float

func Fragment(dst vec4, pos vec2) vec4 {
	uv := pos / rectSize()
	return mix(image0At(uv * image0Size()), image1At(uv * image1Size()), Progress)
}
`))
	if err != nil {
		t.Fatal(err)
	}
	wgslTr := drawMetal(t, wgslCross.IR, []float64{w, h, 1, 0, 0, 0, 0, w, h, w, h, 0, 0.25, 0}, []objc.ID{blankTexture(), blankTexture(), fromTex, toTex}, w, h)
	kageTr := drawMetal(t, kageCross, []float64{w, h, 1, w, h, w, h, 0.25}, []objc.ID{fromTex, toTex}, w, h)
	off := (2*w + 4) * 4
	for c := range 4 {
		diff := int(wgslTr[off+c]) - int(kageTr[off+c])
		if diff < -1 || diff > 1 {
			t.Errorf("transition ch %d: kage=%d wgsl=%d", c, kageTr[off+c], wgslTr[off+c])
		}
	}
}

// TestComputeAtomicsCompileAndRunOnMetal verifies that the MSL emitted for all
// 11 WGSL atomic built-ins and var<workgroup> compiles cleanly with Metal and
// executes atomic increments on the GPU (#3389).
func TestComputeAtomicsCompileAndRunOnMetal(t *testing.T) {
	if !loadMetal() {
		t.Skip("no Metal device")
	}

	const allOpsSrc = `
struct IndirectArgs {
	vertexCount: u32,
	instanceCount: atomic<u32>,
	firstVertex: u32,
	firstInstance: u32,
}

@group(0) @binding(0) var<storage, read_write> ubuf: array<atomic<u32>>;
@group(0) @binding(1) var<storage, read_write> ibuf: array<atomic<i32>>;
@group(0) @binding(2) var<storage, read_write> indirect: IndirectArgs;

var<workgroup> wgCount: atomic<u32>;
var<workgroup> wgSigned: array<atomic<i32>, 4>;

fn bumpWG(lidx: u32) -> u32 {
	_ = atomicMin(&wgSigned[lidx & 3u], -4i);
	return atomicAdd(&wgCount, 1u);
}

@compute @workgroup_size(8)
fn all_atomics(
	@builtin(global_invocation_id) gid: vec3<u32>,
	@builtin(local_invocation_index) lidx: u32,
) {
	if (lidx == 0u) {
		atomicStore(&wgCount, 0u);
		atomicStore(&wgSigned[0], 0i);
	}
	workgroupBarrier();
	let _ = bumpWG(lidx);
	workgroupBarrier();

	let _ = atomicAdd(&indirect.instanceCount, 1u);
	if (gid.x == 0u) {
		atomicStore(&ubuf[0], 10u);
		let _ = atomicLoad(&ubuf[0]);
		let _ = atomicAdd(&ubuf[0], 5u);
		let _ = atomicSub(&ubuf[0], 2u);
		let _ = atomicMax(&ubuf[0], 20u);
		let _ = atomicMin(&ubuf[0], 15u);
		let _ = atomicAnd(&ubuf[0], 0xFFu);
		let _ = atomicOr(&ubuf[0], 0x100u);
		let _ = atomicXor(&ubuf[0], 1u);
		let _ = atomicExchange(&ubuf[0], 7u);
		let ur = atomicCompareExchangeWeak(&ubuf[0], 7u, 99u);
		if (ur.exchanged) {
			atomicStore(&ubuf[1], ur.old_value);
		}

		atomicStore(&ibuf[0], -10i);
		let _ = atomicLoad(&ibuf[0]);
		let _ = atomicAdd(&ibuf[0], 3i);
		let _ = atomicSub(&ibuf[0], 5i);
		let _ = atomicMax(&ibuf[0], -2i);
		let _ = atomicMin(&ibuf[0], -30i);
		let _ = atomicAnd(&ibuf[0], 0xFFi);
		let _ = atomicOr(&ibuf[0], 0x10i);
		let _ = atomicXor(&ibuf[0], 3i);
		let _ = atomicExchange(&ibuf[0], -8i);
		let ir = atomicCompareExchangeWeak(&ibuf[0], -8i, 42i);
		if (ir.exchanged) {
			atomicStore(&ibuf[1], ir.old_value);
		}
	}
	if (lidx == 0u) {
		let _ = atomicAdd(&ubuf[2], atomicLoad(&wgCount));
	}
}
`
	prog, err := wgsl.CompilePipeline(allOpsSrc)
	if err != nil {
		t.Fatalf("wgsl.CompilePipeline: %v", err)
	}
	mslOut, err := msl.CompilePipeline(prog.IR)
	if err != nil {
		t.Fatalf("msl.CompilePipeline: %v", err)
	}

	var errObj objc.ID
	lib := mtlDevice.Send(sel("newLibraryWithSource:options:error:"), NSString(mslOut.Source), objc.ID(0), unsafe.Pointer(&errObj))
	if lib == 0 {
		t.Fatalf("Metal compile error: %s\n%s", GoString(errObj.Send(sel("localizedDescription"))), mslOut.Source)
	}
	defer lib.Send(selRelease)
	fn := lib.Send(sel("newFunctionWithName:"), NSString(mslOut.ComputeEntry))
	if fn == 0 {
		t.Fatalf("Metal missing compute entry %q", mslOut.ComputeEntry)
	}
	defer fn.Send(selRelease)
	pso := mtlDevice.Send(sel("newComputePipelineStateWithFunction:error:"), fn, unsafe.Pointer(&errObj))
	if pso == 0 {
		t.Fatalf("Metal compute PSO error: %s", GoString(errObj.Send(sel("localizedDescription"))))
	}
	defer pso.Send(selRelease)

	// Dispatch 2 threadgroups of 8 threads (= 16 invocations) and verify GPU results.
	ubufData := [4]uint32{}
	ibufData := [4]int32{}
	indData := [4]uint32{3, 0, 0, 0}
	mkBuf := func(ptr unsafe.Pointer, size uint) objc.ID {
		b := mtlDevice.Send(sel("newBufferWithBytes:length:options:"), ptr, size, uint(0))
		if b == 0 {
			t.Fatal("Metal newBufferWithBytes failed")
		}
		return b
	}
	b0 := mkBuf(unsafe.Pointer(&ubufData[0]), 16)
	defer b0.Send(selRelease)
	b1 := mkBuf(unsafe.Pointer(&ibufData[0]), 16)
	defer b1.Send(selRelease)
	b2 := mkBuf(unsafe.Pointer(&indData[0]), 16)
	defer b2.Send(selRelease)

	cb := mtlQueue.Send(sel("commandBuffer"))
	enc := cb.Send(sel("computeCommandEncoder"))
	enc.Send(sel("setComputePipelineState:"), pso)
	enc.Send(sel("setBuffer:offset:atIndex:"), b0, uint(0), uint(0))
	enc.Send(sel("setBuffer:offset:atIndex:"), b1, uint(0), uint(1))
	enc.Send(sel("setBuffer:offset:atIndex:"), b2, uint(0), uint(2))
	type mtlSize struct{ W, H, D uint }
	enc.Send(sel("dispatchThreadgroups:threadsPerThreadgroup:"), mtlSize{2, 1, 1}, mtlSize{8, 1, 1})
	enc.Send(sel("endEncoding"))
	cb.Send(sel("commit"))
	cb.Send(sel("waitUntilCompleted"))
	const mtlCommandBufferStatusCompleted = 4
	if status := objc.Send[uint](cb, sel("status")); status != mtlCommandBufferStatusCompleted {
		t.Fatalf("Metal compute command status %d: %s", status, GoString(cb.Send(sel("error")).Send(sel("localizedDescription"))))
	}

	gotU := unsafe.Slice((*uint32)(objc.Send[unsafe.Pointer](b0, sel("contents"))), 4)
	gotI := unsafe.Slice((*int32)(objc.Send[unsafe.Pointer](b1, sel("contents"))), 4)
	gotInd := unsafe.Slice((*uint32)(objc.Send[unsafe.Pointer](b2, sel("contents"))), 4)
	if gotU[0] != 99 || gotU[1] != 7 || gotU[2] != 16 {
		t.Errorf("Metal ubuf = %v, want [99 7 16 0]", gotU)
	}
	if gotI[0] != 42 || gotI[1] != -8 {
		t.Errorf("Metal ibuf = %v, want [42 -8 0 0]", gotI)
	}
	if gotInd[0] != 3 || gotInd[1] != 16 {
		t.Errorf("Metal indirect args = %v, want [3 16 0 0]", gotInd)
	}
}

// TestComputeArrayLengthOnMetal dispatches > 16 elements on Metal and verifies
// that arrayLength(&dst), arrayLength(&sbuf.items), helper-called arrayLength,
// and the underflow guard on an undersized struct buffer all return exact
// element counts instead of sizeof(T*) or sizeof(T).
func TestComputeArrayLengthOnMetal(t *testing.T) {
	if !loadMetal() {
		t.Skip("no Metal device")
	}

	const src = `
struct StructBuf {
	count: u32,
	items: array<vec3<f32>>,
}

@group(0) @binding(0) var<storage, read_write> dst: array<u32>;
@group(0) @binding(1) var<storage, read_write> sbuf: StructBuf;
@group(0) @binding(2) var<storage, read> tiny: StructBuf;

fn dst_len_helper() -> u32 {
	return arrayLength(&dst);
}

@compute @workgroup_size(8)
fn cs_main(@builtin(global_invocation_id) gid: vec3<u32>) {
	let n_dst = arrayLength(&dst);
	if (gid.x < n_dst) {
		dst[gid.x] = n_dst + gid.x;
	}
	let n_items = arrayLength(&sbuf.items);
	if (gid.x < n_items) {
		sbuf.items[gid.x].z = f32(gid.x + 1u);
	}
	if (gid.x == 0u) {
		sbuf.count = n_items;
		sbuf.items[0].x = f32(arrayLength(&tiny.items));
		sbuf.items[0].y = f32(dst_len_helper());
	}
}
`
	prog, err := wgsl.CompilePipeline(src)
	if err != nil {
		t.Fatalf("wgsl.CompilePipeline: %v", err)
	}
	mslOut, err := msl.CompilePipeline(prog.IR)
	if err != nil {
		t.Fatalf("msl.CompilePipeline: %v", err)
	}
	if len(mslOut.BufferSizeBindings) != 3 {
		t.Fatalf("BufferSizeBindings = %+v, want 3 entries", mslOut.BufferSizeBindings)
	}

	var errObj objc.ID
	lib := mtlDevice.Send(sel("newLibraryWithSource:options:error:"), NSString(mslOut.Source), objc.ID(0), unsafe.Pointer(&errObj))
	if lib == 0 {
		t.Fatalf("Metal compile error: %s\n%s", GoString(errObj.Send(sel("localizedDescription"))), mslOut.Source)
	}
	defer lib.Send(selRelease)
	fn := lib.Send(sel("newFunctionWithName:"), NSString(mslOut.ComputeEntry))
	if fn == 0 {
		t.Fatalf("Metal missing compute entry %q", mslOut.ComputeEntry)
	}
	defer fn.Send(selRelease)
	pso := mtlDevice.Send(sel("newComputePipelineStateWithFunction:error:"), fn, unsafe.Pointer(&errObj))
	if pso == 0 {
		t.Fatalf("Metal compute PSO error: %s", GoString(errObj.Send(sel("localizedDescription"))))
	}
	defer pso.Send(selRelease)

	const (
		dstElems  = 64 // > 16 elements (256 bytes)
		itemElems = 24 // > 16 elements (16-byte header + 24 * 16 = 400 bytes)
		tinyBytes = 8  // < 16-byte items offset -> must clamp to 0 elements
		dstBytes  = dstElems * 4
		sbufBytes = 16 + itemElems*16
	)
	dstInit := make([]byte, dstBytes)
	sbufInit := make([]byte, sbufBytes)
	tinyInit := make([]byte, tinyBytes)
	mkBuf := func(data []byte) objc.ID {
		b := mtlDevice.Send(sel("newBufferWithBytes:length:options:"), unsafe.Pointer(&data[0]), uint(len(data)), uint(0))
		if b == 0 {
			t.Fatal("Metal newBufferWithBytes failed")
		}
		return b
	}
	b0 := mkBuf(dstInit)
	defer b0.Send(selRelease)
	b1 := mkBuf(sbufInit)
	defer b1.Send(selRelease)
	b2 := mkBuf(tinyInit)
	defer b2.Send(selRelease)

	byteSizes := map[uint32]uint32{
		0: dstBytes,
		1: sbufBytes,
		2: tinyBytes,
	}
	sizes := make([]uint32, len(mslOut.BufferSizeBindings))
	for i, bs := range mslOut.BufferSizeBindings {
		sizes[i] = byteSizes[bs.Binding]
	}

	cb := mtlQueue.Send(sel("commandBuffer"))
	enc := cb.Send(sel("computeCommandEncoder"))
	enc.Send(sel("setComputePipelineState:"), pso)
	enc.Send(sel("setBuffer:offset:atIndex:"), b0, uint(0), uint(0))
	enc.Send(sel("setBuffer:offset:atIndex:"), b1, uint(0), uint(1))
	enc.Send(sel("setBuffer:offset:atIndex:"), b2, uint(0), uint(2))
	enc.Send(sel("setBytes:length:atIndex:"), unsafe.Pointer(&sizes[0]), uint(len(sizes)*4), uint(mslOut.BufferSizesSlot))
	type mtlSize struct{ W, H, D uint }
	enc.Send(sel("dispatchThreadgroups:threadsPerThreadgroup:"), mtlSize{dstElems / 8, 1, 1}, mtlSize{8, 1, 1})
	enc.Send(sel("endEncoding"))
	cb.Send(sel("commit"))
	cb.Send(sel("waitUntilCompleted"))
	const mtlCommandBufferStatusCompleted = 4
	if status := objc.Send[uint](cb, sel("status")); status != mtlCommandBufferStatusCompleted {
		t.Fatalf("Metal compute command status %d: %s", status, GoString(cb.Send(sel("error")).Send(sel("localizedDescription"))))
	}

	gotDst := unsafe.Slice((*uint32)(objc.Send[unsafe.Pointer](b0, sel("contents"))), dstElems)
	for i := range dstElems {
		want := uint32(dstElems + i)
		if gotDst[i] != want {
			t.Fatalf("dst[%d] = %d, want %d", i, gotDst[i], want)
		}
	}

	sbufWords := unsafe.Slice((*uint32)(objc.Send[unsafe.Pointer](b1, sel("contents"))), sbufBytes/4)
	if sbufWords[0] != itemElems {
		t.Fatalf("sbuf.count = %d, want %d", sbufWords[0], itemElems)
	}
	sbufFloats := unsafe.Slice((*float32)(objc.Send[unsafe.Pointer](b1, sel("contents"))), sbufBytes/4)
	if got := sbufFloats[4]; got != 0 {
		t.Fatalf("sbuf.items[0].x (tiny underflow guard) = %v, want 0", got)
	}
	if got := sbufFloats[5]; got != float32(dstElems) {
		t.Fatalf("sbuf.items[0].y (helper arrayLength) = %v, want %v", got, float32(dstElems))
	}
	for i := range itemElems {
		got := sbufFloats[4+i*4+2]
		want := float32(i + 1)
		if got != want {
			t.Fatalf("sbuf.items[%d].z = %v, want %v", i, got, want)
		}
	}
}
