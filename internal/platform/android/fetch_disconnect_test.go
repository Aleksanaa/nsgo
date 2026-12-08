//go:build android || nsgoandroidhost

package android

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"
)

func TestFetchReturnsWriteFailure(t *testing.T) {
	s := &surface{out: folderTestPipe{write: func([]byte) (int, error) {
		return 0, io.ErrShortWrite
	}}}
	_, err := s.httpGet(context.Background(), "https://example.com/a.png", nil, nil)
	if !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf("fetch = %v, want short write", err)
	}
	if len(s.downloads.waiting) != 0 {
		t.Fatal("failed write left a queued download")
	}
}

func TestFetchWakesOnDisconnect(t *testing.T) {
	sent := make(chan struct{})
	s := &surface{out: folderTestPipe{write: func(p []byte) (int, error) {
		close(sent)
		return len(p), nil
	}}}
	done := make(chan error, 1)
	go func() {
		_, err := s.httpGet(context.Background(), "https://example.com/a.png", nil, nil)
		done <- err
	}()
	select {
	case <-sent:
	case <-time.After(time.Second):
		t.Fatal("fetch did not write")
	}
	s.downloads.close()
	select {
	case err := <-done:
		if !errors.Is(err, io.ErrClosedPipe) {
			t.Fatalf("pending fetch = %v, want closed pipe", err)
		}
	case <-time.After(time.Second):
		t.Fatal("pending fetch stayed blocked after disconnect")
	}
	if _, err := s.httpGet(context.Background(), "https://example.com/a.png", nil, nil); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("new fetch = %v, want closed pipe", err)
	}
	s.downloads.close()
}
