package nsgo_test

import (
	"testing"

	"github.com/nsgo-dev/nsgo"
)

func TestRunKeyboardNilFactory(t *testing.T) {
	if err := nsgo.RunKeyboard(nil); err == nil {
		t.Fatal("RunKeyboard(nil) succeeded, want error")
	}
}
