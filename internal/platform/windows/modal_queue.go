package windows

import "sync"

type modalDialogEntry[Owner comparable] struct {
	owner    Owner
	run      func()
	onCancel func()
}

// modalDialogQueue serializes modal file dialogs on a single UI thread across
// all windows belonging to that thread. Callers invoke its methods on that UI
// thread.
type modalDialogQueue[Owner comparable] struct {
	running        bool
	activeOwner    Owner
	hasScheduled   bool
	scheduledOwner Owner
	pending        []modalDialogEntry[Owner]
}

// enqueue appends a dialog request for owner to the thread queue. If owner is
// already not alive, it invokes onCancel (if non-nil) and returns (zero, false).
// When the queue is idle and no wake message is already scheduled, it returns
// (wakeOwner, true) so the caller posts a wake message to wakeOwner.
func (q *modalDialogQueue[Owner]) enqueue(owner Owner, alive func(Owner) bool, run, onCancel func()) (Owner, bool) {
	var zero Owner
	if alive != nil && !alive(owner) {
		if onCancel != nil {
			onCancel()
		}
		return zero, false
	}
	q.pending = append(q.pending, modalDialogEntry[Owner]{
		owner:    owner,
		run:      run,
		onCancel: onCancel,
	})
	if q.running || q.hasScheduled {
		return zero, false
	}
	return q.scheduleNext(alive)
}

// runNext runs the next live queued dialog on the UI thread without allowing
// re-entrant nesting. When the active dialog unwinds (including on panic or
// runtime.Goexit), it schedules the next live queued dialog and invokes
// wake(nextOwner) if one remains. It reports whether a dialog ran.
func (q *modalDialogQueue[Owner]) runNext(alive func(Owner) bool, wake func(Owner)) bool {
	if q.running {
		return false
	}
	var zero Owner
	q.hasScheduled = false
	q.scheduledOwner = zero

	var entry modalDialogEntry[Owner]
	var cancelled []func()
	found := false
	for len(q.pending) > 0 {
		next := q.pending[0]
		q.pending[0] = modalDialogEntry[Owner]{}
		q.pending = q.pending[1:]
		if alive != nil && !alive(next.owner) {
			if next.onCancel != nil {
				cancelled = append(cancelled, next.onCancel)
			}
			continue
		}
		entry = next
		found = true
		break
	}
	if len(q.pending) == 0 {
		q.pending = nil
	}
	if !found {
		for _, fn := range cancelled {
			fn()
		}
		return false
	}

	q.running = true
	q.activeOwner = entry.owner
	defer func() {
		q.running = false
		q.activeOwner = zero
		if nextOwner, ok := q.scheduleNext(alive); ok && wake != nil {
			wake(nextOwner)
		}
	}()
	for _, fn := range cancelled {
		fn()
	}
	if alive != nil && !alive(entry.owner) {
		if entry.onCancel != nil {
			entry.onCancel()
		}
		return false
	}
	if entry.run != nil {
		entry.run()
	}
	return true
}

// cancelOwner drops all queued dialogs belonging to owner and invokes their
// onCancel callbacks. If owner was the scheduled wake target while idle, it
// promotes the next live queued owner and returns (wakeOwner, true).
func (q *modalDialogQueue[Owner]) cancelOwner(owner Owner, alive func(Owner) bool) (Owner, bool) {
	var zero Owner
	var cancelled []func()
	kept := q.pending[:0]
	for i := range q.pending {
		entry := q.pending[i]
		q.pending[i] = modalDialogEntry[Owner]{}
		if entry.owner == owner {
			if entry.onCancel != nil {
				cancelled = append(cancelled, entry.onCancel)
			}
			continue
		}
		kept = append(kept, entry)
	}
	if len(kept) == 0 {
		q.pending = nil
	} else {
		q.pending = kept
	}

	var wakeOwner Owner
	wake := false
	if !q.running && q.hasScheduled && q.scheduledOwner == owner {
		q.hasScheduled = false
		q.scheduledOwner = zero
		wakeOwner, wake = q.scheduleNext(alive)
	}
	for _, fn := range cancelled {
		fn()
	}
	return wakeOwner, wake
}

// shutdown drops all queued dialogs and invokes their onCancel callbacks.
func (q *modalDialogQueue[Owner]) shutdown() {
	var zero Owner
	entries := q.pending
	q.pending = nil
	q.hasScheduled = false
	q.scheduledOwner = zero
	for i := range entries {
		if entries[i].onCancel != nil {
			entries[i].onCancel()
		}
	}
}

// scheduleNext drops any dead leading entries and marks the next live entry's
// owner as scheduled for a wake message.
func (q *modalDialogQueue[Owner]) scheduleNext(alive func(Owner) bool) (Owner, bool) {
	var zero Owner
	if q.running || q.hasScheduled {
		return zero, false
	}
	var cancelled []func()
	var wakeOwner Owner
	wake := false
	for len(q.pending) > 0 {
		if alive == nil || alive(q.pending[0].owner) {
			q.hasScheduled = true
			q.scheduledOwner = q.pending[0].owner
			wakeOwner, wake = q.scheduledOwner, true
			break
		}
		dead := q.pending[0]
		q.pending[0] = modalDialogEntry[Owner]{}
		q.pending = q.pending[1:]
		if dead.onCancel != nil {
			cancelled = append(cancelled, dead.onCancel)
		}
	}
	if len(q.pending) == 0 {
		q.pending = nil
	}
	for _, fn := range cancelled {
		fn()
	}
	return wakeOwner, wake
}

func (q *modalDialogQueue[Owner]) isRunning() bool { return q.running }

func (q *modalDialogQueue[Owner]) pendingLen() int { return len(q.pending) }

func (q *modalDialogQueue[Owner]) empty() bool {
	return !q.running && !q.hasScheduled && len(q.pending) == 0
}

// threadModalQueues holds one modalDialogQueue per UI thread ID.
type threadModalQueues[Owner comparable] struct {
	mu     sync.Mutex
	queues map[uint32]*modalDialogQueue[Owner]
}

func (m *threadModalQueues[Owner]) getOrCreate(threadID uint32) *modalDialogQueue[Owner] {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.queues == nil {
		m.queues = map[uint32]*modalDialogQueue[Owner]{}
	}
	q := m.queues[threadID]
	if q == nil {
		q = &modalDialogQueue[Owner]{}
		m.queues[threadID] = q
	}
	return q
}

func (m *threadModalQueues[Owner]) get(threadID uint32) *modalDialogQueue[Owner] {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.queues[threadID]
}

func (m *threadModalQueues[Owner]) pruneIfEmpty(threadID uint32, q *modalDialogQueue[Owner]) {
	if q == nil || !q.empty() {
		return
	}
	m.mu.Lock()
	if m.queues[threadID] == q && q.empty() {
		delete(m.queues, threadID)
	}
	m.mu.Unlock()
}
