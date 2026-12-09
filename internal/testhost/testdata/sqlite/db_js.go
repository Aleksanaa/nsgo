//go:build js

package main

import (
	"fmt"
	"sync"

	"github.com/ncruces/go-sqlite3/gormlite"
	"github.com/ncruces/go-sqlite3/vfs/memdb"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var initMemDB sync.Once

func openDB(string) (*gorm.DB, error) {
	initMemDB.Do(func() {
		memdb.Create("app.db", nil)
	})
	db, err := gorm.Open(gormlite.Open("file:/app.db?vfs=memdb"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return nil, fmt.Errorf("open memdb sqlite: %w", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(1)
	return db, nil
}
