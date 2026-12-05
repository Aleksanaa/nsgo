package core

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

type stubWordBreakerEngine struct {
	ApproxTextEngine
}

func (stubWordBreakerEngine) WordRange(text string, offset int) (int, int) {
	if text == "调试NSGo输入框" && offset < 2 {
		return 0, 2
	}
	return driver.WordRange(text, offset)
}

func (stubWordBreakerEngine) NextWord(text string, offset int, dir int) int {
	if text == "调试NSGo输入框" && dir > 0 && offset == 0 {
		return 2
	}
	return driver.NextWord(text, offset, dir)
}

func TestScopeWordBoundariesDelegateToPlatformBreaker(t *testing.T) {
	var scope *Scope
	root := NewRoot(RootOptions{})
	defer root.Dispose()
	tree := NewTree(root, stubWordBreakerEngine{})
	tree.Mount(func(cx *Scope) Node {
		scope = cx
		return View{}
	})
	if scope == nil {
		t.Fatal("scope not mounted")
	}
	s, e := scope.WordRange("调试NSGo输入框", 0)
	if s != 0 || e != 2 {
		t.Fatalf("scope.WordRange = [%d,%d), want [0,2)", s, e)
	}
	if got := scope.NextWord("调试NSGo输入框", 0, 1); got != 2 {
		t.Fatalf("scope.NextWord = %d, want 2", got)
	}
}
