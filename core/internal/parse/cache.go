package parse

// MaxGenSize is the maximum number of entries kept in each generation of Cache.
const MaxGenSize = 1024

// Cache keeps two bounded generations of parsed values on one graph. An old
// value used again is promoted into the current generation, and a full
// generation replaces the old one. Callers use it on the graph's goroutine.
type Cache[K comparable, V any] struct {
	now, old map[K]V
}

// Get returns the cached value for key, promoting an old-generation hit into
// the current generation.
func (c *Cache[K, V]) Get(key K) (V, bool) {
	if value, ok := c.now[key]; ok {
		return value, true
	}
	value, ok := c.old[key]
	if ok {
		c.Put(key, value)
	}
	return value, ok
}

// Put stores key and value in the current generation, rotating generations
// once the current generation reaches MaxGenSize entries.
func (c *Cache[K, V]) Put(key K, value V) {
	if c.now == nil {
		c.now = make(map[K]V)
	}
	if len(c.now) >= MaxGenSize {
		c.old, c.now = c.now, c.old
		if c.now == nil {
			c.now = make(map[K]V)
		} else {
			clear(c.now)
		}
	}
	c.now[key] = value
}

// Clear drops both generations.
func (c *Cache[K, V]) Clear() {
	c.now = nil
	c.old = nil
}

// Len returns the total number of entries held across both generations.
func (c *Cache[K, V]) Len() int {
	return len(c.now) + len(c.old)
}
