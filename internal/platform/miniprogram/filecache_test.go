package miniprogram

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestTempFileCacheBoundsLRUEvictionAndUnlink(t *testing.T) {
	var unlinked []string
	c := tempFileCache{
		maxEntries: 3,
		maxBytes:   300,
		onUnlink:   func(path string) { unlinked = append(unlinked, path) },
	}

	p1 := c.nextPath("wxfile://usr", "nsgo-image-", ".png")
	c.put("a", p1, 100)
	p2 := c.nextPath("wxfile://usr", "nsgo-image-", ".png")
	c.put("b", p2, 100)
	p3 := c.nextPath("wxfile://usr", "nsgo-image-", ".png")
	c.put("c", p3, 100)
	if c.len() != 3 || c.bytes() != 300 || len(unlinked) != 0 {
		t.Fatalf("after 3 puts: len=%d bytes=%d unlinked=%v", c.len(), c.bytes(), unlinked)
	}

	// Touch "a" so "b" becomes LRU, then insert "d" exceeding maxEntries.
	if got, ok := c.get("a"); !ok || got != p1 {
		t.Fatalf("get(a) = %q, %v", got, ok)
	}
	p4 := c.nextPath("wxfile://usr", "nsgo-image-", ".png")
	c.evictFor("d", 100)
	c.put("d", p4, 100)
	if !slices.Equal(unlinked, []string{p2}) {
		t.Fatalf("unlinked after count eviction = %v, want [%s]", unlinked, p2)
	}
	if _, ok := c.peek("b"); ok {
		t.Fatal("LRU entry b was not evicted")
	}

	// Insert a 250-byte file exceeding maxBytes (300): evicts "c" then "a", keeping "d" and "e"?
	// Wait: after touching "a", order is c (used=3), a (used=4), d (used=5).
	// Total would be 100(c)+100(a)+100(d)+250(e) = 550 > 300, so c, a, d all evict so 250 <= 300.
	p5 := c.nextPath("wxfile://usr", "nsgo-image-", ".png")
	c.evictFor("e", 250)
	c.put("e", p5, 250)
	if !slices.Equal(unlinked, []string{p2, p3, p1, p4}) {
		t.Fatalf("unlinked after byte eviction = %v, want [%s %s %s %s]", unlinked, p2, p3, p1, p4)
	}
	if c.len() != 1 || c.bytes() != 250 {
		t.Fatalf("after byte eviction: len=%d bytes=%d, want 1, 250", c.len(), c.bytes())
	}

	// Replacing an existing key unlinks its previous file and preserves monotonic paths.
	p6 := c.nextPath("wxfile://usr", "nsgo-image-", ".png")
	if p6 == p5 || p6 == p1 {
		t.Fatalf("nextPath reused an old filename: %s", p6)
	}
	c.put("e", p6, 120)
	if !slices.Equal(unlinked, []string{p2, p3, p1, p4, p5}) {
		t.Fatalf("unlinked after replace = %v", unlinked)
	}
	if c.bytes() != 120 {
		t.Fatalf("bytes after replace = %d, want 120", c.bytes())
	}

	// Explicit delete unlinks immediately.
	c.delete("e")
	if c.len() != 0 || c.bytes() != 0 || unlinked[len(unlinked)-1] != p6 {
		t.Fatalf("after delete: len=%d bytes=%d unlinked=%v", c.len(), c.bytes(), unlinked)
	}

	// Default ceiling holds under large insertion stream.
	var def tempFileCache
	evicted := 0
	def.onUnlink = func(string) { evicted++ }
	for i := range defaultTempFileMaxEntries + 25 {
		k := fmt.Sprintf("k-%d", i)
		p := def.nextPath("wxfile://usr", "nsgo-image-", ".png")
		def.evictFor(k, 16)
		def.put(k, p, 16)
		if def.len() > defaultTempFileMaxEntries {
			t.Fatalf("default cache len = %d, want <= %d", def.len(), defaultTempFileMaxEntries)
		}
	}
	if evicted != 25 {
		t.Fatalf("default evicted = %d, want 25", evicted)
	}
}

func TestDecodeBase64DataURL(t *testing.T) {
	want := []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}
	url := "data:image/png;base64," + base64.StdEncoding.EncodeToString(want)
	got, ok := decodeBase64DataURL(url)
	if !ok || !bytes.Equal(got, want) {
		t.Fatalf("decodeBase64DataURL = %x, %v; want %x, true", got, ok, want)
	}
	for _, bad := range []string{"", "https://example.com/a.png", "data:image/png,", "data:image/png;base64,!!!"} {
		if _, ok := decodeBase64DataURL(bad); ok {
			t.Errorf("decodeBase64DataURL(%q) unexpectedly succeeded", bad)
		}
	}
}

func TestTempFileCachePinsSurviveCountAndByteEviction(t *testing.T) {
	var unlinked []string
	c := tempFileCache{
		maxEntries: 2,
		maxBytes:   300,
		onUnlink:   func(path string) { unlinked = append(unlinked, path) },
	}

	// Pin two entries within budget, then write a single over-budget entry (500 > 300).
	p1 := c.nextPath("wxfile://usr", "nsgo-image-", ".png")
	c.evictFor("a", 100)
	c.put("a", p1, 100)
	c.pinView(1, "a")

	p2 := c.nextPath("wxfile://usr", "nsgo-image-", ".png")
	c.evictFor("b", 100)
	c.put("b", p2, 100)
	c.pinView(2, "b")

	pBig := c.nextPath("wxfile://usr", "nsgo-image-", ".png")
	c.evictFor("big", 500)
	c.put("big", pBig, 500)
	c.pinView(3, "big")

	if len(unlinked) != 0 {
		t.Fatalf("over-budget write unlinked pinned entries: %v", unlinked)
	}
	if c.len() != 3 || c.bytes() != 700 {
		t.Fatalf("len=%d bytes=%d, want 3, 700", c.len(), c.bytes())
	}

	// Two views sharing one key keep it pinned until both release.
	c.pinView(4, "a")
	c.unpinView(1)
	if len(unlinked) != 0 {
		t.Fatalf("unpinning one of two views sharing key a unlinked: %v", unlinked)
	}

	// Unpinning the oversized view immediately evicts it (and only it) while a and b remain pinned.
	c.unpinView(3)
	if !slices.Equal(unlinked, []string{pBig}) {
		t.Fatalf("unlinked after releasing oversized view = %v, want [%s]", unlinked, pBig)
	}
	if _, ok := c.peek("a"); !ok {
		t.Fatal("pinned entry a was evicted")
	}
	if _, ok := c.peek("b"); !ok {
		t.Fatal("pinned entry b was evicted")
	}

	// Exceeding the default 64-entry ceiling while mounted keeps every file until released.
	var defUnlinked []string
	var def tempFileCache
	def.onUnlink = func(path string) { defUnlinked = append(defUnlinked, path) }
	paths := make([]string, defaultTempFileMaxEntries+10)
	for i := range paths {
		k := fmt.Sprintf("img-%d", i)
		p := def.nextPath("wxfile://usr", "nsgo-image-", ".png")
		def.evictFor(k, 16)
		def.put(k, p, 16)
		def.pinView(driver.NodeID(i+1), k)
		paths[i] = p
	}
	if len(defUnlinked) != 0 || def.len() != defaultTempFileMaxEntries+10 {
		t.Fatalf("mounted >64 images: len=%d unlinked=%d, want %d, 0", def.len(), len(defUnlinked), defaultTempFileMaxEntries+10)
	}
	for i := range 10 {
		def.unpinView(driver.NodeID(i + 1))
	}
	if def.len() != defaultTempFileMaxEntries || len(defUnlinked) != 10 {
		t.Fatalf("after releasing 10 of 74 views: len=%d unlinked=%d, want %d, 10", def.len(), len(defUnlinked), defaultTempFileMaxEntries)
	}
}

func TestTempFileCacheDeferredCanvasPrevFrame(t *testing.T) {
	var unlinked []string
	c := tempFileCache{
		maxEntries: 4,
		maxBytes:   1024,
		onUnlink:   func(path string) { unlinked = append(unlinked, path) },
	}
	key := canvasFileKey(9)

	f1 := c.nextPath("wxfile://usr", "nsgo-canvas-", ".png")
	c.evictForReplace(key, 100, true)
	c.putKeepPrev(key, f1, 100)
	c.pinView(9, key)

	// Frame 2 replaces f1 without unlinking f1 yet.
	f2 := c.nextPath("wxfile://usr", "nsgo-canvas-", ".png")
	c.evictForReplace(key, 120, true)
	c.putKeepPrev(key, f2, 120)
	if len(unlinked) != 0 {
		t.Fatalf("putKeepPrev unlinked f1 prematurely: %v", unlinked)
	}
	if c.bytes() != 220 {
		t.Fatalf("bytes with prev frame = %d, want 220", c.bytes())
	}

	// Late load report for f1 must not unlink f1; load report for f2 settles f1.
	c.settlePrev(key, f1)
	if len(unlinked) != 0 {
		t.Fatalf("settlePrev(f1) unexpectedly unlinked: %v", unlinked)
	}
	c.settlePrev(key, f2)
	if !slices.Equal(unlinked, []string{f1}) || c.bytes() != 120 {
		t.Fatalf("after settlePrev(f2): unlinked=%v bytes=%d, want [%s], 120", unlinked, c.bytes(), f1)
	}

	// Without settlePrev, frame 3 keeps f2 and frame 4 unlinks f2 while keeping f3.
	f3 := c.nextPath("wxfile://usr", "nsgo-canvas-", ".png")
	c.evictForReplace(key, 130, true)
	c.putKeepPrev(key, f3, 130)
	if len(unlinked) != 1 {
		t.Fatalf("frame 3 unlinked f2 prematurely: %v", unlinked)
	}
	f4 := c.nextPath("wxfile://usr", "nsgo-canvas-", ".png")
	c.evictForReplace(key, 140, true)
	c.putKeepPrev(key, f4, 140)
	if !slices.Equal(unlinked, []string{f1, f2}) || c.bytes() != 270 {
		t.Fatalf("after frame 4: unlinked=%v bytes=%d, want [%s %s], 270", unlinked, c.bytes(), f1, f2)
	}

	// Deleting the canvas unlinks both f3 (prev) and f4 (active).
	c.unpinView(9)
	c.delete(key)
	if c.len() != 0 || c.bytes() != 0 || !slices.Equal(unlinked, []string{f1, f2, f3, f4}) {
		t.Fatalf("after delete: len=%d bytes=%d unlinked=%v", c.len(), c.bytes(), unlinked)
	}
}
