package miniprogram

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// A mini game's runtime reports the audio its host has; a mini program's reports none, so its backend, which routes no audio, says it plays none.
func TestEnvironmentAudioFollowsTheHost(t *testing.T) {
	for _, tc := range []struct {
		name                    string
		audio, webAudio         bool
		wantAudio, wantSchedule bool
	}{
		{"mini program", false, false, false, false},
		{"players only", true, false, true, false},
		{"mini game", true, true, true, true},
	} {
		env := buildEnvironment(driver.Environment{}, deviceInfo{OS: "ios", Audio: tc.audio, WebAudio: tc.webAudio})
		if env.Audio != tc.wantAudio || env.AudioSchedule != tc.wantSchedule || env.AudioPlaybackControls != tc.wantSchedule {
			t.Errorf("%s: Audio %v, AudioSchedule %v, AudioPlaybackControls %v", tc.name, env.Audio, env.AudioSchedule, env.AudioPlaybackControls)
		}
	}
}
