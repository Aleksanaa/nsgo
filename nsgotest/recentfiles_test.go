package nsgotest_test

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestRecentFilesRecordedAndCleared(t *testing.T) {
	var scope *core.Scope
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		scope = cx
		desktop.AddRecentFile(cx, "a.flow")
		desktop.AddRecentFile(cx, "")
		return core.View{}
	})
	absA, err := filepath.Abs("a.flow")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(app.RecentFiles, []string{absA}) || app.RecentFilesCleared != 0 {
		t.Fatalf("RecentFiles = %v (cleared=%d), want [%q] (0)", app.RecentFiles, app.RecentFilesCleared, absA)
	}

	app.Post(func() {
		desktop.AddRecentFile(scope, "b.flow")
	})
	app.Settle()
	absB, err := filepath.Abs("b.flow")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(app.RecentFiles, []string{absA, absB}) {
		t.Fatalf("RecentFiles after second add = %v, want [%q %q]", app.RecentFiles, absA, absB)
	}

	app.Post(func() {
		desktop.ClearRecentFiles(scope)
	})
	app.Settle()
	if len(app.RecentFiles) != 0 || app.RecentFilesCleared != 1 {
		t.Fatalf("RecentFiles after clear = %v (cleared=%d), want empty (1)", app.RecentFiles, app.RecentFilesCleared)
	}
}
