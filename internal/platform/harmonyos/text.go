//go:build js && wasm

package harmonyos

import (
	"encoding/json"
	"syscall/js"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// textEngine measures text with the platform's measurer, the one ArkUI lays
// its own text out with, so a measured line is the line the render layer
// draws (docs/architecture/harmonyos.md measures them identical).
type textEngine struct {
	bridge js.Value
	// cache keeps what the host measured in a bounded LRU: a round trip costs
	// milliseconds, and a commit that lays out a list again measures the same
	// rows without wiping the whole cache on overflow.
	cache measureCache
}

// prepare shapes text once, as the engine asks; measuring is the host's.
func (e *textEngine) prepare(t *driver.AttributedText) driver.PreparedText {
	return &prepared{engine: e, text: t}
}

type prepared struct {
	engine *textEngine
	text   *driver.AttributedText
}

// Measure returns the text's size wrapped at maxWidth, which Auto leaves unwrapped: the size of the text drawn, without its attachments' characters, with MaxLines applied.
func (p *prepared) Measure(maxWidth driver.Points) driver.Size {
	return measureLimited(drawnText(p.text.Text), p.text.Style, p.text.MaxLines, p.text.Ellipsize, maxWidth, p.engine.measure)
}

// Layout returns the text as it will be drawn: the render layer lays it out
// with ArkUI, at the frame the engine measured for it.
func (p *prepared) Layout(size driver.Size) driver.TextLayout { return &layout{size: size} }

// Release frees nothing: the text is the engine's.
func (p *prepared) Release() {}

// layout is text left to the render layer to draw.
type layout struct{ size driver.Size }

func (l *layout) Release() {}

// measure asks the host for the size of text in style, wrapped at maxWidth.
func (e *textEngine) measure(text string, style driver.TextStyle, maxWidth driver.Points) driver.Size {
	f := normalizeMeasureFont(style.Font)
	w := measureWidthKey(maxWidth)
	key := measureKey{text: text, size: f.Size, weight: f.Weight, italic: f.Italic, family: f.Family, width: w}
	if size, ok := e.cache.get(key); ok {
		return size
	}
	if w > 0 {
		unwrapped := key
		unwrapped.width = 0
		if size, ok := e.cache.peek(unwrapped); ok && size.Width+1 <= maxWidth {
			e.cache.get(unwrapped)
			return size
		}
	}
	out := e.bridge.Call("measure", text, float64(f.Size), float64(f.Weight), f.Italic, f.Family, float64(w)).String()
	var size [2]float64
	if err := json.Unmarshal([]byte(out), &size); err != nil {
		return driver.Size{Width: w, Height: f.Size * 1.2}
	}
	size2 := driver.Size{Width: driver.Points(size[0]), Height: driver.Points(size[1])}
	if maxWidth > 0 && size2.Width > maxWidth {
		size2.Width = maxWidth
	}
	e.cache.put(key, size2)
	return size2
}
