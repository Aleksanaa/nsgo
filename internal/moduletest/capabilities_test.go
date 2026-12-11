package moduletest

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

type platformCapabilitiesManifest struct {
	Version int                             `yaml:"version"`
	Targets map[string]platformTargetSpec   `yaml:"targets"`
	Domains map[string]capabilityDomainSpec `yaml:"domains"`
}

type platformTargetSpec struct {
	Package   string `yaml:"package"`
	Maturity  string `yaml:"maturity"`
	Mechanism string `yaml:"mechanism"`
}

type capabilityDomainSpec struct {
	Summary   string                            `yaml:"summary"`
	Contract  string                            `yaml:"contract"`
	ViewKinds []string                          `yaml:"view_kinds"`
	Items     []string                          `yaml:"items"`
	Targets   map[string]capabilityTargetStatus `yaml:"targets"`
}

type capabilityTargetStatus struct {
	Status   string `yaml:"status"`
	Notes    string `yaml:"notes"`
	Fallback string `yaml:"fallback"`
}

var canonicalCapabilityTargets = []string{
	"macos",
	"ios",
	"tvos",
	"watchos",
	"android",
	"windows",
	"linux",
	"web",
	"tui",
	"miniprogram",
	"minigame",
	"harmonyos",
}

// TestPlatformCapabilitiesMatrix verifies platform-capabilities.yaml against
// internal/driver/mount.go so every target, ViewKind, and ItemKind is classified
// with explicit rationales and deterministic fallback contracts.
func TestPlatformCapabilitiesMatrix(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(moduleRoot, "platform-capabilities.yaml"))
	if err != nil {
		t.Fatalf("read platform-capabilities.yaml: %v", err)
	}
	manifest, err := parsePlatformCapabilities(data)
	if err != nil {
		t.Fatalf("parse platform-capabilities.yaml: %v", err)
	}

	viewKinds, itemKinds := parseDriverMountKinds(t, filepath.Join(moduleRoot, "internal", "driver", "mount.go"))
	if len(viewKinds) == 0 || len(itemKinds) == 0 {
		t.Fatalf("parsed %d ViewKinds and %d ItemKinds from internal/driver/mount.go", len(viewKinds), len(itemKinds))
	}

	errs := validatePlatformCapabilities(manifest, canonicalCapabilityTargets, viewKinds, itemKinds, func(relPkg string) bool {
		info, err := os.Stat(filepath.Join(moduleRoot, filepath.FromSlash(relPkg)))
		return err == nil && info.IsDir()
	})
	for _, msg := range errs {
		t.Error(msg)
	}
}

func TestValidatePlatformCapabilitiesRejectsGaps(t *testing.T) {
	baseManifest := func() platformCapabilitiesManifest {
		targets := map[string]platformTargetSpec{}
		domainTargets := map[string]capabilityTargetStatus{}
		for _, target := range canonicalCapabilityTargets {
			targets[target] = platformTargetSpec{
				Package:   "internal/platform/" + target,
				Maturity:  "production",
				Mechanism: "native",
			}
			domainTargets[target] = capabilityTargetStatus{Status: "supported"}
		}
		return platformCapabilitiesManifest{
			Version: 1,
			Targets: targets,
			Domains: map[string]capabilityDomainSpec{
				"core": {
					Summary:   "Core views",
					Contract:  "Apply batches in order.",
					ViewKinds: []string{"KindView"},
					Items:     []string{"ItemCreate", "ItemDelete"},
					Targets:   domainTargets,
				},
			},
		}
	}

	viewKinds := map[string]bool{"KindView": true}
	itemKinds := map[string]bool{"ItemCreate": true, "ItemDelete": true}
	alwaysDir := func(string) bool { return true }

	if errs := validatePlatformCapabilities(baseManifest(), canonicalCapabilityTargets, viewKinds, itemKinds, alwaysDir); len(errs) != 0 {
		t.Fatalf("valid fixture failed validation: %v", errs)
	}

	t.Run("missing_item_kind", func(t *testing.T) {
		m := baseManifest()
		d := m.Domains["core"]
		d.Items = []string{"ItemCreate"}
		m.Domains["core"] = d
		errs := validatePlatformCapabilities(m, canonicalCapabilityTargets, viewKinds, itemKinds, alwaysDir)
		assertContainsError(t, errs, "ItemDelete")
	})

	t.Run("duplicate_item_kind", func(t *testing.T) {
		m := baseManifest()
		d := m.Domains["core"]
		d.Items = []string{"ItemCreate", "ItemCreate", "ItemDelete"}
		m.Domains["core"] = d
		errs := validatePlatformCapabilities(m, canonicalCapabilityTargets, viewKinds, itemKinds, alwaysDir)
		assertContainsError(t, errs, "duplicate ItemKind")
	})

	t.Run("missing_view_kind", func(t *testing.T) {
		m := baseManifest()
		d := m.Domains["core"]
		d.ViewKinds = nil
		m.Domains["core"] = d
		errs := validatePlatformCapabilities(m, canonicalCapabilityTargets, viewKinds, itemKinds, alwaysDir)
		assertContainsError(t, errs, "KindView")
	})

	t.Run("partial_requires_notes", func(t *testing.T) {
		m := baseManifest()
		m.Domains["core"].Targets["tui"] = capabilityTargetStatus{Status: "partial"}
		errs := validatePlatformCapabilities(m, canonicalCapabilityTargets, viewKinds, itemKinds, alwaysDir)
		assertContainsError(t, errs, "must declare non-empty notes")
	})

	t.Run("unsupported_requires_fallback_and_notes", func(t *testing.T) {
		m := baseManifest()
		m.Domains["core"].Targets["watchos"] = capabilityTargetStatus{Status: "unsupported", Notes: "Not available."}
		errs := validatePlatformCapabilities(m, canonicalCapabilityTargets, viewKinds, itemKinds, alwaysDir)
		assertContainsError(t, errs, "must declare non-empty fallback")
	})

	t.Run("fallback_requires_fallback_and_notes", func(t *testing.T) {
		m := baseManifest()
		m.Domains["core"].Targets["tui"] = capabilityTargetStatus{Status: "fallback", Fallback: "Memory fallback."}
		errs := validatePlatformCapabilities(m, canonicalCapabilityTargets, viewKinds, itemKinds, alwaysDir)
		assertContainsError(t, errs, "must declare non-empty notes")
	})

	t.Run("unknown_status", func(t *testing.T) {
		m := baseManifest()
		m.Domains["core"].Targets["web"] = capabilityTargetStatus{Status: "planned"}
		errs := validatePlatformCapabilities(m, canonicalCapabilityTargets, viewKinds, itemKinds, alwaysDir)
		assertContainsError(t, errs, "unknown status")
	})

	t.Run("missing_target_in_domain", func(t *testing.T) {
		m := baseManifest()
		delete(m.Domains["core"].Targets, "harmonyos")
		errs := validatePlatformCapabilities(m, canonicalCapabilityTargets, viewKinds, itemKinds, alwaysDir)
		assertContainsError(t, errs, `missing target "harmonyos"`)
	})
}

func assertContainsError(t *testing.T, errs []string, want string) {
	t.Helper()
	for _, msg := range errs {
		if strings.Contains(msg, want) {
			return
		}
	}
	t.Fatalf("validation errors = %v, want one containing %q", errs, want)
}

func parsePlatformCapabilities(data []byte) (platformCapabilitiesManifest, error) {
	var manifest platformCapabilitiesManifest
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&manifest); err != nil {
		return manifest, err
	}
	return manifest, nil
}

func parseDriverMountKinds(t *testing.T, path string) (viewKinds, itemKinds map[string]bool) {
	t.Helper()
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, nil, 0)
	if err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}
	viewKinds = map[string]bool{}
	itemKinds = map[string]bool{}
	for _, decl := range file.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.CONST {
			continue
		}
		currentType := ""
		for _, spec := range gd.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			if vs.Type != nil {
				if id, ok := vs.Type.(*ast.Ident); ok {
					currentType = id.Name
				} else {
					currentType = ""
				}
			} else if len(vs.Values) > 0 {
				currentType = ""
			}
			switch currentType {
			case "ViewKind":
				for _, name := range vs.Names {
					if name.Name != "_" {
						viewKinds[name.Name] = true
					}
				}
			case "ItemKind":
				for _, name := range vs.Names {
					if name.Name != "_" {
						itemKinds[name.Name] = true
					}
				}
			}
		}
	}
	return viewKinds, itemKinds
}

func validatePlatformCapabilities(
	manifest platformCapabilitiesManifest,
	expectedTargets []string,
	driverViewKinds, driverItemKinds map[string]bool,
	dirExists func(string) bool,
) []string {
	var errs []string
	if manifest.Version != 1 {
		errs = append(errs, fmt.Sprintf("platform-capabilities.yaml version = %d, want 1", manifest.Version))
	}

	expectedTargetSet := map[string]bool{}
	for _, target := range expectedTargets {
		expectedTargetSet[target] = true
		spec, ok := manifest.Targets[target]
		if !ok {
			errs = append(errs, fmt.Sprintf("targets: missing canonical target %q", target))
			continue
		}
		if strings.TrimSpace(spec.Package) == "" {
			errs = append(errs, fmt.Sprintf("targets.%s: package must be non-empty", target))
		} else if !dirExists(spec.Package) {
			errs = append(errs, fmt.Sprintf("targets.%s: package directory %q does not exist", target, spec.Package))
		}
		if spec.Maturity != "production" && spec.Maturity != "experimental" {
			errs = append(errs, fmt.Sprintf("targets.%s: maturity %q must be production or experimental", target, spec.Maturity))
		}
		if strings.TrimSpace(spec.Mechanism) == "" {
			errs = append(errs, fmt.Sprintf("targets.%s: mechanism must be non-empty", target))
		}
	}
	for target := range manifest.Targets {
		if !expectedTargetSet[target] {
			errs = append(errs, fmt.Sprintf("targets: unknown target %q", target))
		}
	}

	if len(manifest.Domains) == 0 {
		errs = append(errs, "domains: must declare at least one capability domain")
	}

	var domainNames []string
	for name := range manifest.Domains {
		domainNames = append(domainNames, name)
	}
	slices.Sort(domainNames)

	seenItems := map[string]string{}
	seenViews := map[string]string{}

	for _, domainName := range domainNames {
		domain := manifest.Domains[domainName]
		if strings.TrimSpace(domain.Summary) == "" {
			errs = append(errs, fmt.Sprintf("domains.%s: summary must be non-empty", domainName))
		}
		if strings.TrimSpace(domain.Contract) == "" {
			errs = append(errs, fmt.Sprintf("domains.%s: contract must be non-empty", domainName))
		}
		if len(domain.Items) == 0 {
			errs = append(errs, fmt.Sprintf("domains.%s: must own at least one driver.ItemKind", domainName))
		}

		for _, vk := range domain.ViewKinds {
			if !driverViewKinds[vk] {
				errs = append(errs, fmt.Sprintf("domains.%s: unknown ViewKind %q", domainName, vk))
				continue
			}
			if prev, dup := seenViews[vk]; dup {
				errs = append(errs, fmt.Sprintf("domains.%s: duplicate ViewKind %q (already in %q)", domainName, vk, prev))
				continue
			}
			seenViews[vk] = domainName
		}

		for _, ik := range domain.Items {
			if !driverItemKinds[ik] {
				errs = append(errs, fmt.Sprintf("domains.%s: unknown ItemKind %q", domainName, ik))
				continue
			}
			if prev, dup := seenItems[ik]; dup {
				errs = append(errs, fmt.Sprintf("domains.%s: duplicate ItemKind %q (already in %q)", domainName, ik, prev))
				continue
			}
			seenItems[ik] = domainName
		}

		for _, target := range expectedTargets {
			entry, ok := domain.Targets[target]
			if !ok {
				errs = append(errs, fmt.Sprintf("domains.%s: missing target %q", domainName, target))
				continue
			}
			switch entry.Status {
			case "supported":
			case "partial":
				if strings.TrimSpace(entry.Notes) == "" {
					errs = append(errs, fmt.Sprintf("domains.%s.targets.%s: partial entry must declare non-empty notes", domainName, target))
				}
			case "fallback", "unsupported":
				if strings.TrimSpace(entry.Notes) == "" {
					errs = append(errs, fmt.Sprintf("domains.%s.targets.%s: %s entry must declare non-empty notes", domainName, target, entry.Status))
				}
				if strings.TrimSpace(entry.Fallback) == "" {
					errs = append(errs, fmt.Sprintf("domains.%s.targets.%s: %s entry must declare non-empty fallback", domainName, target, entry.Status))
				}
			default:
				errs = append(errs, fmt.Sprintf("domains.%s.targets.%s: unknown status %q (want supported, partial, fallback, or unsupported)", domainName, target, entry.Status))
			}
		}
		for target := range domain.Targets {
			if !expectedTargetSet[target] {
				errs = append(errs, fmt.Sprintf("domains.%s: unknown target %q", domainName, target))
			}
		}
	}

	var missingViews []string
	for vk := range driverViewKinds {
		if _, ok := seenViews[vk]; !ok {
			missingViews = append(missingViews, vk)
		}
	}
	slices.Sort(missingViews)
	for _, vk := range missingViews {
		errs = append(errs, fmt.Sprintf("driver.ViewKind %q is missing from platform-capabilities.yaml", vk))
	}

	var missingItems []string
	for ik := range driverItemKinds {
		if _, ok := seenItems[ik]; !ok {
			missingItems = append(missingItems, ik)
		}
	}
	slices.Sort(missingItems)
	for _, ik := range missingItems {
		errs = append(errs, fmt.Sprintf("driver.ItemKind %q is missing from platform-capabilities.yaml", ik))
	}

	return errs
}
