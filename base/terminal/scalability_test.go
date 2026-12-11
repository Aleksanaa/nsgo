package terminal

import (
	"bytes"
	"fmt"
	"io"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base/terminal/internal/vt"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestFeedNotBlockedBySlowPaint(t *testing.T) {
	term := protocolTerminal(t, Options{Conn: newRecordingConn()})
	ref := &Ref{}
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return View{
			Terminal: term, Ref: ref, TestID: "term", NoKeyBar: true,
			Style: core.Style{Width: core.Pct(100), Height: core.Pct(100)},
		}
	}, nsgotest.Size(640, 400))
	app.WaitUntil(5*time.Second, func() bool { return ref.v != nil && ref.v.cols > 0 })
	app.Settle()

	// Phase 1: deterministically block inside canvas painting (outside t.mu)
	// and verify Terminal.Feed and t.mu lock acquisition stay completely
	// unblocked while feeding > 10 MB of terminal output.
	inPaint := make(chan struct{})
	releasePaint := make(chan struct{})
	var blockedOnce sync.Once
	app.Post(func() {
		ref.v.paintHook = func() {
			blockedOnce.Do(func() {
				close(inPaint)
				<-releasePaint
			})
		}
	})
	app.Settle()

	// Trigger a draw that will park inside paintHook (after t.mu.Unlock).
	// Headless nsgotest pumps Posts on the test goroutine inside app.Settle(),
	// so the producer runs concurrently on a background goroutine.
	feedErr := make(chan error, 1)
	go func() {
		select {
		case <-inPaint:
		case <-time.After(5 * time.Second):
			feedErr <- fmt.Errorf("paintHook was never reached")
			return
		}
		defer close(releasePaint)

		// Measure pure t.mu acquisition latency while paint is completely stalled.
		lockStart := time.Now()
		term.mu.Lock()
		term.mu.Unlock()
		if lockWait := time.Since(lockStart); lockWait > time.Millisecond {
			feedErr <- fmt.Errorf("t.mu lock wait while paint stalled = %v, want < 1ms", lockWait)
			return
		}

		// Feed 10 MiB while paint is stalled; this would deadlock if t.mu were held
		// across painting.
		chunk := bytes.Repeat([]byte("0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcde\r\n"), 1024) // 64 KiB
		const chunks = 160                                                                                         // 10 MiB
		feedStart := time.Now()
		for range chunks {
			term.Feed(chunk)
		}
		feedElapsed := time.Since(feedStart)
		totalBytes := len(chunk) * chunks
		mbPerSec := float64(totalBytes) / (1 << 20) / max(feedElapsed.Seconds(), 1e-6)
		t.Logf("fed %.1f MiB while paint stalled in %v (%.1f MiB/s)", float64(totalBytes)/(1<<20), feedElapsed, mbPerSec)
		feedErr <- nil
	}()

	term.Feed([]byte("trigger slow paint\r\n"))
	app.Settle()
	if err := <-feedErr; err != nil {
		t.Fatal(err)
	}
	app.Post(func() { ref.v.paintHook = nil })
	app.Settle()

	// Phase 2: concurrent >10 MB/s Feed stress alongside repeated deliberately
	// slow (25ms) paints, verifying PTY write/lock wait stays sub-millisecond
	// (unblocked by paint) and race-free under -race.
	var paints atomic.Int64
	app.Post(func() {
		ref.v.paintHook = func() {
			paints.Add(1)
			time.Sleep(25 * time.Millisecond)
		}
	})
	app.Settle()

	var lockWaits []time.Duration
	var lockMu sync.Mutex
	var fed atomic.Int64
	producerDone := make(chan struct{})
	stopProbe := make(chan struct{})
	var probeWG sync.WaitGroup
	probeWG.Add(1)
	go func() {
		defer probeWG.Done()
		for {
			select {
			case <-stopProbe:
				return
			default:
			}
			t0 := time.Now()
			term.mu.Lock()
			term.mu.Unlock()
			wait := time.Since(t0)
			lockMu.Lock()
			lockWaits = append(lockWaits, wait)
			lockMu.Unlock()
			time.Sleep(time.Millisecond)
		}
	}()
	go func() {
		defer close(producerDone)
		// Feed ~16 KiB every 1ms (~16 MB/s) for 200ms (~3.2 MiB) across
		// multiple 25ms slow paints.
		small := bytes.Repeat([]byte("abcdefghijklmnopqrstuvwxyz0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ!\r\n"), 256) // ~16 KiB
		for range 200 {
			term.Feed(small)
			fed.Add(int64(len(small)))
			time.Sleep(time.Millisecond)
		}
	}()

	app.WaitUntil(5*time.Second, func() bool {
		select {
		case <-producerDone:
			return true
		default:
			return false
		}
	})
	close(stopProbe)
	probeWG.Wait()
	app.Post(func() { ref.v.paintHook = nil })
	app.Settle()

	if paints.Load() < 3 {
		t.Fatalf("expected concurrent slow paints during stress, got %d", paints.Load())
	}
	slices.Sort(lockWaits)
	if len(lockWaits) == 0 {
		t.Fatal("no lock-wait samples collected")
	}
	p50 := lockWaits[len(lockWaits)/2]
	p95 := lockWaits[(len(lockWaits)*95)/100]
	worst := lockWaits[len(lockWaits)-1]
	t.Logf("concurrent stress: fed %.2f MiB across %d slow paints; t.mu wait p50=%v p95=%v max=%v",
		float64(fed.Load())/(1<<20), paints.Load(), p50, p95, worst)
	if p95 >= time.Millisecond {
		t.Fatalf("t.mu lock wait p95 during 25ms paints = %v (p50=%v max=%v), want < 1ms", p95, p50, worst)
	}
	// Even worst-case wait must be far below the 25ms paintHook duration.
	if worst >= 15*time.Millisecond {
		t.Fatalf("t.mu worst lock wait during 25ms paints = %v, want << 25ms", worst)
	}
}

func TestRenderStateDirtyRowCaching(t *testing.T) {
	term := protocolTerminal(t, Options{Conn: newRecordingConn()})
	ref := &Ref{}
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return View{
			Terminal: term, Ref: ref, TestID: "term", NoKeyBar: true,
			Style: core.Style{Width: core.Pct(100), Height: core.Pct(100)},
		}
	}, nsgotest.Size(480, 240))
	app.WaitUntil(5*time.Second, func() bool { return ref.v != nil && ref.v.rows > 4 })

	// Hide cursor and position it on row 2 so editing row 2 does not dirty an
	// old cursor row elsewhere.
	term.Feed([]byte("\x1b[?25l\x1b[2J\x1b[Hrow0\r\nrow1\r\nrow2\r\nrow3\r\nrow4\x1b[3;1H"))
	app.Settle()

	term.rsMu.Lock()
	dirtyAfterPaint := term.rs.Dirty()
	term.rsMu.Unlock()
	if dirtyAfterPaint != vt.Clean {
		t.Fatalf("RenderState.Dirty() after paint = %v, want Clean", dirtyAfterPaint)
	}

	// Update a single row: only that row should be rebuilt from RenderState.
	term.Feed([]byte("\x1b[3;1Hrow2-edited"))
	app.Settle()
	var rebuilt int
	app.Post(func() { rebuilt = ref.v.rowsRebuilt })
	app.Settle()
	if rebuilt != 1 {
		t.Fatalf("single-row edit rebuilt %d rows, want 1", rebuilt)
	}
	ops := canvasOps(t, app)
	hasText := func(want string) bool {
		for _, op := range ops {
			if op.Kind == driver.DrawFillText && strings.Contains(op.Text, want) {
				return true
			}
		}
		return false
	}
	for _, want := range []string{"row0", "row1", "row2-edited", "row3", "row4"} {
		if !hasText(want) {
			t.Fatalf("cached/rebuilt draw ops missing %q", want)
		}
	}

	// A redraw with no VT mutations should hit the row cache for every row.
	term.redraw()
	app.Settle()
	app.Post(func() { rebuilt = ref.v.rowsRebuilt })
	app.Settle()
	if rebuilt != 0 {
		t.Fatalf("clean redraw rebuilt %d rows, want 0", rebuilt)
	}

	// Search highlight change must invalidate only the matching row, then clear cleanly.
	term.Search("row3")
	app.WaitUntil(time.Second, func() bool { return term.SearchStatus().Total == 1 && !term.SearchStatus().Searching })
	app.Settle()
	app.Post(func() { rebuilt = ref.v.rowsRebuilt })
	app.Settle()
	if rebuilt != 1 {
		t.Fatalf("search highlight rebuilt %d rows, want 1", rebuilt)
	}
	term.EndSearch()
	app.Settle()

	// Font size change changes cell metrics and must invalidate the whole cache.
	var totalRows int
	app.Post(func() { ref.SetFontSize(16) })
	app.Settle()
	app.Post(func() { rebuilt, totalRows = ref.v.rowsRebuilt, ref.v.rows })
	app.Settle()
	if rebuilt != totalRows {
		t.Fatalf("font size change rebuilt %d rows, want all %d", rebuilt, totalRows)
	}
}

func TestFollowEliminatesDoubleCommit(t *testing.T) {
	term := protocolTerminal(t, Options{Conn: newRecordingConn()})

	var (
		postMu    sync.Mutex
		postQueue []func()
		postCount int
	)
	root := core.NewRoot(core.RootOptions{
		CheckCommits: true,
		Post: func(fn func()) {
			postMu.Lock()
			postQueue = append(postQueue, fn)
			postCount++
			postMu.Unlock()
		},
	})
	t.Cleanup(root.Dispose)

	tree := core.NewTree(root, core.ApproxTextEngine{})
	ref := &Ref{}
	tree.Mount(func(*core.Scope) core.Node {
		return View{
			Terminal: term, Ref: ref, TestID: "term", NoKeyBar: true,
			Style: core.Style{Width: core.Pct(100), Height: core.Pct(100)},
		}
	})
	tree.Resize(core.Size{Width: 320, Height: 240}, core.Geometry{})

	resetPosts := func() {
		postMu.Lock()
		postCount = 0
		postMu.Unlock()
	}
	drain := func() (commits []*driver.MountBatch, posts int) {
		if b := tree.Commit(); b != nil {
			commits = append(commits, b)
		}
		for {
			postMu.Lock()
			if len(postQueue) == 0 {
				posts = postCount
				postMu.Unlock()
				return commits, posts
			}
			fn := postQueue[0]
			postQueue = postQueue[1:]
			postMu.Unlock()
			fn()
			if b := tree.Commit(); b != nil {
				commits = append(commits, b)
			}
		}
	}

	// Settle initial mount.
	drain()
	if ref.v == nil || ref.v.rows <= 0 {
		t.Fatal("terminal view did not lay out")
	}
	initialContent := ref.v.content.GetUntracked()

	// Feed scrollback-growing output: should coalesce into 1 Post and 1 Commit
	// containing canvas draw, updated hitView frame height, and ItemScrollTo in order.
	resetPosts()
	term.Feed([]byte(strings.Repeat("scrollback line\r\n", 80)))
	commits, posts := drain()
	if posts != 1 {
		t.Fatalf("scrollback growth scheduled %d posts, want 1 (no follow() double-post)", posts)
	}
	if len(commits) != 1 {
		t.Fatalf("scrollback growth produced %d commits, want 1 (no double-commit)", len(commits))
	}
	if got := ref.v.content.GetUntracked(); got <= initialContent {
		t.Fatalf("content height = %v, want > %v", got, initialContent)
	}
	var canvasIdx, frameIdx, scrollIdx = -1, -1, -1
	for i, it := range commits[0].Items {
		switch it.Kind {
		case driver.ItemCanvas:
			canvasIdx = i
		case driver.ItemFrame:
			if it.Frame.Size.Height == ref.v.content.GetUntracked() {
				frameIdx = i
			}
		case driver.ItemScrollTo:
			scrollIdx = i
		}
	}
	if canvasIdx < 0 || frameIdx < 0 || scrollIdx < 0 {
		t.Fatalf("single batch missing expected items: canvas=%d frame=%d scroll=%d", canvasIdx, frameIdx, scrollIdx)
	}
	if frameIdx > scrollIdx {
		t.Fatalf("ItemFrame (%d) emitted after ItemScrollTo (%d) in batch", frameIdx, scrollIdx)
	}

	// Multiple rapid PTY chunks before the engine runs must coalesce into 1 Post and 1 Commit.
	resetPosts()
	for range 16 {
		term.Feed([]byte("burst line\r\n"))
	}
	commits, posts = drain()
	if posts != 1 || len(commits) != 1 {
		t.Fatalf("16-chunk burst produced %d posts and %d commits, want 1 and 1", posts, len(commits))
	}

	// Output that does not grow scrollback or move the viewport must emit no ItemScrollTo.
	resetPosts()
	term.Feed([]byte("\x1b[1;1Hstatus"))
	commits, posts = drain()
	if posts != 1 || len(commits) != 1 {
		t.Fatalf("same-viewport output produced %d posts and %d commits, want 1 and 1", posts, len(commits))
	}
	for _, it := range commits[0].Items {
		if it.Kind == driver.ItemScrollTo {
			t.Fatal("same-viewport output emitted redundant ItemScrollTo")
		}
	}
}

type blockingWriter struct {
	mu          sync.Mutex
	started     chan struct{}
	startedOnce sync.Once
	release     chan struct{}
	written     [][]byte
	err         error
}

func (w *blockingWriter) Write(p []byte) (int, error) {
	w.startedOnce.Do(func() { close(w.started) })
	<-w.release
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.err != nil {
		return 0, w.err
	}
	w.written = append(w.written, append([]byte(nil), p...))
	return len(p), nil
}

func (w *blockingWriter) snapshot() [][]byte {
	w.mu.Lock()
	defer w.mu.Unlock()
	return slices.Clone(w.written)
}

func TestInputQueueBoundedRingBuffer(t *testing.T) {
	t.Run("chunk-and-byte-caps-preserve-prefix", func(t *testing.T) {
		const (
			maxChunks = 32
			maxBytes  = 512
		)
		w := &blockingWriter{started: make(chan struct{}), release: make(chan struct{})}
		q := inputQueue{maxChunks: maxChunks, maxBytes: maxBytes}
		done := make(chan struct{})
		go func() {
			defer close(done)
			q.run(w)
		}()

		// First write enters w.Write and blocks there.
		if !q.push([]byte("first")) {
			t.Fatal("initial push refused")
		}
		<-w.started

		// Flood 5,000 chunks while the writer is completely stalled.
		const total = 5000
		accepted := 0
		for i := range total {
			ok := q.push([]byte(fmt.Sprintf("msg-%05d", i))) // 9 bytes each
			if i < maxChunks {
				if !ok {
					t.Fatalf("push %d refused before cap", i)
				}
				accepted++
			} else if ok {
				t.Fatalf("push %d accepted past chunk cap %d", i, maxChunks)
			}
		}

		q.mu.Lock()
		gotCount := q.count
		gotBytes := q.bytes
		gotCap := cap(q.buf)
		gotDropped := q.dropped
		q.mu.Unlock()

		if gotCount != maxChunks || gotCount != accepted {
			t.Fatalf("queued chunks = %d (accepted %d), want %d", gotCount, accepted, maxChunks)
		}
		if gotBytes > maxBytes {
			t.Fatalf("queued bytes = %d, want <= %d", gotBytes, maxBytes)
		}
		if gotCap > maxChunks {
			t.Fatalf("ring buffer capacity = %d, want <= %d (backing array leaked)", gotCap, maxChunks)
		}
		if gotDropped != total-maxChunks {
			t.Fatalf("dropped = %d, want %d", gotDropped, total-maxChunks)
		}

		// Unblock the writer and verify clean FIFO drain of the exact oldest prefix.
		close(w.release)
		wantLast := fmt.Sprintf("msg-%05d", maxChunks-1)
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			if got := w.snapshot(); len(got) > 0 && string(got[len(got)-1]) == wantLast {
				break
			}
			time.Sleep(time.Millisecond)
		}

		written := w.snapshot()
		if len(written) != 1+gotCount {
			t.Fatalf("written chunks = %d, want %d", len(written), 1+gotCount)
		}
		if string(written[0]) != "first" {
			t.Fatalf("written[0] = %q, want %q", written[0], "first")
		}
		// Remaining chunks must be the exact oldest gotCount entries in FIFO order.
		for i := range gotCount {
			want := fmt.Sprintf("msg-%05d", i)
			if got := string(written[1+i]); got != want {
				t.Fatalf("written[%d] = %q, want %q", 1+i, got, want)
			}
		}

		// All popped slots must be cleared so byte slices are not retained.
		q.mu.Lock()
		if q.count != 0 || q.bytes != 0 || q.head != 0 || q.motionCount != 0 || q.motionBytes != 0 {
			t.Fatalf("after drain: count=%d bytes=%d head=%d motionCount=%d motionBytes=%d, want all 0",
				q.count, q.bytes, q.head, q.motionCount, q.motionBytes)
		}
		for i, slot := range q.buf {
			if slot.data != nil {
				t.Fatalf("ring slot %d retained non-nil slice after drain", i)
			}
		}
		q.mu.Unlock()

		// Subsequent writes continue normally after recovery.
		if !q.push([]byte("after-unblock")) {
			t.Fatal("push after drain refused")
		}
		deadline = time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			if got := w.snapshot(); string(got[len(got)-1]) == "after-unblock" {
				break
			}
			time.Sleep(time.Millisecond)
		}
		if got := w.snapshot(); string(got[len(got)-1]) != "after-unblock" {
			t.Fatalf("last written = %q, want after-unblock", got[len(got)-1])
		}

		q.close()
		<-done
	})

	t.Run("byte-cap-refuses-tail-without-evicting-prefix", func(t *testing.T) {
		w := &blockingWriter{started: make(chan struct{}), release: make(chan struct{})}
		q := inputQueue{maxChunks: 1024, maxBytes: 100}
		done := make(chan struct{})
		go func() {
			defer close(done)
			q.run(w)
		}()

		q.push([]byte("hold"))
		<-w.started

		// Push 50 chunks of 30 bytes each; byte cap (100) allows only the first 3 (90 bytes).
		for i := range 50 {
			ok := q.push(bytes.Repeat([]byte{byte('a' + i%26)}, 30))
			if i < 3 && !ok {
				t.Fatalf("chunk %d refused before byte cap", i)
			}
			if i >= 3 && ok {
				t.Fatalf("chunk %d accepted past byte cap", i)
			}
		}
		q.mu.Lock()
		gotCount, gotBytes := q.count, q.bytes
		q.mu.Unlock()
		if gotCount != 3 || gotBytes != 90 {
			t.Fatalf("under byte cap: count=%d bytes=%d, want 3 and 90", gotCount, gotBytes)
		}

		// A single oversized paste must be refused without evicting prior queued entries.
		big := bytes.Repeat([]byte("X"), 256)
		if q.push(big) {
			t.Fatal("oversized paste accepted when prior input was queued")
		}
		q.mu.Lock()
		gotCount, gotBytes = q.count, q.bytes
		q.mu.Unlock()
		if gotCount != 3 || gotBytes != 90 {
			t.Fatalf("after refused oversized push: count=%d bytes=%d, want 3 and 90", gotCount, gotBytes)
		}

		close(w.release)
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			if got := w.snapshot(); len(got) == 4 {
				break
			}
			time.Sleep(time.Millisecond)
		}
		got := w.snapshot()
		if len(got) != 4 {
			t.Fatalf("written len = %d, want 4", len(got))
		}
		for i := range 3 {
			want := bytes.Repeat([]byte{byte('a' + i)}, 30)
			if !bytes.Equal(got[1+i], want) {
				t.Fatalf("written[%d] = %q, want %q", 1+i, got[1+i], want)
			}
		}

		// Once drained, a single oversized paste into an empty queue succeeds.
		if !q.push(big) {
			t.Fatal("oversized paste into empty queue refused")
		}
		deadline = time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			if got := w.snapshot(); len(got) == 5 {
				break
			}
			time.Sleep(time.Millisecond)
		}
		if got := w.snapshot(); len(got) != 5 || !bytes.Equal(got[4], big) {
			t.Fatalf("oversized write into empty queue did not drain cleanly: len=%d", len(got))
		}
		q.close()
		<-done
	})

	t.Run("default-limits-and-error-close", func(t *testing.T) {
		w := &blockingWriter{started: make(chan struct{}), release: make(chan struct{}), err: io.ErrClosedPipe}
		var q inputQueue
		done := make(chan struct{})
		go func() {
			defer close(done)
			q.run(w)
		}()

		q.push([]byte("trigger"))
		<-w.started

		// Push 3,000 × 200-byte chunks (> 256 KiB and > 1024 chunks).
		payload := bytes.Repeat([]byte("z"), 200)
		for range 3000 {
			q.push(payload)
		}
		q.mu.Lock()
		if q.count > defaultInputQueueChunks || q.bytes > defaultInputQueueBytes || cap(q.buf) > defaultInputQueueChunks {
			t.Fatalf("default limits exceeded: count=%d bytes=%d cap=%d", q.count, q.bytes, cap(q.buf))
		}
		q.mu.Unlock()

		close(w.release)
		<-done

		// Writer error closes and clears the queue.
		if q.push([]byte("ignored")) {
			t.Fatal("push after close returned true")
		}
		q.mu.Lock()
		if !q.closed || q.count != 0 || q.bytes != 0 || q.buf != nil {
			t.Fatalf("after write error: closed=%v count=%d bytes=%d buf=%v", q.closed, q.count, q.bytes, q.buf)
		}
		q.mu.Unlock()
	})
}

type blockingConn struct {
	*io.PipeReader
	show *io.PipeWriter
	w    *blockingWriter
}

func newBlockingConn() *blockingConn {
	r, w := io.Pipe()
	return &blockingConn{
		PipeReader: r,
		show:       w,
		w:          &blockingWriter{started: make(chan struct{}), release: make(chan struct{})},
	}
}

func (c *blockingConn) Write(p []byte) (int, error) { return c.w.Write(p) }
func (c *blockingConn) Close() error                { return c.show.Close() }

func TestInputQueueBackpressurePreservesPrefixAndCoalescesMotion(t *testing.T) {
	t.Run("keys-oversized-paste-motion-burst-and-query-reply", func(t *testing.T) {
		const (
			maxChunks = 8
			maxBytes  = 128
		)
		w := &blockingWriter{started: make(chan struct{}), release: make(chan struct{})}
		q := inputQueue{maxChunks: maxChunks, maxBytes: maxBytes}
		done := make(chan struct{})
		go func() {
			defer close(done)
			q.run(w)
		}()

		if !q.push([]byte("in-flight")) {
			t.Fatal("in-flight push failed")
		}
		<-w.started

		// Queue typed keys.
		keys := []string{"c", "d", " ", "b", "u", "i", "\r"}
		for _, k := range keys {
			if !q.push([]byte(k)) {
				t.Fatalf("key %q refused unexpectedly", k)
			}
		}

		// Oversized paste (> maxBytes) must be refused and must not evict queued keys.
		bigPaste := bytes.Repeat([]byte("P"), maxBytes+64)
		if q.push(bigPaste) {
			t.Fatal("oversized paste accepted over queued keys")
		}

		// Burst of mouse motion reports hits maxChunks (7 keys + 1 motion = 8),
		// coalescing in place instead of evicting any key.
		for i := range 2000 {
			motion := []byte(fmt.Sprintf("\x1b[<35;%d;1M", i+1))
			if !q.pushMotion(motion) {
				t.Fatalf("motion %d refused while coalescing slot was available", i)
			}
		}

		// Query reply arrives while queue is at maxChunks (7 keys + 1 motion).
		// It must evict the motion report rather than any key or itself.
		reply := []byte("\x1b[1;1R")
		if !q.push(reply) {
			t.Fatal("query reply refused despite queued motion report")
		}

		// Queue is now full of non-motion input (7 keys + 1 reply = 8 chunks).
		// Any further motion report or key must be refused at the tail.
		if q.pushMotion([]byte("\x1b[<35;9999;1M")) {
			t.Fatal("motion report accepted into full non-motion queue")
		}
		if q.push([]byte("late")) {
			t.Fatal("late key accepted into full queue")
		}

		close(w.release)
		want := []string{"in-flight", "c", "d", " ", "b", "u", "i", "\r", "\x1b[1;1R"}
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			if len(w.snapshot()) == len(want) {
				break
			}
			time.Sleep(time.Millisecond)
		}
		got := w.snapshot()
		if len(got) != len(want) {
			t.Fatalf("written len = %d, want %d (%q)", len(got), len(want), got)
		}
		for i, exp := range want {
			if string(got[i]) != exp {
				t.Fatalf("written[%d] = %q, want %q", i, got[i], exp)
			}
		}

		q.close()
		<-done
	})

	t.Run("three-large-pastes-keep-prefix", func(t *testing.T) {
		w := &blockingWriter{started: make(chan struct{}), release: make(chan struct{})}
		var q inputQueue // default 256 KiB byte cap
		done := make(chan struct{})
		go func() {
			defer close(done)
			q.run(w)
		}()

		p1 := bytes.Repeat([]byte("1"), 200<<10)
		p2 := bytes.Repeat([]byte("2"), 200<<10)
		p3 := bytes.Repeat([]byte("3"), 100<<10)

		if !q.push(p1) {
			t.Fatal("paste 1 refused")
		}
		<-w.started
		if !q.push(p2) {
			t.Fatal("paste 2 refused")
		}
		if q.push(p3) {
			t.Fatal("paste 3 accepted past 256 KiB cap")
		}

		close(w.release)
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			if len(w.snapshot()) == 2 {
				break
			}
			time.Sleep(time.Millisecond)
		}
		got := w.snapshot()
		if len(got) != 2 || !bytes.Equal(got[0], p1) || !bytes.Equal(got[1], p2) {
			t.Fatalf("written pastes = %d chunks, want [paste1, paste2]", len(got))
		}
		q.close()
		<-done
	})

	t.Run("interleaved-motion-evicted-before-keys-under-wraparound", func(t *testing.T) {
		w := &blockingWriter{started: make(chan struct{}), release: make(chan struct{})}
		q := inputQueue{maxChunks: 4, maxBytes: 128}
		done := make(chan struct{})
		go func() {
			defer close(done)
			q.run(w)
		}()

		// Advance head so the ring buffer wraps around when full.
		q.push([]byte("w0"))
		<-w.started

		if !q.push([]byte("k1")) || !q.pushMotion([]byte("m1")) || !q.push([]byte("k2")) || !q.pushMotion([]byte("m2")) {
			t.Fatal("initial interleaved pushes failed")
		}
		// Queue is full ([k1, m1, k2, m2]). Pushing k3 must drop m1 (oldest motion) first.
		if !q.push([]byte("k3")) {
			t.Fatal("k3 refused despite queued motion reports")
		}
		// Queue is now [k1, k2, m2, k3]. Pushing k4 must drop m2.
		if !q.push([]byte("k4")) {
			t.Fatal("k4 refused despite queued motion report")
		}
		// Queue is now [k1, k2, k3, k4] with no motion left; k5 must be refused.
		if q.push([]byte("k5")) {
			t.Fatal("k5 accepted when queue full of keys")
		}

		close(w.release)
		want := []string{"w0", "k1", "k2", "k3", "k4"}
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			if len(w.snapshot()) == len(want) {
				break
			}
			time.Sleep(time.Millisecond)
		}
		got := w.snapshot()
		if len(got) != len(want) {
			t.Fatalf("written len = %d, want %d", len(got), len(want))
		}
		for i, exp := range want {
			if string(got[i]) != exp {
				t.Fatalf("written[%d] = %q, want %q", i, got[i], exp)
			}
		}
		q.close()
		<-done
	})
}

func TestTerminalBackpressureReportsRefusalAndRingsBell(t *testing.T) {
	conn := newBlockingConn()
	var bells atomic.Int32
	term := protocolTerminal(t, Options{
		Conn:   conn,
		OnBell: func() { bells.Add(1) },
	})
	defer func() {
		select {
		case <-conn.w.release:
		default:
			close(conn.w.release)
		}
	}()

	// Block the writer goroutine on the first chunk.
	if !term.Send([]byte("in-flight")) {
		t.Fatal("in-flight Send returned false")
	}
	<-conn.w.started

	// Queue typed keys and a DSR query reply through the emulator.
	if !term.SendKey("a") {
		t.Fatal("SendKey(a) returned false")
	}
	if !term.SendKey("b") {
		t.Fatal("SendKey(b) returned false")
	}

	// Oversized paste (> default 256 KiB) must be refused, leave earlier keys intact, and ring OnBell.
	if term.Paste(strings.Repeat("X", defaultInputQueueBytes+1024)) {
		t.Fatal("oversized Paste returned true")
	}
	if bells.Load() != 1 {
		t.Fatalf("bells after refused Paste = %d, want 1", bells.Load())
	}

	// Burst of mouse motion reports must coalesce without ringing OnBell or evicting keys.
	for i := range 2000 {
		term.in.pushMotion([]byte(fmt.Sprintf("\x1b[<35;%d;1M", i+1)))
	}
	if bells.Load() != 1 {
		t.Fatalf("motion burst rang bell: bells = %d, want 1", bells.Load())
	}

	// Feed a DSR cursor position query (\x1b[6n); WritePTY queues the reply without evicting keys.
	term.Feed([]byte("\x1b[6n"))

	// Unblock writer and verify keys + query reply arrived in order without loss from the middle.
	close(conn.w.release)
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		var combined bytes.Buffer
		for _, chunk := range conn.w.snapshot() {
			combined.Write(chunk)
		}
		if strings.Contains(combined.String(), "\x1b[1;1R") {
			break
		}
		time.Sleep(time.Millisecond)
	}

	var combined bytes.Buffer
	for _, chunk := range conn.w.snapshot() {
		combined.Write(chunk)
	}
	out := combined.String()
	if !strings.HasPrefix(out, "in-flightab") {
		t.Fatalf("written stream = %q, want prefix %q", out, "in-flightab")
	}
	if !strings.HasSuffix(out, "\x1b[1;1R") {
		t.Fatalf("written stream = %q, missing trailing DSR reply", out)
	}
	if strings.Contains(out, "XXXX") {
		t.Fatalf("written stream unexpectedly contained refused oversized paste")
	}
}

func TestConcurrentSyncOutputAndCloseDuringSlowPaint(t *testing.T) {
	term := protocolTerminal(t, Options{Conn: newRecordingConn()})
	ref := &Ref{}
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return View{
			Terminal: term, Ref: ref, TestID: "term", NoKeyBar: true,
			Style: core.Style{Width: core.Pct(100), Height: core.Pct(100)},
		}
	}, nsgotest.Size(480, 240))
	app.WaitUntil(5*time.Second, func() bool { return ref.v != nil && ref.v.cols > 0 })

	var paints atomic.Int64
	app.Post(func() {
		ref.v.paintHook = func() {
			paints.Add(1)
			time.Sleep(5 * time.Millisecond)
		}
	})
	app.Settle()

	doneFeeding := make(chan struct{})
	go func() {
		defer close(doneFeeding)
		for i := range 200 {
			// Exercise renderHold(true) / renderHold(false) concurrently with paint.
			term.Feed([]byte(fmt.Sprintf("\x1b[?2026hframe %d\r\n\x1b[?2026l", i)))
			time.Sleep(200 * time.Microsecond)
		}
	}()
	app.WaitUntil(5*time.Second, func() bool {
		select {
		case <-doneFeeding:
			return true
		default:
			return false
		}
	})

	// Close from a background goroutine while paintHook is actively running to
	// verify rsMu serializes Terminal.Close's t.rs.Free against canvas paint.
	inPaint := make(chan struct{})
	releasePaint := make(chan struct{})
	var closeOnce sync.Once
	app.Post(func() {
		ref.v.paintHook = func() {
			closeOnce.Do(func() {
				close(inPaint)
				<-releasePaint
			})
		}
	})
	app.Settle()

	closeErr := make(chan error, 1)
	go func() {
		select {
		case <-inPaint:
		case <-time.After(5 * time.Second):
			closeErr <- fmt.Errorf("close paintHook never reached")
			return
		}
		err := term.Close()
		time.Sleep(10 * time.Millisecond) // let Close's cleanup goroutine block on rsMu
		close(releasePaint)
		<-term.Done()
		closeErr <- err
	}()
	term.Feed([]byte("final frame before close\r\n"))
	app.Settle()
	if err := <-closeErr; err != nil {
		t.Fatal(err)
	}
	app.Settle()
}
