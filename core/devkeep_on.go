//go:build nsgodev

package core

import (
	"encoding"
	"encoding/json"
	"reflect"
	"strconv"
	"strings"
	"sync"

	"github.com/nsgo-dev/nsgo/internal/devtools"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

type devKeepState struct {
	hasGraph bool
	graphID  int
	navUsed  map[string]map[int]struct{}
	winUsed  map[string]map[int]struct{}
}

var (
	devKeepGraphMu   sync.Mutex
	devKeepGraphGen  uint64
	devKeepGraphUsed map[int]struct{}
)

// devKeepGraphID returns this graph's lowest free process-wide dev-state graph
// index for the current state snapshot generation, releasing it when the root
// scope is disposed. Two live graphs in one process always get distinct IDs;
// across restarts (new process or devtools.LoadState) IDs start cleanly from 0.
func (rt *runtime) devKeepGraphID() int {
	if rt.devKeep.hasGraph {
		return rt.devKeep.graphID
	}
	gen := devtools.StateGeneration()
	devKeepGraphMu.Lock()
	if devKeepGraphGen != gen {
		devKeepGraphGen = gen
		devKeepGraphUsed = nil
	}
	if devKeepGraphUsed == nil {
		devKeepGraphUsed = map[int]struct{}{}
	}
	id := 0
	for {
		if _, busy := devKeepGraphUsed[id]; !busy {
			devKeepGraphUsed[id] = struct{}{}
			break
		}
		id++
	}
	devKeepGraphMu.Unlock()
	rt.devKeep.hasGraph = true
	rt.devKeep.graphID = id
	if rt.root != nil {
		rt.root.addCleanup(func() {
			devKeepGraphMu.Lock()
			if devKeepGraphGen == gen {
				delete(devKeepGraphUsed, id)
			}
			devKeepGraphMu.Unlock()
		})
	}
	return id
}

func allocDevSlot(used *map[string]map[int]struct{}, base string) int {
	if *used == nil {
		*used = map[string]map[int]struct{}{}
	}
	slots := (*used)[base]
	if slots == nil {
		slots = map[int]struct{}{}
		(*used)[base] = slots
	}
	for i := 0; ; i++ {
		if _, busy := slots[i]; !busy {
			slots[i] = struct{}{}
			return i
		}
	}
}

func freeDevSlot(used map[string]map[int]struct{}, base string, slot int) {
	slots := used[base]
	if slots == nil {
		return
	}
	delete(slots, slot)
	if len(slots) == 0 {
		delete(used, base)
	}
}

type devWindowSnapshot struct {
	Frame      WindowFrame `json:"frame"`
	Maximized  bool        `json:"maximized,omitempty"`
	FullScreen bool        `json:"fullScreen,omitempty"`
}

type devWindowTrack struct {
	key  string
	base string
	slot int
	main bool
	last devWindowSnapshot
}

func devMainWindowKey(graphID int) string {
	return "nsgo:win:g" + strconv.Itoa(graphID) + ":main"
}

// restoreDevWindowState restores a secondary window's last regular frame,
// maximized and full-screen flags from /_nsgo/state when a dev state writer is
// active. Main windows keep their platform pre-layout frame file while still
// recording a primary snapshot under nsgo:win:g<id>:main.
func (rt *runtime) restoreDevWindowState(opts *WindowOptions, main bool) (devWindowTrack, devWindowSnapshot) {
	if !devtools.WindowStateEnabled() {
		return devWindowTrack{}, devWindowSnapshot{}
	}
	g := rt.devKeepGraphID()
	prefix := "nsgo:win:g" + strconv.Itoa(g) + ":"
	if main {
		return devWindowTrack{key: devMainWindowKey(g), main: true}, devWindowSnapshot{}
	}
	var track devWindowTrack
	if opts.Key != "" {
		track.key = prefix + "key:" + opts.Key
	} else {
		base := "idx"
		if opts.Title != "" {
			base = "title:" + opts.Title
		}
		slot := allocDevSlot(&rt.devKeep.winUsed, base)
		track.base = base
		track.slot = slot
		track.key = prefix + base + "#" + strconv.Itoa(slot)
	}
	raw, ok := devtools.ReadState(track.key)
	if !ok {
		return track, devWindowSnapshot{}
	}
	var saved devWindowSnapshot
	if json.Unmarshal(raw, &saved) != nil || saved.Frame.Width <= 0 || saved.Frame.Height <= 0 {
		return track, devWindowSnapshot{}
	}
	if saved.Frame.Move {
		opts.Frame = saved.Frame
	}
	opts.Width, opts.Height = saved.Frame.Width, saved.Frame.Height
	if saved.Maximized && !opts.Constraints.NoMaximize {
		opts.Maximized = true
	}
	return track, saved
}

func (w *Window) attachDevWindowState(track devWindowTrack, saved devWindowSnapshot, hidden bool) {
	if w == nil || track.key == "" {
		return
	}
	w.devState = track
	w.devState.last = saved
	if saved.FullScreen && !hidden && !track.main {
		w.command(driver.WindowCommand{Action: driver.WindowSetFullScreen, On: true})
	}
}

func (w *Window) releaseDevWindowState() {
	if w == nil || w.devState.base == "" {
		return
	}
	rt := w.t.rt
	key := w.devState.key
	freeDevSlot(rt.devKeep.winUsed, w.devState.base, w.devState.slot)
	w.devState.base = ""
	w.devState.key = ""
	if !rt.disposing {
		devtools.DeleteState(key)
	}
}

func (t *Tree) recordDevWindowState(env Environment) {
	if !devtools.WindowStateEnabled() || t == nil || t.window == nil || t.window.kind != driver.SurfaceWindow {
		return
	}
	w := t.window
	if w.devState.key == "" {
		if t.id == 0 || w == t.rt.main {
			w.devState.key = devMainWindowKey(t.rt.devKeepGraphID())
			w.devState.main = true
		} else {
			return
		}
	}
	if env.Minimized {
		return
	}
	next := w.devState.last
	next.Maximized = env.Maximized
	next.FullScreen = env.FullScreen
	if ((!env.FullScreen && !env.Maximized) || next.Frame.Width <= 0 || next.Frame.Height <= 0) && env.WindowFrame.Width > 0 && env.WindowFrame.Height > 0 {
		next.Frame = env.WindowFrame
	}
	if next.Frame.Width <= 0 || next.Frame.Height <= 0 || next == w.devState.last {
		return
	}
	w.devState.last = next
	if raw, err := json.Marshal(next); err == nil {
		devtools.WriteState(w.devState.key, raw)
	}
}

var (
	jsonMarshalerType   = reflect.TypeFor[json.Marshaler]()
	jsonUnmarshalerType = reflect.TypeFor[json.Unmarshaler]()
	textMarshalerType   = reflect.TypeFor[encoding.TextMarshaler]()
	textUnmarshalerType = reflect.TypeFor[encoding.TextUnmarshaler]()
)

// DevKeep preserves sig's value across nsgo dev restarts under key as JSON.
// When a previous run in the same dev session saved a value under key that
// decodes into T, DevKeep restores it immediately; subsequent writes to sig
// are saved while cx is live. Values that cannot encode or decode as JSON are
// ignored. Release builds compile DevKeep out.
func DevKeep[T any](cx *Scope, key string, sig *Signal[T]) {
	if sig == nil {
		return
	}
	DevKeepFunc(cx, key, sig.Get, sig.Set)
}

// DevKeepFunc preserves state across nsgo dev restarts under key as JSON.
// When a previous run in the same dev session saved a value under key that
// decodes into T, restore is called immediately with it. An effect on cx
// tracks read and saves each encoded value while cx is live. Values that
// cannot encode or decode as JSON are ignored. Release builds compile
// DevKeepFunc out.
func DevKeepFunc[T any](cx *Scope, key string, read func() T, restore func(T)) {
	if cx == nil || cx.Disposed() || key == "" || read == nil {
		return
	}
	if restore != nil {
		if raw, ok := devtools.ReadState(key); ok {
			var v T
			if json.Unmarshal(raw, &v) == nil {
				restore(v)
			}
		}
	}
	cx.Effect(func() {
		v := read()
		raw, err := json.Marshal(v)
		if err != nil {
			return
		}
		devtools.WriteState(key, raw)
	})
}

// DevKeepNav is base.NewNav's dev-restart stack persistence. It skips route
// types that cannot safely round-trip through JSON (such as interfaces,
// functions, channels, or structs with only unexported fields). Release builds
// compile DevKeepNav out.
func DevKeepNav[R any](cx *Scope, read func() []R, restore func([]R)) {
	if cx == nil || cx.Disposed() || read == nil {
		return
	}
	t := reflect.TypeFor[R]()
	if !canKeepNavType(t, map[reflect.Type]bool{}) {
		return
	}
	typeName := t.String()
	if t.PkgPath() != "" && t.Name() != "" {
		typeName = t.PkgPath() + "." + t.Name()
	}
	rt := cx.rt
	g := rt.devKeepGraphID()
	slot := allocDevSlot(&rt.devKeep.navUsed, typeName)
	key := "nsgo:nav:g" + strconv.Itoa(g) + ":" + typeName + "#" + strconv.Itoa(slot)
	cx.addCleanup(func() {
		freeDevSlot(rt.devKeep.navUsed, typeName, slot)
		if !rt.disposing {
			devtools.DeleteState(key)
		}
	})
	DevKeepFunc(cx, key, read, restore)
}

func canKeepNavType(t reflect.Type, seen map[reflect.Type]bool) bool {
	if t == nil {
		return false
	}
	if seen[t] {
		return true
	}
	ptr := reflect.PointerTo(t)
	if (t.Implements(jsonMarshalerType) || ptr.Implements(jsonMarshalerType)) && ptr.Implements(jsonUnmarshalerType) {
		return true
	}
	if (t.Implements(textMarshalerType) || ptr.Implements(textMarshalerType)) && ptr.Implements(textUnmarshalerType) {
		return true
	}
	switch t.Kind() {
	case reflect.Bool,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
		reflect.Float32, reflect.Float64,
		reflect.String:
		return true
	case reflect.Pointer, reflect.Slice, reflect.Array:
		seen[t] = true
		return canKeepNavType(t.Elem(), seen)
	case reflect.Map:
		seen[t] = true
		k := t.Key()
		kptr := reflect.PointerTo(k)
		keyOK := k.Kind() == reflect.String ||
			(k.Kind() >= reflect.Int && k.Kind() <= reflect.Uintptr) ||
			((k.Implements(textMarshalerType) || kptr.Implements(textMarshalerType)) && kptr.Implements(textUnmarshalerType))
		return keyOK && canKeepNavType(t.Elem(), seen)
	case reflect.Struct:
		seen[t] = true
		if t.NumField() == 0 {
			return true
		}
		exported := 0
		for f := range t.Fields() {
			if !f.IsExported() {
				continue
			}
			tag := f.Tag.Get("json")
			if tag == "-" {
				continue
			}
			if name, _, _ := strings.Cut(tag, ","); name == "-" && tag == "-" {
				continue
			}
			exported++
			if !canKeepNavType(f.Type, seen) {
				return false
			}
		}
		return exported > 0
	default:
		return false
	}
}
