//go:build js && wasm

package harmonyos

import (
	"fmt"
	"syscall/js"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestTextEngineMeasureForwardsFontFamilyAndCachesLRU(t *testing.T) {
	type call struct {
		text   string
		size   float64
		weight float64
		italic bool
		family string
		width  float64
	}
	var calls []call

	bridge := js.Global().Get("Object").New()
	measureFn := js.FuncOf(func(_ js.Value, args []js.Value) any {
		c := call{
			text:   args[0].String(),
			size:   args[1].Float(),
			weight: args[2].Float(),
			italic: args[3].Bool(),
			family: args[4].String(),
			width:  args[5].Float(),
		}
		calls = append(calls, c)
		charW := 6.0
		if c.family == driver.FontMonospace {
			charW = 10.0
		}
		w := float64(len(c.text)) * charW
		h := c.size * 1.25
		if c.width > 0 && w > c.width {
			lines := int(w/c.width) + 1
			w = c.width
			h *= float64(lines)
		}
		return fmt.Sprintf("[%g,%g]", w, h)
	})
	defer measureFn.Release()
	bridge.Set("measure", measureFn)

	eng := &textEngine{bridge: bridge}

	// Default size/weight normalize to 16/400 and forward fontFamily accurately.
	prop := eng.measure("iiii", driver.TextStyle{Font: driver.Font{}}, driver.Auto)
	mono := eng.measure("iiii", driver.TextStyle{Font: driver.Font{Family: driver.FontMonospace}}, driver.Auto)
	if len(calls) != 2 {
		t.Fatalf("bridge calls = %d, want 2", len(calls))
	}
	if calls[0].family != "" || calls[0].size != 16 || calls[0].weight != 400 {
		t.Errorf("proportional call = %+v, want family=\"\" size=16 weight=400", calls[0])
	}
	if calls[1].family != driver.FontMonospace || calls[1].size != 16 || calls[1].weight != 400 {
		t.Errorf("monospace call = %+v, want family=%q size=16 weight=400", calls[1], driver.FontMonospace)
	}
	if prop.Width >= mono.Width {
		t.Fatalf("expected monospace width (%v) > proportional width (%v)", mono.Width, prop.Width)
	}

	// Explicit default size=16/weight=400 hits the same cache entry as zero defaults.
	propAgain := eng.measure("iiii", driver.TextStyle{Font: driver.Font{Size: 16, Weight: 400}}, driver.Auto)
	if propAgain != prop {
		t.Fatalf("cached proportional = %+v, want %+v", propAgain, prop)
	}
	if len(calls) != 2 {
		t.Fatalf("expected cache hit for normalized default font, got %d calls", len(calls))
	}

	// Bounded measurement comfortably wider than cached unwrapped width reuses
	// the cached unwrapped size without another bridge round trip.
	boundedFits := eng.measure("iiii", driver.TextStyle{Font: driver.Font{Family: driver.FontMonospace}}, 200)
	if boundedFits != mono {
		t.Fatalf("bounded fitting = %+v, want %+v", boundedFits, mono)
	}
	if len(calls) != 2 {
		t.Fatalf("expected unwrapped-fit cache hit, got %d calls", len(calls))
	}

	// Narrow maxWidth must still query the host for wrapped height.
	wrapped := eng.measure("iiii", driver.TextStyle{Font: driver.Font{Family: driver.FontMonospace}}, 15)
	if len(calls) != 3 {
		t.Fatalf("expected bridge call for wrapping width, got %d calls", len(calls))
	}
	if wrapped.Width != 15 || wrapped.Height <= mono.Height {
		t.Fatalf("wrapped = %+v, want width=15 and height > %v", wrapped, mono.Height)
	}

	// Overflowing 4,096 unique entries must not wipe recent measurements.
	callsBefore := len(calls)
	st := driver.TextStyle{Font: driver.Font{Size: 14, Weight: 400}}
	for i := range measureCacheCapacity + 64 {
		eng.measure(fmt.Sprintf("s-%d", i), st, driver.Auto)
	}
	if len(calls)-callsBefore != measureCacheCapacity+64 {
		t.Fatalf("unique fill bridge calls = %d, want %d", len(calls)-callsBefore, measureCacheCapacity+64)
	}
	callsAfterFill := len(calls)
	// Re-measuring the most recent 2,000 entries must be 100% cache hits.
	for i := measureCacheCapacity + 64 - 2000; i < measureCacheCapacity+64; i++ {
		eng.measure(fmt.Sprintf("s-%d", i), st, driver.Auto)
	}
	if len(calls) != callsAfterFill {
		t.Fatalf("recent entries after overflow triggered %d bridge misses, want 0", len(calls)-callsAfterFill)
	}
}

func TestHarmonyOSLeavesChunkHostNil(t *testing.T) {
	if driver.ChunkHost != nil {
		t.Fatalf("driver.ChunkHost = %T, want nil for unsplit HarmonyOS HAP builds", driver.ChunkHost)
	}
}
