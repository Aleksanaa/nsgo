//go:build darwin

package widget

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
)

func listImageFiles(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("readdir %s: %v", dir, err)
	}
	var out []string
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), imagePrefix) {
			out = append(out, e.Name())
		}
	}
	slices.Sort(out)
	return out
}

func TestActivityImagePruning(t *testing.T) {
	var store activityImageStore
	dir := filepath.Join(t.TempDir(), ".activities", "act-1")
	const id = "act-1"

	imgName := func(images map[string][]byte) string {
		t.Helper()
		if len(images) != 1 {
			t.Fatalf("encoded %d images, want 1", len(images))
		}
		for name := range images {
			return name
		}
		return ""
	}

	// Start with state 0.
	_, imgs0, err := writeActivityDir(dir, ActivityContent{
		Title:   "Delivery",
		Minimal: Image{Data: []byte("state-0")},
	})
	if err != nil {
		t.Fatal(err)
	}
	store.commitStart(id, imgs0)
	prevName := imgName(imgs0)
	if got := listImageFiles(t, dir); !slices.Equal(got, []string{prevName}) {
		t.Fatalf("after start: files = %v, want [%s]", got, prevName)
	}

	// Repeated updates with distinct images keep at most the last two states' images.
	for i := 1; i <= 10; i++ {
		_, imgs, err := writeActivityDir(dir, ActivityContent{
			Title:   "Delivery",
			Minimal: Image{Data: []byte(fmt.Sprintf("state-%d", i))},
		})
		if err != nil {
			t.Fatal(err)
		}
		if err := store.commitUpdate(id, dir, imgs); err != nil {
			t.Fatal(err)
		}
		curName := imgName(imgs)
		got := listImageFiles(t, dir)
		want := []string{prevName, curName}
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Fatalf("after update %d: files = %v, want %v", i, got, want)
		}
		prevName = curName
	}

	// A failed update (no commitUpdate) leaves the currently shown image intact;
	// the next successful update prunes the orphaned image from the failed update.
	_, failedImgs, err := writeActivityDir(dir, ActivityContent{
		Title:   "Delivery",
		Minimal: Image{Data: []byte("failed-state")},
	})
	if err != nil {
		t.Fatal(err)
	}
	failedName := imgName(failedImgs)
	if got := listImageFiles(t, dir); !slices.Contains(got, prevName) || !slices.Contains(got, failedName) {
		t.Fatalf("after failed write: files = %v, want both %s and %s", got, prevName, failedName)
	}
	_, recoveredImgs, err := writeActivityDir(dir, ActivityContent{
		Title:   "Delivery",
		Minimal: Image{Data: []byte("recovered-state")},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.commitUpdate(id, dir, recoveredImgs); err != nil {
		t.Fatal(err)
	}
	recoveredName := imgName(recoveredImgs)
	wantRecovered := []string{prevName, recoveredName}
	slices.Sort(wantRecovered)
	if got := listImageFiles(t, dir); !slices.Equal(got, wantRecovered) {
		t.Fatalf("after recovered update: files = %v, want %v (failed image %s must be pruned)", got, wantRecovered, failedName)
	}

	// Updating to states without images drains all stale files over two updates.
	_, empty1, err := writeActivityDir(dir, ActivityContent{Title: "Delivery"})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.commitUpdate(id, dir, empty1); err != nil {
		t.Fatal(err)
	}
	if got := listImageFiles(t, dir); !slices.Equal(got, []string{recoveredName}) {
		t.Fatalf("after first imageless update: files = %v, want [%s]", got, recoveredName)
	}
	_, empty2, err := writeActivityDir(dir, ActivityContent{Title: "Delivery"})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.commitUpdate(id, dir, empty2); err != nil {
		t.Fatal(err)
	}
	if got := listImageFiles(t, dir); len(got) != 0 {
		t.Fatalf("after second imageless update: files = %v, want empty", got)
	}

	// Immediate dismissal removes the activity directory completely.
	_, imgsBeforeEnd, err := writeActivityDir(dir, ActivityContent{
		Title:   "Delivery",
		Minimal: Image{Data: []byte("before-end")},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.commitUpdate(id, dir, imgsBeforeEnd); err != nil {
		t.Fatal(err)
	}
	if err := store.commitEnd(id, dir, nil, false, true); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatalf("after immediate dismissal: stat %s = %v, want not exist", dir, err)
	}
}

func TestActivityImagePruningAfterRelaunchAndFinalEnd(t *testing.T) {
	var store activityImageStore
	dir := filepath.Join(t.TempDir(), ".activities", "act-relaunch")
	const id = "act-relaunch"

	// Simulate an image already on disk from a previous run of the app.
	_, preImgs, err := writeActivityDir(dir, ActivityContent{
		Title:   "Ride",
		Minimal: Image{Data: []byte("pre-relaunch")},
	})
	if err != nil {
		t.Fatal(err)
	}
	var preName string
	for k := range preImgs {
		preName = k
	}

	// First update after relaunch must not delete the currently shown pre-relaunch image.
	_, imgs1, err := writeActivityDir(dir, ActivityContent{
		Title:   "Ride",
		Minimal: Image{Data: []byte("post-relaunch-1")},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.commitUpdate(id, dir, imgs1); err != nil {
		t.Fatal(err)
	}
	var name1 string
	for k := range imgs1 {
		name1 = k
	}
	if got := listImageFiles(t, dir); !slices.Contains(got, preName) || !slices.Contains(got, name1) {
		t.Fatalf("after first post-relaunch update: files = %v, want both %s and %s", got, preName, name1)
	}

	// Ending with final content (non-immediate dismissal) prunes pre-relaunch and keeps name1 + final.
	_, finalImgs, err := writeActivityDir(dir, ActivityContent{
		Title:   "Arrived",
		Minimal: Image{Data: []byte("final-state")},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.commitEnd(id, dir, finalImgs, true, false); err != nil {
		t.Fatal(err)
	}
	var finalName string
	for k := range finalImgs {
		finalName = k
	}
	want := []string{name1, finalName}
	slices.Sort(want)
	if got := listImageFiles(t, dir); !slices.Equal(got, want) {
		t.Fatalf("after non-immediate final end: files = %v, want %v", got, want)
	}
}

func TestActivityImagePruningConcurrent(t *testing.T) {
	var store activityImageStore
	dir := filepath.Join(t.TempDir(), ".activities", "act-race")
	const id = "act-race"

	_, imgs0, err := writeActivityDir(dir, ActivityContent{
		Title:   "Match",
		Minimal: Image{Data: []byte("init")},
	})
	if err != nil {
		t.Fatal(err)
	}
	store.commitStart(id, imgs0)

	var wg sync.WaitGroup
	for w := range 4 {
		wg.Go(func() {
			for i := range 20 {
				unlock := lockDir(dir)
				_, imgs, err := writeActivityDir(dir, ActivityContent{
					Title:   "Match",
					Minimal: Image{Data: []byte(fmt.Sprintf("w%d-i%d", w, i))},
				})
				if err == nil {
					err = store.commitUpdate(id, dir, imgs)
				}
				unlock()
				if err != nil {
					t.Errorf("concurrent update failed: %v", err)
				}
			}
		})
	}
	wg.Wait()

	got := listImageFiles(t, dir)
	if len(got) == 0 || len(got) > 2 {
		t.Fatalf("after concurrent updates: %d files %v, want 1..2", len(got), got)
	}
}
