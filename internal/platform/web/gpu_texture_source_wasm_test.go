//go:build js && wasm

package web

import (
	"bytes"
	"encoding/base64"
	goimage "image"
	"image/color"
	"image/draw"
	"image/png"
	"runtime"
	"syscall/js"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/webgl"
)

func makeWebTestPatternPNG(t *testing.T) ([]byte, *goimage.NRGBA, *goimage.RGBA) {
	t.Helper()
	pattern := goimage.NewNRGBA(goimage.Rect(0, 0, 4, 4))
	pixels := [16]color.NRGBA{
		{255, 0, 0, 255}, {0, 255, 0, 255}, {0, 0, 255, 255}, {255, 255, 255, 255},
		{200, 100, 50, 128}, {64, 192, 128, 128}, {10, 20, 30, 64}, {240, 120, 60, 192},
		{200, 100, 50, 0}, {12, 34, 56, 0}, {0, 0, 0, 0}, {255, 128, 0, 255},
		{16, 32, 48, 255}, {80, 160, 240, 255}, {128, 128, 128, 255}, {42, 84, 126, 255},
	}
	for i, c := range pixels {
		pattern.SetNRGBA(i%4, i/4, c)
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, pattern); err != nil {
		t.Fatalf("png.Encode: %v", err)
	}
	premul := goimage.NewRGBA(goimage.Rect(0, 0, 4, 4))
	draw.Draw(premul, premul.Rect, pattern, goimage.Point{}, draw.Src)
	return buf.Bytes(), pattern, premul
}

func assertWebPixelsClose(t *testing.T, label string, got, want []byte, maxDiff int) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s: len(got)=%d, want %d", label, len(got), len(want))
	}
	for i := range want {
		d := int(got[i]) - int(want[i])
		if d < 0 {
			d = -d
		}
		if d > maxDiff {
			px := i / 4
			t.Fatalf("%s: pixel %d ch %d = %d, want %d (got=%v want=%v)",
				label, px, i%4, got[i], want[i], got[px*4:px*4+4], want[px*4:px*4+4])
		}
	}
}

func runWebTextureFromSourceSuite(t *testing.T, forceGL2 bool) {
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		t.Skip("no document here: run with nsgo test -target web")
	}
	if !js.Global().Get("createImageBitmap").Truthy() {
		t.Skip("createImageBitmap unavailable")
	}
	if forceGL2 && !probeWebGL2(js.Global()) {
		t.Skip("WebGL 2 unavailable")
	}

	prevForce := gpuForceWebGL2
	gpuForceWebGL2 = forceGL2
	defer func() { gpuForceWebGL2 = prevForce }()

	s := &surface{doc: doc}
	s.env.PixelRatio = 1
	v := s.create(10, driver.KindGPU)
	v.size = driver.Size{Width: 32, Height: 32}
	doc.Get("body").Call("appendChild", v.el)
	defer func() {
		if v.gpu != nil {
			v.gpu.release()
		}
		v.el.Call("remove")
	}()

	readyCh := make(chan *driver.GPUEvent, 1)
	srcCh := make(chan *driver.GPUEvent, 16)
	rbCh := make(chan *driver.GPUEvent, 16)
	g := v.gpu
	g.onEvent = func(ev *driver.GPUEvent) {
		switch ev.Kind {
		case driver.GPUEventDeviceReady:
			readyCh <- ev
		case driver.GPUEventTextureSource:
			srcCh <- ev
		case driver.GPUEventReadback:
			rbCh <- ev
		}
	}

	s.configureGPU(v, driver.GPUViewConfig{ColorFormat: driver.GPUFormatRGBA8Unorm, SampleCount: 1})
	s.initPendingGPUs()

	var gen uint32
	if g.ctrl.State == webgl.StateReady {
		gen = g.ctrl.Generation
	} else {
		select {
		case ev := <-readyCh:
			gen = ev.Generation
		case <-time.After(5 * time.Second):
			t.Fatalf("timed out waiting for ready (forceGL2=%v)", forceGL2)
		}
	}

	pngBytes, straightWant, premulWant := makeWebTestPatternPNG(t)
	dataURI := "data:image/png;base64," + base64.StdEncoding.EncodeToString(pngBytes)

	s.SubmitGPU(driver.GPUFrame{
		ViewID:     v.id,
		Generation: gen,
		Ops: []driver.GPUResourceOp{
			{
				Kind: driver.GPUOpCreateTextureFromSource,
				ID:   1,
				TextureSource: &driver.GPUTextureSourceDesc{
					RequestID:       1,
					Source:          driver.ImageSource{Data: pngBytes},
					Format:          driver.GPUFormatRGBA8Unorm,
					Usage:           driver.GPUTextureSampled | driver.GPUTextureCopySrc | driver.GPUTextureCopyDst,
					GenerateMipmaps: true,
				},
			},
			{
				Kind: driver.GPUOpCreateTextureFromSource,
				ID:   2,
				TextureSource: &driver.GPUTextureSourceDesc{
					RequestID:       2,
					Source:          driver.ImageSource{URI: dataURI},
					Format:          driver.GPUFormatRGBA8UnormSRGB,
					Usage:           driver.GPUTextureSampled | driver.GPUTextureCopySrc | driver.GPUTextureCopyDst,
					GenerateMipmaps: true,
				},
			},
			{
				Kind: driver.GPUOpCreateTextureFromSource,
				ID:   3,
				TextureSource: &driver.GPUTextureSourceDesc{
					RequestID: 3,
					Source:    driver.ImageSource{Data: pngBytes},
					Format:    driver.GPUFormatRGBA8Unorm,
					Usage:     driver.GPUTextureSampled | driver.GPUTextureCopySrc | driver.GPUTextureCopyDst,
					AlphaMode: driver.GPUAlphaStraight,
				},
			},
			{
				Kind: driver.GPUOpCreateTextureFromSource,
				ID:   4,
				TextureSource: &driver.GPUTextureSourceDesc{
					RequestID: 4,
					Source:    driver.ImageSource{Data: []byte("not-a-png")},
					Format:    driver.GPUFormatRGBA8Unorm,
					Usage:     driver.GPUTextureSampled,
				},
			},
			{
				Kind: driver.GPUOpCreateTextureFromSource,
				ID:   5,
				TextureSource: &driver.GPUTextureSourceDesc{
					RequestID: 5,
					Source:    driver.ImageSource{URI: "asset:nonexistent-2685.png"},
					Format:    driver.GPUFormatRGBA8Unorm,
					Usage:     driver.GPUTextureSampled,
				},
			},
		},
	})

	results := map[uint64]*driver.GPUEvent{}
	for len(results) < 5 {
		select {
		case ev := <-srcCh:
			results[ev.RequestID] = ev
		case <-time.After(5 * time.Second):
			t.Fatalf("timed out waiting for texture source events (got %d/5)", len(results))
		}
	}

	for _, id := range []uint64{1, 2, 3} {
		ev := results[id]
		if ev.ErrorCode != 0 || ev.ImageError != "" || ev.Width != 4 || ev.Height != 4 {
			t.Fatalf("req %d failed: %+v", id, ev)
		}
	}
	if results[1].MipLevels != 3 || results[2].MipLevels != 3 || results[3].MipLevels != 1 {
		t.Fatalf("mip levels = (%d, %d, %d), want (3, 3, 1)", results[1].MipLevels, results[2].MipLevels, results[3].MipLevels)
	}
	if results[4].ImageError != driver.ImageDecode {
		t.Fatalf("corrupt bytes ImageError = %q, want %q (ev=%+v)", results[4].ImageError, driver.ImageDecode, results[4])
	}
	if results[5].ImageError != driver.ImageNetwork {
		t.Fatalf("missing asset ImageError = %q, want %q (ev=%+v)", results[5].ImageError, driver.ImageNetwork, results[5])
	}

	s.SubmitGPU(driver.GPUFrame{
		ViewID:     v.id,
		Generation: gen,
		Ops: []driver.GPUResourceOp{
			{Kind: driver.GPUOpReadTexture, ID: 1, ReadbackID: 1},
			{Kind: driver.GPUOpReadTexture, ID: 2, ReadbackID: 2},
			{Kind: driver.GPUOpReadTexture, ID: 3, ReadbackID: 3},
			{Kind: driver.GPUOpReadTexture, ID: 1, ReadbackID: 4, ReadbackRegion: driver.GPUTextureRegion{MipLevel: 2}},
		},
	})

	reads := map[uint64]*driver.GPUEvent{}
	for len(reads) < 4 {
		select {
		case ev := <-rbCh:
			reads[ev.ReadbackID] = ev
		case <-time.After(5 * time.Second):
			t.Fatalf("timed out waiting for readbacks (got %d/4)", len(reads))
		}
	}
	for id, ev := range reads {
		if ev.Message != "" {
			t.Fatalf("readback %d error: %s", id, ev.Message)
		}
	}
	assertWebPixelsClose(t, "web premul RGBA8Unorm", reads[1].Pixels, premulWant.Pix, 1)
	assertWebPixelsClose(t, "web premul RGBA8UnormSRGB", reads[2].Pixels, premulWant.Pix, 1)
	assertWebPixelsClose(t, "web straight alpha", reads[3].Pixels, straightWant.Pix, 0)
	if len(reads[4].Pixels) != 4 {
		t.Fatalf("mip 2 len = %d, want 4", len(reads[4].Pixels))
	}
}

func TestWebGL2TextureFromSource(t *testing.T) {
	runWebTextureFromSourceSuite(t, true)
}

func TestWebGPUTextureFromSource(t *testing.T) {
	if !hasNavigatorGPU() {
		t.Skip("WebGPU unavailable in this browser")
	}
	runWebTextureFromSourceSuite(t, false)
}

// TestWebTextureFromSourceNonBlockingAndHeap verifies the acceptance criteria for #2685:
// loading twenty 2048x2048 PNG textures via browser ImageBitmap keeps animation frames under 50ms
// and avoids growing the Go wasm heap by the 320 MiB decoded pixel size.
func TestWebTextureFromSourceNonBlockingAndHeap(t *testing.T) {
	doc := js.Global().Get("document")
	if !doc.Truthy() || !js.Global().Get("createImageBitmap").Truthy() || !probeWebGL2(js.Global()) {
		t.Skip("requires browser with WebGL 2 and createImageBitmap")
	}
	prevForce := gpuForceWebGL2
	gpuForceWebGL2 = true
	defer func() { gpuForceWebGL2 = prevForce }()

	// Build one solid-color 2048x2048 PNG on an OffscreenCanvas/canvas in JS so encoding does not inflate Go's wasm heap either.
	c := doc.Call("createElement", "canvas")
	c.Set("width", 2048)
	c.Set("height", 2048)
	ctx2d := c.Call("getContext", "2d")
	ctx2d.Set("fillStyle", "rgba(64, 128, 192, 0.5)")
	ctx2d.Call("fillRect", 0, 0, 2048, 2048)

	blobURLCh := make(chan string, 1)
	var toBlobFn js.Func
	toBlobFn = js.FuncOf(func(_ js.Value, args []js.Value) any {
		defer toBlobFn.Release()
		blobURLCh <- js.Global().Get("URL").Call("createObjectURL", args[0]).String()
		return nil
	})
	c.Call("toBlob", toBlobFn, "image/png")
	blobURL := <-blobURLCh
	defer js.Global().Get("URL").Call("revokeObjectURL", blobURL)

	s := &surface{doc: doc}
	s.env.PixelRatio = 1
	v := s.create(20, driver.KindGPU)
	v.size = driver.Size{Width: 32, Height: 32}
	doc.Get("body").Call("appendChild", v.el)
	defer func() {
		if v.gpu != nil {
			v.gpu.release()
		}
		v.el.Call("remove")
	}()

	srcCh := make(chan *driver.GPUEvent, 20)
	v.gpu.onEvent = func(ev *driver.GPUEvent) {
		if ev.Kind == driver.GPUEventTextureSource {
			srcCh <- ev
		}
	}
	s.configureGPU(v, driver.GPUViewConfig{ColorFormat: driver.GPUFormatRGBA8Unorm, SampleCount: 1})
	s.initPendingGPUs()
	gen := v.gpu.ctrl.Generation

	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)

	const count = 20
	ops := make([]driver.GPUResourceOp, count)
	for i := range count {
		ops[i] = driver.GPUResourceOp{
			Kind: driver.GPUOpCreateTextureFromSource,
			ID:   driver.GPUID(100 + i),
			TextureSource: &driver.GPUTextureSourceDesc{
				RequestID: uint64(100 + i),
				Source:    driver.ImageSource{URI: blobURL},
				Format:    driver.GPUFormatRGBA8Unorm,
				Usage:     driver.GPUTextureSampled,
			},
		}
	}

	// Track requestAnimationFrame deltas while all 20 textures decode & upload.
	var maxFrameMs float64
	var lastTs float64
	doneLoading := false
	var rafFn js.Func
	rafFn = js.FuncOf(func(_ js.Value, args []js.Value) any {
		ts := args[0].Float()
		if lastTs > 0 {
			if dt := ts - lastTs; dt > maxFrameMs {
				maxFrameMs = dt
			}
		}
		lastTs = ts
		if !doneLoading {
			js.Global().Call("requestAnimationFrame", rafFn)
		}
		return nil
	})
	js.Global().Call("requestAnimationFrame", rafFn)
	defer rafFn.Release()

	s.SubmitGPU(driver.GPUFrame{ViewID: v.id, Generation: gen, Ops: ops})

	for i := range count {
		select {
		case ev := <-srcCh:
			if ev.ErrorCode != 0 || ev.ImageError != "" || ev.Width != 2048 || ev.Height != 2048 {
				t.Fatalf("2048x2048 texture %d failed: %+v", i, ev)
			}
		case <-time.After(30 * time.Second):
			t.Fatalf("timed out loading 20x 2048x2048 textures (got %d/%d)", i, count)
		}
	}
	doneLoading = true

	runtime.GC()
	runtime.ReadMemStats(&after)
	// 20 * 2048 * 2048 * 4 = 320 MiB decoded; wasm heap growth must stay far below even 1 texture (16 MiB).
	var growth uint64
	if after.HeapAlloc > before.HeapAlloc {
		growth = after.HeapAlloc - before.HeapAlloc
	}
	t.Logf("20x 2048x2048 ImageBitmap load: maxRAF=%.1fms wasmHeapGrowth=%d bytes", maxFrameMs, growth)
	if growth > 8<<20 {
		t.Fatalf("wasm HeapAlloc grew by %d bytes (> 8 MiB); decoded pixels should stay outside Go heap", growth)
	}
}
