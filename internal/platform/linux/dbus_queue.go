package linux

import (
	"sync"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// dbusQueue runs synchronous D-Bus work off the GTK main thread, one task at a
// time and in FIFO order, without ever blocking the caller on enqueue. Tasks
// with a non-empty coalescing key replace any still-pending task with the same
// key in place so repeated state updates behind a stalled desktop service never
// grow an unbounded backlog.
type dbusQueue struct {
	mu      sync.Mutex
	cond    *sync.Cond
	entries []*dbusQueueEntry
	head    int
	byKey   map[string]*dbusQueueEntry
	closed  bool
	done    chan struct{}
}

type dbusQueueEntry struct {
	key string
	fn  func()
}

func newDBusQueue() *dbusQueue {
	q := &dbusQueue{done: make(chan struct{})}
	q.cond = sync.NewCond(&q.mu)
	go q.run()
	return q
}

// enqueue appends fn to the FIFO queue without blocking and wakes the worker.
// It returns false when fn is nil or the queue has already been closed.
func (q *dbusQueue) enqueue(fn func()) bool {
	if fn == nil {
		return false
	}
	q.mu.Lock()
	if q.closed {
		q.mu.Unlock()
		return false
	}
	q.entries = append(q.entries, &dbusQueueEntry{fn: fn})
	q.cond.Signal()
	q.mu.Unlock()
	return true
}

// enqueueCoalesced queues fn under key without blocking. When another task with
// the same non-empty key is still waiting to run, fn replaces it in place so
// only the latest state update runs once the worker resumes.
func (q *dbusQueue) enqueueCoalesced(key string, fn func()) bool {
	if fn == nil {
		return false
	}
	if key == "" {
		return q.enqueue(fn)
	}
	q.mu.Lock()
	if q.closed {
		q.mu.Unlock()
		return false
	}
	if existing := q.byKey[key]; existing != nil {
		existing.fn = fn
		q.mu.Unlock()
		return true
	}
	entry := &dbusQueueEntry{key: key, fn: fn}
	if q.byKey == nil {
		q.byKey = make(map[string]*dbusQueueEntry)
	}
	q.byKey[key] = entry
	q.entries = append(q.entries, entry)
	q.cond.Signal()
	q.mu.Unlock()
	return true
}

// pending reports the number of queued tasks not yet dequeued by the worker.
func (q *dbusQueue) pending() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.entries) - q.head
}

// close stops accepting new tasks, drains all tasks already enqueued, and waits
// for the worker goroutine to exit.
func (q *dbusQueue) close() {
	q.mu.Lock()
	if !q.closed {
		q.closed = true
		q.cond.Broadcast()
	}
	q.mu.Unlock()
	<-q.done
}

func (q *dbusQueue) run() {
	defer close(q.done)
	for {
		q.mu.Lock()
		for q.head == len(q.entries) && !q.closed {
			q.cond.Wait()
		}
		if q.head == len(q.entries) {
			q.mu.Unlock()
			return
		}
		entry := q.entries[q.head]
		q.entries[q.head] = nil
		q.head++
		if q.head == len(q.entries) {
			if cap(q.entries) > 256 {
				q.entries = nil
			} else {
				q.entries = q.entries[:0]
			}
			q.head = 0
		} else if q.head >= 64 && q.head*2 >= len(q.entries) {
			n := copy(q.entries, q.entries[q.head:])
			clear(q.entries[n:])
			q.entries = q.entries[:n]
			q.head = 0
		}
		if entry.key != "" && q.byKey[entry.key] == entry {
			delete(q.byKey, entry.key)
		}
		fn := entry.fn
		q.mu.Unlock()
		fn()
	}
}

// notifyDispatcher serializes notification and launcher-entry D-Bus calls off
// the GTK main thread while coalescing repeated per-app badge and task-progress
// updates behind a stalled call.
type notifyDispatcher struct {
	queue        *dbusQueue
	mu           sync.Mutex
	progressCall map[string]uint64
}

func newNotifyDispatcher() *notifyDispatcher {
	return &notifyDispatcher{queue: newDBusQueue()}
}

func (d *notifyDispatcher) enqueue(fn func()) bool {
	return d.queue.enqueue(fn)
}

func (d *notifyDispatcher) enqueueBadge(appID string, count uint32, apply func(appID string, count uint32)) bool {
	if apply == nil {
		return false
	}
	return d.queue.enqueueCoalesced("badge:"+appID, func() {
		apply(appID, count)
	})
}

func (d *notifyDispatcher) enqueueProgress(appID string, progress driver.TaskProgress, apply func(appID string, progress driver.TaskProgress)) bool {
	if apply == nil {
		return false
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.progressCall == nil {
		d.progressCall = make(map[string]uint64)
	}
	if progress.Call < d.progressCall[appID] {
		return false
	}
	d.progressCall[appID] = progress.Call
	return d.queue.enqueueCoalesced("progress:"+appID, func() {
		apply(appID, progress)
	})
}

func (d *notifyDispatcher) close() {
	d.queue.close()
}

// inputMethod is a framework's current input source and a way to choose
// one, which reports whether it took.
type inputMethod struct {
	current func() string
	choose  func(id string) bool
}

// inputSourceWorker coalesces input-source requests onto a non-blocking worker
// goroutine so focus changes never block the GTK main thread when an IME daemon
// is unresponsive.
type inputSourceWorker struct {
	queue   *dbusQueue
	resolve func() *inputMethod
	// was and set are owned exclusively by queue's single worker goroutine.
	was string
	set string
}

func newInputSourceWorker(resolve func() *inputMethod) *inputSourceWorker {
	return &inputSourceWorker{
		queue:   newDBusQueue(),
		resolve: resolve,
	}
}

func (w *inputSourceWorker) request(id string) bool {
	return w.queue.enqueueCoalesced("inputsource", func() {
		if w.resolve == nil {
			return
		}
		im := w.resolve()
		if im == nil {
			return
		}
		if id != "" {
			if current := im.current(); current != id && im.choose(id) {
				w.was, w.set = current, id
			}
			return
		}
		if w.set != "" && im.current() == w.set {
			im.choose(w.was)
		}
		w.was, w.set = "", ""
	})
}

func (w *inputSourceWorker) close() {
	w.queue.close()
}
