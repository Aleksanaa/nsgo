//go:build js && wasm && nsgominigame

package miniprogram

import (
	"strconv"
	"strings"
	"syscall/js"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// gamePlayer streams a player's source through the host's InnerAudioContext (wx.createInnerAudioContext, tt.createInnerAudioContext). Its src is a package path for an asset: source (subpackages' resource roots included, through the bridge's assetPath), a file written under the user data path for Data and data: URLs, which src cannot take, and the URL or file path itself otherwise.
//
// The context's own loop repeats from the start; a loop that starts later seeks back to LoopStart at each end. The position is polled on a Go timer every ProgressInterval while the player plays.
type gamePlayer struct {
	audio  *gameAudio
	id     uint32
	source driver.ImageSource
	// ctx is the InnerAudioContext, undefined until the player loads and after it fails or closes.
	ctx js.Value
	// handlers are ctx's event callbacks, by the method that registered them.
	handlers map[string]js.Func
	// file is the file written for the source's bytes, removed with the context.
	file                                       string
	volume, rate                               float32
	loop                                       bool
	session                                    driver.AudioSession
	loopStart, interval                        time.Duration
	position, duration                         time.Duration
	seeks, laps                                uint32
	loaded, opened, wanted, playing, buffering bool
	ended, failed                              bool
	// pausing says a pause the player asked of ctx is under way, so its onPause is not the system's.
	pausing bool
	// tick stops the progress timer.
	tick chan struct{}
	// held are the requests made while the subpackage holding an asset: source loads (awaitAsset), carried out in order once it has; nil when nothing is loading.
	held []driver.AudioRequest
}

// openedWait is how long a player that can play but has no duration yet waits for one before it reports AudioOpened, as hosts can read the duration only a little after onCanplay.
var openedWait = 300 * time.Millisecond

func (p *gamePlayer) apply(r *driver.AudioRequest) {
	if p.held != nil {
		p.held = append(p.held, *r)
		return
	}
	switch r.Command {
	case driver.AudioPreload:
		p.preload()
	case driver.AudioResume:
		p.resume()
	case driver.AudioPause:
		p.pause()
	case driver.AudioSeek:
		p.seek(r.Position)
	case driver.AudioSet:
		p.readPosition()
		p.volume, p.rate, p.loop = r.Volume, r.Rate, r.Loop
		p.settings()
	}
}

// preload makes the player's InnerAudioContext and sets its src, which loads it, unless it has one; false when it failed.
func (p *gamePlayer) preload() bool {
	if p.ctx.Truthy() && !p.failed {
		return true
	}
	p.release()
	p.failed = false
	a := p.audio
	if a.api.Get("createInnerAudioContext").Type() != js.TypeFunction {
		p.fail(driver.AudioUnavailable, "the host has no InnerAudioContext")
		return false
	}
	src, message := p.src()
	if src == "" {
		p.fail(driver.AudioNotSupported, message)
		return false
	}
	var ctx js.Value
	if err := jsCatch(func() { ctx = a.api.Call("createInnerAudioContext") }); err != nil || !ctx.Truthy() {
		p.removeFile()
		p.fail(driver.AudioUnavailable, "the host did not make an InnerAudioContext")
		return false
	}
	p.ctx = ctx
	p.handlers = map[string]js.Func{}
	ctx.Set("autoplay", false)
	p.settings()
	p.on("onCanplay", func(js.Value) {
		p.loaded = true
		p.buffer(false)
		p.readDuration()
		if p.position > 0 || p.seeks != 0 {
			p.applyPosition(p.position)
		}
		if p.duration > 0 {
			p.open()
			return
		}
		time.AfterFunc(openedWait, func() {
			a.mu.Lock()
			defer a.mu.Unlock()
			if p.ctx.Equal(ctx) && !p.failed {
				p.readDuration()
				p.open()
			}
		})
	})
	p.on("onTimeUpdate", func(js.Value) {
		if p.readDuration() && p.opened {
			return
		}
		p.open()
	})
	p.on("onWaiting", func(js.Value) { p.buffer(p.wanted) })
	p.on("onPlay", func(js.Value) {
		p.buffer(false)
		if !p.wanted {
			return
		}
		if !p.playing {
			p.playing = true
			p.report(driver.AudioPlaying)
		}
		p.startTimer()
	})
	systemPause := func(js.Value) {
		if p.pausing {
			p.pausing = false
			return
		}
		// The host pauses a game's audio as it goes to the background; the player plays on when it shows again.
		if p.wanted && !a.hidden {
			p.paused()
		}
	}
	p.on("onPause", systemPause)
	p.on("onStop", systemPause)
	p.on("onEnded", func(js.Value) {
		if p.loop {
			p.loopAgain()
			return
		}
		p.stopTimer()
		p.wanted, p.playing, p.ended = false, false, true
		if p.duration > 0 {
			p.position = p.duration
		}
		p.report(driver.AudioEnded)
	})
	p.on("onError", func(res js.Value) {
		code := driver.AudioFailed
		if c := res.Get("errCode"); c.Type() == js.TypeNumber {
			switch c.Int() {
			case 10002: // network error
				code = driver.AudioNetwork
			case 10003: // file error
				code = driver.AudioNotSupported
			case 10004: // format error
				code = driver.AudioDecode
			}
		}
		p.fail(code, hostError(res, "the host could not play the audio").Error())
	})
	ctx.Set("src", src)
	return true
}

// on registers fn for ctx's event method name; fn runs with the lock held, through hostCallback, and not once the player released this context or failed.
func (p *gamePlayer) on(name string, fn func(js.Value)) {
	ctx := p.ctx
	if ctx.Get(name).Type() != js.TypeFunction {
		return
	}
	f := js.FuncOf(func(_ js.Value, args []js.Value) any {
		arg := first(args)
		p.audio.hostCallback(func() {
			if p.ctx.Equal(ctx) && !p.failed {
				fn(arg)
			}
		})
		return nil
	})
	p.handlers[name] = f
	ctx.Call(name, f)
}

// awaitAsset holds the player's requests while the subpackage its asset: source is in loads, then carries them out, or fails the player with the reason the subpackage did not load.
func (p *gamePlayer) awaitAsset() {
	a := p.audio
	if a.assets == nil || len(p.source.Data) > 0 || !strings.HasPrefix(p.source.URI, "asset:") {
		return
	}
	path, ok := assetAudioPath(p.source.URI)
	if !ok {
		return
	}
	p.held = []driver.AudioRequest{}
	ready := a.assets.need(path, func(err error) {
		a.mu.Lock()
		defer a.mu.Unlock()
		if a.players[p.id] != p {
			return
		}
		held := p.held
		p.held = nil
		if err != nil {
			p.fail(driver.AudioNetwork, err.Error())
			return
		}
		for i := range held {
			p.apply(&held[i])
		}
	})
	if ready {
		p.held = nil
	}
}

// src is what the context's src is for the player's source, or "" and why not.
func (p *gamePlayer) src() (string, string) {
	a := p.audio
	data := p.source.Data
	uri := p.source.URI
	if len(data) == 0 && strings.HasPrefix(uri, "data:") {
		decoded, err := decodeAudioDataURL(uri)
		if err != nil || len(decoded) == 0 {
			return "", "the audio's data URL is not valid"
		}
		data = decoded
	}
	if len(data) > 0 {
		return p.writeFile(data)
	}
	switch {
	case strings.HasPrefix(uri, "asset:"):
		path, ok := assetAudioPath(uri)
		if !ok {
			return "", "the audio's asset path is not valid"
		}
		if a.assets != nil {
			return a.assets.path(path), ""
		}
		return "resources/" + path, ""
	case driver.HasSchemePrefix(uri, "http"), driver.HasSchemePrefix(uri, "https"):
		return uri, ""
	}
	if file := a.userFile(uri); file != "" {
		return file, ""
	}
	return "", "the host cannot play this audio source"
}

// writeFile writes the source's bytes under the user data path, named for their type, for src to load.
func (p *gamePlayer) writeFile(data []byte) (string, string) {
	a := p.audio
	root := a.userDataPath()
	fsm := js.Undefined()
	if a.api.Get("getFileSystemManager").Type() == js.TypeFunction {
		fsm = a.api.Call("getFileSystemManager")
	}
	if root == "" || fsm.Type() != js.TypeObject || fsm.Get("writeFileSync").Type() != js.TypeFunction {
		return "", "the host cannot write the audio's bytes to a file"
	}
	a.files++
	path := root + "/nsgo-audio-" + strconv.Itoa(a.files) + audioExtension(driver.AudioType(data))
	if err := jsCatch(func() { fsm.Call("writeFileSync", path, audioBytes(data).Get("buffer")) }); err != nil {
		return "", "the host could not write the audio's bytes: " + err.Error()
	}
	p.file = path
	return path, ""
}

// audioExtension is the file extension hosts know a media type by.
func audioExtension(kind string) string {
	switch kind {
	case "audio/wav":
		return ".wav"
	case "audio/aiff":
		return ".aiff"
	case "audio/x-caf":
		return ".caf"
	case "audio/flac":
		return ".flac"
	case "audio/ogg":
		return ".ogg"
	case "audio/mp4":
		return ".m4a"
	case "audio/aac":
		return ".aac"
	}
	return ".mp3"
}

func (p *gamePlayer) removeFile() {
	if p.file == "" {
		return
	}
	file := p.file
	p.file = ""
	if p.audio.api.Get("getFileSystemManager").Type() != js.TypeFunction {
		return
	}
	fsm := p.audio.api.Call("getFileSystemManager")
	if fsm.Get("unlinkSync").Type() == js.TypeFunction {
		_ = jsCatch(func() { fsm.Call("unlinkSync", file) })
	}
}

// readDuration reads the context's duration, reporting whether it knows one.
func (p *gamePlayer) readDuration() bool {
	if d := audioTime(p.ctx.Get("duration")); d > 0 {
		p.duration = d
		return true
	}
	return false
}

// open reports AudioOpened once.
func (p *gamePlayer) open() {
	if !p.opened {
		p.opened = true
		p.report(driver.AudioOpened)
	}
}

func (p *gamePlayer) settings() {
	if !p.ctx.Truthy() {
		return
	}
	p.ctx.Set("volume", p.volume)
	p.ctx.Set("playbackRate", p.rate)
	// The context's loop restarts at 0, so a loop that starts later restarts from onEnded, at LoopStart once the duration is known.
	p.ctx.Set("loop", p.loop && p.loopStart <= 0)
}

// loopFrom is where a looping player starts over: LoopStart inside a known duration, else 0.
func (p *gamePlayer) loopFrom() time.Duration {
	return driver.AudioLoopStart(p.loopStart, p.duration)
}

// loopAgain starts a looping player over at its loop start after it ended, counting the lap.
func (p *gamePlayer) loopAgain() {
	start := p.loopFrom()
	p.laps++
	p.position = start
	p.ctx.Call("seek", start.Seconds())
	if p.wanted && !p.audio.hidden {
		p.ctx.Call("play")
	}
	p.report(driver.AudioProgress)
}

func (p *gamePlayer) resume() {
	// An ended player starts over from 0.
	restart := p.ended
	if !p.preload() {
		return
	}
	if restart {
		p.ended = false
		p.position = 0
		if p.loaded {
			p.ctx.Call("seek", 0)
		}
	}
	p.wanted = true
	p.pausing = false
	p.applySession()
	if !p.audio.hidden {
		p.ctx.Call("play")
	}
}

// applySession sets the host's audio options for a player that asks for a session: it plays in iOS's silent mode, and mixes with other apps' audio or not.
func (p *gamePlayer) applySession() {
	if p.session == driver.AudioSessionDefault || p.audio.api.Get("setInnerAudioOption").Type() != js.TypeFunction {
		return
	}
	p.audio.api.Call("setInnerAudioOption", map[string]any{
		"obeyMuteSwitch": false,
		"mixWithOther":   p.session == driver.AudioSessionMixWithOthers,
	})
}

func (p *gamePlayer) pause() {
	if p.failed || p.ended {
		return
	}
	p.paused()
	if p.ctx.Truthy() {
		p.pausing = true
		p.ctx.Call("pause")
	}
}

func (p *gamePlayer) paused() {
	p.readPosition()
	p.wanted, p.playing = false, false
	p.stopTimer()
	p.buffer(false)
	p.report(driver.AudioPaused)
}

func (p *gamePlayer) seek(position time.Duration) {
	p.seeks++
	p.ended = false
	p.position = position
	if !p.loaded {
		return
	}
	p.applyPosition(position)
	p.report(driver.AudioProgress)
}

func (p *gamePlayer) applyPosition(position time.Duration) {
	if p.duration > 0 {
		position = min(position, p.duration)
	}
	p.position = position
	p.ctx.Call("seek", position.Seconds())
}

// readPosition reads where the context is; a looping one that went back counts a lap.
func (p *gamePlayer) readPosition() {
	if !p.loaded || !p.ctx.Truthy() {
		return
	}
	position := audioTime(p.ctx.Get("currentTime"))
	if p.loop && p.playing && position < p.position {
		p.laps++
	}
	p.position = position
}

func (p *gamePlayer) buffer(on bool) {
	if p.buffering != on {
		p.buffering = on
		p.report(driver.AudioBuffer)
	}
}

func (p *gamePlayer) report(phase driver.AudioPhase) {
	p.audio.report(p.id, driver.AudioEvent{Phase: phase, Duration: p.duration, Position: p.position,
		Seeks: p.seeks, Laps: p.laps, Buffering: p.buffering})
}

func (p *gamePlayer) fail(code, message string) {
	p.release()
	p.failed = true
	p.audio.fail(p.id, code, message)
}

// startTimer reports the playing player's position every ProgressInterval, at least 16 milliseconds.
func (p *gamePlayer) startTimer() {
	if p.tick != nil {
		return
	}
	stop := make(chan struct{})
	p.tick = stop
	a := p.audio
	go func() {
		ticker := time.NewTicker(max(16*time.Millisecond, p.interval))
		defer ticker.Stop()
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				a.mu.Lock()
				if p.tick == stop && p.playing {
					p.readPosition()
					p.report(driver.AudioProgress)
				}
				a.mu.Unlock()
			}
		}
	}()
}

func (p *gamePlayer) stopTimer() {
	if p.tick != nil {
		close(p.tick)
		p.tick = nil
	}
}

// hide pauses a player that plays as the game goes to the background, without reporting it.
func (p *gamePlayer) hide() {
	p.stopTimer()
	if p.wanted && p.ctx.Truthy() {
		p.readPosition()
		p.pausing = true
		p.ctx.Call("pause")
	}
}

// show plays on a player that played as the game went to the background.
func (p *gamePlayer) show() {
	if p.wanted && p.ctx.Truthy() {
		p.pausing = false
		p.ctx.Call("play")
	}
}

// release stops the player and destroys its context, keeping its settings and position.
func (p *gamePlayer) release() {
	p.wanted, p.playing, p.loaded, p.buffering, p.ended, p.pausing = false, false, false, false, false, false
	p.stopTimer()
	if p.ctx.Truthy() {
		ctx := p.ctx
		p.ctx = js.Undefined()
		handlers := p.handlers
		p.handlers = nil
		for name, f := range handlers {
			if off := "off" + strings.TrimPrefix(name, "on"); ctx.Get(off).Type() == js.TypeFunction {
				_ = jsCatch(func() { ctx.Call(off, f) })
			}
		}
		_ = jsCatch(func() { ctx.Call("destroy") })
		// An event the host queued before destroy may still arrive: the callbacks go a while later, and do nothing meanwhile as ctx is no longer the player's.
		time.AfterFunc(time.Second, func() {
			for _, f := range handlers {
				f.Release()
			}
		})
	}
	p.removeFile()
}

// close releases the player for good.
func (p *gamePlayer) close() {
	p.release()
	p.failed = true
}
