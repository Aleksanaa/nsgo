package windows

import (
	"fmt"
	"testing"
)

func TestShownToastMapDistinctIDsReleasedOnFinish(t *testing.T) {
	var m shownToastMap
	const count = 100
	releases := make([]int, count)
	entries := make([]*shownToastEntry, count)

	for i := range count {
		idx := i
		e := newShownToastEntry(func() { releases[idx]++ })
		entries[i] = e
		m.put(fmt.Sprintf("msg-%d", i), e)
	}
	if m.len() != count {
		t.Fatalf("shown len = %d, want %d", m.len(), count)
	}

	for i, e := range entries {
		id := fmt.Sprintf("msg-%d", i)
		if !m.finish(id, e) {
			t.Fatalf("finish(%q) = false, want true", id)
		}
		// Duplicate finish (e.g. both Activated and Dismissed) must be a no-op.
		if m.finish(id, e) {
			t.Fatalf("second finish(%q) = true, want false", id)
		}
	}
	if m.len() != 0 {
		t.Fatalf("shown len after dismissing all = %d, want 0", m.len())
	}
	for i, r := range releases {
		if r != 1 {
			t.Fatalf("entry %d released %d times, want 1", i, r)
		}
	}
}

func TestShownToastMapReusedIDDoesNotEvictNewer(t *testing.T) {
	var m shownToastMap
	firstReleased, secondReleased := 0, 0
	first := newShownToastEntry(func() { firstReleased++ })
	second := newShownToastEntry(func() { secondReleased++ })

	m.put("chat-1", first)
	m.put("chat-1", second)

	if firstReleased != 1 {
		t.Fatalf("firstReleased = %d after replace, want 1", firstReleased)
	}
	if secondReleased != 0 || !m.has("chat-1", second) {
		t.Fatalf("second toast not active after replace: secondReleased=%d has=%v", secondReleased, m.has("chat-1", second))
	}

	// Late Dismissed / Failed / Activated from the replaced toast must not evict second.
	if m.finish("chat-1", first) {
		t.Fatal("stale finish(first) returned true, want false")
	}
	if firstReleased != 1 || secondReleased != 0 || !m.has("chat-1", second) {
		t.Fatalf("stale finish corrupted state: firstReleased=%d secondReleased=%d has=%v", firstReleased, secondReleased, m.has("chat-1", second))
	}

	if !m.finish("chat-1", second) {
		t.Fatal("finish(second) = false, want true")
	}
	if secondReleased != 1 || m.len() != 0 {
		t.Fatalf("after second finish: secondReleased=%d len=%d, want 1 and 0", secondReleased, m.len())
	}
}

func TestShownToastMapReentrantFinishBeforePut(t *testing.T) {
	var m shownToastMap
	oldReleased, newReleased := 0, 0
	oldEntry := newShownToastEntry(func() { oldReleased++ })
	newEntry := newShownToastEntry(func() { newReleased++ })

	m.put("chat-1", oldEntry)
	// Callback arrives for newEntry before put runs.
	if m.finish("chat-1", newEntry) {
		t.Fatal("pending finish returned true, want false")
	}
	m.put("chat-1", newEntry)

	if oldReleased != 1 || newReleased != 1 || m.len() != 0 {
		t.Fatalf("re-entrant finish state: oldReleased=%d newReleased=%d len=%d, want 1, 1, 0",
			oldReleased, newReleased, m.len())
	}
}

func TestShownToastMapRemoveAndClear(t *testing.T) {
	var m shownToastMap
	aReleased, bReleased := 0, 0
	a := newShownToastEntry(func() { aReleased++ })
	b := newShownToastEntry(func() { bReleased++ })

	m.put("a", a)
	m.put("b", b)

	m.remove("a")
	if aReleased != 1 || bReleased != 0 || m.len() != 1 {
		t.Fatalf("after remove(a): a=%d b=%d len=%d", aReleased, bReleased, m.len())
	}
	if m.finish("a", a) {
		t.Fatal("finish after remove(a) returned true, want false")
	}

	m.remove("")
	if aReleased != 1 || bReleased != 1 || m.len() != 0 {
		t.Fatalf("after remove(all): a=%d b=%d len=%d", aReleased, bReleased, m.len())
	}
}
