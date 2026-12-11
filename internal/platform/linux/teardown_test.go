//go:build linux && !android

package linux

import (
	"slices"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

func TestBackdropReleaseAndClear(t *testing.T) {
	origUnref := gskRenderNodeUnref
	origDisconnect := gSignalHandlerDisconnect
	t.Cleanup(func() {
		gskRenderNodeUnref = origUnref
		gSignalHandlerDisconnect = origDisconnect
	})

	var unreffed []uintptr
	gskRenderNodeUnref = func(node uintptr) { unreffed = append(unreffed, node) }
	type disconnectCall struct {
		obj uintptr
		id  uint64
	}
	var disconnected []disconnectCall
	gSignalHandlerDisconnect = func(obj uintptr, id uint64) {
		disconnected = append(disconnected, disconnectCall{obj, id})
	}

	v1 := &view{id: 1}
	v2 := &view{id: 2}
	w := &window{
		backdropClock:        0x10,
		backdropClockHandler: 77,
		backdrops: map[*view]uintptr{
			v1: 0x101,
			v2: 0x102,
		},
	}

	w.releaseBackdrop(v1)
	if !slices.Equal(unreffed, []uintptr{0x101}) {
		t.Fatalf("after releaseBackdrop(v1), unreffed = %x, want [101]", unreffed)
	}
	if _, ok := w.backdrops[v1]; ok {
		t.Fatal("v1 still in w.backdrops after releaseBackdrop")
	}
	if w.backdrops[v2] != 0x102 {
		t.Fatalf("v2 backdrop = %x, want 102", w.backdrops[v2])
	}

	w.clearBackdrops()
	if !slices.Equal(unreffed, []uintptr{0x101, 0x102}) {
		t.Fatalf("after clearBackdrops, unreffed = %x, want [101 102]", unreffed)
	}
	if len(disconnected) != 1 || disconnected[0] != (disconnectCall{0x10, 77}) {
		t.Fatalf("disconnected = %+v, want [{0x10 77}]", disconnected)
	}
	if w.backdropClock != 0 || w.backdropClockHandler != 0 || len(w.backdrops) != 0 {
		t.Fatalf("backdrops not cleared: clock=%x handler=%d len=%d", w.backdropClock, w.backdropClockHandler, len(w.backdrops))
	}
}

func TestReleaseSurfaceTeardownOwnedBackdropsPinchAndTasks(t *testing.T) {
	origUnrefNode := gskRenderNodeUnref
	origDisconnect := gSignalHandlerDisconnect
	origSourceRemove := gSourceRemove
	origWinDestroy := gtkWindowDestroy
	origObjUnref := gObjectUnref
	origIdleAdd := gIdleAdd
	t.Cleanup(func() {
		gskRenderNodeUnref = origUnrefNode
		gSignalHandlerDisconnect = origDisconnect
		gSourceRemove = origSourceRemove
		gtkWindowDestroy = origWinDestroy
		gObjectUnref = origObjUnref
		gIdleAdd = origIdleAdd
	})

	var unreffedNodes []uintptr
	gskRenderNodeUnref = func(node uintptr) { unreffedNodes = append(unreffedNodes, node) }
	var disconnected []uint64
	gSignalHandlerDisconnect = func(_ uintptr, id uint64) { disconnected = append(disconnected, id) }
	var removedSources []uint32
	gSourceRemove = func(id uint32) { removedSources = append(removedSources, id) }
	var destroyedWins []uintptr
	gtkWindowDestroy = func(win uintptr) { destroyedWins = append(destroyedWins, win) }
	gObjectUnref = func(uintptr) {}
	gIdleAdd = func(uintptr, uintptr) uint32 { return 1 }

	parent := &window{
		handle:               0x9001,
		embedded:             true,
		backdropClock:        0x20,
		backdropClockHandler: 88,
		pinchTimeout:         33,
	}
	bv := &view{id: 1, win: parent}
	parent.backdrops = map[*view]uintptr{bv: 0x201}

	child := &window{
		handle:               0x9002,
		opener:               parent,
		win:                  0x3001,
		backdropClock:        0x21,
		backdropClockHandler: 89,
		pinchTimeout:         34,
	}
	cv := &view{id: 1, win: child}
	child.backdrops = map[*view]uintptr{cv: 0x202}

	windowHandles.Store(parent.handle, parent)
	windowHandles.Store(child.handle, child)
	t.Cleanup(func() {
		windowHandles.Delete(parent.handle)
		windowHandles.Delete(child.handle)
	})

	var pipes [2]int
	if err := syscall.Pipe(pipes[:]); err != nil {
		t.Fatal(err)
	}
	defer syscall.Close(pipes[1])
	fd := int32(pipes[0])

	var drainedUnderClosing bool
	var reentrantAccepted bool
	if !parent.post(func() {
		drainedUnderClosing = parent.closing.Load()
		reentrantAccepted = parent.post(func() { t.Error("re-entrant post during closeTasks should not run") })
		syscall.Close(int(fd))
	}) {
		t.Fatal("parent.post rejected before releaseSurface")
	}

	parent.releaseSurface()

	if !drainedUnderClosing {
		t.Fatal("queued task did not drain under w.closing == true")
	}
	if reentrantAccepted {
		t.Fatal("re-entrant w.post during closeTasks returned true")
	}
	if err := syscall.Close(int(fd)); err != syscall.EBADF {
		t.Fatalf("fd close after drain = %v, want EBADF (already closed)", err)
	}
	if parent.post(func() { t.Error("post after releaseSurface should not run") }) {
		t.Fatal("parent.post accepted after releaseSurface")
	}
	if windowOf(parent.handle) != nil {
		t.Fatal("parent handle remained in windowHandles")
	}
	if windowOf(child.handle) != nil {
		t.Fatal("owned child handle remained in windowHandles")
	}
	if child.win != 0 || !slices.Contains(destroyedWins, uintptr(0x3001)) {
		t.Fatalf("owned child window not destroyed: win=%x destroyed=%x", child.win, destroyedWins)
	}
	if parent.pinchTimeout != 0 || child.pinchTimeout != 0 {
		t.Fatalf("pinchTimeouts not cleared: parent=%d child=%d", parent.pinchTimeout, child.pinchTimeout)
	}
	if !slices.Contains(removedSources, uint32(33)) || !slices.Contains(removedSources, uint32(34)) {
		t.Fatalf("removedSources = %v, want 33 and 34", removedSources)
	}
	if parent.backdropClock != 0 || parent.backdropClockHandler != 0 || len(parent.backdrops) != 0 {
		t.Fatalf("parent backdrops not cleared: clock=%x handler=%d len=%d", parent.backdropClock, parent.backdropClockHandler, len(parent.backdrops))
	}
	if child.backdropClock != 0 || child.backdropClockHandler != 0 || len(child.backdrops) != 0 {
		t.Fatalf("child backdrops not cleared: clock=%x handler=%d len=%d", child.backdropClock, child.backdropClockHandler, len(child.backdrops))
	}
	if !slices.Contains(unreffedNodes, uintptr(0x201)) || !slices.Contains(unreffedNodes, uintptr(0x202)) {
		t.Fatalf("unreffedNodes = %x, want 201 and 202", unreffedNodes)
	}
	if !slices.Contains(disconnected, uint64(88)) || !slices.Contains(disconnected, uint64(89)) {
		t.Fatalf("disconnected = %v, want 88 and 89", disconnected)
	}
}

type fakeTrackFrames struct {
	closed atomic.Int32
}

func (*fakeTrackFrames) frames(int, int) ([]byte, bool, bool) { return nil, true, true }
func (*fakeTrackFrames) length() time.Duration                { return 0 }
func (f *fakeTrackFrames) close()                             { f.closed.Add(1) }

func TestWindowPostRejectionTriggersImmediateResourceCleanup(t *testing.T) {
	origIdleAdd := gIdleAdd
	t.Cleanup(func() { gIdleAdd = origIdleAdd })
	gIdleAdd = func(uintptr, uintptr) uint32 { return 1 }

	// Case 1: PipeWire FD and trackFrames queued before closeTasks are closed exactly once during drain.
	w1 := &window{}
	w1.closing.Store(true)
	var pipe1 [2]int
	if err := syscall.Pipe(pipe1[:]); err != nil {
		t.Fatal(err)
	}
	defer syscall.Close(pipe1[1])
	fd1 := int32(pipe1[0])
	track1 := &fakeTrackFrames{}

	if !w1.post(func() { syscall.Close(int(fd1)) }) {
		t.Fatal("w1.post(fd1) rejected unexpectedly")
	}
	if !w1.post(func() { track1.close() }) {
		t.Fatal("w1.post(track1) rejected unexpectedly")
	}
	w1.closeTasks()
	if err := syscall.Close(int(fd1)); err != syscall.EBADF {
		t.Fatalf("fd1 close = %v, want EBADF", err)
	}
	if got := track1.closed.Load(); got != 1 {
		t.Fatalf("track1 closed %d times, want 1", got)
	}

	// Case 2: PipeWire FD and trackFrames posted after closeTasks get false and close immediately.
	var pipe2 [2]int
	if err := syscall.Pipe(pipe2[:]); err != nil {
		t.Fatal(err)
	}
	defer syscall.Close(pipe2[1])
	fd2 := int32(pipe2[0])
	track2 := &fakeTrackFrames{}

	if !w1.post(func() {
		t.Error("closed window ran fd2 closure")
	}) {
		syscall.Close(int(fd2))
	}
	if !w1.post(func() {
		t.Error("closed window ran track2 closure")
	}) {
		track2.close()
	}
	if err := syscall.Close(int(fd2)); err != syscall.EBADF {
		t.Fatalf("fd2 close = %v, want EBADF", err)
	}
	if got := track2.closed.Load(); got != 1 {
		t.Fatalf("track2 closed %d times, want 1", got)
	}
}

func TestGSTVideoCloseDisconnectsAdapterSignalsBeforeStopAndUnref(t *testing.T) {
	origDisconnect := gSignalHandlerDisconnect
	origUnref := gObjectUnref
	origStop := videoGST.stop
	t.Cleanup(func() {
		gSignalHandlerDisconnect = origDisconnect
		gObjectUnref = origUnref
		videoGST.stop = origStop
	})

	type event struct {
		op  string
		obj uintptr
		id  uint64
	}
	var log []event
	gSignalHandlerDisconnect = func(obj uintptr, id uint64) {
		log = append(log, event{"disconnect", obj, id})
	}
	gObjectUnref = func(obj uintptr) {
		log = append(log, event{"unref", obj, 0})
	}
	videoGST.stop = func(play uintptr) {
		log = append(log, event{"stop", play, 0})
	}

	const (
		stream  uintptr = 0x5100
		adapter uintptr = 0x5200
		play    uintptr = 0x5300
		sink    uintptr = 0x5400
		image   uintptr = 0x5500
	)
	p := &gstVideo{
		stream:           stream,
		adapter:          adapter,
		play:             play,
		sink:             sink,
		image:            image,
		adapterSignals:   [7]uint64{11, 12, 13, 14, 15, 16, 17},
		paintableSignals: [2]uint64{21, 22},
	}
	gstVideos[stream] = p
	t.Cleanup(func() { delete(gstVideos, stream) })

	p.close()

	if gstVideos[stream] != nil {
		t.Fatal("stream remained in gstVideos after close")
	}
	if p.adapterSignals != [7]uint64{} {
		t.Fatalf("adapterSignals not zeroed: %v", p.adapterSignals)
	}
	if p.paintableSignals != [2]uint64{} {
		t.Fatalf("paintableSignals not zeroed: %v", p.paintableSignals)
	}

	adapterUnrefIdx := -1
	playStopIdx := -1
	var disconnectedAdapter []uint64
	for i, ev := range log {
		switch {
		case ev.op == "disconnect" && ev.obj == adapter:
			if adapterUnrefIdx != -1 || playStopIdx != -1 {
				t.Fatalf("adapter handler %d disconnected after adapter unref (%d) or play stop (%d)", ev.id, adapterUnrefIdx, playStopIdx)
			}
			disconnectedAdapter = append(disconnectedAdapter, ev.id)
		case ev.op == "unref" && ev.obj == adapter:
			adapterUnrefIdx = i
		case ev.op == "stop" && ev.obj == play:
			playStopIdx = i
		}
	}
	wantHandlers := []uint64{11, 12, 13, 14, 15, 16, 17}
	if !slices.Equal(disconnectedAdapter, wantHandlers) {
		t.Fatalf("disconnected adapter handlers = %v, want %v", disconnectedAdapter, wantHandlers)
	}
	if adapterUnrefIdx == -1 || playStopIdx == -1 {
		t.Fatalf("missing adapter unref (%d) or play stop (%d) in log %+v", adapterUnrefIdx, playStopIdx, log)
	}
}

func TestGSTVideoCallbacksIgnoreClosedStream(t *testing.T) {
	origPrepared := gtkMediaStreamIsPrepared
	origGetError := gtkMediaStreamGetError
	origUpdate := videoGST.gtkUpdate
	origSeekPending := videoGST.gtkSeekPending
	origSeekDone := videoGST.gtkSeekDone
	origLoop := videoGST.gtkLoop
	origEnded := videoGST.gtkEnded
	origError := videoGST.gtkError
	origInvContents := videoGST.invalidateContents
	origInvSize := videoGST.invalidateSize
	origCurrentInfo := videoGST.currentInfo
	t.Cleanup(func() {
		gtkMediaStreamIsPrepared = origPrepared
		gtkMediaStreamGetError = origGetError
		videoGST.gtkUpdate = origUpdate
		videoGST.gtkSeekPending = origSeekPending
		videoGST.gtkSeekDone = origSeekDone
		videoGST.gtkLoop = origLoop
		videoGST.gtkEnded = origEnded
		videoGST.gtkError = origError
		videoGST.invalidateContents = origInvContents
		videoGST.invalidateSize = origInvSize
		videoGST.currentInfo = origCurrentInfo
	})

	fail := func(name string) { t.Errorf("callback invoked %s for closed stream", name) }
	gtkMediaStreamIsPrepared = func(uintptr) int32 { fail("gtkMediaStreamIsPrepared"); return 0 }
	gtkMediaStreamGetError = func(uintptr) uintptr { fail("gtkMediaStreamGetError"); return 0 }
	videoGST.gtkUpdate = func(uintptr, int64) { fail("gtkUpdate") }
	videoGST.gtkSeekPending = func(uintptr) int32 { fail("gtkSeekPending"); return 0 }
	videoGST.gtkSeekDone = func(uintptr) { fail("gtkSeekDone") }
	videoGST.gtkLoop = func(uintptr) int32 { fail("gtkLoop"); return 0 }
	videoGST.gtkEnded = func(uintptr) { fail("gtkEnded") }
	videoGST.gtkError = func(uintptr, uintptr) { fail("gtkError") }
	videoGST.invalidateContents = func(uintptr) { fail("invalidateContents") }
	videoGST.invalidateSize = func(uintptr) { fail("invalidateSize") }
	videoGST.currentInfo = func(uintptr) uintptr { fail("currentInfo"); return 0 }

	const deadStream uintptr = 0xdeadbeef
	delete(gstVideos, deadStream)

	videoTimeChanged(0, 1000, deadStream)
	videoMediaInfo(0, 0x1234, deadStream)
	videoStateChanged(0, 3, deadStream)
	videoSeekDone(0, 1000, deadStream)
	videoStreamEnd(0, deadStream)
	videoStreamBuffer(0, 50, deadStream)
	videoStreamError(0, 0x5678, 0, deadStream)
	videoContentsChanged(0, deadStream)
	videoSizeChanged(0, deadStream)
}

func TestCloseStreamStopsProgressTimer(t *testing.T) {
	origSourceRemove := gSourceRemove
	origDisconnect := gSignalHandlerDisconnect
	origSetPlaying := gtkMediaStreamSetPlaying
	origMediaClear := gtkMediaFileClear
	origUnref := gObjectUnref
	t.Cleanup(func() {
		gSourceRemove = origSourceRemove
		gSignalHandlerDisconnect = origDisconnect
		gtkMediaStreamSetPlaying = origSetPlaying
		gtkMediaFileClear = origMediaClear
		gObjectUnref = origUnref
	})

	var removed []uint32
	gSourceRemove = func(id uint32) { removed = append(removed, id) }
	gSignalHandlerDisconnect = func(uintptr, uint64) {}
	gtkMediaStreamSetPlaying = func(uintptr, int32) {}
	gtkMediaFileClear = func(uintptr) {}
	gObjectUnref = func(uintptr) {}

	w := &window{natives: map[uintptr]*view{}}
	v := &view{id: 1, win: w, video: &video{stream: 0x777}}
	timerData := registerVideo(w, v)
	v.video.timer = 42
	v.video.timerData = timerData
	w.natives[0x777] = v

	w.closeStream(v)

	if !slices.Equal(removed, []uint32{42}) {
		t.Fatalf("removed sources = %v, want [42]", removed)
	}
	if v.video.timer != 0 || v.video.timerData != 0 {
		t.Fatalf("timer not cleared: timer=%d data=%d", v.video.timer, v.video.timerData)
	}
	if _, ok := videoTimers.Load(timerData); ok {
		t.Fatal("timerData remained in videoTimers after closeStream")
	}
}
