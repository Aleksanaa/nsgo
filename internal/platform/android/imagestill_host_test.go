//go:build android || nsgoandroidhost

package android

import (
	"image"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestImageStillEncodeAndTrackImages(t *testing.T) {
	extractImageFlags := func(t *testing.T, sendImageStill bool, cfg driver.ImageConfig) byte {
		t.Helper()
		b := &driver.MountBatch{
			Root: 1,
			Items: []driver.MountItem{
				driver.NewImageItem(1, &cfg),
			},
		}
		var w writer
		encodeWith(&w, b, false, false, false, sendImageStill, false, false, []uint32{7}, nil, nil, nil)
		// Layout: root(4) + layoutAnim(1) + first(1) + itemCount(4) + kind(1) + id(4) + request(4) + mode(1) + blur(4) + fade(4) = 28 bytes before flags.
		const flagsOffset = 4 + 1 + 1 + 4 + 1 + 4 + 4 + 1 + 4 + 4
		if len(w.buf) <= flagsOffset {
			t.Fatalf("encoded batch too short: %d bytes", len(w.buf))
		}
		return w.buf[flagsOffset]
	}

	if got := extractImageFlags(t, false, driver.ImageConfig{Still: true}); got != 0 {
		t.Fatalf("legacy flags for Still=true Smooth = %d, want 0", got)
	}
	if got := extractImageFlags(t, true, driver.ImageConfig{Still: true}); got != 2 {
		t.Fatalf("modern flags for Still=true Smooth = %d, want 2", got)
	}
	if got := extractImageFlags(t, true, driver.ImageConfig{Still: true, Sampling: driver.ImageSamplingNearest}); got != 3 {
		t.Fatalf("modern flags for Still=true Nearest = %d, want 3", got)
	}

	// trackImages starts a fresh load when Still toggles on an encoded source, and does not for Pixels.
	s := &surface{}
	tv := &treeView{id: 1, images: map[driver.NodeID]*imageView{}}
	src := driver.ImageSource{URI: "https://example.com/a.gif"}
	var frames []pixelFrame

	reqs1, loads1 := s.trackImages(tv, &driver.MountBatch{Items: []driver.MountItem{
		{Kind: driver.ItemCreate, ID: 1, View: driver.KindImage},
		driver.NewImageItem(1, &driver.ImageConfig{Source: src, Still: false}),
	}}, &frames)
	if len(reqs1) != 1 || len(loads1) != 1 {
		t.Fatalf("initial trackImages = reqs:%v loads:%d, want 1/1", reqs1, len(loads1))
	}

	reqs2, loads2 := s.trackImages(tv, &driver.MountBatch{Items: []driver.MountItem{
		driver.NewImageItem(1, &driver.ImageConfig{Source: src, Still: false}),
	}}, &frames)
	if reqs2[0] != reqs1[0] || len(loads2) != 0 {
		t.Fatalf("unchanged Still trackImages = reqs:%v loads:%d, want same req and 0 loads", reqs2, len(loads2))
	}

	reqs3, loads3 := s.trackImages(tv, &driver.MountBatch{Items: []driver.MountItem{
		driver.NewImageItem(1, &driver.ImageConfig{Source: src, Still: true}),
	}}, &frames)
	if reqs3[0] == reqs1[0] || len(loads3) != 1 {
		t.Fatalf("toggled Still trackImages = reqs:%v loads:%d, want new req and 1 load", reqs3, len(loads3))
	}

	px := image.NewRGBA(image.Rect(0, 0, 2, 2))
	pxSrc := driver.ImageSource{Pixels: px, Version: 1}
	reqs4, _ := s.trackImages(tv, &driver.MountBatch{Items: []driver.MountItem{
		driver.NewImageItem(1, &driver.ImageConfig{Source: pxSrc, Still: false}),
	}}, &frames)
	reqs5, loads5 := s.trackImages(tv, &driver.MountBatch{Items: []driver.MountItem{
		driver.NewImageItem(1, &driver.ImageConfig{Source: pxSrc, Still: true}),
	}}, &frames)
	if reqs5[0] != reqs4[0] || len(loads5) != 0 {
		t.Fatalf("toggling Still on Pixels = reqs:%v/%v loads:%d, want unchanged req and 0 loads", reqs4, reqs5, len(loads5))
	}
}
