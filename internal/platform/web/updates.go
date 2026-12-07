//go:build js && wasm

package web

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
	"syscall/js"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// A release compares its immutable file descriptor with the current nsgo.json. Reloading fetches the new index without forcing a waiting offline worker to activate underneath other live pages of the preceding release.
type webUpdates struct {
	app           string
	current       []byte
	version       string
	url           string
	ready, closed bool
	blocked       bool
	abort         js.Value
	last          time.Time
	pending       []uint32
	checking      bool
}

func webRelease(text string) (canonical []byte, version string, err error) {
	v, ok := jsParseJSON(text)
	if !ok || v.Type() != js.TypeObject || v.IsNull() || js.Global().Get("Array").Call("isArray", v).Bool() {
		return nil, "", fmt.Errorf("invalid NSGo release descriptor")
	}
	rel := v.Get("release")
	wasm := v.Get("wasm")
	if rel.Type() != js.TypeBoolean || !rel.Bool() || wasm.Type() != js.TypeString || wasm.String() == "" {
		return nil, "", fmt.Errorf("not a published NSGo release descriptor")
	}
	if ver := v.Get("version"); ver.Type() == js.TypeString {
		version = ver.String()
	}
	var b strings.Builder
	writeCanonicalJS(&b, v)
	return []byte(b.String()), version, nil
}

func writeCanonicalJS(b *strings.Builder, v js.Value) {
	jsonObj := js.Global().Get("JSON")
	switch v.Type() {
	case js.TypeObject:
		if v.IsNull() {
			b.WriteString("null")
			return
		}
		if js.Global().Get("Array").Call("isArray", v).Bool() {
			b.WriteByte('[')
			n := v.Length()
			for i := range n {
				if i > 0 {
					b.WriteByte(',')
				}
				writeCanonicalJS(b, v.Index(i))
			}
			b.WriteByte(']')
			return
		}
		keysVal := js.Global().Get("Object").Call("keys", v)
		keys := make([]string, keysVal.Length())
		for i := range keys {
			keys[i] = keysVal.Index(i).String()
		}
		slices.Sort(keys)
		b.WriteByte('{')
		first := true
		for _, k := range keys {
			fv := v.Get(k)
			if fv.Type() == js.TypeUndefined || fv.Type() == js.TypeFunction || fv.Type() == js.TypeSymbol {
				continue
			}
			if !first {
				b.WriteByte(',')
			}
			first = false
			b.WriteString(jsonObj.Call("stringify", k).String())
			b.WriteByte(':')
			writeCanonicalJS(b, fv)
		}
		b.WriteByte('}')
	default:
		b.WriteString(jsonObj.Call("stringify", v).String())
	}
}

func (s *surface) initUpdates(opts Options) driver.UpdaterState {
	if opts.Mount != "" || opts.Host != "" {
		return driver.UpdaterState{NativePreferences: true}
	}
	data, version, err := webRelease(opts.UpdateConfig)
	if err != nil {
		return driver.UpdaterState{NativePreferences: true}
	}
	base := resourceBase
	if base == "" {
		base = s.doc.Get("baseURI").String()
	}
	s.updates = webUpdates{app: opts.Name, current: data, version: version, url: js.Global().Get("URL").New("nsgo.json", base).Get("href").String()}
	if parsed, ok := jsParseJSON(string(data)); ok && parsed.Type() == js.TypeObject && !parsed.IsNull() {
		if ch := parsed.Get("updateChannel"); ch.Type() == js.TypeString {
			s.updates.blocked = ch.String() == "none" || ch.String() == "steam"
		}
	}
	return s.updateState()
}

func (s *surface) updateState() driver.UpdaterState {
	managed := driver.UpdateManagedUnavailable
	if s.updates.current != nil {
		managed = driver.UpdateManagedSelf
	}
	if s.updates.blocked {
		managed = driver.UpdateManagedChannel
	}
	return driver.UpdaterState{Managed: managed, NativePreferences: true, LastCheck: s.updates.last}
}

func (s *surface) checkForUpdates(it *driver.MountItem) {
	if s.updates.closed {
		return
	}
	if it.UpdatePreference() != nil {
		state := s.updateState()
		s.engine.Dispatch(driver.Event{Kind: driver.EventUpdate, Data: &state})
		return
	}
	id := it.Count
	u := driver.Update{App: s.updates.app, Current: s.updates.version, Managed: s.updateState().Managed}
	if s.updates.blocked {
		s.engine.Dispatch(driver.Event{Kind: driver.EventUpdate, Count: id, Data: &u})
		return
	}
	if s.updates.current == nil {
		u.Err = "updates: this page has no standalone release descriptor"
		s.engine.Dispatch(driver.Event{Kind: driver.EventUpdate, Count: id, Data: &u})
		return
	}
	s.updates.pending = append(s.updates.pending, id)
	if s.updates.checking {
		return
	}
	s.updates.checking = true
	go func() {
		controller := js.Global().Get("AbortController").New()
		s.updates.abort = controller
		timer := time.AfterFunc(30*time.Second, func() { controller.Call("abort") })
		defer timer.Stop()
		finish := func(err error) {
			s.updates.checking = false
			ids := s.updates.pending
			s.updates.pending = nil
			s.updates.abort = js.Undefined()
			if s.updates.closed {
				return
			}
			if err != nil {
				u.Err = "updates: " + err.Error()
			}
			s.updates.last = time.Now()
			state := s.updateState()
			state.Available = u.Version
			s.engine.Dispatch(driver.Event{Kind: driver.EventUpdate, Data: &state})
			for _, id := range ids {
				s.engine.Dispatch(driver.Event{Kind: driver.EventUpdate, Count: id, Data: &u})
			}
		}
		defer func() {
			if r := recover(); r != nil {
				finish(fmt.Errorf("release check failed: %v", r))
			}
		}()
		response, err := await(js.Global().Call("fetch", s.updates.url, map[string]any{"cache": "no-store", "signal": controller.Get("signal")}))
		if err != nil {
			finish(err)
			return
		}
		if !response.Get("ok").Truthy() {
			finish(fmt.Errorf("release descriptor returned HTTP %d", response.Get("status").Int()))
			return
		}
		body, err := await(response.Call("text"))
		if err != nil {
			finish(err)
			return
		}
		text := body.String()
		if len(text) > 1<<20 {
			finish(fmt.Errorf("release descriptor is too large"))
			return
		}
		latest, version, err := webRelease(text)
		if err != nil {
			finish(err)
			return
		}
		s.updates.ready = !bytes.Equal(latest, s.updates.current)
		if s.updates.ready {
			u.Restart, u.Version = true, version
		}
		finish(nil)
	}()
}

func (s *surface) restartUpdatedPage() {
	if s.updates.ready && !s.updates.closed {
		reloadWebPage()
	}
}

var reloadWebPage = func() { js.Global().Get("location").Call("reload") }

func (s *surface) closeUpdates() {
	s.updates.closed = true
	if s.updates.abort.Truthy() {
		s.updates.abort.Call("abort")
	}
}
