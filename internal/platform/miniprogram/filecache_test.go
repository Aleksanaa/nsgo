package miniprogram

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"slices"
	"testing"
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
