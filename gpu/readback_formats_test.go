package gpu_test

import (
	"encoding/binary"
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gpu"
)

// readbackFormats are the colour formats beyond 8-bit RGBA that ReadTexture reads back in one layout on every backend: each pixel as the format stores it, little-endian.
var readbackFormats = []gpu.TextureFormat{gpu.FormatRGBA16Float, gpu.FormatRGBA32Float, gpu.FormatR32Float, gpu.FormatRG11B10Float, gpu.FormatRGB10A2Unorm}

// hdrColor is drawn into each target: above 1, as HDR rendering writes, and exact in every format's precision but RGB10A2Unorm's, which clamps it.
var hdrColor = [4]float32{2.5, 0.25, 0.125, 1}

// drawAndRead draws hdrColor over a 4x4 target of format and reads it back.
func drawAndRead(t *testing.T, dev *gpu.Device, wait func(), format gpu.TextureFormat) []byte {
	t.Helper()
	tex, err := dev.CreateTexture(nil, gpu.TextureDesc{Width: 4, Height: 4, Format: format, Usage: gpu.TextureRenderAttachment | gpu.TextureCopySrc})
	if err != nil {
		t.Skipf("CreateTexture(%v): %v", format, err)
	}
	defer tex.Close()
	c := hdrColor
	quad := packFloat32s(
		-1, -1, 0.5, 1, c[0], c[1], c[2], c[3],
		1, -1, 0.5, 1, c[0], c[1], c[2], c[3],
		1, 1, 0.5, 1, c[0], c[1], c[2], c[3],
		-1, -1, 0.5, 1, c[0], c[1], c[2], c[3],
		1, 1, 0.5, 1, c[0], c[1], c[2], c[3],
		-1, 1, 0.5, 1, c[0], c[1], c[2], c[3],
	)
	vertices, err := dev.CreateBuffer(nil, gpu.BufferDesc{Usage: gpu.UsageVertex, Data: quad})
	if err != nil {
		t.Fatalf("CreateBuffer: %v", err)
	}
	defer vertices.Close()
	mod := gpu.MustCompileWGSL(directVertexColorWGSL)
	pipe, err := dev.CreatePipeline(nil, gpu.PipelineDesc{
		Vertex:   gpu.ShaderStage{Module: mod, EntryPoint: "vs_main"},
		Fragment: gpu.ShaderStage{Module: mod, EntryPoint: "fs_main"},
		VertexBuffers: []gpu.VertexBufferLayout{{
			Stride: 8 * 4,
			Attributes: []gpu.VertexAttribute{
				{Location: 0, Offset: 0, Format: gpu.VertexFloat32x4},
				{Location: 1, Offset: 4 * 4, Format: gpu.VertexFloat32x4},
			},
		}},
		Targets: []gpu.ColorTargetState{{Format: format}},
	})
	if err != nil {
		t.Fatalf("CreatePipeline(%v): %v", format, err)
	}
	defer pipe.Close()
	enc := dev.BeginEncoder()
	pass := enc.BeginRenderPass(gpu.RenderPassDesc{ColorAttachments: []gpu.ColorAttachment{{Texture: tex}}})
	pass.ClearColor(core.RGB(0x000000))
	pass.SetPipeline(pipe)
	pass.SetVertexBuffer(0, vertices, 0)
	pass.Draw(6, 0)
	pass.End()
	dev.Submit(enc.Finish())
	var (
		got     []byte
		readErr error
		called  bool
	)
	dev.ReadTexture(tex, gpu.TextureRegion{}, func(px []byte, err error) { got, readErr, called = px, err, true })
	wait()
	if !called {
		t.Fatalf("ReadTexture(%v) never called back", format)
	}
	if readErr != nil {
		t.Fatalf("ReadTexture(%v): %v", format, readErr)
	}
	return got
}

// decodePixel reads the pixel at i of a readback of format as linear floats; channels the format lacks read 0, and alpha 1.
func decodePixel(format gpu.TextureFormat, px []byte, i int) [4]float32 {
	switch format {
	case gpu.FormatRGBA16Float:
		b := px[i*8:]
		return [4]float32{half(b[0:]), half(b[2:]), half(b[4:]), half(b[6:])}
	case gpu.FormatRGBA32Float:
		b := px[i*16:]
		return [4]float32{f32(b[0:]), f32(b[4:]), f32(b[8:]), f32(b[12:])}
	case gpu.FormatR32Float:
		return [4]float32{f32(px[i*4:]), 0, 0, 1}
	case gpu.FormatRG11B10Float:
		v := binary.LittleEndian.Uint32(px[i*4:])
		return [4]float32{smallFloat(v&0x7ff, 6), smallFloat(v>>11&0x7ff, 6), smallFloat(v>>22, 5), 1}
	case gpu.FormatRGB10A2Unorm:
		v := binary.LittleEndian.Uint32(px[i*4:])
		return [4]float32{float32(v&0x3ff) / 1023, float32(v>>10&0x3ff) / 1023, float32(v>>20&0x3ff) / 1023, float32(v>>30) / 3}
	}
	return [4]float32{}
}

func f32(b []byte) float32 { return math.Float32frombits(binary.LittleEndian.Uint32(b)) }

func half(b []byte) float32 {
	h := binary.LittleEndian.Uint16(b)
	v := smallFloat(uint32(h&0x7fff), 10)
	if h&0x8000 != 0 {
		v = -v
	}
	return v
}

// smallFloat decodes an unsigned float of a 5-bit exponent and a mantissa of bits bits, as half floats and RG11B10Float's channels store them.
func smallFloat(v uint32, bits uint) float32 {
	e, m := int(v>>bits), float64(v&(1<<bits-1))/float64(uint32(1)<<bits)
	if e == 0 {
		return float32(math.Ldexp(m, -14))
	}
	return float32(math.Ldexp(1+m, e-15))
}

// expected is hdrColor as format stores it.
func expected(format gpu.TextureFormat) [4]float32 {
	c := hdrColor
	switch format {
	case gpu.FormatR32Float:
		return [4]float32{c[0], 0, 0, 1}
	case gpu.FormatRG11B10Float:
		return [4]float32{c[0], c[1], c[2], 1}
	case gpu.FormatRGB10A2Unorm:
		return [4]float32{1, c[1], c[2], 1}
	}
	return c
}

func checkReadback(t *testing.T, backend string, format gpu.TextureFormat, px []byte) {
	t.Helper()
	size := map[gpu.TextureFormat]int{gpu.FormatRGBA16Float: 8, gpu.FormatRGBA32Float: 16}[format]
	if size == 0 {
		size = 4
	}
	if want := 4 * 4 * size; len(px) != want {
		t.Fatalf("%s ReadTexture(%v) read %d bytes, want %d", backend, format, len(px), want)
	}
	want := expected(format)
	for i := range 16 {
		got := decodePixel(format, px, i)
		for ch := range 4 {
			if math.Abs(float64(got[ch]-want[ch])) > 1.0/512 {
				t.Fatalf("%s ReadTexture(%v) pixel %d = %v, want %v", backend, format, i, got, want)
			}
		}
	}
}

// Rendering HDR into a float or packed target reads back in the same layout on the software GPU and the host's hardware one (#3606).
func TestReadTextureFormatsMatchSoftware(t *testing.T) {
	for _, format := range readbackFormats {
		t.Run(format.String(), func(t *testing.T) {
			sr := gpu.NewSoftwareRenderer(4, 4, gpu.FormatUndefined)
			defer sr.Close()
			soft := drawAndRead(t, sr.Device(), func() {}, format)
			checkReadback(t, "software", format, soft)

			r := newHardwareRenderer(t, 4, 4)
			hard := drawAndRead(t, r.Device(), r.WaitIdle, format)
			if err := r.LastError(); err != nil {
				t.Fatalf("LastError: %v", err)
			}
			checkReadback(t, r.Device().Adapter().Description, format, hard)
		})
	}
}
