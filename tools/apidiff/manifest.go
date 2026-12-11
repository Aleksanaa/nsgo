package main

import (
	"bytes"
	"errors"
	"fmt"
	"go/build/constraint"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

const defaultManifestPath = "api-stability.yaml"

// Tier is the public API stability classification of a library package.
type Tier string

const (
	TierStable       Tier = "stable"
	TierExperimental Tier = "experimental"
)

// Manifest models api-stability.yaml.
type Manifest struct {
	Version  int             `yaml:"version"`
	Packages map[string]Tier `yaml:"packages"`
}

func parseManifest(data []byte) (*Manifest, error) {
	var m Manifest
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&m); err != nil {
		return nil, fmt.Errorf("parse stability manifest: %w", err)
	}
	if m.Version != 1 {
		return nil, fmt.Errorf("stability manifest version %d is not supported (want 1)", m.Version)
	}
	if len(m.Packages) == 0 {
		return nil, errors.New("stability manifest declares no packages")
	}
	normalized := make(map[string]Tier, len(m.Packages))
	var errs []error
	for rawPkg, tier := range m.Packages {
		pkg := normalizePkgPath(rawPkg)
		if pkg != rawPkg {
			errs = append(errs, fmt.Errorf("package %q should be written %q", rawPkg, pkg))
		}
		if !isPublicPackagePath(pkg) {
			errs = append(errs, fmt.Errorf("package %q is not a public library package", rawPkg))
		}
		switch tier {
		case TierStable, TierExperimental:
		default:
			errs = append(errs, fmt.Errorf("package %q has unknown tier %q (want %q or %q)", rawPkg, tier, TierStable, TierExperimental))
		}
		if _, dup := normalized[pkg]; dup {
			errs = append(errs, fmt.Errorf("duplicate package %q in stability manifest", pkg))
		}
		normalized[pkg] = tier
	}
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	m.Packages = normalized
	return &m, nil
}

func readManifest(root, manifestPath string) (*Manifest, error) {
	full := manifestPath
	if !filepath.IsAbs(full) {
		full = filepath.Join(root, filepath.FromSlash(manifestPath))
	}
	data, err := os.ReadFile(full)
	if err != nil {
		return nil, err
	}
	return parseManifest(data)
}

func normalizePkgPath(rel string) string {
	rel = strings.TrimSpace(filepath.ToSlash(rel))
	if rel == "" || rel == "." {
		return "."
	}
	rel = path.Clean(rel)
	rel = strings.TrimPrefix(rel, "./")
	if rel == "" {
		return "."
	}
	return rel
}

// isPublicPackagePath reports whether rel (relative package path, "." for root)
// is a library package apps may import. It mirrors internal/moduletest/api_test.go.
func isPublicPackagePath(rel string) bool {
	rel = normalizePkgPath(rel)
	if rel == "." {
		return true
	}
	for part := range strings.SplitSeq(rel, "/") {
		switch part {
		case "internal", "cmd", "tools", "examples", "testdata":
			return false
		}
	}
	return true
}

// isBuildIgnored reports whether src carries a //go:build ignore constraint.
func isBuildIgnored(src []byte) bool {
	for line := range strings.SplitSeq(string(src), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if strings.HasPrefix(trimmed, "package ") {
			return false
		}
		if constraint.IsGoBuild(trimmed) {
			expr, err := constraint.Parse(trimmed)
			if err != nil {
				continue
			}
			// If the build constraint is literally "ignore" (satisfied only when "ignore" tag is set),
			// treat the file as excluded from package APIs.
			if expr.Eval(func(tag string) bool { return tag == "ignore" }) &&
				!expr.Eval(func(string) bool { return false }) {
				if tagExpr, ok := expr.(*constraint.TagExpr); ok && tagExpr.Tag == "ignore" {
					return true
				}
			}
		}
	}
	return false
}

// discoverPublicPackages returns sorted relative paths ("." for root) of every
// non-internal library package in root.
func discoverPublicPackages(root string) ([]string, error) {
	var pkgs []string
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if !d.IsDir() {
			return nil
		}
		if p != root {
			name := d.Name()
			if name == "testdata" || name == "vendor" || name == "internal" ||
				name == "cmd" || name == "tools" || name == "examples" ||
				strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") {
				return filepath.SkipDir
			}
			if _, err := os.Stat(filepath.Join(p, "go.mod")); err == nil {
				return filepath.SkipDir
			}
		}
		entries, err := os.ReadDir(p)
		if err != nil {
			return err
		}
		fset := token.NewFileSet()
		hasLibraryGo := false
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
				continue
			}
			src, err := os.ReadFile(filepath.Join(p, e.Name()))
			if err != nil {
				return err
			}
			if isBuildIgnored(src) {
				continue
			}
			f, err := parser.ParseFile(fset, e.Name(), src, parser.PackageClauseOnly)
			if err != nil {
				return fmt.Errorf("parse %s: %w", filepath.Join(p, e.Name()), err)
			}
			if f.Name.Name != "main" && !strings.HasSuffix(f.Name.Name, "_test") {
				hasLibraryGo = true
				break
			}
		}
		if hasLibraryGo {
			rel, err := filepath.Rel(root, p)
			if err != nil {
				return err
			}
			rel = normalizePkgPath(rel)
			if isPublicPackagePath(rel) {
				pkgs = append(pkgs, rel)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	slices.Sort(pkgs)
	return pkgs, nil
}

// hasExperimentalDocMarker reports whether any non-test Go file in relPkg
// has a package doc comment line starting with "Experimental:".
func hasExperimentalDocMarker(root, relPkg string) (bool, error) {
	dir := root
	if relPkg != "." {
		dir = filepath.Join(root, filepath.FromSlash(relPkg))
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false, err
	}
	fset := token.NewFileSet()
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		src, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return false, err
		}
		if isBuildIgnored(src) {
			continue
		}
		f, err := parser.ParseFile(fset, e.Name(), src, parser.ParseComments|parser.PackageClauseOnly)
		if err != nil {
			return false, fmt.Errorf("parse %s: %w", filepath.Join(dir, e.Name()), err)
		}
		if f.Doc == nil {
			continue
		}
		for line := range strings.SplitSeq(f.Doc.Text(), "\n") {
			if strings.HasPrefix(strings.TrimSpace(line), "Experimental:") {
				return true, nil
			}
		}
	}
	return false, nil
}

// validateManifest checks that manifestPath classifies every public library
// package in root, contains no stale entries, and agrees with Experimental:
// package doc comment markers.
func validateManifest(root, manifestPath string) (*Manifest, error) {
	m, err := readManifest(root, manifestPath)
	if err != nil {
		return nil, err
	}
	discovered, err := discoverPublicPackages(root)
	if err != nil {
		return nil, err
	}
	discoveredSet := make(map[string]bool, len(discovered))
	var errs []error
	for _, pkg := range discovered {
		discoveredSet[pkg] = true
		if _, ok := m.Packages[pkg]; !ok {
			errs = append(errs, fmt.Errorf("unclassified public package %q: add it to %s", pkg, manifestPath))
		}
	}
	var manifestPkgs []string
	for pkg := range m.Packages {
		manifestPkgs = append(manifestPkgs, pkg)
	}
	slices.Sort(manifestPkgs)
	for _, pkg := range manifestPkgs {
		if !discoveredSet[pkg] {
			errs = append(errs, fmt.Errorf("%s lists %q, which is not an existing public library package", manifestPath, pkg))
			continue
		}
		tier := m.Packages[pkg]
		marked, err := hasExperimentalDocMarker(root, pkg)
		if err != nil {
			errs = append(errs, fmt.Errorf("inspect package doc of %q: %w", pkg, err))
			continue
		}
		if tier == TierExperimental && !marked {
			errs = append(errs, fmt.Errorf("experimental package %q lacks an \"Experimental:\" line in its package doc comment", pkg))
		}
		if tier == TierStable && marked {
			errs = append(errs, fmt.Errorf("stable package %q carries an \"Experimental:\" package doc comment; update %s or remove the marker", pkg, manifestPath))
		}
	}
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	return m, nil
}
