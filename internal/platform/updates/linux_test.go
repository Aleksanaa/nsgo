package updates

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"compress/zlib"
	"context"
	"crypto/sha256"
	"debug/elf"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func sha256Hex(data []byte) string {
	return fmt.Sprintf("%x", sha256.Sum256(data))
}

func TestLinuxPackageFormat(t *testing.T) {
	for in, want := range map[string]LinuxPackageKind{
		"https://example.com/v1.2/hello-1.2-linux-x64.deb":          LinuxPackageDeb,
		"https://example.com/v1.2/hello-1.2-linux-x64.deb?sig=1":    LinuxPackageDeb,
		"https://example.com/v1.2/hello-1.2-linux-x64.pkg.tar.gz":   LinuxPackageArch,
		"https://example.com/v1.2/hello-1.2-linux-x64.pkg.tar.zst":  LinuxPackageArch,
		"https://example.com/v1.2/hello-1.2-linux-x64.AppImage":     LinuxPackageAppImage,
		"/cache/nsgo.updater/hello-1.2-linux-x64.pkg.tar.zst":       LinuxPackageArch,
		"/cache/nsgo.updater/hello-1.2-linux-x64.AppImage":          LinuxPackageAppImage,
		"https://example.com/v1.2/hello-1.2-linux-x64.tar.gz":       LinuxPackageNone,
		"https://example.com/v1.2/hello-1.2-linux-x64.appimage.zip": LinuxPackageNone,
	} {
		if got := LinuxPackageFormat(in); got != want {
			t.Errorf("LinuxPackageFormat(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestLinuxInstallCommand(t *testing.T) {
	digest := sha256Hex([]byte("pkg"))
	for _, tc := range []struct {
		path    string
		wantCmd string
		wantExt string
	}{
		{"/tmp/hello.deb", `dpkg --install "$pkg"`, ".deb"},
		{"/tmp/hello.pkg.tar.gz", `pacman --upgrade --noconfirm "$pkg"`, ".pkg.tar.gz"},
		{"/tmp/hello.pkg.tar.zst", `pacman --upgrade --noconfirm "$pkg"`, ".pkg.tar.zst"},
	} {
		got, err := LinuxInstallCommand(tc.path, digest, 3)
		if err != nil {
			t.Fatalf("LinuxInstallCommand(%q) error: %v", tc.path, err)
		}
		if len(got) != 9 || got[0] != "pkexec" || got[1] != "/bin/sh" || got[2] != "-eu" || got[3] != "-c" || got[5] != "nsgo-updater" || got[6] != tc.path || got[7] != digest || got[8] != "4" {
			t.Fatalf("LinuxInstallCommand(%q) = %q", tc.path, got)
		}
		if !strings.Contains(got[4], tc.wantCmd) || !strings.Contains(got[4], tc.wantExt) {
			t.Errorf("script missing %q or %q:\n%s", tc.wantCmd, tc.wantExt, got[4])
		}
	}
	for _, bad := range []struct {
		path, digest string
		size         int64
	}{
		{"/tmp/hello.tar.gz", digest, 3},
		{"/tmp/hello.AppImage", digest, 3},
		{"relative/hello.deb", digest, 3},
		{"/tmp/hello.deb", "", 3},
		{"/tmp/hello.deb", "not-a-sha256", 3},
		{"/tmp/hello.deb", digest, 0},
	} {
		if _, err := LinuxInstallCommand(bad.path, bad.digest, bad.size); err == nil {
			t.Errorf("LinuxInstallCommand(%+v) succeeded, want error", bad)
		}
	}
}

func TestLinuxInstallCommandHardenedScriptExecution(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX shell test")
	}
	for _, tc := range []struct {
		name     string
		filename string
		mgr      string
	}{
		{"deb", "staged.deb", "dpkg"},
		{"arch-gz", "staged.pkg.tar.gz", "pacman"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bin := t.TempDir()
			logFile := filepath.Join(t.TempDir(), "mgr.log")
			writeFakeScript(t, bin, tc.mgr, `printf '%s\n' "$@" >> '`+logFile+`'`)

			stageDir := t.TempDir()
			pkgPath := filepath.Join(stageDir, tc.filename)
			payload := []byte("verified-package-bytes-" + tc.name)
			if err := os.WriteFile(pkgPath, payload, 0o600); err != nil {
				t.Fatal(err)
			}
			args, err := LinuxInstallCommand(pkgPath, sha256Hex(payload), int64(len(payload)))
			if err != nil {
				t.Fatal(err)
			}
			runElevated := func() error {
				// Execute the /bin/sh command that pkexec would run after elevation.
				cmd := exec.Command(args[1], args[2:]...)
				cmd.Env = append(os.Environ(), "PATH="+bin+":"+os.Getenv("PATH"))
				return cmd.Run()
			}

			// Happy path: copies into isolated temp dir, verifies SHA-256, invokes package manager on copy.
			if err := runElevated(); err != nil {
				t.Fatalf("valid elevated install failed: %v", err)
			}
			logged, err := os.ReadFile(logFile)
			if err != nil {
				t.Fatalf("package manager did not run: %v", err)
			}
			lines := strings.Split(strings.TrimSpace(string(logged)), "\n")
			installedArg := lines[len(lines)-1]
			if installedArg == pkgPath || !strings.HasPrefix(installedArg, "/tmp/nsgo-updater-") {
				t.Fatalf("package manager received %q, want isolated root-staged copy", installedArg)
			}
			if _, err := os.Stat(filepath.Dir(installedArg)); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("isolated staging directory %q was not cleaned up: %v", filepath.Dir(installedArg), err)
			}

			// TOCTOU swap: replacing the staged file after download fails closed before dpkg/pacman runs.
			if err := os.Remove(logFile); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(pkgPath, []byte("evil-swapped-payload"), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := runElevated(); err == nil {
				t.Fatal("swapped package succeeded, want fail-closed error")
			}
			if _, err := os.Stat(logFile); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("package manager ran on swapped package: %v", err)
			}

			// Symlink swap: replacing staged path with a symlink fails closed.
			realTarget := filepath.Join(stageDir, "real.bin")
			if err := os.WriteFile(realTarget, payload, 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.Remove(pkgPath); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(realTarget, pkgPath); err != nil {
				t.Fatal(err)
			}
			if err := runElevated(); err == nil {
				t.Fatal("symlinked staged package succeeded, want fail-closed error")
			}
			if _, err := os.Stat(logFile); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("package manager ran on symlinked package: %v", err)
			}
		})
	}
}

func TestLinuxOwnershipCommand(t *testing.T) {
	got, ok := LinuxOwnershipCommand("https://example.com/app.deb", `/opt/a*b?[c]\d/app`)
	want := []string{"dpkg-query", "--search", `/opt/a\*b\?\[c]\\d/app`}
	if !ok || !slices.Equal(got, want) {
		t.Fatalf("dpkg ownership cmd = %v, %v; want %v", got, ok, want)
	}
	for _, url := range []string{"https://example.com/app.pkg.tar.gz", "https://example.com/app.pkg.tar.zst"} {
		got, ok := LinuxOwnershipCommand(url, "/opt/app/app")
		want := []string{"pacman", "--query", "--owns", "/opt/app/app"}
		if !ok || !slices.Equal(got, want) {
			t.Fatalf("pacman ownership cmd for %q = %v, %v; want %v", url, got, ok, want)
		}
	}
	if _, ok := LinuxOwnershipCommand("https://example.com/app.AppImage", "/tmp/.mount/app"); ok {
		t.Fatal("AppImage should not use a package manager ownership command")
	}
}

func TestLinuxOwningPackageParsing(t *testing.T) {
	for _, tc := range []struct {
		name    string
		out     string
		exe     string
		want    string
		wantErr bool
	}{
		{"plain dpkg", "hello-app: /opt/hello/hello\n", "/opt/hello/hello", "hello-app", false},
		{"multiarch dpkg", "hello-app:amd64: /opt/hello/hello\n", "/opt/hello/hello", "hello-app", false},
		{"multiple owners rejected", "a, b: /opt/hello/hello\n", "/opt/hello/hello", "", true},
		{"wrong path rejected", "hello-app: /opt/other/hello\n", "/opt/hello/hello", "", true},
		{"empty output rejected", "", "/opt/hello/hello", "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseDpkgSearchOutput(tc.out, tc.exe)
			if (err != nil) != tc.wantErr || got != tc.want {
				t.Fatalf("parseDpkgSearchOutput = %q, %v; want %q, err=%v", got, err, tc.want, tc.wantErr)
			}
		})
	}

	for _, tc := range []struct {
		name    string
		out     string
		want    string
		wantErr bool
	}{
		{"pacman standard", "/opt/hello/hello is owned by hello-app 1.0.0-1\n", "hello-app", false},
		{"pacman invalid", "error: No package owns /opt/hello/hello\n", "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parsePacmanOwnsOutput(tc.out)
			if (err != nil) != tc.wantErr || got != tc.want {
				t.Fatalf("parsePacmanOwnsOutput = %q, %v; want %q, err=%v", got, err, tc.want, tc.wantErr)
			}
		})
	}
}

func writeFakeScript(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestLinuxSelfUpdatableDetection(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX shell test")
	}
	const exe = "/opt/hello/hello"
	bin := t.TempDir()
	t.Setenv("PATH", bin)
	ctx := context.Background()

	// Arch install: pacman owns exe, dpkg does not.
	writeFakeScript(t, bin, "dpkg-query", "exit 1")
	writeFakeScript(t, bin, "pacman", `[ "$1" = --query ] && [ "$2" = --owns ] && [ "$3" = '/opt/hello/hello' ]`)
	for url, want := range map[string]bool{
		"https://example.com/hello-1.2-linux-x64.deb":         false,
		"https://example.com/hello-1.2-linux-x64.pkg.tar.gz":  true,
		"https://example.com/hello-1.2-linux-x64.pkg.tar.zst": true,
		"https://example.com/hello-1.2-linux-x64.AppImage":    false,
		"https://example.com/hello-1.2-linux-x64.tar.gz":      false,
	} {
		if got := LinuxSelfUpdatable(ctx, exe, "", url); got != want {
			t.Errorf("arch LinuxSelfUpdatable(%q) = %v, want %v", url, got, want)
		}
	}

	// AppImage install: appImage path is set; only .AppImage is self-updatable.
	for url, want := range map[string]bool{
		"https://example.com/hello-1.2-linux-x64.deb":         false,
		"https://example.com/hello-1.2-linux-x64.pkg.tar.gz":  false,
		"https://example.com/hello-1.2-linux-x64.pkg.tar.zst": false,
		"https://example.com/hello-1.2-linux-x64.AppImage":    true,
		"https://example.com/hello-1.2-linux-x64.tar.gz":      false,
	} {
		if got := LinuxSelfUpdatable(ctx, exe, "/home/u/Hello.AppImage", url); got != want {
			t.Errorf("appimage LinuxSelfUpdatable(%q) = %v, want %v", url, got, want)
		}
	}

	// Debian install: dpkg owns exe.
	writeFakeScript(t, bin, "dpkg-query", `[ "$1" = --search ] && [ "$2" = '/opt/hello/hello' ]`)
	writeFakeScript(t, bin, "pacman", "exit 1")
	if !LinuxSelfUpdatable(ctx, exe, "", "https://example.com/hello-1.2-linux-x64.deb") {
		t.Error("debian install should accept .deb")
	}
	if LinuxSelfUpdatable(ctx, exe, "", "https://example.com/hello-1.2-linux-x64.pkg.tar.zst") {
		t.Error("debian install should reject Arch package")
	}
}

func TestReplaceAppImageAtomicSwapExecBitsAndSymlink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX permissions test")
	}
	for _, tc := range []struct {
		name     string
		initPerm os.FileMode
		wantPerm os.FileMode
	}{
		{"0644 becomes 0755", 0o644, 0o755},
		{"0755 stays 0755", 0o755, 0o755},
		{"0700 stays 0700", 0o700, 0o700},
		{"0600 becomes 0700", 0o600, 0o700},
	} {
		t.Run(tc.name, func(t *testing.T) {
			targetDir := t.TempDir()
			stageDir := t.TempDir()
			target := filepath.Join(targetDir, "Hello.AppImage")
			staged := filepath.Join(stageDir, "hello-1.2.AppImage")
			payload := []byte("new-image-payload")
			if err := os.WriteFile(target, []byte("old-image"), tc.initPerm); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(staged, payload, 0o600); err != nil {
				t.Fatal(err)
			}
			if err := ReplaceAppImage(staged, target, sha256Hex(payload)); err != nil {
				t.Fatal(err)
			}
			got, err := os.ReadFile(target)
			if err != nil || string(got) != string(payload) {
				t.Fatalf("target content = %q, %v", got, err)
			}
			info, err := os.Stat(target)
			if err != nil || info.Mode().Perm() != tc.wantPerm {
				t.Fatalf("target mode = %o, want %o (err=%v)", info.Mode().Perm(), tc.wantPerm, err)
			}
			entries, err := os.ReadDir(targetDir)
			if err != nil || len(entries) != 1 || entries[0].Name() != "Hello.AppImage" {
				t.Fatalf("unexpected leftover files in targetDir: %v, %v", entries, err)
			}
		})
	}

	// Symlink target resolves to the real AppImage file.
	realDir := t.TempDir()
	linkDir := t.TempDir()
	realTarget := filepath.Join(realDir, "Hello-real.AppImage")
	linkTarget := filepath.Join(linkDir, "Hello.AppImage")
	staged := filepath.Join(t.TempDir(), "hello-2.0.AppImage")
	if err := os.WriteFile(realTarget, []byte("v1"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(realTarget, linkTarget); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(staged, []byte("v2"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := ReplaceAppImage(staged, linkTarget, sha256Hex([]byte("v2"))); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(realTarget); err != nil || string(got) != "v2" {
		t.Fatalf("realTarget content = %q, %v", got, err)
	}
	if fi, err := os.Lstat(linkTarget); err != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("symlink was overwritten instead of preserved: %v, %v", fi.Mode(), err)
	}
}

func TestReplaceAppImageRollbackAndErrors(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX permissions test")
	}
	t.Run("rename failure rolls back and removes temp file", func(t *testing.T) {
		targetDir := t.TempDir()
		target := filepath.Join(targetDir, "Hello.AppImage")
		staged := filepath.Join(t.TempDir(), "hello-2.0.AppImage")
		if err := os.WriteFile(target, []byte("original-v1"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(staged, []byte("new-v2"), 0o600); err != nil {
			t.Fatal(err)
		}
		was := renameFile
		renameFile = func(string, string) error { return errors.New("simulated rename failure") }
		t.Cleanup(func() { renameFile = was })

		if err := ReplaceAppImage(staged, target, sha256Hex([]byte("new-v2"))); err == nil {
			t.Fatal("expected rename error")
		}
		if got, err := os.ReadFile(target); err != nil || string(got) != "original-v1" {
			t.Fatalf("original AppImage altered on failure: %q, %v", got, err)
		}
		if entries, _ := os.ReadDir(targetDir); len(entries) != 1 || entries[0].Name() != "Hello.AppImage" {
			t.Fatalf("temp file leaked after rollback: %v", entries)
		}
	})

	t.Run("swapped staged file and symlink rejected", func(t *testing.T) {
		targetDir := t.TempDir()
		target := filepath.Join(targetDir, "Hello.AppImage")
		staged := filepath.Join(t.TempDir(), "hello-2.0.AppImage")
		if err := os.WriteFile(target, []byte("original-v1"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(staged, []byte("swapped-evil"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := ReplaceAppImage(staged, target, sha256Hex([]byte("expected-good"))); err == nil {
			t.Fatal("swapped AppImage accepted")
		}
		if got, _ := os.ReadFile(target); string(got) != "original-v1" {
			t.Fatalf("target altered on SHA-256 mismatch: %q", got)
		}
		if entries, _ := os.ReadDir(targetDir); len(entries) != 1 || entries[0].Name() != "Hello.AppImage" {
			t.Fatalf("temp file leaked on mismatch: %v", entries)
		}

		// Symlink staged file is refused.
		linkStaged := filepath.Join(t.TempDir(), "link.AppImage")
		if err := os.Symlink(staged, linkStaged); err != nil {
			t.Fatal(err)
		}
		if err := ReplaceAppImage(linkStaged, target, sha256Hex([]byte("swapped-evil"))); err == nil {
			t.Fatal("symlinked staged AppImage accepted")
		}
	})

	t.Run("invalid targets and missing staged file", func(t *testing.T) {
		staged := filepath.Join(t.TempDir(), "hello.AppImage")
		if err := os.WriteFile(staged, []byte("v2"), 0o600); err != nil {
			t.Fatal(err)
		}
		sum := sha256Hex([]byte("v2"))
		if err := ReplaceAppImage(staged, "", sum); err == nil {
			t.Error("empty target accepted")
		}
		if err := ReplaceAppImage(staged, filepath.Join(t.TempDir(), "missing.AppImage"), sum); err == nil {
			t.Error("missing target accepted")
		}
		if err := ReplaceAppImage(staged, t.TempDir(), sum); err == nil {
			t.Error("directory target accepted")
		}
		target := filepath.Join(t.TempDir(), "Hello.AppImage")
		if err := os.WriteFile(target, []byte("v1"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := ReplaceAppImage(filepath.Join(t.TempDir(), "missing.AppImage"), target, sum); err == nil {
			t.Error("missing staged file accepted")
		}
		if err := ReplaceAppImage(staged, target, ""); err == nil {
			t.Error("empty SHA-256 accepted")
		}
		if got, _ := os.ReadFile(target); string(got) != "v1" {
			t.Fatalf("target changed on missing staged file: %q", got)
		}
	})

	t.Run("read-only target directory leaves original intact", func(t *testing.T) {
		if os.Geteuid() == 0 {
			t.Skip("root ignores directory write bits")
		}
		targetDir := t.TempDir()
		target := filepath.Join(targetDir, "Hello.AppImage")
		staged := filepath.Join(t.TempDir(), "hello-2.0.AppImage")
		if err := os.WriteFile(target, []byte("v1"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(staged, []byte("v2"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(targetDir, 0o500); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(targetDir, 0o700) })

		if err := ReplaceAppImage(staged, target, sha256Hex([]byte("v2"))); err == nil {
			t.Fatal("expected error for read-only directory")
		}
		if got, _ := os.ReadFile(target); string(got) != "v1" {
			t.Fatalf("target altered in read-only dir: %q", got)
		}
	})
}

// --- Test fixtures for Linux package metadata verification ---

func buildTestDeb(t *testing.T, pkg, version, arch string) []byte {
	t.Helper()
	control := fmt.Sprintf("Package: %s\nVersion: %s\nArchitecture: %s\nDescription: Test\n", pkg, version, arch)
	var ctBuf bytes.Buffer
	gz := gzip.NewWriter(&ctBuf)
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
	}{{"debian-binary", []byte("2.0\n")}, {"control.tar.gz", ctBuf.Bytes()}} {
		fmt.Fprintf(&deb, "%-16s%-12d%-6d%-6d%-8s%-10d`\n", m.name, 0, 0, 0, "100644", len(m.data))
		deb.Write(m.data)
		if len(m.data)%2 == 1 {
			deb.WriteByte('\n')
		}
	}
	return deb.Bytes()
}

func buildTestArchTar(t *testing.T, pkgname, pkgver, arch string) []byte {
	t.Helper()
	info := fmt.Sprintf("pkgname = %s\npkgver = %s\narch = %s\n", pkgname, pkgver, arch)
	var tarBuf bytes.Buffer
	tw := tar.NewWriter(&tarBuf)
	if err := tw.WriteHeader(&tar.Header{Name: ".PKGINFO", Mode: 0o644, Size: int64(len(info)), Typeflag: tar.TypeReg}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write([]byte(info)); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	return tarBuf.Bytes()
}

func buildTestArchGz(t *testing.T, pkgname, pkgver, arch string) []byte {
	t.Helper()
	rawTar := buildTestArchTar(t, pkgname, pkgver, arch)
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	if _, err := gz.Write(rawTar); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func buildTestAppImage(t *testing.T, machine elf.Machine, filePath string, metainfoXML string) []byte {
	t.Helper()
	// Minimal valid ELF64 header (64 bytes, 0 sections/programs -> ELF end = 64).
	elfHdr := make([]byte, 64)
	copy(elfHdr, "\x7fELF\x02\x01\x01")
	copy(elfHdr[8:], "AI\x02")
	le := binary.LittleEndian
	le.PutUint16(elfHdr[16:], uint16(elf.ET_EXEC))
	le.PutUint16(elfHdr[18:], uint16(machine))
	le.PutUint32(elfHdr[20:], uint32(elf.EV_CURRENT))
	le.PutUint16(elfHdr[52:], 64)

	sqfs := buildMinimalSquashFS(t, map[string][]byte{filePath: []byte(metainfoXML)})
	return append(elfHdr, sqfs...)
}

type testSqfsNode struct {
	name  string
	dir   bool
	data  []byte
	kids  []*testSqfsNode
	inode uint32
	ref   uint64
}

func buildMinimalSquashFS(t *testing.T, files map[string][]byte) []byte {
	t.Helper()
	root := &testSqfsNode{dir: true}
	dirs := map[string]*testSqfsNode{"": root}
	var dirOf func(string) *testSqfsNode
	dirOf = func(p string) *testSqfsNode {
		if d, ok := dirs[p]; ok {
			return d
		}
		parent, base := "", p
		if i := strings.LastIndexByte(p, '/'); i >= 0 {
			parent, base = p[:i], p[i+1:]
		}
		d := &testSqfsNode{name: base, dir: true}
		pNode := dirOf(parent)
		pNode.kids = append(pNode.kids, d)
		dirs[p] = d
		return d
	}
	for p, data := range files {
		parent, base := "", p
		if i := strings.LastIndexByte(p, '/'); i >= 0 {
			parent, base = p[:i], p[i+1:]
		}
		pNode := dirOf(parent)
		pNode.kids = append(pNode.kids, &testSqfsNode{name: base, data: data})
	}
	var count uint32
	var number func(*testSqfsNode)
	number = func(n *testSqfsNode) {
		slices.SortFunc(n.kids, func(a, b *testSqfsNode) int { return strings.Compare(a.name, b.name) })
		for _, k := range n.kids {
			number(k)
		}
		count++
		n.inode = count
	}
	number(root)

	zlibCompress := func(in []byte) []byte {
		var b bytes.Buffer
		w := zlib.NewWriter(&b)
		_, _ = w.Write(in)
		_ = w.Close()
		return b.Bytes()
	}

	var img bytes.Buffer
	img.Write(make([]byte, 96))
	type fd struct {
		start uint64
		sizes []uint32
	}
	fileLoc := map[*testSqfsNode]fd{}
	var walkData func(*testSqfsNode)
	walkData = func(n *testSqfsNode) {
		for _, k := range n.kids {
			walkData(k)
		}
		if n.dir || len(n.data) == 0 {
			return
		}
		loc := fd{start: uint64(img.Len())}
		z := zlibCompress(n.data)
		img.Write(z)
		loc.sizes = append(loc.sizes, uint32(len(z)))
		fileLoc[n] = loc
	}
	walkData(root)

	le := binary.LittleEndian
	var inodeRaw, dirRaw bytes.Buffer
	writeHdr := func(b []byte, kind uint16, inode uint32) []byte {
		b = le.AppendUint16(b, kind)
		b = le.AppendUint16(b, 0o755)
		b = le.AppendUint16(b, 0)
		b = le.AppendUint16(b, 0)
		b = le.AppendUint32(b, 0)
		return le.AppendUint32(b, inode)
	}
	var writeNode func(*testSqfsNode, *testSqfsNode)
	writeNode = func(n, parent *testSqfsNode) {
		for _, k := range n.kids {
			writeNode(k, n)
		}
		var b []byte
		if n.dir {
			dirOff := uint16(dirRaw.Len())
			var run []byte
			if len(n.kids) > 0 {
				run = le.AppendUint32(run, uint32(len(n.kids)-1))
				run = le.AppendUint32(run, 0)
				run = le.AppendUint32(run, n.kids[0].inode)
				for _, k := range n.kids {
					kind := uint16(sqfsInodeFile)
					if k.dir {
						kind = sqfsInodeDir
					}
					run = le.AppendUint16(run, uint16(k.ref&0xffff))
					run = le.AppendUint16(run, uint16(int16(int64(k.inode)-int64(n.kids[0].inode))))
					run = le.AppendUint16(run, kind)
					run = le.AppendUint16(run, uint16(len(k.name)-1))
					run = append(run, k.name...)
				}
				dirRaw.Write(run)
			}
			parentInode := count + 1
			if parent != nil {
				parentInode = parent.inode
			}
			b = writeHdr(b, sqfsInodeDir, n.inode)
			b = le.AppendUint32(b, 0)
			b = le.AppendUint32(b, 2)
			b = le.AppendUint16(b, uint16(len(run)+3))
			b = le.AppendUint16(b, dirOff)
			b = le.AppendUint32(b, parentInode)
		} else {
			loc := fileLoc[n]
			b = writeHdr(b, sqfsInodeFile, n.inode)
			b = le.AppendUint32(b, uint32(loc.start))
			b = le.AppendUint32(b, sqfsNoFragment)
			b = le.AppendUint32(b, 0)
			b = le.AppendUint32(b, uint32(len(n.data)))
			for _, sz := range loc.sizes {
				b = le.AppendUint32(b, sz)
			}
		}
		n.ref = uint64(inodeRaw.Len())
		inodeRaw.Write(b)
	}
	writeNode(root, nil)

	writeMetaBlock := func(raw []byte) {
		z := zlibCompress(raw)
		_ = binary.Write(&img, binary.LittleEndian, uint16(len(z)))
		img.Write(z)
	}
	inodeStart := uint64(img.Len())
	writeMetaBlock(inodeRaw.Bytes())
	dirStart := uint64(img.Len())
	writeMetaBlock(dirRaw.Bytes())
	used := uint64(img.Len())

	sb := make([]byte, 0, 96)
	sb = le.AppendUint32(sb, sqfsMagic)
	sb = le.AppendUint32(sb, count)
	sb = le.AppendUint32(sb, 0)
	sb = le.AppendUint32(sb, 128<<10)
	sb = le.AppendUint32(sb, 0)
	sb = le.AppendUint16(sb, sqfsGzip)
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
	out := img.Bytes()
	copy(out, sb)
	return out
}

func TestVerifyLinuxPackageDeb(t *testing.T) {
	expect := LinuxPackageExpectation{PackageName: "hello", CurrentVersion: "2.0.0", Arch: "amd64"}
	for _, tc := range []struct {
		name    string
		pkg     string
		version string
		arch    string
		current string
		wantErr bool
	}{
		{"newer version accepted", "hello", "2.1.0", "amd64", "2.0.0", false},
		{"older version downgrade rejected", "hello", "1.9.0", "amd64", "2.0.0", true},
		{"same version replay rejected", "hello", "2.0.0", "amd64", "2.0.0", true},
		{"prerelease downgrade from release rejected", "hello", "2.0.0~beta.1", "amd64", "2.0.0", true},
		{"prerelease downgrade from newer prerelease rejected", "hello", "2.0.0~beta.1", "amd64", "2.0.0-beta.2", true},
		{"prerelease upgrade accepted", "hello", "2.0.0~beta.2", "amd64", "2.0.0-beta.1", false},
		{"release upgrade from prerelease accepted", "hello", "2.0.0", "amd64", "2.0.0-beta.2", false},
		{"mismatched package name rejected", "other-app", "9.0.0", "amd64", "2.0.0", true},
		{"mismatched arch rejected", "hello", "2.1.0", "arm64", "2.0.0", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			deb := buildTestDeb(t, tc.pkg, tc.version, tc.arch)
			exp := expect
			exp.CurrentVersion = tc.current
			err := VerifyLinuxPackageReader(bytes.NewReader(deb), int64(len(deb)), LinuxPackageDeb, exp)
			if (err != nil) != tc.wantErr {
				t.Fatalf("VerifyLinuxPackageReader = %v, wantErr=%v", err, tc.wantErr)
			}
		})
	}
	if err := VerifyLinuxPackageReader(bytes.NewReader([]byte("not a deb")), 9, LinuxPackageDeb, expect); err == nil {
		t.Fatal("corrupt deb accepted")
	}
}

func TestVerifyLinuxPackageArch(t *testing.T) {
	expect := LinuxPackageExpectation{PackageName: "hello", CurrentVersion: "2.0.0", Arch: "amd64"}
	for _, tc := range []struct {
		name    string
		pkg     string
		version string
		arch    string
		current string
		wantErr bool
	}{
		{"newer version accepted", "hello", "2.1.0-1", "x86_64", "2.0.0", false},
		{"older version downgrade rejected", "hello", "1.9.0-1", "x86_64", "2.0.0", true},
		{"same version replay rejected", "hello", "2.0.0-1", "x86_64", "2.0.0", true},
		{"prerelease downgrade from release rejected", "hello", "2.0.0_beta.1-1", "x86_64", "2.0.0", true},
		{"prerelease downgrade from newer prerelease rejected", "hello", "2.0.0_beta.1-1", "x86_64", "2.0.0-beta.2", true},
		{"prerelease upgrade accepted", "hello", "2.0.0_beta.2-1", "x86_64", "2.0.0-beta.1", false},
		{"release upgrade from prerelease accepted", "hello", "2.0.0-1", "x86_64", "2.0.0-beta.1", false},
		{"mismatched pkgname rejected", "other-app", "9.0.0-1", "x86_64", "2.0.0", true},
		{"mismatched arch rejected", "hello", "2.1.0-1", "aarch64", "2.0.0", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pkg := buildTestArchGz(t, tc.pkg, tc.version, tc.arch)
			exp := expect
			exp.CurrentVersion = tc.current
			err := VerifyLinuxPackageReader(bytes.NewReader(pkg), int64(len(pkg)), LinuxPackageArch, exp)
			if (err != nil) != tc.wantErr {
				t.Fatalf("VerifyLinuxPackageReader = %v, wantErr=%v", err, tc.wantErr)
			}
		})
	}

	if runtime.GOOS != "windows" {
		t.Run("zstd fails closed without zstd binary and parses with zstd binary", func(t *testing.T) {
			// Synthetic zstd-magic-prefixed payload (4-byte zstd magic + raw tar) decoded by a fake zstd in PATH.
			rawTar := buildTestArchTar(t, "hello", "2.1.0-1", "x86_64")
			zstPayload := append([]byte{0x28, 0xb5, 0x2f, 0xfd}, rawTar...)

			origPath := os.Getenv("PATH")
			emptyBin := t.TempDir()
			t.Setenv("PATH", emptyBin)
			if err := VerifyLinuxPackageReader(bytes.NewReader(zstPayload), int64(len(zstPayload)), LinuxPackageArch, expect); err == nil {
				t.Fatal("zstd package accepted without zstd decompressor")
			}

			bin := t.TempDir()
			writeFakeScript(t, bin, "zstd", `dd bs=1 skip=4 2>/dev/null`)
			t.Setenv("PATH", bin+":"+origPath)
			if err := VerifyLinuxPackageReader(bytes.NewReader(zstPayload), int64(len(zstPayload)), LinuxPackageArch, expect); err != nil {
				t.Fatalf("valid zstd package rejected: %v", err)
			}
			oldTar := buildTestArchTar(t, "hello", "1.5.0-1", "x86_64")
			oldZst := append([]byte{0x28, 0xb5, 0x2f, 0xfd}, oldTar...)
			if err := VerifyLinuxPackageReader(bytes.NewReader(oldZst), int64(len(oldZst)), LinuxPackageArch, expect); err == nil {
				t.Fatal("downgrade zstd package accepted")
			}
		})
	}
}

func TestVerifyLinuxPackageAppImage(t *testing.T) {
	metainfo := func(id, version string) string {
		return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<component type="desktop-application">
  <id>%s</id>
  <releases><release version="%s" date="2026-12-11"/></releases>
</component>`, id, version)
	}
	expect := LinuxPackageExpectation{AppID: "com.example.hello", CurrentVersion: "2.0.0", Arch: "amd64"}

	for _, tc := range []struct {
		name     string
		machine  elf.Machine
		metaPath string
		metaID   string
		version  string
		wantErr  bool
	}{
		{"newer AppImage accepted", elf.EM_X86_64, "usr/share/metainfo/com.example.hello.metainfo.xml", "com.example.hello", "2.1.0", false},
		{"older AppImage downgrade rejected", elf.EM_X86_64, "usr/share/metainfo/com.example.hello.metainfo.xml", "com.example.hello", "1.9.0", true},
		{"same version AppImage replay rejected", elf.EM_X86_64, "usr/share/metainfo/com.example.hello.metainfo.xml", "com.example.hello", "2.0.0", true},
		{"mismatched app ID inside metainfo rejected", elf.EM_X86_64, "usr/share/metainfo/com.example.hello.metainfo.xml", "com.example.other", "3.0.0", true},
		{"mismatched metainfo filename rejected", elf.EM_X86_64, "usr/share/metainfo/com.example.other.metainfo.xml", "com.example.other", "3.0.0", true},
		{"wrong ELF architecture rejected", elf.EM_AARCH64, "usr/share/metainfo/com.example.hello.metainfo.xml", "com.example.hello", "2.1.0", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			img := buildTestAppImage(t, tc.machine, tc.metaPath, metainfo(tc.metaID, tc.version))
			err := VerifyLinuxPackageReader(bytes.NewReader(img), int64(len(img)), LinuxPackageAppImage, expect)
			if (err != nil) != tc.wantErr {
				t.Fatalf("VerifyLinuxPackageReader = %v, wantErr=%v", err, tc.wantErr)
			}
		})
	}
}
