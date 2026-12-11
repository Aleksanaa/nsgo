package gpu

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/png"
	"math"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
	"weak"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// liveScopeCleanups counts the cleanups the package has registered on scopes and not taken off or run, by wrapping core's hook for the test.
func liveScopeCleanups(t *testing.T) *atomic.Int64 {
	orig := driver.ScopeCleanup
	live := new(atomic.Int64)
	driver.ScopeCleanup = func(scope any, fn func()) func() {
		live.Add(1)
		var done atomic.Bool
		end := func() {
			if done.CompareAndSwap(false, true) {
				live.Add(-1)
			}
		}
		remove := orig(scope, func() { end(); fn() })
		return func() { end(); remove() }
	}
	t.Cleanup(func() { driver.ScopeCleanup = orig })
	return live
}

// A frame that creates and closes bind groups must not grow the device for its lifetime: a closed group and its layout leave the lists a restore walks.
func TestClosedBindGroupsLeaveTheRestoreLists(t *testing.T) {
	d := newDevice(nil, nil, 1, 64, 64, FormatRGBA8Unorm, ColorSpaceDefault, 2, Limits{}, Features{}, nil, AdapterInfo{})
	layouts, groups := len(d.retainedLayouts), len(d.retainedBindGroups)
	for range 16 {
		l, err := d.CreateBindGroupLayout(nil, nil)
		if err != nil {
			t.Fatalf("CreateBindGroupLayout = %v", err)
		}
		g, err := d.CreateBindGroupDesc(nil, BindGroupDesc{Layout: l})
		if err != nil {
			t.Fatalf("CreateBindGroupDesc = %v", err)
		}
		if err := g.Close(); err != nil {
			t.Fatalf("BindGroup.Close = %v", err)
		}
		if err := l.Close(); err != nil {
			t.Fatalf("BindGroupLayout.Close = %v", err)
		}
	}
	if got := len(d.retainedLayouts); got != layouts {
		t.Fatalf("retainedLayouts after the closes = %d, want %d", got, layouts)
	}
	if got := len(d.retainedBindGroups); got != groups {
		t.Fatalf("retainedBindGroups after the closes = %d, want %d", got, groups)
	}
}

// A restore rebuilds every open bind group and layout and none that a close removed.
func TestRestoreKeepsOnlyOpenBindGroups(t *testing.T) {
	d := newDevice(nil, nil, 1, 64, 64, FormatRGBA8Unorm, ColorSpaceDefault, 2, Limits{}, Features{}, nil, AdapterInfo{})
	d.retainResources = true
	openLayout, err := d.CreateBindGroupLayout(nil, nil)
	if err != nil {
		t.Fatalf("CreateBindGroupLayout = %v", err)
	}
	openGroup, err := d.CreateBindGroupDesc(nil, BindGroupDesc{Layout: openLayout})
	if err != nil {
		t.Fatalf("CreateBindGroupDesc = %v", err)
	}
	closedLayout, err := d.CreateBindGroupLayout(nil, nil)
	if err != nil {
		t.Fatalf("CreateBindGroupLayout = %v", err)
	}
	closedGroup, err := d.CreateBindGroupDesc(nil, BindGroupDesc{Layout: closedLayout})
	if err != nil {
		t.Fatalf("CreateBindGroupDesc = %v", err)
	}
	if err := closedGroup.Close(); err != nil {
		t.Fatalf("BindGroup.Close = %v", err)
	}
	if err := closedLayout.Close(); err != nil {
		t.Fatalf("BindGroupLayout.Close = %v", err)
	}

	restored := newDevice(nil, nil, 2, 64, 64, FormatRGBA8Unorm, ColorSpaceDefault, 2, Limits{}, Features{}, nil, AdapterInfo{})
	restored.retainResources = true
	restored.restoreRetainedFrom(d)

	if len(restored.retainedLayouts) != 1 || restored.retainedLayouts[0] != openLayout {
		t.Fatalf("restored layouts = %v, want the open one", restored.retainedLayouts)
	}
	if len(restored.retainedBindGroups) != 1 || restored.retainedBindGroups[0] != openGroup {
		t.Fatalf("restored bind groups = %v, want the open one", restored.retainedBindGroups)
	}
	if !openGroup.Valid() {
		t.Fatal("the restored bind group is not valid on the new device")
	}
}

// Creating and closing resources N times under one scope keeps both the scope's cleanups and the device's retained lists at a constant size (#2339).
func TestClosedResourcesLeaveScopeAndRetainedLists(t *testing.T) {
	live := liveScopeCleanups(t)
	cx := core.NewRoot(core.RootOptions{})
	defer cx.Dispose()

	d := newDevice(nil, cx, 1, 64, 64, FormatRGBA8Unorm, ColorSpaceDefault, 2, Limits{MaxBindGroups: 4}, Features{
		TimestampQueries: true,
		Compute:          true,
	}, nil, AdapterInfo{})
	d.retainResources = true

	const vertWGSL = `
@vertex
fn vs_main(@builtin(vertex_index) idx: u32) -> @builtin(position) vec4<f32> {
	return vec4<f32>(0.0, 0.0, 0.0, 1.0);
}
`
	const fragWGSL = `
@fragment
fn fs_main() -> @location(0) vec4<f32> {
	return vec4<f32>(1.0, 0.0, 0.0, 1.0);
}
`
	const compWGSL = `
@compute @workgroup_size(1)
fn cs_main() {}
`
	vs, err := CompileShader(ShaderDesc{Source: vertWGSL})
	if err != nil {
		t.Fatalf("CompileShader vert: %v", err)
	}
	fs, err := CompileShader(ShaderDesc{Source: fragWGSL})
	if err != nil {
		t.Fatalf("CompileShader frag: %v", err)
	}
	cs, err := CompileShader(ShaderDesc{Source: compWGSL})
	if err != nil {
		t.Fatalf("CompileShader comp: %v", err)
	}

	for range 20 {
		buf, err := d.CreateBuffer(cx, BufferDesc{Size: 16, Usage: UsageVertex, Retained: true})
		if err != nil {
			t.Fatalf("CreateBuffer: %v", err)
		}
		rt, err := d.CreateRenderTarget(cx, RenderTargetDesc{
			Width:       32,
			Height:      32,
			ColorFormat: FormatRGBA8Unorm,
			DepthFormat: FormatDepth24Plus,
			Retained:    true,
		})
		if err != nil {
			t.Fatalf("CreateRenderTarget: %v", err)
		}
		samp, err := d.CreateSampler(cx, SamplerDesc{Retained: true})
		if err != nil {
			t.Fatalf("CreateSampler: %v", err)
		}
		layout, err := d.CreateBindGroupLayout(cx, nil)
		if err != nil {
			t.Fatalf("CreateBindGroupLayout: %v", err)
		}
		bg, err := d.CreateBindGroupDesc(cx, BindGroupDesc{Layout: layout})
		if err != nil {
			t.Fatalf("CreateBindGroupDesc: %v", err)
		}
		pipe, err := d.CreatePipeline(cx, PipelineDesc{
			Vertex:   ShaderStage{Module: vs},
			Fragment: ShaderStage{Module: fs},
			Retained: true,
		})
		if err != nil {
			t.Fatalf("CreatePipeline: %v", err)
		}
		cp, err := d.CreateComputePipeline(cx, ComputePipelineDesc{
			Compute: ShaderStage{Module: cs},
		})
		if err != nil {
			t.Fatalf("CreateComputePipeline: %v", err)
		}
		tq, err := d.CreateTimestampQuery(cx, "pass")
		if err != nil {
			t.Fatalf("CreateTimestampQuery: %v", err)
		}
		rb, err := d.CreateRingBuffer(cx, RingBufferDesc{
			Usage:    UsageUniform,
			SlotSize: 64,
		})
		if err != nil {
			t.Fatalf("CreateRingBuffer: %v", err)
		}

		for _, c := range []interface{ Close() error }{rb, tq, cp, pipe, bg, layout, samp, rt, buf} {
			if err := c.Close(); err != nil {
				t.Fatalf("Close: %v", err)
			}
		}
	}

	if got := live.Load(); got != 0 {
		t.Fatalf("closed resources left %d cleanups on the scope, want 0", got)
	}
	if len(d.retainedBuffers) != 0 || len(d.retainedTextures) != 0 ||
		len(d.retainedSamplers) != 0 || len(d.retainedLayouts) != 0 ||
		len(d.retainedBindGroups) != 0 || len(d.retainedPipelines) != 0 ||
		len(d.retainedComputePipelines) != 0 {
		t.Fatalf("retained lists not empty: bufs=%d texs=%d samps=%d layouts=%d bgs=%d pipes=%d cpipes=%d",
			len(d.retainedBuffers), len(d.retainedTextures), len(d.retainedSamplers),
			len(d.retainedLayouts), len(d.retainedBindGroups), len(d.retainedPipelines),
			len(d.retainedComputePipelines))
	}
}

// Disposing a scope closes every resource still open on it, last created first, and leaves later Close calls as no-ops.
func TestScopeDisposalClosesRemainingResources(t *testing.T) {
	live := liveScopeCleanups(t)
	root := core.NewRoot(core.RootOptions{})
	defer root.Dispose()
	child := root.Child()

	d := newDevice(nil, root, 1, 64, 64, FormatRGBA8Unorm, ColorSpaceDefault, 2, Limits{}, Features{}, nil, AdapterInfo{})

	closedEarly, err := d.CreateBuffer(child, BufferDesc{Size: 16, Usage: UsageVertex, Retained: true})
	if err != nil {
		t.Fatalf("CreateBuffer early: %v", err)
	}
	if err := closedEarly.Close(); err != nil {
		t.Fatalf("Close early: %v", err)
	}

	openBuf, err := d.CreateBuffer(child, BufferDesc{Size: 16, Usage: UsageVertex, Retained: true})
	if err != nil {
		t.Fatalf("CreateBuffer open: %v", err)
	}
	openTex, err := d.CreateTexture(child, TextureDesc{Width: 4, Height: 4, Format: FormatRGBA8Unorm, Usage: TextureSampled, Retained: true})
	if err != nil {
		t.Fatalf("CreateTexture open: %v", err)
	}

	if got := live.Load(); got != 2 {
		t.Fatalf("live cleanups before Dispose = %d, want 2", got)
	}
	ops := len(d.pendingOps)
	child.Dispose()

	if got := d.pendingOps[ops:]; len(got) != 2 || got[0].Kind != driver.GPUOpDestroyTexture || got[1].Kind != driver.GPUOpDestroyBuffer {
		t.Fatalf("Dispose destroyed %v, want the texture, then the buffer", got)
	}
	if openBuf.Valid() || !openBuf.closed {
		t.Fatal("openBuf should be closed after scope disposal")
	}
	if openTex.Valid() || !openTex.closed {
		t.Fatal("openTex should be closed after scope disposal")
	}
	if got := live.Load(); got != 0 {
		t.Fatalf("live cleanups after Dispose = %d, want 0", got)
	}
	if len(d.retainedBuffers) != 0 || len(d.retainedTextures) != 0 {
		t.Fatalf("retained lists after Dispose: bufs=%d texs=%d, want 0", len(d.retainedBuffers), len(d.retainedTextures))
	}
	if err := openBuf.Close(); err != nil {
		t.Fatalf("post-dispose Close(openBuf): %v", err)
	}
	if err := openTex.Close(); err != nil {
		t.Fatalf("post-dispose Close(openTex): %v", err)
	}
}

// Resources created while an effect runs belong to the effect, as Scope.Cleanup's do, whichever scope is passed: they close when it runs again, and do not take a resource created under the scope outside it with them.
func TestResourcesCreatedInAnEffectBelongToIt(t *testing.T) {
	live := liveScopeCleanups(t)
	var (
		d        *Device
		inEffect []*Buffer
		long     *Buffer
		size     *core.Signal[int]
	)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		size = core.NewSignal(cx, 16)
		return View(cx, ViewProps{
			TestID: "effect-gpu",
			Style:  core.Style{Width: core.Pt(32), Height: core.Pt(32)},
			OnReady: func(dev *Device) {
				d = dev
				cx.Effect(func() {
					b, err := d.CreateBuffer(cx, BufferDesc{Size: uint64(size.Get()), Usage: UsageVertex})
					if err != nil {
						t.Errorf("CreateBuffer in effect: %v", err)
						return
					}
					inEffect = append(inEffect, b)
				})
				var err error
				if long, err = d.CreateBuffer(cx, BufferDesc{Size: 16, Usage: UsageVertex}); err != nil {
					t.Errorf("CreateBuffer: %v", err)
				}
			},
		})
	}, nsgotest.Size(32, 32))
	app.Settle()
	if d == nil || len(inEffect) != 1 || long == nil {
		t.Fatalf("device ready %v, effect buffers %d, long-lived %v", d != nil, len(inEffect), long != nil)
	}
	base := live.Load()
	for i := range 5 {
		app.Post(func() { size.Set(32 + 16*i) })
		app.Settle()
	}
	if len(inEffect) != 6 {
		t.Fatalf("effect ran %d times, want 6", len(inEffect))
	}
	for i, b := range inEffect[:5] {
		if b.Valid() {
			t.Fatalf("buffer %d from an earlier effect run is still open", i)
		}
	}
	if !inEffect[5].Valid() || !long.Valid() {
		t.Fatalf("open buffers closed: latest effect's %v, long-lived %v", inEffect[5].Valid(), long.Valid())
	}
	if got := live.Load(); got != base {
		t.Fatalf("live cleanups went from %d to %d over the effect's runs", base, got)
	}
}

// Losing and restoring the device again and again leaves the view's scope holding what it held after the first restore, as a restore reuses each resource's cleanup instead of registering a new one per device.
func TestRepeatedDeviceLossKeepsTheScopeBounded(t *testing.T) {
	live := liveScopeCleanups(t)
	var kept *Buffer
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return View(cx, ViewProps{
			TestID:          "loss-gpu",
			RetainResources: true,
			Style:           core.Style{Width: core.Pt(32), Height: core.Pt(32)},
			OnReady: func(d *Device) {
				if d.Epoch() > 1 {
					return
				}
				var err error
				if kept, err = d.CreateBuffer(cx, BufferDesc{Size: 16, Usage: UsageVertex}); err != nil {
					t.Errorf("CreateBuffer: %v", err)
				}
			},
		})
	}, nsgotest.Size(32, 32))
	app.TriggerGPUDeviceLostWithReason("id:loss-gpu", nsgotest.GPULostReset, "reset")
	app.RestoreGPUDevice("id:loss-gpu")
	base := live.Load()
	for range 5 {
		app.TriggerGPUDeviceLostWithReason("id:loss-gpu", nsgotest.GPULostReset, "reset")
		app.RestoreGPUDevice("id:loss-gpu")
	}
	if kept == nil || !kept.Valid() || kept.Epoch() != 7 {
		t.Fatalf("retained buffer not restored: %v", kept)
	}
	if got := live.Load(); got != base {
		t.Fatalf("live cleanups went from %d to %d over five losses", base, got)
	}
}

func makeSolidTestPNG(t *testing.T, w, h int, c color.NRGBA) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.SetNRGBA(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("png.Encode: %v", err)
	}
	return buf.Bytes()
}

// Retained compute pipelines (via ViewProps.RetainResources or ComputePipelineDesc.Retained)
// survive device loss and restore together with their bind group layouts, and can dispatch
// compute work immediately after restoration (#3836).
func TestRetainedComputePipelineRestoredAcrossDeviceLoss(t *testing.T) {
	const compWGSL = `
@group(0) @binding(0) var<storage, read_write> outBuf: array<u32>;

@compute @workgroup_size(1)
fn cs_main(@builtin(global_invocation_id) gid: vec3<u32>) {
	outBuf[gid.x] = gid.x + 42u;
}
`
	mod, err := CompileShader(ShaderDesc{Source: compWGSL})
	if err != nil {
		t.Fatalf("CompileShader: %v", err)
	}

	var (
		curDev  *Device
		storage *Buffer
		layout  *BindGroupLayout
		bg      *BindGroup
		cp      *ComputePipeline
	)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return View(cx, ViewProps{
			TestID:          "compute-loss",
			RetainResources: true,
			Style:           core.Style{Width: core.Pt(16), Height: core.Pt(16)},
			OnReady: func(d *Device) {
				curDev = d
				if d.Epoch() > 1 {
					return
				}
				var err error
				storage, err = d.CreateBuffer(cx, BufferDesc{
					Size:  16,
					Usage: UsageStorage | UsageCopySrc,
				})
				if err != nil {
					t.Errorf("CreateBuffer: %v", err)
					return
				}
				layout, err = d.CreateBindGroupLayout(cx, []BindGroupLayoutEntry{
					{Binding: 0, Visibility: StageCompute, Type: BindingStorage},
				})
				if err != nil {
					t.Errorf("CreateBindGroupLayout: %v", err)
					return
				}
				bg, err = d.CreateBindGroup(cx, layout, []BindGroupEntry{
					{Binding: 0, Buffer: storage},
				})
				if err != nil {
					t.Errorf("CreateBindGroup: %v", err)
					return
				}
				cp, err = d.CreateComputePipeline(cx, ComputePipelineDesc{
					Label:   "fill-42",
					Compute: ShaderStage{Module: mod},
					Layouts: []*BindGroupLayout{layout},
				})
				if err != nil {
					t.Errorf("CreateComputePipeline: %v", err)
				}
			},
		})
	}, nsgotest.Size(16, 16))
	app.Settle()

	if cp == nil || !cp.Valid() || cp.Epoch() != 1 {
		t.Fatalf("initial compute pipeline invalid: cp=%v", cp)
	}

	app.TriggerGPUDeviceLostWithReason("id:compute-loss", nsgotest.GPULostReset, "reset")
	if cp.Valid() {
		t.Fatal("compute pipeline should be invalid while device is lost")
	}

	app.RestoreGPUDevice("id:compute-loss")
	if !cp.Valid() || cp.Epoch() != 2 {
		t.Fatalf("retained compute pipeline not restored: valid=%v epoch=%d", cp.Valid(), cp.Epoch())
	}
	if !layout.Valid() || layout.Epoch() != 2 || !bg.Valid() || bg.Epoch() != 2 {
		t.Fatalf("compute pipeline dependencies not restored: layout=%v/%d bg=%v/%d", layout.Valid(), layout.Epoch(), bg.Valid(), bg.Epoch())
	}

	// Dispatch the restored compute pipeline on epoch 2 and verify output via ReadBuffer.
	var got []byte
	var readErr error
	app.Post(func() {
		enc := curDev.BeginEncoder()
		pass := enc.BeginComputePass()
		pass.SetPipeline(cp)
		pass.SetBindGroup(0, bg)
		pass.Dispatch(4, 1, 1)
		pass.End()
		curDev.Submit(enc.Finish())
		curDev.ReadBuffer(storage, 0, 16, func(data []byte, err error) {
			got, readErr = data, err
		})
	})
	app.Settle()

	if readErr != nil {
		t.Fatalf("ReadBuffer after restore: %v", readErr)
	}
	if len(got) != 16 {
		t.Fatalf("ReadBuffer len = %d, want 16", len(got))
	}
	for i := range 4 {
		v := uint32(got[i*4]) | uint32(got[i*4+1])<<8 | uint32(got[i*4+2])<<16 | uint32(got[i*4+3])<<24
		if v != uint32(i+42) {
			t.Fatalf("outBuf[%d] = %d, want %d", i, v, i+42)
		}
	}
}

// Per-descriptor ComputePipelineDesc.Retained restores a compute pipeline and its
// non-retained layout even when ViewProps.RetainResources is false (#3836).
func TestComputePipelineDescRetainedRestoresNeededLayout(t *testing.T) {
	const compWGSL = `
@group(0) @binding(0) var<storage, read_write> outBuf: array<u32>;
@compute @workgroup_size(1) fn cs_main() { outBuf[0] = 1u; }
`
	mod, err := CompileShader(ShaderDesc{Source: compWGSL})
	if err != nil {
		t.Fatalf("CompileShader: %v", err)
	}
	d1 := newDevice(nil, nil, 1, 16, 16, FormatRGBA8Unorm, ColorSpaceDefault, 2, Limits{MaxBindGroups: 4}, Features{Compute: true, StorageBuffers: true}, nil, AdapterInfo{})
	layout, err := d1.CreateBindGroupLayout(nil, []BindGroupLayoutEntry{
		{Binding: 0, Visibility: StageCompute, Type: BindingStorage},
	})
	if err != nil {
		t.Fatalf("CreateBindGroupLayout: %v", err)
	}
	kept, err := d1.CreateComputePipeline(nil, ComputePipelineDesc{
		Compute:  ShaderStage{Module: mod},
		Layouts:  []*BindGroupLayout{layout},
		Retained: true,
	})
	if err != nil {
		t.Fatalf("CreateComputePipeline kept: %v", err)
	}
	ephemeral, err := d1.CreateComputePipeline(nil, ComputePipelineDesc{
		Compute: ShaderStage{Module: mod},
		Layouts: []*BindGroupLayout{layout},
	})
	if err != nil {
		t.Fatalf("CreateComputePipeline ephemeral: %v", err)
	}
	d1.invalidate(LostReset, "reset")

	d2 := newDevice(nil, nil, 2, 16, 16, FormatRGBA8Unorm, ColorSpaceDefault, 2, Limits{MaxBindGroups: 4}, Features{Compute: true, StorageBuffers: true}, nil, AdapterInfo{})
	d2.restoreRetainedFrom(d1)

	if !layout.Valid() || layout.Epoch() != 2 {
		t.Fatalf("layout needed by retained compute pipeline was not restored: valid=%v epoch=%d", layout.Valid(), layout.Epoch())
	}
	if !kept.Valid() || kept.Epoch() != 2 {
		t.Fatalf("retained compute pipeline not restored: valid=%v epoch=%d", kept.Valid(), kept.Epoch())
	}
	if ephemeral.Valid() || ephemeral.Epoch() != 1 {
		t.Fatalf("non-retained compute pipeline should stay invalid: valid=%v epoch=%d", ephemeral.Valid(), ephemeral.Epoch())
	}
	if len(d2.retainedComputePipelines) != 1 || d2.retainedComputePipelines[0] != kept {
		t.Fatalf("d2.retainedComputePipelines = %v, want [%v]", d2.retainedComputePipelines, kept)
	}
}

// Writing 1,000 distinct sub-rects to a retained texture keeps CPU shadow memory
// strictly bounded to <= 1x the texture's byte size and restores exact final pixels (#3836).
func TestRetainedTextureShadowMemoryBoundedAfter1000SubRectWrites(t *testing.T) {
	const texW, texH = 64, 64
	d1 := newDevice(nil, nil, 1, 64, 64, FormatRGBA8Unorm, ColorSpaceDefault, 2, Limits{}, Features{}, nil, AdapterInfo{})
	d1.retainResources = true

	tex, err := d1.CreateTexture(nil, TextureDesc{
		Width:  texW,
		Height: texH,
		Format: FormatRGBA8Unorm,
		Usage:  TextureSampled | TextureCopyDst | TextureCopySrc,
	})
	if err != nil {
		t.Fatalf("CreateTexture: %v", err)
	}

	// Reference CPU canvas tracking exact expected last-writer-wins pixels.
	want := make([]byte, texW*texH*4)

	for i := range 1000 {
		w := uint32(1 + (i % 8))
		h := uint32(1 + ((i / 3) % 8))
		ox := uint32((i * 13) % (texW - int(w) + 1))
		oy := uint32((i * 29) % (texH - int(h) + 1))
		r := byte((i * 37) & 0xff)
		g := byte((i * 73) & 0xff)
		b := byte((i * 113) & 0xff)
		a := byte(255)
		patch := make([]byte, w*h*4)
		for p := 0; p < len(patch); p += 4 {
			patch[p+0] = r
			patch[p+1] = g
			patch[p+2] = b
			patch[p+3] = a
		}
		d1.WriteTextureRegion(TextureWrite{
			Texture: tex,
			OriginX: ox,
			OriginY: oy,
			Width:   w,
			Height:  h,
		}, patch, DataLayout{BytesPerRow: w * 4, RowsPerImage: h})

		for y := range h {
			for x := range w {
				off := ((oy+y)*texW + (ox + x)) * 4
				want[off+0] = r
				want[off+1] = g
				want[off+2] = b
				want[off+3] = a
			}
		}
	}

	texBytes := tex.textureByteSize()
	shadowBytes := tex.shadowByteSize()
	if texBytes != texW*texH*4 {
		t.Fatalf("textureByteSize = %d, want %d", texBytes, texW*texH*4)
	}
	if shadowBytes == 0 || shadowBytes > texBytes {
		t.Fatalf("shadowByteSize after 1,000 sub-rect writes = %d, want in (0, %d] (<= 1x texture byte size)", shadowBytes, texBytes)
	}

	// Restore onto a real software device and verify every restored pixel matches want.
	d1.invalidate(LostReset, "reset")
	sr := NewSoftwareRenderer(64, 64, FormatRGBA8Unorm)
	defer sr.Close()
	d2 := sr.Device()
	d2.generation = 2
	d2.retainResources = true
	d2.restoreRetainedFrom(d1)

	// Restore should emit exactly 1 GPUOpWriteTexture for the single subresource, not 1,000.
	writeOps := 0
	for _, op := range d2.pendingOps {
		if op.Kind == driver.GPUOpWriteTexture {
			writeOps++
		}
	}
	if writeOps != 1 {
		t.Fatalf("restore emitted %d GPUOpWriteTexture ops, want 1", writeOps)
	}
	d2.flushOpsOnly()

	var got []byte
	var readErr error
	d2.ReadTexture(tex, TextureRegion{}, func(rgba []byte, err error) {
		got, readErr = rgba, err
	})
	d2.flushOpsOnly()
	if readErr != nil {
		t.Fatalf("ReadTexture: %v", readErr)
	}
	if !bytes.Equal(got, want) {
		for p := 0; p < len(want); p += 4 {
			if !bytes.Equal(got[p:p+4], want[p:p+4]) {
				t.Fatalf("restored pixel %d = %v, want %v", p/4, got[p:p+4], want[p:p+4])
			}
		}
	}
}

// Restoring a retained CreateTextureFromSource texture must not emit a conflicting
// placeholder GPUOpCreateTexture or replay shadowWrites before async decode completes,
// and must preserve post-load WriteTexture overlays and BindGroup sampling after restore (#3836).
func TestRetainedTextureFromSourceRestoreOrderingAndOverlay(t *testing.T) {
	redPNG := makeSolidTestPNG(t, 4, 4, color.NRGBA{220, 20, 30, 255})

	// 1. Verify op ordering on a standalone Device: restoreRetainedFrom emits ONLY
	// GPUOpCreateTextureFromSource (no placeholder GPUOpCreateTexture, no premature
	// GPUOpWriteTexture), and replays overlays strictly after GPUEventTextureSource.
	d1 := newDevice(nil, nil, 1, 16, 16, FormatRGBA8Unorm, ColorSpaceDefault, 2, Limits{}, Features{}, nil, AdapterInfo{})
	d1.retainResources = true
	var (
		initReqID uint64
		initTexID driver.GPUID
	)
	d1.submitFn = func(f driver.GPUFrame) {
		for _, op := range f.Ops {
			if op.Kind == driver.GPUOpCreateTextureFromSource && op.TextureSource != nil {
				initReqID = op.TextureSource.RequestID
				initTexID = op.ID
			}
		}
	}
	var loaded *Texture
	d1.CreateTextureFromSource(nil, core.ImageSource{Data: redPNG}, TextureDesc{
		Format: FormatRGBA8Unorm,
		Usage:  TextureSampled | TextureCopyDst | TextureCopySrc,
	}, func(tex *Texture, err error) {
		if err != nil {
			t.Fatalf("CreateTextureFromSource: %v", err)
		}
		loaded = tex
	})
	if initReqID == 0 {
		t.Fatal("expected initial GPUOpCreateTextureFromSource op")
	}
	d1.completeTextureSource(&driver.GPUEvent{
		Kind:      driver.GPUEventTextureSource,
		RequestID: initReqID,
		TextureID: initTexID,
		Width:     4,
		Height:    4,
		MipLevels: 1,
	})
	if loaded == nil {
		t.Fatal("expected loaded texture")
	}
	// Apply a 2x2 green overlay at (1, 1).
	green2x2 := []byte{
		10, 230, 40, 255, 10, 230, 40, 255,
		10, 230, 40, 255, 10, 230, 40, 255,
	}
	d1.WriteTextureRegion(TextureWrite{
		Texture: loaded,
		OriginX: 1,
		OriginY: 1,
		Width:   2,
		Height:  2,
	}, green2x2, DataLayout{BytesPerRow: 8, RowsPerImage: 2})
	d1.invalidate(LostReset, "reset")

	d2 := newDevice(nil, nil, 2, 16, 16, FormatRGBA8Unorm, ColorSpaceDefault, 2, Limits{}, Features{}, nil, AdapterInfo{})
	d2.retainResources = true
	d2.restoreRetainedFrom(d1)

	var (
		createTexOps    int
		sourceOps       int
		prematureWrites int
		restoreReqID    uint64
		restoreTexID    driver.GPUID
	)
	for _, op := range d2.pendingOps {
		switch op.Kind {
		case driver.GPUOpCreateTexture:
			createTexOps++
		case driver.GPUOpCreateTextureFromSource:
			sourceOps++
			if op.TextureSource != nil {
				restoreReqID = op.TextureSource.RequestID
				restoreTexID = op.ID
			}
		case driver.GPUOpWriteTexture:
			prematureWrites++
		}
	}
	if createTexOps != 0 {
		t.Fatalf("restore emitted %d placeholder GPUOpCreateTexture ops for source texture, want 0", createTexOps)
	}
	if sourceOps != 1 || restoreReqID == 0 {
		t.Fatalf("restore emitted %d GPUOpCreateTextureFromSource ops (reqID=%d), want 1 with non-zero RequestID", sourceOps, restoreReqID)
	}
	if prematureWrites != 0 {
		t.Fatalf("restore emitted %d GPUOpWriteTexture ops before GPUEventTextureSource, want 0", prematureWrites)
	}

	// Simulate an additional write while restore decode is still pending; it must also wait.
	blue1x1 := []byte{20, 40, 240, 255}
	d2.WriteTextureRegion(TextureWrite{
		Texture: loaded,
		OriginX: 3,
		OriginY: 3,
		Width:   1,
		Height:  1,
	}, blue1x1, DataLayout{BytesPerRow: 4, RowsPerImage: 1})
	for _, op := range d2.pendingOps {
		if op.Kind == driver.GPUOpWriteTexture {
			t.Fatal("WriteTexture during pending source restore must not emit GPUOpWriteTexture before source upload finishes")
		}
	}

	// Now simulate the backend finishing async decode and emitting GPUEventTextureSource.
	var flushedFrames []driver.GPUFrame
	d2.submitFn = func(f driver.GPUFrame) { flushedFrames = append(flushedFrames, f) }
	d2.pendingOps = nil // pretend initial restore frame was already submitted
	d2.completeTextureSource(&driver.GPUEvent{
		Kind:       driver.GPUEventTextureSource,
		Generation: 2,
		RequestID:  restoreReqID,
		TextureID:  restoreTexID,
		Width:      4,
		Height:     4,
		MipLevels:  1,
	})
	postWrites := 0
	for _, f := range flushedFrames {
		for _, op := range f.Ops {
			if op.Kind == driver.GPUOpWriteTexture {
				postWrites++
			}
		}
	}
	if postWrites != 2 {
		t.Fatalf("post-source-completion emitted %d GPUOpWriteTexture ops, want 2 (pre-loss green 2x2 + mid-restore blue 1x1)", postWrites)
	}

	// 2. End-to-end View test: retained CreateTextureFromSource + overlay + retained BindGroup
	// renders decoded red pixels AND green overlay pixels after device loss and restore.
	const quadWGSL = `
struct VSOut {
	@builtin(position) pos: vec4<f32>,
	@location(0) uv: vec2<f32>,
};
@vertex
fn vs_main(@builtin(vertex_index) i: u32) -> VSOut {
	var pos = array<vec2<f32>, 3>(vec2<f32>(-1.0, -1.0), vec2<f32>(3.0, -1.0), vec2<f32>(-1.0, 3.0));
	var uv = array<vec2<f32>, 3>(vec2<f32>(0.0, 1.0), vec2<f32>(2.0, 1.0), vec2<f32>(0.0, -1.0));
	var out: VSOut;
	out.pos = vec4<f32>(pos[i], 0.0, 1.0);
	out.uv = uv[i];
	return out;
}
@group(0) @binding(0) var srcTex: texture_2d<f32>;
@group(0) @binding(1) var srcSamp: sampler;
@fragment
fn fs_main(in: VSOut) -> @location(0) vec4<f32> {
	return textureSample(srcTex, srcSamp, in.uv);
}
`
	quadMod, err := CompileShader(ShaderDesc{Source: quadWGSL})
	if err != nil {
		t.Fatalf("CompileShader quad: %v", err)
	}

	var (
		viewDev  *Device
		srcTex   *Texture
		srcBG    *BindGroup
		srcPipe  *Pipeline
		srcError error
	)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return View(cx, ViewProps{
			TestID:          "src-restore",
			RetainResources: true,
			Style:           core.Style{Width: core.Pt(16), Height: core.Pt(16)},
			OnReady: func(d *Device) {
				viewDev = d
				if d.Epoch() > 1 {
					return
				}
				d.CreateTextureFromSource(cx, core.ImageSource{Data: redPNG}, TextureDesc{
					Format: FormatRGBA8Unorm,
					Usage:  TextureSampled | TextureCopyDst | TextureCopySrc,
				}, func(tex *Texture, err error) {
					if err != nil {
						srcError = err
						return
					}
					srcTex = tex
					d.WriteTextureRegion(TextureWrite{
						Texture: tex,
						OriginX: 1,
						OriginY: 1,
						Width:   2,
						Height:  2,
					}, green2x2, DataLayout{BytesPerRow: 8, RowsPerImage: 2})
					samp, err := d.CreateSampler(cx, SamplerDesc{MinFilter: FilterNearest, MagFilter: FilterNearest})
					if err != nil {
						srcError = err
						return
					}
					bgl, err := d.CreateBindGroupLayout(cx, []BindGroupLayoutEntry{
						{Binding: 0, Visibility: StageFragment, Type: BindingTexture},
						{Binding: 1, Visibility: StageFragment, Type: BindingSampler},
					})
					if err != nil {
						srcError = err
						return
					}
					srcBG, err = d.CreateBindGroup(cx, bgl, []BindGroupEntry{
						{Binding: 0, Texture: tex},
						{Binding: 1, Sampler: samp},
					})
					if err != nil {
						srcError = err
						return
					}
					srcPipe, err = d.CreatePipeline(cx, PipelineDesc{
						Vertex:   ShaderStage{Module: quadMod},
						Fragment: ShaderStage{Module: quadMod},
						Layouts:  []*BindGroupLayout{bgl},
						Targets:  []ColorTargetState{{Format: d.SurfaceFormat()}},
					})
					if err != nil {
						srcError = err
					}
				})
			},
		})
	}, nsgotest.Size(16, 16))
	app.Settle()
	if srcError != nil || srcTex == nil || srcBG == nil || srcPipe == nil {
		t.Fatalf("setup failed: err=%v tex=%v bg=%v pipe=%v", srcError, srcTex, srcBG, srcPipe)
	}

	app.TriggerGPUDeviceLostWithReason("id:src-restore", nsgotest.GPULostReset, "reset")
	app.RestoreGPUDevice("id:src-restore")

	// Render using the restored BindGroup & Pipeline without recreating any resource.
	app.Post(func() {
		enc := viewDev.BeginEncoder()
		rp := enc.BeginRenderPass(RenderPassDesc{
			ColorAttachments: []ColorAttachment{{
				LoadOp:     LoadClear,
				StoreOp:    StoreStore,
				ClearColor: core.RGBA(0x000000, 1),
			}},
		})
		rp.SetPipeline(srcPipe)
		rp.SetBindGroup(0, srcBG)
		rp.Draw(3, 0)
		rp.End()
		viewDev.Submit(enc.Finish())
	})
	app.Settle()

	img, err := app.GPUReadPixels("id:src-restore")
	if err != nil {
		t.Fatalf("GPUReadPixels: %v", err)
	}
	// Corner (1, 1) samples texel (0, 0) -> decoded red PNG [220, 20, 30, 255].
	corner := img.RGBAAt(1, 1)
	if corner.R < 200 || corner.G > 40 || corner.B > 50 || corner.A != 255 {
		t.Fatalf("corner pixel after restore = %v, want decoded red [~220 ~20 ~30 255]", corner)
	}
	// Center (8, 8) samples texel (2, 2) -> preserved green WriteTexture overlay [10, 230, 40, 255].
	center := img.RGBAAt(8, 8)
	if center.R > 30 || center.G < 210 || center.B > 60 || center.A != 255 {
		t.Fatalf("center pixel after restore = %v, want preserved green overlay [~10 ~230 ~40 255]", center)
	}
}

// Closing a retained CreateTextureFromSource texture while its restore decode is still
// in flight must destroy the decoded GPU texture when GPUEventTextureSource arrives (#3836).
func TestClosedTextureMidSourceRestoreDestroysDecodedTexture(t *testing.T) {
	redPNG := makeSolidTestPNG(t, 2, 2, color.NRGBA{255, 0, 0, 255})
	d1 := newDevice(nil, nil, 1, 16, 16, FormatRGBA8Unorm, ColorSpaceDefault, 2, Limits{}, Features{}, nil, AdapterInfo{})
	d1.retainResources = true
	var (
		initReq   uint64
		initTexID driver.GPUID
	)
	d1.submitFn = func(f driver.GPUFrame) {
		for _, op := range f.Ops {
			if op.Kind == driver.GPUOpCreateTextureFromSource && op.TextureSource != nil {
				initReq = op.TextureSource.RequestID
				initTexID = op.ID
			}
		}
	}
	var tex *Texture
	d1.CreateTextureFromSource(nil, core.ImageSource{Data: redPNG}, TextureDesc{
		Format: FormatRGBA8Unorm,
		Usage:  TextureSampled | TextureCopyDst,
	}, func(got *Texture, err error) {
		if err != nil {
			t.Fatalf("CreateTextureFromSource: %v", err)
		}
		tex = got
	})
	d1.completeTextureSource(&driver.GPUEvent{
		Kind:      driver.GPUEventTextureSource,
		RequestID: initReq,
		TextureID: initTexID,
		Width:     2,
		Height:    2,
		MipLevels: 1,
	})
	d1.invalidate(LostReset, "reset")

	d2 := newDevice(nil, nil, 2, 16, 16, FormatRGBA8Unorm, ColorSpaceDefault, 2, Limits{}, Features{}, nil, AdapterInfo{})
	d2.retainResources = true
	d2.restoreRetainedFrom(d1)
	var restoreReq uint64
	var restoreID driver.GPUID
	for _, op := range d2.pendingOps {
		if op.Kind == driver.GPUOpCreateTextureFromSource && op.TextureSource != nil {
			restoreReq = op.TextureSource.RequestID
			restoreID = op.ID
		}
	}
	d2.pendingOps = nil
	if err := tex.Close(); err != nil {
		t.Fatalf("tex.Close: %v", err)
	}
	d2.pendingOps = nil // pretend pre-completion destroy already flushed before decode finished

	var destroyOps int
	d2.submitFn = func(f driver.GPUFrame) {
		for _, op := range f.Ops {
			if op.Kind == driver.GPUOpDestroyTexture && op.ID == restoreID {
				destroyOps++
			}
		}
	}
	d2.completeTextureSource(&driver.GPUEvent{
		Kind:       driver.GPUEventTextureSource,
		Generation: 2,
		RequestID:  restoreReq,
		TextureID:  restoreID,
		Width:      2,
		Height:     2,
		MipLevels:  1,
	})
	if destroyOps != 1 {
		t.Fatalf("expected 1 GPUOpDestroyTexture for closed mid-restore texture, got %d", destroyOps)
	}
}

// Simulates a native backend (such as imagedecode.RunTextureSource on Windows/Linux)
// decoding a restored CreateTextureFromSource asynchronously and emitting
// GPUOpCreateTexture + GPUOpWriteTexture before GPUEventTextureSource fires, verifying
// post-load WriteTexture overlays survive intact and are never wiped out (#3836).
func TestRetainedTextureFromSourceAsyncNativeDecodePreservesOverlays(t *testing.T) {
	redPNG := makeSolidTestPNG(t, 4, 4, color.NRGBA{210, 30, 40, 255})
	green2x2 := []byte{
		15, 225, 35, 255, 15, 225, 35, 255,
		15, 225, 35, 255, 15, 225, 35, 255,
	}

	d1 := newDevice(nil, nil, 1, 16, 16, FormatRGBA8Unorm, ColorSpaceDefault, 2, Limits{}, Features{}, nil, AdapterInfo{})
	d1.retainResources = true
	var (
		initReq   uint64
		initTexID driver.GPUID
	)
	d1.submitFn = func(f driver.GPUFrame) {
		for _, op := range f.Ops {
			if op.Kind == driver.GPUOpCreateTextureFromSource && op.TextureSource != nil {
				initReq = op.TextureSource.RequestID
				initTexID = op.ID
			}
		}
	}
	var tex *Texture
	d1.CreateTextureFromSource(nil, core.ImageSource{Data: redPNG}, TextureDesc{
		Format: FormatRGBA8Unorm,
		Usage:  TextureSampled | TextureCopyDst | TextureCopySrc,
	}, func(got *Texture, err error) {
		if err != nil {
			t.Fatalf("CreateTextureFromSource: %v", err)
		}
		tex = got
	})
	d1.completeTextureSource(&driver.GPUEvent{
		Kind:      driver.GPUEventTextureSource,
		RequestID: initReq,
		TextureID: initTexID,
		Width:     4,
		Height:    4,
		MipLevels: 1,
	})
	// Write 80 small overlays (exceeding maxSourceShadowOverlays) to also verify
	// promotion from overlay list to bounded (data + mask) preserves unwritten red pixels.
	for i := range 80 {
		px := []byte{byte(i), 100, 200, 255}
		d1.WriteTextureRegion(TextureWrite{
			Texture: tex,
			OriginX: uint32(i % 2),
			OriginY: 0,
			Width:   1,
			Height:  1,
		}, px, DataLayout{BytesPerRow: 4, RowsPerImage: 1})
	}
	// Final 2x2 green overlay at (1, 1) leaving (3, 3) untouched (must stay red from PNG).
	d1.WriteTextureRegion(TextureWrite{
		Texture: tex,
		OriginX: 1,
		OriginY: 1,
		Width:   2,
		Height:  2,
	}, green2x2, DataLayout{BytesPerRow: 8, RowsPerImage: 2})
	d1.invalidate(LostReset, "reset")

	// Restore onto a real GPUSoftwareDevice where GPUOpCreateTextureFromSource is
	// held back and executed asynchronously just like imagedecode.RunTextureSource.
	soft := driver.NewGPUSoftwareDevice(16, 16, driver.GPUViewConfig{ColorFormat: driver.GPUFormatRGBA8Unorm})
	d2 := newDevice(nil, nil, 2, 16, 16, FormatRGBA8Unorm, ColorSpaceDefault, 2, Limits{}, Features{}, nil, AdapterInfo{})
	d2.retainResources = true
	var deferredSources []driver.GPUResourceOp
	d2.submitFn = func(f driver.GPUFrame) {
		var immediate []driver.GPUResourceOp
		for _, op := range f.Ops {
			if op.Kind == driver.GPUOpCreateTextureFromSource {
				deferredSources = append(deferredSources, op)
				continue
			}
			immediate = append(immediate, op)
		}
		f.Ops = immediate
		rbs, err := soft.Submit(f)
		if err != nil {
			t.Fatalf("soft.Submit immediate: %v", err)
		}
		for _, rb := range rbs {
			d2.completeReadback(rb.ID, rb.Pixels, rb.Err)
		}
	}
	d2.restoreRetainedFrom(d1)
	d2.flushOpsOnly()

	if len(deferredSources) != 1 {
		t.Fatalf("deferredSources = %d, want 1", len(deferredSources))
	}
	// Now execute the deferred GPUOpCreateTextureFromSource asynchronously and emit GPUEventTextureSource.
	if _, err := soft.Submit(driver.GPUFrame{Generation: 2, Ops: deferredSources}); err != nil {
		t.Fatalf("soft.Submit deferred source: %v", err)
	}
	for _, ts := range soft.LastTextureSources() {
		d2.completeTextureSource(&driver.GPUEvent{
			Kind:       driver.GPUEventTextureSource,
			Generation: 2,
			RequestID:  ts.RequestID,
			TextureID:  ts.TextureID,
			Width:      int(ts.Width),
			Height:     int(ts.Height),
			MipLevels:  ts.MipLevels,
		})
	}

	var got []byte
	var readErr error
	d2.ReadTexture(tex, TextureRegion{}, func(rgba []byte, err error) {
		got, readErr = rgba, err
	})
	d2.flushOpsOnly()
	if readErr != nil {
		t.Fatalf("ReadTexture: %v", readErr)
	}
	if len(got) != 4*4*4 {
		t.Fatalf("ReadTexture len = %d, want 64", len(got))
	}
	// Pixel (3, 3) was never written by any overlay -> must retain decoded red PNG.
	untouched := got[(3*4+3)*4 : (3*4+3)*4+4]
	if !bytes.Equal(untouched, []byte{210, 30, 40, 255}) {
		t.Fatalf("untouched pixel (3,3) = %v, want decoded red [210 30 40 255]", untouched)
	}
	// Pixel (1, 1) and (2, 2) must retain the green overlay.
	for _, pt := range [][2]int{{1, 1}, {2, 1}, {1, 2}, {2, 2}} {
		px := got[(pt[1]*4+pt[0])*4 : (pt[1]*4+pt[0])*4+4]
		if !bytes.Equal(px, []byte{15, 225, 35, 255}) {
			t.Fatalf("overlay pixel (%d,%d) = %v, want green [15 225 35 255]", pt[0], pt[1], px)
		}
	}
	// Pixel (0, 0) was last written on i=78 -> [78, 100, 200, 255]; (1, 0) on i=79 -> [79, 100, 200, 255].
	if !bytes.Equal(got[0:4], []byte{78, 100, 200, 255}) || !bytes.Equal(got[4:8], []byte{79, 100, 200, 255}) {
		t.Fatalf("promoted overlay pixels (0,0)=%v (1,0)=%v, want [78 100 200 255] [79 100 200 255]", got[0:4], got[4:8])
	}
}

func packRetainedFloat32s(vals ...float32) []byte {
	out := make([]byte, len(vals)*4)
	for i, v := range vals {
		binary.LittleEndian.PutUint32(out[i*4:], math.Float32bits(v))
	}
	return out
}

// With ViewProps.RetainResources (or RingBufferDesc.Retained), a RingBuffer and
// dynamic-offset BindGroups referencing it survive device loss and restore,
// BeginFrame resets the restored ring buffer's slots, and Alloc + Draw keep
// working seamlessly (#3962).
func TestRetainedRingBufferAndDynamicBindGroupRestore(t *testing.T) {
	const ringColorWGSL = `
struct ColorUniform {
	color: vec4<f32>,
};
@group(0) @binding(0) var<uniform> u: ColorUniform;

@vertex
fn vs_main(@builtin(vertex_index) vid: u32) -> @builtin(position) vec4<f32> {
	var pos = array<vec2<f32>, 3>(
		vec2<f32>(-1.0, -1.0),
		vec2<f32>(3.0, -1.0),
		vec2<f32>(-1.0, 3.0),
	);
	return vec4<f32>(pos[vid], 0.0, 1.0);
}

@fragment
fn fs_main() -> @location(0) vec4<f32> {
	return u.color;
}
`
	mod, err := CompileShader(ShaderDesc{Source: ringColorWGSL})
	if err != nil {
		t.Fatalf("CompileShader: %v", err)
	}

	for _, tc := range []struct {
		name           string
		viewRetain     bool
		ringDescRetain bool
		pipeDescRetain bool
		testID         string
	}{
		{name: "ViewRetainResources", viewRetain: true, testID: "ring-view-retain"},
		{name: "PerDescriptorRetained", viewRetain: false, ringDescRetain: true, pipeDescRetain: true, testID: "ring-desc-retain"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var (
				curDev          *Device
				rb              *RingBuffer
				bgl             *BindGroupLayout
				bg              *BindGroup
				pipe            *Pipeline
				drawColor       = [4]float32{1, 0, 0, 1}
				usedBeforeWrite uint64
				frameAllocErr   error
				gpuErrors       []Error
			)

			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				return View(cx, ViewProps{
					TestID:          tc.testID,
					RetainResources: tc.viewRetain,
					FramesInFlight:  2,
					Style:           core.Style{Width: core.Pt(16), Height: core.Pt(16)},
					OnReady: func(d *Device) {
						curDev = d
						if d.Epoch() > 1 {
							return
						}
						var err error
						rb, err = d.CreateRingBuffer(cx, RingBufferDesc{
							Label:    "frame-uniforms",
							SlotSize: 1024,
							Usage:    UsageUniform,
							Retained: tc.ringDescRetain,
						})
						if err != nil {
							t.Fatalf("CreateRingBuffer: %v", err)
						}
						bgl, err = d.CreateBindGroupLayout(cx, []BindGroupLayoutEntry{
							{Binding: 0, Visibility: StageFragment, Type: BindingUniform, HasDynamicOffset: true},
						})
						if err != nil {
							t.Fatalf("CreateBindGroupLayout: %v", err)
						}
						bg, err = d.CreateBindGroup(cx, bgl, []BindGroupEntry{
							{Binding: 0, Buffer: rb.Buffer(), Size: 16},
						})
						if err != nil {
							t.Fatalf("CreateBindGroup: %v", err)
						}
						pipe, err = d.CreatePipeline(cx, PipelineDesc{
							Label:    "ring-color",
							Vertex:   ShaderStage{Module: mod, EntryPoint: "vs_main"},
							Fragment: ShaderStage{Module: mod, EntryPoint: "fs_main"},
							Layouts:  []*BindGroupLayout{bgl},
							Targets:  []ColorTargetState{{Format: d.SurfaceFormat()}},
							Retained: tc.pipeDescRetain,
						})
						if err != nil {
							t.Fatalf("CreatePipeline: %v", err)
						}
					},
					OnFrame: func(frame *Frame) {
						usedBeforeWrite = rb.Used()
						_, dynOff, err := rb.Write(packRetainedFloat32s(drawColor[:]...))
						if err != nil {
							frameAllocErr = err
							return
						}
						pass := frame.BeginRenderPass(RenderPassDesc{})
						pass.SetPipeline(pipe)
						pass.SetBindGroup(0, bg, dynOff)
						pass.Draw(3, 0)
						pass.End()
						frame.Submit()
					},
					OnError: func(err Error) {
						gpuErrors = append(gpuErrors, err)
					},
				})
			}, nsgotest.Size(16, 16), nsgotest.ManualFrames())

			// Frame 1 before loss: draws red.
			app.Advance(16 * time.Millisecond)
			if frameAllocErr != nil {
				t.Fatalf("frame 1 rb.Write failed: %v", frameAllocErr)
			}
			img1, err := app.GPUReadPixels("id:" + tc.testID)
			if err != nil {
				t.Fatalf("GPUReadPixels frame 1: %v", err)
			}
			if c := img1.RGBAAt(8, 8); c.R < 250 || c.G > 5 || c.B > 5 {
				t.Fatalf("frame 1 pixel = %+v, want red", c)
			}

			// Trigger device loss: RingBuffer is lost so Alloc fails with ErrDeviceLost.
			app.TriggerGPUDeviceLostWithReason("id:"+tc.testID, nsgotest.GPULostReset, "reset")
			if rb.Buffer().Valid() || bg.Valid() {
				t.Fatalf("expected RingBuffer and BindGroup invalid while device is lost")
			}
			if _, _, err := rb.Alloc(16); !errors.Is(err, ErrDeviceLost) {
				t.Fatalf("Alloc while lost = %v, want ErrDeviceLost", err)
			}

			// Restore device: RingBuffer, its dynamic BindGroup, and Pipeline must all be restored.
			app.RestoreGPUDevice("id:" + tc.testID)
			if curDev.Epoch() != 2 {
				t.Fatalf("restored device epoch = %d, want 2", curDev.Epoch())
			}
			if !rb.Buffer().Valid() || rb.Buffer().Epoch() != 2 {
				t.Fatalf("restored RingBuffer buffer invalid: valid=%v epoch=%d", rb.Buffer().Valid(), rb.Buffer().Epoch())
			}
			if !bg.Valid() || bg.Epoch() != 2 {
				t.Fatalf("restored dynamic BindGroup invalid: valid=%v epoch=%d", bg.Valid(), bg.Epoch())
			}
			if !bgl.Valid() || bgl.Epoch() != 2 {
				t.Fatalf("restored BindGroupLayout invalid: valid=%v epoch=%d", bgl.Valid(), bgl.Epoch())
			}
			if rb.Used() != 0 {
				t.Fatalf("restored RingBuffer Used() = %d, want 0", rb.Used())
			}

			// Draw green on restored device through the restored RingBuffer + BindGroup.
			drawColor = [4]float32{0, 1, 0, 1}
			app.Advance(16 * time.Millisecond)
			if frameAllocErr != nil {
				t.Fatalf("post-restore frame 1 rb.Write failed: %v", frameAllocErr)
			}
			if usedBeforeWrite != 0 {
				t.Fatalf("post-restore frame 1 usedBeforeWrite = %d, want 0", usedBeforeWrite)
			}
			img2, err := app.GPUReadPixels("id:" + tc.testID)
			if err != nil {
				t.Fatalf("GPUReadPixels post-restore frame 1: %v", err)
			}
			if c := img2.RGBAAt(8, 8); c.G < 250 || c.R > 5 || c.B > 5 {
				t.Fatalf("post-restore frame 1 pixel = %+v, want green", c)
			}

			// Advance across enough frames to wrap all FramesInFlight slots and verify
			// BeginFrame resets the restored RingBuffer's slots every frame.
			drawColor = [4]float32{0, 0, 1, 1}
			for range 3 {
				app.Advance(16 * time.Millisecond)
				if frameAllocErr != nil {
					t.Fatalf("post-restore wrapped frame rb.Write failed: %v", frameAllocErr)
				}
				if usedBeforeWrite != 0 {
					t.Fatalf("BeginFrame did not reset restored RingBuffer slot: usedBeforeWrite = %d, want 0", usedBeforeWrite)
				}
			}
			img3, err := app.GPUReadPixels("id:" + tc.testID)
			if err != nil {
				t.Fatalf("GPUReadPixels post-restore frame 4: %v", err)
			}
			if c := img3.RGBAAt(8, 8); c.B < 250 || c.R > 5 || c.G > 5 {
				t.Fatalf("post-restore frame 4 pixel = %+v, want blue", c)
			}
			if len(gpuErrors) != 0 {
				t.Fatalf("unexpected GPU errors: %+v", gpuErrors)
			}
		})
	}
}

// Rebuilding non-retained resources (buffers, a RingBuffer, textures, samplers,
// bind groups, timestamp queries and pipelines) in OnReady under the view scope
// across many device-loss cycles must detach lost handles immediately so the
// scope's cleanup count stays constant and dead RingBuffer backings are reclaimed
// by GC (#4024).
func TestDeviceLossDetachesNonRetainedResourcesAndReclaimsRingBufferBacking(t *testing.T) {
	const simpleWGSL = `
@vertex
fn vs_main(@builtin(vertex_index) vid: u32) -> @builtin(position) vec4<f32> {
	return vec4<f32>(0.0, 0.0, 0.0, 1.0);
}
@fragment
fn fs_main() -> @location(0) vec4<f32> {
	return vec4<f32>(1.0, 0.0, 0.0, 1.0);
}
`
	mod, err := CompileShader(ShaderDesc{Source: simpleWGSL})
	if err != nil {
		t.Fatalf("CompileShader: %v", err)
	}

	live := liveScopeCleanups(t)

	var (
		firstBuf     *Buffer
		firstRing    *RingBuffer
		firstTex     *Texture
		firstSamp    *Sampler
		firstLayout  *BindGroupLayout
		firstBG      *BindGroup
		firstPipe    *Pipeline
		keptBuf      *Buffer
		keptRing     *RingBuffer
		liveRing     *RingBuffer
		backingWeaks []weak.Pointer[byte]
		readyCount   int
	)

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return View(cx, ViewProps{
			TestID:         "detach-lost",
			FramesInFlight: 2,
			Style:          core.Style{Width: core.Pt(16), Height: core.Pt(16)},
			OnReady: func(d *Device) {
				readyCount++
				if d.Epoch() == 1 {
					var err error
					keptBuf, err = d.CreateBuffer(cx, BufferDesc{Size: 64, Usage: UsageVertex, Retained: true})
					if err != nil {
						t.Fatalf("CreateBuffer retained: %v", err)
					}
					keptRing, err = d.CreateRingBuffer(cx, RingBufferDesc{SlotSize: 1024, Usage: UsageUniform, Retained: true})
					if err != nil {
						t.Fatalf("CreateRingBuffer retained: %v", err)
					}
				}
				buf, err := d.CreateBuffer(cx, BufferDesc{Size: 128, Usage: UsageUniform})
				if err != nil {
					t.Fatalf("CreateBuffer: %v", err)
				}
				rb, err := d.CreateRingBuffer(cx, RingBufferDesc{SlotSize: 64 * 1024, Usage: UsageUniform})
				if err != nil {
					t.Fatalf("CreateRingBuffer: %v", err)
				}
				tex, err := d.CreateTexture(cx, TextureDesc{Width: 4, Height: 4, Format: FormatRGBA8Unorm, Usage: TextureSampled})
				if err != nil {
					t.Fatalf("CreateTexture: %v", err)
				}
				samp, err := d.CreateSampler(cx, SamplerDesc{})
				if err != nil {
					t.Fatalf("CreateSampler: %v", err)
				}
				bgl, err := d.CreateBindGroupLayout(cx, []BindGroupLayoutEntry{
					{Binding: 0, Visibility: StageFragment, Type: BindingUniform},
					{Binding: 1, Visibility: StageFragment, Type: BindingTexture},
					{Binding: 2, Visibility: StageFragment, Type: BindingSampler},
				})
				if err != nil {
					t.Fatalf("CreateBindGroupLayout: %v", err)
				}
				bg, err := d.CreateBindGroup(cx, bgl, []BindGroupEntry{
					{Binding: 0, Buffer: buf},
					{Binding: 1, Texture: tex},
					{Binding: 2, Sampler: samp},
				})
				if err != nil {
					t.Fatalf("CreateBindGroup: %v", err)
				}
				pipe, err := d.CreatePipeline(cx, PipelineDesc{
					Vertex:   ShaderStage{Module: mod, EntryPoint: "vs_main"},
					Fragment: ShaderStage{Module: mod, EntryPoint: "fs_main"},
					Layouts:  []*BindGroupLayout{bgl},
					Targets:  []ColorTargetState{{Format: d.SurfaceFormat()}},
				})
				if err != nil {
					t.Fatalf("CreatePipeline: %v", err)
				}
				if d.Features().TimestampQueries {
					if _, err := d.CreateTimestampQuery(cx, "frame"); err != nil {
						t.Fatalf("CreateTimestampQuery: %v", err)
					}
				}

				backingWeaks = append(backingWeaks, weak.Make(&rb.backing[0]))
				liveRing = rb
				if readyCount == 1 {
					firstBuf = buf
					firstRing = rb
					firstTex = tex
					firstSamp = samp
					firstLayout = bgl
					firstBG = bg
					firstPipe = pipe
				}
			},
		})
	}, nsgotest.Size(16, 16))

	baseCleanups := live.Load()
	if baseCleanups == 0 {
		t.Fatalf("expected positive initial cleanup count, got 0")
	}

	const cycles = 20
	for i := range cycles {
		app.TriggerGPUDeviceLostWithReason("id:detach-lost", nsgotest.GPULostReset, "reset")
		if i == 0 {
			// Immediately after loss, only the two retained handles keep cleanups on the view scope.
			if got := live.Load(); got != 2 {
				t.Fatalf("after first loss (before restore), live cleanups = %d, want 2 (only retained handles)", got)
			}
			// Non-retained handles report closed/invalid, drop Device and backing references,
			// and their Close is a no-op.
			if !firstBuf.closed || firstBuf.dev != nil || firstBuf.Valid() {
				t.Fatalf("lost buffer not detached: closed=%v dev=%v valid=%v", firstBuf.closed, firstBuf.dev, firstBuf.Valid())
			}
			if !firstRing.closed || firstRing.dev != nil || firstRing.backing != nil || firstRing.Buffer().Valid() {
				t.Fatalf("lost ring buffer not detached: closed=%v dev=%v backing=%v", firstRing.closed, firstRing.dev, len(firstRing.backing))
			}
			if !firstTex.closed || firstTex.dev != nil || firstTex.Valid() {
				t.Fatalf("lost texture not detached: closed=%v dev=%v valid=%v", firstTex.closed, firstTex.dev, firstTex.Valid())
			}
			if !firstSamp.closed || firstSamp.dev != nil || firstSamp.Valid() {
				t.Fatalf("lost sampler not detached: closed=%v dev=%v valid=%v", firstSamp.closed, firstSamp.dev, firstSamp.Valid())
			}
			if !firstLayout.closed || firstLayout.dev != nil || firstLayout.Valid() {
				t.Fatalf("lost layout not detached: closed=%v dev=%v valid=%v", firstLayout.closed, firstLayout.dev, firstLayout.Valid())
			}
			if !firstBG.closed || firstBG.dev != nil || firstBG.Valid() {
				t.Fatalf("lost bind group not detached: closed=%v dev=%v valid=%v", firstBG.closed, firstBG.dev, firstBG.Valid())
			}
			if !firstPipe.closed.Load() || firstPipe.dev.Load() != nil || firstPipe.Valid() {
				t.Fatalf("lost pipeline not detached: closed=%v dev=%v valid=%v", firstPipe.closed.Load(), firstPipe.dev.Load(), firstPipe.Valid())
			}
			// Closing already-detached handles is a no-op and must not alter live cleanup counts.
			for _, closer := range []interface{ Close() error }{firstBuf, firstRing, firstTex, firstSamp, firstLayout, firstBG, firstPipe} {
				if err := closer.Close(); err != nil {
					t.Fatalf("Close on detached handle returned %v", err)
				}
			}
			if got := live.Load(); got != 2 {
				t.Fatalf("Close on detached handles changed live cleanups to %d, want 2", got)
			}
		}

		app.RestoreGPUDevice("id:detach-lost")
		if got := live.Load(); got != baseCleanups {
			t.Fatalf("cycle %d: live scope cleanups = %d, want constant %d", i+1, got, baseCleanups)
		}
	}

	if !keptBuf.Valid() || !keptRing.Buffer().Valid() {
		t.Fatalf("retained resources failed to survive %d cycles: buf=%v ring=%v", cycles, keptBuf.Valid(), keptRing.Buffer().Valid())
	}

	// Verify dead RingBuffer backings from prior cycles are garbage-collectable
	// while the live cycle's backing remains reachable.
	var deadAlive int
	for range 10 {
		runtime.GC()
		deadAlive = 0
		for _, wp := range backingWeaks[:len(backingWeaks)-1] {
			if wp.Value() != nil {
				deadAlive++
			}
		}
		if deadAlive == 0 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if deadAlive != 0 {
		t.Fatalf("%d of %d dead RingBuffer backings remained reachable after GC", deadAlive, len(backingWeaks)-1)
	}
	if backingWeaks[len(backingWeaks)-1].Value() == nil {
		t.Fatal("live RingBuffer backing was unexpectedly collected")
	}
	runtime.KeepAlive(liveRing)
}
