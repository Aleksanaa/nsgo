//go:build !nsgo_noupdates

package updates

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"compress/zlib"
	"context"
	"debug/elf"
	"encoding/binary"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"runtime"
	"strconv"
	"strings"
)

const (
	maxPackageMetadataBytes = 1 << 20
	maxDebControlTarBytes   = 8 << 20
)

// LinuxPackageExpectation describes the running Linux installation that a
// downloaded package must match and strictly advance.
type LinuxPackageExpectation struct {
	// PackageName is the Debian or Arch package owning os.Executable().
	PackageName string
	// AppID is the application identifier embedded in an AppImage's AppStream
	// metainfo.
	AppID string
	// CurrentVersion is the currently running version.
	CurrentVersion string
	// Arch is the expected Go architecture (defaults to runtime.GOARCH).
	Arch string
}

// LinuxPackageMetadata holds the verified identity, version, and architecture
// read from inside a Linux package archive or AppImage.
type LinuxPackageMetadata struct {
	Name    string
	Version string
	Arch    string
}

// VerifyLinuxPackage inspects the verified bytes of f according to kind and
// rejects any package whose embedded identity, architecture, or version does
// not match expect or is not strictly newer than expect.CurrentVersion.
func VerifyLinuxPackage(f *os.File, kind LinuxPackageKind, expect LinuxPackageExpectation) error {
	if f == nil {
		return errors.New("updater: missing staged package")
	}
	info, err := f.Stat()
	if err != nil {
		return fmt.Errorf("updater: stat staged package: %w", err)
	}
	if !info.Mode().IsRegular() {
		return errors.New("updater: staged package is not a regular file")
	}
	return VerifyLinuxPackageReader(f, info.Size(), kind, expect)
}

// VerifyLinuxPackageReader verifies embedded Linux package metadata from r.
func VerifyLinuxPackageReader(r io.ReaderAt, size int64, kind LinuxPackageKind, expect LinuxPackageExpectation) error {
	if strings.TrimSpace(expect.CurrentVersion) == "" {
		return errors.New("updater: current app version is unknown")
	}
	arch := expect.Arch
	if arch == "" {
		arch = runtime.GOARCH
	}
	meta, err := InspectLinuxPackage(r, size, kind, expect.AppID)
	if err != nil {
		return err
	}
	switch kind {
	case LinuxPackageDeb:
		if expect.PackageName == "" {
			return errors.New("updater: owning Debian package name is unknown")
		}
		if meta.Name != expect.PackageName {
			return fmt.Errorf("updater: Debian package %q does not match installed package %q", meta.Name, expect.PackageName)
		}
		wantArch, ok := debArchFor(arch)
		if !ok || meta.Arch != wantArch {
			return fmt.Errorf("updater: Debian package architecture %q does not match %q", meta.Arch, wantArch)
		}
		if !debVersionNewer(meta.Version, expect.CurrentVersion) {
			return fmt.Errorf("updater: Debian package version %q is not newer than %q", meta.Version, expect.CurrentVersion)
		}
		return nil

	case LinuxPackageArch:
		if expect.PackageName == "" {
			return errors.New("updater: owning Arch package name is unknown")
		}
		if meta.Name != expect.PackageName {
			return fmt.Errorf("updater: Arch package %q does not match installed package %q", meta.Name, expect.PackageName)
		}
		wantArch, ok := archLinuxArchFor(arch)
		if !ok || meta.Arch != wantArch {
			return fmt.Errorf("updater: Arch package architecture %q does not match %q", meta.Arch, wantArch)
		}
		if !archVersionNewer(meta.Version, expect.CurrentVersion) {
			return fmt.Errorf("updater: Arch package version %q is not newer than %q", meta.Version, expect.CurrentVersion)
		}
		return nil

	case LinuxPackageAppImage:
		if expect.AppID == "" {
			return errors.New("updater: running AppImage application ID is unknown")
		}
		if meta.Name != expect.AppID && meta.Name != expect.AppID+".desktop" {
			return fmt.Errorf("updater: AppImage app ID %q does not match %q", meta.Name, expect.AppID)
		}
		if meta.Arch != arch {
			return fmt.Errorf("updater: AppImage architecture %q does not match %q", meta.Arch, arch)
		}
		if !appImageVersionNewer(meta.Version, expect.CurrentVersion) {
			return fmt.Errorf("updater: AppImage version %q is not newer than %q", meta.Version, expect.CurrentVersion)
		}
		return nil

	default:
		return errors.New("updater: unsupported Linux package format")
	}
}

// InspectLinuxPackage extracts embedded package identity, version, and
// architecture metadata from a .deb, .pkg.tar.*, or .AppImage stream.
func InspectLinuxPackage(r io.ReaderAt, size int64, kind LinuxPackageKind, appID string) (LinuxPackageMetadata, error) {
	switch kind {
	case LinuxPackageDeb:
		return inspectDeb(r, size)
	case LinuxPackageArch:
		return inspectArch(r, size)
	case LinuxPackageAppImage:
		return inspectAppImage(r, size, appID)
	default:
		return LinuxPackageMetadata{}, errors.New("updater: unsupported Linux package format")
	}
}

func debArchFor(goarch string) (string, bool) {
	switch goarch {
	case "amd64":
		return "amd64", true
	case "arm64":
		return "arm64", true
	case "386":
		return "i386", true
	case "arm":
		return "armhf", true
	default:
		return "", false
	}
}

func archLinuxArchFor(goarch string) (string, bool) {
	switch goarch {
	case "amd64":
		return "x86_64", true
	case "arm64":
		return "aarch64", true
	case "386":
		return "i686", true
	case "arm":
		return "armv7h", true
	default:
		return "", false
	}
}

func elfMachineToGoArch(m elf.Machine) (string, bool) {
	switch m {
	case elf.EM_X86_64:
		return "amd64", true
	case elf.EM_AARCH64:
		return "arm64", true
	case elf.EM_386:
		return "386", true
	case elf.EM_ARM:
		return "arm", true
	default:
		return "", false
	}
}

// --- Debian .deb inspection ---

func inspectDeb(r io.ReaderAt, size int64) (LinuxPackageMetadata, error) {
	const arMagic = "!<arch>\n"
	if size < int64(len(arMagic)) {
		return LinuxPackageMetadata{}, errors.New("updater: Debian package is truncated")
	}
	var magic [8]byte
	if _, err := r.ReadAt(magic[:], 0); err != nil {
		return LinuxPackageMetadata{}, fmt.Errorf("updater: read Debian package header: %w", err)
	}
	if string(magic[:]) != arMagic {
		return LinuxPackageMetadata{}, errors.New("updater: file is not a valid Debian package")
	}

	var (
		offset       int64 = int64(len(arMagic))
		sawDebBinary       = false
		controlName  string
		controlData  []byte
	)
	for offset < size {
		if size-offset < 60 {
			return LinuxPackageMetadata{}, errors.New("updater: truncated ar header in Debian package")
		}
		var hdr [60]byte
		if _, err := r.ReadAt(hdr[:], offset); err != nil {
			return LinuxPackageMetadata{}, fmt.Errorf("updater: read Debian ar header: %w", err)
		}
		if hdr[58] != '`' || hdr[59] != '\n' {
			return LinuxPackageMetadata{}, errors.New("updater: malformed ar header in Debian package")
		}
		name := strings.TrimSuffix(strings.TrimRight(string(hdr[0:16]), " "), "/")
		memberSize, err := strconv.ParseInt(strings.TrimSpace(string(hdr[48:58])), 10, 64)
		if err != nil || memberSize < 0 || offset+60+memberSize > size {
			return LinuxPackageMetadata{}, errors.New("updater: invalid ar member size in Debian package")
		}
		dataStart := offset + 60
		switch name {
		case "debian-binary":
			if memberSize > 64 {
				return LinuxPackageMetadata{}, errors.New("updater: oversized debian-binary member")
			}
			buf := make([]byte, memberSize)
			if _, err := r.ReadAt(buf, dataStart); err != nil {
				return LinuxPackageMetadata{}, err
			}
			if !strings.HasPrefix(strings.TrimSpace(string(buf)), "2.") {
				return LinuxPackageMetadata{}, errors.New("updater: unsupported Debian package format version")
			}
			sawDebBinary = true
		case "control.tar", "control.tar.gz":
			if memberSize > maxDebControlTarBytes {
				return LinuxPackageMetadata{}, errors.New("updater: Debian control archive exceeds size limit")
			}
			controlName = name
			controlData = make([]byte, memberSize)
			if _, err := r.ReadAt(controlData, dataStart); err != nil {
				return LinuxPackageMetadata{}, err
			}
		default:
			if strings.HasPrefix(name, "control.tar.") {
				return LinuxPackageMetadata{}, fmt.Errorf("updater: unsupported Debian control archive %q", name)
			}
		}
		offset = dataStart + memberSize
		if memberSize%2 == 1 {
			offset++
		}
	}
	if !sawDebBinary || len(controlData) == 0 {
		return LinuxPackageMetadata{}, errors.New("updater: Debian package is missing control metadata")
	}

	var tarStream io.Reader = bytes.NewReader(controlData)
	if controlName == "control.tar.gz" {
		gz, err := gzip.NewReader(tarStream)
		if err != nil {
			return LinuxPackageMetadata{}, fmt.Errorf("updater: read Debian control.tar.gz: %w", err)
		}
		defer gz.Close()
		tarStream = gz
	}
	controlBytes, err := readTarFile(tarStream, "control")
	if err != nil {
		return LinuxPackageMetadata{}, fmt.Errorf("updater: read Debian control file: %w", err)
	}
	return parseDebControl(controlBytes)
}

func parseDebControl(data []byte) (LinuxPackageMetadata, error) {
	var meta LinuxPackageMetadata
	seen := map[string]bool{}
	for line := range strings.SplitSeq(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n") {
		if line == "" {
			break
		}
		if line[0] == ' ' || line[0] == '\t' {
			continue
		}
		key, val, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		key = strings.ToLower(strings.TrimSpace(key))
		val = strings.TrimSpace(val)
		switch key {
		case "package":
			if seen[key] {
				return LinuxPackageMetadata{}, errors.New("updater: duplicate Package field in Debian control")
			}
			seen[key] = true
			meta.Name = val
		case "version":
			if seen[key] {
				return LinuxPackageMetadata{}, errors.New("updater: duplicate Version field in Debian control")
			}
			seen[key] = true
			meta.Version = val
		case "architecture":
			if seen[key] {
				return LinuxPackageMetadata{}, errors.New("updater: duplicate Architecture field in Debian control")
			}
			seen[key] = true
			meta.Arch = val
		}
	}
	if meta.Name == "" || meta.Version == "" || meta.Arch == "" {
		return LinuxPackageMetadata{}, errors.New("updater: Debian control metadata is incomplete")
	}
	return meta, nil
}

// --- Arch .pkg.tar.* inspection ---

func inspectArch(r io.ReaderAt, size int64) (LinuxPackageMetadata, error) {
	if size < 4 {
		return LinuxPackageMetadata{}, errors.New("updater: Arch package is truncated")
	}
	var magic [4]byte
	if _, err := r.ReadAt(magic[:], 0); err != nil {
		return LinuxPackageMetadata{}, fmt.Errorf("updater: read Arch package header: %w", err)
	}
	sr := io.NewSectionReader(r, 0, size)
	switch {
	case magic[0] == 0x1f && magic[1] == 0x8b:
		gz, err := gzip.NewReader(sr)
		if err != nil {
			return LinuxPackageMetadata{}, fmt.Errorf("updater: open gzip Arch package: %w", err)
		}
		defer gz.Close()
		pkginfo, err := readTarFile(gz, ".PKGINFO")
		if err != nil {
			return LinuxPackageMetadata{}, fmt.Errorf("updater: read Arch .PKGINFO: %w", err)
		}
		return parseArchPkgInfo(pkginfo)

	case magic[0] == 0x28 && magic[1] == 0xb5 && magic[2] == 0x2f && magic[3] == 0xfd:
		pkginfo, err := readZstdTarFile(sr, ".PKGINFO")
		if err != nil {
			return LinuxPackageMetadata{}, fmt.Errorf("updater: read zstd Arch .PKGINFO: %w", err)
		}
		return parseArchPkgInfo(pkginfo)

	default:
		return LinuxPackageMetadata{}, errors.New("updater: unsupported Arch package compression")
	}
}

func readZstdTarFile(src io.Reader, target string) ([]byte, error) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cmd := exec.CommandContext(ctx, "zstd", "-d", "-q", "-c")
	cmd.Stdin = src
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("zstd decompressor unavailable: %w", err)
	}
	data, readErr := readTarFile(stdout, target)
	// Stop zstd once we have .PKGINFO (the first entry in Arch packages) so large
	// payloads do not need to be decompressed to EOF.
	cancel()
	_ = stdout.Close()
	waitErr := cmd.Wait()
	if readErr != nil {
		if waitErr != nil {
			return nil, fmt.Errorf("%w (%v)", readErr, waitErr)
		}
		return nil, readErr
	}
	return data, nil
}

func readTarFile(r io.Reader, target string) ([]byte, error) {
	tr := tar.NewReader(r)
	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return nil, fmt.Errorf("%s not found in archive", target)
		}
		if err != nil {
			return nil, err
		}
		name := strings.TrimPrefix(path.Clean(hdr.Name), "./")
		if name != target {
			continue
		}
		if hdr.Typeflag != tar.TypeReg && hdr.Typeflag != tar.TypeRegA {
			return nil, fmt.Errorf("%s is not a regular file", target)
		}
		data, err := io.ReadAll(io.LimitReader(tr, maxPackageMetadataBytes+1))
		if err != nil {
			return nil, err
		}
		if len(data) > maxPackageMetadataBytes {
			return nil, fmt.Errorf("%s exceeds metadata size limit", target)
		}
		return data, nil
	}
}

func parseArchPkgInfo(data []byte) (LinuxPackageMetadata, error) {
	var meta LinuxPackageMetadata
	seen := map[string]bool{}
	for line := range strings.SplitSeq(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.TrimSpace(val)
		switch key {
		case "pkgname":
			if seen[key] {
				return LinuxPackageMetadata{}, errors.New("updater: duplicate pkgname in .PKGINFO")
			}
			seen[key] = true
			meta.Name = val
		case "pkgver":
			if seen[key] {
				return LinuxPackageMetadata{}, errors.New("updater: duplicate pkgver in .PKGINFO")
			}
			seen[key] = true
			meta.Version = val
		case "arch":
			if seen[key] {
				return LinuxPackageMetadata{}, errors.New("updater: duplicate arch in .PKGINFO")
			}
			seen[key] = true
			meta.Arch = val
		}
	}
	if meta.Name == "" || meta.Version == "" || meta.Arch == "" {
		return LinuxPackageMetadata{}, errors.New("updater: Arch .PKGINFO metadata is incomplete")
	}
	return meta, nil
}

// --- AppImage ELF + SquashFS 4.0 + AppStream metainfo inspection ---

func inspectAppImage(r io.ReaderAt, size int64, appID string) (LinuxPackageMetadata, error) {
	if appID == "" {
		return LinuxPackageMetadata{}, errors.New("updater: AppImage app ID is required for verification")
	}
	ef, err := elf.NewFile(io.NewSectionReader(r, 0, size))
	if err != nil {
		return LinuxPackageMetadata{}, fmt.Errorf("updater: AppImage ELF header: %w", err)
	}
	defer ef.Close()
	arch, ok := elfMachineToGoArch(ef.Machine)
	if !ok {
		return LinuxPackageMetadata{}, fmt.Errorf("updater: unsupported AppImage ELF machine %v", ef.Machine)
	}
	sqfsOffset, err := elfEndOffset(r, size, ef)
	if err != nil {
		return LinuxPackageMetadata{}, err
	}
	candidates := []string{
		"usr/share/metainfo/" + appID + ".metainfo.xml",
		"usr/share/metainfo/" + appID + ".appdata.xml",
	}
	var (
		xmlData []byte
		lastErr error
	)
	for _, candidate := range candidates {
		data, err := readSquashFSFile(r, sqfsOffset, size, candidate)
		if err == nil {
			xmlData = data
			break
		}
		lastErr = err
	}
	if len(xmlData) == 0 {
		return LinuxPackageMetadata{}, fmt.Errorf("updater: AppImage lacks embedded AppStream metadata: %w", lastErr)
	}
	id, version, err := parseAppStreamMetainfo(xmlData)
	if err != nil {
		return LinuxPackageMetadata{}, err
	}
	return LinuxPackageMetadata{Name: id, Version: version, Arch: arch}, nil
}

func elfEndOffset(r io.ReaderAt, size int64, ef *elf.File) (int64, error) {
	var end uint64
	switch ef.Class {
	case elf.ELFCLASS64:
		var hdr [64]byte
		if _, err := r.ReadAt(hdr[:], 0); err != nil {
			return 0, fmt.Errorf("updater: read ELF64 header: %w", err)
		}
		bo := ef.ByteOrder
		end = 64
		phoff := bo.Uint64(hdr[32:40])
		shoff := bo.Uint64(hdr[40:48])
		phentsize := uint64(bo.Uint16(hdr[54:56]))
		phnum := uint64(bo.Uint16(hdr[56:58]))
		shentsize := uint64(bo.Uint16(hdr[58:60]))
		shnum := uint64(bo.Uint16(hdr[60:62]))
		if phoff > 0 && phnum > 0 {
			end = max(end, phoff+phentsize*phnum)
		}
		if shoff > 0 && shnum > 0 {
			end = max(end, shoff+shentsize*shnum)
		}
	case elf.ELFCLASS32:
		var hdr [52]byte
		if _, err := r.ReadAt(hdr[:], 0); err != nil {
			return 0, fmt.Errorf("updater: read ELF32 header: %w", err)
		}
		bo := ef.ByteOrder
		end = 52
		phoff := uint64(bo.Uint32(hdr[28:32]))
		shoff := uint64(bo.Uint32(hdr[32:36]))
		phentsize := uint64(bo.Uint16(hdr[42:44]))
		phnum := uint64(bo.Uint16(hdr[44:46]))
		shentsize := uint64(bo.Uint16(hdr[46:48]))
		shnum := uint64(bo.Uint16(hdr[48:50]))
		if phoff > 0 && phnum > 0 {
			end = max(end, phoff+phentsize*phnum)
		}
		if shoff > 0 && shnum > 0 {
			end = max(end, shoff+shentsize*shnum)
		}
	default:
		return 0, errors.New("updater: unsupported ELF class in AppImage")
	}
	for _, s := range ef.Sections {
		if s.Type != elf.SHT_NOBITS {
			end = max(end, s.Offset+s.Size)
		}
	}
	for _, p := range ef.Progs {
		end = max(end, p.Off+p.Filesz)
	}
	if end >= uint64(size) {
		return 0, errors.New("updater: AppImage has no embedded SquashFS image")
	}
	return int64(end), nil
}

func parseAppStreamMetainfo(data []byte) (id, version string, err error) {
	var comp struct {
		ID       string `xml:"id"`
		Releases struct {
			Release []struct {
				Version string `xml:"version,attr"`
			} `xml:"release"`
		} `xml:"releases"`
	}
	if err := xml.Unmarshal(data, &comp); err != nil {
		return "", "", fmt.Errorf("updater: parse AppImage metainfo: %w", err)
	}
	id = strings.TrimSpace(comp.ID)
	for _, rel := range comp.Releases.Release {
		v := strings.TrimSpace(rel.Version)
		if v == "" {
			continue
		}
		if version == "" || appImageVersionNewer(v, version) {
			version = v
		}
	}
	if id == "" || version == "" {
		return "", "", errors.New("updater: AppImage metainfo is missing id or release version")
	}
	return id, version, nil
}

// --- Minimal SquashFS 4.0 (gzip) reader for AppImage metadata ---

const (
	sqfsMagic             = 0x73717368
	sqfsGzip              = 1
	sqfsMetaBlockMax      = 8192
	sqfsUncompressedMeta  = 0x8000
	sqfsUncompressedBlock = 1 << 24
	sqfsNoFragment        = 0xffffffff

	sqfsInodeDir   = 1
	sqfsInodeFile  = 2
	sqfsInodeLDir  = 8
	sqfsInodeLFile = 9
)

type sqfsSuper struct {
	blockSize      uint32
	fragments      uint32
	compression    uint16
	rootInode      uint64
	bytesUsed      uint64
	inodeTable     uint64
	directoryTable uint64
	fragmentTable  uint64
}

func readSquashFSFile(r io.ReaderAt, baseOffset, fileSize int64, targetPath string) ([]byte, error) {
	imgSize := fileSize - baseOffset
	if imgSize < 96 {
		return nil, errors.New("squashfs image is truncated")
	}
	var raw [96]byte
	if _, err := r.ReadAt(raw[:], baseOffset); err != nil {
		return nil, err
	}
	le := binary.LittleEndian
	if le.Uint32(raw[0:4]) != sqfsMagic {
		return nil, errors.New("missing SquashFS superblock at end of AppImage ELF")
	}
	major, minor := le.Uint16(raw[28:30]), le.Uint16(raw[30:32])
	if major != 4 || minor != 0 {
		return nil, fmt.Errorf("unsupported SquashFS version %d.%d", major, minor)
	}
	sb := sqfsSuper{
		blockSize:      le.Uint32(raw[12:16]),
		fragments:      le.Uint32(raw[16:20]),
		compression:    le.Uint16(raw[20:22]),
		rootInode:      le.Uint64(raw[32:40]),
		bytesUsed:      le.Uint64(raw[40:48]),
		inodeTable:     le.Uint64(raw[64:72]),
		directoryTable: le.Uint64(raw[72:80]),
		fragmentTable:  le.Uint64(raw[80:88]),
	}
	blockLog := le.Uint16(raw[22:24])
	if sb.compression != sqfsGzip {
		return nil, fmt.Errorf("unsupported SquashFS compression %d", sb.compression)
	}
	if sb.blockSize == 0 || sb.blockSize > 1<<20 || blockLog > 20 || (uint32(1)<<blockLog) != sb.blockSize {
		return nil, errors.New("invalid SquashFS block size")
	}
	if sb.bytesUsed > uint64(imgSize) || sb.inodeTable >= uint64(imgSize) || sb.directoryTable >= uint64(imgSize) {
		return nil, errors.New("SquashFS table out of bounds")
	}

	sq := &sqfsReader{r: r, base: baseOffset, size: uint64(imgSize), sb: sb}
	parts := strings.Split(strings.Trim(targetPath, "/"), "/")
	curRef := sb.rootInode
	for i, part := range parts {
		if i < len(parts)-1 {
			nextRef, err := sq.lookupDirEntry(curRef, part)
			if err != nil {
				return nil, err
			}
			curRef = nextRef
		} else {
			fileRef, err := sq.lookupDirEntry(curRef, part)
			if err != nil {
				return nil, err
			}
			return sq.readFileInode(fileRef)
		}
	}
	return nil, errors.New("empty SquashFS path")
}

type sqfsReader struct {
	r    io.ReaderAt
	base int64
	size uint64
	sb   sqfsSuper
}

func (s *sqfsReader) readMetaSpan(tableStart uint64, blockOff uint64, innerOff uint16, want int) ([]byte, error) {
	if want < 0 || want > maxPackageMetadataBytes {
		return nil, errors.New("SquashFS metadata span exceeds limit")
	}
	out := make([]byte, 0, want)
	curBlock := blockOff
	curInner := int(innerOff)
	for len(out) < want {
		block, nextBlock, err := s.readMetaBlock(tableStart, curBlock)
		if err != nil {
			return nil, err
		}
		if curInner > len(block) {
			return nil, errors.New("SquashFS metadata offset out of range")
		}
		take := min(len(block)-curInner, want-len(out))
		out = append(out, block[curInner:curInner+take]...)
		curBlock = nextBlock
		curInner = 0
	}
	return out, nil
}

func (s *sqfsReader) readMetaBlock(tableStart, blockOff uint64) ([]byte, uint64, error) {
	pos := tableStart + blockOff
	if pos < tableStart || pos+2 > s.size {
		return nil, 0, errors.New("SquashFS metadata block out of bounds")
	}
	var hdr [2]byte
	if _, err := s.r.ReadAt(hdr[:], s.base+int64(pos)); err != nil {
		return nil, 0, err
	}
	raw := binary.LittleEndian.Uint16(hdr[:])
	uncompressed := raw&sqfsUncompressedMeta != 0
	diskLen := uint64(raw & 0x7fff)
	if diskLen == 0 || diskLen > sqfsMetaBlockMax || pos+2+diskLen > s.size {
		return nil, 0, errors.New("invalid SquashFS metadata block length")
	}
	buf := make([]byte, diskLen)
	if _, err := s.r.ReadAt(buf, s.base+int64(pos+2)); err != nil {
		return nil, 0, err
	}
	nextOff := blockOff + 2 + diskLen
	if uncompressed {
		return buf, nextOff, nil
	}
	zr, err := zlib.NewReader(bytes.NewReader(buf))
	if err != nil {
		return nil, 0, err
	}
	defer zr.Close()
	data, err := io.ReadAll(io.LimitReader(zr, sqfsMetaBlockMax+1))
	if err != nil {
		return nil, 0, err
	}
	if len(data) > sqfsMetaBlockMax {
		return nil, 0, errors.New("SquashFS metadata block exceeds 8 KiB")
	}
	return data, nextOff, nil
}

func (s *sqfsReader) lookupDirEntry(dirRef uint64, wantName string) (uint64, error) {
	blockOff := dirRef >> 16
	innerOff := uint16(dirRef & 0xffff)
	hdr, err := s.readMetaSpan(s.sb.inodeTable, blockOff, innerOff, 32)
	if err != nil {
		return 0, err
	}
	le := binary.LittleEndian
	kind := le.Uint16(hdr[0:2])
	var (
		dirStart uint32
		dirSize  uint32
		dirOff   uint16
	)
	switch kind {
	case sqfsInodeDir:
		dirStart = le.Uint32(hdr[16:20])
		dirSize = uint32(le.Uint16(hdr[24:26]))
		dirOff = le.Uint16(hdr[26:28])
	case sqfsInodeLDir:
		hdr, err = s.readMetaSpan(s.sb.inodeTable, blockOff, innerOff, 40)
		if err != nil {
			return 0, err
		}
		dirSize = le.Uint32(hdr[20:24])
		dirStart = le.Uint32(hdr[24:28])
		dirOff = le.Uint16(hdr[34:36])
	default:
		return 0, fmt.Errorf("expected SquashFS directory inode, got %d", kind)
	}
	if dirSize < 3 {
		return 0, errors.New("invalid SquashFS directory size")
	}
	listing, err := s.readMetaSpan(s.sb.directoryTable, uint64(dirStart), dirOff, int(dirSize-3))
	if err != nil {
		return 0, err
	}
	pos := 0
	for pos < len(listing) {
		if len(listing)-pos < 12 {
			return 0, errors.New("truncated SquashFS directory run header")
		}
		count := int(le.Uint32(listing[pos:pos+4])) + 1
		if count > 256 {
			return 0, errors.New("invalid SquashFS directory run count")
		}
		startBlock := le.Uint32(listing[pos+4 : pos+8])
		pos += 12
		for range count {
			if len(listing)-pos < 8 {
				return 0, errors.New("truncated SquashFS directory entry")
			}
			entryOff := le.Uint16(listing[pos : pos+2])
			nameLen := int(le.Uint16(listing[pos+6:pos+8])) + 1
			pos += 8
			if len(listing)-pos < nameLen {
				return 0, errors.New("truncated SquashFS directory entry name")
			}
			name := string(listing[pos : pos+nameLen])
			pos += nameLen
			if name == wantName {
				return uint64(startBlock)<<16 | uint64(entryOff), nil
			}
		}
	}
	return 0, fmt.Errorf("SquashFS entry %q not found", wantName)
}

func (s *sqfsReader) readFileInode(fileRef uint64) ([]byte, error) {
	blockOff := fileRef >> 16
	innerOff := uint16(fileRef & 0xffff)
	baseHdr, err := s.readMetaSpan(s.sb.inodeTable, blockOff, innerOff, 32)
	if err != nil {
		return nil, err
	}
	le := binary.LittleEndian
	kind := le.Uint16(baseHdr[0:2])
	var (
		blocksStart uint64
		fragIndex   uint32
		fragOffset  uint32
		fileSize    uint64
		fixedLen    int
	)
	switch kind {
	case sqfsInodeFile:
		fixedLen = 32
		blocksStart = uint64(le.Uint32(baseHdr[16:20]))
		fragIndex = le.Uint32(baseHdr[20:24])
		fragOffset = le.Uint32(baseHdr[24:28])
		fileSize = uint64(le.Uint32(baseHdr[28:32]))
	case sqfsInodeLFile:
		fixedLen = 56
		extHdr, err := s.readMetaSpan(s.sb.inodeTable, blockOff, innerOff, fixedLen)
		if err != nil {
			return nil, err
		}
		blocksStart = le.Uint64(extHdr[16:24])
		fileSize = le.Uint64(extHdr[24:32])
		fragIndex = le.Uint32(extHdr[44:48])
		fragOffset = le.Uint32(extHdr[48:52])
	default:
		return nil, fmt.Errorf("expected SquashFS regular file inode, got %d", kind)
	}
	if fileSize > maxPackageMetadataBytes {
		return nil, errors.New("SquashFS metadata file exceeds size limit")
	}
	if fileSize == 0 {
		return nil, nil
	}

	blockSize := uint64(s.sb.blockSize)
	numBlocks := fileSize / blockSize
	hasTail := fileSize%blockSize != 0
	if fragIndex == sqfsNoFragment && hasTail {
		numBlocks++
	}
	fullInode, err := s.readMetaSpan(s.sb.inodeTable, blockOff, innerOff, fixedLen+int(numBlocks)*4)
	if err != nil {
		return nil, err
	}
	out := make([]byte, 0, fileSize)
	curPos := blocksStart
	for i := range numBlocks {
		entry := le.Uint32(fullInode[fixedLen+int(i)*4 : fixedLen+int(i+1)*4])
		want := blockSize
		if uint64(len(out))+want > fileSize {
			want = fileSize - uint64(len(out))
		}
		rawLen := uint64(entry & 0x00ffffff)
		uncomp := entry&sqfsUncompressedBlock != 0
		if rawLen == 0 {
			out = append(out, make([]byte, want)...)
			continue
		}
		block, err := s.readDataBlock(curPos, rawLen, uncomp, blockSize)
		if err != nil {
			return nil, err
		}
		curPos += rawLen
		if uint64(len(block)) < want {
			return nil, errors.New("truncated SquashFS data block")
		}
		out = append(out, block[:want]...)
	}
	if fragIndex != sqfsNoFragment && hasTail {
		tailLen := fileSize - uint64(len(out))
		frag, err := s.readFragment(fragIndex, fragOffset, tailLen)
		if err != nil {
			return nil, err
		}
		out = append(out, frag...)
	}
	return out, nil
}

func (s *sqfsReader) readDataBlock(pos, rawLen uint64, uncompressed bool, maxOut uint64) ([]byte, error) {
	if pos+rawLen > s.size || rawLen > maxOut*2 {
		return nil, errors.New("SquashFS data block out of bounds")
	}
	buf := make([]byte, rawLen)
	if _, err := s.r.ReadAt(buf, s.base+int64(pos)); err != nil {
		return nil, err
	}
	if uncompressed {
		return buf, nil
	}
	zr, err := zlib.NewReader(bytes.NewReader(buf))
	if err != nil {
		return nil, err
	}
	defer zr.Close()
	data, err := io.ReadAll(io.LimitReader(zr, int64(maxOut)+1))
	if err != nil {
		return nil, err
	}
	if uint64(len(data)) > maxOut {
		return nil, errors.New("SquashFS data block exceeds block size")
	}
	return data, nil
}

func (s *sqfsReader) readFragment(fragIndex, fragOffset uint32, wantLen uint64) ([]byte, error) {
	if fragIndex >= s.sb.fragments || s.sb.fragmentTable >= s.size {
		return nil, errors.New("SquashFS fragment index out of range")
	}
	const entriesPerBlock = sqfsMetaBlockMax / 16
	tableIdx := uint64(fragIndex / entriesPerBlock)
	innerIdx := uint16((fragIndex % entriesPerBlock) * 16)
	ptrOff := s.sb.fragmentTable + tableIdx*8
	if ptrOff+8 > s.size {
		return nil, errors.New("SquashFS fragment table pointer out of bounds")
	}
	var ptrRaw [8]byte
	if _, err := s.r.ReadAt(ptrRaw[:], s.base+int64(ptrOff)); err != nil {
		return nil, err
	}
	metaStart := binary.LittleEndian.Uint64(ptrRaw[:])
	if metaStart >= s.size {
		return nil, errors.New("SquashFS fragment metadata block out of bounds")
	}
	entry, err := s.readMetaSpan(metaStart, 0, innerIdx, 16)
	if err != nil {
		return nil, err
	}
	le := binary.LittleEndian
	start := le.Uint64(entry[0:8])
	sizeField := le.Uint32(entry[8:12])
	rawLen := uint64(sizeField & 0x00ffffff)
	uncomp := sizeField&sqfsUncompressedBlock != 0
	block, err := s.readDataBlock(start, rawLen, uncomp, uint64(s.sb.blockSize))
	if err != nil {
		return nil, err
	}
	end := uint64(fragOffset) + wantLen
	if end > uint64(len(block)) {
		return nil, errors.New("SquashFS fragment slice out of bounds")
	}
	return block[fragOffset:end], nil
}

// --- Version comparison helpers for Debian, Arch, and AppImage ---

func splitEpoch(v string) (int64, string) {
	v = strings.TrimSpace(v)
	if prefix, rest, ok := strings.Cut(v, ":"); ok && prefix != "" {
		if epoch, err := strconv.ParseInt(prefix, 10, 64); err == nil && epoch >= 0 {
			return epoch, rest
		}
	}
	return 0, v
}

func stripLeadingV(v string) string {
	v = strings.TrimSpace(v)
	if len(v) >= 2 && (v[0] == 'v' || v[0] == 'V') && v[1] >= '0' && v[1] <= '9' {
		return v[1:]
	}
	return v
}

func normalizeDebVersion(v string) string {
	v = stripLeadingV(v)
	if base, pre, ok := strings.Cut(v, "-"); ok {
		v = base + "~" + strings.ReplaceAll(pre, "-", ".")
	}
	return strings.ReplaceAll(v, "+", "~")
}

func normalizeArchVersion(v string) string {
	return strings.NewReplacer("-", "_", "+", "_").Replace(stripLeadingV(v))
}

func debVersionNewer(pkgVer, currentVer string) bool {
	pkgEpoch, pkgRest := splitEpoch(pkgVer)
	curEpoch, curRest := splitEpoch(currentVer)
	if pkgEpoch != curEpoch {
		return pkgEpoch > curEpoch
	}
	pkgUp := pkgRest
	if idx := strings.LastIndexByte(pkgRest, '-'); idx >= 0 {
		pkgUp = pkgRest[:idx]
	}
	curNorm := normalizeDebVersion(curRest)
	return compare(stripLeadingV(pkgUp), curNorm) > 0
}

func archVersionNewer(pkgVer, currentVer string) bool {
	pkgEpoch, pkgRest := splitEpoch(pkgVer)
	curEpoch, curRest := splitEpoch(currentVer)
	if pkgEpoch != curEpoch {
		return pkgEpoch > curEpoch
	}
	pkgUp := pkgRest
	if idx := strings.LastIndexByte(pkgRest, '-'); idx >= 0 {
		pkgUp = pkgRest[:idx]
	}
	curNorm := normalizeArchVersion(curRest)
	return compare(stripLeadingV(pkgUp), curNorm) > 0
}

func appImageVersionNewer(pkgVer, currentVer string) bool {
	return Newer(stripLeadingV(pkgVer), stripLeadingV(currentVer))
}
