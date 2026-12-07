//go:build (darwin && !ios) || (linux && !android && (amd64 || arm64))

package nativeext

import (
	"fmt"

	"github.com/ebitengine/purego"
)

// Supported reports whether the current build target supports loading
// in-process desktop native extensions.
const Supported = true

func openLibrary(path string) (uintptr, error) {
	lib, err := purego.Dlopen(path, purego.RTLD_NOW|purego.RTLD_LOCAL)
	if err != nil {
		return 0, fmt.Errorf("nativeext: dlopen %s: %w", path, err)
	}
	return lib, nil
}

func lookupSymbol(lib uintptr, name string) (uintptr, error) {
	sym, err := purego.Dlsym(lib, name)
	if err != nil {
		return 0, fmt.Errorf("nativeext: dlsym %s: %w", name, ErrNotFound)
	}
	return sym, nil
}

func closeLibrary(lib uintptr) error {
	if lib == 0 {
		return nil
	}
	return purego.Dlclose(lib)
}

//go:uintptrescapes
func callNative(fn uintptr, args ...uintptr) uintptr {
	r, _, _ := purego.SyscallN(fn, args...)
	return r
}

func newNativeCallback(fn any) uintptr {
	return purego.NewCallback(fn)
}
