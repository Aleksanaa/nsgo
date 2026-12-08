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

// A mini program's main package holds at most 2 MB, and a mini game's 4 MB, so nsgo.yaml's miniprogram.subpackages and minigame.subpackages move resources into subpackages: the build copies every resource to resources/ as for any target, then layoutResourceSubpackages moves each one a subpackage takes to subpackages/<name>/resources/<path>, beside its entry file(s) (a stub page for mini programs, game.js for mini games). app.json or game.json declares them after the module's, and nsgo/config.js tells the runtime which subpackage each moved resource is in, which ones to load before Go starts, and how big each is.

// subpackagesDir is the folder subpackages are laid out in, as nsgo-dev/game's packing lays out its own.
const subpackagesDir = "subpackages"

// resourceSubpackage is a subpackage as the runtime's config.js lists it.
type resourceSubpackage struct {
	Name string `json:"name"`
	// Root is the folder under the project root, ending in a slash.
	Root    string `json:"root"`
	Preload bool   `json:"preload"`
	// Bytes is its size on disk, which weighs its share of a mini game loader's progress.
	Bytes int64 `json:"bytes"`
}

// resourceLayout is where layoutResourceSubpackages put the resources: the subpackages, in nsgo.yaml's order, and the subpackage each moved resource is in, by its path under resources/.
type resourceLayout struct {
	subpackages []resourceSubpackage
	assets      map[string]string
}

// layoutResourceSubpackages moves the resources under dir/resources that subs take into their subpackages and runs entry on each subpackage folder. It refuses a resource two subpackages take and an entry that takes no resource, which would otherwise leave its files in the main package unnoticed.
func layoutResourceSubpackages(dir, key string, subs []projectcfg.Subpackage, entry func(root string) error) (resourceLayout, error) {
	layout := resourceLayout{assets: map[string]string{}}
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
				if !projectcfg.MatchSubpackageResource(pattern, rel) {
					continue
				}
				used[s.Name+"\x00"+pattern] = true
				if owner != "" && owner != s.Name {
					return layout, fmt.Errorf("resources/%s is in two of nsgo.yaml's %s, %s and %s; a resource goes in one", rel, key, owner, s.Name)
				}
				owner = s.Name
			}
		}
		if owner == "" {
			continue
		}
		to := filepath.Join(dir, subpackagesDir, owner, "resources", filepath.FromSlash(rel))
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
				return layout, fmt.Errorf("nsgo.yaml's %s %s: %q takes no file under resources/", key, s.Name, pattern)
			}
		}
		root := subpackagesDir + "/" + s.Name + "/"
		rootDir := filepath.Join(dir, filepath.FromSlash(root))
		if err := entry(rootDir); err != nil {
			return layout, err
		}
		layout.subpackages = append(layout.subpackages, resourceSubpackage{Name: s.Name, Root: root, Preload: s.Preload,
			Bytes: dirSize(rootDir)})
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

// packageSizes are a written mini program's or mini game's packages: the main package, the module's subpackage, and every resource subpackage declared under subpackages/.
type packageSizes struct {
	main, module int64
	subpackages  map[string]int64
	// biggest are the main package's largest resources, largest first, which the error for a main package past its limit names.
	biggest []packageFile
}

func (z packageSizes) total() int64 {
	total := z.main + z.module
	for _, n := range z.subpackages {
		total += n
	}
	return total
}

// measurePackages measures the packages of the mini program or mini game project in dir.
func measurePackages(dir string) packageSizes {
	z := packageSizes{module: dirSize(filepath.Join(dir, miniprogramSubpackage)), subpackages: map[string]int64{}}
	if entries, err := os.ReadDir(filepath.Join(dir, subpackagesDir)); err == nil {
		for _, e := range entries {
			if e.IsDir() {
				z.subpackages[e.Name()] = dirSize(filepath.Join(dir, subpackagesDir, e.Name()))
			}
		}
	}
	z.main = dirSize(dir) - z.module
	for _, n := range z.subpackages {
		z.main -= n
	}
	z.biggest = biggestResources(dir, 5)
	return z
}

// packageFile is a file in a package and its size.
type packageFile struct {
	path string
	size int64
}

// biggestResources are the largest n files under dir/resources, the main package's resources, largest first.
func biggestResources(dir string, n int) []packageFile {
	var files []packageFile
	root := filepath.Join(dir, "resources")
	filepath.WalkDir(root, func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if info, err := d.Info(); err == nil {
			rel, _ := filepath.Rel(root, name)
			files = append(files, packageFile{filepath.ToSlash(rel), info.Size()})
		}
		return nil
	})
	slices.SortFunc(files, func(a, b packageFile) int {
		return cmp.Or(cmp.Compare(b.size, a.size), strings.Compare(a.path, b.path))
	})
	return files[:min(n, len(files))]
}
