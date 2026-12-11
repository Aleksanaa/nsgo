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
	path  string
	bytes int64
	used  uint64
}

// tempFileCache is a count- and byte-bounded LRU cache of temporary files
// written to the mini program's USER_DATA_PATH. Evicted, replaced, and
// explicitly deleted entries invoke onUnlink so storage quotas are never
// exhausted.
type tempFileCache struct {
	entries    map[string]*tempFileEntry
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

// evictFor frees older entries (other than keepKey) before writing a file of
// incomingBytes so USER_DATA_PATH stays within budget ahead of writeFileSync.
func (c *tempFileCache) evictFor(keepKey string, incomingBytes int64) {
	if incomingBytes < 0 {
		incomingBytes = 0
	}
	maxEntries := c.effectiveMaxEntries()
	maxBytes := c.effectiveMaxBytes()
	existingBytes := int64(0)
	targetEntries := maxEntries - 1
	if old, ok := c.entries[keepKey]; ok {
		existingBytes = old.bytes
		targetEntries = maxEntries
	}
	for len(c.entries) > targetEntries || c.totalBytes-existingBytes+incomingBytes > maxBytes {
		if !c.evictOldest(keepKey) {
			break
		}
	}
}

func (c *tempFileCache) put(key, path string, bytes int64) {
	if bytes < 0 {
		bytes = 0
	}
	if c.entries == nil {
		c.entries = map[string]*tempFileEntry{}
	}
	if old, ok := c.entries[key]; ok {
		c.totalBytes -= old.bytes
		if old.path != path && c.onUnlink != nil {
			c.onUnlink(old.path)
		}
	}
	c.use++
	c.entries[key] = &tempFileEntry{path: path, bytes: bytes, used: c.use}
	c.totalBytes += bytes
	c.evict(key)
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
	c.totalBytes -= e.bytes
	if c.onUnlink != nil {
		c.onUnlink(e.path)
	}
}

func (c *tempFileCache) clear() {
	for k, e := range c.entries {
		delete(c.entries, k)
		if c.onUnlink != nil {
			c.onUnlink(e.path)
		}
	}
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
		if k == keepKey {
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
	c.totalBytes -= old.bytes
	if c.onUnlink != nil {
		c.onUnlink(old.path)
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
