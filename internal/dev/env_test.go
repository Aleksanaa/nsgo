//go:build nsgodev

package dev

import (
	"os"
	"testing"
)

func TestSetDevEnv(t *testing.T) {
	t.Setenv("NSGO_DEV_ENV_KEPT", "process")
	os.Unsetenv("NSGO_DEV_ENV_SET")
	t.Cleanup(func() { os.Unsetenv("NSGO_DEV_ENV_SET") })
	setDevEnv("NSGO_DEV_ENV_KEPT=built&NSGO_DEV_ENV_SET=http%3A%2F%2F192.168.1.42%3A8080")
	if got := os.Getenv("NSGO_DEV_ENV_SET"); got != "http://192.168.1.42:8080" {
		t.Errorf("NSGO_DEV_ENV_SET = %q", got)
	}
	if got := os.Getenv("NSGO_DEV_ENV_KEPT"); got != "process" {
		t.Errorf("NSGO_DEV_ENV_KEPT = %q, want the process's own", got)
	}
}
