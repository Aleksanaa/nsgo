//go:build js && wasm && nsgominigame

package miniprogram

import (
	"cmp"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall/js"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// Audio in a mini game is routed here, ahead of the mini program's services (game.service): driver.ItemAudio's sounds play through the host's WebAudioContext (wx.createWebAudioContext, tt.createWebAudioContext), decoded once into AudioBuffers and played from buffer sources through a gain; its players stream through InnerAudioContext (minigame_audio_player.go); and audio.Output's PCM is scheduled as AudioBuffers on a WebAudioContext of its own (minigame_audio_output.go).
//
// Go calls the host's APIs through the bridge (nsgoMP.api) rather than through a Web Audio AudioContext polyfilled on the global object Go runs in: the web backend's audio is DOM-bound and cannot be linked here anyway, and the host's objects already have the Web Audio node API this code uses, so a polyfill would only wrap decodeAudioData in a Promise. A mini game is under no autoplay policy, so audio starts activated, with no gesture gate. When the game goes to the background the sounds' context is suspended, playing players pause and outputs stop pumping; all of them carry on when it shows again, without reporting a pause, as the game's frames stop meanwhile too.
//
// Every host callback (decoding, InnerAudioContext events, the progress and pump timers) takes the surface's lock, which Mount, and so every ItemAudio, holds. Decoding, requests and timers answer asynchronously, and a voice's onended is cleared before it is stopped; an InnerAudioContext's events can come from within the call that caused them, so they reach the player through hostCallback, which never waits for the lock inside a call made with it held.

// gameAudio owns one engine's decoded sounds, their playbacks, its players and its outputs.
type gameAudio struct {
	// api is the platform's APIs, with WeChat's names (nsgoMP.api).
	api js.Value
	// mu is the surface's lock.
	mu       *sync.Mutex
	dispatch func(driver.Event)
	// readAsset reads an asset: path from the package's resource roots; assets knows the package path an asset: path's file is at and loads the subpackage it is in.
	readAsset func(context.Context, string) ([]byte, error)
	assets    gameAssetFinder
	// output is the WebAudioContext sounds decode and play on, made on the first load; master is its output gain node for mono downmix.
	output  js.Value
	master  js.Value
	mono    bool
	sounds  map[uint32]*gameSound
	voices  []*gameVoice
	players map[uint32]*gamePlayer
	// clockGo and clockAt anchor the output's currentTime to the Go clock, as the web's do.
	clockGo time.Time
	clockAt float64
	// hidden says the game is in the background.
	hidden bool
	// files numbers the files players' bytes are written to.
	files int

	// outputsMu guards outputs and outputsHidden, which audio.Output's methods reach from the app's goroutine without the surface's lock.
	outputsMu     sync.Mutex
	outputs       []*gameOutput
	outputsHidden bool

	// callbacksMu guards callbacks and draining, the host callbacks waiting for the surface's lock; it is never held while waiting for that lock or across a call to the host.
	callbacksMu sync.Mutex
	callbacks   []func()
	draining    bool
}

// hostCallback runs fn with the lock held, for a host callback that may come synchronously from within a call Go made with the lock held: WeChat's developer tools call an InnerAudioContext's onPlay from within play. Waiting for the lock there would deadlock. So fn runs at once only when the lock is free and no earlier callback waits; otherwise it joins a queue that a goroutine carries out under the lock once the call has returned, in the order the callbacks came, as an asynchronous host's would.
func (a *gameAudio) hostCallback(fn func()) {
	a.callbacksMu.Lock()
	if !a.draining && a.mu.TryLock() {
		a.callbacksMu.Unlock()
		defer a.mu.Unlock()
		fn()
		return
	}
	a.callbacks = append(a.callbacks, fn)
	start := !a.draining
	a.draining = true
	a.callbacksMu.Unlock()
	if start {
		go a.drainCallbacks()
	}
}

// drainCallbacks carries out the queued host callbacks with the lock held, including those they queue themselves.
func (a *gameAudio) drainCallbacks() {
	a.mu.Lock()
	defer a.mu.Unlock()
	for {
		a.callbacksMu.Lock()
		queued := a.callbacks
		a.callbacks = nil
		if len(queued) == 0 {
			a.draining = false
			a.callbacksMu.Unlock()
			return
		}
		a.callbacksMu.Unlock()
		for _, fn := range queued {
			fn()
		}
	}
}

type gameSound struct {
	buffer js.Value
	cancel context.CancelFunc
}

type gameVoice struct {
	sound, playback              uint32
	buffer, source, gain, panner js.Value
	ended                        js.Func
	volume, rate, pan            float32
	loop                         bool
	startedAt, offset            float64
	pendingDelay                 float64
	paused                       bool
	restricted                   bool
}

// gameAssetFinder is what players need of gameAssets: a resource's package path, and its subpackage loaded before the player's src names it.
type gameAssetFinder interface {
	path(p string) string
	need(p string, done func(error)) bool
}

func newGameAudio(api js.Value, mu *sync.Mutex, dispatch func(driver.Event), readAsset func(context.Context, string) ([]byte, error), assets gameAssetFinder) *gameAudio {
	return &gameAudio{api: api, mu: mu, dispatch: dispatch, readAsset: readAsset, assets: assets,
		sounds: map[uint32]*gameSound{}, players: map[uint32]*gamePlayer{}}
}

// audio carries out it when it is audio, reporting whether it did.
func (gm *game) audio(it *driver.MountItem) bool {
	if it.Kind != driver.ItemAudio || it.Audio() == nil {
		return false
	}
	gm.speaker.handle(it.Count, it.Audio())
	return true
}

// service carries out an item no view shows: audio, the keyboard and image info first, then what a mini program does.
func (gm *game) service(it *driver.MountItem) {
	if gm.audio(it) || gm.keyboardService(it) {
		return
	}
	if it.Kind == driver.ItemImageInfo {
		gm.imageInfo(it)
		return
	}
	gm.surface.service(it)
}

func (a *gameAudio) report(id uint32, e driver.AudioEvent) {
	a.dispatch(driver.Event{Kind: driver.EventAudio, Count: id, Data: &e})
}

func (a *gameAudio) fail(id uint32, code, message string) {
	a.report(id, driver.AudioEvent{Phase: driver.AudioFailure, Error: code, Message: message})
}

// handle carries out r for sound or player id, with the lock held.
func (a *gameAudio) handle(id uint32, r *driver.AudioRequest) {
	switch r.Command {
	case driver.AudioSetMono:
		a.setMono(r.Mono)
	case driver.AudioObserve:
		return
	case driver.AudioLoad:
		a.load(id, r.Source, r.MaxBytes, r.MaxDecodedBytes, r.MaxDuration)
	case driver.AudioPlay:
		a.play(id, r)
	case driver.AudioPlaybackSet, driver.AudioPlaybackStop, driver.AudioPlaybackPause, driver.AudioPlaybackResume:
		a.controlPlayback(id, r)
	case driver.AudioReadLatency:
		a.report(id, driver.AudioEvent{Phase: driver.AudioLatency, Latency: a.outputLatency()})
	case driver.AudioStop:
		a.stop(id)
	case driver.AudioUnload:
		a.unload(id)
	case driver.AudioOpen:
		a.closePlayer(id)
		p := &gamePlayer{audio: a, id: id, source: r.Source, volume: r.Volume, rate: r.Rate, loop: r.Loop,
			loopStart: r.LoopStart, interval: r.ProgressInterval, position: r.Position, session: r.Session}
		a.players[id] = p
		p.awaitAsset()
	case driver.AudioClose:
		a.closePlayer(id)
	default:
		if p := a.players[id]; p != nil {
			p.apply(r)
		}
	}
}

// context makes the sounds' WebAudioContext, reporting false when the host has none.
func (a *gameAudio) context() bool {
	if a.output.Truthy() {
		return true
	}
	if a.api.Get("createWebAudioContext").Type() != js.TypeFunction {
		return false
	}
	if err := jsCatch(func() { a.output = a.api.Call("createWebAudioContext") }); err != nil || !a.output.Truthy() {
		a.output = js.Undefined()
		return false
	}
	if a.hidden {
		callQuietly(a.output, "suspend")
	}
	return true
}

func (a *gameAudio) load(id uint32, source driver.ImageSource, maxBytes, decodedBytes int64, duration time.Duration) {
	a.unload(id)
	if !a.context() {
		a.fail(id, driver.AudioUnavailable, "the host has no WebAudioContext")
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	sound := &gameSound{cancel: cancel}
	a.sounds[id] = sound
	limit := cmp.Or(maxBytes, driver.MaxSoundBytes)
	decodedLimit := cmp.Or(decodedBytes, driver.MaxDecodedBytes)
	go func() {
		data, code, message := a.soundBytes(ctx, source, limit)
		a.mu.Lock()
		current := a.sounds[id] == sound
		if current && code != "" {
			delete(a.sounds, id)
			a.fail(id, code, message)
		}
		output := a.output
		a.mu.Unlock()
		if !current || code != "" {
			cancel()
			return
		}
		decodeAudio(output, data, func(buffer js.Value, err error) {
			a.mu.Lock()
			defer a.mu.Unlock()
			defer cancel()
			if a.sounds[id] != sound {
				return
			}
			if err != nil {
				delete(a.sounds, id)
				a.fail(id, driver.AudioDecode, err.Error())
				return
			}
			length := audioTime(buffer.Get("duration"))
			// The host keeps 32-bit float samples per channel.
			size := int64(buffer.Get("length").Int()) * int64(buffer.Get("numberOfChannels").Int()) * 4
			if size > decodedLimit {
				delete(a.sounds, id)
				a.fail(id, driver.AudioQuotaExceeded, "the sound exceeds its decoded size limit")
				return
			}
			cut := length > duration
			if !cut {
				sound.buffer = buffer
			}
			a.report(id, driver.AudioEvent{Phase: driver.AudioLoaded, Duration: length, Cut: cut, Bytes: size})
		})
	}()
}

// decodeAudio decodes data on output, answering done once. WeChat's and Douyin's decodeAudioData take callbacks; one that returns a Promise is answered from whichever comes first. A host following Web Audio calls the callbacks and settles the Promise too, the callbacks first, so the callbacks' Funcs are released only once the Promise settles, and a later call reaches no released Func.
func decodeAudio(output js.Value, data []byte, done func(js.Value, error)) {
	var success, failure js.Func
	answered, promised := false, false
	release := func() {
		success.Release()
		failure.Release()
	}
	answer := func(buffer js.Value, err error) {
		if !answered {
			answered = true
			done(buffer, err)
		}
		if !promised {
			release()
		}
	}
	decoded := func(args []js.Value) {
		if b := first(args); b.Truthy() {
			answer(b, nil)
		} else {
			answer(js.Undefined(), errors.New("the host decoded no audio"))
		}
	}
	refused := func(args []js.Value) {
		answer(js.Undefined(), hostError(first(args), "the host could not decode the sound"))
	}
	success = js.FuncOf(func(_ js.Value, args []js.Value) any {
		decoded(args)
		return nil
	})
	failure = js.FuncOf(func(_ js.Value, args []js.Value) any {
		refused(args)
		return nil
	})
	var promise js.Value
	if err := jsCatch(func() {
		promise = output.Call("decodeAudioData", audioBytes(data).Get("buffer"), success, failure)
	}); err != nil {
		answer(js.Undefined(), err)
		return
	}
	if answered || promise.Type() != js.TypeObject || promise.Get("then").Type() != js.TypeFunction {
		return
	}
	promised = true
	var fulfilled, rejected js.Func
	settled := func() {
		release()
		fulfilled.Release()
		rejected.Release()
	}
	fulfilled = js.FuncOf(func(_ js.Value, args []js.Value) any {
		decoded(args)
		settled()
		return nil
	})
	rejected = js.FuncOf(func(_ js.Value, args []js.Value) any {
		refused(args)
		settled()
		return nil
	})
	promise.Call("then", fulfilled, rejected)
}

// soundBytes reads a sound's encoded bytes, at most limit of them: the request's Data, an asset: path from the resource roots, a data: URL, a file of the user's data, or an http(s) URL through the host's request.
func (a *gameAudio) soundBytes(ctx context.Context, source driver.ImageSource, limit int64) ([]byte, string, string) {
	tooLarge := fmt.Sprintf("the sound exceeds its limit of %d encoded bytes", limit)
	check := func(data []byte, err error, code string) ([]byte, string, string) {
		switch {
		case err != nil:
			return nil, code, err.Error()
		case int64(len(data)) > limit:
			return nil, driver.AudioQuotaExceeded, tooLarge
		}
		return data, "", ""
	}
	if len(source.Data) > 0 {
		return check(source.Data, nil, "")
	}
	uri := source.URI
	switch {
	case strings.HasPrefix(uri, "asset:"):
		p, ok := assetAudioPath(uri)
		if !ok {
			return nil, driver.AudioNotSupported, "the sound's asset path is not valid"
		}
		data, err := a.readAsset(ctx, p)
		return check(data, err, driver.AudioNetwork)
	case strings.HasPrefix(uri, "data:"):
		data, err := decodeAudioDataURL(uri)
		return check(data, err, driver.AudioDecode)
	case driver.HasSchemePrefix(uri, "http"), driver.HasSchemePrefix(uri, "https"):
		return a.request(ctx, uri, limit, tooLarge)
	}
	if file := a.userFile(uri); file != "" {
		data, err := newAssetReader(a.api).readFile(ctx, file)
		return check(data, err, driver.AudioNetwork)
	}
	return nil, driver.AudioNotSupported, "the host cannot read this audio source"
}

// assetAudioPath is the resource path of an asset: URI, false when it is not a valid one.
func assetAudioPath(uri string) (string, bool) {
	p := strings.TrimPrefix(strings.TrimPrefix(uri, "asset:"), "/")
	decoded, err := url.PathUnescape(p)
	if err != nil || decoded == "." || !fs.ValidPath(decoded) || strings.ContainsAny(decoded, ":\\\x00\r\n\t?#") {
		return "", false
	}
	return decoded, true
}

// userFile is the host path of a file URI or path: the host's own (wxfile://, ttfile://, the user data path), or a file: URL's path; "" for anything else.
func (a *gameAudio) userFile(uri string) string {
	if uri == "" {
		return ""
	}
	if p, ok := strings.CutPrefix(uri, "file://"); ok {
		return p
	}
	if strings.HasPrefix(uri, "wxfile://") || strings.HasPrefix(uri, "ttfile://") || strings.HasPrefix(uri, "/") {
		return uri
	}
	if root := a.userDataPath(); root != "" && strings.HasPrefix(uri, root) {
		return uri
	}
	return ""
}

func (a *gameAudio) userDataPath() string {
	if env := a.api.Get("env"); env.Type() == js.TypeObject {
		if p := env.Get("USER_DATA_PATH"); p.Type() == js.TypeString {
			return p.String()
		}
	}
	return ""
}

// decodeAudioDataURL reads a data: URL's bytes, base64 or percent-encoded.
func decodeAudioDataURL(uri string) ([]byte, error) {
	meta, payload, ok := strings.Cut(strings.TrimPrefix(uri, "data:"), ",")
	if !ok {
		return nil, errors.New("malformed data URL")
	}
	if strings.HasSuffix(meta, ";base64") {
		return base64.StdEncoding.DecodeString(payload)
	}
	s, err := url.PathUnescape(payload)
	return []byte(s), err
}

// request reads an http(s) URL with the host's request as an ArrayBuffer. A domain not on the game's allow-list fails here with the host's errMsg.
func (a *gameAudio) request(ctx context.Context, uri string, limit int64, tooLarge string) ([]byte, string, string) {
	if a.api.Get("request").Type() != js.TypeFunction {
		return nil, driver.AudioNotSupported, "the host cannot request URLs"
	}
	type result struct {
		res js.Value
		ok  bool
	}
	answer := make(chan result, 1)
	var success, failure js.Func
	finish := func(res js.Value, ok bool) {
		success.Release()
		failure.Release()
		answer <- result{res, ok}
	}
	success = js.FuncOf(func(_ js.Value, args []js.Value) any { finish(first(args), true); return nil })
	failure = js.FuncOf(func(_ js.Value, args []js.Value) any { finish(first(args), false); return nil })
	task := a.api.Call("request", map[string]any{"url": uri, "method": "GET", "responseType": "arraybuffer", "dataType": "arraybuffer",
		"success": success, "fail": failure})
	select {
	case r := <-answer:
		if !r.ok {
			return nil, driver.AudioNetwork, hostError(r.res, "the request failed").Error()
		}
		if status := r.res.Get("statusCode"); status.Type() == js.TypeNumber && (status.Int() < 200 || status.Int() > 299) {
			return nil, driver.AudioNetwork, "HTTP " + strconv.Itoa(status.Int())
		}
		data, err := bytesOf(r.res.Get("data"))
		if err != nil {
			return nil, driver.AudioNetwork, err.Error()
		}
		if int64(len(data)) > limit {
			return nil, driver.AudioQuotaExceeded, tooLarge
		}
		return data, "", ""
	case <-ctx.Done():
		// The host still answers later; finish releases the callbacks then.
		if task.Type() == js.TypeObject && task.Get("abort").Type() == js.TypeFunction {
			task.Call("abort")
		}
		return nil, driver.AudioNetwork, ctx.Err().Error()
	}
}

// audioBytes copies data into a new Uint8Array.
// nsgo:allow-duplicate the web and mini game backends share no js/wasm helper package; the body is the three-line Uint8Array copy.
func audioBytes(data []byte) js.Value {
	bytes := js.Global().Get("Uint8Array").New(len(data))
	js.CopyBytesToJS(bytes, data)
	return bytes
}

func (a *gameAudio) destination() js.Value {
	if !a.master.Truthy() {
		a.master = a.output.Call("createGain")
		a.configureMaster()
		a.master.Call("connect", a.output.Get("destination"))
	}
	return a.master
}

func (a *gameAudio) configureMaster() {
	if !a.master.Truthy() {
		return
	}
	mode, channels := "max", 2
	if a.mono {
		mode, channels = "explicit", 1
	}
	a.master.Set("channelCount", channels)
	a.master.Set("channelCountMode", mode)
	a.master.Set("channelInterpretation", "speakers")
}

func (a *gameAudio) setMono(on bool) {
	if a.mono == on {
		return
	}
	a.mono = on
	a.configureMaster()
	for _, voice := range a.voices {
		if voice.panner.Truthy() {
			pan := voice.pan
			if on {
				pan = 0
			}
			voice.panner.Get("pan").Set("value", pan)
		}
	}
}

// play starts a playback of sound id, as the web's does: at the request's playback limit the oldest playing voice stops (or oldest paused voice if all eligible voices are paused), and a restricted playback past driver.MaxSoundVoices restricted voices stops the oldest eligible restricted one.
func (a *gameAudio) play(id uint32, r *driver.AudioRequest) {
	sound := a.sounds[id]
	if sound == nil || !sound.buffer.Truthy() || !a.output.Truthy() {
		a.playbackEnded(id, r.Playback)
		return
	}
	if r.Restricted {
		oldestPlaying, oldestPaused, n := -1, -1, 0
		for i, v := range a.voices {
			if v.restricted {
				if v.paused {
					if oldestPaused < 0 {
						oldestPaused = i
					}
				} else if oldestPlaying < 0 {
					oldestPlaying = i
				}
				n++
			}
		}
		if n >= driver.MaxSoundVoices {
			evict := oldestPlaying
			if evict < 0 {
				evict = oldestPaused
			}
			a.endVoice(a.voices[evict], true)
		}
	}
	for len(a.voices) >= max(1, cmp.Or(r.MaxPlaybacks, driver.MaxSoundVoices)) {
		evict := max(slices.IndexFunc(a.voices, func(v *gameVoice) bool { return !v.paused }), 0)
		a.endVoice(a.voices[evict], true)
	}
	source, gain := a.output.Call("createBufferSource"), a.output.Call("createGain")
	source.Set("buffer", sound.buffer)
	source.Set("loop", r.Loop)
	source.Get("playbackRate").Set("value", r.Rate)
	gain.Get("gain").Set("value", r.Volume)
	source.Call("connect", gain)
	voice := &gameVoice{
		sound: id, playback: r.Playback, buffer: sound.buffer, source: source, gain: gain,
		volume: r.Volume, rate: r.Rate, pan: r.Pan, loop: r.Loop, restricted: r.Restricted,
	}
	dest := a.destination()
	// A host without StereoPannerNode plays every voice centered.
	if a.output.Get("createStereoPanner").Type() == js.TypeFunction {
		voice.panner = a.output.Call("createStereoPanner")
		pan := r.Pan
		if a.mono {
			pan = 0
		}
		voice.panner.Get("pan").Set("value", pan)
		gain.Call("connect", voice.panner)
		voice.panner.Call("connect", dest)
	} else {
		gain.Call("connect", dest)
	}
	voice.ended = js.FuncOf(func(js.Value, []js.Value) any {
		a.mu.Lock()
		defer a.mu.Unlock()
		a.endVoice(voice, false)
		return nil
	})
	source.Set("onended", voice.ended)
	a.voices = append(a.voices, voice)
	now := a.output.Get("currentTime").Float()
	if !r.StartAt.IsZero() && time.Until(r.StartAt) > 0 {
		when := a.contextTime(r.StartAt)
		voice.startedAt = when
		source.Call("start", when)
	} else {
		voice.startedAt = now
		source.Call("start")
	}
}

// contextTime is the output's time for t on the Go clock, re-anchored when currentTime strays from the anchor by more than a render callback.
func (a *gameAudio) contextTime(t time.Time) float64 {
	now, current := time.Now(), a.output.Get("currentTime").Float()
	if a.clockGo.IsZero() || math.Abs(a.clockAt+now.Sub(a.clockGo).Seconds()-current) > 0.05 {
		a.clockGo, a.clockAt = now, current
	}
	return a.clockAt + t.Sub(a.clockGo).Seconds()
}

// outputLatency is the running output's base and output latency, zero where the host reports none.
func (a *gameAudio) outputLatency() time.Duration {
	if !a.output.Truthy() || a.output.Get("state").String() != "running" {
		return 0
	}
	out := a.output.Get("outputLatency")
	if out.Type() != js.TypeNumber || !(out.Float() > 0) {
		return 0
	}
	seconds := out.Float()
	if base := a.output.Get("baseLatency"); base.Type() == js.TypeNumber && base.Float() > 0 {
		seconds += base.Float()
	}
	return audioTime(js.ValueOf(seconds))
}

func (v *gameVoice) offsetAt(now float64) float64 {
	if v.paused || now <= v.startedAt {
		return v.offset
	}
	pos := v.offset + (now-v.startedAt)*float64(v.rate)
	dur := v.buffer.Get("duration").Float()
	if dur <= 0 {
		return pos
	}
	if v.loop {
		return math.Mod(pos, dur)
	}
	return min(pos, dur)
}

func (a *gameAudio) pauseVoice(voice *gameVoice) {
	if voice.paused || !a.output.Truthy() {
		return
	}
	now := a.output.Get("currentTime").Float()
	if now < voice.startedAt {
		voice.pendingDelay = voice.startedAt - now
	} else {
		voice.pendingDelay = 0
		voice.offset = voice.offsetAt(now)
	}
	if dur := voice.buffer.Get("duration").Float(); !voice.loop && dur > 0 && voice.offset >= dur {
		a.endVoice(voice, true)
		return
	}
	if voice.source.Truthy() {
		voice.source.Set("onended", js.Null())
		if voice.ended.Truthy() {
			voice.ended.Release()
			voice.ended = js.Func{}
		}
		_ = jsCatch(func() { voice.source.Call("stop") })
		voice.source.Call("disconnect")
		voice.source = js.Undefined()
	}
	voice.paused = true
}

func (a *gameAudio) resumeVoice(voice *gameVoice) {
	if !voice.paused || !a.output.Truthy() {
		return
	}
	source := a.output.Call("createBufferSource")
	source.Set("buffer", voice.buffer)
	source.Set("loop", voice.loop)
	source.Get("playbackRate").Set("value", voice.rate)
	source.Call("connect", voice.gain)
	voice.source = source
	voice.paused = false
	voice.ended = js.FuncOf(func(js.Value, []js.Value) any {
		a.mu.Lock()
		defer a.mu.Unlock()
		a.endVoice(voice, false)
		return nil
	})
	source.Set("onended", voice.ended)
	now := a.output.Get("currentTime").Float()
	when := now + voice.pendingDelay
	voice.startedAt = when
	voice.pendingDelay = 0
	if when > now {
		source.Call("start", when, voice.offset)
	} else {
		source.Call("start", 0, voice.offset)
	}
}

func (a *gameAudio) controlPlayback(id uint32, r *driver.AudioRequest) {
	if r.Playback == 0 {
		return
	}
	for _, voice := range a.voices {
		if voice.sound == id && voice.playback == r.Playback {
			switch r.Command {
			case driver.AudioPlaybackStop:
				a.endVoice(voice, true)
			case driver.AudioPlaybackPause:
				a.pauseVoice(voice)
			case driver.AudioPlaybackResume:
				a.resumeVoice(voice)
			default:
				if !voice.paused && a.output.Truthy() {
					if now := a.output.Get("currentTime").Float(); now > voice.startedAt {
						voice.offset = voice.offsetAt(now)
						voice.startedAt = now
					}
				}
				voice.volume, voice.rate, voice.pan = r.Volume, r.Rate, r.Pan
				voice.gain.Get("gain").Set("value", r.Volume)
				if voice.source.Truthy() {
					voice.source.Get("playbackRate").Set("value", r.Rate)
				}
				if voice.panner.Truthy() {
					pan := r.Pan
					if a.mono {
						pan = 0
					}
					voice.panner.Get("pan").Set("value", pan)
				}
			}
			return
		}
	}
}

func (a *gameAudio) playbackEnded(sound, playback uint32) {
	if playback != 0 {
		a.report(sound, driver.AudioEvent{Phase: driver.AudioPlaybackEnded, Playback: playback})
	}
}

func (a *gameAudio) endVoice(voice *gameVoice, stop bool) {
	i := slices.Index(a.voices, voice)
	if i < 0 {
		return
	}
	a.voices = slices.Delete(a.voices, i, i+1)
	if voice.source.Truthy() {
		voice.source.Set("onended", js.Null())
		if stop {
			_ = jsCatch(func() { voice.source.Call("stop") })
		}
		voice.source.Call("disconnect")
		voice.source = js.Undefined()
	}
	if voice.ended.Truthy() {
		voice.ended.Release()
		voice.ended = js.Func{}
	}
	voice.gain.Call("disconnect")
	if voice.panner.Truthy() {
		voice.panner.Call("disconnect")
	}
	a.playbackEnded(voice.sound, voice.playback)
}

func (a *gameAudio) stop(id uint32) {
	for _, v := range slices.Backward(a.voices) {
		if v.sound == id {
			a.endVoice(v, true)
		}
	}
}

func (a *gameAudio) unload(id uint32) {
	a.stop(id)
	if sound := a.sounds[id]; sound != nil {
		sound.cancel()
		delete(a.sounds, id)
	}
}

func (a *gameAudio) closePlayer(id uint32) {
	if p := a.players[id]; p != nil {
		delete(a.players, id)
		p.close()
	}
}

// lifecycle follows the game to the background and back, with the lock held: the sounds' context suspends and resumes, playing players pause and play on, and outputs stop and start pumping.
func (a *gameAudio) lifecycle(shown bool) {
	if a.hidden == !shown {
		return
	}
	a.hidden = !shown
	if a.output.Truthy() {
		if shown {
			callQuietly(a.output, "resume")
		} else {
			callQuietly(a.output, "suspend")
		}
	}
	for _, p := range a.players {
		if shown {
			p.show()
		} else {
			p.hide()
		}
	}
	a.outputsMu.Lock()
	a.outputsHidden = !shown
	outputs := slices.Clone(a.outputs)
	a.outputsMu.Unlock()
	for _, o := range outputs {
		o.setHidden(!shown)
	}
}

// audioTime reads seconds as a duration, zero for what is not a finite, nonnegative number.
func audioTime(value js.Value) time.Duration {
	if value.Type() != js.TypeNumber {
		return 0
	}
	seconds := value.Float()
	if math.IsNaN(seconds) || seconds < 0 || seconds >= float64(math.MaxInt64)/float64(time.Second) {
		return 0
	}
	return time.Duration(seconds * float64(time.Second))
}

// jsCatch runs fn, returning what a JavaScript exception it raised says.
func jsCatch(fn func()) (err error) {
	defer func() {
		if r := recover(); r != nil {
			if e, ok := r.(error); ok {
				err = e
			} else {
				err = fmt.Errorf("nsgo: audio: %v", r)
			}
		}
	}()
	fn()
	return nil
}

// callQuietly calls v's method name if it has one, ignoring what it throws and a Promise it returns that rejects: suspend, resume and close, which hosts answer either way.
func callQuietly(v js.Value, name string) {
	if v.Get(name).Type() != js.TypeFunction {
		return
	}
	var result js.Value
	if jsCatch(func() { result = v.Call(name) }) != nil {
		return
	}
	if result.Type() == js.TypeObject && result.Get("catch").Type() == js.TypeFunction {
		result.Call("catch", ignoreRejection())
	}
}

var (
	ignoreRejectionOnce sync.Once
	ignoreRejectionVal  js.Func
)

func ignoreRejection() js.Func {
	ignoreRejectionOnce.Do(func() {
		ignoreRejectionVal = func() js.Func {
			return js.FuncOf(func(js.Value, []js.Value) any { return nil })
		}()
	})
	return ignoreRejectionVal
}
