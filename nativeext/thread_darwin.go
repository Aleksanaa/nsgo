//go:build darwin && !ios

package nativeext

import (
	"sync"

	"github.com/ebitengine/purego"
)

var (
	darwinThreadOnce sync.Once
	pthreadSelf      func() uintptr
)

func currentThreadID() uint64 {
	darwinThreadOnce.Do(func() {
		if sym, err := purego.Dlsym(purego.RTLD_DEFAULT, "pthread_self"); err == nil && sym != 0 {
			purego.RegisterFunc(&pthreadSelf, sym)
		}
	})
	if pthreadSelf == nil {
		return 0
	}
	return uint64(pthreadSelf())
}
