//go:build darwin

package cloud

import (
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
)

func init() { runtime.LockOSThread() }

var (
	testAppleOnce        sync.Once
	pthreadSelfFn        func() uintptr
	objcInitWeak         func(location *objc.ID, obj objc.ID) objc.ID
	objcLoadWeakRetained func(location *objc.ID) objc.ID
	objcDestroyWeak      func(location *objc.ID)
)

func initTestAppleRuntime(t *testing.T) {
	t.Helper()
	initApple()
	testAppleOnce.Do(func() {
		sysLib, err := purego.Dlopen("/usr/lib/libSystem.B.dylib", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err == nil {
			purego.RegisterLibFunc(&pthreadSelfFn, sysLib, "pthread_self")
		}
		objcLib, err := purego.Dlopen("/usr/lib/libobjc.A.dylib", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err == nil {
			purego.RegisterLibFunc(&objcInitWeak, objcLib, "objc_initWeak")
			purego.RegisterLibFunc(&objcLoadWeakRetained, objcLib, "objc_loadWeakRetained")
			purego.RegisterLibFunc(&objcDestroyWeak, objcLib, "objc_destroyWeak")
		}
	})
}

var testMainLoop struct {
	running sync.Mutex
	holds   atomic.Int32
	wake    chan struct{}
}

func holdMainLoop() func() {
	if testMainLoop.holds.Add(1) == 1 {
		select {
		case testMainLoop.wake <- struct{}{}:
		default:
		}
	}
	var once sync.Once
	return func() {
		once.Do(func() {
			if testMainLoop.holds.Add(-1) == 0 {
				testMainLoop.running.Lock()
				testMainLoop.running.Unlock()
			}
		})
	}
}

func TestMain(m *testing.M) {
	testMainLoop.wake = make(chan struct{}, 1)
	initApple()
	go func() { os.Exit(m.Run()) }()
	loopCls := objc.GetClass("NSRunLoop")
	portCls := objc.GetClass("NSMachPort")
	dateCls := objc.GetClass("NSDate")
	if loopCls == 0 || portCls == 0 || dateCls == 0 {
		select {}
	}
	loop := objc.ID(loopCls).Send(sel("mainRunLoop"))
	mode := newNSString("kCFRunLoopDefaultMode")
	defer mode.Send(selRelease)
	loop.Send(sel("addPort:forMode:"), objc.ID(portCls).Send(sel("port")), mode)
	for {
		if testMainLoop.holds.Load() == 0 {
			<-testMainLoop.wake
			continue
		}
		testMainLoop.running.Lock()
		if testMainLoop.holds.Load() > 0 {
			withAutoreleasePool(func() {
				until := objc.ID(dateCls).Send(sel("dateWithTimeIntervalSinceNow:"), 0.02)
				loop.Send(sel("runMode:beforeDate:"), mode, until)
			})
		}
		testMainLoop.running.Unlock()
	}
}

func drainMainQueue(t *testing.T) {
	t.Helper()
	mainQ := defaultAppleMainQueue()
	if mainQ == 0 {
		return
	}
	done := make(chan struct{})
	block := objcblock.New(func(_ objc.Block) {
		close(done)
	})
	mainQ.Send(sel("addOperationWithBlock:"), block)
	block.Release()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for NSOperationQueue.mainQueue to drain")
	}
}

func TestAppleAutoreleasePoolLocksOSThread(t *testing.T) {
	initTestAppleRuntime(t)
	if pthreadSelfFn == nil {
		t.Skip("pthread_self unavailable")
	}
	prev := runtime.GOMAXPROCS(max(runtime.GOMAXPROCS(0), 4))
	defer runtime.GOMAXPROCS(prev)

	dir := t.TempDir()
	var mu sync.Mutex
	var wg sync.WaitGroup
	var threadMismatches atomic.Int64

	const workers = 8
	const iters = 32
	for worker := range workers {
		wg.Go(func() {
			for i := range iters {
				withAutoreleasePool(func() {
					before := pthreadSelfFn()
					// Allocate autoreleased Foundation objects inside the pool.
					_ = fileURLForPath(filepath.Join(dir, "probe.bin"))

					// Force blocking I/O, mutex contention, and scheduler yields that
					// would migrate an unlocked goroutine across OS threads.
					p := filepath.Join(dir, "io.bin")
					_ = writeAtomicFile(p, []byte("payload"))
					_, _ = os.ReadFile(p)
					mu.Lock()
					runtime.Gosched()
					mu.Unlock()
					if (worker+i)%4 == 0 {
						time.Sleep(time.Millisecond)
					}

					after := pthreadSelfFn()
					if before != after {
						threadMismatches.Add(1)
					}
				})
			}
		})
	}
	wg.Wait()

	if got := threadMismatches.Load(); got != 0 {
		t.Fatalf("goroutine migrated OS thread inside withAutoreleasePool %d times", got)
	}
}

func TestAppleMetadataQueryStopBeforeStartNoUAF(t *testing.T) {
	initTestAppleRuntime(t)
	if objcInitWeak == nil || objcLoadWeakRetained == nil || objcDestroyWeak == nil {
		t.Skip("libobjc weak reference helpers unavailable")
	}

	centerCls := objc.GetClass("NSNotificationCenter")
	opQueueCls := objc.GetClass("NSOperationQueue")
	if centerCls == 0 || opQueueCls == 0 {
		t.Skip("Foundation classes unavailable")
	}
	center := objc.ID(centerCls).Send(sel("defaultCenter"))

	queue := objc.ID(opQueueCls).Send(sel("new"))
	defer queue.Send(selRelease)
	queue.Send(sel("setMaxConcurrentOperationCount:"), 1)
	queue.Send(sel("setSuspended:"), true)

	origQueue := appleMainQueue
	appleMainQueue = func() objc.ID { return queue }
	defer func() { appleMainQueue = origQueue }()

	// Install a watcher and start NSMetadataQuery while the serial queue is suspended.
	appleWatch.mu.Lock()
	if appleWatch.watchers == nil {
		appleWatch.watchers = map[uint64]func(ChangeEvent){}
	}
	appleWatch.nextID++
	id := appleWatch.nextID
	appleWatch.watchers[id] = func(ChangeEvent) {}
	appleWatch.generation++
	gen := appleWatch.generation
	appleWatch.mu.Unlock()

	withAutoreleasePool(func() {
		startAppleMetadataQuery(center, gen)
	})

	appleWatch.mu.Lock()
	query := appleWatch.mdQuery
	appleWatch.mu.Unlock()
	if query == 0 {
		t.Fatal("expected startAppleMetadataQuery to install mdQuery")
	}

	var weakQuery objc.ID
	objcInitWeak(&weakQuery, query)
	defer objcDestroyWeak(&weakQuery)

	// Stop the watcher BEFORE the queued startBlock has executed.
	appleWatch.mu.Lock()
	delete(appleWatch.watchers, id)
	appleWatch.generation++
	kvObs, q, mdObs := detachAppleObserversLocked()
	appleWatch.mu.Unlock()
	stopAppleObservers(kvObs, q, mdObs)

	// query must remain alive while startBlock and stopBlock are queued (no UAF).
	if alive := objcLoadWeakRetained(&weakQuery); alive == 0 {
		t.Fatal("NSMetadataQuery was deallocated while main-queue start/stop blocks were still pending")
	} else {
		alive.Send(selRelease)
	}

	// Resume the queue; startBlock must observe cancellation and skip startQuery,
	// and stopBlock must run stopQuery + release.
	var startedAfterCancel atomic.Bool
	checkBlock := objcblock.New(func(_ objc.Block) {
		if alive := objcLoadWeakRetained(&weakQuery); alive != 0 {
			if objc.Send[bool](alive, sel("isStarted")) {
				startedAfterCancel.Store(true)
			}
			alive.Send(selRelease)
		}
	})
	queue.Send(sel("addOperationWithBlock:"), checkBlock)
	checkBlock.Release()

	queue.Send(sel("setSuspended:"), false)
	queue.Send(sel("waitUntilAllOperationsAreFinished"))

	if startedAfterCancel.Load() {
		t.Fatal("cancelled NSMetadataQuery was started after stop")
	}
	if alive := objcLoadWeakRetained(&weakQuery); alive != 0 {
		alive.Send(selRelease)
		t.Fatal("NSMetadataQuery leaked after startBlock and stopBlock drained")
	}
}

func TestAppleMetadataQueryABAGenerationCancelsStaleStart(t *testing.T) {
	initTestAppleRuntime(t)
	if objcInitWeak == nil || objcLoadWeakRetained == nil || objcDestroyWeak == nil {
		t.Skip("libobjc weak reference helpers unavailable")
	}

	centerCls := objc.GetClass("NSNotificationCenter")
	opQueueCls := objc.GetClass("NSOperationQueue")
	if centerCls == 0 || opQueueCls == 0 {
		t.Skip("Foundation classes unavailable")
	}
	center := objc.ID(centerCls).Send(sel("defaultCenter"))

	queue := objc.ID(opQueueCls).Send(sel("new"))
	defer queue.Send(selRelease)
	queue.Send(sel("setMaxConcurrentOperationCount:"), 1)
	queue.Send(sel("setSuspended:"), true)

	origQueue := appleMainQueue
	appleMainQueue = func() objc.ID { return queue }
	defer func() { appleMainQueue = origQueue }()

	// Session 1 starts while the queue is suspended.
	appleWatch.mu.Lock()
	if appleWatch.watchers == nil {
		appleWatch.watchers = map[uint64]func(ChangeEvent){}
	}
	appleWatch.nextID++
	id1 := appleWatch.nextID
	appleWatch.watchers[id1] = func(ChangeEvent) {}
	appleWatch.generation++
	gen1 := appleWatch.generation
	appleWatch.mu.Unlock()

	withAutoreleasePool(func() {
		startAppleMetadataQuery(center, gen1)
	})

	appleWatch.mu.Lock()
	query1 := appleWatch.mdQuery
	appleWatch.mu.Unlock()
	if query1 == 0 {
		t.Fatal("expected session 1 mdQuery")
	}
	var weak1 objc.ID
	objcInitWeak(&weak1, query1)
	defer objcDestroyWeak(&weak1)

	// Session 1 stops and Session 2 immediately starts before queue drains (ABA).
	appleWatch.mu.Lock()
	delete(appleWatch.watchers, id1)
	appleWatch.generation++
	kv1, q1, md1 := detachAppleObserversLocked()
	appleWatch.nextID++
	id2 := appleWatch.nextID
	appleWatch.watchers[id2] = func(ChangeEvent) {}
	appleWatch.generation++
	gen2 := appleWatch.generation
	appleWatch.mu.Unlock()

	stopAppleObservers(kv1, q1, md1)
	withAutoreleasePool(func() {
		startAppleMetadataQuery(center, gen2)
	})

	appleWatch.mu.Lock()
	query2 := appleWatch.mdQuery
	appleWatch.mu.Unlock()
	if query2 == 0 || query2 == query1 {
		t.Fatalf("expected distinct session 2 mdQuery, got query1=%v query2=%v", query1, query2)
	}
	var weak2 objc.ID
	objcInitWeak(&weak2, query2)
	defer objcDestroyWeak(&weak2)

	// Stop session 2 as well before draining so all queries cleanly finish and deallocate.
	appleWatch.mu.Lock()
	delete(appleWatch.watchers, id2)
	appleWatch.generation++
	kv2, q2, md2 := detachAppleObserversLocked()
	appleWatch.mu.Unlock()
	stopAppleObservers(kv2, q2, md2)

	queue.Send(sel("setSuspended:"), false)
	queue.Send(sel("waitUntilAllOperationsAreFinished"))

	if alive := objcLoadWeakRetained(&weak1); alive != 0 {
		alive.Send(selRelease)
		t.Fatal("session 1 NSMetadataQuery leaked after ABA cancellation")
	}
	if alive := objcLoadWeakRetained(&weak2); alive != 0 {
		alive.Send(selRelease)
		t.Fatal("session 2 NSMetadataQuery leaked after stop")
	}
}

func TestAppleConcurrentCloudAndWatchStress(t *testing.T) {
	initTestAppleRuntime(t)
	prev := runtime.GOMAXPROCS(max(runtime.GOMAXPROCS(0), 4))
	defer runtime.GOMAXPROCS(prev)

	release := holdMainLoop()
	defer release()

	centerCls := objc.GetClass("NSNotificationCenter")
	var center objc.ID
	if centerCls != 0 {
		center = objc.ID(centerCls).Send(sel("defaultCenter"))
	}

	var wg sync.WaitGroup

	// 1. Concurrent cloud KV/file operations under GOMAXPROCS > 1.
	for range 4 {
		wg.Go(func() {
			for range 25 {
				_, _ = platformGet("stress-key")
				_, _ = platformReadFile("stress.bin")
				_ = platformWriteFile("stress.bin", []byte("data"))
				_, _ = platformListFiles()
			}
		})
	}

	// 2. Concurrent platformWatchChanges start/stop loops.
	for range 4 {
		wg.Go(func() {
			for range 30 {
				stop := platformWatchChanges(func(ChangeEvent) {})
				runtime.Gosched()
				stop()
			}
		})
	}

	// 3. Direct NSMetadataQuery start/stop stress against real NSOperationQueue.mainQueue
	// so the metadata query path is exercised even on hosts without iCloud entitlements.
	if center != 0 {
		for range 4 {
			wg.Go(func() {
				for range 20 {
					appleWatch.mu.Lock()
					if appleWatch.watchers == nil {
						appleWatch.watchers = map[uint64]func(ChangeEvent){}
					}
					appleWatch.nextID++
					id := appleWatch.nextID
					appleWatch.watchers[id] = func(ChangeEvent) {}
					needStart := len(appleWatch.watchers) == 1
					var gen uint64
					if needStart {
						appleWatch.generation++
						gen = appleWatch.generation
					}
					appleWatch.mu.Unlock()

					if needStart {
						withAutoreleasePool(func() {
							startAppleMetadataQuery(center, gen)
						})
					}
					runtime.Gosched()

					appleWatch.mu.Lock()
					delete(appleWatch.watchers, id)
					var kvObs, q objc.ID
					var mdObs []objc.ID
					if len(appleWatch.watchers) == 0 {
						appleWatch.generation++
						kvObs, q, mdObs = detachAppleObserversLocked()
					}
					appleWatch.mu.Unlock()
					if kvObs != 0 || q != 0 || len(mdObs) > 0 {
						stopAppleObservers(kvObs, q, mdObs)
					}
				}
			})
		}
	}

	wg.Wait()
	drainMainQueue(t)

	appleWatch.mu.Lock()
	remainingWatchers := len(appleWatch.watchers)
	remainingQuery := appleWatch.mdQuery
	appleWatch.mu.Unlock()
	if remainingWatchers != 0 || remainingQuery != 0 {
		t.Fatalf("leaked watch state after stress: watchers=%d mdQuery=%v", remainingWatchers, remainingQuery)
	}
}
