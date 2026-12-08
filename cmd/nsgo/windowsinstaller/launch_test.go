package windowsinstaller

import (
	"errors"
	"slices"
	"testing"
)

func TestAllowSetForegroundTargetsChildPIDWithASFWFallback(t *testing.T) {
	t.Run("accepts child pid", func(t *testing.T) {
		var calls []uint32
		allowSetForeground(4242, func(id uint32) bool {
			calls = append(calls, id)
			return true
		})
		if !slices.Equal(calls, []uint32{4242}) {
			t.Fatalf("calls = %v, want [4242]", calls)
		}
	})
	t.Run("falls back to ASFW_ANY when pid is rejected", func(t *testing.T) {
		var calls []uint32
		allowSetForeground(4242, func(id uint32) bool {
			calls = append(calls, id)
			return id == asfwAny
		})
		if !slices.Equal(calls, []uint32{4242, 0xFFFFFFFF}) {
			t.Fatalf("calls = %x, want [1092 ffffffff]", calls)
		}
	})
	t.Run("uses ASFW_ANY for non-positive pid", func(t *testing.T) {
		for _, pid := range []int{0, -1} {
			var calls []uint32
			allowSetForeground(pid, func(id uint32) bool {
				calls = append(calls, id)
				return true
			})
			if !slices.Equal(calls, []uint32{0xFFFFFFFF}) {
				t.Fatalf("pid=%d: calls = %x, want [ffffffff]", pid, calls)
			}
		}
	})
}

func TestFinishedDialogHandlerLaunchesBeforeDialogCloses(t *testing.T) {
	var events []string
	h := finishedDialogHandler{
		open: func() error {
			events = append(events, "launch")
			return nil
		},
	}
	// Non-click notifications and other buttons must not launch.
	if r := h.notify(0, finishOpenID); r != 0 {
		t.Fatalf("TDN_CREATED returned %d", r)
	}
	if r := h.notify(tdnButtonClicked, finishCloseID); r != 0 {
		t.Fatalf("Close click returned %d", r)
	}
	if len(events) != 0 {
		t.Fatalf("unexpected launch before Open click: %v", events)
	}
	// Clicking "Open app" runs launch synchronously before returning 0 to close the dialog.
	if r := h.notify(tdnButtonClicked, finishOpenID); r != 0 {
		t.Fatalf("Open click returned %d", r)
	}
	// A duplicate click notification must not start a second instance.
	if r := h.notify(tdnButtonClicked, finishOpenID); r != 0 {
		t.Fatalf("second Open click returned %d", r)
	}
	events = append(events, "closed")
	if err := h.finish(finishOpenID, nil); err != nil {
		t.Fatalf("finish: %v", err)
	}
	if !slices.Equal(events, []string{"launch", "closed"}) {
		t.Fatalf("events = %v, want [launch closed]", events)
	}
}

func TestFinishedDialogHandlerErrorsAndFallback(t *testing.T) {
	wantLaunchErr := errors.New("start failed")
	h := finishedDialogHandler{open: func() error { return wantLaunchErr }}
	h.notify(tdnButtonClicked, finishOpenID)
	if err := h.finish(finishOpenID, nil); !errors.Is(err, wantLaunchErr) {
		t.Fatalf("finish = %v, want %v", err, wantLaunchErr)
	}

	wantShowErr := errors.New("dialog failed")
	if err := h.finish(finishOpenID, wantShowErr); !errors.Is(err, wantShowErr) {
		t.Fatalf("finish with showErr = %v, want %v", err, wantShowErr)
	}

	// If TaskDialogIndirect ever returned finishOpenID without firing the callback,
	// finish still launches the app once.
	called := 0
	fallback := finishedDialogHandler{open: func() error { called++; return nil }}
	if err := fallback.finish(finishOpenID, nil); err != nil || called != 1 {
		t.Fatalf("fallback finish = %v (called=%d), want nil (called=1)", err, called)
	}
}

func TestFinishInstallModes(t *testing.T) {
	t.Run("interactive open launches inside finish dialog with foreground grant", func(t *testing.T) {
		for _, relaunch := range []bool{false, true} {
			var events []string
			err := finishInstall(false, relaunch,
				func(open func() error) error {
					events = append(events, "dialog-open")
					if err := open(); err != nil {
						return err
					}
					events = append(events, "dialog-close")
					return nil
				},
				func(allowForeground bool) error {
					if !allowForeground {
						t.Error("interactive launch did not request foreground grant")
					}
					events = append(events, "launch")
					return nil
				},
			)
			if err != nil {
				t.Fatalf("relaunch=%t: %v", relaunch, err)
			}
			want := []string{"dialog-open", "launch", "dialog-close"}
			if !slices.Equal(events, want) {
				t.Fatalf("relaunch=%t: events = %v, want %v", relaunch, events, want)
			}
		}
	})

	t.Run("interactive close does not launch even with relaunch flag", func(t *testing.T) {
		launched := false
		err := finishInstall(false, true,
			func(open func() error) error { return nil },
			func(allowForeground bool) error { launched = true; return nil },
		)
		if err != nil || launched {
			t.Fatalf("err=%v launched=%t, want nil false", err, launched)
		}
	})

	t.Run("silent relaunch skips dialog and keeps foreground behavior unchanged", func(t *testing.T) {
		shown := false
		launched := false
		allowFG := true
		err := finishInstall(true, true,
			func(open func() error) error { shown = true; return nil },
			func(allowForeground bool) error { launched = true; allowFG = allowForeground; return nil },
		)
		if err != nil || shown || !launched || allowFG {
			t.Fatalf("err=%v shown=%t launched=%t allowFG=%t", err, shown, launched, allowFG)
		}
	})

	t.Run("silent without relaunch neither shows dialog nor launches", func(t *testing.T) {
		shown := false
		launched := false
		err := finishInstall(true, false,
			func(open func() error) error { shown = true; return nil },
			func(allowForeground bool) error { launched = true; return nil },
		)
		if err != nil || shown || launched {
			t.Fatalf("err=%v shown=%t launched=%t", err, shown, launched)
		}
	})

	t.Run("silent relaunch propagates launch error", func(t *testing.T) {
		want := errors.New("exec failed")
		err := finishInstall(true, true,
			func(open func() error) error { t.Fatal("silent mode showed dialog"); return nil },
			func(allowForeground bool) error { return want },
		)
		if !errors.Is(err, want) {
			t.Fatalf("err = %v, want %v", err, want)
		}
	})
}
