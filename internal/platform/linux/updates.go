//go:build linux && !android && !nsgo_steam && !nsgo_noupdates

package linux

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"runtime"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/appimage"
	"github.com/nsgo-dev/nsgo/internal/platform/updatedownload"
	"github.com/nsgo-dev/nsgo/internal/platform/updates"
)

func (w *window) installPackage(id uint32, path string) {
	dispatch := w.engine.Dispatch
	installUpdate(path, func(err error) {
		ev := driver.Event{Kind: driver.EventFiles, Count: id, Finished: err == nil}
		if err != nil {
			ev.Text = err.Error()
		}
		dispatch(ev)
	})
}

// installUpdate installs a verified Debian or Arch package through a hardened
// pkexec wrapper that stages into a root-owned 0700 directory and re-verifies
// SHA-256 before invoking dpkg/pacman, or atomically replaces the running
// AppImage while re-verifying SHA-256. Unverified paths fail closed.
func installUpdate(path string, done func(error)) {
	go func() {
		verified, ok := updatedownload.LookupVerified(path)
		if !ok {
			done(errors.New("updater: package was not verified by the updater"))
			return
		}
		defer updatedownload.ForgetVerified(path)

		if updates.LinuxPackageFormat(path) == updates.LinuxPackageAppImage {
			exe, err := os.Executable()
			if err != nil {
				done(err)
				return
			}
			done(updates.ReplaceAppImage(path, appimage.Path(exe), verified.SHA256))
			return
		}
		args, err := updates.LinuxInstallCommand(path, verified.SHA256, verified.Size)
		if err != nil {
			done(err)
			return
		}
		done(exec.Command(args[0], args[1:]...).Run())
	}()
}

// verifyLinuxDownloadedPackage checks embedded Debian, Arch, or AppImage
// metadata from the signature-verified open file descriptor before the
// download is committed, preventing downgrade and cross-package swap attacks.
func verifyLinuxDownloadedPackage(f *os.File, update driver.Update) error {
	kind := updates.LinuxPackageFormat(update.Download)
	if kind == updates.LinuxPackageNone {
		return errors.New("updater: unsupported Linux package format")
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	currentVersion := updateConfig.Version
	if currentVersion == "" {
		currentVersion = update.Current
	}
	expect := updates.LinuxPackageExpectation{
		AppID:          updateConfig.ID,
		CurrentVersion: currentVersion,
		Arch:           runtime.GOARCH,
	}
	switch kind {
	case updates.LinuxPackageAppImage:
		if appimage.Path(exe) == "" {
			return errors.New("updater: app is not running from an AppImage")
		}
	case updates.LinuxPackageDeb, updates.LinuxPackageArch:
		if appimage.Path(exe) != "" {
			return errors.New("updater: AppImage installation cannot install system packages")
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		pkgName, err := updates.LinuxOwningPackage(ctx, kind, exe)
		if err != nil {
			return err
		}
		expect.PackageName = pkgName
	}
	return updates.VerifyLinuxPackage(f, kind, expect)
}

// selfUpdatable reports whether download, a package an appcast offers, can
// replace the running app: an AppImage when running from one, or a Debian or
// Arch package whose package manager owns the app's executable.
func selfUpdatable(ctx context.Context, download string) bool {
	exe, err := os.Executable()
	if err != nil {
		return false
	}
	return updates.LinuxSelfUpdatable(ctx, exe, appimage.Path(exe), download)
}

// configureUpdates probes, once at launch and only in builds with a self-updater, whether a package can replace the app: updates.LinuxConfig asks dpkg, and an Arch package pacman owns or the AppImage the app runs from replaces it as well.
func configureUpdates(c updates.Config) updates.Config {
	enableHTTP()
	c = updates.LinuxConfig(c)
	if c.PageOnly && c.Checks(false) {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		c.PageOnly = !selfUpdatable(ctx, "update.pkg.tar.gz") && !selfUpdatable(ctx, "update.AppImage")
	}
	return c
}

// checkForUpdates reads the appcast off the main thread and selects the signed package matching this installation, or falls back to the release's page.
func (w *window) checkForUpdates(id uint32, r driver.UpdateRequest) {
	c := updateConfig
	if c.Key != "" && !c.PageOnly {
		updatedownload.VerifyPackage = verifyLinuxDownloadedPackage
		updatedownload.Enable()
	}
	updates.Answer(id, func(ctx context.Context) driver.Update {
		return updates.FindMatching(ctx, c, r, func(it updates.Item) bool {
			return it.Download != "" && selfUpdatable(ctx, it.Download)
		})
	}, w.engine.Dispatch)
}
