//go:build linux && !android

package linux

import (
	"os"
	"strconv"
	"sync"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

var (
	webkitFilterStoreNew        func(path *byte) uintptr
	webkitFilterStoreSave       func(store uintptr, id *byte, source, cancellable, callback, data uintptr)
	webkitFilterStoreSaveFinish func(store, result, gerr uintptr) uintptr
	webkitFilterStoreRemove     func(store uintptr, id *byte, cancellable, callback, data uintptr)
	webkitContentAddFilter      func(content, filter uintptr)
	webkitFilterUnref           func(filter uintptr)
)

var (
	// filterStore keeps the filters it compiles in a directory of the process's own, from which each is removed once its page holds it.
	filterStore = sync.OnceValue(func() uintptr {
		dir, err := os.MkdirTemp("", "nsgo-webkit-filters-")
		if err != nil {
			return 0
		}
		return webkitFilterStoreNew(cstr(dir))
	})
	filters int
)

// restrictSubresources compiles p into a WebKitUserContentFilter, WebKit's content rules, and adds it to the page's content manager, holding back the page's load until then. WebKit blocks the loads it refuses in its web process, as they start. A filter that does not compile loads nothing and reports an error, rather than letting the page load everything.
func (w *window) restrictSubresources(v *view, p *driver.WebSubresources) {
	wv := v.web
	store := filterStore()
	fail := func(message string) {
		w.report(v, driver.Event{Kind: driver.EventError, ID: v.id, Text: "nsgo: the web view's subresource rules do not compile: " + message})
	}
	wv.ruling = true
	if store == 0 {
		fail("no directory to compile them in")
		return
	}
	filters++
	id := "nsgo-subresources-" + strconv.Itoa(filters)
	rules := p.ContentRules()
	source := gBytesNew(unsafe.Pointer(unsafe.StringData(rules)), uintptr(len(rules)))
	widget := wv.widget
	webkitFilterStoreSave(store, cstr(id), source, 0, cbAsync, async(func(_, result uintptr) {
		var gerr uintptr
		filter := webkitFilterStoreSaveFinish(store, result, uintptr(unsafe.Pointer(&gerr)))
		webkitFilterStoreRemove(store, cstr(id), 0, 0, 0)
		pw, pv := webPageOf(widget)
		if pv != v {
			if filter != 0 {
				webkitFilterUnref(filter)
			}
			if gerr != 0 {
				gErrorFree(gerr)
			}
			return
		}
		if filter == 0 {
			message := "WebKit gave no reason"
			if gerr != 0 {
				message = gErrorMessage(gerr)
				gErrorFree(gerr)
			}
			fail(message)
			return
		}
		webkitContentAddFilter(wv.content, filter)
		webkitFilterUnref(filter)
		wv.ruling = false
		if wv.pending {
			pw.loadWeb(pv)
		}
	}))
	gBytesUnref(source)
}
