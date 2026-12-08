//go:build android && nsgotest

package android

import (
	"encoding/json"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/audio"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/testhost"
)

// The test package's nsgo.yaml sets android.media_playback, so the runtime's
// MediaPlaybackService keeps published playback going while the view is hidden.
func TestNativeAndroidNowPlayingBackgroundPlayback(t *testing.T) {
	var cx *core.Scope
	window, err := testhost.Current().Open(func(scope *core.Scope) core.Node {
		cx = scope
		return core.View{}
	}, testhost.Options{})
	if err != nil {
		t.Fatal(err)
	}
	s := window.(*testSurface)
	s.Sync()
	visible := func(value bool) {
		t.Helper()
		if err := s.do(map[string]any{"op": "view-visibility", "visible": value}); err != nil {
			t.Fatal(err)
		}
	}
	type service struct{ Publishes, Running, Foreground bool }
	probe := func() service {
		t.Helper()
		data, err := s.ask(map[string]any{"op": "media-playback-service"})
		if err != nil {
			t.Fatal(err)
		}
		var got service
		if err := json.Unmarshal([]byte(data), &got); err != nil {
			t.Fatalf("media-playback-service %q: %v", data, err)
		}
		return got
	}
	t.Cleanup(func() {
		cx.Post(cx.ClearNowPlaying)
		_ = s.do(map[string]any{"op": "view-visibility", "visible": true})
	})

	var first, second *audio.Player
	var firstProgress, secondProgress atomic.Int64
	var playbackError atomic.Pointer[string]
	report := func(err error) {
		if err != nil {
			message := err.Error()
			playbackError.Store(&message)
		}
	}
	publish := func(rate float32) {
		cx.SetNowPlaying(core.NowPlaying{Title: "Background", Duration: 20 * time.Second, Rate: rate,
			Commands: []core.MediaCommandKind{core.MediaPlay, core.MediaPause}})
	}
	start := func(progress *atomic.Int64, onEnd func()) *audio.Player {
		p := audio.NewPlayer(cx, audio.Source{Data: silentAudioWAV(20 * time.Second)}, audio.PlayerOptions{
			ProgressInterval: 50 * time.Millisecond,
			OnProgress:       func(pos, _ time.Duration) { progress.Store(int64(pos)) },
			OnEnd:            onEnd,
			OnError:          report,
		})
		p.Play(report)
		return p
	}
	wait := func(reason string, done func() bool) {
		t.Helper()
		for deadline := time.Now().Add(6 * time.Second); !done(); time.Sleep(10 * time.Millisecond) {
			if message := playbackError.Load(); message != nil {
				t.Fatal(*message)
			}
			if time.Now().After(deadline) {
				t.Fatalf("%s: first=%s second=%s service=%+v", reason, time.Duration(firstProgress.Load()), time.Duration(secondProgress.Load()), probe())
			}
		}
	}
	state := func(p **audio.Player) audio.PlayerState {
		result := make(chan audio.PlayerState, 1)
		cx.Post(func() { result <- (*p).State() })
		return awaitAudio(t, result)
	}

	cx.Post(func() {
		first = start(&firstProgress, func() {
			first.Close()
			second = start(&secondProgress, nil)
		})
		publish(1)
	})
	wait("the first track starts in the foreground service", func() bool {
		return firstProgress.Load() > 0 && probe() == service{Publishes: true, Running: true, Foreground: true}
	})

	visible(false)
	before := firstProgress.Load()
	wait("published playback advances while hidden", func() bool {
		return firstProgress.Load()-before >= int64(200*time.Millisecond)
	})
	cx.Post(func() { first.Seek(19700 * time.Millisecond) })
	wait("the second track starts from the end callback while hidden", func() bool { return secondProgress.Load() > 0 })

	cx.Post(func() {
		second.Pause()
		publish(0)
	})
	wait("pausing leaves the foreground", func() bool {
		return state(&second) == audio.PlayerPaused && probe() == service{Publishes: true, Running: true}
	})
	before = secondProgress.Load()
	cx.Post(func() {
		second.Play(report)
		publish(1)
	})
	wait("playback resumes while hidden", func() bool {
		return secondProgress.Load()-before >= int64(200*time.Millisecond) && probe().Foreground
	})

	cx.Post(cx.ClearNowPlaying)
	wait("clearing stops the service", func() bool { return probe() == service{} })
	cx.Post(second.Pause)
	wait("the player pauses", func() bool { return state(&second) == audio.PlayerPaused })
	before = secondProgress.Load()
	cx.Post(func() { second.Play(report) })
	time.Sleep(500 * time.Millisecond)
	if state(&second) != audio.PlayerPaused || secondProgress.Load() != before {
		t.Fatalf("a hidden view started unpublished audio: state=%v position=%s", state(&second), time.Duration(secondProgress.Load()))
	}
	visible(true)
}
