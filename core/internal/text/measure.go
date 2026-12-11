// Package text holds core's internal text measurement cache and layout-hash
// helpers. It belongs to core's text subsystem and depends only on
// internal/driver, with no package initializers.
package text

import (
	"hash/maphash"
	"math"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// MeasureCacheSize is the maximum number of entries kept in each generation
// of a MeasureCache.
const MeasureCacheSize = 1024

// MeasureCache is what texts measured, per engine, as NSH's MeasureCache:
// sizes keyed by a hash of what lays a text out (its colors left out) and
// the width it wraps at, so identical texts, such as a list's rows or a
// value that comes back, measure once. It keeps two generations of at
// most MeasureCacheSize entries: a full one becomes the old one, and an
// old entry used again moves back.
type MeasureCache struct {
	seed     maphash.Seed
	now, old map[measureKey]driver.Size
}

// measureKey is a text's layout hash and a width; Auto is a NaN, which no
// map can key on, so it has a flag of its own.
type measureKey struct {
	text  uint64
	width float32
	auto  bool
}

// NewMeasureCache returns an empty MeasureCache with a fresh hash seed.
func NewMeasureCache() MeasureCache {
	return MeasureCache{
		seed: maphash.MakeSeed(),
		now:  map[measureKey]driver.Size{},
		old:  map[measureKey]driver.Size{},
	}
}

// Len returns the total number of cached measurements across both generations.
func (c *MeasureCache) Len() int {
	return len(c.now) + len(c.old)
}

// Size returns what p, prepared from a text of layout hash text, measures
// wrapped at width.
func (c *MeasureCache) Size(text uint64, p driver.PreparedText, width driver.Points) driver.Size {
	k := measureKey{text: text}
	if width.IsAuto() {
		k.auto = true
	} else {
		k.width = float32(width)
	}
	if s, ok := c.now[k]; ok {
		return s
	}
	s, ok := c.old[k]
	if !ok {
		s = p.Measure(width)
	}
	c.put(k, s)
	return s
}

func (c *MeasureCache) put(k measureKey, s driver.Size) {
	if len(c.now) >= MeasureCacheSize {
		c.old, c.now = c.now, c.old
		clear(c.now)
	}
	c.now[k] = s
}

// Word returns how wide word is in style, unwrapped, preparing it only
// when the cache has not measured it.
func (c *MeasureCache) Word(engine driver.TextEngine, word string, style driver.TextStyle) driver.Points {
	at := driver.AttributedText{Text: word, Style: style}
	h := c.Hash(&at)
	k := measureKey{text: h, auto: true}
	if s, ok := c.now[k]; ok {
		return s.Width
	}
	s, ok := c.old[k]
	if !ok {
		p := engine.Prepare(&at)
		s = p.Measure(driver.Auto)
		p.Release()
	}
	c.put(k, s)
	return s.Width
}

// Hash is the layout hash of at: what measuring it depends on, which is
// all of it but its colors and shadow.
func (c *MeasureCache) Hash(at *driver.AttributedText) uint64 {
	var h maphash.Hash
	h.SetSeed(c.seed)
	h.WriteString(at.Text)
	writeStyle(&h, at.Style)
	var b [8]byte
	word := func(v uint64) {
		for i := range b {
			b[i] = byte(v >> (8 * i))
		}
		h.Write(b[:])
	}
	word(uint64(at.MaxLines))
	word(uint64(at.Ellipsize))
	for _, sp := range at.Spans {
		word(uint64(sp.Start))
		word(uint64(sp.End))
		writeStyle(&h, sp.Style)
	}
	for _, a := range at.Attachments {
		word(uint64(a.Offset))
		word(uint64(math.Float32bits(float32(a.Size.Width)))<<32 | uint64(math.Float32bits(float32(a.Size.Height))))
		word(uint64(a.Align) | uint64(math.Float32bits(float32(a.Descent)))<<32)
	}
	return h.Sum64()
}

// writeStyle writes what of s lays text out: all of it but its colors.
func writeStyle(h *maphash.Hash, s driver.TextStyle) {
	k := driver.TextStyleKeyOf(s)
	k.Color, k.DecorationColor = 0, 0
	maphash.WriteComparable(h, k)
}
