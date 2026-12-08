//go:build android || nsgoandroidhost

package android

import (
	"errors"
	"io"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestSecretRequestReturnsWriteFailure(t *testing.T) {
	s := &surface{out: folderTestPipe{write: func([]byte) (int, error) {
		return 0, io.ErrShortWrite
	}}}
	_, _, err := keystore{s}.ReadSecret(secretTestItem)
	if !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf("secret request = %v, want short write", err)
	}
	if len(s.secrets.waiting) != 0 {
		t.Fatal("failed write left a queued request")
	}
}

func TestSecretRequestWakesOnDisconnect(t *testing.T) {
	sent := make(chan struct{})
	s := &surface{out: folderTestPipe{write: func(p []byte) (int, error) {
		close(sent)
		return len(p), nil
	}}}
	done := make(chan error, 1)
	go func() {
		_, _, err := keystore{s}.ReadSecret(secretTestItem)
		done <- err
	}()
	select {
	case <-sent:
	case <-time.After(time.Second):
		t.Fatal("secret request did not write")
	}
	s.secrets.close()
	select {
	case err := <-done:
		if !errors.Is(err, io.ErrClosedPipe) {
			t.Fatalf("pending secret request = %v, want closed pipe", err)
		}
	case <-time.After(time.Second):
		t.Fatal("pending secret request stayed blocked after disconnect")
	}
	if _, _, err := (keystore{s}).ReadSecret(secretTestItem); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("new secret request = %v, want closed pipe", err)
	}
	s.secrets.close()
}

var secretTestItem = driver.SecretItem{Service: "service", Account: "account"}
