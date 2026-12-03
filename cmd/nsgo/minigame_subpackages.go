package main

import (
	"cmp"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	projectcfg "github.com/nsgo-dev/nsgo/project"
)

// A mini game's main package holds at most 4 MB on both platforms, so nsgo.yaml's minigame.subpackages move resources into subpackages: writeMiniGame copies every resource to resources/ as for any target, then layoutMiniGameSubpackages moves each one a subpackage takes to subpackages/<name>/resources/<path>, beside a game.js the platform runs when the subpackage loads. game.json declares them after the module's, and nsgo/config.js tells the runtime which subpackage each moved resource is in, which ones to load before Go starts, and how big each is, for the loader's progress.

// miniGameSubpackagesDir is the folder subpackages are laid out in, as nsgo-dev/game's packing lays out its own.
const miniGameSubpackagesDir = "subpackages"

// miniGameSubpackage is a subpackage as the runtime's config.js lists it.
type miniGameSubpackage struct {
	Name string `json:"name"`
	// Root is the folder game.json declares, ending in a slash.
	Root    string `json:"root"`
	Preload bool   `json:"preload"`
	// Bytes is its size on disk, which weighs its share of the loader's progress.
	Bytes int64 `json:"bytes"`
}

// miniGameLayout is where layoutMiniGameSubpackages put the resources: the subpackages, in nsgo.yaml's order, and the subpackage each moved resource is in, by its path under resources/.
type miniGameLayout struct {
	subpackages []miniGameSubpackage
	assets      map[string]string
}

// layoutMiniGameSubpackages moves the resources under dir/resources that p's minigame.subpackages take into their subpackages. It refuses a resource two subpackages take and an entry that takes no resource, which would otherwise leave its files in the main package unnoticed.
func layoutMiniGameSubpackages(p *project, dir string) (miniGameLayout, error) {
	layout := miniGameLayout{assets: map[string]string{}}
	subs := p.MiniGame.Subpackages
	if len(subs) == 0 {
		return layout, nil
	}
	resources := filepath.Join(dir, "resources")
	var files []string
	err := filepath.WalkDir(resources, func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			if os.IsNotExist(err) && name == resources {
				return filepath.SkipDir
			}
			return err
		}
		if !d.IsDir() {
			rel, err := filepath.Rel(resources, name)
			if err != nil {
				return err
			}
			files = append(files, filepath.ToSlash(rel))
		}
		return nil
	})
	if err != nil {
		return layout, err
	}
	slices.Sort(files)
	used := map[string]bool{}
	for _, rel := range files {
		owner := ""
		for _, s := range subs {
			for _, pattern := range s.Resources {
				if !projectcfg.MatchMiniGameResource(pattern, rel) {
					continue
				}
				used[s.Name+"\x00"+pattern] = true
				if owner != "" && owner != s.Name {
					return layout, fmt.Errorf("resources/%s is in two of nsgo.yaml's minigame.subpackages, %s and %s; a resource goes in one", rel, owner, s.Name)
				}
				owner = s.Name
			}
		}
		if owner == "" {
			continue
		}
		to := filepath.Join(dir, miniGameSubpackagesDir, owner, "resources", filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
			return layout, err
		}
		if err := os.Rename(filepath.Join(resources, filepath.FromSlash(rel)), to); err != nil {
			return layout, err
		}
		layout.assets[rel] = owner
	}
	for _, s := range subs {
		for _, pattern := range s.Resources {
			if !used[s.Name+"\x00"+strings.TrimSuffix(pattern, "/")] && !used[s.Name+"\x00"+pattern] {
				return layout, fmt.Errorf("nsgo.yaml's minigame.subpackages %s: %q takes no file under resources/", s.Name, pattern)
			}
		}
		root := miniGameSubpackagesDir + "/" + s.Name + "/"
		// A subpackage whose root is a folder runs the game.js in it when it loads.
		if err := writeFile(filepath.Join(dir, filepath.FromSlash(root), "game.js"), []byte("module.exports = {}\n")); err != nil {
			return layout, err
		}
		layout.subpackages = append(layout.subpackages, miniGameSubpackage{Name: s.Name, Root: root, Preload: s.Preload,
			Bytes: dirSize(filepath.Join(dir, filepath.FromSlash(root)))})
	}
	return layout, removeEmptyDirs(resources)
}

// removeEmptyDirs removes the folders under root, root included, that the layout left empty.
func removeEmptyDirs(root string) error {
	var dirs []string
	err := filepath.WalkDir(root, func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			if os.IsNotExist(err) && name == root {
				return filepath.SkipDir
			}
			return err
		}
		if d.IsDir() {
			dirs = append(dirs, name)
		}
		return nil
	})
	if err != nil {
		return err
	}
	// Deepest first, so a folder whose folders were all empty goes too.
	for _, d := range slices.Backward(dirs) {
		if entries, err := os.ReadDir(d); err == nil && len(entries) == 0 {
			if err := os.Remove(d); err != nil {
				return err
			}
		}
	}
	return nil
}

// miniGameFile is a file in a package and its size.
type miniGameFile struct {
	path string
	size int64
}

// biggestResources are the largest n files under dir/resources, the main package's resources, largest first.
func biggestResources(dir string, n int) []miniGameFile {
	var files []miniGameFile
	root := filepath.Join(dir, "resources")
	filepath.WalkDir(root, func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if info, err := d.Info(); err == nil {
			rel, _ := filepath.Rel(root, name)
			files = append(files, miniGameFile{filepath.ToSlash(rel), info.Size()})
		}
		return nil
	})
	slices.SortFunc(files, func(a, b miniGameFile) int {
		return cmp.Or(cmp.Compare(b.size, a.size), strings.Compare(a.path, b.path))
	})
	return files[:min(n, len(files))]
}
