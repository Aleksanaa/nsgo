package nsgotest_test

import (
	"slices"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/audio"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestSimulateMemoryPressureLevelsAndScopeCleanup(t *testing.T) {
	var seen []string
	var showChild *core.Signal[bool]

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		showChild = core.NewSignal(cx, true)
		cx.OnMemoryPressure(func(level core.MemoryPressure) {
			seen = append(seen, "root:"+level.String())
		})
		return core.View{
			Children: []core.Node{
				core.Show{
					When: showChild.Get,
					Then: func(cx *core.Scope) core.Node {
						cx.OnMemoryPressure(func(level core.MemoryPressure) {
							seen = append(seen, "child:"+level.String())
						})
						return core.View{TestID: "child"}
					},
				},
			},
		}
	})

	app.SimulateMemoryPressure(core.MemoryPressureWarning)
	app.SimulateMemoryPressure(core.MemoryPressureCritical)
	want := []string{"root:warning", "child:warning", "root:critical", "child:critical"}
	if !slices.Equal(seen, want) {
		t.Fatalf("seen = %v, want %v", seen, want)
	}

	seen = nil
	app.Post(func() { showChild.Set(false) })
	app.Settle()
	app.SimulateMemoryPressure(core.MemoryPressureWarning)
	if !slices.Equal(seen, []string{"root:warning"}) {
		t.Fatalf("after hiding child, seen = %v, want [root:warning]", seen)
	}
}

func TestSimulateMemoryPressureTrimsCachesAndIdleSounds(t *testing.T) {
	unkeptData := make([]byte, 120)
	unkeptData[0] = 1
	keptData := make([]byte, 200)
	keptData[0] = 2
	unkeptSrc := core.ImageSource{Data: unkeptData}
	keptSrc := core.ImageSource{Data: keptData}

	var idleSound, playingSound *audio.Sound
	var playingPb *audio.Playback
	var handlerRan bool

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		cx.SetImageCacheLimit(1 << 20)
		_ = cx.KeepImage(keptSrc)
		cx.OnMemoryPressure(func(level core.MemoryPressure) {
			if level == core.MemoryPressureCritical {
				handlerRan = true
			}
		})
		audio.LoadSound(cx, audio.Source{URI: "asset:sounds/idle.wav"}, func(s *audio.Sound, err error) {
			if err != nil {
				t.Errorf("load idle: %v", err)
				return
			}
			idleSound = s
		})
		audio.LoadSound(cx, audio.Source{URI: "asset:sounds/playing.wav"}, func(s *audio.Sound, err error) {
			if err != nil {
				t.Errorf("load playing: %v", err)
				return
			}
			playingSound = s
			playingPb = s.Play(audio.Voice{Loop: true})
		})
		return core.Canvas{
			TestID: "canvas",
			Style:  core.Style{Width: core.Pt(64), Height: core.Pt(64)},
			Draw: func(d *core.Drawing, _ core.Size) {
				d.DrawImage(unkeptSrc, 0, 0)
				d.DrawImage(keptSrc, 0, 0)
			},
		}
	}, nsgotest.Environment(core.Environment{Audio: true}), func(a *nsgotest.App) {
		a.AudioDurations = map[string]time.Duration{
			"asset:sounds/idle.wav":    250 * time.Millisecond,
			"asset:sounds/playing.wav": 500 * time.Millisecond,
		}
	})

	if !app.ImageCached(unkeptSrc) || !app.CanvasImageCached(unkeptSrc) || app.UnkeptImageCacheBytes() != 120 {
		t.Fatalf("before memory pressure: cached=%v canvas=%v unkept=%d", app.ImageCached(unkeptSrc), app.CanvasImageCached(unkeptSrc), app.UnkeptImageCacheBytes())
	}
	if idleSound == nil || playingSound == nil || playingPb == nil {
		t.Fatal("expected both sounds to load")
	}

	app.SimulateMemoryPressure(core.MemoryPressureCritical)
	if !handlerRan {
		t.Fatal("critical memory pressure handler did not run")
	}
	if app.ImageCacheLimit != 1<<20 {
		t.Fatalf("ImageCacheLimit changed to %d, want %d", app.ImageCacheLimit, 1<<20)
	}
	if app.ImageCached(unkeptSrc) || app.CanvasImageCached(unkeptSrc) || app.UnkeptImageCacheBytes() != 0 {
		t.Fatalf("after memory pressure: cached=%v canvas=%v unkept=%d, want false/false/0", app.ImageCached(unkeptSrc), app.CanvasImageCached(unkeptSrc), app.UnkeptImageCacheBytes())
	}
	if !app.ImageCached(keptSrc) || !app.CanvasImageCached(keptSrc) || app.ImageCacheBytes() != 200 {
		t.Fatalf("kept image evicted: cached=%v canvas=%v total=%d", app.ImageCached(keptSrc), app.CanvasImageCached(keptSrc), app.ImageCacheBytes())
	}

	var idleUnloaded, playingUnloaded bool
	for _, s := range app.Sounds {
		switch s.Source.URI {
		case "asset:sounds/idle.wav":
			idleUnloaded = s.Unloaded
		case "asset:sounds/playing.wav":
			playingUnloaded = s.Unloaded
		}
	}
	if !idleUnloaded {
		t.Fatal("idle decoded sound was not unloaded on memory pressure")
	}
	if playingUnloaded || playingPb.Ended() {
		t.Fatal("actively playing sound was unloaded on memory pressure")
	}

	// Playing the evicted idle sound reloads and plays it cleanly.
	reloaded := idleSound.Play(audio.Voice{Volume: 0.75})
	app.Settle()
	if reloaded.Ended() {
		t.Fatal("reloaded sound playback ended immediately")
	}
	var reloadedPlays int
	for _, s := range app.Sounds {
		if s.Source.URI == "asset:sounds/idle.wav" && !s.Unloaded {
			reloadedPlays += len(s.Plays)
		}
	}
	if reloadedPlays != 1 {
		t.Fatalf("reloaded idle sound plays = %d, want 1", reloadedPlays)
	}
}
