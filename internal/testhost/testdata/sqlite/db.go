//go:build !js

package main

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"

	"github.com/ncruces/go-sqlite3/gormlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func openDB(dataDir string) (*gorm.DB, error) {
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return nil, fmt.Errorf("create data dir: %w", err)
	}
	// Use file:<escaped-path> rather than url.URL{Scheme:"file", Path:...}:
	// on Windows url.URL formats "C:/..." as "file://C:/..." (UNC path), and
	// ncruces/go-sqlite3's POSIX Wasm build does not strip a leading "/" from
	// "file:///C:/...".
	p := (&url.URL{Path: filepath.ToSlash(filepath.Join(dataDir, "app.db"))}).EscapedPath()
	dsn := "file:" + p + "?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)"
	db, err := gorm.Open(gormlite.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(1)
	return db, nil
}
