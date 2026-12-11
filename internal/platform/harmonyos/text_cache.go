package harmonyos

import "github.com/nsgo-dev/nsgo/internal/driver"

const measureCacheCapacity = 4096

// measureKey is what tells one measurement from another: the text, the
// font fields the host measures with, and the width it wraps at.
type measureKey struct {
	text   string
	size   driver.Points
	weight driver.FontWeight
	italic bool
	family string
	width  driver.Points
}

func normalizeMeasureFont(f driver.Font) driver.Font {
	if f.Size == 0 {
		f.Size = 16
	}
	if f.Weight == 0 {
		f.Weight = 400
	}
	return f
}

func measureWidthKey(maxWidth driver.Points) driver.Points {
	if maxWidth > 0 {
		return maxWidth
	}
	return 0
}

type measureCacheEntry struct {
	key   measureKey
	value driver.Size
	prev  int32
	next  int32
}

// measureCache is a bounded O(1) LRU cache for host text measurements.
// Using an index-linked slice avoids per-entry heap allocations at steady
// state and prevents full-cache flush thrashing when unique strings exceed
// the capacity.
type measureCache struct {
	limit   int
	index   map[measureKey]int32
	entries []measureCacheEntry
	head    int32
	tail    int32
}

func newMeasureCache(limit int) measureCache {
	return measureCache{
		limit: limit,
		head:  -1,
		tail:  -1,
	}
}

func (c *measureCache) init() {
	if c.index != nil {
		return
	}
	if c.limit <= 0 {
		c.limit = measureCacheCapacity
	}
	c.index = make(map[measureKey]int32, min(c.limit, 256))
	c.head = -1
	c.tail = -1
}

func (c *measureCache) len() int {
	return len(c.index)
}

func (c *measureCache) peek(key measureKey) (driver.Size, bool) {
	if len(c.index) == 0 {
		return driver.Size{}, false
	}
	idx, ok := c.index[key]
	if !ok {
		return driver.Size{}, false
	}
	return c.entries[idx].value, true
}

func (c *measureCache) get(key measureKey) (driver.Size, bool) {
	if len(c.index) == 0 {
		return driver.Size{}, false
	}
	idx, ok := c.index[key]
	if !ok {
		return driver.Size{}, false
	}
	c.moveToFront(idx)
	return c.entries[idx].value, true
}

func (c *measureCache) put(key measureKey, value driver.Size) {
	c.init()
	if idx, ok := c.index[key]; ok {
		c.entries[idx].value = value
		c.moveToFront(idx)
		return
	}
	if len(c.entries) < c.limit {
		idx := int32(len(c.entries))
		c.entries = append(c.entries, measureCacheEntry{
			key:   key,
			value: value,
			prev:  -1,
			next:  c.head,
		})
		if c.head >= 0 {
			c.entries[c.head].prev = idx
		} else {
			c.tail = idx
		}
		c.head = idx
		c.index[key] = idx
		return
	}
	idx := c.tail
	delete(c.index, c.entries[idx].key)
	c.entries[idx].key = key
	c.entries[idx].value = value
	c.index[key] = idx
	c.moveToFront(idx)
}

func (c *measureCache) moveToFront(idx int32) {
	if idx == c.head {
		return
	}
	e := &c.entries[idx]
	prev, next := e.prev, e.next
	if prev >= 0 {
		c.entries[prev].next = next
	}
	if next >= 0 {
		c.entries[next].prev = prev
	} else {
		c.tail = prev
	}
	e.prev = -1
	e.next = c.head
	if c.head >= 0 {
		c.entries[c.head].prev = idx
	}
	c.head = idx
	if c.tail < 0 {
		c.tail = idx
	}
}
