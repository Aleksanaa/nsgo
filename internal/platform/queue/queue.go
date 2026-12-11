// Package queue hands mount batches from the engine goroutine to a
// platform's main thread.
package queue

import (
	"sync"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// Commit pairs a MountBatch with the engine's per-surface commit sequence
// number (0 when pushed without a sequence number).
type Commit struct {
	Seq   uint64
	Batch *driver.MountBatch
}

// Batches is a queue the engine pushes to and the main thread drains.
type Batches struct {
	mu      sync.Mutex
	pending []Commit
}

// Push appends b and reports whether the queue was empty, so the caller
// wakes the main thread once per drain instead of once per batch.
func (q *Batches) Push(b *driver.MountBatch) (wake bool) {
	return q.PushCommit(0, b)
}

// PushCommit appends b with its commit sequence number seq and reports whether
// the queue was empty.
func (q *Batches) PushCommit(seq uint64, b *driver.MountBatch) (wake bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.pending = append(q.pending, Commit{Seq: seq, Batch: b})
	return len(q.pending) == 1
}

// Len returns the number of queued batches.
func (q *Batches) Len() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.pending)
}

// Drain returns and removes every queued batch.
func (q *Batches) Drain() []*driver.MountBatch {
	commits := q.DrainCommits()
	if len(commits) == 0 {
		return nil
	}
	out := make([]*driver.MountBatch, len(commits))
	for i, c := range commits {
		out[i] = c.Batch
	}
	return out
}

// DrainCommits returns and removes every queued commit with its sequence number.
func (q *Batches) DrainCommits() []Commit {
	q.mu.Lock()
	defer q.mu.Unlock()
	out := q.pending
	q.pending = nil
	return out
}
