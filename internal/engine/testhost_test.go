package engine

import (
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/testhost"
)

func testhostOptions(observe func(uint32, *driver.MountBatch)) testhost.Options {
	return testhost.Options{Observe: observe}
}

func TestUseTestKeepsCommitChecksPerEngine(t *testing.T) {
	for _, checked := range []bool{false, true, false, true} {
		name := "measured"
		if checked {
			name = "normal"
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			o := Options{CheckCommits: !checked}
			o.UseTest(testhost.Options{CheckCommits: checked}, &TestPin{})
			if o.DataDir != "" {
				t.Cleanup(func() { os.RemoveAll(filepath.Dir(o.DataDir)) })
			}
			if o.CheckCommits != checked {
				t.Fatalf("test host did not give its engine independent checks: %t", o.CheckCommits)
			}
		})
	}
}

func TestUseTestObservesFrameRates(t *testing.T) {
	var mu sync.Mutex
	seen := map[uint32]core.FrameRateRange{}
	var opts Options
	opts.Windows = &core.WindowOptions{}
	opts.UseTest(testhost.Options{
		FrameRate: func(surface uint32, rate core.FrameRateRange) {
			mu.Lock()
			seen[surface] = rate
			mu.Unlock()
		},
	}, &TestPin{})
	if opts.DataDir != "" {
		t.Cleanup(func() { os.RemoveAll(filepath.Dir(opts.DataDir)) })
	}

	app := &recorder{mounted: make(chan struct{}, 1)}
	var winID uint32
	e := Start(app, func(cx *core.Scope) core.Node {
		cx.SetPreferredFrameRate(core.FrameRateRange{Preferred: 60})
		cx.OpenWindow(core.WindowOptions{}, func(w *core.Scope) core.Node {
			w.SetPreferredFrameRate(core.FrameRateRange{Minimum: 24, Maximum: 120, Preferred: 30})
			return core.View{}
		})
		return nil
	}, opts)
	defer e.Close()
	e.Sync()

	for _, b := range app.batches {
		for _, item := range b.Items {
			if item.Kind == driver.ItemOpenSurface {
				winID = item.Surface().ID
			}
		}
	}
	if winID == 0 {
		t.Fatal("window did not open")
	}

	mu.Lock()
	defer mu.Unlock()
	if got, want := seen[0], (core.FrameRateRange{Minimum: 60, Maximum: 60, Preferred: 60}); got != want {
		t.Errorf("surface 0 frame rate = %+v, want %+v", got, want)
	}
	if got, want := seen[winID], (core.FrameRateRange{Minimum: 24, Maximum: 120, Preferred: 30}); got != want {
		t.Errorf("window surface %d frame rate = %+v, want %+v", winID, got, want)
	}
}
