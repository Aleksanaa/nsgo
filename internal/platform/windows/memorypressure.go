//go:build windows

package windows

import (
	"sync"
	"time"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

var (
	createMemoryResourceNotification = kernel32.NewProc("CreateMemoryResourceNotification")
	queryMemoryResourceNotification  = kernel32.NewProc("QueryMemoryResourceNotification")
	globalMemoryStatusEx             = kernel32.NewProc("GlobalMemoryStatusEx")
	memCreateEventW                  = kernel32.NewProc("CreateEventW")
	memSetEvent                      = kernel32.NewProc("SetEvent")
	memWaitForMultipleObjects        = kernel32.NewProc("WaitForMultipleObjects")
	memWaitForSingleObject           = kernel32.NewProc("WaitForSingleObject")
)

type memoryStatusEx struct {
	Length               uint32
	MemoryLoad           uint32
	TotalPhys            uint64
	AvailPhys            uint64
	TotalPageFile        uint64
	AvailPageFile        uint64
	TotalVirtual         uint64
	AvailVirtual         uint64
	AvailExtendedVirtual uint64
}

func currentMemoryPressureLevel() driver.MemoryPressure {
	var st memoryStatusEx
	st.Length = uint32(unsafe.Sizeof(st))
	if r, _, _ := globalMemoryStatusEx.Call(uintptr(unsafe.Pointer(&st))); r != 0 {
		return windowsMemoryPressureLevel(st.MemoryLoad)
	}
	return driver.MemoryPressureWarning
}

func (w *window) watchMemoryPressure() {
	if w.surfaceID != 0 || w.memPressureStop != nil {
		return
	}
	const lowMemoryResourceNotification = 0
	lowMem, _, _ := createMemoryResourceNotification.Call(lowMemoryResourceNotification)
	if lowMem == 0 {
		return
	}
	// Manual-reset unsignaled event used to wake the watcher goroutine on shutdown.
	stopEvt, _, _ := memCreateEventW.Call(0, 1, 0, 0)
	if stopEvt == 0 {
		closeHandle.Call(lowMem)
		return
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer closeHandle.Call(lowMem)
		defer closeHandle.Call(stopEvt)

		const (
			waitObject0 = 0
			waitObject1 = 1
			waitTimeout = 0x00000102
			infinite    = 0xFFFFFFFF
			pollMs      = 5000
			cooldown    = 30 * time.Second
		)
		handles := [2]uintptr{stopEvt, lowMem}
		for {
			r, _, _ := memWaitForMultipleObjects.Call(2, uintptr(unsafe.Pointer(&handles[0])), 0, infinite)
			if r != waitObject1 {
				return
			}
			if w.engine != nil {
				level := currentMemoryPressureLevel()
				w.engine.Dispatch(driver.Event{Kind: driver.EventMemoryPressure, Index: int(level)})
			}
			// LowMemoryResourceNotification stays signaled while memory remains low.
			// Wait for recovery or a cooldown before re-notifying so we never spin.
			firedAt := time.Now()
			for {
				wr, _, _ := memWaitForSingleObject.Call(stopEvt, pollMs)
				if wr != waitTimeout {
					return
				}
				var low int32
				if q, _, _ := queryMemoryResourceNotification.Call(lowMem, uintptr(unsafe.Pointer(&low))); q == 0 || low == 0 {
					break
				}
				if time.Since(firedAt) >= cooldown {
					break
				}
			}
		}
	}()
	w.memPressureStop = sync.OnceFunc(func() {
		memSetEvent.Call(stopEvt)
		<-done
	})
}

func (w *window) stopMemoryPressure() {
	if w.memPressureStop != nil {
		w.memPressureStop()
		w.memPressureStop = nil
	}
}
