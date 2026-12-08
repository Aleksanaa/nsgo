package windowsinstaller

const (
	asfwAny          uint32 = ^uint32(0)
	tdnButtonClicked uint32 = 2
	finishCloseID           = 8
	finishOpenID            = 100
)

// allowSetForeground grants foreground activation rights to pid while the
// installer still holds the foreground, falling back to ASFW_ANY if Windows
// rejects a brand-new process that has not yet initialized its Win32 state.
func allowSetForeground(pid int, allow func(uint32) bool) {
	if pid > 0 && allow(uint32(pid)) {
		return
	}
	allow(asfwAny)
}

// finishedDialogHandler runs open inside TDN_BUTTON_CLICKED for "Open app"
// while the finish TaskDialog is still the foreground window.
type finishedDialogHandler struct {
	open   func() error
	opened bool
	err    error
}

func (h *finishedDialogHandler) notify(notification uint32, wparam uintptr) uintptr {
	if notification == tdnButtonClicked && wparam == finishOpenID && !h.opened {
		h.opened = true
		if h.open != nil {
			h.err = h.open()
		}
	}
	return 0
}

func (h *finishedDialogHandler) finish(selected int32, showErr error) error {
	if showErr != nil {
		return showErr
	}
	if selected == finishOpenID && !h.opened && h.open != nil {
		return h.open()
	}
	return h.err
}

// finishInstall handles post-install launch: silent /relaunch starts the app
// directly without UI; interactive installs launch from inside the finish
// dialog so the child inherits foreground rights before the dialog closes.
func finishInstall(silent, relaunch bool, show func(open func() error) error, launch func(allowForeground bool) error) error {
	if silent {
		if relaunch {
			return launch(false)
		}
		return nil
	}
	return show(func() error {
		return launch(true)
	})
}
