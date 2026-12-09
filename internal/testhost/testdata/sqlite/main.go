// Command sqlite exercises a local pure-Go SQLite database through GORM and
// ncruces/go-sqlite3/gormlite inside cx.DataDir().
package main

import (
	"fmt"

	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
)

type note struct {
	ID    uint   `gorm:"primaryKey"`
	Title string `gorm:"not null"`
}

func main() { nsgo.Run(Root, nsgo.WindowSize(360, 200)) }

func runRoundTrip(dataDir string) (string, string, error) {
	db, err := openDB(dataDir)
	if err != nil {
		return "", "", err
	}
	var mode string
	if err := db.Raw("PRAGMA journal_mode").Scan(&mode).Error; err != nil {
		return "", "", fmt.Errorf("read journal_mode: %w", err)
	}
	if err := db.AutoMigrate(&note{}); err != nil {
		return "", "", fmt.Errorf("migrate: %w", err)
	}
	if err := db.Create(&note{Title: "offline-draft"}).Error; err != nil {
		return "", "", fmt.Errorf("create: %w", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return "", "", err
	}
	if err := sqlDB.Close(); err != nil {
		return "", "", fmt.Errorf("close: %w", err)
	}

	reopened, err := openDB(dataDir)
	if err != nil {
		return "", "", fmt.Errorf("reopen: %w", err)
	}
	defer func() {
		if s, err := reopened.DB(); err == nil {
			_ = s.Close()
		}
	}()
	var got note
	if err := reopened.First(&got, "title = ?", "offline-draft").Error; err != nil {
		return "", "", fmt.Errorf("read after reopen: %w", err)
	}
	return got.Title, mode, nil
}

func Root(cx *core.Scope) core.Node {
	status := core.NewSignal(cx, "pending")
	dataDir := cx.DataDir()
	go func() {
		title, mode, err := runRoundTrip(dataDir)
		cx.Post(func() {
			if err != nil {
				status.Set("error: " + err.Error())
				return
			}
			status.Set(fmt.Sprintf("ok:%s:%s", title, mode))
		})
	}()
	return core.View{
		Style: core.Style{Width: core.Pct(100), Height: core.Pct(100), AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter},
		Children: []core.Node{
			core.Text{TestID: "status", ContentFunc: status.Get},
		},
	}
}
