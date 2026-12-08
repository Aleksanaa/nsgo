package core

import (
	"slices"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestOnMemoryPressureLevelsOrderAndDisposal(t *testing.T) {
	var events []string
	oldFree := freeOSMemory
	freeOSMemory = func() { events = append(events, "free-os") }
	t.Cleanup(func() { freeOSMemory = oldFree })

	var root *Scope
	var showChild *Signal[bool]
	h := newHost(t, Size{Width: 100, Height: 100}, func(cx *Scope) Node {
		root = cx
		showChild = NewSignal(cx, true)
		cx.OnMemoryPressure(func(level MemoryPressure) {
			events = append(events, "root:"+level.String())
		})
		return Show{
			When: showChild.Get,
			Then: func(cx *Scope) Node {
				cx.OnMemoryPressure(func(level MemoryPressure) {
					events = append(events, "child:"+level.String())
				})
				return View{}
			},
		}
	})
	h.commit()

	// Warning fires both handlers in registration order, then queues ItemTrimMemory and frees OS memory.
	h.tree.Dispatch(driver.Event{Kind: driver.EventMemoryPressure, Index: int(MemoryPressureWarning)})
	want := []string{"root:warning", "child:warning", "free-os"}
	if !slices.Equal(events, want) {
		t.Fatalf("events after warning = %v, want %v", events, want)
	}
	b := h.commit()
	var trim *driver.MountItem
	for i := range b.Items {
		if b.Items[i].Kind == driver.ItemTrimMemory {
			trim = &b.Items[i]
			break
		}
	}
	if trim == nil || MemoryPressure(trim.Count) != MemoryPressureWarning {
		t.Fatalf("batch trim item = %#v, want ItemTrimMemory(Warning)", trim)
	}

	// Identical consecutive levels still fire (memory pressure is a discrete event, not deduplicated).
	events = nil
	h.tree.Dispatch(driver.Event{Kind: driver.EventMemoryPressure, Index: int(MemoryPressureWarning)})
	if !slices.Equal(events, want) {
		t.Fatalf("events after repeated warning = %v, want %v", events, want)
	}
	h.commit()

	// Disposing the child scope removes its handler while keeping the root's.
	events = nil
	root.rt.run(root, func() { showChild.Set(false) })
	h.commit()
	h.tree.Dispatch(driver.Event{Kind: driver.EventMemoryPressure, Index: int(MemoryPressureCritical)})
	want = []string{"root:critical", "free-os"}
	if !slices.Equal(events, want) {
		t.Fatalf("events after child disposed = %v, want %v", events, want)
	}
	b = h.commit()
	trim = nil
	for i := range b.Items {
		if b.Items[i].Kind == driver.ItemTrimMemory {
			trim = &b.Items[i]
			break
		}
	}
	if trim == nil || MemoryPressure(trim.Count) != MemoryPressureCritical {
		t.Fatalf("batch trim item = %#v, want ItemTrimMemory(Critical)", trim)
	}

	// Zero / invalid levels are ignored.
	events = nil
	h.tree.Dispatch(driver.Event{Kind: driver.EventMemoryPressure, Index: 0})
	h.tree.Dispatch(driver.Event{Kind: driver.EventMemoryPressure, Index: 99})
	if len(events) != 0 {
		t.Fatalf("invalid levels ran handlers: %v", events)
	}
}

func TestMemoryPressureDropsIdleSoundsAndReloadsOnPlay(t *testing.T) {
	oldFree := freeOSMemory
	freeOSMemory = func() {}
	t.Cleanup(func() { freeOSMemory = oldFree })

	var cx *Scope
	h := newHost(t, Size{Width: 100, Height: 100}, func(c *Scope) Node { cx = c; return View{} })
	h.tree.SetEnvironment(Environment{Audio: true, AudioPlaybackControls: true})
	h.commit()

	var idleSound, playingSound *Sound
	cx.LoadSound(AudioSource{URI: "asset:sounds/idle.wav"}, func(s *Sound, err error) {
		if err != nil {
			t.Fatalf("load idle: %v", err)
		}
		idleSound = s
	})
	cx.LoadSound(AudioSource{URI: "asset:sounds/active.wav"}, func(s *Sound, err error) {
		if err != nil {
			t.Fatalf("load active: %v", err)
		}
		playingSound = s
	})
	items := audioItems(h.commit())
	if len(items) != 2 {
		t.Fatalf("initial audio items = %d, want 2", len(items))
	}
	idleID, activeID := items[0].Count, items[1].Count
	reportAudio(h, idleID, driver.AudioEvent{Phase: driver.AudioLoaded, Duration: 200 * time.Millisecond, Bytes: 4096})
	reportAudio(h, activeID, driver.AudioEvent{Phase: driver.AudioLoaded, Duration: 300 * time.Millisecond, Bytes: 8192})
	h.commit()

	if idleSound == nil || playingSound == nil {
		t.Fatal("sounds did not load")
	}
	if cx.rt.audioState().decoded != 4096+8192 {
		t.Fatalf("decoded = %d, want %d", cx.rt.audioState().decoded, 4096+8192)
	}

	// Start playing activeSound; keep idleSound idle.
	pb := playingSound.Play(SoundVoice{Volume: 0.8})
	h.commit()

	// Memory pressure unloads idleSound only, preserving playingSound.
	h.tree.Dispatch(driver.Event{Kind: driver.EventMemoryPressure, Index: int(MemoryPressureCritical)})
	b := h.commit()
	cmds := audioCommands(b)
	if len(cmds) != 1 || cmds[0] != audioCommands(&driver.MountBatch{Items: []driver.MountItem{{Kind: driver.ItemAudio, Count: idleID, Payload: &driver.AudioRequest{Command: driver.AudioUnload}}}})[0] {
		t.Fatalf("audio commands on memory pressure = %v, want unload of idle sound %d only", cmds, idleID)
	}
	if cx.rt.audioState().decoded != 8192 {
		t.Fatalf("decoded after trim = %d, want 8192", cx.rt.audioState().decoded)
	}
	if pb.Ended() {
		t.Fatal("playing sound playback ended unexpectedly")
	}

	// Playing the evicted sound transparently reloads it and then plays with latest voice settings.
	reloadedPb := idleSound.Play(SoundVoice{Volume: 0.5})
	reloadedPb.SetVolume(0.9)
	items = audioItems(h.commit())
	if len(items) != 1 || items[0].Audio().Command != driver.AudioLoad {
		t.Fatalf("expected AudioLoad after playing evicted sound, got %v", audioCommands(&driver.MountBatch{Items: items}))
	}
	newID := items[0].Count
	if newID == idleID {
		t.Fatalf("reloaded sound reused old id %d", idleID)
	}
	reportAudio(h, newID, driver.AudioEvent{Phase: driver.AudioLoaded, Duration: 200 * time.Millisecond, Bytes: 4096})
	items = audioItems(h.commit())
	if len(items) != 1 || items[0].Audio().Command != driver.AudioPlay || items[0].Count != newID {
		t.Fatalf("expected AudioPlay after reload finished, got %v", audioCommands(&driver.MountBatch{Items: items}))
	}
	if items[0].Audio().Volume != 0.9 {
		t.Fatalf("reloaded play volume = %g, want 0.9", items[0].Audio().Volume)
	}
}
