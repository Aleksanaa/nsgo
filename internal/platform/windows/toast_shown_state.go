package windows

type shownToastPhase uint8

const (
	shownToastPending shownToastPhase = iota
	shownToastActive
	shownToastReleased
)

// shownToastEntry tracks a single shown toast on the main thread so Activated,
// Dismissed, Failed, replacement, and Close can never double-release its COM
// object or let an older toast evict a newer toast that reused the same ID.
type shownToastEntry struct {
	phase     shownToastPhase
	dismissed bool
	onRelease func()
}

func newShownToastEntry(onRelease func()) *shownToastEntry {
	return &shownToastEntry{phase: shownToastPending, onRelease: onRelease}
}

func (e *shownToastEntry) release() {
	if e == nil || e.phase == shownToastReleased {
		return
	}
	e.phase = shownToastReleased
	fn := e.onRelease
	e.onRelease = nil
	if fn != nil {
		fn()
	}
}

// shownToastMap holds the toasts currently showing, keyed by the app's
// notification ID. Only the main thread accesses it.
type shownToastMap struct {
	byID map[string]*shownToastEntry
}

func (m *shownToastMap) len() int {
	return len(m.byID)
}

func (m *shownToastMap) has(id string, entry *shownToastEntry) bool {
	return entry != nil && m.byID[id] == entry
}

// put records entry as the active toast for id after Show succeeds, releasing
// any previous toast with the same id. If a lifecycle callback already arrived
// for entry while Show was running, entry is released immediately instead of
// being retained.
func (m *shownToastMap) put(id string, entry *shownToastEntry) {
	if old := m.byID[id]; old != nil {
		delete(m.byID, id)
		old.release()
	}
	if entry == nil {
		return
	}
	if entry.phase == shownToastReleased || entry.dismissed {
		entry.release()
		return
	}
	entry.phase = shownToastActive
	if m.byID == nil {
		m.byID = map[string]*shownToastEntry{}
	}
	m.byID[id] = entry
}

// finish removes and releases entry for id if it is still the active toast for
// that id. If entry is still pending (Show has not returned yet), it marks
// entry dismissed so put releases it immediately.
func (m *shownToastMap) finish(id string, entry *shownToastEntry) bool {
	if entry == nil || entry.phase == shownToastReleased {
		return false
	}
	if entry.phase == shownToastPending {
		entry.dismissed = true
		return false
	}
	if m.byID[id] != entry {
		return false
	}
	delete(m.byID, id)
	entry.release()
	return true
}

// remove deletes and releases the active toast for id, or all active toasts
// when id is empty.
func (m *shownToastMap) remove(id string) {
	if id == "" {
		for k, old := range m.byID {
			delete(m.byID, k)
			old.release()
		}
		return
	}
	if old := m.byID[id]; old != nil {
		delete(m.byID, id)
		old.release()
	}
}
