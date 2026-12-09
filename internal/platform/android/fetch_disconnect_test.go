//go:build android || nsgoandroidhost

package android

import (
	"context"
	"errors"
	"io"
	"sync"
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

func TestFetchWakesOnPipeDisconnect(t *testing.T) {
	inReader, inWriter := io.Pipe()
	sent := make(chan struct{})
	s := &surface{
		in: inReader,
		out: folderTestPipe{write: func(p []byte) (int, error) {
			close(sent)
			return len(p), nil
		}},
		textRPC: newTextRPC(func([]byte, time.Time) error { return nil }),
	}
	served := make(chan struct{})
	go func() {
		s.serve(nil, Options{}, nil)
		close(served)
	}()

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

	if err := inWriter.Close(); err != nil {
		t.Fatalf("close pipe: %v", err)
	}

	select {
	case <-served:
	case <-time.After(time.Second):
		t.Fatal("serve did not exit after pipe disconnect")
	}
	select {
	case err := <-done:
		if !errors.Is(err, io.ErrClosedPipe) {
			t.Fatalf("pending fetch = %v, want closed pipe", err)
		}
	case <-time.After(time.Second):
		t.Fatal("pending fetch stayed blocked after pipe disconnect")
	}
	if _, err := s.httpGet(context.Background(), "https://example.com/a.png", nil, nil); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("new fetch = %v, want closed pipe", err)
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

func TestFetchUnexpectedPartAndConcurrentClose(t *testing.T) {
	t.Run("unexpected part removes waiting entry", func(t *testing.T) {
		s := &surface{}
		d := &download{done: make(chan *reader, 1)}
		s.downloads.waiting = map[uint32]*download{1: d}

		var w writer
		w.u32(1)
		w.byte(99)
		w.str("unexpected")
		s.fetched(&reader{buf: w.buf})

		if len(s.downloads.waiting) != 0 {
			t.Fatalf("unexpected part left %d queued downloads", len(s.downloads.waiting))
		}
		// A duplicate non-progress frame and a subsequent close must neither block nor panic.
		s.fetched(&reader{buf: w.buf})
		s.downloads.close()

		select {
		case r := <-d.done:
			if r == nil || r.str() != "unexpected" {
				t.Fatalf("unexpected reply: %v", r)
			}
		default:
			t.Fatal("download did not receive reply")
		}
	})

	t.Run("concurrent fetched and close", func(t *testing.T) {
		for _, part := range []byte{fetchedProgress, fetchedDone, 99} {
			for range 64 {
				s := &surface{}
				d := &download{
					progress: func(int64, int64) {},
					done:     make(chan *reader, 1),
				}
				s.downloads.waiting = map[uint32]*download{1: d}

				var w writer
				w.u32(1)
				w.byte(part)
				if part == fetchedProgress {
					w.u64(10)
					w.u64(100)
				} else {
					w.str("boom")
				}

				start := make(chan struct{})
				var wg sync.WaitGroup
				wg.Add(2)
				go func() {
					defer wg.Done()
					<-start
					s.fetched(&reader{buf: append([]byte(nil), w.buf...)})
				}()
				go func() {
					defer wg.Done()
					<-start
					s.downloads.close()
				}()
				close(start)
				wg.Wait()

				select {
				case <-d.done:
				default:
					t.Fatalf("part=%d: download was neither answered nor woken by close", part)
				}
			}
		}
	})
}
