//go:build linux && !android

package linux

import (
	"container/list"
	"hash/maphash"
	"math"
	"runtime"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// pictureData is what the views showing one decode share: its pixels
// outside Go's heap, when glycin or fitPicture made them, and its frames'
// GDK textures, which GSK keeps on the GPU while they live. Each view
// holds a picture of its own over it, so an animation shows its own
// frame in each. It is freed when no view shows it and pictureCache no
// longer keeps it; the main thread alone counts its holders.
type pictureData struct {
	native   *nativePixels
	textures []uintptr
	refs     int
	cached   bool
}

// newPictureData makes the data over native, freed with it should no
// holder free it first.
func newPictureData(native *nativePixels) *pictureData {
	d := &pictureData{native: native}
	if native != nil {
		runtime.AddCleanup(d, func(n *nativePixels) { n.free() }, native)
	}
	return d
}

// release drops a view's hold on d and frees d once nothing holds it.
func (d *pictureData) release() {
	d.refs--
	d.freeUnheld()
}

func (d *pictureData) freeUnheld() {
	if d.refs > 0 || d.cached {
		return
	}
	for i, t := range d.textures {
		if t != 0 {
			gObjectUnref(t)
			d.textures[i] = 0
		}
	}
	d.native.free()
}

// nat returns the native memory p's pixels live in, or nil when they are
// Go's.
func (p *picture) nat() *nativePixels {
	if p == nil || p.data == nil {
		return nil
	}
	return p.data.native
}

// pictureCacheBytes is how many decoded bytes pictureCache keeps.
const pictureCacheBytes = driver.DefaultImageCacheLimit

// pictureKey names a decode: the source, as its bytes' content or its
// URI, and how its view asked it decoded. Bytes are named by a hash of
// what they hold, not where: an app that hands over the same picture in
// another slice, as one reading it again from its own cache does, finds
// the decode, and the cache keeps no slice alive.
type pictureKey struct {
	sum          uint64 // the bytes' maphash
	n            int
	uri          string
	version      uint64
	natural      driver.Size
	mode         driver.ResizeMode
	still        bool
	limit        int
	viewW, viewH int // the view's pixels
	ratioTenths  int
}

type pictureEntry struct {
	key   pictureKey
	pic   *picture
	bytes int64
	elem  *list.Element
}

// pictureCache keeps recent decodes, so a view that mounts again, as a
// list's rows do while it scrolls, or another view of the same picture,
// shows it at once without decoding it again, as Apple's backend keeps
// ImageIO's (decodedCache). The main thread alone uses it.
type pictureCache struct {
	entries map[pictureKey]*pictureEntry
	order   list.List
	bytes   int64
}

var (
	pictures    = &pictureCache{entries: map[pictureKey]*pictureEntry{}}
	pictureSeed = maphash.MakeSeed()
)

// pictureCacheKey returns the key of src's decode for r, and false for a
// source that is not cached: one the app draws, or compressed texture data.
func pictureCacheKey(src driver.ImageSource, r decodeRequest) (pictureKey, bool) {
	if src.Pixels != nil || src.Offscreen != nil || src.Compressed != nil || (len(src.Data) == 0 && src.URI == "") {
		return pictureKey{}, false
	}
	k := pictureKey{uri: src.URI, version: src.Version, natural: src.Size, mode: r.mode, still: r.still, limit: r.limit,
		ratioTenths: int(math.Round(r.ratio * 10))}
	if len(src.Data) > 0 {
		k.uri, k.sum, k.n = "", maphash.Bytes(pictureSeed, src.Data), len(src.Data)
	}
	if r.view.Width > 0 && r.view.Height > 0 {
		k.viewW = int(math.Round(float64(r.view.Width) * r.ratio))
		k.viewH = int(math.Round(float64(r.view.Height) * r.ratio))
	}
	return k, true
}

// get returns a picture over the decode under key, for a view to show,
// or nil.
func (c *pictureCache) get(key pictureKey) *picture {
	e := c.entries[key]
	if e == nil {
		return nil
	}
	c.order.MoveToFront(e.elem)
	p := *e.pic
	return &p
}

// put keeps pic under key and returns a picture over it for a view to
// show: over the decode already kept, when another view's decode of the
// same arrived first, freeing pic.
func (c *pictureCache) put(key pictureKey, pic *picture) *picture {
	if have := c.get(key); have != nil {
		pic.free()
		return have
	}
	if pic.data == nil {
		pic.data = newPictureData(nil)
	}
	pic.data.cached = true
	e := &pictureEntry{key: key, pic: pic, bytes: pictureBytes(pic)}
	// Make room before keeping pic: no view holds it yet, so evicting after
	// would free the pixels of the decode handed back below, one over the
	// budget or put while shown decodes fill it, and its view would draw
	// freed memory. It stays, over the budget, until no view shows it.
	c.evict(pictureCacheBytes - e.bytes)
	e.elem = c.order.PushFront(e)
	c.entries[key] = e
	c.bytes += e.bytes
	p := *pic
	return &p
}

// evict drops the least recent decodes no view shows until the cache
// takes at most limit bytes; one a view shows stays.
func (c *pictureCache) evict(limit int64) {
	for el := c.order.Back(); el != nil && c.bytes > limit; {
		e := el.Value.(*pictureEntry)
		el = el.Prev()
		if e.pic.data.refs > 0 {
			continue
		}
		c.order.Remove(e.elem)
		delete(c.entries, e.key)
		c.bytes -= e.bytes
		e.pic.data.cached = false
		e.pic.data.freeUnheld()
	}
}

// pictureBytes is how many bytes pic's frames take.
func pictureBytes(p *picture) int64 {
	return int64(p.width) * int64(p.height) * 4 * int64(max(len(p.frames), 1))
}
