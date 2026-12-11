//go:build !nsgo_noupdates

package updates

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strconv"
	"strings"
)

// LinuxPackageKind identifies a self-updatable Linux package format.
type LinuxPackageKind uint8

const (
	LinuxPackageNone LinuxPackageKind = iota
	LinuxPackageDeb
	LinuxPackageArch
	LinuxPackageAppImage
)

// dpkgPattern escapes what dpkg-query --search reads as wildcards in a path.
var dpkgPattern = strings.NewReplacer(`\`, `\\`, `*`, `\*`, `?`, `\?`, `[`, `\[`)

// renameFile is replaced in tests to exercise rollback on rename failure.
var renameFile = os.Rename

// LinuxPackageFormat classifies a package file path or download URL by suffix.
func LinuxPackageFormat(nameOrURL string) LinuxPackageKind {
	var name string
	if u, err := url.Parse(nameOrURL); err == nil && u.Scheme != "" {
		name = path.Base(u.Path)
	} else {
		name = filepath.Base(nameOrURL)
	}
	switch {
	case strings.HasSuffix(name, ".deb"):
		return LinuxPackageDeb
	case strings.HasSuffix(name, ".pkg.tar.zst"), strings.HasSuffix(name, ".pkg.tar.gz"):
		return LinuxPackageArch
	case strings.HasSuffix(name, ".AppImage"):
		return LinuxPackageAppImage
	default:
		return LinuxPackageNone
	}
}

// LinuxInstallCommand returns the privileged package-manager command for a
// verified Debian or Arch package staged at pkgPath. The elevated command
// copies at most expectedSize+1 bytes into a root-owned 0700 directory,
// verifies its SHA-256 digest against expectedSHA256, and only then invokes
// dpkg or pacman on the root-owned copy so a file swap during polkit
// authentication fails closed.
func LinuxInstallCommand(pkgPath, expectedSHA256 string, expectedSize int64) ([]string, error) {
	if pkgPath == "" || !filepath.IsAbs(pkgPath) || strings.ContainsRune(pkgPath, 0) {
		return nil, fmt.Errorf("updater: invalid Linux package path %q", pkgPath)
	}
	wantSHA256, err := normalizeSHA256Hex(expectedSHA256)
	if err != nil {
		return nil, err
	}
	if expectedSize <= 0 {
		return nil, errors.New("updater: invalid Linux package size")
	}
	var ext, installCmd string
	switch LinuxPackageFormat(pkgPath) {
	case LinuxPackageDeb:
		ext = ".deb"
		installCmd = `dpkg --install "$pkg"`
	case LinuxPackageArch:
		if strings.HasSuffix(filepath.Base(pkgPath), ".pkg.tar.zst") {
			ext = ".pkg.tar.zst"
		} else {
			ext = ".pkg.tar.gz"
		}
		installCmd = `pacman --upgrade --noconfirm "$pkg"`
	default:
		return nil, fmt.Errorf("updater: unsupported Linux package %q", filepath.Base(pkgPath))
	}
	script := `umask 077
src=$1
want=$2
limit=$3
[ -f "$src" ] && [ ! -L "$src" ]
tmp=$(mktemp -d /tmp/nsgo-updater-XXXXXX)
trap 'rm -rf "$tmp"' EXIT INT TERM HUP
pkg="$tmp/package` + ext + `"
head -c "$limit" < "$src" > "$pkg"
if command -v sha256sum >/dev/null 2>&1; then
  sum=$(sha256sum "$pkg")
else
  sum=$(shasum -a 256 "$pkg")
fi
got=${sum%% *}
[ "$got" = "$want" ]
` + installCmd
	return []string{"pkexec", "/bin/sh", "-eu", "-c", script, "nsgo-updater", pkgPath, wantSHA256, strconv.FormatInt(expectedSize+1, 10)}, nil
}

func normalizeSHA256Hex(s string) (string, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	if len(s) != sha256.Size*2 {
		return "", errors.New("updater: invalid expected SHA-256 digest")
	}
	if _, err := hex.DecodeString(s); err != nil {
		return "", errors.New("updater: invalid expected SHA-256 digest")
	}
	return s, nil
}

// LinuxOwnershipCommand returns the package-manager query command that checks
// whether the package manager matching download owns exe.
func LinuxOwnershipCommand(download, exe string) ([]string, bool) {
	switch LinuxPackageFormat(download) {
	case LinuxPackageDeb:
		return []string{"dpkg-query", "--search", dpkgPattern.Replace(exe)}, true
	case LinuxPackageArch:
		return []string{"pacman", "--query", "--owns", exe}, true
	default:
		return nil, false
	}
}

// LinuxOwningPackage returns the Debian or Arch package name owning exe.
// It fails closed when the package manager does not report an unambiguous owner.
func LinuxOwningPackage(ctx context.Context, kind LinuxPackageKind, exe string) (string, error) {
	if exe == "" {
		return "", errors.New("updater: cannot determine executable path")
	}
	var args []string
	switch kind {
	case LinuxPackageDeb:
		args = []string{"dpkg-query", "--search", dpkgPattern.Replace(exe)}
	case LinuxPackageArch:
		args = []string{"pacman", "--query", "--owns", exe}
	default:
		return "", errors.New("updater: package ownership applies only to Debian and Arch packages")
	}
	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("updater: query owning package: %w", err)
	}
	switch kind {
	case LinuxPackageDeb:
		return parseDpkgSearchOutput(string(out), exe)
	case LinuxPackageArch:
		return parsePacmanOwnsOutput(string(out))
	default:
		return "", errors.New("updater: unsupported package kind")
	}
}

func parseDpkgSearchOutput(out, exe string) (string, error) {
	cleanExe := filepath.Clean(exe)
	var found string
	for line := range strings.SplitSeq(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		pkgs, pathPart, ok := strings.Cut(line, ": ")
		if !ok {
			continue
		}
		if filepath.Clean(strings.TrimSpace(pathPart)) != cleanExe {
			continue
		}
		if strings.Contains(pkgs, ",") {
			return "", fmt.Errorf("updater: executable %q is owned by multiple Debian packages", exe)
		}
		pkg, _, _ := strings.Cut(strings.TrimSpace(pkgs), ":")
		pkg = strings.TrimSpace(pkg)
		if pkg == "" || strings.ContainsAny(pkg, " \t\r\n") {
			return "", errors.New("updater: invalid Debian owning package name")
		}
		if found != "" && found != pkg {
			return "", fmt.Errorf("updater: executable %q matches multiple Debian packages", exe)
		}
		found = pkg
	}
	if found == "" {
		return "", fmt.Errorf("updater: dpkg does not report an owning package for %q", exe)
	}
	return found, nil
}

func parsePacmanOwnsOutput(out string) (string, error) {
	for line := range strings.SplitSeq(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		_, rest, ok := strings.Cut(line, " is owned by ")
		if !ok {
			continue
		}
		fields := strings.Fields(rest)
		if len(fields) == 0 || fields[0] == "" {
			return "", errors.New("updater: invalid pacman owning package output")
		}
		return fields[0], nil
	}
	return "", errors.New("updater: pacman does not report an owning package")
}

// LinuxSelfUpdatable reports whether download can replace the running Linux
// app: an AppImage when appImage is non-empty, or a Debian/Arch package when
// its package manager owns exe and the app is not running from an AppImage.
func LinuxSelfUpdatable(ctx context.Context, exe, appImage, download string) bool {
	switch LinuxPackageFormat(download) {
	case LinuxPackageAppImage:
		return appImage != ""
	case LinuxPackageDeb, LinuxPackageArch:
		if appImage != "" || exe == "" {
			return false
		}
		args, ok := LinuxOwnershipCommand(download, exe)
		if !ok {
			return false
		}
		return exec.CommandContext(ctx, args[0], args[1:]...).Run() == nil
	default:
		return false
	}
}

// ReplaceAppImage atomically replaces the running AppImage at targetPath with
// the verified staged file at stagedPath, re-verifying expectedSHA256 over the
// copied bytes before swapping it into place and preserving permissions with
// executable bits set. If any step fails, the temporary file is removed and
// targetPath stays unchanged.
func ReplaceAppImage(stagedPath, targetPath, expectedSHA256 string) error {
	if targetPath == "" {
		return errors.New("updater: app is not running from an AppImage")
	}
	wantSHA256, err := normalizeSHA256Hex(expectedSHA256)
	if err != nil {
		return err
	}
	stagedInfo, err := os.Lstat(stagedPath)
	if err != nil {
		return fmt.Errorf("updater: stat staged AppImage: %w", err)
	}
	if stagedInfo.Mode()&os.ModeSymlink != 0 || !stagedInfo.Mode().IsRegular() {
		return errors.New("updater: staged AppImage is not a regular file")
	}
	realTarget, err := filepath.EvalSymlinks(targetPath)
	if err != nil {
		return fmt.Errorf("updater: resolve AppImage target: %w", err)
	}
	info, err := os.Stat(realTarget)
	if err != nil {
		return fmt.Errorf("updater: stat AppImage target: %w", err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("updater: AppImage target %q is not a regular file", realTarget)
	}
	mode := appImageMode(info.Mode().Perm())

	src, err := os.Open(stagedPath)
	if err != nil {
		return fmt.Errorf("updater: open staged AppImage: %w", err)
	}
	defer src.Close()

	dir := filepath.Dir(realTarget)
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(realTarget)+".update-*")
	if err != nil {
		return fmt.Errorf("updater: stage AppImage replacement: %w", err)
	}
	tmpName := tmp.Name()
	keep := false
	defer func() {
		if !keep {
			os.Remove(tmpName)
		}
	}()

	hasher := sha256.New()
	if _, err := io.Copy(tmp, io.TeeReader(src, hasher)); err != nil {
		tmp.Close()
		return fmt.Errorf("updater: copy AppImage replacement: %w", err)
	}
	gotSHA256 := fmt.Sprintf("%x", hasher.Sum(nil))
	if subtle.ConstantTimeCompare([]byte(gotSHA256), []byte(wantSHA256)) != 1 {
		tmp.Close()
		return errors.New("updater: staged AppImage SHA-256 mismatch")
	}
	if err := tmp.Chmod(mode); err != nil {
		tmp.Close()
		return fmt.Errorf("updater: set AppImage permissions: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return fmt.Errorf("updater: sync AppImage replacement: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("updater: close AppImage replacement: %w", err)
	}
	if err := renameFile(tmpName, realTarget); err != nil {
		return fmt.Errorf("updater: replace AppImage: %w", err)
	}
	keep = true
	return nil
}

// appImageMode keeps existing permissions while ensuring the AppImage is
// readable/writable/executable by its owner and executable wherever readable.
func appImageMode(perm fs.FileMode) fs.FileMode {
	perm |= 0o700
	if perm&0o040 != 0 {
		perm |= 0o010
	}
	if perm&0o004 != 0 {
		perm |= 0o001
	}
	return perm
}
