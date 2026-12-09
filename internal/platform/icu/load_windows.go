//go:build windows

package icu

import (
	"runtime"
	"syscall"
	"unsafe"
)

// load binds icu.dll, which Windows 10 1903 and later ship with unversioned
// symbols. Its functions are cdecl, which syscall's calls make only off 386.
func load() bool {
	if runtime.GOARCH == "386" {
		return false
	}
	dll := syscall.NewLazyDLL("icu.dll")
	if dll.Load() != nil {
		return false
	}
	procs := map[string]*syscall.LazyProc{}
	for _, name := range []string{"ubrk_open", "ubrk_close", "ubrk_first", "ubrk_next", "ubrk_following", "ubrk_preceding"} {
		p := dll.NewProc(name)
		if p.Find() != nil {
			return false
		}
		procs[name] = p
	}
	ubrkOpen = func(kind int32, locale *byte, text *uint16, length int32, status *int32) uintptr {
		r, _, _ := procs["ubrk_open"].Call(uintptr(kind), uintptr(unsafe.Pointer(locale)), uintptr(unsafe.Pointer(text)), uintptr(length), uintptr(unsafe.Pointer(status)))
		return r
	}
	ubrkClose = func(bi uintptr) { procs["ubrk_close"].Call(bi) }
	ubrkFirst = func(bi uintptr) int32 {
		r, _, _ := procs["ubrk_first"].Call(bi)
		return int32(r)
	}
	ubrkNext = func(bi uintptr) int32 {
		r, _, _ := procs["ubrk_next"].Call(bi)
		return int32(r)
	}
	ubrkFollowing = func(bi uintptr, offset int32) int32 {
		r, _, _ := procs["ubrk_following"].Call(bi, uintptr(offset))
		return int32(r)
	}
	ubrkPreceding = func(bi uintptr, offset int32) int32 {
		r, _, _ := procs["ubrk_preceding"].Call(bi, uintptr(offset))
		return int32(r)
	}
	return true
}
