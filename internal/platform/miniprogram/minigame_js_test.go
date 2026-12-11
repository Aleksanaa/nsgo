//go:build js && wasm && nsgominigame

package miniprogram

import (
	"strings"
	"syscall/js"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
)

// standInGameHost is a mini game's API for images, as WeChat's mini games have it: no getImageInfo, and canvases whose createImage makes images that load asynchronously, 40 × 30 pixels, or fail with the host's errMsg for a path with "bad" in it. created counts the images made.
const standInGameHost = `
const api = { created: 0, env: { USER_DATA_PATH: 'wxfile://usr' } }
api.createOffscreenCanvas = () => ({
  width: 1, height: 1,
  createImage() {
    api.created++
    const im = { width: 0, height: 0, onload: null, onerror: null }
    let src = ''
    Object.defineProperty(im, 'src', {
      get() { return src },
      set(v) {
        src = v
        if (!v) return
        setTimeout(() => {
          if (src !== v) return
          if (v.indexOf('bad') >= 0) { if (im.onerror) im.onerror({ errMsg: 'createImage:fail ' + v }) }
          else { im.width = 40; im.height = 30; if (im.onload) im.onload() }
        }, 0)
      },
    })
    return im
  },
})
return api
`

// idleGamePlatform is the platform of an engine that only takes a test's events.
type idleGamePlatform struct{ core.ApproxTextEngine }

func (idleGamePlatform) Mount(*driver.MountBatch)  {}
func (idleGamePlatform) RequestFrame()             {}
func (idleGamePlatform) SubmitGPU(driver.GPUFrame) {}

// testGame is a mini game's surface over api and bridge, as Run makes it, whose engine hands the events it reports to the returned channel.
func testGame(t *testing.T, api, bridge js.Value) (*game, chan driver.Event) {
	t.Helper()
	events := make(chan driver.Event, 64)
	s := &surface{bridge: bridge, api: api, started: time.Now()}
	s.ensureFiles()
	s.images.onEvict = func(im *canvasImage) { im.release() }
	gm := &game{surface: s}
	s.m = newMounter(gm)
	s.m.emitOps = false
	gm.kb = gm.newKeyboard()
	s.engine = engine.Start(idleGamePlatform{}, func(*core.Scope) core.Node { return core.View{} }, engine.Options{
		Event: func(_ uint32, ev driver.Event) { events <- ev },
	})
	t.Cleanup(s.engine.Close)
	return gm, events
}

// newJS returns the value of a function body's return.
func newJS(body string) js.Value { return js.Global().Get("Function").New(body).Invoke() }

// waitEvent returns the first event of kind the engine is handed within a few seconds.
func waitEvent(t *testing.T, events chan driver.Event, kind driver.EventKind) driver.Event {
	t.Helper()
	timeout := time.After(5 * time.Second)
	for {
		select {
		case ev := <-events:
			if ev.Kind == kind {
				return ev
			}
		case <-timeout:
			t.Fatalf("no %v within 5s", kind)
		}
	}
}

// Mini games have no getImageInfo: ImageSize and PrefetchImage load the image through createImage into the canvas image cache, and answer with its size or the host's error, never reading a result the host did not give.
func TestMiniGameImageInfoLoadsThroughCreateImage(t *testing.T) {
	api := newJS(standInGameHost)
	gm, events := testGame(t, api, newJS(`return { tick() {} }`))
	info := func(count uint32, uri string) driver.Event {
		gm.mu.Lock()
		gm.service(&driver.MountItem{Kind: driver.ItemImageInfo, Count: count, Payload: &driver.ImageConfig{Source: driver.ImageSource{URI: uri}}})
		gm.unlock()
		return waitEvent(t, events, driver.EventImageInfo)
	}
	ev := info(7, "https://example.com/a.png")
	if ev.Count != 7 || ev.Text != "" || ev.Size != (driver.Size{Width: 40, Height: 30}) {
		t.Fatalf("image info = %+v, want 40 × 30 for 7", ev)
	}
	// The views that show it next find it loaded in the cache.
	if im, ok := gm.images.peek(driver.ImageSource{URI: "https://example.com/a.png"}.Key()); !ok || !im.loaded {
		t.Fatalf("the image is not in the cache, loaded: %v", ok)
	}
	ev = info(8, "https://example.com/bad.png")
	if ev.Count != 8 || !strings.Contains(ev.Text, "createImage:fail https://example.com/bad.png") {
		t.Fatalf("failed image info = %+v, want the host's error", ev)
	}
	// Asked again within its draws' backoff, the failed image loads again, as an app's Retry asks it to.
	ev = info(9, "https://example.com/bad.png")
	if ev.Count != 9 || ev.Text == "" || api.Get("created").Int() != 3 {
		t.Fatalf("image info again = %+v with %d images made, want the error from a new load", ev, api.Get("created").Int())
	}
}

// An image in a subpackage that does not load answers with the subpackage's error.
func TestMiniGameImageInfoReportsTheSubpackage(t *testing.T) {
	gm, events := testGame(t, newJS(standInGameHost), newJS(`return { tick() {} }`))
	gm.assetNeed = func(p string, done func(error)) bool {
		go done(&subpackageError{name: "art", asset: p, msg: "loadSubpackage:fail network"})
		return false
	}
	gm.assetPath = func(p string) string { return "subpackages/art/resources/" + p }
	gm.mu.Lock()
	gm.service(&driver.MountItem{Kind: driver.ItemImageInfo, Count: 3, Payload: &driver.ImageConfig{Source: driver.ImageSource{URI: "asset:hero.png"}}})
	gm.unlock()
	ev := waitEvent(t, events, driver.EventImageInfo)
	if ev.Count != 3 || !strings.Contains(ev.Text, "subpackage art, which holds hero.png, did not load: loadSubpackage:fail network") {
		t.Fatalf("image info = %+v, want the subpackage's error", ev)
	}
	// Asked again at once, it asks for the subpackage again instead of waiting out the backoff.
	asked := 0
	gm.assetNeed = func(p string, done func(error)) bool {
		asked++
		return true
	}
	gm.mu.Lock()
	gm.service(&driver.MountItem{Kind: driver.ItemImageInfo, Count: 4, Payload: &driver.ImageConfig{Source: driver.ImageSource{URI: "asset:hero.png"}}})
	gm.unlock()
	if ev := waitEvent(t, events, driver.EventImageInfo); ev.Count != 4 || ev.Text != "" || asked != 1 {
		t.Fatalf("image info again = %+v after %d subpackage requests, want the image from a new request", ev, asked)
	}
}

// A mini program's getImageInfo that the host lacks, or that fails with no result, answers with an error instead of reading the result.
func TestMiniProgramImageInfoWithoutAResult(t *testing.T) {
	for _, api := range []string{`return {}`, `return { getImageInfo(o) { o.fail() } }`, `return { getImageInfo(o) { o.success() } }`} {
		gm, events := testGame(t, newJS(api), newJS(`return { tick() {} }`))
		gm.surface.EnableImageSizes()
		gm.mu.Lock()
		gm.surface.service(&driver.MountItem{Kind: driver.ItemImageInfo, Count: 4, Payload: &driver.ImageConfig{Source: driver.ImageSource{URI: "https://example.com/a.png"}}})
		gm.unlock()
		if ev := waitEvent(t, events, driver.EventImageInfo); ev.Count != 4 || ev.Text != "the image did not load" {
			t.Errorf("%s: image info = %+v, want an error", api, ev)
		}
	}
}

// A failed canvas image, kept by the app too, loads again on a draw once its backoff has passed, and not before; the retry paints the screen again for that draw.
func TestMiniGameFailedImageLoadsAgainAfterABackoff(t *testing.T) {
	defer func(base time.Duration) { imageRetryBase = base }(imageRetryBase)
	imageRetryBase = 200 * time.Millisecond
	api := newJS(standInGameHost)
	gm, _ := testGame(t, api, newJS(`return { tick() {} }`))
	painted := make(chan struct{}, 8)
	gm.onImageLoad = func() { painted <- struct{}{} }
	src := driver.ImageSource{URI: "https://example.com/bad.png"}
	draw := func() *canvasImage {
		gm.mu.Lock()
		defer gm.unlock()
		return gm.canvasImage(src, 0)
	}
	gm.mu.Lock()
	gm.images.keep(src.Key())
	gm.unlock()
	waitPaint := func(what string) {
		select {
		case <-painted:
		case <-time.After(5 * time.Second):
			t.Fatalf("no paint after %s", what)
		}
	}
	first := draw()
	waitPaint("the failed load")
	if !first.failed || first.failures != 1 {
		t.Fatalf("image failed %v with %d failures", first.failed, first.failures)
	}
	for range 3 {
		if im := draw(); im != first {
			t.Fatal("a draw within the backoff loaded the image again")
		}
	}
	if n := api.Get("created").Int(); n != 1 {
		t.Fatalf("%d images made within the backoff, want 1", n)
	}
	waitPaint("the backoff")
	again := draw()
	if again == first || api.Get("created").Int() != 2 {
		t.Fatalf("a draw after the backoff did not load the image again (%d images made)", api.Get("created").Int())
	}
	waitPaint("the second failed load")
	if !again.failed || again.failures != 2 || !again.retryAt.After(time.Now().Add(imageRetryBase)) {
		t.Fatalf("second failure: failed %v, failures %d, retry in %v; want a doubled backoff", again.failed, again.failures, time.Until(again.retryAt))
	}
}

// A failed image whose subpackage did not load loads again as soon as the subpackage has loaded for another reader, without waiting for its backoff.
func TestMiniGameFailedImageLoadsAgainOnceItsSubpackageLoaded(t *testing.T) {
	api := newJS(standInGameHost)
	gm, _ := testGame(t, api, newJS(`return { tick() {} }`))
	loaded := false
	failed := make(chan struct{}, 1)
	gm.assetNeed = func(p string, done func(error)) bool {
		if loaded {
			return true
		}
		go func() {
			done(&subpackageError{name: "art", asset: p, msg: "fail"})
			failed <- struct{}{}
		}()
		return false
	}
	gm.assetReady = func(string) bool { return loaded }
	src := driver.ImageSource{URI: "asset:hero.png"}
	draw := func() *canvasImage {
		gm.mu.Lock()
		defer gm.unlock()
		return gm.canvasImage(src, 0)
	}
	first := draw()
	<-failed
	if draw() != first {
		t.Fatal("a draw before the subpackage loaded tried again")
	}
	loaded = true
	if im := draw(); im == first || im.failed {
		t.Fatal("a draw once the subpackage loaded did not load the image again")
	}
}

// A field removed while the keyboard is open closes it, and a host that answers hideKeyboard by calling its onKeyboardComplete handler at once, reaching game.event, does not wait on the mount that removed the field.
func TestMiniGameRemovingTheFocusedFieldDoesNotDeadlock(t *testing.T) {
	bridge := newJS(`const b = { calls: [], tick() {}, updateKeyboard() {} }
b.showKeyboard = function (o) { b.calls.push('show') }
b.hideKeyboard = function () { b.calls.push('hide'); b.event('kbcomplete', 0, ''); b.calls.push('hidden') }
return b`)
	gm, _ := testGame(t, newJS(standInGameHost), bridge)
	event := js.FuncOf(func(_ js.Value, args []js.Value) any {
		gm.event(args)
		return nil
	})
	defer event.Release()
	bridge.Set("event", event)
	gm.Mount(&driver.MountBatch{Root: 1, Items: []driver.MountItem{
		{Kind: driver.ItemCreate, ID: 1, View: driver.KindView},
		{Kind: driver.ItemCreate, ID: 2, View: driver.KindInput},
		{Kind: driver.ItemInsert, ID: 2, Parent: 1},
		frame(1, 0, 0, 375, 600), frame(2, 10, 10, 200, 30),
		{Kind: driver.ItemInput, ID: 2, Payload: &driver.InputConfig{}},
	}})
	gm.mu.Lock()
	gm.tapField(gm.m.view(2))
	gm.unlock()
	done := make(chan struct{})
	go func() {
		gm.Mount(&driver.MountBatch{Items: []driver.MountItem{{Kind: driver.ItemRemove, ID: 2}, {Kind: driver.ItemDelete, ID: 2}}})
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("removing the focused field deadlocked")
	}
	if got := bridge.Get("calls").Call("join").String(); got != "show,hide,hidden" {
		t.Fatalf("calls = %s, want show,hide,hidden", got)
	}
	if gm.kb.field != nil {
		t.Fatal("the keyboard is still open on the removed field")
	}
}

// Physical keyboard events forwarded by the mini game runtime (keydown / keyup)
// reach the focused view's key handler with web-compatible key/code mapping,
// report repeats while held, and release held keys on lifecycle hide.
func TestMiniGameEventDeliversPhysicalKeys(t *testing.T) {
	gm, events := testGame(t, newJS(standInGameHost), newJS(`return { tick() {} }`))
	gm.m.focusChanged = gm.focusChanged
	gm.Mount(&driver.MountBatch{Root: 1, Items: []driver.MountItem{
		{Kind: driver.ItemCreate, ID: 1, View: driver.KindView},
		{Kind: driver.ItemCreate, ID: 2, View: driver.KindView},
		{Kind: driver.ItemInsert, ID: 2, Parent: 1},
		frame(1, 0, 0, 375, 600), frame(2, 0, 0, 375, 600),
		{Kind: driver.ItemViewProps, ID: 2, ViewProps: &driver.ViewProps{Focusable: true}},
		{Kind: driver.ItemEvents, ID: 2, Events: 1<<driver.EventKeyDown | 1<<driver.EventFocus | 1<<driver.EventBlur},
		{Kind: driver.ItemKeymap, Payload: []driver.KeyBinding{{Key: "space", ID: 9}}},
		{Kind: driver.ItemFocus, ID: 2},
	}})

	send := func(args ...any) {
		vals := make([]js.Value, len(args))
		for i, a := range args {
			vals[i] = js.ValueOf(a)
		}
		gm.event(vals)
	}
	send("keydown", 0, "w", "KeyW", 100.0)
	send("keydown", 0, "w", "KeyW", 150.0)
	send("keyup", 0, "w", "KeyW", 200.0)
	send("keydown", 0, "ArrowUp", "ArrowUp", 250.0)
	send("lifecycle", 0, false)

	got := make([]driver.Event, 0, 5)
	deadline := time.After(5 * time.Second)
	for len(got) < 5 {
		select {
		case ev := <-events:
			if ev.Kind == driver.EventKeyDown && (ev.ID != 0 || ev.Count == 0) || ev.Kind == driver.EventKeyUp {
				got = append(got, ev)
			}
		case <-deadline:
			t.Fatalf("only received %d key events: %+v", len(got), got)
		}
	}
	if got[0].Kind != driver.EventKeyDown || got[0].ID != 2 || got[0].Text != "w" || got[0].KeyCode != "KeyW" || got[0].Repeat {
		t.Fatalf("down = %+v, want view 2 w KeyW non-repeat", got[0])
	}
	if got[1].Kind != driver.EventKeyDown || got[1].ID != 2 || got[1].Text != "w" || got[1].KeyCode != "KeyW" || !got[1].Repeat {
		t.Fatalf("repeat = %+v, want view 2 w KeyW repeat", got[1])
	}
	if got[2].Kind != driver.EventKeyUp || got[2].ID != 2 || got[2].Text != "w" || got[2].KeyCode != "KeyW" {
		t.Fatalf("up = %+v, want view 2 w KeyW", got[2])
	}
	if got[3].Kind != driver.EventKeyDown || got[3].ID != 2 || got[3].Text != "up" || got[3].KeyCode != "ArrowUp" || got[3].Repeat {
		t.Fatalf("arrow down = %+v, want view 2 up ArrowUp", got[3])
	}
	if got[4].Kind != driver.EventKeyUp || got[4].ID != 2 || got[4].Text != "up" || got[4].KeyCode != "ArrowUp" {
		t.Fatalf("hide up = %+v, want view 2 up ArrowUp", got[4])
	}
}

func TestSurfaceTempFilesLRUEvictionAndCanvasUnlink(t *testing.T) {
	api := newJS(`
const files = {}
const unlinked = []
return {
  env: { USER_DATA_PATH: 'wxfile://usr' },
  files,
  unlinked,
  getFileSystemManager() {
    return {
      writeFileSync(path, buf) { files[path] = buf.byteLength },
      unlinkSync(path) { unlinked.push(path); delete files[path] },
    }
  },
  createOffscreenCanvas() {
    return {
      width: 1,
      height: 1,
      getContext() {
        return {
          scale() {},
          save() {},
          restore() {},
          setTransform() {},
          clearRect() {},
        }
      },
      toDataURL() {
        return 'data:image/png;base64,iVBORw0KGgo='
      },
    }
  },
}
`)
	s := &surface{api: api}
	s.ensureFiles()
	s.files.maxEntries = 2
	s.files.maxBytes = 1024

	p1 := s.imageURL(driver.ImageSource{Data: []byte("img-1-bytes")})
	p2 := s.imageURL(driver.ImageSource{Data: []byte("img-2-bytes")})
	// Touch p1 so p2 becomes LRU.
	if again := s.imageURL(driver.ImageSource{Data: []byte("img-1-bytes")}); again != p1 {
		t.Fatalf("cached imageURL = %q, want %q", again, p1)
	}
	p3 := s.imageURL(driver.ImageSource{Data: []byte("img-3-bytes")})
	if !strings.HasPrefix(p3, "wxfile://usr/nsgo-image-") {
		t.Fatalf("imageURL = %q", p3)
	}
	if api.Get("files").Get(p2).Truthy() {
		t.Fatalf("LRU file %s was not removed from filesystem", p2)
	}
	if api.Get("unlinked").Length() != 1 || api.Get("unlinked").Index(0).String() != p2 {
		t.Fatalf("unlinked = %v, want [%s]", api.Get("unlinked"), p2)
	}

	// Mounted views pin their temp files so over-budget writes do not unlink them.
	vp1 := s.viewImageURL(1, driver.ImageSource{Data: []byte("pinned-1")})
	vp2 := s.viewImageURL(2, driver.ImageSource{Data: []byte("pinned-2")})
	vpBig := s.viewImageURL(3, driver.ImageSource{Data: make([]byte, 2048)})
	if !api.Get("files").Get(vp1).Truthy() || !api.Get("files").Get(vp2).Truthy() || !api.Get("files").Get(vpBig).Truthy() {
		t.Fatalf("over-budget viewImageURL unlinked pinned files: vp1=%v vp2=%v vpBig=%v",
			api.Get("files").Get(vp1).Truthy(), api.Get("files").Get(vp2).Truthy(), api.Get("files").Get(vpBig).Truthy())
	}
	s.releaseView(3)
	if api.Get("files").Get(vpBig).Truthy() {
		t.Fatalf("released over-budget temp file %s was not unlinked", vpBig)
	}
	if !api.Get("files").Get(vp1).Truthy() || !api.Get("files").Get(vp2).Truthy() {
		t.Fatalf("releasing view 3 unlinked still-mounted views")
	}
	s.releaseView(1)
	s.releaseView(2)

	// Non-WeChat canvas picture writes a temp-file URL instead of an inline base64 data URI,
	// keeps the previous frame alive until the new frame reports cvload (or a following frame
	// replaces it), and unlinks active and previous frames on releaseView.
	c1 := s.paintDrawing(9, &driver.Drawing{}, nil, driver.Size{Width: 10, Height: 10}, 1, true)
	if !strings.HasPrefix(c1, "wxfile://usr/nsgo-canvas-") {
		t.Fatalf("canvas picture URL = %q, want temp-file path", c1)
	}
	c2 := s.paintDrawing(9, &driver.Drawing{}, nil, driver.Size{Width: 10, Height: 10}, 1, true)
	if c2 == c1 || !strings.HasPrefix(c2, "wxfile://usr/nsgo-canvas-") {
		t.Fatalf("repainted canvas URL = %q (prev %q)", c2, c1)
	}
	if !api.Get("files").Get(c1).Truthy() {
		t.Fatalf("previous canvas temp file %s was unlinked before next frame loaded", c1)
	}
	// Reporting cvload for c2 unlinks c1 while keeping c2 on disk.
	s.canvasPictureLoaded(9, c2)
	if api.Get("files").Get(c1).Truthy() {
		t.Fatalf("previous canvas temp file %s was not unlinked after cvload(c2)", c1)
	}
	if !api.Get("files").Get(c2).Truthy() {
		t.Fatalf("active canvas temp file %s was unlinked on cvload(c2)", c2)
	}
	// Painting c3 without cvload keeps c2; painting c4 retires c2 while keeping c3.
	c3 := s.paintDrawing(9, &driver.Drawing{}, nil, driver.Size{Width: 10, Height: 10}, 1, true)
	if !api.Get("files").Get(c2).Truthy() {
		t.Fatalf("canvas frame %s unlinked before c3 loaded", c2)
	}
	c4 := s.paintDrawing(9, &driver.Drawing{}, nil, driver.Size{Width: 10, Height: 10}, 1, true)
	if api.Get("files").Get(c2).Truthy() {
		t.Fatalf("superseded canvas frame %s was not unlinked on c4", c2)
	}
	if !api.Get("files").Get(c3).Truthy() || !api.Get("files").Get(c4).Truthy() {
		t.Fatalf("c3=%v c4=%v, want both alive before releaseView", api.Get("files").Get(c3).Truthy(), api.Get("files").Get(c4).Truthy())
	}
	s.releaseView(9)
	if api.Get("files").Get(c3).Truthy() || api.Get("files").Get(c4).Truthy() {
		t.Fatalf("deleted canvas temp files not unlinked: c3=%v c4=%v", api.Get("files").Get(c3).Truthy(), api.Get("files").Get(c4).Truthy())
	}
}
