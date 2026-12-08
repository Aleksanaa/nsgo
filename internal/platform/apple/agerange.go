//go:build darwin

package apple

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// Declared Age Range on iOS 26+ (core.RequestAgeRange): Apple's AgeRangeService has no Objective-C interface, so nsgo build puts a small Swift framework (NSGoDeclaredAgeRange, cmd/nsgo/agerange) among the bundle's frameworks when nsgo.yaml sets ios.declared_age_range. Apps without it link none of it and report Environment.AgeRange false.

const ageRangeLibrary = "NSGoDeclaredAgeRange.framework/NSGoDeclaredAgeRange"

var ageRange struct {
	mu    sync.Mutex
	call  func(id uint32, request string)
	calls map[uint32]ageRangeCall
	next  uint32
}

type ageRangeCall struct {
	count    uint32
	dispatch func(driver.Event)
}

var (
	ageRangeAvailableOnce sync.Once
	ageRangeAvailableVal  bool
)

// AgeRangeAvailable is Environment.AgeRange on iOS: whether the host is iOS 26+ and the bundle includes NSGoDeclaredAgeRange. Checking file presence avoids loading DeclaredAgeRange or encoding/json into apps that never request an age range.
func AgeRangeAvailable() bool {
	ageRangeAvailableOnce.Do(func() {
		if OSVersion().Major < 26 {
			return
		}
		frameworks := GoString(objc.ID(Class("NSBundle")).Send(sel("mainBundle")).Send(sel("privateFrameworksPath")))
		if frameworks == "" {
			return
		}
		if _, err := os.Stat(filepath.Join(frameworks, ageRangeLibrary)); err == nil {
			ageRangeAvailableVal = true
		}
	})
	return ageRangeAvailableVal
}

var (
	loadAgeRangeOnce sync.Once
	loadAgeRangeOK   bool
)

func loadAgeRange() bool {
	loadAgeRangeOnce.Do(func() {
		if OSVersion().Major < 26 {
			return
		}
		frameworks := GoString(objc.ID(Class("NSBundle")).Send(sel("mainBundle")).Send(sel("privateFrameworksPath")))
		if frameworks == "" {
			return
		}
		path := filepath.Join(frameworks, ageRangeLibrary)
		lib, err := purego.Dlopen(path, purego.RTLD_LOCAL|purego.RTLD_NOW)
		if err != nil {
			if _, statErr := os.Stat(path); statErr == nil {
				log.Printf("nsgo: declared age range is unavailable: %v", err)
			}
			return
		}
		var start func(answer uintptr)
		for _, f := range []struct {
			fn   any
			name string
		}{{&start, "nsgo_agerange_start"}, {&ageRange.call, "nsgo_agerange_call"}} {
			if _, err := purego.Dlsym(lib, f.name); err != nil {
				log.Printf("nsgo: declared age range is unavailable: the app's NSGoDeclaredAgeRange has no %s: build it again", f.name)
				return
			}
			purego.RegisterLibFunc(f.fn, lib, f.name)
		}
		start(purego.NewCallback(ageRangeAnswered))
		loadAgeRangeOK = true
	})
	return loadAgeRangeOK
}

func ageRangeAnswered(id uint32, data *byte, n int) {
	var a ageRangeAnswer
	if err := json.Unmarshal(unsafe.Slice(data, n), &a); err != nil {
		a = ageRangeAnswer{Error: driver.AgeRangeFailed, Message: err.Error()}
	}
	ageRange.mu.Lock()
	c, ok := ageRange.calls[id]
	delete(ageRange.calls, id)
	ageRange.mu.Unlock()
	if ok {
		c.dispatch(driver.Event{Kind: driver.EventAgeRange, Count: c.count, Data: a.driver()})
	}
}

// HandleAgeRange carries out an ItemAgeRange through NSGoDeclaredAgeRange, answering through dispatch.
func HandleAgeRange(it *driver.MountItem, presentation objc.ID, dispatch func(driver.Event)) {
	if !loadAgeRange() {
		dispatch(driver.Event{Kind: driver.EventAgeRange, Count: it.Count, Data: &driver.AgeRangeAnswer{Error: driver.AgeRangeUnsupported}})
		return
	}
	r := it.AgeRange()
	var gates []int
	if r != nil {
		gates = r.Gates
	}
	if len(gates) < 1 || len(gates) > 3 {
		dispatch(driver.Event{Kind: driver.EventAgeRange, Count: it.Count, Data: &driver.AgeRangeAnswer{
			Error:   driver.AgeRangeInvalidRequest,
			Message: "Declared Age Range requires 1 to 3 age gates",
		}})
		return
	}
	data, err := json.Marshal(ageRangeRequest{Gates: gates, Presentation: uint64(presentation)})
	if err != nil {
		dispatch(driver.Event{Kind: driver.EventAgeRange, Count: it.Count, Data: &driver.AgeRangeAnswer{Error: driver.AgeRangeFailed, Message: err.Error()}})
		return
	}
	ageRange.mu.Lock()
	ageRange.next++
	if ageRange.next == 0 {
		ageRange.next = 1
	}
	id := ageRange.next
	if ageRange.calls == nil {
		ageRange.calls = map[uint32]ageRangeCall{}
	}
	ageRange.calls[id] = ageRangeCall{count: it.Count, dispatch: dispatch}
	ageRange.mu.Unlock()
	ageRange.call(id, string(data))
}

type ageRangeRequest struct {
	Gates        []int  `json:"gates"`
	Presentation uint64 `json:"presentation,omitempty"`
}

type ageRangeAnswer struct {
	Error    string `json:"error"`
	Message  string `json:"message"`
	Lower    int    `json:"lower"`
	Upper    int    `json:"upper"`
	Declared string `json:"declared"`
	Declined bool   `json:"declined"`
}

func (a *ageRangeAnswer) driver() *driver.AgeRangeAnswer {
	out := &driver.AgeRangeAnswer{
		Error:   a.Error,
		Message: a.Message,
		Range: driver.AgeRange{
			Lower:    a.Lower,
			Upper:    a.Upper,
			Declared: parseAgeDeclaration(a.Declared),
			Declined: a.Declined,
		},
	}
	return out
}

func parseAgeDeclaration(s string) driver.AgeDeclaration {
	switch s {
	case "selfDeclared":
		return driver.AgeSelfDeclared
	case "guardianDeclared":
		return driver.AgeGuardianDeclared
	case "verified":
		return driver.AgeVerified
	default:
		return driver.AgeUnknown
	}
}
