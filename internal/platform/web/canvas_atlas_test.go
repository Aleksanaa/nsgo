//go:build js && wasm

package web

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/canvastest"
)

func TestAtlasBatchMatchesImages(t *testing.T) {
	s, _ := canvasZoomSurface(t)
	s.EnableCanvasImages()
	pair := canvastest.AtlasBatchPair(nil)
	v := mountCanvas(s, 6, 7, 1, driver.Points(pair.Width), driver.Points(pair.Height))
	bw, bh := pair.Width*canvastest.Scale, pair.Height*canvastest.Scale
	s.mount(&driver.MountBatch{Items: []driver.MountItem{{Kind: driver.ItemCanvas, ID: 7, Drawing: pair.Want}}})
	waitCanvasBitmap(t, v, bw, bh)
	want := canvasPixels(v)

	s.mount(&driver.MountBatch{Items: []driver.MountItem{{Kind: driver.ItemCanvas, ID: 7, Drawing: pair.Got}}})
	waitCanvasBitmap(t, v, bw, bh)
	got := canvasPixels(v)

	if msg := pair.Compare(want, got); msg != "" {
		t.Error(msg)
	}
}
