package apple

import (
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// A canvas draws at once on the main thread, as NSH's does, unless it paints
// often (FrequentCanvasPaints a second or more: an animation, live data) and
// keeps no static layer, when Core Animation replays it on its threads
// (drawsAsynchronously) and the main thread stays free. Drawing asynchronously
// holds graphics memory while any canvas does (tens of MB for the process) and
// Metal work per layer, which a canvas redrawn now and then gains nothing from.
// A drawing painted unchanged StableCanvasPaints times whose static part
// (driver.SplitCanvas) is long keeps that part as a CGLayer, and each paint
// draws the layer and plays only the ops after it.
const (
	FrequentCanvasPaints = 10
	StableCanvasPaints   = 30
	MinStaticCanvasOps   = 128
)

// CanvasAsyncPolicy tracks how often a canvas paints and whether it holds a
// stable static prefix, deciding when Core Animation should draw the layer
// asynchronously (drawsAsynchronously) and when to build a static CGLayer.
type CanvasAsyncPolicy struct {
	Split   driver.CanvasSplit // At is 0 when no static prefix is kept
	Painted int                // paints of the current drawing without a kept layer
	Async   bool

	// paints in the second that began at since, and whether that second or the
	// one before it reached FrequentCanvasPaints.
	since    time.Time
	paints   int
	frequent bool
}

// Set resets the policy for a new drawing, or nil when the view is released.
func (p *CanvasAsyncPolicy) Set(d *driver.Drawing) {
	p.Painted, p.Split = 0, driver.CanvasSplit{}
	if d == nil {
		return
	}
	// Short static parts play faster than a layer draws.
	if s := driver.SplitCanvas(d); s.At >= MinStaticCanvasOps && s.Static(d) {
		p.Split = s
	}
}

// RecordPaint records a paint at now and updates whether the canvas is
// painting frequently.
func (p *CanvasAsyncPolicy) RecordPaint(now time.Time) {
	if !p.since.IsZero() && now.Sub(p.since) < time.Second {
		p.paints++
		if p.paints >= FrequentCanvasPaints {
			p.frequent = true
		}
		return
	}
	// A new second: the last one was slow, or a quiet second came between.
	if !p.since.IsZero() && (p.paints < FrequentCanvasPaints || now.Sub(p.since) >= 2*time.Second) {
		p.frequent = false
	}
	p.since, p.paints = now, 1
}

// KeepsStatic reports whether the static prefix is or is about to be kept as a
// layer; such a canvas draws synchronously on the main thread where its layer
// is created.
func (p *CanvasAsyncPolicy) KeepsStatic() bool {
	return p.Split.At > 0 && p.Painted >= StableCanvasPaints
}

// ShouldCreateStaticLayer increments the uncached paint count and reports
// whether a static CGLayer should be created on this paint.
func (p *CanvasAsyncPolicy) ShouldCreateStaticLayer() bool {
	p.Painted++
	return p.Painted > StableCanvasPaints && !p.Async
}

// NextAsync returns the desired drawsAsynchronously setting and whether it
// changed from the last applied value.
func (p *CanvasAsyncPolicy) NextAsync() (async, changed bool) {
	want := p.frequent && !p.KeepsStatic()
	if want == p.Async {
		return want, false
	}
	p.Async = want
	return want, true
}
