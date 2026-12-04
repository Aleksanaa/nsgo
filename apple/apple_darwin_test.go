//go:build darwin && !ios

package apple_test

import (
	"os"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/apple"
)

var (
	sel                  = objc.RegisterName
	objcInitWeak         func(location *objc.ID, obj objc.ID) objc.ID
	objcLoadWeakRetained func(location *objc.ID) objc.ID
	objcDestroyWeak      func(location *objc.ID)
)

func class(name string) objc.ID { return objc.ID(objc.GetClass(name)) }

func TestMain(m *testing.M) {
	if _, err := purego.Dlopen("/System/Library/Frameworks/Foundation.framework/Foundation", purego.RTLD_NOW|purego.RTLD_GLOBAL); err != nil {
		panic(err)
	}
	runtimeLib, err := purego.Dlopen("/usr/lib/libobjc.A.dylib", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		panic(err)
	}
	purego.RegisterLibFunc(&objcInitWeak, runtimeLib, "objc_initWeak")
	purego.RegisterLibFunc(&objcLoadWeakRetained, runtimeLib, "objc_loadWeakRetained")
	purego.RegisterLibFunc(&objcDestroyWeak, runtimeLib, "objc_destroyWeak")
	os.Exit(m.Run())
}

func isMainThread() bool { return byte(class("NSThread").Send(sel("isMainThread"))) != 0 }

// churn moves the calling goroutine's stack and collects garbage several times.
func churn() {
	for range 4 {
		growStack(4096)
		runtime.GC()
	}
}

//go:noinline
func growStack(n int) int {
	var pad [128]byte
	pad[n%len(pad)] = byte(n)
	if n == 0 {
		return int(pad[0])
	}
	return growStack(n-1) + int(pad[n%len(pad)])
}

func TestNewBlockRunsOnAnotherThreadAfterGCAndStackGrowth(t *testing.T) {
	queue := class("NSOperationQueue").Send(sel("new"))
	defer queue.Send(sel("release"))
	queue.Send(sel("setSuspended:"), true)
	offset := new(int64)
	*offset = 40
	ran := make(chan int64, 2)
	cleaned := make(chan struct{}, 2)
	block := apple.NewBlockWithCleanup(func(objc.Block) {
		value := *offset + 2
		if isMainThread() {
			value = -1
		}
		ran <- value
	}, func() { cleaned <- struct{}{} })
	apple.WithAutoreleasePool(func() { queue.Send(sel("addOperationWithBlock:"), block) })
	// The queue copied the block, so only its copy keeps the callback from here on.
	block.Release()
	churn()
	queue.Send(sel("setSuspended:"), false)
	select {
	case got := <-ran:
		if got != 42 {
			t.Fatalf("the block ran with %d, want 42 off the main thread", got)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the operation queue did not run the block")
	}
	queue.Send(sel("waitUntilAllOperationsAreFinished"))
	select {
	case <-cleaned:
	case <-time.After(10 * time.Second):
		t.Fatal("cleanup did not run after the queue released the block")
	}
	select {
	case <-cleaned:
		t.Fatal("cleanup ran twice")
	case <-time.After(100 * time.Millisecond):
	}
	select {
	case <-ran:
		t.Fatal("the block ran twice")
	default:
	}
}

func TestNewBlockReceivesItsArgumentsFromFoundation(t *testing.T) {
	const n = 64
	var mu sync.Mutex
	seen := make([]int64, n)
	calls := 0
	offset := new(int64)
	*offset = 1000
	block := apple.NewBlock(func(_ objc.Block, number objc.ID, index uint, stop *bool) {
		value := int64(number.Send(sel("longLongValue")))
		mu.Lock()
		defer mu.Unlock()
		calls++
		if index < n {
			seen[index] = value + *offset
		}
	})
	defer block.Release()
	churn()
	apple.WithAutoreleasePool(func() {
		numbers := class("NSMutableArray").Send(sel("array"))
		for i := range n {
			numbers.Send(sel("addObject:"), class("NSNumber").Send(sel("numberWithLongLong:"), int64(i*3)))
		}
		const enumerationConcurrent = 1
		numbers.Send(sel("enumerateObjectsWithOptions:usingBlock:"), uint(enumerationConcurrent), block)
	})
	// The enumeration's threads wrote these under mu; only native code orders those writes before this read.
	mu.Lock()
	defer mu.Unlock()
	if calls != n {
		t.Fatalf("the block ran %d times, want %d", calls, n)
	}
	for i, got := range seen {
		if want := int64(i*3) + 1000; got != want {
			t.Fatalf("element %d: the block saw %d, want %d", i, got, want)
		}
	}
}

func TestWithAutoreleasePoolDrainsWhatItAutoreleases(t *testing.T) {
	alive := func(weak *objc.ID) bool {
		object := objcLoadWeakRetained(weak)
		if object == 0 {
			return false
		}
		object.Send(sel("release"))
		return true
	}
	done := make(chan string, 1)
	go func() {
		weak := new(objc.ID)
		defer runtime.KeepAlive(weak)
		inside := false
		apple.WithAutoreleasePool(func() {
			object := class("NSObject").Send(sel("new"))
			objcInitWeak(weak, object)
			object.Send(sel("autorelease"))
			inside = alive(weak)
		})
		after := alive(weak)
		objcDestroyWeak(weak)
		switch {
		case !inside:
			done <- "the object was released before the pool drained"
		case after:
			done <- "the pool did not release the autoreleased object"
		default:
			done <- ""
		}
	}()
	if msg := <-done; msg != "" {
		t.Fatal(msg)
	}
}
