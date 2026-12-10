package layout

import "math"

// cacheSize is the number of size measurements a node keeps.
const cacheSize = 9

var (
	infinityBits    = math.Float32bits(float32(math.Inf(1)))
	negInfinityBits = math.Float32bits(float32(math.Inf(-1)))
)

// A cacheKey packs two float32s per u64. The values are never negative, so
// the requested axis is packed into the sign bits of the parent size.
const (
	signBit1         uint64 = 1 << 63
	signBit2         uint64 = 1 << 31
	bothSignBitsMask        = signBit1 | signBit2
	nonSignBitsMask         = ^bothSignBitsMask
	xAxisValueMask   uint64 = uint64(math.MaxUint32) << 32
)

// Cache modes: a cache holds results of one sizing mode and margin
// collapsibility.
const (
	cacheInherentSize uint8 = 1 << iota
	cacheCollapsibleStart
	cacheCollapsibleEnd
)

type cacheKey struct {
	kdAvailableSpace           uint64
	parentSize                 uint64
	knownDimensionsAreDefinite Size[bool]
}

func optionCacheKey(o Opt) uint32 {
	if o.Valid {
		return math.Float32bits(o.Value)
	}
	return infinityBits
}

func spaceCacheKey(a AvailableSpace) uint32 {
	switch a.Kind {
	case SpaceMinContent:
		return negInfinityBits
	case SpaceMaxContent:
		return infinityBits
	}
	return math.Float32bits(-a.Value)
}

func mixedCacheKey(kd Opt, a AvailableSpace) uint32 {
	if kd.Valid {
		return math.Float32bits(kd.Value)
	}
	return spaceCacheKey(a)
}

func newCacheKey(in *layoutInput) cacheKey {
	var axisBits uint64
	switch in.axis {
	case requestHorizontal:
		axisBits = signBit1
	case requestVertical:
		axisBits = signBit2
	default:
		axisBits = signBit1 | signBit2
	}
	kd, as := in.knownDimensions, in.availableSpace
	parent := uint64(optionCacheKey(in.parentSize.Width))<<32 | uint64(optionCacheKey(in.parentSize.Height))
	return cacheKey{
		kdAvailableSpace: uint64(mixedCacheKey(kd.Width, as.Width))<<32 | uint64(mixedCacheKey(kd.Height, as.Height)),
		parentSize:       parent&nonSignBitsMask | axisBits,
		knownDimensionsAreDefinite: Size[bool]{
			in.knownDimensionsAreDefinite.Width || !kd.Width.Valid,
			in.knownDimensionsAreDefinite.Height || !kd.Height.Valid,
		},
	}
}

func (k cacheKey) xAxisParentSize() uint64 { return k.parentSize & (xAxisValueMask & nonSignBitsMask) }

func (k cacheKey) requestedAxisBits() uint64 { return k.parentSize & bothSignBitsMask }

// sizeIsValidFor reports whether a size measured for k answers other: a
// measurement of both axes answers any request.
func (k cacheKey) sizeIsValidFor(other cacheKey) bool {
	axis := k.requestedAxisBits()
	return axis == bothSignBitsMask || axis == other.requestedAxisBits()
}

func cacheModeOf(in *layoutInput) uint8 {
	var mode uint8
	if in.sizingMode == inherentSize {
		mode |= cacheInherentSize
	}
	if in.verticalMarginsAreCollapsible.Start {
		mode |= cacheCollapsibleStart
	}
	if in.verticalMarginsAreCollapsible.End {
		mode |= cacheCollapsibleEnd
	}
	return mode
}

type measureEntry struct {
	kdAvailableSpace           uint64
	parentSize                 uint64
	size                       Size[float32]
	knownDimensionsAreDefinite Size[bool]
	valid                      bool
}

func (e *measureEntry) key() cacheKey {
	return cacheKey{
		kdAvailableSpace:           e.kdAvailableSpace,
		parentSize:                 e.parentSize,
		knownDimensionsAreDefinite: e.knownDimensionsAreDefinite,
	}
}

// cache is Taffy's Cache: one final layout and a few size measurements, all
// computed with one sizing mode and margin collapsibility. Measurements are
// replaced in a second-chance clock order.
type cache struct {
	final            layoutOutput
	measure          []measureEntry
	measureBuf       [1]measureEntry
	finalKdAvailable uint64
	finalParentSize  uint64
	finalDefinite    Size[bool]
	recentlyUsed     uint16
	finalFlags       uint8
	filled           bool
	next             uint8
	mode             uint8
}

const (
	finalPresent uint8 = 1 << iota
	finalIgnoresParentHeight
)

func (c *cache) finalKey() cacheKey {
	return cacheKey{
		kdAvailableSpace:           c.finalKdAvailable,
		parentSize:                 c.finalParentSize,
		knownDimensionsAreDefinite: c.finalDefinite,
	}
}

func (c *cache) setFinalKey(k cacheKey) {
	c.finalKdAvailable = k.kdAvailableSpace
	c.finalParentSize = k.parentSize
	c.finalDefinite = k.knownDimensionsAreDefinite
}

func (c *cache) matchesFinal(key cacheKey) bool {
	return c.finalFlags&finalPresent != 0 &&
		c.finalKdAvailable == key.kdAvailableSpace &&
		c.finalDefinite == key.knownDimensionsAreDefinite &&
		(c.finalParentSize == key.parentSize ||
			c.finalFlags&finalIgnoresParentHeight != 0 &&
				c.finalParentSize&(xAxisValueMask|bothSignBitsMask) == key.parentSize&(xAxisValueMask|bothSignBitsMask))
}

func (c *cache) get(in *layoutInput) (layoutOutput, bool) {
	if c.mode != cacheModeOf(in) {
		return layoutOutput{}, false
	}
	key := newCacheKey(in)
	switch in.runMode {
	case performLayout:
		if c.matchesFinal(key) {
			return c.final.clone(), true
		}
	case computeSize:
		for i := range c.measure {
			e := &c.measure[i]
			if !e.valid {
				continue
			}
			ek := e.key()
			if ek.kdAvailableSpace == key.kdAvailableSpace &&
				ek.knownDimensionsAreDefinite == key.knownDimensionsAreDefinite &&
				ek.xAxisParentSize() == key.xAxisParentSize() &&
				ek.sizeIsValidFor(key) {
				c.recentlyUsed |= 1 << i
				return outputFromOuterSize(e.size), true
			}
		}
	}
	return layoutOutput{}, false
}

func (c *cache) store(in *layoutInput, out *layoutOutput, ignoresParentHeight bool) {
	if in.runMode == performHiddenLayout {
		return
	}
	if mode := cacheModeOf(in); c.mode != mode {
		c.clear()
		c.mode = mode
	}
	key := newCacheKey(in)
	switch in.runMode {
	case performLayout:
		c.filled = true
		c.setFinalKey(key)
		c.final = out.clone()
		c.finalFlags = finalPresent
		if ignoresParentHeight {
			c.finalFlags |= finalIgnoresParentHeight
		}
	case computeSize:
		// Measurements keep only the size, and a hit rebuilds the output from
		// it, losing margin-collapse metadata: outputs carrying some are not
		// cached.
		if out.marginsCanCollapseThrough || out.topMargin != (collapsibleMarginSet{}) ||
			out.bottomMargin != (collapsibleMarginSet{}) {
			return
		}
		c.filled = true
		for i := range c.measure {
			if c.measure[i].valid && c.measure[i].key() == key {
				c.measure[i].size = out.size
				c.recentlyUsed |= 1 << i
				return
			}
		}
		if len(c.measure) < cacheSize {
			if c.measure == nil {
				c.measure = c.measureBuf[:0]
			}
			i := len(c.measure)
			c.measure = append(c.measure, measureEntry{
				kdAvailableSpace:           key.kdAvailableSpace,
				parentSize:                 key.parentSize,
				size:                       out.size,
				knownDimensionsAreDefinite: key.knownDimensionsAreDefinite,
				valid:                      true,
			})
			c.recentlyUsed |= 1 << i
			c.next = uint8((i + 1) % cacheSize)
			return
		}
		for c.recentlyUsed&(1<<c.next) != 0 {
			c.recentlyUsed &^= 1 << c.next
			c.next++
			if c.next == cacheSize {
				c.next = 0
			}
		}
		i := c.next
		c.measure[i] = measureEntry{
			kdAvailableSpace:           key.kdAvailableSpace,
			parentSize:                 key.parentSize,
			size:                       out.size,
			knownDimensionsAreDefinite: key.knownDimensionsAreDefinite,
			valid:                      true,
		}
		c.recentlyUsed |= 1 << i
		c.next++
		if c.next == cacheSize {
			c.next = 0
		}
	}
}

// clear empties the cache and reports whether it held anything.
// It leaves c.final intact so State can reuse it as Relayout's last output.
func (c *cache) clear() bool {
	if !c.filled {
		return false
	}
	c.finalFlags = 0
	c.measure = c.measure[:0]
	c.recentlyUsed = 0
	c.next = 0
	c.filled = false
	return true
}

// isEmpty reports whether the cache holds no results.
func (c *cache) isEmpty() bool {
	if c.finalFlags&finalPresent != 0 {
		return false
	}
	for i := range c.measure {
		if c.measure[i].valid {
			return false
		}
	}
	return true
}
