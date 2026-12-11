package updatedownload

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/netip"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/imageload"
)

// allowLoopbackHTTP is an explicit test hook allowing http:// URLs only for
// loopback hosts (localhost, 127.0.0.0/8, ::1) when testing against local HTTP
// servers. Production code never sets it.
var allowLoopbackHTTP bool

const maxRedirects = 10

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

// Download streams an appcast package over HTTPS (rejecting HTTPS-to-HTTP
// redirects) to a temporary file in dir, verifies its size, SHA-256, Ed25519
// signature, and any platform package metadata directly from the streamed file,
// and atomically moves it to an unpredictable filename in dir. Partial or
// unverified files are removed on any error or cancellation.
func Download(ctx context.Context, update driver.Update, dir string, progress func(driver.UpdateDownloadProgress)) (string, error) {
	if update.Version == "" || update.Download == "" {
		return "", errors.New("updater: update has no downloadable package")
	}
	startURL, err := parseDownloadURL(update.Download, false)
	if err != nil {
		return "", err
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

	part, err := os.CreateTemp(dir, ".nsgo-update-*.part")
	if err != nil {
		return "", fmt.Errorf("updater: create staging file: %w", err)
	}
	partName := part.Name()
	defer os.Remove(partName)
	if err := part.Close(); err != nil {
		return "", err
	}

	report := func(loaded, total int64) {
		if total <= 0 && update.Size > 0 {
			total = update.Size
		}
		if progress != nil {
			progress(driver.UpdateDownloadProgress{Loaded: loaded, Total: total})
		}
	}
	if err := fetchToFile(ctx, startURL, partName, report); err != nil {
		return "", err
	}
	verified, err := verifyFile(partName, update, key, sig)
	if err != nil {
		return "", err
	}
	dst, err := unpredictableStagedPath(dir, startURL.Path)
	if err != nil {
		return "", err
	}
	if err := os.Rename(partName, dst); err != nil {
		return "", fmt.Errorf("updater: commit download: %w", err)
	}
	recordVerified(dst, verified)
	committed = true
	return dst, nil
}

func fetchToFile(ctx context.Context, startURL *url.URL, partName string, report imageload.Progress) error {
	headers := imageload.Header{"Cache-Control": {"no-cache"}}
	cur := startURL
	requireHTTPS := cur.Scheme == "https"
	for redirects := 0; ; redirects++ {
		var (
			resp        *imageload.Response
			err         error
			wroteToFile bool
		)
		switch {
		case imageload.HTTPToFileNoRedirect != nil:
			resp, err = imageload.HTTPToFileNoRedirect(ctx, cur.String(), headers, partName, report)
			wroteToFile = true
		case imageload.HTTPToFile != nil:
			resp, err = imageload.HTTPToFile(ctx, cur.String(), headers, partName, report)
			wroteToFile = true
		case imageload.HTTPNoRedirect != nil:
			resp, err = imageload.HTTPNoRedirect(ctx, cur.String(), headers, report)
		default:
			resp, err = imageload.HTTP(ctx, cur.String(), headers, report)
		}
		if err != nil {
			return fmt.Errorf("updater: download: %w", err)
		}
		if isRedirectStatus(resp.Status) {
			if redirects >= maxRedirects {
				return errors.New("updater: download: too many redirects")
			}
			next, err := resolveRedirectURL(cur, resp.Header.Get("Location"), requireHTTPS)
			if err != nil {
				return err
			}
			if next.Scheme == "https" {
				requireHTTPS = true
			}
			cur = next
			continue
		}
		if resp.Status != 200 {
			return fmt.Errorf("updater: download answered %d", resp.Status)
		}
		if !wroteToFile {
			if err := os.WriteFile(partName, resp.Body, 0o600); err != nil {
				return fmt.Errorf("updater: stage download: %w", err)
			}
		}
		return nil
	}
}

func isRedirectStatus(status int) bool {
	switch status {
	case 301, 302, 303, 307, 308:
		return true
	default:
		return false
	}
}

func parseDownloadURL(raw string, requireHTTPS bool) (*url.URL, error) {
	raw = strings.TrimSpace(raw)
	if strings.ContainsAny(raw, "\r\n\x00") {
		return nil, errors.New("updater: update download URL contains control characters")
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.Hostname() == "" {
		return nil, errors.New("updater: update download is not a valid HTTPS URL")
	}
	switch u.Scheme {
	case "https":
		return u, nil
	case "http":
		if !requireHTTPS && allowLoopbackHTTP && isLoopbackHost(u.Hostname()) {
			return u, nil
		}
		return nil, errors.New("updater: update download must use HTTPS")
	default:
		return nil, errors.New("updater: update download must use HTTPS")
	}
}

func resolveRedirectURL(base *url.URL, location string, requireHTTPS bool) (*url.URL, error) {
	location = strings.TrimSpace(location)
	if location == "" {
		return nil, errors.New("updater: download redirect missing Location header")
	}
	if strings.ContainsAny(location, "\r\n\x00") {
		return nil, errors.New("updater: download redirect Location contains control characters")
	}
	ref, err := url.Parse(location)
	if err != nil {
		return nil, fmt.Errorf("updater: invalid download redirect Location: %w", err)
	}
	resolved := base.ResolveReference(ref)
	return parseDownloadURL(resolved.String(), requireHTTPS)
}

func isLoopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	addr, err := netip.ParseAddr(host)
	return err == nil && addr.IsLoopback()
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
