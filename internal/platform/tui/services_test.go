//go:build (darwin && !ios) || (linux && !android) || windows

package tui

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestCoreServicesOnTerminalTreeAnswerPromptlyWithoutLeakingWaits(t *testing.T) {
	var posts []func()
	root := core.NewRoot(core.RootOptions{
		Post:    func(fn func()) { posts = append(posts, fn) },
		DataDir: t.TempDir(),
	})
	defer root.Dispose()

	var scope *core.Scope
	ct := core.NewTree(root, &textEngine{})
	ct.SetEnvironment(terminalEnvironment())
	ct.Mount(func(cx *core.Scope) core.Node {
		scope = cx
		return core.View{}
	})

	var emitted []driver.Event
	var allEmitted []driver.Event
	tr := newTree(func(ev driver.Event) {
		emitted = append(emitted, ev)
		allEmitted = append(allEmitted, ev)
	})

	pump := func() {
		for {
			ran := false
			for len(posts) > 0 {
				p := posts
				posts = nil
				for _, fn := range p {
					fn()
					ran = true
				}
			}
			if b := ct.Commit(); b != nil {
				tr.apply(b)
				ran = true
			}
			if len(emitted) > 0 {
				evs := emitted
				emitted = nil
				for _, ev := range evs {
					ct.Dispatch(ev)
					ran = true
				}
			}
			if !ran {
				break
			}
		}
	}
	pump()

	tmpFile := filepath.Join(t.TempDir(), "sample.txt")
	if err := os.WriteFile(tmpFile, []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}

	calls := map[string]int{}
	record := func(name string) { calls[name]++ }

	var (
		openErr, revealErr, trashErr, diskErr, shareErr, saveErr, dirErr, authErr, cookieErr error
		openOK, shareShown, saveSaved                                                        bool
		pickedImages                                                                         []core.PickedFile
		bioKind                                                                              core.BiometricKind
		bioRes                                                                               core.BiometricResult
		camStatus, camReq, locStatus, locReq                                                 core.PermissionStatus
		locateErr, watchLocErr, watchMotErr                                                  error
		updateRes                                                                            core.UpdateCheck
	)

	scope.OpenFile(core.SharedFile{Path: tmpFile}, func(opened bool, err error) {
		record("OpenFile")
		openOK, openErr = opened, err
	})
	scope.RevealFile(tmpFile, func(err error) {
		record("RevealFile")
		revealErr = err
	})
	scope.TrashFile(tmpFile, func(_ string, err error) {
		record("TrashFile")
		trashErr = err
	})
	scope.DiskSpace(func(_ core.DiskSpace, err error) {
		record("DiskSpace")
		diskErr = err
	})
	scope.PickImages(core.PickOptions{}, func(files []core.PickedFile) {
		record("PickImages")
		pickedImages = files
	})
	scope.BiometricAvailability(func(kind core.BiometricKind) {
		record("BiometricAvailability")
		bioKind = kind
	})
	scope.AuthenticateBiometric("unlock", func(res core.BiometricResult) {
		record("AuthenticateBiometric")
		bioRes = res
	})
	scope.PermissionStatus(core.PermissionCamera, func(s core.PermissionStatus) {
		record("PermissionStatusCamera")
		camStatus = s
	})
	scope.RequestPermission(core.PermissionCamera, func(s core.PermissionStatus) {
		record("RequestPermissionCamera")
		camReq = s
	})
	scope.PermissionStatus(core.PermissionLocation, func(s core.PermissionStatus) {
		record("PermissionStatusLocation")
		locStatus = s
	})
	scope.RequestPermission(core.PermissionLocation, func(s core.PermissionStatus) {
		record("RequestPermissionLocation")
		locReq = s
	})
	scope.AuthSession(func(redirect string) string { return "https://example.com/auth?redirect=" + redirect }, core.AuthSessionOptions{}, func(_ string, err error) {
		record("AuthSession")
		authErr = err
	})
	if _, err := scope.Locate(core.LocationOptions{}, func(_ core.LocationFix, err error) {
		record("Locate")
		locateErr = err
	}); err != nil {
		t.Fatalf("Locate start error: %v", err)
	}
	if _, err := scope.WatchLocation(core.LocationOptions{}, func(core.LocationFix) {}, func(err error) {
		record("WatchLocation")
		watchLocErr = err
	}); err != nil {
		t.Fatalf("WatchLocation start error: %v", err)
	}
	if _, err := scope.WatchMotion(core.MotionOptions{}, func(core.MotionSample) {}, func(err error) {
		record("WatchMotion")
		watchMotErr = err
	}); err != nil {
		t.Fatalf("WatchMotion start error: %v", err)
	}
	scope.Share(core.ShareOptions{Text: "hello"}, func(shown bool, err error) {
		record("Share")
		shareShown, shareErr = shown, err
	})
	scope.SaveFile(core.SaveOptions{Name: "out.txt", Data: []byte("hi")}, func(saved bool, _ string, err error) {
		record("SaveFile")
		saveSaved, saveErr = saved, err
	})
	scope.PickDirectories(core.PickDirectoriesOptions{}, func(_ []core.Directory, err error) {
		record("PickDirectories")
		dirErr = err
	})
	scope.WebCookies(core.WebCookieFilter{}, func(_ []core.WebCookie, err error) {
		record("WebCookies")
		cookieErr = err
	})
	scope.CheckForUpdates(core.UpdateRequest{}, func(c core.UpdateCheck) {
		record("CheckForUpdates")
		updateRes = c
	})

	pump()

	wantCalled := []string{
		"OpenFile", "RevealFile", "TrashFile", "DiskSpace", "PickImages",
		"BiometricAvailability", "AuthenticateBiometric",
		"PermissionStatusCamera", "RequestPermissionCamera",
		"PermissionStatusLocation", "RequestPermissionLocation",
		"AuthSession", "Locate", "WatchLocation", "WatchMotion",
		"Share", "SaveFile", "PickDirectories", "WebCookies", "CheckForUpdates",
	}
	for _, name := range wantCalled {
		if calls[name] != 1 {
			t.Errorf("%s callback ran %d times, want 1", name, calls[name])
		}
	}

	if openOK || openErr == nil || openErr.Error() != driver.NoFileOpener {
		t.Errorf("OpenFile = (%v, %v), want (false, %q)", openOK, openErr, driver.NoFileOpener)
	}
	if revealErr == nil || revealErr.Error() != driver.NoFileRevealer {
		t.Errorf("RevealFile err = %v, want %q", revealErr, driver.NoFileRevealer)
	}
	if !errors.Is(trashErr, core.ErrNoTrash) {
		t.Errorf("TrashFile err = %v, want core.ErrNoTrash", trashErr)
	}
	if !errors.Is(diskErr, driver.ErrDiskSpaceUnavailable) {
		t.Errorf("DiskSpace err = %v, want ErrDiskSpaceUnavailable", diskErr)
	}
	if len(pickedImages) != 0 {
		t.Errorf("PickImages = %v, want empty", pickedImages)
	}
	if bioKind != core.BiometricNone || bioRes != core.BiometricUnavailable {
		t.Errorf("biometrics = (%v, %v), want (BiometricNone, BiometricUnavailable)", bioKind, bioRes)
	}
	if camStatus != core.PermissionUnavailable || camReq != core.PermissionUnavailable ||
		locStatus != core.PermissionUnavailable || locReq != core.PermissionUnavailable {
		t.Errorf("permissions = (%v, %v, %v, %v), want all PermissionUnavailable", camStatus, camReq, locStatus, locReq)
	}
	if !errors.Is(authErr, core.AuthUnavailable) {
		t.Errorf("AuthSession err = %v, want AuthUnavailable", authErr)
	}
	if !errors.Is(locateErr, core.SensorNotAvailable) {
		t.Errorf("Locate err = %v, want SensorNotAvailable", locateErr)
	}
	if !errors.Is(watchLocErr, core.SensorNotAvailable) {
		t.Errorf("WatchLocation err = %v, want SensorNotAvailable", watchLocErr)
	}
	if !errors.Is(watchMotErr, core.SensorNotAvailable) {
		t.Errorf("WatchMotion err = %v, want SensorNotAvailable", watchMotErr)
	}
	if shareShown || !errors.Is(shareErr, errors.ErrUnsupported) || core.ErrorCode(shareErr) != core.CodeUnavailable {
		t.Errorf("Share = (%v, %v), want unavailable error", shareShown, shareErr)
	}
	if saveSaved || !errors.Is(saveErr, errors.ErrUnsupported) || core.ErrorCode(saveErr) != core.CodeUnavailable {
		t.Errorf("SaveFile = (%v, %v), want unavailable error rather than silent cancel", saveSaved, saveErr)
	}
	if dirErr == nil || dirErr.Error() != driver.NoDirectoryPicker {
		t.Errorf("PickDirectories err = %v, want %q", dirErr, driver.NoDirectoryPicker)
	}
	if !errors.Is(cookieErr, errors.ErrUnsupported) || core.ErrorCode(cookieErr) != core.CodeUnavailable {
		t.Errorf("WebCookies err = %v, want unavailable", cookieErr)
	}
	if updateRes.Err == nil {
		t.Errorf("CheckForUpdates = %+v, want error", updateRes)
	}

	// Re-dispatching every captured answer event must not fire any callback again,
	// confirming no wait remained in core.Tree.waits.
	for _, ev := range allEmitted {
		ct.Dispatch(ev)
	}
	pump()
	for _, name := range wantCalled {
		if calls[name] != 1 {
			t.Errorf("%s callback ran %d times after re-dispatch, want 1 (wait leaked)", name, calls[name])
		}
	}
}
