//go:build linux && !android

package linux

import (
	"sync"
	"sync/atomic"
	"syscall"
)

// Cairo's FreeType backend shares a process-global _cairo_ft_unscaled_font_map
// (one FT_Library and a 10-entry LRU FT_Face pool) across every
// PangoCairoFontMap. GTK 4 drives Pango, Cairo and FreeType on its main thread
// inside g_main_context_iteration, so calling Pango, Cairo or Fontconfig from
// any other OS thread races with GTK and crashes inside FreeType/Cairo.
//
// In windowed mode (nsgo.Run, multi-window and embedded nsgo.NewView), every
// Pango, Cairo and Fontconfig call runs on the GTK main thread via pangoWork.
// In windowless mode (PlatformTextEngine, RenderDrawing, zero-value &window{}
// unit tests), headlessPangoMu serializes all offscreen callers.

const gPriorityHigh = -100 // G_PRIORITY_HIGH

var (
	// gtkThreadID records the Linux TID of the locked OS thread running GTK.
	gtkThreadID atomic.Int64
	// headlessPangoMu serializes windowless Pango, Cairo and Fontconfig calls.
	headlessPangoMu sync.Mutex
)

func markGtkThread() {
	gtkThreadID.Store(int64(syscall.Gettid()))
}

func onGtkThread() bool {
	tid := gtkThreadID.Load()
	return tid != 0 && int64(syscall.Gettid()) == tid
}

const (
	releaseGObject uint8 = iota + 1
	releaseGskRenderNode
)

type pangoRelease struct {
	kind uint8
	ptr  uintptr
}

func (r pangoRelease) free() {
	if r.ptr == 0 {
		return
	}
	switch r.kind {
	case releaseGObject:
		gObjectUnref(r.ptr)
	case releaseGskRenderNode:
		gskRenderNodeUnref(r.ptr)
	}
}

type pangoRequest struct {
	done chan struct{}
}

var pangoReqPool = sync.Pool{
	New: func() any {
		return &pangoRequest{done: make(chan struct{}, 1)}
	},
}

// pangoWork holds pure Pango/Fontconfig closures and deferred GObject/GskRenderNode
// releases queued from non-GTK threads (primarily the engine goroutine) to run on
// the GTK main thread. Closures in tasks must never re-enter GTK layout, widget
// allocation or event dispatch, so synchronous waits (resize, keyDown, closeEngine)
// can safely drain them without deadlocking.
var pangoWork = struct {
	mu        sync.Mutex
	tasks     []func()
	releases  []pangoRelease
	scheduled bool
	wake      chan struct{}
}{
	wake: make(chan struct{}, 1),
}

// pangoWorkCallback is the G_PRIORITY_HIGH GLib idle callback that drains
// pangoWork on the GTK main thread (both in nsgo.Run and embedded nsgo.NewView).
func pangoWorkCallback(uintptr) int32 {
	drainPangoWork(true)
	return 0 // G_SOURCE_REMOVE
}

// drainPangoWork executes every queued Pango task and deferred release on the
// GTK main thread. Only pangoWorkCallback passes clearScheduled=true so a
// pending high-priority GLib source never gets double-scheduled or lost.
func drainPangoWork(clearScheduled bool) {
	for {
		pangoWork.mu.Lock()
		tasks := pangoWork.tasks
		pangoWork.tasks = nil
		releases := pangoWork.releases
		pangoWork.releases = nil
		if len(tasks) == 0 && len(releases) == 0 {
			if clearScheduled {
				pangoWork.scheduled = false
			}
			pangoWork.mu.Unlock()
			return
		}
		pangoWork.mu.Unlock()
		for _, fn := range tasks {
			fn()
		}
		for _, r := range releases {
			r.free()
		}
	}
}

func (w *window) isTextClosed() bool {
	return w != nil && w.textClosedFlag.Load()
}

// closeText marks w closed for text engine dispatch and unblocks any callers
// waiting in runPango. Call only on the GTK main thread so it is strictly
// ordered with respect to runPango closures executing on the same thread.
func (w *window) closeText() {
	if w == nil {
		return
	}
	w.textClosedFlag.Store(true)
	w.textCloseOnce.Do(func() {
		if w.textClosed != nil {
			close(w.textClosed)
		}
	})
}

// runPango executes fn with exclusive access to Pango/Fontconfig:
//   - Windowless mode (!w.windowed): under headlessPangoMu on the caller's thread.
//   - Windowed mode on the GTK main thread: inline, unless w has closed.
//   - Windowed mode off the GTK main thread: synchronously dispatched to the GTK
//     main thread via pangoWork, unblocking immediately if w closes.
//
// It returns false only when a windowed surface has closed before fn ran.
func (w *window) runPango(fn func()) bool {
	if w == nil || !w.windowed {
		headlessPangoMu.Lock()
		defer headlessPangoMu.Unlock()
		fn()
		return true
	}
	if onGtkThread() {
		if w.isTextClosed() {
			return false
		}
		fn()
		return true
	}
	if w.isTextClosed() {
		return false
	}
	req := pangoReqPool.Get().(*pangoRequest)
	var ran bool
	pangoWork.mu.Lock()
	pangoWork.tasks = append(pangoWork.tasks, func() {
		if !w.isTextClosed() {
			fn()
			ran = true
		}
		req.done <- struct{}{}
	})
	schedule := !pangoWork.scheduled && gIdleAddFull != nil
	if schedule {
		pangoWork.scheduled = true
	}
	pangoWork.mu.Unlock()
	select {
	case pangoWork.wake <- struct{}{}:
	default:
	}
	if schedule {
		gIdleAddFull(gPriorityHigh, cbPangoWork, 0, 0)
	}
	select {
	case <-req.done:
		pangoReqPool.Put(req)
		return ran
	case <-w.textClosed:
		return false
	}
}

// deferRelease frees GObject/GskRenderNode handles safely: inline on the GTK
// main thread (or under headlessPangoMu in windowless mode), and asynchronously
// queued onto pangoWork when called from another thread in windowed mode.
func (w *window) deferRelease(objs ...pangoRelease) {
	if len(objs) == 0 {
		return
	}
	if w == nil || !w.windowed {
		headlessPangoMu.Lock()
		defer headlessPangoMu.Unlock()
		for _, obj := range objs {
			obj.free()
		}
		return
	}
	if onGtkThread() {
		for _, obj := range objs {
			obj.free()
		}
		return
	}
	pangoWork.mu.Lock()
	pangoWork.releases = append(pangoWork.releases, objs...)
	schedule := !pangoWork.scheduled && gIdleAddFull != nil
	if schedule {
		pangoWork.scheduled = true
	}
	pangoWork.mu.Unlock()
	if schedule {
		gIdleAddFull(gPriorityHigh, cbPangoWork, 0, 0)
	}
}
