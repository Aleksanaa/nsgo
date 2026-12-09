package gpu

import (
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/logging"
)

// A pipeline refused every frame is reported once, numbered by its pass in the submitted frame (#3086).
func TestPipelineRefusalIsReportedOnce(t *testing.T) {
	sr := NewSoftwareRenderer(8, 8, FormatUndefined)
	dev := sr.Device()
	var got []Error
	dev.onError = func(err Error) { got = append(got, err) }
	mod := MustCompileWGSL(mrtLimitWGSL)
	pipe, err := dev.CreatePipeline(nil, PipelineDesc{
		Label:         "mrt",
		Vertex:        ShaderStage{Module: mod, EntryPoint: "vs_main"},
		Fragment:      ShaderStage{Module: mod, EntryPoint: "fs_main"},
		VertexBuffers: []VertexBufferLayout{{Stride: 12, Attributes: []VertexAttribute{{Location: 0, Format: VertexFloat32x3}}}},
		Targets:       []ColorTargetState{{Format: FormatRGBA8Unorm}, {Format: FormatRGBA8Unorm}},
	})
	if err != nil {
		t.Fatalf("CreatePipeline: %v", err)
	}
	tex, err := dev.CreateTexture(nil, TextureDesc{Width: 8, Height: 8, Format: FormatRGBA8Unorm, Usage: TextureRenderAttachment})
	if err != nil {
		t.Fatalf("CreateTexture: %v", err)
	}
	frame := func() {
		// A first command buffer with one pass puts the refused pass second in the frame.
		first := dev.BeginEncoder()
		first.BeginRenderPass(RenderPassDesc{ColorAttachments: []ColorAttachment{{Texture: tex}}}).End()
		second := dev.BeginEncoder()
		pass := second.BeginRenderPass(RenderPassDesc{ColorAttachments: []ColorAttachment{{Texture: tex}}})
		pass.SetPipeline(pipe)
		pass.Draw(3, 0)
		pass.End()
		dev.Submit(first.Finish(), second.Finish())
	}
	frame()
	frame()
	if len(got) != 1 {
		t.Fatalf("reported %d errors over two frames, want 1: %v", len(got), got)
	}
	if got[0].Code != ErrInvalidDescriptor || !strings.Contains(got[0].Message, `render pass 1: pipeline "mrt"`) {
		t.Fatalf("error = %v, want ErrInvalidDescriptor for render pass 1 and pipeline \"mrt\"", got[0])
	}
}

func TestPipelineRefusalLogsOnceWhenOnErrorIsNil(t *testing.T) {
	sr := NewSoftwareRenderer(8, 8, FormatUndefined)
	dev := sr.Device()
	dev.onError = nil

	type entry struct {
		level logging.Level
		msg   string
	}
	var logged []entry
	logging.SetSink(func(level logging.Level, msg string) {
		logged = append(logged, entry{level: level, msg: msg})
	})
	t.Cleanup(func() { logging.SetSink(nil) })

	mod := MustCompileWGSL(mrtLimitWGSL)
	pipe, err := dev.CreatePipeline(nil, PipelineDesc{
		Label:         "depth-mismatch",
		Vertex:        ShaderStage{Module: mod, EntryPoint: "vs_main"},
		Fragment:      ShaderStage{Module: mod, EntryPoint: "fs_main"},
		VertexBuffers: []VertexBufferLayout{{Stride: 12, Attributes: []VertexAttribute{{Location: 0, Format: VertexFloat32x3}}}},
		Targets:       []ColorTargetState{{Format: FormatRGBA8Unorm}},
		DepthStencil:  &DepthStencilState{Format: FormatDepth24Plus},
	})
	if err != nil {
		t.Fatalf("CreatePipeline: %v", err)
	}
	tex, err := dev.CreateTexture(nil, TextureDesc{Width: 8, Height: 8, Format: FormatRGBA8Unorm, Usage: TextureRenderAttachment})
	if err != nil {
		t.Fatalf("CreateTexture: %v", err)
	}
	frame := func() {
		enc := dev.BeginEncoder()
		pass := enc.BeginRenderPass(RenderPassDesc{ColorAttachments: []ColorAttachment{{Texture: tex}}})
		pass.SetPipeline(pipe)
		pass.Draw(3, 0)
		pass.End()
		dev.Submit(enc.Finish())
	}
	frame()
	frame()

	if len(logged) != 1 {
		t.Fatalf("logged %d warnings over two frames, want 1: %v", len(logged), logged)
	}
	if logged[0].level != logging.Warn || !strings.Contains(logged[0].msg, `gpu: render pass 0: pipeline "depth-mismatch"`) {
		t.Fatalf("logged = %+v, want Warn mentioning pipeline \"depth-mismatch\"", logged[0])
	}
}
