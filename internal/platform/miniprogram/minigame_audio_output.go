//go:build js && wasm && nsgominigame

package miniprogram

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"sync"
	"syscall/js"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/webpcm"
)

// gameOutput is audio.Output in a mini game: the web's fallback path, as a mini game has no AudioWorklet. The app's render callback fills chunks into webpcm's ring on a Go timer, and each chunk plays as an AudioBuffer (createBuffer, then copyToChannel or getChannelData) from a buffer source scheduled end to end on a WebAudioContext of the output's own. While the game is in the background the context is suspended and the timer stopped; the stream carries on when the game shows again.
type gameOutput struct {
	audio *gameAudio
	conf  driver.AudioOutputConfig
	mu    sync.Mutex
	state *webpcm.State
	ctx   js.Value
	// sources are the chunks scheduled and not yet over, by the context time they end at.
	sources  []gameOutputSource
	drainBuf []float32
	planar   []byte
	// pump stops the timer that renders and schedules chunks.
	pump   chan struct{}
	hidden bool
}

type gameOutputSource struct {
	node   js.Value
	endSec float64
}

// OpenAudioOutput implements driver.AudioOutputFactory.
func (gm *game) OpenAudioOutput(c driver.AudioOutputConfig) (driver.AudioOutput, error) {
	return gm.speaker.openOutput(c)
}

func (a *gameAudio) openOutput(conf driver.AudioOutputConfig) (driver.AudioOutput, error) {
	if a.api.Get("createWebAudioContext").Type() != js.TypeFunction {
		return nil, driver.ErrAudioOutputUnsupported
	}
	var ctx js.Value
	if err := jsCatch(func() { ctx = a.api.Call("createWebAudioContext") }); err != nil {
		return nil, fmt.Errorf("nsgo: audio: open WebAudioContext: %w", err)
	}
	if !ctx.Truthy() || ctx.Get("createBuffer").Type() != js.TypeFunction || ctx.Get("createBufferSource").Type() != js.TypeFunction {
		if ctx.Truthy() {
			callQuietly(ctx, "close")
		}
		return nil, driver.ErrAudioOutputUnsupported
	}
	st := webpcm.NewState(conf.SampleRate, conf.Channels, conf.Latency)
	// The stream opens paused.
	if ctx.Get("state").String() == "running" {
		st.Pausing = true
		callQuietly(ctx, "suspend")
	}
	o := &gameOutput{audio: a, conf: conf, state: st, ctx: ctx,
		drainBuf: make([]float32, st.Geom.ChunkFrames*conf.Channels),
		planar:   make([]byte, st.Geom.ChunkFrames*4)}
	a.outputsMu.Lock()
	o.hidden = a.outputsHidden
	a.outputs = append(a.outputs, o)
	a.outputsMu.Unlock()
	return o, nil
}

func (o *gameOutput) Start() error {
	o.mu.Lock()
	defer o.mu.Unlock()
	if err := o.state.Start(); err != nil {
		return err
	}
	if o.hidden {
		return nil
	}
	o.run()
	return nil
}

// run resumes the context and starts the pump, with o.mu held.
func (o *gameOutput) run() {
	if o.ctx.Get("state").String() == "running" {
		o.state.SeenRunning = true
	} else {
		callQuietly(o.ctx, "resume")
	}
	o.startPump()
	o.pumpLocked()
}

func (o *gameOutput) Pause() {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.state.Closed || !o.state.Active {
		return
	}
	now, wall := o.clock()
	o.state.Pause(now, wall)
	o.stopPump()
	o.stopSources()
	callQuietly(o.ctx, "suspend")
}

func (o *gameOutput) Flush() int {
	o.mu.Lock()
	defer o.mu.Unlock()
	now, wall := o.clock()
	dropped := o.state.Flush(now, wall)
	o.stopSources()
	if o.state.Active && !o.state.Closed && !o.hidden {
		o.pumpLocked()
	}
	return dropped
}

func (o *gameOutput) Close() {
	o.mu.Lock()
	now, wall := o.clock()
	if !o.state.Close(now, wall) {
		o.mu.Unlock()
		return
	}
	o.stopPump()
	o.stopSources()
	callQuietly(o.ctx, "close")
	o.mu.Unlock()
	a := o.audio
	a.outputsMu.Lock()
	if i := slices.Index(a.outputs, o); i >= 0 {
		a.outputs = slices.Delete(a.outputs, i, i+1)
	}
	a.outputsMu.Unlock()
}

func (o *gameOutput) Position() (int64, time.Time) {
	o.mu.Lock()
	defer o.mu.Unlock()
	now, wall := o.clock()
	return o.state.Position(now, wall)
}

func (o *gameOutput) Latency() time.Duration {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.state.Latency(o.seconds("baseLatency"), o.seconds("outputLatency"), o.seconds("currentTime"))
}

func (o *gameOutput) Underruns() int {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.state.Underruns
}

// setHidden follows the game to the background and back.
func (o *gameOutput) setHidden(hidden bool) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.hidden == hidden {
		return
	}
	o.hidden = hidden
	if o.state.Closed || !o.state.Active {
		return
	}
	if hidden {
		o.stopPump()
		callQuietly(o.ctx, "suspend")
		return
	}
	o.run()
}

func (o *gameOutput) startPump() {
	if o.pump != nil {
		return
	}
	stop := make(chan struct{})
	o.pump = stop
	interval := time.Duration(o.state.Geom.PumpIntervalMs) * time.Millisecond
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				o.mu.Lock()
				if o.pump == stop {
					o.pumpLocked()
				}
				o.mu.Unlock()
			}
		}
	}()
}

func (o *gameOutput) stopPump() {
	if o.pump != nil {
		close(o.pump)
		o.pump = nil
	}
}

func (o *gameOutput) stopSources() {
	for _, s := range o.sources {
		_ = jsCatch(func() { s.node.Call("stop") })
		_ = jsCatch(func() { s.node.Call("disconnect") })
	}
	o.sources = o.sources[:0]
}

// pumpLocked renders the chunks the latency calls for and schedules every rendered chunk after the last.
func (o *gameOutput) pumpLocked() {
	if !o.state.Active || o.state.Closed {
		return
	}
	now := o.seconds("currentTime")
	for range o.state.NeededChunks(now) {
		o.state.PullIntoRing(o.conf.Render)
	}
	kept := o.sources[:0]
	for _, s := range o.sources {
		if s.endSec > now {
			kept = append(kept, s)
		}
	}
	o.sources = kept
	g := js.Global()
	u8, f32 := g.Get("Uint8Array"), g.Get("Float32Array")
	dest := o.ctx.Get("destination")
	channels := o.conf.Channels
	for {
		frames, startSec, ok := o.state.Next(o.drainBuf, now)
		if !ok {
			return
		}
		var buf js.Value
		if err := jsCatch(func() { buf = o.ctx.Call("createBuffer", channels, frames, o.conf.SampleRate) }); err != nil || !buf.Truthy() {
			return
		}
		byteLen := frames * 4
		for ch := range channels {
			webpcm.EncodePlanarChannelFloat32LE(o.planar[:byteLen], o.drainBuf[:frames*channels], ch, channels, frames)
			bytes := u8.New(byteLen)
			js.CopyBytesToJS(bytes, o.planar[:byteLen])
			samples := f32.New(bytes.Get("buffer"), bytes.Get("byteOffset"), frames)
			if err := copyToChannel(buf, samples, ch); err != nil {
				return
			}
		}
		src := o.ctx.Call("createBufferSource")
		src.Set("buffer", buf)
		src.Call("connect", dest)
		_ = jsCatch(func() { src.Call("start", startSec) })
		o.sources = append(o.sources, gameOutputSource{node: src, endSec: startSec + float64(frames)/float64(o.conf.SampleRate)})
	}
}

// copyToChannel writes samples into buf's channel ch, through getChannelData where the host's AudioBuffer has no copyToChannel.
func copyToChannel(buf, samples js.Value, ch int) error {
	switch {
	case buf.Get("copyToChannel").Type() == js.TypeFunction:
		return jsCatch(func() { buf.Call("copyToChannel", samples, ch) })
	case buf.Get("getChannelData").Type() == js.TypeFunction:
		return jsCatch(func() { buf.Call("getChannelData", ch).Call("set", samples) })
	}
	return errors.New("nsgo: audio: the host's AudioBuffer takes no samples")
}

// clock is the presentation clock in context seconds and the wall time it was read at; hosts report no output timestamp.
func (o *gameOutput) clock() (float64, time.Time) {
	return webpcm.OutputClock(o.seconds("currentTime"), 0, 0, 0, o.seconds("outputLatency"), time.Now())
}

// seconds reads one of the context's times, zero when it reports none.
func (o *gameOutput) seconds(name string) float64 {
	v := o.ctx.Get(name)
	if v.Type() != js.TypeNumber {
		return 0
	}
	if s := v.Float(); !math.IsNaN(s) && !math.IsInf(s, 0) && s > 0 {
		return s
	}
	return 0
}
