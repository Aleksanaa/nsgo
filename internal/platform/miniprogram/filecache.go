package miniprogram

import (
	"encoding/base64"
	"math"
	"strconv"
	"strings"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

const (
	// defaultTempFileMaxEntries bounds the number of temporary image/canvas
	// files kept in USER_DATA_PATH.
	defaultTempFileMaxEntries = 64
	// defaultTempFileMaxBytes bounds total bytes of temporary image/canvas
	// files kept in USER_DATA_PATH (well under WeChat's 10 MiB user quota).
	defaultTempFileMaxBytes int64 = 4 << 20
)

type tempFileEntry struct {
	path      string
	bytes     int64
	prevPath  string
	prevBytes int64
	used      uint64
	pins      int
}

// tempFileCache is a count- and byte-bounded LRU cache of temporary files
// written to the mini program's USER_DATA_PATH. Entries pinned by mounted
// views are never evicted while pinned; evicted, replaced, and explicitly
// deleted entries invoke onUnlink so storage quotas are never exhausted.
type tempFileCache struct {
	entries    map[string]*tempFileEntry
	viewPins   map[driver.NodeID]string
	nextID     uint64
	use        uint64
	totalBytes int64
	maxEntries int
	maxBytes   int64
	onUnlink   func(path string)
}

func (c *tempFileCache) effectiveMaxEntries() int {
	if c.maxEntries > 0 {
		return c.maxEntries
	}
	return defaultTempFileMaxEntries
}

func (c *tempFileCache) effectiveMaxBytes() int64 {
	if c.maxBytes > 0 {
		return c.maxBytes
	}
	return defaultTempFileMaxBytes
}

func (c *tempFileCache) len() int { return len(c.entries) }

func (c *tempFileCache) bytes() int64 { return c.totalBytes }

func (c *tempFileCache) get(key string) (string, bool) {
	if c.entries == nil {
		return "", false
	}
	e, ok := c.entries[key]
	if !ok {
		return "", false
	}
	c.use++
	e.used = c.use
	return e.path, true
}

func (c *tempFileCache) peek(key string) (string, bool) {
	if c.entries == nil {
		return "", false
	}
	e, ok := c.entries[key]
	if !ok {
		return "", false
	}
	return e.path, true
}

// nextPath returns a monotonically numbered file path under dir so evicted
// filenames are never reused while an <image> element might still reference
// an older path.
func (c *tempFileCache) nextPath(dir, prefix, ext string) string {
	c.nextID++
	return dir + "/" + prefix + strconv.FormatUint(c.nextID, 10) + ext
}

// evictFor frees older unpinned entries (other than keepKey) before writing a
// file of incomingBytes so USER_DATA_PATH stays within budget ahead of
// writeFileSync.
func (c *tempFileCache) evictFor(keepKey string, incomingBytes int64) {
	c.evictForReplace(keepKey, incomingBytes, false)
}

func (c *tempFileCache) evictForReplace(keepKey string, incomingBytes int64, keepPrev bool) {
	if incomingBytes < 0 {
		incomingBytes = 0
	}
	maxEntries := c.effectiveMaxEntries()
	maxBytes := c.effectiveMaxBytes()
	freedBytes := int64(0)
	targetEntries := maxEntries - 1
	if old, ok := c.entries[keepKey]; ok {
		if keepPrev {
			freedBytes = old.prevBytes
		} else {
			freedBytes = old.bytes + old.prevBytes
		}
		targetEntries = maxEntries
	}
	for len(c.entries) > targetEntries || c.totalBytes-freedBytes+incomingBytes > maxBytes {
		if !c.evictOldest(keepKey) {
			break
		}
	}
}

func (c *tempFileCache) put(key, path string, bytes int64) {
	c.putMode(key, path, bytes, false)
}

// putKeepPrev stores a new path for key while keeping its previous path on
// disk until settlePrev is called (when the render layer finishes loading the
// new frame) or a subsequent putKeepPrev replaces it.
func (c *tempFileCache) putKeepPrev(key, path string, bytes int64) {
	c.putMode(key, path, bytes, true)
}

func (c *tempFileCache) putMode(key, path string, bytes int64, keepPrev bool) {
	if bytes < 0 {
		bytes = 0
	}
	if c.entries == nil {
		c.entries = map[string]*tempFileEntry{}
	}
	var pins int
	var prevPath string
	var prevBytes int64
	if old, ok := c.entries[key]; ok {
		pins = old.pins
		if keepPrev && old.path != "" && old.path != path {
			// Retire any older frame that was already waiting, and keep the
			// immediately previous frame until the new one loads or is replaced.
			if old.prevPath != "" {
				c.totalBytes -= old.prevBytes
				if c.onUnlink != nil {
					c.onUnlink(old.prevPath)
				}
			}
			prevPath = old.path
			prevBytes = old.bytes
		} else {
			c.totalBytes -= old.bytes + old.prevBytes
			if old.prevPath != "" && c.onUnlink != nil {
				c.onUnlink(old.prevPath)
			}
			if old.path != path && c.onUnlink != nil {
				c.onUnlink(old.path)
			}
		}
	}
	c.use++
	c.entries[key] = &tempFileEntry{
		path:      path,
		bytes:     bytes,
		prevPath:  prevPath,
		prevBytes: prevBytes,
		used:      c.use,
		pins:      pins,
	}
	c.totalBytes += bytes
	c.evict(key)
}

// settlePrev unlinks key's retired previous frame once loadedPath (the active
// frame, or "" to settle unconditionally) has finished loading.
func (c *tempFileCache) settlePrev(key, loadedPath string) {
	if c.entries == nil {
		return
	}
	e, ok := c.entries[key]
	if !ok || e.prevPath == "" {
		return
	}
	if loadedPath != "" && loadedPath != e.path {
		return
	}
	oldPath := e.prevPath
	c.totalBytes -= e.prevBytes
	e.prevPath = ""
	e.prevBytes = 0
	if c.onUnlink != nil {
		c.onUnlink(oldPath)
	}
	c.evict("")
}

// pin prevents key from being evicted while a mounted view still references it.
func (c *tempFileCache) pin(key string) {
	if c.entries == nil {
		return
	}
	if e, ok := c.entries[key]; ok {
		e.pins++
	}
}

// unpin releases one pin on key and evicts unpinned entries if the cache is
// over budget.
func (c *tempFileCache) unpin(key string) {
	if c.entries == nil {
		return
	}
	e, ok := c.entries[key]
	if !ok || e.pins <= 0 {
		return
	}
	e.pins--
	if e.pins == 0 {
		c.evict("")
	}
}

// pinView records that mounted view id displays key, pinning key and releasing
// any previous key held by id.
func (c *tempFileCache) pinView(id driver.NodeID, key string) {
	if key == "" {
		c.unpinView(id)
		return
	}
	if c.viewPins == nil {
		c.viewPins = map[driver.NodeID]string{}
	}
	oldKey := c.viewPins[id]
	if oldKey == key {
		return
	}
	c.pin(key)
	c.viewPins[id] = key
	if oldKey != "" {
		c.unpin(oldKey)
	}
}

// unpinView releases whatever key mounted view id was pinning.
func (c *tempFileCache) unpinView(id driver.NodeID) {
	if c.viewPins == nil {
		return
	}
	oldKey, ok := c.viewPins[id]
	if !ok {
		return
	}
	delete(c.viewPins, id)
	c.unpin(oldKey)
}

func (c *tempFileCache) delete(key string) {
	if c.entries == nil {
		return
	}
	e, ok := c.entries[key]
	if !ok {
		return
	}
	delete(c.entries, key)
	for id, pinned := range c.viewPins {
		if pinned == key {
			delete(c.viewPins, id)
		}
	}
	c.totalBytes -= e.bytes + e.prevBytes
	if c.onUnlink != nil {
		if e.prevPath != "" {
			c.onUnlink(e.prevPath)
		}
		if e.path != "" {
			c.onUnlink(e.path)
		}
	}
}

func (c *tempFileCache) clear() {
	for k, e := range c.entries {
		delete(c.entries, k)
		if c.onUnlink != nil {
			if e.prevPath != "" {
				c.onUnlink(e.prevPath)
			}
			if e.path != "" {
				c.onUnlink(e.path)
			}
		}
	}
	clear(c.viewPins)
	c.totalBytes = 0
}

func (c *tempFileCache) evict(keepKey string) {
	maxEntries := c.effectiveMaxEntries()
	maxBytes := c.effectiveMaxBytes()
	for len(c.entries) > maxEntries || c.totalBytes > maxBytes {
		if !c.evictOldest(keepKey) {
			break
		}
	}
}

func (c *tempFileCache) evictOldest(keepKey string) bool {
	var oldest string
	var at uint64 = math.MaxUint64
	for k, e := range c.entries {
		if k == keepKey || e.pins > 0 {
			continue
		}
		if e.used < at {
			oldest, at = k, e.used
		}
	}
	if at == math.MaxUint64 {
		return false
	}
	old := c.entries[oldest]
	delete(c.entries, oldest)
	c.totalBytes -= old.bytes + old.prevBytes
	if c.onUnlink != nil {
		if old.prevPath != "" {
			c.onUnlink(old.prevPath)
		}
		if old.path != "" {
			c.onUnlink(old.path)
		}
	}
	return true
}

func canvasFileKey(id driver.NodeID) string {
	return "canvas:" + strconv.FormatUint(uint64(id), 10)
}

func decodeBase64DataURL(url string) ([]byte, bool) {
	const marker = ";base64,"
	i := strings.Index(url, marker)
	if !strings.HasPrefix(url, "data:") || i < 0 {
		return nil, false
	}
	raw, err := base64.StdEncoding.DecodeString(url[i+len(marker):])
	if err != nil || len(raw) == 0 {
		return nil, false
	}
	return raw, true
}
