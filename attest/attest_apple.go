//go:build darwin && !nsgowatch

package attest

import (
	"fmt"
	"runtime"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
)

const (
	deviceCheckPath      = "/System/Library/Frameworks/DeviceCheck.framework/DeviceCheck"
	nsUTF8StringEncoding = 4

	// DCError values from DeviceCheck/DCError.h.
	dcErrorUnknownSystemFailure = 0
	dcErrorFeatureUnsupported   = 1
	dcErrorInvalidInput         = 2
	dcErrorInvalidKey           = 3
	dcErrorServerUnavailable    = 4
)

func sel(name string) objc.SEL { return objc.RegisterName(name) }

func responds(obj objc.ID, s objc.SEL) bool {
	return obj != 0 && objc.Send[bool](obj, sel("respondsToSelector:"), s)
}

var (
	dcOnce        sync.Once
	dcLoaded      bool
	dcErrorDomain string
)

func loadDeviceCheck() bool {
	dcOnce.Do(func() {
		lib, err := purego.Dlopen(deviceCheckPath, purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			return
		}
		dcLoaded = objc.GetClass("DCAppAttestService") != 0 || objc.GetClass("DCDevice") != 0
		if addr, err := purego.Dlsym(lib, "DCErrorDomain"); err == nil && addr != 0 {
			if dom := objc.ID(**(**uintptr)(unsafe.Pointer(&addr))); dom != 0 {
				dcErrorDomain = goString(dom)
			}
		}
	})
	return dcLoaded
}

func withAutoreleasePool(fn func()) {
	cls := objc.GetClass("NSAutoreleasePool")
	if cls == 0 {
		fn()
		return
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	pool := objc.ID(cls).Send(sel("alloc")).Send(sel("init"))
	defer pool.Send(sel("drain"))
	fn()
}

// newNSString returns a retained NSString containing s. Callers release it.
func newNSString(s string) objc.ID {
	cls := objc.GetClass("NSString")
	if cls == 0 {
		return 0
	}
	alloc := objc.ID(cls).Send(sel("alloc"))
	if len(s) == 0 {
		return alloc.Send(sel("init"))
	}
	b := []byte(s)
	id := alloc.Send(sel("initWithBytes:length:encoding:"), unsafe.Pointer(unsafe.SliceData(b)), uint(len(b)), uint(nsUTF8StringEncoding))
	runtime.KeepAlive(b)
	return id
}

// newNSData returns a retained NSData copying b. Callers release it.
func newNSData(b []byte) objc.ID {
	cls := objc.GetClass("NSData")
	if cls == 0 {
		return 0
	}
	alloc := objc.ID(cls).Send(sel("alloc"))
	if len(b) == 0 {
		return alloc.Send(sel("init"))
	}
	id := alloc.Send(sel("initWithBytes:length:"), unsafe.Pointer(unsafe.SliceData(b)), uint(len(b)))
	runtime.KeepAlive(b)
	return id
}

func goString(ns objc.ID) string {
	if ns == 0 || !responds(ns, sel("UTF8String")) {
		return ""
	}
	p := objc.Send[*byte](ns, sel("UTF8String"))
	if p == nil {
		return ""
	}
	n := 0
	for *(*byte)(unsafe.Add(unsafe.Pointer(p), n)) != 0 {
		n++
	}
	return string(unsafe.Slice(p, n))
}

func goBytes(data objc.ID) []byte {
	if data == 0 || !responds(data, sel("length")) || !responds(data, sel("bytes")) {
		return nil
	}
	n := objc.Send[uint](data, sel("length"))
	if n == 0 {
		return nil
	}
	p := objc.Send[*byte](data, sel("bytes"))
	if p == nil {
		return nil
	}
	out := make([]byte, n)
	copy(out, unsafe.Slice(p, n))
	return out
}

func mapDCError(domain string, code int, desc string) error {
	base := ErrUnavailable
	if domain == "" || dcErrorDomain == "" || domain == dcErrorDomain {
		switch code {
		case dcErrorFeatureUnsupported:
			base = ErrUnsupported
		case dcErrorInvalidInput:
			base = ErrInvalidInput
		case dcErrorInvalidKey:
			base = ErrInvalidKey
		case dcErrorUnknownSystemFailure, dcErrorServerUnavailable:
			base = ErrUnavailable
		}
	}
	if desc != "" {
		return fmt.Errorf("%w: %s", base, desc)
	}
	return base
}

func nsError(err objc.ID) error {
	if err == 0 {
		return nil
	}
	domain := ""
	if responds(err, sel("domain")) {
		domain = goString(err.Send(sel("domain")))
	}
	code := dcErrorUnknownSystemFailure
	if responds(err, sel("code")) {
		code = objc.Send[int](err, sel("code"))
	}
	desc := ""
	if responds(err, sel("localizedDescription")) {
		desc = goString(err.Send(sel("localizedDescription")))
	}
	return mapDCError(domain, code, desc)
}

func appAttestService() objc.ID {
	cls := objc.GetClass("DCAppAttestService")
	if cls == 0 || !responds(objc.ID(cls), sel("sharedService")) {
		return 0
	}
	return objc.ID(cls).Send(sel("sharedService"))
}

func currentDevice() objc.ID {
	cls := objc.GetClass("DCDevice")
	if cls == 0 || !responds(objc.ID(cls), sel("currentDevice")) {
		return 0
	}
	return objc.ID(cls).Send(sel("currentDevice"))
}

func isObjCSupported(obj objc.ID) bool {
	return obj != 0 && responds(obj, sel("isSupported")) && objc.Send[bool](obj, sel("isSupported"))
}

func platformAppleSupported() bool {
	return true
}

func platformSupported() bool {
	if !loadDeviceCheck() {
		return false
	}
	supported := false
	withAutoreleasePool(func() {
		supported = isObjCSupported(appAttestService()) || isObjCSupported(currentDevice())
	})
	return supported
}

func platformGenerateKey(done func(string, error)) {
	withAutoreleasePool(func() {
		if !loadDeviceCheck() {
			done("", ErrUnsupported)
			return
		}
		svc := appAttestService()
		if !isObjCSupported(svc) || !responds(svc, sel("generateKeyWithCompletionHandler:")) {
			done("", ErrUnsupported)
			return
		}
		var once sync.Once
		finish := func(keyID string, err error) {
			once.Do(func() { done(keyID, err) })
		}
		block := objcblock.New(func(_ objc.Block, keyID, err objc.ID) {
			if err != 0 {
				finish("", nsError(err))
				return
			}
			finish(goString(keyID), nil)
		})
		svc.Send(sel("generateKeyWithCompletionHandler:"), block)
		block.Release()
	})
}

func platformAttestKey(keyID string, clientDataHash []byte, done func([]byte, error)) {
	withAutoreleasePool(func() {
		if !loadDeviceCheck() {
			done(nil, ErrUnsupported)
			return
		}
		svc := appAttestService()
		if !isObjCSupported(svc) || !responds(svc, sel("attestKey:clientDataHash:completionHandler:")) {
			done(nil, ErrUnsupported)
			return
		}
		nsKey := newNSString(keyID)
		defer nsKey.Send(sel("release"))
		nsHash := newNSData(clientDataHash)
		defer nsHash.Send(sel("release"))
		var once sync.Once
		finish := func(data []byte, err error) {
			once.Do(func() { done(data, err) })
		}
		block := objcblock.New(func(_ objc.Block, data, err objc.ID) {
			if err != 0 {
				finish(nil, nsError(err))
				return
			}
			finish(goBytes(data), nil)
		})
		svc.Send(sel("attestKey:clientDataHash:completionHandler:"), nsKey, nsHash, block)
		block.Release()
	})
}

func platformAssert(keyID string, clientDataHash []byte, done func([]byte, error)) {
	withAutoreleasePool(func() {
		if !loadDeviceCheck() {
			done(nil, ErrUnsupported)
			return
		}
		svc := appAttestService()
		if !isObjCSupported(svc) || !responds(svc, sel("generateAssertion:clientDataHash:completionHandler:")) {
			done(nil, ErrUnsupported)
			return
		}
		nsKey := newNSString(keyID)
		defer nsKey.Send(sel("release"))
		nsHash := newNSData(clientDataHash)
		defer nsHash.Send(sel("release"))
		var once sync.Once
		finish := func(data []byte, err error) {
			once.Do(func() { done(data, err) })
		}
		block := objcblock.New(func(_ objc.Block, data, err objc.ID) {
			if err != 0 {
				finish(nil, nsError(err))
				return
			}
			finish(goBytes(data), nil)
		})
		svc.Send(sel("generateAssertion:clientDataHash:completionHandler:"), nsKey, nsHash, block)
		block.Release()
	})
}

func platformDeviceToken(done func([]byte, error)) {
	withAutoreleasePool(func() {
		if !loadDeviceCheck() {
			done(nil, ErrUnsupported)
			return
		}
		dev := currentDevice()
		if !isObjCSupported(dev) || !responds(dev, sel("generateTokenWithCompletionHandler:")) {
			done(nil, ErrUnsupported)
			return
		}
		var once sync.Once
		finish := func(token []byte, err error) {
			once.Do(func() { done(token, err) })
		}
		block := objcblock.New(func(_ objc.Block, data, err objc.ID) {
			if err != 0 {
				finish(nil, nsError(err))
				return
			}
			finish(goBytes(data), nil)
		})
		dev.Send(sel("generateTokenWithCompletionHandler:"), block)
		block.Release()
	})
}

func platformIntegrityToken(_ string, done func(string, error)) {
	done("", ErrUnsupported)
}
