package driver

import (
	"strconv"
	"testing"
)

// TestGPUSoftwareBoundsRetainedFramesAndDebugEvents submits more frames than the debug event limit and checks the device counts every frame but keeps only the most recent maxSoftDebugEvents events, in order (#3084).
func TestGPUSoftwareBoundsRetainedFramesAndDebugEvents(t *testing.T) {
	const frames = 3*maxSoftDebugEvents + 7
	dev := NewGPUSoftwareDevice(4, 4, GPUViewConfig{})
	for i := range frames {
		frame := GPUFrame{DebugOps: []GPUDebugOp{{Kind: GPUDebugInsertMarker, Label: strconv.Itoa(i)}}}
		if _, err := dev.Submit(frame); err != nil {
			t.Fatalf("Submit %d: %v", i, err)
		}
		if n := len(dev.debugEvents); n > 2*maxSoftDebugEvents {
			t.Fatalf("after frame %d the device holds %d debug events, want at most %d", i, n, 2*maxSoftDebugEvents)
		}
	}
	if got := dev.FrameCount(); got != frames {
		t.Errorf("FrameCount = %d, want %d", got, frames)
	}
	events := dev.DebugEvents()
	if len(events) != maxSoftDebugEvents {
		t.Fatalf("DebugEvents len = %d, want %d", len(events), maxSoftDebugEvents)
	}
	for i, ev := range events {
		if want := strconv.Itoa(frames - maxSoftDebugEvents + i); ev.Kind != "marker" || ev.Label != want {
			t.Fatalf("DebugEvents[%d] = %+v, want marker %q", i, ev, want)
		}
	}
}
