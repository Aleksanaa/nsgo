//go:build linux && !android

package linux

import (
	"github.com/ebitengine/purego"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestVideoControlsReportAndHoldPlayback(t *testing.T) {
	path := filepath.Join(t.TempDir(), "controls.webm")
	if err := os.WriteFile(path, videoRateClip, 0600); err != nil {
		t.Fatal(err)
	}
	events := make(chan string, 20)
	loads := make(chan struct{}, 1)
	failures := make(chan error, 1)
	w := startTestWindow(t, func(cx *core.Scope) core.Node {
		return core.Video{Source: path, Muted: true, Controls: true, Style: core.Style{Width: core.Pt(320), Height: core.Pt(240)}, OnLoad: func(core.VideoInfo) { loads <- struct{}{} }, OnPause: func(reason core.VideoPauseReason) {
			if reason != core.VideoPauseControls {
				events <- "wrong reason"
			} else {
				events <- "pause"
			}
		}, OnPlay: func() { events <- "play" }, OnError: func(err error) { failures <- err }}
	}, Options{Width: 400, Height: 300})
	select {
	case <-loads:
	case err := <-failures:
		skipWithoutPlayer(t, err)
		t.Fatal(err)
	// GStreamer starts the pipeline on its own thread, and a runner building
	// other packages at the same time can take longer than ten seconds to get
	// there: wait as long as the other native tests wait for a first event.
	case <-time.After(30 * time.Second):
		t.Fatal("video did not load")
	}
	var v *view
	w.onLoop(t, func() {
		for _, candidate := range w.views {
			if candidate != nil && candidate.video != nil {
				v = candidate
				break
			}
		}
	})
	if v == nil {
		t.Fatal("no native video")
	}
	event := func(want string) {
		t.Helper()
		select {
		case got := <-events:
			if got != want {
				t.Fatalf("event %s, want %s", got, want)
			}
		case <-time.After(3 * time.Second):
			t.Fatalf("missing %s callback", want)
		}
	}
	quiet := func() {
		t.Helper()
		time.Sleep(100 * time.Millisecond)
		select {
		case got := <-events:
			t.Fatalf("unexpected callback %s", got)
		default:
		}
	}
	var iconName func(uintptr) uintptr
	purego.RegisterLibFunc(&iconName, gtkLib, "gtk_button_get_icon_name")
	// Activate GtkMediaControls’ own button, which must report through the stream’s notification and then core’s callbacks.
	control := func() {
		var button uintptr
		w.onLoop(t, func() {
			wanted := "media-playback-start"
			if gtkMediaStreamGetPlaying(v.video.stream) != 0 {
				wanted = "media-playback-pause"
			}
			var find func(uintptr)
			find = func(widget uintptr) {
				if button != 0 {
					return
				}
				if goString(gTypeNameFromInstance(widget)) == "GtkButton" && strings.HasPrefix(goString(iconName(widget)), wanted) {
					button = widget
					return
				}
				for child := gtkWidgetGetFirstChild(widget); child != 0; child = gtkWidgetGetNextSibling(child) {
					find(child)
				}
			}
			find(v.video.child)
			if button != 0 {
				gSignalEmitByName(button, cstr("clicked"))
			}
		})
		if button == 0 {
			t.Fatal("GtkMediaControls has no play/pause button")
		}
	}
	configure := func(change func(*driver.VideoConfig)) {
		w.onLoop(t, func() { c := v.video.config; change(&c); w.configureVideo(v, &c) })
	}
	check := func(playing bool) {
		t.Helper()
		var got bool
		w.onLoop(t, func() { got = gtkMediaStreamGetPlaying(v.video.stream) != 0 })
		if got != playing {
			t.Fatalf("playing=%v, want %v", got, playing)
		}
	}
	quiet()
	control()
	event("pause")
	configure(func(c *driver.VideoConfig) { c.Volume = .3 })
	quiet()
	check(false)
	control()
	event("play")
	configure(func(c *driver.VideoConfig) { c.Paused = true })
	quiet()
	check(false)
	control()
	event("play")
	configure(func(c *driver.VideoConfig) { c.Rate = 1.25 })
	quiet()
	check(true)
	configure(func(c *driver.VideoConfig) { c.Paused = false })
	quiet()
	configure(func(c *driver.VideoConfig) { c.Paused = true })
	quiet()
	check(false)
}

func TestVideoSourceClearStopsProgressTimerAndRapidClose(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	path := filepath.Join(t.TempDir(), "swap.webm")
	if err := os.WriteFile(path, videoRateClip, 0600); err != nil {
		t.Fatal(err)
	}
	loads := make(chan struct{}, 4)
	failures := make(chan error, 4)
	w := startTestWindow(t, func(cx *core.Scope) core.Node {
		return core.Video{
			Source:           path,
			Muted:            true,
			ProgressInterval: 20 * time.Millisecond,
			Style:            core.Style{Width: core.Pt(240), Height: core.Pt(180)},
			OnLoad:           func(core.VideoInfo) { loads <- struct{}{} },
			OnError:          func(err error) { failures <- err },
		}
	}, Options{Width: 300, Height: 240})

	select {
	case <-loads:
	case err := <-failures:
		skipWithoutPlayer(t, err)
		t.Fatal(err)
	case <-time.After(30 * time.Second):
		t.Fatal("video did not load")
	}

	w.onLoop(t, func() {
		var v *view
		for _, candidate := range w.views {
			if candidate != nil && candidate.video != nil {
				v = candidate
				break
			}
		}
		if v == nil {
			t.Fatal("no native video view")
		}
		if v.video.timer == 0 || v.video.timerData == 0 {
			t.Fatal("progress timer was not started for playing video")
		}
		oldTimerData := v.video.timerData

		// Rapidly swap, clear, reopen, and close the stream.
		for range 3 {
			c := v.video.config
			c.Source = ""
			w.configureVideo(v, &c)
			if v.video.timer != 0 || v.video.timerData != 0 {
				t.Fatalf("clearing source leaked progress timer: timer=%d data=%d", v.video.timer, v.video.timerData)
			}
			if _, ok := videoTimers.Load(oldTimerData); ok {
				t.Fatal("cleared source left stale entry in videoTimers")
			}
			c.Source = path
			w.configureVideo(v, &c)
			oldTimerData = v.video.timerData
		}
		w.closeVideo(v)
		if _, ok := videoTimers.Load(oldTimerData); ok {
			t.Fatal("closeVideo left stale entry in videoTimers")
		}
	})
}

// skipWithoutPlayer skips a test whose video failed because GStreamer has no playbin3 to play it with.
func skipWithoutPlayer(t *testing.T, err error) {
	t.Helper()
	if me, ok := err.(*core.MediaError); ok && me.Reason == core.MediaErrorNoPlayer {
		t.Skip(err)
	}
}
