package windows

import (
	"context"
	"time"
)

// Cross-thread Windows UI<->engine synchronous wait helpers and CJK IME
// keyboard-layout selection logic (docs/architecture/text.md).
//
// This file has no Windows build tag so bounded wait, teardown cancellation,
// and IME layout selection tests run on every host and in Windows CI's logic
// suite.

// windowsKeyDownWait bounds how long the Windows UI thread waits for a
// synchronous OnKeyDown answer from the engine before atomically cancelling
// the queued key-down request via Engine.DispatchKeyDownContext.
var windowsKeyDownWait = 2 * time.Second

// engineWaitStatus classifies how a Windows UI-thread synchronous wait ended.
type engineWaitStatus uint8

const (
	winWaitCompleted engineWaitStatus = iota + 1
	winWaitTimedOut
	winWaitClosed
)

func (s engineWaitStatus) String() string {
	switch s {
	case winWaitCompleted:
		return "completed"
	case winWaitTimedOut:
		return "timed_out"
	case winWaitClosed:
		return "closed"
	default:
		return "unknown"
	}
}

// dispatchKeyDownBounded runs a synchronous key-down RPC on the Windows UI
// thread with a hard timeout and immediate cancellation if the window's closed
// channel closes during teardown.
func dispatchKeyDownBounded(closed <-chan struct{}, timeout time.Duration, dispatch func(context.Context) (bool, error)) (bool, engineWaitStatus) {
	if closed != nil {
		select {
		case <-closed:
			return false, winWaitClosed
		default:
		}
	}
	ctx := context.Background()
	var cancel context.CancelFunc
	if timeout > 0 {
		ctx, cancel = context.WithTimeout(ctx, timeout)
	} else {
		ctx, cancel = context.WithCancel(ctx)
	}
	defer cancel()

	var closedAborted chan struct{}
	if closed != nil {
		stopWatch := make(chan struct{})
		closedAborted = make(chan struct{}, 1)
		defer close(stopWatch)
		go func() {
			select {
			case <-closed:
				select {
				case closedAborted <- struct{}{}:
				default:
				}
				cancel()
			case <-stopWatch:
			}
		}()
	}

	consumed, err := dispatch(ctx)
	if err == nil {
		return consumed, winWaitCompleted
	}
	if closedAborted != nil {
		select {
		case <-closedAborted:
			return false, winWaitClosed
		default:
		}
	}
	if closed != nil {
		select {
		case <-closed:
			return false, winWaitClosed
		default:
		}
	}
	return false, winWaitTimedOut
}

// waitResizeBounded waits for a ResizeAndWait completion channel on the Windows
// UI thread while aborting immediately on window teardown or timeout.
func waitResizeBounded(done <-chan struct{}, closed <-chan struct{}, timeout time.Duration) engineWaitStatus {
	if closed != nil {
		select {
		case <-closed:
			return winWaitClosed
		default:
		}
	}
	select {
	case <-done:
		return winWaitCompleted
	default:
	}
	var timer *time.Timer
	var timerC <-chan time.Time
	if timeout > 0 {
		timer = time.NewTimer(timeout)
		defer timer.Stop()
		timerC = timer.C
	}
	select {
	case <-done:
		return winWaitCompleted
	case <-closed:
		return winWaitClosed
	case <-timerC:
		return winWaitTimedOut
	}
}

// Windows primary+sublanguage LANGIDs for CJK input method profiles.
const (
	langIDJapanese           uint16 = 0x0411 // ja-JP
	langIDChineseSimplified  uint16 = 0x0804 // zh-CN
	langIDChineseTraditional uint16 = 0x0404 // zh-TW
	langIDKorean             uint16 = 0x0412 // ko-KR
)

func hklLangID(hkl uintptr) uint16 {
	return uint16(hkl & 0xffff)
}

func isCJKLangID(langID uint16) bool {
	switch langID {
	case langIDJapanese, langIDChineseSimplified, langIDChineseTraditional, langIDKorean:
		return true
	default:
		return false
	}
}

// selectCandidateIMELayouts orders installed keyboard layouts to try when
// activating an IME for test composition without modifying uninstalled layouts.
// If preferredLangID != 0, layouts matching that LANGID come first; otherwise
// ImmIsIME layouts come first, followed by other installed CJK layouts
// (modern Windows TSF TIPs exposed via CUAS). current is placed last or skipped
// when already tried.
func selectCandidateIMELayouts(layouts []uintptr, current uintptr, preferredLangID uint16, isIME func(uintptr) bool) []uintptr {
	seen := make(map[uintptr]bool, len(layouts))
	var preferred, imm, cjk []uintptr
	for _, hkl := range layouts {
		if hkl == 0 || seen[hkl] {
			continue
		}
		seen[hkl] = true
		lang := hklLangID(hkl)
		if preferredLangID != 0 {
			if lang == preferredLangID {
				preferred = append(preferred, hkl)
			}
			continue
		}
		if hkl == current {
			continue
		}
		if isIME != nil && isIME(hkl) {
			imm = append(imm, hkl)
		} else if isCJKLangID(lang) {
			cjk = append(cjk, hkl)
		}
	}
	if preferredLangID != 0 {
		return preferred
	}
	out := make([]uintptr, 0, len(imm)+len(cjk))
	out = append(out, imm...)
	out = append(out, cjk...)
	return out
}
