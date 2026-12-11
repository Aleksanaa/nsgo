package updatedownload

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/imageload"
)

// VerifyPackage, when set by the platform backend (Linux), inspects embedded
// package metadata from the signature-verified open file descriptor before the
// staged download is committed.
var VerifyPackage func(f *os.File, update driver.Update) error

// Verified holds the cryptographic digest and byte length of a package
// verified by Download in this process.
type Verified struct {
	SHA256 string
	Size   int64
}

var (
	verifiedMu    sync.Mutex
	verifiedFiles = map[string]Verified{}
)

// LookupVerified returns the verified digest and size recorded when Download
// committed path in this process.
func LookupVerified(path string) (Verified, bool) {
	verifiedMu.Lock()
	defer verifiedMu.Unlock()
	v, ok := verifiedFiles[filepath.Clean(path)]
	return v, ok
}

// ForgetVerified removes path from the in-process verified-package registry.
func ForgetVerified(path string) {
	verifiedMu.Lock()
	defer verifiedMu.Unlock()
	delete(verifiedFiles, filepath.Clean(path))
}

func recordVerified(path string, v Verified) {
	verifiedMu.Lock()
	defer verifiedMu.Unlock()
	verifiedFiles[filepath.Clean(path)] = v
}

type partMeta struct {
	ETag         string `json:"etag,omitempty"`
	LastModified string `json:"last_modified,omitempty"`
}

func metaFromHeader(h imageload.Header) partMeta {
	if h == nil {
		return partMeta{}
	}
	return partMeta{
		ETag:         strings.TrimSpace(h.Get("ETag")),
		LastModified: strings.TrimSpace(h.Get("Last-Modified")),
	}
}

func isStrongETag(tag string) bool {
	return tag != "" && !strings.HasPrefix(tag, "W/") && !strings.HasPrefix(tag, "w/")
}

// ifRange returns the RFC 9110 §13.1.5 validator to send in If-Range: a strong
// ETag when available, else Last-Modified, else "".
func (m partMeta) ifRange() string {
	if isStrongETag(m.ETag) {
		return m.ETag
	}
	return m.LastModified
}

// compatibleWith reports whether a 206 response's validators agree with the
// validators recorded for the partial file.
func (m partMeta) compatibleWith(h imageload.Header) bool {
	if h == nil {
		return true
	}
	if isStrongETag(m.ETag) {
		if got := strings.TrimSpace(h.Get("ETag")); got != "" && got != m.ETag {
			return false
		}
	}
	if m.LastModified != "" {
		if got := strings.TrimSpace(h.Get("Last-Modified")); got != "" && got != m.LastModified {
			return false
		}
	}
	return true
}

// Download streams an appcast package over HTTPS (rejecting HTTPS-to-HTTP
// redirects) to a partial file in dir, resuming with HTTP Range and If-Range
// when a partial file from an interrupted attempt for the same update already
// exists. It verifies size, SHA-256, Ed25519 signature, and any platform
// package metadata directly from the staged file before atomically renaming it
// to an unpredictable filename in dir. Unverified, rejected, or empty files are
// removed; non-empty partial files from interrupted transfers are retained in
// caller-supplied directories so retries resume instead of starting from zero.
func Download(ctx context.Context, update driver.Update, dir string, progress func(driver.UpdateDownloadProgress)) (string, error) {
	if update.Version == "" || update.Download == "" {
		return "", errors.New("updater: update has no downloadable package")
	}
	startURL, err := imageload.ParseHTTPSURL(update.Download, false)
	if err != nil {
		return "", fmt.Errorf("updater: %w", err)
	}
	if imageload.HTTPToFileNoRedirect == nil && imageload.HTTPToFile == nil && imageload.HTTPNoRedirect == nil && imageload.HTTP == nil {
		return "", errors.New("updater: no platform HTTP client")
	}
	key, sig, err := decodeSignature(update)
	if err != nil {
		return "", err
	}
	dir, createdTempDir, err := prepareStagingDir(dir)
	if err != nil {
		return "", err
	}
	committed := false
	defer func() {
		if !committed && createdTempDir {
			_ = os.RemoveAll(dir)
		}
	}()

	partBase, partName, metaName := partPaths(dir, update)
	pruneOtherParts(dir, partBase)

	report := func(loaded, total int64) {
		if total <= 0 && update.Size > 0 {
			total = update.Size
		}
		if progress != nil {
			progress(driver.UpdateDownloadProgress{Loaded: loaded, Total: total})
		}
	}

	existing := readPartSize(partName)
	if update.Size > 0 && existing > update.Size {
		removePart(partName, metaName)
		existing = 0
	}
	if update.Size > 0 && existing == update.Size {
		if verified, err := verifyFile(partName, update, key, sig); err == nil {
			report(existing, existing)
			dst, err := commitVerified(dir, startURL.Path, partName, metaName, verified)
			if err != nil {
				return "", err
			}
			committed = true
			return dst, nil
		}
		removePart(partName, metaName)
		existing = 0
	}

	resumed, err := fetchToFile(ctx, startURL, dir, partName, metaName, existing, update.Size, report)
	if err != nil {
		if createdTempDir || readPartSize(partName) == 0 {
			removePart(partName, metaName)
		}
		return "", err
	}
	verified, err := verifyFile(partName, update, key, sig)
	if err != nil {
		removePart(partName, metaName)
		if !resumed {
			return "", err
		}
		// Resumed bytes failed cryptographic verification (for example the
		// server replaced the file without changing validators or the .part
		// file was corrupted on disk): retry once cleanly from byte 0.
		if _, ferr := fetchFullToFile(ctx, startURL, partName, metaName, report); ferr != nil {
			if createdTempDir || readPartSize(partName) == 0 {
				removePart(partName, metaName)
			}
			return "", ferr
		}
		verified, err = verifyFile(partName, update, key, sig)
		if err != nil {
			removePart(partName, metaName)
			return "", err
		}
	}
	dst, err := commitVerified(dir, startURL.Path, partName, metaName, verified)
	if err != nil {
		removePart(partName, metaName)
		return "", err
	}
	committed = true
	return dst, nil
}

func commitVerified(dir, urlPath, partName, metaName string, verified Verified) (string, error) {
	dst, err := unpredictableStagedPath(dir, urlPath)
	if err != nil {
		return "", err
	}
	if err := os.Rename(partName, dst); err != nil {
		return "", fmt.Errorf("updater: commit download: %w", err)
	}
	_ = os.Remove(metaName)
	recordVerified(dst, verified)
	return dst, nil
}

func partPaths(dir string, update driver.Update) (base, partPath, metaPath string) {
	h := sha256.New()
	_, _ = io.WriteString(h, update.Download)
	_, _ = h.Write([]byte{0})
	_, _ = io.WriteString(h, update.Version)
	_, _ = h.Write([]byte{0})
	_, _ = io.WriteString(h, strings.ToLower(strings.TrimSpace(update.SHA256)))
	_, _ = h.Write([]byte{0})
	_, _ = io.WriteString(h, update.Signature)
	base = ".nsgo-update-" + hex.EncodeToString(h.Sum(nil)[:16])
	return base, filepath.Join(dir, base+".part"), filepath.Join(dir, base+".meta")
}

func pruneOtherParts(dir, keepBase string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	keepPart := keepBase + ".part"
	keepMeta := keepBase + ".meta"
	for _, e := range entries {
		name := e.Name()
		if !strings.HasPrefix(name, ".nsgo-update-") {
			continue
		}
		if name == keepPart || name == keepMeta {
			continue
		}
		if strings.HasSuffix(name, ".part") || strings.HasSuffix(name, ".meta") || strings.HasSuffix(name, ".tmp") {
			_ = os.Remove(filepath.Join(dir, name))
		}
	}
}

func readPartSize(partName string) int64 {
	info, err := os.Lstat(partName)
	if err != nil {
		return 0
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		_ = os.Remove(partName)
		return 0
	}
	return info.Size()
}

func removePart(partName, metaName string) {
	_ = os.Remove(partName)
	_ = os.Remove(metaName)
}

func readPartMeta(metaName string) partMeta {
	info, err := os.Lstat(metaName)
	if err != nil || info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return partMeta{}
	}
	data, err := os.ReadFile(metaName)
	if err != nil {
		return partMeta{}
	}
	var m partMeta
	if err := json.Unmarshal(data, &m); err != nil {
		return partMeta{}
	}
	return m
}

func writePartMeta(metaName string, m partMeta) {
	if m.ETag == "" && m.LastModified == "" {
		return
	}
	data, err := json.Marshal(m)
	if err != nil {
		return
	}
	_ = os.WriteFile(metaName, data, 0o600)
}

func doFetch(ctx context.Context, startURL *url.URL, headers imageload.Header, dst string, report imageload.Progress) (resp *imageload.Response, wroteToFile bool, err error) {
	var lastResp *imageload.Response
	resp, _, err = imageload.FollowHTTPSRedirects(ctx, startURL, func(ctx context.Context, cur *url.URL) (*imageload.Response, error) {
		wroteToFile = false
		lastResp = nil
		var r *imageload.Response
		var e error
		switch {
		case imageload.HTTPToFileNoRedirect != nil:
			wroteToFile = true
			r, e = imageload.HTTPToFileNoRedirect(ctx, cur.String(), headers, dst, report)
		case imageload.HTTPToFile != nil:
			wroteToFile = true
			r, e = imageload.HTTPToFile(ctx, cur.String(), headers, dst, report)
		case imageload.HTTPNoRedirect != nil:
			r, e = imageload.HTTPNoRedirect(ctx, cur.String(), headers, report)
		default:
			r, e = imageload.HTTP(ctx, cur.String(), headers, report)
		}
		if r != nil {
			lastResp = r
		}
		return r, e
	})
	if err != nil {
		return lastResp, wroteToFile, err
	}
	return resp, wroteToFile, nil
}

func fetchToFile(ctx context.Context, startURL *url.URL, dir, partName, metaName string, existing, expectedTotal int64, report imageload.Progress) (bool, error) {
	if existing <= 0 {
		return fetchFullToFile(ctx, startURL, partName, metaName, report)
	}

	meta := readPartMeta(metaName)
	headers := imageload.Header{"Cache-Control": {"no-cache"}}
	headers.Set("Range", fmt.Sprintf("bytes=%d-", existing))
	if validator := meta.ifRange(); validator != "" {
		headers.Set("If-Range", validator)
	}

	chunk, err := os.CreateTemp(dir, ".nsgo-update-chunk-*.tmp")
	if err != nil {
		return false, fmt.Errorf("updater: create resume file: %w", err)
	}
	chunkName := chunk.Name()
	if err := chunk.Close(); err != nil {
		_ = os.Remove(chunkName)
		return false, err
	}
	defer os.Remove(chunkName)

	resumeReport := func(loaded, total int64) {
		if report == nil {
			return
		}
		if expectedTotal > 0 {
			if total > 0 && total == expectedTotal {
				report(loaded, expectedTotal)
				return
			}
			report(min(existing+loaded, expectedTotal), expectedTotal)
			return
		}
		if total > 0 {
			report(existing+loaded, existing+total)
			return
		}
		report(existing+loaded, 0)
	}

	resp, wroteToFile, err := doFetch(ctx, startURL, headers, chunkName, resumeReport)
	if err != nil {
		if wroteToFile && resp != nil {
			switch resp.Status {
			case 206:
				start, end, total, ok := parseContentRange(resp.Header.Get("Content-Range"))
				if ok && start == existing && (expectedTotal <= 0 || total <= 0 || total == expectedTotal) && meta.compatibleWith(resp.Header) {
					if n := readPartSize(chunkName); n > 0 && n <= end-start+1 {
						if appendErr := appendFile(partName, chunkName); appendErr == nil {
							writePartMeta(metaName, metaFromHeader(resp.Header))
						}
					}
				}
			case 200:
				if readPartSize(chunkName) > 0 {
					if renameErr := os.Rename(chunkName, partName); renameErr == nil {
						writePartMeta(metaName, metaFromHeader(resp.Header))
					}
				}
			}
		}
		return false, fmt.Errorf("updater: download: %w", err)
	}

	switch resp.Status {
	case 206:
		start, end, total, ok := parseContentRange(resp.Header.Get("Content-Range"))
		if !ok || start != existing || (expectedTotal > 0 && total > 0 && total != expectedTotal) || !meta.compatibleWith(resp.Header) {
			removePart(partName, metaName)
			return fetchFullToFile(ctx, startURL, partName, metaName, report)
		}
		wantChunk := end - start + 1
		if wroteToFile {
			if readPartSize(chunkName) != wantChunk {
				removePart(partName, metaName)
				return fetchFullToFile(ctx, startURL, partName, metaName, report)
			}
			if err := appendFile(partName, chunkName); err != nil {
				return false, fmt.Errorf("updater: append download: %w", err)
			}
		} else {
			if int64(len(resp.Body)) != wantChunk {
				removePart(partName, metaName)
				return fetchFullToFile(ctx, startURL, partName, metaName, report)
			}
			if err := appendBytes(partName, resp.Body); err != nil {
				return false, fmt.Errorf("updater: append download: %w", err)
			}
		}
		writePartMeta(metaName, metaFromHeader(resp.Header))
		if report != nil {
			finalTotal := total
			if finalTotal <= 0 {
				finalTotal = existing + wantChunk
			}
			report(existing+wantChunk, finalTotal)
		}
		return true, nil

	case 200:
		if wroteToFile {
			if err := os.Rename(chunkName, partName); err != nil {
				return false, fmt.Errorf("updater: stage download: %w", err)
			}
		} else {
			if err := os.WriteFile(partName, resp.Body, 0o600); err != nil {
				return false, fmt.Errorf("updater: stage download: %w", err)
			}
		}
		writePartMeta(metaName, metaFromHeader(resp.Header))
		return false, nil

	case 416:
		removePart(partName, metaName)
		return fetchFullToFile(ctx, startURL, partName, metaName, report)

	default:
		if resp.Status == 404 || resp.Status == 410 {
			removePart(partName, metaName)
		}
		return false, fmt.Errorf("updater: download answered %d", resp.Status)
	}
}

func fetchFullToFile(ctx context.Context, startURL *url.URL, partName, metaName string, report imageload.Progress) (bool, error) {
	headers := imageload.Header{"Cache-Control": {"no-cache"}}
	resp, wroteToFile, err := doFetch(ctx, startURL, headers, partName, report)
	if err != nil {
		if readPartSize(partName) > 0 {
			if resp != nil {
				writePartMeta(metaName, metaFromHeader(resp.Header))
			}
		} else {
			removePart(partName, metaName)
		}
		return false, fmt.Errorf("updater: download: %w", err)
	}
	if resp.Status != 200 {
		removePart(partName, metaName)
		return false, fmt.Errorf("updater: download answered %d", resp.Status)
	}
	if !wroteToFile {
		if err := os.WriteFile(partName, resp.Body, 0o600); err != nil {
			removePart(partName, metaName)
			return false, fmt.Errorf("updater: stage download: %w", err)
		}
	}
	writePartMeta(metaName, metaFromHeader(resp.Header))
	return false, nil
}

// parseContentRange parses RFC 9110 §14.4 byte Content-Range headers such as
// "bytes 100-199/200" or "bytes 100-199/*".
func parseContentRange(header string) (start, end, total int64, ok bool) {
	rest, found := strings.CutPrefix(strings.TrimSpace(header), "bytes ")
	if !found {
		return 0, 0, 0, false
	}
	rangePart, totalPart, found := strings.Cut(strings.TrimSpace(rest), "/")
	if !found {
		return 0, 0, 0, false
	}
	startStr, endStr, found := strings.Cut(rangePart, "-")
	if !found {
		return 0, 0, 0, false
	}
	start, err := strconv.ParseInt(startStr, 10, 64)
	if err != nil || start < 0 {
		return 0, 0, 0, false
	}
	end, err = strconv.ParseInt(endStr, 10, 64)
	if err != nil || end < start {
		return 0, 0, 0, false
	}
	if totalPart == "*" {
		return start, end, -1, true
	}
	total, err = strconv.ParseInt(totalPart, 10, 64)
	if err != nil || total <= end {
		return 0, 0, 0, false
	}
	return start, end, total, true
}

func appendFile(dstPath, srcPath string) error {
	info, err := os.Lstat(dstPath)
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return errors.New("updater: partial download is not a regular file")
	}
	src, err := os.Open(srcPath)
	if err != nil {
		return err
	}
	defer src.Close()
	dst, err := os.OpenFile(dstPath, os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(dst, src)
	closeErr := dst.Close()
	if copyErr != nil {
		return copyErr
	}
	return closeErr
}

func appendBytes(dstPath string, data []byte) error {
	info, err := os.Lstat(dstPath)
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return errors.New("updater: partial download is not a regular file")
	}
	dst, err := os.OpenFile(dstPath, os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	_, writeErr := dst.Write(data)
	closeErr := dst.Close()
	if writeErr != nil {
		return writeErr
	}
	return closeErr
}

func packageSuffix(urlPath string) string {
	base := path.Base(urlPath)
	for _, suffix := range []string{".pkg.tar.zst", ".pkg.tar.gz", ".deb", ".AppImage", ".apk"} {
		if strings.HasSuffix(base, suffix) {
			return suffix
		}
	}
	return ""
}

func unpredictableStagedPath(dir, urlPath string) (string, error) {
	var rnd [16]byte
	if _, err := rand.Read(rnd[:]); err != nil {
		return "", fmt.Errorf("updater: generate staging filename: %w", err)
	}
	name := "nsgo-update-" + hex.EncodeToString(rnd[:]) + packageSuffix(urlPath)
	return filepath.Join(dir, name), nil
}

func decodeSignature(update driver.Update) (ed25519.PublicKey, []byte, error) {
	if update.Signature == "" || update.Key == "" {
		return nil, nil, errors.New("updater: update package is not signed with the app's key")
	}
	key, err := base64.StdEncoding.DecodeString(update.Key)
	if err != nil || len(key) != ed25519.PublicKeySize {
		return nil, nil, errors.New("updater: update key is not an Ed25519 public key")
	}
	sig, err := base64.StdEncoding.DecodeString(update.Signature)
	if err != nil || len(sig) != ed25519.SignatureSize {
		return nil, nil, errors.New("updater: update signature is invalid")
	}
	return ed25519.PublicKey(key), sig, nil
}

func verifyFile(path string, update driver.Update, key ed25519.PublicKey, sig []byte) (Verified, error) {
	f, err := os.Open(path)
	if err != nil {
		return Verified{}, fmt.Errorf("updater: open staged download: %w", err)
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return Verified{}, fmt.Errorf("updater: stat staged download: %w", err)
	}
	if !info.Mode().IsRegular() {
		return Verified{}, errors.New("updater: staged download is not a regular file")
	}
	size := info.Size()
	if update.Size > 0 && size != update.Size {
		return Verified{}, fmt.Errorf("updater: download size %d, want %d", size, update.Size)
	}
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return Verified{}, fmt.Errorf("updater: hash download: %w", err)
	}
	gotSHA256 := fmt.Sprintf("%x", h.Sum(nil))
	if want := strings.ToLower(strings.TrimSpace(update.SHA256)); want != "" {
		if subtle.ConstantTimeCompare([]byte(gotSHA256), []byte(want)) != 1 {
			return Verified{}, fmt.Errorf("updater: SHA-256 mismatch: got %s, want %s", gotSHA256, update.SHA256)
		}
	}
	ok, err := verifyEd25519File(f, size, key, sig)
	if err != nil {
		return Verified{}, fmt.Errorf("updater: verify download: %w", err)
	}
	if !ok {
		return Verified{}, errors.New("updater: update signature is invalid")
	}
	if VerifyPackage != nil {
		if _, err := f.Seek(0, io.SeekStart); err != nil {
			return Verified{}, fmt.Errorf("updater: rewind verified download: %w", err)
		}
		if err := VerifyPackage(f, update); err != nil {
			return Verified{}, err
		}
	}
	return Verified{SHA256: gotSHA256, Size: size}, nil
}
