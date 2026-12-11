package android

import (
	"strings"
	"sync"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

const (
	defaultTextCacheMaxEntries = 512
	maxCachedWidthsPerText     = 8
)

type releaseTarget struct {
	id    uint32
	owner uint32
}

type widthMeasure struct {
	width driver.Points
	size  driver.Size
}

// preparedCacheEntry tracks a Java-side prepared text object and its confirmed
// native measurements. Entries are reference-counted so an active handle is
// never released on Java while core still references it, and generation-scoped
// so surface reattach, density changes, or font registrations never serve stale data.
type preparedCacheEntry struct {
	owner      uint32
	surfaceGen uint64
	fontGen    uint64
	key        string // canonical writeTextPrepare bytes (for exact lookup and re-prepare)
	id         uint32 // Java prepared text ID
	noJustify  bool   // safe for unwrapped-fit reuse when Auto fits maxWidth

	// Protected by textCache.mu.
	refs           int
	inCache        bool
	evicted        bool
	surfaceDropped bool
	preparedOnJava bool // true once Java confirmed TEXT_PREPARE
	maybeOnJava    bool // true if TEXT_PREPARE was sent but timed out (may need release)
	failed         bool

	autoMeasured bool
	autoSize     driver.Size
	widths       []widthMeasure
	nextWidthIdx int

	prev, next *preparedCacheEntry
}

type surfaceTextCache struct {
	gen     uint64
	entries map[string]*preparedCacheEntry
}

// textCacheStats snapshots cache performance counters for observability and tests.
type textCacheStats struct {
	PrepareHits     uint64
	PrepareMisses   uint64
	MeasureHits     uint64
	MeasureMisses   uint64
	UnwrappedReuses uint64
	Evictions       uint64
	Invalidations   uint64
	Entries         int
}

// textCache is a bounded, generation-clean LRU cache of confirmed Java prepared
// text handles and their native measurements.
type textCache struct {
	mu         sync.Mutex
	maxEntries int
	fontGen    uint64
	surfaces   map[uint32]*surfaceTextCache
	head, tail *preparedCacheEntry // head = MRU, tail = LRU
	size       int

	prepareHits     uint64
	prepareMisses   uint64
	measureHits     uint64
	measureMisses   uint64
	unwrappedReuses uint64
	evictions       uint64
	invalidations   uint64
}

func newTextCache(maxEntries int) *textCache {
	if maxEntries <= 0 {
		maxEntries = defaultTextCacheMaxEntries
	}
	return &textCache{
		maxEntries: maxEntries,
		surfaces:   map[uint32]*surfaceTextCache{},
	}
}

func (c *textCache) surfaceLocked(owner uint32) *surfaceTextCache {
	sc := c.surfaces[owner]
	if sc == nil {
		sc = &surfaceTextCache{entries: map[string]*preparedCacheEntry{}}
		c.surfaces[owner] = sc
	}
	return sc
}

func (c *textCache) moveToFrontLocked(e *preparedCacheEntry) {
	if !e.inCache || c.head == e {
		return
	}
	c.unlinkLocked(e)
	c.linkFrontLocked(e)
}

func (c *textCache) linkFrontLocked(e *preparedCacheEntry) {
	e.prev = nil
	e.next = c.head
	if c.head != nil {
		c.head.prev = e
	} else {
		c.tail = e
	}
	c.head = e
	e.inCache = true
	c.size++
}

func (c *textCache) unlinkLocked(e *preparedCacheEntry) {
	if !e.inCache {
		return
	}
	if e.prev != nil {
		e.prev.next = e.next
	} else {
		c.head = e.next
	}
	if e.next != nil {
		e.next.prev = e.prev
	} else {
		c.tail = e.prev
	}
	e.prev, e.next = nil, nil
	e.inCache = false
	c.size--
}

// acquire looks up an existing confirmed prepared entry for (owner, keyBytes)
// without allocating a string key on hit.
func (c *textCache) acquire(owner uint32, keyBytes []byte) *preparedCacheEntry {
	c.mu.Lock()
	defer c.mu.Unlock()
	if sc := c.surfaces[owner]; sc != nil {
		if e := sc.entries[string(keyBytes)]; e != nil && !e.evicted && e.preparedOnJava {
			e.refs++
			c.moveToFrontLocked(e)
			c.prepareHits++
			return e
		}
	}
	c.prepareMisses++
	return nil
}

// snapshotGenerations returns the current surface and font generations so an
// in-flight prepare that spans an invalidation is not inserted as stale.
func (c *textCache) snapshotGenerations(owner uint32) (surfaceGen, fontGen uint64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.surfaceLocked(owner).gen, c.fontGen
}

// newPendingEntry creates an uncached entry tracking a freshly allocated Java ID
// before TEXT_PREPARE is confirmed.
func (c *textCache) newPendingEntry(owner, id uint32, surfaceGen, fontGen uint64, key string, noJustify bool) *preparedCacheEntry {
	return &preparedCacheEntry{
		owner:      owner,
		surfaceGen: surfaceGen,
		fontGen:    fontGen,
		key:        key,
		id:         id,
		noJustify:  noJustify,
		refs:       1,
	}
}

// commitPrepared marks e prepared on Java and inserts it into the bounded LRU
// cache if its generations are still current. Returns any evicted unreferenced
// Java IDs that should be released outside the lock.
func (c *textCache) commitPrepared(e *preparedCacheEntry) []releaseTarget {
	c.mu.Lock()
	defer c.mu.Unlock()
	e.preparedOnJava = true
	e.maybeOnJava = false
	e.failed = false

	sc := c.surfaceLocked(e.owner)
	if e.evicted || e.fontGen != c.fontGen || e.surfaceGen != sc.gen {
		e.evicted = true
		return nil
	}
	if existing := sc.entries[e.key]; existing != nil && existing != e {
		// Another identical text was already cached; keep the existing entry
		// and release this duplicate once its handle is released.
		e.evicted = true
		return nil
	}
	sc.entries[e.key] = e
	c.linkFrontLocked(e)

	var toRelease []releaseTarget
	for c.size > c.maxEntries {
		victim := c.pickEvictionVictimLocked()
		if victim == nil {
			break
		}
		if vsc := c.surfaces[victim.owner]; vsc != nil && vsc.entries[victim.key] == victim {
			delete(vsc.entries, victim.key)
		}
		c.unlinkLocked(victim)
		victim.evicted = true
		c.evictions++
		if victim.refs <= 0 && victim.preparedOnJava && !victim.surfaceDropped {
			toRelease = append(toRelease, releaseTarget{id: victim.id, owner: victim.owner})
		}
	}
	return toRelease
}

// pickEvictionVictimLocked prefers the oldest unreferenced entry so live handles
// stay cached; falls back to the tail entry if every entry is referenced.
func (c *textCache) pickEvictionVictimLocked() *preparedCacheEntry {
	for cur := c.tail; cur != nil; cur = cur.prev {
		if cur.refs <= 0 {
			return cur
		}
	}
	return c.tail
}

// release decrements e's handle refcount and returns its Java ID if e was
// evicted or never cached and should now be released on Java.
func (c *textCache) release(e *preparedCacheEntry) (releaseTarget, bool) {
	if e == nil {
		return releaseTarget{}, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if e.refs > 0 {
		e.refs--
	}
	if e.refs > 0 {
		return releaseTarget{}, false
	}
	if e.surfaceDropped {
		return releaseTarget{}, false
	}
	if !e.inCache && (e.preparedOnJava || e.maybeOnJava) {
		e.preparedOnJava = false
		e.maybeOnJava = false
		return releaseTarget{id: e.id, owner: e.owner}, true
	}
	return releaseTarget{}, false
}

// evict removes a single entry (for example after Java reports "unknown prepared text").
func (c *textCache) evict(e *preparedCacheEntry) {
	if e == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if sc := c.surfaces[e.owner]; sc != nil && sc.entries[e.key] == e {
		delete(sc.entries, e.key)
	}
	c.unlinkLocked(e)
	e.evicted = true
	e.preparedOnJava = false
	e.autoMeasured = false
	e.widths = e.widths[:0]
	c.invalidations++
}

// invalidateSurface bumps owner's generation and evicts all cached entries for it,
// returning unreferenced Java IDs to release.
func (c *textCache) invalidateSurface(owner uint32) []releaseTarget {
	c.mu.Lock()
	defer c.mu.Unlock()
	sc := c.surfaceLocked(owner)
	sc.gen++
	if len(sc.entries) == 0 {
		return nil
	}
	var toRelease []releaseTarget
	for k, e := range sc.entries {
		delete(sc.entries, k)
		c.unlinkLocked(e)
		e.evicted = true
		c.invalidations++
		if e.refs <= 0 && e.preparedOnJava && !e.surfaceDropped {
			e.preparedOnJava = false
			toRelease = append(toRelease, releaseTarget{id: e.id, owner: e.owner})
		}
	}
	return toRelease
}

// dropSurface evicts all cached entries for a removed surface without releasing
// them individually on Java (Java already discarded the surface's cache).
func (c *textCache) dropSurface(owner uint32) {
	c.mu.Lock()
	defer c.mu.Unlock()
	sc := c.surfaces[owner]
	if sc == nil {
		return
	}
	sc.gen++
	for k, e := range sc.entries {
		delete(sc.entries, k)
		c.unlinkLocked(e)
		e.evicted = true
		e.surfaceDropped = true
		c.invalidations++
	}
}

// invalidateFonts bumps the global font generation and evicts all cached entries
// across every surface, returning unreferenced Java IDs to release.
func (c *textCache) invalidateFonts() []releaseTarget {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.fontGen++
	var toRelease []releaseTarget
	for _, sc := range c.surfaces {
		for k, e := range sc.entries {
			delete(sc.entries, k)
			c.unlinkLocked(e)
			e.evicted = true
			c.invalidations++
			if e.refs <= 0 && e.preparedOnJava && !e.surfaceDropped {
				e.preparedOnJava = false
				toRelease = append(toRelease, releaseTarget{id: e.id, owner: e.owner})
			}
		}
	}
	return toRelease
}

// clear drops all entries on pipe disconnect without sending releases.
func (c *textCache) clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.fontGen++
	for _, sc := range c.surfaces {
		sc.gen++
		for k, e := range sc.entries {
			delete(sc.entries, k)
			c.unlinkLocked(e)
			e.evicted = true
			e.surfaceDropped = true
		}
	}
}

// lookupMeasure returns a cached native measurement for e at maxWidth, reusing
// a previously measured unwrapped (Auto) size when the text safely fits maxWidth.
func (c *textCache) lookupMeasure(e *preparedCacheEntry, maxWidth driver.Points) (driver.Size, bool) {
	if e == nil {
		return driver.Size{}, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if !e.preparedOnJava {
		return driver.Size{}, false
	}
	if maxWidth.IsAuto() {
		if e.autoMeasured {
			c.measureHits++
			c.moveToFrontLocked(e)
			return e.autoSize, true
		}
		c.measureMisses++
		return driver.Size{}, false
	}
	for _, wm := range e.widths {
		if wm.width == maxWidth {
			c.measureHits++
			c.moveToFrontLocked(e)
			return wm.size, true
		}
	}
	// Unwrapped-fit reuse: if the unwrapped Auto measurement fits comfortably
	// inside maxWidth and alignment is not justified, wrapping cannot occur.
	if e.autoMeasured && e.noJustify && maxWidth >= e.autoSize.Width+0.02 {
		c.measureHits++
		c.unwrappedReuses++
		c.moveToFrontLocked(e)
		return e.autoSize, true
	}
	c.measureMisses++
	return driver.Size{}, false
}

// recordMeasure saves a confirmed native measurement on e. Fallback/approximate
// sizes must never be passed here.
func (c *textCache) recordMeasure(e *preparedCacheEntry, maxWidth driver.Points, size driver.Size) {
	if e == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if !e.preparedOnJava {
		return
	}
	if maxWidth.IsAuto() {
		e.autoMeasured = true
		e.autoSize = size
		return
	}
	for i := range e.widths {
		if e.widths[i].width == maxWidth {
			e.widths[i].size = size
			return
		}
	}
	if len(e.widths) < maxCachedWidthsPerText {
		e.widths = append(e.widths, widthMeasure{width: maxWidth, size: size})
		return
	}
	e.widths[e.nextWidthIdx] = widthMeasure{width: maxWidth, size: size}
	e.nextWidthIdx = (e.nextWidthIdx + 1) % maxCachedWidthsPerText
}

func (c *textCache) stats() textCacheStats {
	c.mu.Lock()
	defer c.mu.Unlock()
	return textCacheStats{
		PrepareHits:     c.prepareHits,
		PrepareMisses:   c.prepareMisses,
		MeasureHits:     c.measureHits,
		MeasureMisses:   c.measureMisses,
		UnwrappedReuses: c.unwrappedReuses,
		Evictions:       c.evictions,
		Invalidations:   c.invalidations,
		Entries:         c.size,
	}
}

func isUnknownPreparedTextError(err error) bool {
	return err != nil && strings.Contains(err.Error(), "unknown prepared text")
}
