//go:build darwin

package widget

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

// On iOS, ActivityKit starts, updates and ends activities through the
// functions of the bundle's NSGoWidgetKit (widgets/Activities.swift),
// whose attributes, NSGoActivityAttributes, the widget extension shares:
// a kind, an ID and a content-state of JSON, which the extension draws as
// it draws timelines, its images in the activity's directory of the app
// group's container (activityDir). The library hears presses of buttons
// as LiveActivityIntents, which iOS runs in the app's process, and push
// tokens, and calls back with them (listen).

var kitFns struct {
	once sync.Once
	err  error

	start   func(kind, id, state string, push int32) uintptr
	update  func(id, state, alert string) uintptr
	end     func(id, state string, final int32, dismissal int32, at float64) uintptr
	list    func() uintptr
	enabled func() int32
	free    func(p uintptr)
}

// The events nsgo_activity_listen's callback reports.
const (
	eventPress = 1 + iota
	eventToken
	eventStartToken
)

func activityKit() error {
	kitFns.once.Do(func() {
		if runtime.GOOS != "ios" {
			kitFns.err = ErrActivitiesUnsupported
			return
		}
		load()
		if !native.activities {
			kitFns.err = ErrNoActivities
			return
		}
		lib, err := kit()
		if err != nil {
			kitFns.err = err
			return
		}
		defer func() {
			if r := recover(); r != nil {
				kitFns.err = errors.New("widget: the app's NSGoWidgetKit has no Live Activities: build it again")
			}
		}()
		purego.RegisterLibFunc(&kitFns.start, lib, "nsgo_activity_start")
		purego.RegisterLibFunc(&kitFns.update, lib, "nsgo_activity_update")
		purego.RegisterLibFunc(&kitFns.end, lib, "nsgo_activity_end")
		purego.RegisterLibFunc(&kitFns.list, lib, "nsgo_activity_list")
		purego.RegisterLibFunc(&kitFns.enabled, lib, "nsgo_activity_enabled")
		purego.RegisterLibFunc(&kitFns.free, lib, "nsgo_free")
		if kitFns.enabled() < 0 {
			kitFns.err = ErrActivitiesUnsupported
		}
	})
	return kitFns.err
}

// answer copies and frees a string the library returned, "" for none.
func answer(p uintptr) string {
	if p == 0 {
		return ""
	}
	s := cString(p)
	kitFns.free(p)
	return s
}

func cString(p uintptr) string {
	if p == 0 {
		return ""
	}
	ptr := *(**byte)(unsafe.Pointer(&p))
	n := 0
	for *(*byte)(unsafe.Add(unsafe.Pointer(ptr), n)) != 0 {
		n++
	}
	return string(unsafe.Slice(ptr, n))
}

// failure turns the library's error, as it names it, into Go's.
func failure(msg string) error {
	switch msg {
	case "":
		return nil
	case "ended":
		return ErrActivityEnded
	}
	return errors.New("widget: " + msg)
}

// activityDir is where an activity's images are, in the app group's
// container beside the timelines; kinds of widgets cannot start with '.'.
func activityDir(id string) (string, error) {
	dir, err := containerDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, ".activities", id), nil
}

// activityImageStore tracks each running activity's last committed image set
// so subsequent updates prune images older than the current and immediately
// previous states.
type activityImageStore struct {
	mu    sync.Mutex
	shown map[string]map[string]struct{}
}

var activityImages activityImageStore

func imageNames(images map[string][]byte) map[string]struct{} {
	if len(images) == 0 {
		return nil
	}
	names := make(map[string]struct{}, len(images))
	for name := range images {
		names[name] = struct{}{}
	}
	return names
}

func (s *activityImageStore) commitStart(id string, images map[string][]byte) {
	s.mu.Lock()
	if s.shown == nil {
		s.shown = map[string]map[string]struct{}{}
	}
	s.shown[id] = imageNames(images)
	s.mu.Unlock()
}

// commitUpdate records the new state's images for id and prunes dir down to
// the union of the current and immediately previous states' images. Callers
// hold lockDir(dir). When no previous state is known (for example, the first
// update after an app relaunch), existing images stay until the next update
// so the state currently shown never loses its files mid-transition.
func (s *activityImageStore) commitUpdate(id, dir string, images map[string][]byte) error {
	next := imageNames(images)
	s.mu.Lock()
	if s.shown == nil {
		s.shown = map[string]map[string]struct{}{}
	}
	prev, known := s.shown[id]
	s.shown[id] = next
	s.mu.Unlock()
	if !known {
		return nil
	}
	return pruneImages(dir, mergeImageNames(next, prev))
}

// commitEnd cleans up id's directory after ActivityKit ends it. Callers hold
// lockDir(dir). Immediate dismissal removes the directory; otherwise a final
// state prunes images older than itself and the previous state.
func (s *activityImageStore) commitEnd(id, dir string, images map[string][]byte, hasFinal, dismissNow bool) error {
	s.mu.Lock()
	prev, known := s.shown[id]
	delete(s.shown, id)
	s.mu.Unlock()
	if dismissNow {
		return os.RemoveAll(dir)
	}
	if hasFinal && known {
		return pruneImages(dir, mergeImageNames(imageNames(images), prev))
	}
	return nil
}

func (s *activityImageStore) forget(id string) {
	s.mu.Lock()
	delete(s.shown, id)
	s.mu.Unlock()
}

func mergeImageNames(a, b map[string]struct{}) map[string]struct{} {
	keep := make(map[string]struct{}, len(a)+len(b))
	for name := range a {
		keep[name] = struct{}{}
	}
	for name := range b {
		keep[name] = struct{}{}
	}
	return keep
}

// writeActivityDir encodes c and writes its images into dir. Callers hold
// lockDir(dir).
func writeActivityDir(dir string, c ActivityContent) (string, map[string][]byte, error) {
	st, images, err := encodeActivity(c)
	if err != nil {
		return "", nil, err
	}
	if err := writeImages(dir, images); err != nil {
		return "", nil, err
	}
	// The state shown before stays until the new one shows; its images go
	// with the next update via activityImages.commitUpdate.
	return string(st), images, nil
}

func startActivity(a *Activity, c ActivityContent, o ActivityOptions) error {
	if err := activityKit(); err != nil {
		return err
	}
	if kitFns.enabled() == 0 {
		return ErrActivitiesDisabled
	}
	pruneActivities()
	dir, err := activityDir(a.id)
	if err != nil {
		return err
	}
	unlock := lockDir(dir)
	defer unlock()
	st, images, err := writeActivityDir(dir, c)
	if err != nil {
		return err
	}
	var push int32
	if o.Push {
		push = 1
		listen()
	}
	if err := failure(answer(kitFns.start(a.kind, a.id, st, push))); err != nil {
		os.RemoveAll(dir)
		return err
	}
	activityImages.commitStart(a.id, images)
	return nil
}

func updateActivity(a *Activity, c ActivityContent, alert *activityAlert) error {
	if err := activityKit(); err != nil {
		return err
	}
	dir, err := activityDir(a.id)
	if err != nil {
		return err
	}
	unlock := lockDir(dir)
	defer unlock()
	st, images, err := writeActivityDir(dir, c)
	if err != nil {
		return err
	}
	var al string
	if alert != nil {
		b, _ := json.Marshal(alert)
		al = string(b)
	}
	if err := failure(answer(kitFns.update(a.id, st, al))); err != nil {
		if errors.Is(err, ErrActivityEnded) {
			activityImages.forget(a.id)
		}
		return err
	}
	_ = activityImages.commitUpdate(a.id, dir, images)
	return nil
}

func endActivity(a *Activity, final *ActivityContent, d Dismissal) error {
	if err := activityKit(); err != nil {
		return err
	}
	dir, err := activityDir(a.id)
	if err != nil {
		return err
	}
	unlock := lockDir(dir)
	defer unlock()
	var (
		st     string
		images map[string][]byte
		has    int32
	)
	if final != nil {
		if st, images, err = writeActivityDir(dir, *final); err != nil {
			return err
		}
		has = 1
	}
	var policy int32
	var at float64
	switch {
	case d.now:
		policy = 1
	case !d.at.IsZero():
		policy, at = 2, float64(d.at.UnixNano())/1e9
	}
	if err := failure(answer(kitFns.end(a.id, st, has, policy, at))); err != nil {
		if errors.Is(err, ErrActivityEnded) {
			activityImages.forget(a.id)
		}
		return err
	}
	_ = activityImages.commitEnd(a.id, dir, images, final != nil, d.now)
	return nil
}

// listed are the activities nsgo_activity_list reports.
type listed struct {
	ID   string `json:"id"`
	Kind string `json:"kind"`
}

func list() []listed {
	if activityKit() != nil {
		return nil
	}
	var out []listed
	json.Unmarshal([]byte(answer(kitFns.list())), &out)
	return out
}

func runningActivities() []*Activity {
	var out []*Activity
	for _, l := range list() {
		out = append(out, &Activity{id: l.ID, kind: l.Kind})
	}
	return out
}

// pruneActivities removes the directories of activities that ended.
func pruneActivities() {
	dir, err := activityDir("")
	if err != nil {
		return
	}
	files, _ := os.ReadDir(dir)
	running := list()
	for _, f := range files {
		if !slices.ContainsFunc(running, func(l listed) bool { return l.ID == f.Name() }) {
			sub := filepath.Join(dir, f.Name())
			unlock := lockDir(sub)
			os.RemoveAll(sub)
			activityImages.forget(f.Name())
			unlock()
		}
	}
}

func activitiesEnabled() bool { return activityKit() == nil && kitFns.enabled() > 0 }

// activityByID returns the running activity id, or one of an unknown kind.
func activityByID(id string) *Activity {
	if id == "" {
		return nil
	}
	for _, l := range list() {
		if l.ID == id {
			return &Activity{id: l.ID, kind: l.Kind}
		}
	}
	return &Activity{id: id}
}
