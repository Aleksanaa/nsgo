//go:build darwin

package apple

import (
	"os"
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/ebitengine/purego"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

var (
	memoryOnce    sync.Once
	procPidRusage func(pid, flavor int32, buffer unsafe.Pointer) int32
)

// rusageInfoV2 is libproc's rusage_info_v2, the flavor whose physical
// footprint Activity Monitor shows.
type rusageInfoV2 struct {
	UUID                [16]byte
	UserTime            uint64
	SystemTime          uint64
	PkgIdleWkups        uint64
	InterruptWkups      uint64
	Pageins             uint64
	WiredSize           uint64
	ResidentSize        uint64
	PhysFootprint       uint64
	ProcStartAbstime    uint64
	ProcExitAbstime     uint64
	ChildUserTime       uint64
	ChildSystemTime     uint64
	ChildPkgIdleWkups   uint64
	ChildInterruptWkups uint64
	ChildPageins        uint64
	ChildElapsedAbstime uint64
	DiskIOBytesRead     uint64
	DiskIOBytesWritten  uint64
}

// ProcessMemory returns the process' physical footprint in bytes: the dirty
// and compressed memory it owns, what Activity Monitor shows and what the
// system judges it by under memory pressure (unlike the resident size, it
// leaves out the frameworks' clean pages every process maps).
func ProcessMemory() (uint64, bool) {
	memoryOnce.Do(func() {
		purego.RegisterLibFunc(&procPidRusage, load("/usr/lib/libSystem.B.dylib"), "proc_pid_rusage")
	})
	const rusageInfoV2Flavor = 2
	info := new(rusageInfoV2)
	status := procPidRusage(int32(os.Getpid()), rusageInfoV2Flavor, unsafe.Pointer(info))
	if status != 0 {
		return 0, false
	}
	return info.PhysFootprint, true
}

const (
	dispatchMemoryPressureWarn     uintptr = 0x02
	dispatchMemoryPressureCritical uintptr = 0x04
)

var (
	memPressureOnce    sync.Once
	memPressureType    uintptr
	dispatchSourceNew  func(kind, handle, mask, queue uintptr) uintptr
	dispatchSourceData func(source uintptr) uintptr
	dispatchSetCtx     func(obj, ctx uintptr)
	dispatchSetEvent   func(source, fn uintptr)
	dispatchSetCancel  func(source, fn uintptr)
	dispatchResume     func(obj uintptr)
	dispatchCancel     func(source uintptr)
	dispatchRelease    func(obj uintptr)
	dispatchQueueNew   func(label string, attr uintptr) uintptr
	memPressureEventCB uintptr
	memPressureCancel  uintptr

	memPressureMu       sync.Mutex
	memPressureNext     uintptr
	memPressureWatchers = map[uintptr]*memPressureWatcher{}
)

type memPressureWatcher struct {
	source  uintptr
	queue   uintptr
	fn      func(driver.MemoryPressure)
	stopped atomic.Bool
}

func initMemoryPressure() {
	memPressureOnce.Do(func() {
		lib := load("/usr/lib/libSystem.B.dylib")
		memPressureType = symbol(lib, "_dispatch_source_type_memorypressure")
		purego.RegisterLibFunc(&dispatchSourceNew, lib, "dispatch_source_create")
		purego.RegisterLibFunc(&dispatchSourceData, lib, "dispatch_source_get_data")
		purego.RegisterLibFunc(&dispatchSetCtx, lib, "dispatch_set_context")
		purego.RegisterLibFunc(&dispatchSetEvent, lib, "dispatch_source_set_event_handler_f")
		purego.RegisterLibFunc(&dispatchSetCancel, lib, "dispatch_source_set_cancel_handler_f")
		purego.RegisterLibFunc(&dispatchResume, lib, "dispatch_resume")
		purego.RegisterLibFunc(&dispatchCancel, lib, "dispatch_source_cancel")
		purego.RegisterLibFunc(&dispatchRelease, lib, "dispatch_release")
		purego.RegisterLibFunc(&dispatchQueueNew, lib, "dispatch_queue_create")
		memPressureEventCB = purego.NewCallback(func(ctx uintptr) {
			memPressureMu.Lock()
			w := memPressureWatchers[ctx]
			memPressureMu.Unlock()
			if w == nil || w.stopped.Load() {
				return
			}
			if level, ok := memoryPressureFromDispatchFlags(dispatchSourceData(w.source)); ok {
				w.fn(level)
			}
		})
		memPressureCancel = purego.NewCallback(func(ctx uintptr) {
			memPressureMu.Lock()
			w := memPressureWatchers[ctx]
			delete(memPressureWatchers, ctx)
			memPressureMu.Unlock()
			if w != nil {
				dispatchRelease(w.source)
				dispatchRelease(w.queue)
			}
		})
	})
}

func memoryPressureFromDispatchFlags(flags uintptr) (driver.MemoryPressure, bool) {
	switch {
	case flags&dispatchMemoryPressureCritical != 0:
		return driver.MemoryPressureCritical, true
	case flags&dispatchMemoryPressureWarn != 0:
		return driver.MemoryPressureWarning, true
	default:
		return 0, false
	}
}

// ObserveMemoryPressure installs a DISPATCH_SOURCE_TYPE_MEMORYPRESSURE source
// and calls fn when the system reports warning or critical memory pressure,
// until the returned function cancels it. Callbacks run on a private serial
// dispatch queue.
func ObserveMemoryPressure(fn func(driver.MemoryPressure)) func() {
	if fn == nil {
		return func() {}
	}
	initMemoryPressure()
	queue := dispatchQueueNew("dev.oneo.nsgo.memorypressure", 0)
	if queue == 0 {
		return func() {}
	}
	source := dispatchSourceNew(memPressureType, 0, dispatchMemoryPressureWarn|dispatchMemoryPressureCritical, queue)
	if source == 0 {
		dispatchRelease(queue)
		return func() {}
	}
	w := &memPressureWatcher{source: source, queue: queue, fn: fn}
	memPressureMu.Lock()
	memPressureNext++
	id := memPressureNext
	memPressureWatchers[id] = w
	memPressureMu.Unlock()

	dispatchSetCtx(source, id)
	dispatchSetEvent(source, memPressureEventCB)
	dispatchSetCancel(source, memPressureCancel)
	dispatchResume(source)

	return sync.OnceFunc(func() {
		w.stopped.Store(true)
		dispatchCancel(source)
	})
}
