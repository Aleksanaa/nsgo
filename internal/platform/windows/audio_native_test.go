//go:build windows

package windows

import (
	"cmp"
	_ "embed"
	"encoding/binary"
	"errors"
	"math"
	"runtime"
	"slices"
	"testing"
	"time"
	"unsafe"

	"github.com/nsgo-dev/nsgo/audio"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// Short locally generated sine tones, for the native AAC and MP3 decoders.
//
//go:embed testdata/audio.m4a
var testAAC []byte

//go:embed testdata/audio.mp3
var testMP3 []byte

const testAudioRate = 24000

func audioTestWAV(duration time.Duration) []byte {
	frames := int(duration * testAudioRate / time.Second)
	b := make([]byte, 44+2*frames)
	copy(b, "RIFF")
	binary.LittleEndian.PutUint32(b[4:], uint32(len(b)-8))
	copy(b[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(b[16:], 16) // PCM format size
	binary.LittleEndian.PutUint16(b[20:], 1)  // PCM
	binary.LittleEndian.PutUint16(b[22:], 1)  // mono
	binary.LittleEndian.PutUint32(b[24:], testAudioRate)
	binary.LittleEndian.PutUint32(b[28:], 2*testAudioRate)
	binary.LittleEndian.PutUint16(b[32:], 2)
	binary.LittleEndian.PutUint16(b[34:], 16)
	copy(b[36:], "data")
	binary.LittleEndian.PutUint32(b[40:], uint32(2*frames))
	for i := range frames {
		v := int16(2048 * math.Sin(float64(i)*2*math.Pi*440/testAudioRate))
		binary.LittleEndian.PutUint16(b[44+2*i:], uint16(v))
	}
	return b
}

func waitAudioTest[T any](t *testing.T, ch <-chan T, what string) T {
	t.Helper()
	select {
	case got := <-ch:
		return got
	case <-time.After(10 * time.Second):
		t.Fatalf("waiting for %s", what)
		var zero T
		return zero
	}
}

func TestWindowsAudioDecodesAndCapsSounds(t *testing.T) {
	if mfCreateSourceReader.Find() != nil {
		t.Skip("Media Foundation is unavailable")
	}
	for _, tc := range []struct {
		name string
		data []byte
		cap  time.Duration
		cut  bool
		bad  bool
		// decoded is the decoded size limit, driver.MaxDecodedBytes when 0, and large says the sound exceeds it.
		decoded int64
		large   bool
	}{
		{name: "tone.wav", data: audioTestWAV(250 * time.Millisecond), cap: time.Second},
		{name: "tone.m4a", data: testAAC, cap: time.Second},
		{name: "tone.mp3", data: testMP3, cap: time.Second},
		{name: "cut.wav", data: audioTestWAV(250 * time.Millisecond), cap: 100 * time.Millisecond, cut: true},
		{name: "invalid.bin", data: []byte("this is not audio"), cap: time.Second, bad: true},
		// A raised duration limit keeps a sound past the default 5 seconds.
		{name: "raised.wav", data: audioTestWAV(6 * time.Second), cap: 10 * time.Second},
		{name: "large.wav", data: audioTestWAV(250 * time.Millisecond), cap: time.Second, decoded: 1024, large: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			type decodeResult struct {
				pcm decodedSound
				ev  driver.AudioEvent
				err error
			}
			done := make(chan decodeResult, 1)
			select {
			case soundDecoder() <- func(startErr error) {
				if startErr != nil {
					done <- decodeResult{err: startErr}
					return
				}
				pcm, ev, err := decodeWindowsSound(tc.data, tc.name, tc.cap, cmp.Or(tc.decoded, driver.MaxDecodedBytes))
				done <- decodeResult{pcm, ev, err}
			}:
			case <-time.After(10 * time.Second):
				t.Fatal("the Media Foundation decoder did not take the job")
			}
			r := waitAudioTest(t, done, "the decoded sound")
			if tc.bad {
				if r.err == nil {
					t.Fatal("invalid audio decoded")
				}
				return
			}
			if tc.large {
				if r.err != nil || r.ev.Error != driver.AudioQuotaExceeded || len(r.pcm.data) != 0 {
					t.Fatalf("sound beyond the decoded size limit: %+v, %d bytes, %v", r.ev, len(r.pcm.data), r.err)
				}
				return
			}
			if r.err != nil || r.ev.Cut != tc.cut {
				t.Fatalf("decode = %+v, %v", r.ev, r.err)
			}
			if tc.cut {
				if len(r.pcm.data) != 0 || r.ev.Duration != tc.cap {
					t.Fatalf("cut sound kept %d bytes over %v", len(r.pcm.data), r.ev.Duration)
				}
				return
			}
			if tc.name == "raised.wav" {
				if r.ev.Duration < 6*time.Second-time.Millisecond || r.ev.Duration > 6*time.Second+time.Millisecond {
					t.Fatalf("sound within a raised duration limit decoded %v", r.ev.Duration)
				}
				return
			}
			if r.ev.Bytes != int64(len(r.pcm.data)) || r.ev.Duration < 200*time.Millisecond || r.ev.Duration > 400*time.Millisecond {
				t.Fatalf("incorrect decoded duration or size: %+v", r.ev)
			}
			loudest := float32(0)
			for at := 0; at < len(r.pcm.data); at += 4 {
				v := math.Float32frombits(binary.LittleEndian.Uint32(r.pcm.data[at:]))
				loudest = max(loudest, v)
			}
			if loudest < 0.01 || loudest > 1 {
				t.Fatalf("decoded samples do not contain a tone: peak %g", loudest)
			}
		})
	}
}

// TestWindowsSoundVoiceLimits follows the voices play keeps through voiceToRetire, without an output device: a raised limit keeps more voices, restricted playbacks stay within the default cap among themselves, a lowered limit retires the oldest, and an idle voice goes before a playing one.
func TestWindowsSoundVoiceLimits(t *testing.T) {
	var voices []soundVoice
	var retired []uint32
	playback := uint32(0)
	play := func(restricted bool, limit int) {
		for i := voiceToRetire(voices, restricted, limit); i >= 0; i = voiceToRetire(voices, restricted, limit) {
			retired = append(retired, voices[i].playback)
			voices = slices.Delete(voices, i, i+1)
		}
		playback++
		voices = append(voices, soundVoice{sound: 1, playback: playback, restricted: restricted})
	}
	for range driver.MaxSoundVoices + 1 {
		play(false, 0)
	}
	if len(voices) != driver.MaxSoundVoices || !slices.Equal(retired, []uint32{1}) {
		t.Fatalf("default limit kept %d voices and retired %v", len(voices), retired)
	}
	const raised = driver.MaxSoundVoices + 8
	for len(voices) < raised {
		play(false, raised)
	}
	if len(retired) != 1 {
		t.Fatalf("a raised limit retired %v", retired)
	}
	for range driver.MaxSoundVoices + 1 {
		play(true, raised*2)
	}
	restricted := 0
	for _, v := range voices {
		if v.restricted {
			restricted++
		}
	}
	if restricted != driver.MaxSoundVoices || len(voices) != raised+driver.MaxSoundVoices || retired[1] != raised+2 {
		t.Fatalf("restricted voices = %d of %d, retired %v; want %d of %d", restricted, len(voices), retired, driver.MaxSoundVoices, raised+driver.MaxSoundVoices)
	}
	play(false, 4)
	if len(voices) != 4 || voices[3].playback != playback {
		t.Fatalf("voices after lowering the limit = %d, want 4", len(voices))
	}
	// A reaped voice, idle in the pool, is reclaimed before the oldest playback.
	voices[2].sound, voices[2].playback = 0, 0
	oldest := voices[0].playback
	play(false, 4)
	if len(voices) != 4 || voices[0].playback != oldest {
		t.Fatalf("a full output retired its oldest playback over an idle voice: %+v", voices)
	}
}

func TestWindowsAudioOverlapsAndStopsVoices(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	a := &windowAudio{sounds: map[uint32]*winSound{}}
	const frames = testAudioRate * 3
	const n = frames * 4
	buf := coAlloc(n)
	if buf == nil {
		t.Fatal("cannot allocate audio fixture")
	}
	defer coTaskMemFree.Call(uintptr(buf))
	defer a.closeOutput()
	pcm := unsafe.Slice((*float32)(buf), frames)
	for i := range pcm {
		pcm[i] = float32(0.03 * math.Sin(float64(i)*2*math.Pi*440/testAudioRate))
	}
	sound := &winSound{format: soundFormat{channels: 1, rate: testAudioRate}, data: buf, size: n}
	a.sounds[1], a.sounds[2] = sound, sound
	var err error
	a.output, err = openSoundOutput()
	if err != nil {
		t.Skip(err)
	}
	started := time.Now()
	a.play(1, &driver.AudioRequest{Volume: 0.2, Rate: 1, Pan: -1})
	if a.output == nil || len(a.output.voices) != 1 {
		t.Fatal("XAudio2 did not start a voice")
	}
	v := a.output.voices[0]
	if a.output.channels >= 2 {
		// A mono voice has one level per output: full left keeps the front left's default and silences the front right.
		levels := make([]float32, a.output.channels)
		v.voice.call(xaVoiceGetMatrix, 0, 1, uintptr(a.output.channels), uintptr(unsafe.Pointer(&levels[0])))
		if v.matrix == nil || levels[0] != v.matrix[0] || levels[1] != 0 {
			t.Fatalf("panned full left, the output levels are %v over the default %v", levels, v.matrix)
		}
	} else {
		t.Logf("the default output has %d channel(s), which take no pan", a.output.channels)
	}
	const pointerBytes = unsafe.Sizeof(uintptr(0))
	for {
		var state [pointerBytes + 12]byte
		v.voice.call(xaVoiceState, uintptr(unsafe.Pointer(&state)), 0)
		if binary.LittleEndian.Uint64(state[pointerBytes+4:]) > 0 {
			t.Logf("first XAudio2 samples processed after %s (warm output)", time.Since(started))
			break
		}
		if time.Since(started) > 2*time.Second {
			t.Fatal("XAudio2 did not process playback samples")
		}
		time.Sleep(time.Millisecond)
	}
	for range driver.MaxSoundVoices {
		a.play(2, &driver.AudioRequest{Volume: 0.05, Rate: 1.4, Pan: 0.5})
	}
	if a.output == nil || len(a.output.voices) != driver.MaxSoundVoices {
		t.Fatal("overlapping playbacks did not stay at the voice cap")
	}
	a.stop(1)
	if len(a.output.voices) != driver.MaxSoundVoices {
		t.Fatal("the oldest voice survived the cap or stopping one sound interrupted another")
	}
	// A raised engine limit keeps more native voices.
	for range 8 {
		a.play(2, &driver.AudioRequest{Volume: 0.05, Rate: 1.4, MaxPlaybacks: driver.MaxSoundVoices + 8})
	}
	if len(a.output.voices) != driver.MaxSoundVoices+8 {
		t.Fatalf("voices at a raised limit = %d, want %d", len(a.output.voices), driver.MaxSoundVoices+8)
	}
	a.stop(2)
	if len(a.output.voices) != 0 {
		t.Fatal("stopping left source voices alive")
	}
}

func TestWindowsAudioPlayerState(t *testing.T) {
	// No output is opened by the app until an operation needs it. Probe
	// the runner here so an endpoint-less machine can still test decoding.
	runtime.LockOSThread()
	output, err := openSoundOutput()
	probe := &windowAudio{output: output}
	probe.closeOutput()
	runtime.UnlockOSThread()
	if err != nil {
		t.Skip(err)
	}
	type handle struct {
		cx *core.Scope
		p  *audio.Player
	}
	ready := make(chan handle, 1)
	loaded := make(chan time.Duration, 2)
	ended := make(chan struct{}, 4)
	play := make(chan error, 2)
	failure := make(chan error, 2)
	progress := make(chan time.Duration, 128)
	hwnd := startWith(t, func(cx *core.Scope) core.Node {
		if !cx.Env().CanPlayAudio() {
			ready <- handle{cx: cx}
			return core.View{}
		}
		p := audio.NewPlayer(cx, audio.Source{Data: audioTestWAV(2 * time.Second)}, audio.PlayerOptions{
			OnLoad: func(d time.Duration) { loaded <- d },
			OnEnd:  func() { ended <- struct{}{} },
			OnProgress: func(at, _ time.Duration) {
				select {
				case progress <- at:
				default:
				}
			},
			OnError:          func(err error) { failure <- err },
			ProgressInterval: 25 * time.Millisecond,
		})
		p.SetVolume(0.35)
		p.SetMuted(true)
		ready <- handle{cx, p}
		return core.View{}
	}, Options{Title: "windowsaudio|test"})
	h := waitAudioTest(t, ready, "the audio test window")
	if h.p == nil {
		t.Fatal("Windows did not advertise audio")
	}
	h.cx.Post(func() { h.p.Preload() })
	select {
	case d := <-loaded:
		if d < 1990*time.Millisecond || d > 2010*time.Millisecond {
			t.Fatalf("loaded duration = %v", d)
		}
	case err := <-failure:
		t.Fatal(err)
	case <-time.After(10 * time.Second):
		t.Fatal("audio player did not preload")
	}
	checkVolume := func(want float64) {
		t.Helper()
		onMain(t, hwnd, func(w *window) {
			if len(w.audio.players) != 1 {
				t.Error("the audio player was not retained")
				return
			}
			for _, p := range w.audio.players {
				const meGetVolume = 36
				if got := p.media.getDouble(meGetVolume); math.Abs(got-want) > 0.001 {
					t.Errorf("native player volume = %g, want %g", got, want)
				}
			}
		})
	}
	checkVolume(0)
	h.cx.Post(func() {
		h.p.Seek(500 * time.Millisecond)
		h.p.SetVolume(0.1) // Changing volume while muted must remain silent.
		h.p.Play(func(err error) { play <- err })
	})
	if err := waitAudioTest(t, play, "audio playback"); err != nil {
		t.Fatal(err)
	}
	checkVolume(0)
	h.cx.Post(func() {
		h.p.SetMuted(false)
		h.p.Play(func(err error) { play <- err })
	})
	if err := waitAudioTest(t, play, "unmuting the playing player"); err != nil {
		t.Fatal(err)
	}
	checkVolume(0.1)
	if at := waitAudioTest(t, progress, "audio progress after a seek"); at < 450*time.Millisecond {
		t.Fatalf("playback started at %v after seeking to 500 ms", at)
	}
	h.cx.Post(func() { h.p.Pause() })
	for deadline := time.Now().Add(2 * time.Second); ; {
		state := make(chan audio.PlayerState, 1)
		h.cx.Post(func() { state <- h.p.State() })
		if waitAudioTest(t, state, "the player state") == audio.PlayerPaused {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("audio player did not pause")
		}
		time.Sleep(10 * time.Millisecond)
	}
	h.cx.Post(func() {
		h.p.SetLoop(true)
		h.p.SetRate(2)
		h.p.Play(func(err error) { play <- err })
	})
	if err := waitAudioTest(t, play, "audio resuming"); err != nil {
		t.Fatal(err)
	}
	deadline := time.After(5 * time.Second)
	for looped := false; !looped; {
		select {
		case <-ended:
			t.Fatal("a looping player reported its end")
		case at := <-progress:
			looped = at < 150*time.Millisecond
		case <-deadline:
			t.Fatal("audio player did not loop")
		}
	}
	h.cx.Post(func() { h.p.SetLoop(false) })
	waitAudioTest(t, ended, "audio playback reaching its end")
	h.cx.Post(func() {
		h.p.Close()
		bad := audio.NewPlayer(h.cx, audio.Source{Data: []byte("not audio")}, audio.PlayerOptions{})
		bad.Play(func(err error) { play <- err })
	})
	if err := waitAudioTest(t, play, "invalid audio failure"); !errors.Is(err, audio.Decode) {
		t.Fatalf("invalid audio failed with %v, want Decode", err)
	}
}

func TestWindowsAudioControlsOneNativeVoiceAndReportsEachEnd(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	output, err := openSoundOutput()
	if err != nil {
		t.Skip(err)
	}
	a := &windowAudio{output: output}
	defer a.closeOutput()
	const frames = testAudioRate * 3
	buffer := coAlloc(frames * 4)
	if buffer == nil {
		t.Fatal("cannot allocate audio fixture")
	}
	// Native source voices must be destroyed before their sample storage.
	defer func() { a.closeOutput(); coTaskMemFree.Call(uintptr(buffer)) }()
	clear(unsafe.Slice((*float32)(buffer), frames))
	sound := &winSound{format: soundFormat{channels: 1, rate: testAudioRate}, data: buffer, size: frames * 4}
	var ended []uint32
	output.ended = func(_ uint32, playback uint32) { ended = append(ended, playback) }
	play := func(id, playback uint32, clip *winSound) {
		t.Helper()
		if !output.play(id, clip, &driver.AudioRequest{Playback: playback, Rate: 1}) {
			t.Fatal("native voice did not start")
		}
	}
	find := func(playback uint32) *soundVoice {
		for i := range output.voices {
			if output.voices[i].playback == playback {
				return &output.voices[i]
			}
		}
		return nil
	}
	play(1, 1, sound)
	play(2, 2, sound)
	a.controlPlayback(1, &driver.AudioRequest{Command: driver.AudioPlaybackSet, Playback: 1, Volume: 0.25, Rate: 0.5})
	const getVolume, getRate = 13, 27
	voice := find(1)
	if a.output != output || voice == nil {
		t.Fatal("native live controls discarded the voice")
	}
	var volume, rate float32
	voice.voice.call(getVolume, uintptr(unsafe.Pointer(&volume)))
	if volume != 0.25 {
		t.Fatalf("live voice volume = %g", volume)
	}
	for deadline := time.Now().Add(time.Second); ; {
		voice.voice.call(getRate, uintptr(unsafe.Pointer(&rate)))
		if rate == 0.5 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("live voice rate = %g", rate)
		}
		time.Sleep(time.Millisecond)
	}
	a.controlPlayback(1, &driver.AudioRequest{Command: driver.AudioPlaybackStop, Playback: 1})
	if !slices.Equal(ended, []uint32{1}) || find(2) == nil {
		t.Fatal("stopping one voice ended its overlapping sibling")
	}
	for playback := uint32(3); playback <= driver.MaxSoundVoices+2; playback++ {
		play(2, playback, sound)
	}
	if len(output.voices) != driver.MaxSoundVoices || !slices.Equal(ended, []uint32{1, 2}) {
		t.Fatalf("voice eviction ended %v", ended)
	}
	a.stop(2)
	if len(output.voices) != 0 || len(ended) != driver.MaxSoundVoices+2 {
		t.Fatalf("stopping all voices ended %v", ended)
	}
	// Reusing a voice must report its old handle once, then retain only the new one.
	short := *sound
	short.size = testAudioRate / 20 * 4
	play(1, 100, &short)
	for deadline := time.Now().Add(time.Second); !slices.Contains(ended, uint32(100)); {
		output.reap()
		if time.Now().After(deadline) {
			t.Fatal("a completed native buffer did not end its handle")
		}
		time.Sleep(time.Millisecond)
	}
	play(1, 101, sound)
	a.controlPlayback(1, &driver.AudioRequest{Command: driver.AudioPlaybackStop, Playback: 100})
	output.reap()
	count := 0
	for _, playback := range ended {
		if playback == 100 {
			count++
		}
	}
	if find(101) == nil || count != 1 {
		t.Fatal("a stale handle stopped the reused voice or ended twice")
	}
}

func TestWindowsAudioPlaybackEndsWhileItsWindowIsHidden(t *testing.T) {
	runtime.LockOSThread()
	output, err := openSoundOutput()
	probe := &windowAudio{output: output}
	probe.closeOutput()
	runtime.UnlockOSThread()
	if err != nil {
		t.Logf("no default audio endpoint; verifying failed-start completion: %v", err)
	}
	type handle struct {
		cx    *core.Scope
		sound *audio.Sound
		err   error
	}
	ready := make(chan handle, 1)
	startWith(t, func(cx *core.Scope) core.Node {
		audio.LoadSound(cx, audio.Source{Data: audioTestWAV(300 * time.Millisecond)}, func(sound *audio.Sound, err error) {
			ready <- handle{cx, sound, err}
		})
		return core.View{}
	}, Options{Title: "windowsaudiohidden|test", Hidden: true})
	h := waitAudioTest(t, ready, "the hidden window's sound load")
	if h.err != nil {
		t.Fatal(h.err)
	}
	type start struct {
		playback *audio.Playback
		ended    bool
	}
	started := make(chan start, 1)
	h.cx.Post(func() {
		playback := h.sound.Play(audio.Voice{Muted: true})
		started <- start{playback, playback.Ended()}
	})
	playback := waitAudioTest(t, started, "the tracked sound")
	state := make(chan bool, 1)
	if playback.ended {
		t.Fatal("Windows returned an already ended handle")
	}
	for deadline := time.Now().Add(3 * time.Second); ; {
		h.cx.Post(func() { state <- playback.playback.Ended() })
		if waitAudioTest(t, state, "the playback end state") {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the hidden window did not receive its playback's native end")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestWindowsAudioOpensNoOutputUntilASoundPlays(t *testing.T) {
	before := audioOutputOpens.Load()
	type handle struct {
		cx *core.Scope
		p  *audio.Player
	}
	ready := make(chan handle, 1)
	latency := make(chan struct{}, 1)
	hwnd := startWith(t, func(cx *core.Scope) core.Node {
		if !cx.Env().CanPlayAudio() {
			ready <- handle{cx: cx}
			return core.View{}
		}
		// Everything an app can do with audio short of loading media or playing it.
		audio.Now(cx)
		audio.CanSchedule(cx)
		audio.OutputLatency(cx, func(time.Duration, bool) { latency <- struct{}{} })
		p := audio.NewPlayer(cx, audio.Source{Data: audioTestWAV(time.Second)}, audio.PlayerOptions{})
		p.SetVolume(0.5)
		p.SetRate(1.5)
		p.SetLoop(true)
		p.SetMuted(true)
		p.Seek(100 * time.Millisecond)
		p.Pause()
		ready <- handle{cx, p}
		return core.View{}
	}, Options{Title: "windowsaudiolazy|test", Hidden: true})
	h := waitAudioTest(t, ready, "the audio test window")
	if h.p == nil {
		t.Fatal("Windows did not advertise audio")
	}
	waitAudioTest(t, latency, "the output latency reading")
	closed := func(when string) {
		t.Helper()
		onMain(t, hwnd, func(w *window) {
			if w.audio == nil {
				return
			}
			if w.audio.output != nil {
				t.Errorf("%s: the window holds an XAudio2 output", when)
			}
			for _, p := range w.audio.players {
				if p.media != nil || p.cancel != nil {
					t.Errorf("%s: a player opened its source", when)
				}
			}
		})
		if n := audioOutputOpens.Load() - before; n != 0 {
			t.Fatalf("%s: the app reached for an audio output %d time(s)", when, n)
		}
	}
	closed("after starting and setting up a player")

	// core opens a native player only to preload or play it; one the window holds still waits for that.
	const nativePlayer = 1 << 30
	onMain(t, hwnd, func(w *window) {
		w.audioCommand(nativePlayer, &driver.AudioRequest{Command: driver.AudioOpen, Source: driver.ImageSource{Data: audioTestWAV(time.Second)}, Volume: 1, Rate: 1})
		w.audioCommand(nativePlayer, &driver.AudioRequest{Command: driver.AudioSet, Volume: 0.5, Rate: 1.5, Loop: true})
		w.audioCommand(nativePlayer, &driver.AudioRequest{Command: driver.AudioSeek, Position: 100 * time.Millisecond})
	})
	closed("after opening, setting and seeking a native player")
	onMain(t, hwnd, func(w *window) { w.audioCommand(nativePlayer, &driver.AudioRequest{Command: driver.AudioClose}) })

	// A loaded sound is decoded into memory; the output still waits for Play.
	loaded := make(chan *audio.Sound, 1)
	h.cx.Post(func() {
		h.p.Close()
		audio.LoadSound(h.cx, audio.Source{Data: audioTestWAV(100 * time.Millisecond)}, func(sound *audio.Sound, err error) {
			if err != nil {
				t.Error(err)
			}
			loaded <- sound
		})
	})
	sound := waitAudioTest(t, loaded, "the sound load")
	if sound == nil {
		t.FailNow()
	}
	closed("after loading a sound")

	// The first Play opens it, whether or not the machine has an endpoint.
	h.cx.Post(func() { sound.Play(audio.Voice{Muted: true}) })
	for deadline := time.Now().Add(5 * time.Second); audioOutputOpens.Load() == before; {
		if time.Now().After(deadline) {
			t.Fatal("playing a sound did not open the output")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestWindowsAudioMatrixMonoAndPausedEviction(t *testing.T) {
	// Stereo input [1,0; 0,1] with pan -1 stays left-only in stereo, and sums equally to [0.5,0.5; 0.5,0.5] in mono.
	baseStereo := []float32{1, 0, 0, 1}
	leftStereo := audioOutputMatrix(baseStereo, 2, -1, false)
	if leftStereo[0] != 1 || leftStereo[1] != 0 || leftStereo[2] != 0 || leftStereo[3] != 0 {
		t.Fatalf("stereo left-panned matrix = %v, want [1 0 0 0]", leftStereo)
	}
	monoStereo := audioOutputMatrix(baseStereo, 2, -1, true)
	for i, got := range monoStereo {
		if got != 0.5 {
			t.Fatalf("mono matrix[%d] = %v, want 0.5 (full %v)", i, got, monoStereo)
		}
	}

	// Mono input [1, 1] with pan -1 ignores pan in mono mode.
	baseMono := []float32{1, 1}
	monoFromMono := audioOutputMatrix(baseMono, 1, -1, true)
	if monoFromMono[0] != 1 || monoFromMono[1] != 1 {
		t.Fatalf("mono input matrix = %v, want [1 1]", monoFromMono)
	}

	// voiceToRetire evicts the oldest playing voice before a paused one.
	voices := []soundVoice{
		{sound: 1, playback: 1, paused: true},
		{sound: 1, playback: 2, paused: false},
	}
	if got := voiceToRetire(voices, false, 2); got != 1 {
		t.Fatalf("voiceToRetire = %d, want 1 (oldest playing)", got)
	}
	voices[1].paused = true
	if got := voiceToRetire(voices, false, 2); got != 0 {
		t.Fatalf("voiceToRetire all paused = %d, want 0 (oldest paused)", got)
	}
}
