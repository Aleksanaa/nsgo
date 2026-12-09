package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestMain(m *testing.M) { nsgotest.Main(m) }

func TestSQLiteWALRoundTrip(t *testing.T) {
	var dataDir string
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		dataDir = cx.DataDir()
		return Root(cx)
	})

	app.WaitUntil(10*time.Second, func() bool {
		return app.Find("status").Text != "pending"
	})

	got := app.Find("status").Text
	want := "ok:offline-draft:wal"
	if runtime.GOOS == "js" {
		want = "ok:offline-draft:memory"
	}
	if got != want {
		t.Fatalf("status = %q, want %q", got, want)
	}

	if runtime.GOOS != "js" {
		if _, err := os.Stat(filepath.Join(dataDir, "app.db")); err != nil {
			t.Fatalf("expected app.db in DataDir: %v", err)
		}
		// Reopen directly to verify durable persistence after the app's connection closed.
		db, err := openDB(dataDir)
		if err != nil {
			t.Fatalf("reopen: %v", err)
		}
		defer func() {
			if s, err := db.DB(); err == nil {
				_ = s.Close()
			}
		}()
		var rows []note
		if err := db.Find(&rows).Error; err != nil {
			t.Fatalf("query persisted rows: %v", err)
		}
		if len(rows) != 1 || !strings.EqualFold(rows[0].Title, "offline-draft") {
			t.Fatalf("persisted rows = %+v, want 1 offline-draft row", rows)
		}
	}
}
