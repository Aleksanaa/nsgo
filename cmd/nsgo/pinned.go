package main

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
)

type pinned struct{ name, url, sha256 string }

const downloadsDirEnv = "NSGO_DOWNLOADS_DIR"

// Targets share pins and build concurrently. Let canceled builds stop waiting
// for the cache even when another target is still downloading.
var fetching = make(chan struct{}, 1)

func (r pinned) fetch(ctx context.Context) (string, error) {
	select {
	case fetching <- struct{}{}:
		defer func() { <-fetching }()
	case <-ctx.Done():
		return "", ctx.Err()
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	dir := os.Getenv(downloadsDirEnv)
	if dir == "" {
		cache, err := os.UserCacheDir()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(cache, "nsgo", "downloads")
	}
	path := filepath.Join(dir, r.name)
	if f, err := os.Open(path); err == nil {
		err = r.copyVerified(ctx, nil, f)
		f.Close()
		if err == nil {
			return path, nil
		}
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	stage(ctx, "downloading %s", r.name)
	for attempt := 0; ; attempt++ {
		retry, err := r.download(ctx, path)
		if canceled := ctx.Err(); canceled != nil {
			return "", canceled
		}
		if err == nil {
			return path, nil
		}
		if !retry || attempt == 2 {
			return "", err
		}
		timer := time.NewTimer(100 * time.Millisecond << attempt)
		select {
		case <-ctx.Done():
			timer.Stop()
			return "", ctx.Err()
		case <-timer.C:
		}
	}
}

func (r pinned) download(ctx context.Context, path string) (retry bool, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, r.url, nil)
	if err != nil {
		return false, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return transientPinTransport(err), err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		switch resp.StatusCode {
		case http.StatusRequestTimeout, http.StatusTooManyRequests, http.StatusInternalServerError,
			http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout,
			618: // GitHub's release CDN can return this transiently.
			retry = true
		}
		return retry, fmt.Errorf("%s answered %s", r.url, resp.Status)
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return false, err
	}
	tmp, err := os.CreateTemp(dir, r.name+".*")
	if err != nil {
		return false, err
	}
	defer os.Remove(tmp.Name())
	err = r.copyVerified(ctx, tmp, resp.Body)
	closeErr := tmp.Close()
	if err != nil {
		// Filesystem failures from writing the temporary file are not transport errors.
		var fileErr *os.PathError
		return !errors.As(err, &fileErr) && transientPinTransport(err), err
	}
	if closeErr != nil {
		return false, closeErr
	}
	if err := ctx.Err(); err != nil {
		return false, err
	}
	return false, os.Rename(tmp.Name(), path)
}

func (r pinned) copyVerified(ctx context.Context, dst io.Writer, src io.Reader) error {
	h := sha256.New()
	var out io.Writer = h
	if dst != nil {
		out = io.MultiWriter(dst, h)
	}
	if _, err := io.Copy(out, pinReader{ctx, src}); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if fmt.Sprintf("%x", h.Sum(nil)) != r.sha256 {
		return fmt.Errorf("%s does not have the SHA-256 nsgo pins", r.url)
	}
	return nil
}

type pinReader struct {
	ctx context.Context
	src io.Reader
}

func (r pinReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.src.Read(p)
}

func transientPinTransport(err error) bool {
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) ||
		errors.Is(err, syscall.ECONNRESET) || errors.Is(err, syscall.ECONNREFUSED) ||
		errors.Is(err, syscall.ECONNABORTED) || errors.Is(err, syscall.EPIPE) {
		return true
	}
	if runtime.GOOS == "windows" &&
		(errors.Is(err, syscall.Errno(10053)) || // WSAECONNABORTED
			errors.Is(err, syscall.Errno(10054)) || // WSAECONNRESET
			errors.Is(err, syscall.Errno(10061))) { // WSAECONNREFUSED
		return true
	}
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) && dnsErr.IsTemporary {
		return true
	}
	var netErr net.Error
	return errors.As(err, &netErr) && netErr.Timeout()
}
