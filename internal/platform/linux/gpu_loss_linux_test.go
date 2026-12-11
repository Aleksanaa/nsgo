//go:build linux && !android

package linux

import (
	"strings"
	"sync/atomic"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestLinuxGPURenderErrorDrainsFramesRunsColorCleanupAndEmitsDeviceLost(t *testing.T) {
	var emitted []*driver.GPUEvent
	var emittedID driver.NodeID
	prevDispatch := linuxDispatchGPUEvent
	linuxDispatchGPUEvent = func(_ *window, id driver.NodeID, ev *driver.GPUEvent) {
		emittedID = id
		emitted = append(emitted, ev)
	}
	t.Cleanup(func() { linuxDispatchGPUEvent = prevDispatch })

	var completed [3]atomic.Int32
	var colorCleaned atomic.Int32
	w := &window{}
	v := &view{id: 42}
	g := &glGPUView{
		ctx:          &glGPUContext{},
		generation:   3,
		realized:     true,
		hasRendered:  true,
		hdrFBO:       7,
		hdrTex:       8,
		hdrW:         64,
		hdrH:         64,
		colorCleanup: func() { colorCleaned.Add(1) },
		resetStatus:  func() uint32 { return 0 },
		frames: []driver.GPUFrame{
			{Generation: 3, OnComplete: func() { completed[0].Add(1) }},
			{Generation: 3, OnComplete: func() { completed[1].Add(1) }},
			{Generation: 3, OnComplete: func() { completed[2].Add(1) }},
		},
	}

	w.handleGPURenderError(v, g, "GtkGLArea context error")

	for i := range completed {
		if got := completed[i].Load(); got != 1 {
			t.Errorf("frame[%d].OnComplete called %d times, want 1", i, got)
		}
	}
	if got := colorCleaned.Load(); got != 1 {
		t.Errorf("colorCleanup called %d times, want 1", got)
	}
	if g.colorCleanup != nil {
		t.Errorf("g.colorCleanup not cleared after error")
	}
	if g.frames != nil || g.ctx != nil || g.realized || g.hasRendered {
		t.Errorf("post-error state not reset: frames=%d ctx=%v realized=%v hasRendered=%v",
			len(g.frames), g.ctx != nil, g.realized, g.hasRendered)
	}
	if g.hdrFBO != 0 || g.hdrTex != 0 || g.hdrW != 0 || g.hdrH != 0 || g.resetStatus != nil {
		t.Errorf("post-error HDR/reset state not cleared: fbo=%d tex=%d size=%dx%d resetStatus=%v",
			g.hdrFBO, g.hdrTex, g.hdrW, g.hdrH, g.resetStatus != nil)
	}
	if emittedID != 42 || len(emitted) != 1 {
		t.Fatalf("emitted = (id=%d, count=%d), want (42, 1)", emittedID, len(emitted))
	}
	ev := emitted[0]
	if ev.Kind != driver.GPUEventDeviceLost || ev.Generation != 3 || ev.LostReason != driver.GPULostReset || ev.Message != "GtkGLArea context error" {
		t.Errorf("emitted event = %+v, want GPUEventDeviceLost gen=3 GPULostReset", ev)
	}
}

func TestLinuxGPURenderErrorUnrealizedDrainsFramesAndEmitsUnsupported(t *testing.T) {
	var emitted []*driver.GPUEvent
	prevDispatch := linuxDispatchGPUEvent
	linuxDispatchGPUEvent = func(_ *window, _ driver.NodeID, ev *driver.GPUEvent) {
		emitted = append(emitted, ev)
	}
	t.Cleanup(func() { linuxDispatchGPUEvent = prevDispatch })

	var completed, colorCleaned atomic.Int32
	w := &window{}
	v := &view{id: 11}
	g := &glGPUView{
		generation:   0,
		realized:     false,
		colorCleanup: func() { colorCleaned.Add(1) },
		frames:       []driver.GPUFrame{{OnComplete: func() { completed.Add(1) }}},
	}

	w.handleGPURenderError(v, g, "GL context creation failed")

	if completed.Load() != 1 {
		t.Errorf("OnComplete called %d times, want 1", completed.Load())
	}
	if colorCleaned.Load() != 1 {
		t.Errorf("colorCleanup called %d times, want 1", colorCleaned.Load())
	}
	if len(emitted) != 1 || emitted[0].Kind != driver.GPUEventError || emitted[0].ErrorCode != driver.GPUErrorUnsupported {
		t.Fatalf("emitted = %+v, want single GPUEventError/GPUErrorUnsupported", emitted)
	}
}

func TestLinuxGPUGraphicsResetStatusTriggersDeviceLost(t *testing.T) {
	var emitted []*driver.GPUEvent
	prevDispatch := linuxDispatchGPUEvent
	linuxDispatchGPUEvent = func(_ *window, _ driver.NodeID, ev *driver.GPUEvent) {
		emitted = append(emitted, ev)
	}
	t.Cleanup(func() { linuxDispatchGPUEvent = prevDispatch })

	w := &window{}
	v := &view{id: 7}

	// GL_NO_ERROR (0) must be a no-op.
	gOK := &glGPUView{
		ctx:         &glGPUContext{},
		generation:  2,
		realized:    true,
		resetStatus: func() uint32 { return 0 },
	}
	if w.checkGPUGraphicsReset(v, gOK) {
		t.Fatal("checkGPUGraphicsReset returned true for GL_NO_ERROR")
	}
	if !gOK.realized || gOK.ctx == nil || len(emitted) != 0 {
		t.Fatalf("GL_NO_ERROR unexpectedly modified state or emitted events: %+v", emitted)
	}

	// Non-zero reset status (GL_GUILTY_CONTEXT_RESET) must drain frames, run colorCleanup, drop ctx, and emit GPUEventDeviceLost.
	var completed, colorCleaned atomic.Int32
	gLost := &glGPUView{
		ctx:          &glGPUContext{},
		generation:   4,
		realized:     true,
		hasRendered:  true,
		colorCleanup: func() { colorCleaned.Add(1) },
		resetStatus:  func() uint32 { return gpuGLGuiltyContextReset },
		frames:       []driver.GPUFrame{{Generation: 4, OnComplete: func() { completed.Add(1) }}},
	}
	if !w.checkGPUGraphicsReset(v, gLost) {
		t.Fatal("checkGPUGraphicsReset returned false for GL_GUILTY_CONTEXT_RESET")
	}
	if completed.Load() != 1 || colorCleaned.Load() != 1 {
		t.Errorf("completed=%d colorCleaned=%d, want 1 and 1", completed.Load(), colorCleaned.Load())
	}
	if gLost.realized || gLost.ctx != nil || gLost.colorCleanup != nil {
		t.Errorf("expected realized=false, ctx=nil, colorCleanup=nil after graphics reset")
	}
	if len(emitted) != 1 || emitted[0].Kind != driver.GPUEventDeviceLost || emitted[0].Generation != 4 || emitted[0].LostReason != driver.GPULostReset {
		t.Fatalf("emitted = %+v, want GPUEventDeviceLost gen=4 GPULostReset", emitted)
	}
	if !strings.Contains(emitted[0].Message, "guilty") {
		t.Errorf("reset message = %q, want mention of guilty context reset", emitted[0].Message)
	}
}
