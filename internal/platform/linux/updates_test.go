//go:build linux && !android && !nsgo_steam

package linux

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"compress/zlib"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"debug/elf"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/imageload"
	"github.com/nsgo-dev/nsgo/internal/platform/updatedownload"
	"github.com/nsgo-dev/nsgo/internal/platform/updates"
)

// fakeCommand puts a shell script named name into dir.
func fakeCommand(t *testing.T, dir, name, script string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+script+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestSelfUpdatableAsksThePackageManagerThatOwnsTheApp(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("APPIMAGE", "")
	t.Setenv("APPDIR", "")
	escaped := strings.NewReplacer(`\`, `\\`, `*`, `\*`, `?`, `\?`, `[`, `\[`).Replace(exe)
	bin := t.TempDir()
	// dpkg owns the running executable; pacman owns nothing.
	fakeCommand(t, bin, "dpkg-query", `[ "$1" = --search ] && [ "$2" = '`+escaped+`' ]`)
	fakeCommand(t, bin, "pacman", "exit 1")
	t.Setenv("PATH", bin)
	ctx := context.Background()
	for download, want := range map[string]bool{
		"https://example.com/v1.2/hello-1.2-linux-x64.deb":         true,
		"https://example.com/v1.2/hello-1.2-linux-x64.pkg.tar.gz":  false,
		"https://example.com/v1.2/hello-1.2-linux-x64.pkg.tar.zst": false,
		"https://example.com/v1.2/hello-1.2-linux-x64.AppImage":    false,
		"https://example.com/v1.2/hello-1.2-linux-x64.tar.gz":      false,
		"https://example.com/v1.2/hello-1.2-linux-x64.deb?x=1.zip": true,
	} {
		if got := selfUpdatable(ctx, download); got != want {
			t.Errorf("selfUpdatable(%q) = %v, want %v", download, got, want)
		}
	}
	// Arch install: pacman owns the running executable; dpkg owns nothing.
	fakeCommand(t, bin, "dpkg-query", "exit 1")
	fakeCommand(t, bin, "pacman", `[ "$1" = --query ] && [ "$2" = --owns ] && [ "$3" = '`+exe+`' ]`)
	for download, want := range map[string]bool{
		"https://example.com/v1.2/hello-1.2-linux-x64.deb":         false,
		"https://example.com/v1.2/hello-1.2-linux-x64.pkg.tar.gz":  true,
		"https://example.com/v1.2/hello-1.2-linux-x64.pkg.tar.zst": true,
		"https://example.com/v1.2/hello-1.2-linux-x64.AppImage":    false,
	} {
		if got := selfUpdatable(ctx, download); got != want {
			t.Errorf("arch selfUpdatable(%q) = %v, want %v", download, got, want)
		}
	}
	// AppImage install: exe lives inside APPDIR and APPIMAGE names the image.
	image := filepath.Join(t.TempDir(), "hello.AppImage")
	t.Setenv("APPIMAGE", image)
	t.Setenv("APPDIR", filepath.Dir(exe))
	for download, want := range map[string]bool{
		"https://example.com/v1.2/hello-1.2-linux-x64.deb":        false,
		"https://example.com/v1.2/hello-1.2-linux-x64.pkg.tar.gz": false,
		"https://example.com/v1.2/hello-1.2-linux-x64.AppImage":   true,
		"https://example.com/v1.2/hello-1.2-linux-x64.tar.gz":     false,
	} {
		if got := selfUpdatable(ctx, download); got != want {
			t.Errorf("appimage selfUpdatable(%q) = %v, want %v", download, got, want)
		}
	}
	// A system without dpkg or pacman installs neither package.
	t.Setenv("APPIMAGE", "")
	t.Setenv("APPDIR", "")
	t.Setenv("PATH", t.TempDir())
	if selfUpdatable(ctx, "https://example.com/hello-1.2-linux-x64.deb") {
		t.Error("a Debian package is installable without dpkg")
	}
}

func debArchForRuntime() string {
	switch runtime.GOARCH {
	case "arm64":
		return "arm64"
	case "386":
		return "i386"
	case "arm":
		return "armhf"
	default:
		return "amd64"
	}
}

func archNameForRuntime() string {
	switch runtime.GOARCH {
	case "arm64":
		return "aarch64"
	case "386":
		return "i686"
	case "arm":
		return "armv7h"
	default:
		return "x86_64"
	}
}

func elfMachineForRuntime() elf.Machine {
	switch runtime.GOARCH {
	case "arm64":
		return elf.EM_AARCH64
	case "386":
		return elf.EM_386
	case "arm":
		return elf.EM_ARM
	default:
		return elf.EM_X86_64
	}
}

func buildLinuxTestDeb(t *testing.T, pkg, version, arch string) []byte {
	t.Helper()
	control := fmt.Sprintf("Package: %s\nVersion: %s\nArchitecture: %s\nDescription: Test\n", pkg, version, arch)
	var ct bytes.Buffer
	gz := gzip.NewWriter(&ct)
	tw := tar.NewWriter(gz)
	if err := tw.WriteHeader(&tar.Header{Name: "./control", Mode: 0o644, Size: int64(len(control)), Typeflag: tar.TypeReg}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write([]byte(control)); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	var deb bytes.Buffer
	deb.WriteString("!<arch>\n")
	for _, m := range []struct {
		name string
		data []byte
	}{{"debian-binary", []byte("2.0\n")}, {"control.tar.gz", ct.Bytes()}} {
		fmt.Fprintf(&deb, "%-16s%-12d%-6d%-6d%-8s%-10d`\n", m.name, 0, 0, 0, "100644", len(m.data))
		deb.Write(m.data)
		if len(m.data)%2 == 1 {
			deb.WriteByte('\n')
		}
	}
	return deb.Bytes()
}

func buildLinuxTestArchGz(t *testing.T, pkgname, pkgver, arch string) []byte {
	t.Helper()
	info := fmt.Sprintf("pkgname = %s\npkgver = %s\narch = %s\n", pkgname, pkgver, arch)
	var out bytes.Buffer
	gz := gzip.NewWriter(&out)
	tw := tar.NewWriter(gz)
	if err := tw.WriteHeader(&tar.Header{Name: ".PKGINFO", Mode: 0o644, Size: int64(len(info)), Typeflag: tar.TypeReg}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write([]byte(info)); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func buildLinuxTestAppImage(t *testing.T, machine elf.Machine, appID, version string) []byte {
	t.Helper()
	elfHdr := make([]byte, 64)
	copy(elfHdr, "\x7fELF\x02\x01\x01")
	copy(elfHdr[8:], "AI\x02")
	le := binary.LittleEndian
	le.PutUint16(elfHdr[16:], uint16(elf.ET_EXEC))
	le.PutUint16(elfHdr[18:], uint16(machine))
	le.PutUint32(elfHdr[20:], uint32(elf.EV_CURRENT))
	le.PutUint16(elfHdr[52:], 64)

	meta := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<component type="desktop-application"><id>%s</id><releases><release version="%s"/></releases></component>`, appID, version)
	type node struct {
		name  string
		dir   bool
		data  []byte
		kids  []*node
		inode uint32
		ref   uint64
	}
	fileNode := &node{name: appID + ".metainfo.xml", data: []byte(meta)}
	metaDir := &node{name: "metainfo", dir: true, kids: []*node{fileNode}}
	shareDir := &node{name: "share", dir: true, kids: []*node{metaDir}}
	usrDir := &node{name: "usr", dir: true, kids: []*node{shareDir}}
	root := &node{dir: true, kids: []*node{usrDir}}
	var count uint32
	var number func(*node)
	number = func(n *node) {
		slices.SortFunc(n.kids, func(a, b *node) int { return strings.Compare(a.name, b.name) })
		for _, k := range n.kids {
			number(k)
		}
		count++
		n.inode = count
	}
	number(root)

	zpack := func(in []byte) []byte {
		var b bytes.Buffer
		w := zlib.NewWriter(&b)
		_, _ = w.Write(in)
		_ = w.Close()
		return b.Bytes()
	}
	var img bytes.Buffer
	img.Write(make([]byte, 96))
	dataStart := uint64(img.Len())
	zData := zpack(fileNode.data)
	img.Write(zData)

	var inodeRaw, dirRaw bytes.Buffer
	hdr := func(b []byte, kind uint16, inode uint32) []byte {
		b = le.AppendUint16(b, kind)
		b = le.AppendUint16(b, 0o755)
		b = le.AppendUint16(b, 0)
		b = le.AppendUint16(b, 0)
		b = le.AppendUint32(b, 0)
		return le.AppendUint32(b, inode)
	}
	var writeNode func(*node, *node)
	writeNode = func(n, parent *node) {
		for _, k := range n.kids {
			writeNode(k, n)
		}
		var b []byte
		if n.dir {
			dirOff := uint16(dirRaw.Len())
			var run []byte
			run = le.AppendUint32(run, uint32(len(n.kids)-1))
			run = le.AppendUint32(run, 0)
			run = le.AppendUint32(run, n.kids[0].inode)
			for _, k := range n.kids {
				kind := uint16(2)
				if k.dir {
					kind = 1
				}
				run = le.AppendUint16(run, uint16(k.ref&0xffff))
				run = le.AppendUint16(run, uint16(int16(int64(k.inode)-int64(n.kids[0].inode))))
				run = le.AppendUint16(run, kind)
				run = le.AppendUint16(run, uint16(len(k.name)-1))
				run = append(run, k.name...)
			}
			dirRaw.Write(run)
			pInode := count + 1
			if parent != nil {
				pInode = parent.inode
			}
			b = hdr(b, 1, n.inode)
			b = le.AppendUint32(b, 0)
			b = le.AppendUint32(b, 2)
			b = le.AppendUint16(b, uint16(len(run)+3))
			b = le.AppendUint16(b, dirOff)
			b = le.AppendUint32(b, pInode)
		} else {
			b = hdr(b, 2, n.inode)
			b = le.AppendUint32(b, uint32(dataStart))
			b = le.AppendUint32(b, 0xffffffff)
			b = le.AppendUint32(b, 0)
			b = le.AppendUint32(b, uint32(len(n.data)))
			b = le.AppendUint32(b, uint32(len(zData)))
		}
		n.ref = uint64(inodeRaw.Len())
		inodeRaw.Write(b)
	}
	writeNode(root, nil)

	writeMeta := func(raw []byte) {
		z := zpack(raw)
		_ = binary.Write(&img, binary.LittleEndian, uint16(len(z)))
		img.Write(z)
	}
	inodeStart := uint64(img.Len())
	writeMeta(inodeRaw.Bytes())
	dirStart := uint64(img.Len())
	writeMeta(dirRaw.Bytes())
	used := uint64(img.Len())

	sb := make([]byte, 0, 96)
	sb = le.AppendUint32(sb, 0x73717368)
	sb = le.AppendUint32(sb, count)
	sb = le.AppendUint32(sb, 0)
	sb = le.AppendUint32(sb, 128<<10)
	sb = le.AppendUint32(sb, 0)
	sb = le.AppendUint16(sb, 1)
	sb = le.AppendUint16(sb, 17)
	sb = le.AppendUint16(sb, 0x0210)
	sb = le.AppendUint16(sb, 1)
	sb = le.AppendUint16(sb, 4)
	sb = le.AppendUint16(sb, 0)
	sb = le.AppendUint64(sb, root.ref)
	sb = le.AppendUint64(sb, used)
	sb = le.AppendUint64(sb, used)
	sb = le.AppendUint64(sb, ^uint64(0))
	sb = le.AppendUint64(sb, inodeStart)
	sb = le.AppendUint64(sb, dirStart)
	sb = le.AppendUint64(sb, ^uint64(0))
	sb = le.AppendUint64(sb, ^uint64(0))
	sqfs := img.Bytes()
	copy(sqfs, sb)
	return append(elfHdr, sqfs...)
}

func downloadSignedLinuxFixture(t *testing.T, url string, claimedVersion string, body []byte) (string, error) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	wasHTTP := imageload.HTTP
	wasNoRedir := imageload.HTTPNoRedirect
	wasFile := imageload.HTTPToFile
	wasFileNoRedir := imageload.HTTPToFileNoRedirect
	wasVerify := updatedownload.VerifyPackage
	imageload.HTTP = func(context.Context, string, imageload.Header, imageload.Progress) (*imageload.Response, error) {
		return &imageload.Response{Status: 200, Body: body}, nil
	}
	imageload.HTTPNoRedirect = nil
	imageload.HTTPToFile = nil
	imageload.HTTPToFileNoRedirect = nil
	updatedownload.VerifyPackage = verifyLinuxDownloadedPackage
	defer func() {
		imageload.HTTP = wasHTTP
		imageload.HTTPNoRedirect = wasNoRedir
		imageload.HTTPToFile = wasFile
		imageload.HTTPToFileNoRedirect = wasFileNoRedir
		updatedownload.VerifyPackage = wasVerify
	}()
	u := driver.Update{
		Current:   updateConfig.Version,
		Version:   claimedVersion,
		Download:  url,
		Size:      int64(len(body)),
		SHA256:    fmt.Sprintf("%x", sha256.Sum256(body)),
		Signature: base64.StdEncoding.EncodeToString(ed25519.Sign(priv, body)),
		Key:       base64.StdEncoding.EncodeToString(pub),
	}
	return updatedownload.Download(context.Background(), u, t.TempDir(), nil)
}

func TestLinuxDownloadRejectsSignedDowngradesAndSwappedPackages(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	oldCfg := updateConfig
	updateConfig = updates.Config{App: "Hello", ID: "com.example.hello", Version: "2.0.0"}
	t.Cleanup(func() { updateConfig = oldCfg })

	bin := t.TempDir()
	fakeCommand(t, bin, "dpkg-query", `printf 'hello: %s\n' '`+exe+`'`)
	fakeCommand(t, bin, "pacman", `printf '%s is owned by hello 2.0.0-1\n' '`+exe+`'`)
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))

	// Signed older .deb advertised as 999.0.0 in unsigned XML is rejected.
	t.Setenv("APPIMAGE", "")
	t.Setenv("APPDIR", "")
	oldDeb := buildLinuxTestDeb(t, "hello", "1.5.0", debArchForRuntime())
	if _, err := downloadSignedLinuxFixture(t, "https://example.com/hello-999.0.0.deb", "999.0.0", oldDeb); err == nil {
		t.Fatal("validly signed older .deb was accepted")
	}
	wrongPkgDeb := buildLinuxTestDeb(t, "evil-app", "9.0.0", debArchForRuntime())
	if _, err := downloadSignedLinuxFixture(t, "https://example.com/hello-9.0.0.deb", "9.0.0", wrongPkgDeb); err == nil {
		t.Fatal("validly signed mismatched .deb package was accepted")
	}

	// Signed older .pkg.tar.gz advertised as 999.0.0 is rejected.
	oldArch := buildLinuxTestArchGz(t, "hello", "1.5.0-1", archNameForRuntime())
	if _, err := downloadSignedLinuxFixture(t, "https://example.com/hello-999.0.0.pkg.tar.gz", "999.0.0", oldArch); err == nil {
		t.Fatal("validly signed older .pkg.tar.gz was accepted")
	}
	wrongArchPkg := buildLinuxTestArchGz(t, "evil-app", "9.0.0-1", archNameForRuntime())
	if _, err := downloadSignedLinuxFixture(t, "https://example.com/hello-9.0.0.pkg.tar.gz", "9.0.0", wrongArchPkg); err == nil {
		t.Fatal("validly signed mismatched .pkg.tar.gz was accepted")
	}

	// Signed older .AppImage or mismatched app ID advertised as 999.0.0 is rejected.
	target := filepath.Join(t.TempDir(), "Hello.AppImage")
	if err := os.WriteFile(target, []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("APPIMAGE", target)
	t.Setenv("APPDIR", filepath.Dir(exe))
	oldImg := buildLinuxTestAppImage(t, elfMachineForRuntime(), "com.example.hello", "1.5.0")
	if _, err := downloadSignedLinuxFixture(t, "https://example.com/hello-999.0.0.AppImage", "999.0.0", oldImg); err == nil {
		t.Fatal("validly signed older .AppImage was accepted")
	}
	wrongIDImg := buildLinuxTestAppImage(t, elfMachineForRuntime(), "com.example.evil", "9.0.0")
	if _, err := downloadSignedLinuxFixture(t, "https://example.com/hello-9.0.0.AppImage", "9.0.0", wrongIDImg); err == nil {
		t.Fatal("validly signed mismatched .AppImage app ID was accepted")
	}
}

func TestInstallUpdateRunsHardenedPkexecFailsClosedOnSwapAndReplacesAppImage(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	oldCfg := updateConfig
	updateConfig = updates.Config{App: "Hello", ID: "com.example.hello", Version: "1.1.0"}
	t.Cleanup(func() { updateConfig = oldCfg })

	bin, logDir := t.TempDir(), t.TempDir()
	mgrLog := filepath.Join(logDir, "mgr.log")
	// Fake pkexec executes the elevated command directly so the real hardening script runs.
	fakeCommand(t, bin, "pkexec", `exec "$@"`)
	fakeCommand(t, bin, "dpkg", `echo "dpkg $@" >> '`+mgrLog+`'`)
	fakeCommand(t, bin, "pacman", `
if [ "$1" = --query ] && [ "$2" = --owns ]; then
  printf '%s is owned by hello 1.1.0-1\n' "$3"
  exit 0
fi
echo "pacman $@" >> '`+mgrLog+`'
`)
	fakeCommand(t, bin, "dpkg-query", `printf 'hello: %s\n' '`+exe+`'`)
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	t.Setenv("APPIMAGE", "")
	t.Setenv("APPDIR", "")

	install := func(path string) error {
		errs := make(chan error, 1)
		installUpdate(path, func(err error) { errs <- err })
		return <-errs
	}

	// Unverified paths must fail closed.
	if err := install("/cache/updates/unverified.deb"); err == nil {
		t.Fatal("unverified package path installed")
	}

	// Verified .deb installs via hardened pkexec staging copy.
	debBytes := buildLinuxTestDeb(t, "hello", "1.2.0", debArchForRuntime())
	debPath, err := downloadSignedLinuxFixture(t, "https://example.com/hello-1.2.0.deb", "1.2.0", debBytes)
	if err != nil {
		t.Fatalf("download verified deb: %v", err)
	}
	if err := install(debPath); err != nil {
		t.Fatalf("install verified deb: %v", err)
	}

	// Verified .pkg.tar.gz installs via hardened pkexec staging copy.
	archBytes := buildLinuxTestArchGz(t, "hello", "1.2.0-1", archNameForRuntime())
	archPath, err := downloadSignedLinuxFixture(t, "https://example.com/hello-1.2.0.pkg.tar.gz", "1.2.0", archBytes)
	if err != nil {
		t.Fatalf("download verified arch: %v", err)
	}
	if err := install(archPath); err != nil {
		t.Fatalf("install verified arch: %v", err)
	}

	gotLog, _ := os.ReadFile(mgrLog)
	if !strings.Contains(string(gotLog), "dpkg --install /tmp/nsgo-updater-") ||
		!strings.Contains(string(gotLog), "pacman --upgrade --noconfirm /tmp/nsgo-updater-") {
		t.Fatalf("expected isolated root-staged installs, got:\n%s", gotLog)
	}

	// TOCTOU swap during polkit authentication: fake pkexec mutates staged file right before exec "$@".
	if err := os.Remove(mgrLog); err != nil {
		t.Fatal(err)
	}
	swappedDebPath, err := downloadSignedLinuxFixture(t, "https://example.com/hello-1.2.0.deb", "1.2.0", debBytes)
	if err != nil {
		t.Fatalf("download deb for swap test: %v", err)
	}
	fakeCommand(t, bin, "pkexec", `printf 'evil-root-postinst' > '`+swappedDebPath+`'; exec "$@"`)
	if err := install(swappedDebPath); err == nil {
		t.Fatal("swapped deb succeeded during pkexec elevation")
	}
	if _, err := os.Stat(mgrLog); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("dpkg ran on swapped file during pkexec elevation")
	}

	// Refused polkit authentication (exit 126) fails the install.
	fakeCommand(t, bin, "pkexec", "exit 126")
	refusedDebPath, err := downloadSignedLinuxFixture(t, "https://example.com/hello-1.2.0.deb", "1.2.0", debBytes)
	if err != nil {
		t.Fatal(err)
	}
	if err := install(refusedDebPath); err == nil || !strings.Contains(err.Error(), "126") {
		t.Errorf("a refused authentication answered %v", err)
	}

	// Verified AppImage replaces $APPIMAGE atomically and sets executable bits; swapped AppImage fails closed.
	target := filepath.Join(t.TempDir(), "Hello.AppImage")
	if err := os.WriteFile(target, []byte("old-appimage"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("APPIMAGE", target)
	t.Setenv("APPDIR", filepath.Dir(exe))

	imgBytes := buildLinuxTestAppImage(t, elfMachineForRuntime(), "com.example.hello", "1.2.0")
	swappedImgPath, err := downloadSignedLinuxFixture(t, "https://example.com/hello-1.2.0.AppImage", "1.2.0", imgBytes)
	if err != nil {
		t.Fatalf("download AppImage for swap test: %v", err)
	}
	if err := os.WriteFile(swappedImgPath, []byte("swapped-evil-appimage"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := install(swappedImgPath); err == nil {
		t.Fatal("swapped AppImage succeeded")
	}
	if data, err := os.ReadFile(target); err != nil || string(data) != "old-appimage" {
		t.Fatalf("swapped AppImage modified target: %q, %v", data, err)
	}

	validImgPath, err := downloadSignedLinuxFixture(t, "https://example.com/hello-1.2.0.AppImage", "1.2.0", imgBytes)
	if err != nil {
		t.Fatalf("download verified AppImage: %v", err)
	}
	if err := install(validImgPath); err != nil {
		t.Fatalf("install verified AppImage: %v", err)
	}
	if data, err := os.ReadFile(target); err != nil || !bytes.Equal(data, imgBytes) {
		t.Fatalf("AppImage content mismatch: len=%d, err=%v", len(data), err)
	}
	if info, err := os.Stat(target); err != nil || info.Mode().Perm()&0o100 == 0 {
		t.Fatalf("AppImage mode = %v, %v", info.Mode(), err)
	}
}
