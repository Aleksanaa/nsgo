package moduletest

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

type supportTiersManifest struct {
	Version         int                            `yaml:"version"`
	References      supportTierReferences          `yaml:"references"`
	Tiers           map[string]supportTierPolicy   `yaml:"tiers"`
	Targets         map[string]supportTargetEntry  `yaml:"targets"`
	Features        map[string]supportFeatureEntry `yaml:"features"`
	ExternalModules []supportExternalModule        `yaml:"external_modules"`
}

type supportTierReferences struct {
	APIStability              string `yaml:"api_stability"`
	PlatformCapabilities      string `yaml:"platform_capabilities"`
	AccessibilityCapabilities string `yaml:"accessibility_capabilities"`
	PerfBudgets               string `yaml:"perf_budgets"`
	ArchitectureDoc           string `yaml:"architecture_doc"`
	SupportTiersDoc           string `yaml:"support_tiers_doc"`
	RoadmapDoc                string `yaml:"roadmap_doc"`
}

type supportTierPolicy struct {
	Label             string           `yaml:"label"`
	Summary           string           `yaml:"summary"`
	BlocksRelease     bool             `yaml:"blocks_release"`
	Gates             supportTierGates `yaml:"gates"`
	PromotionCriteria string           `yaml:"promotion_criteria"`
	DemotionCriteria  string           `yaml:"demotion_criteria"`
}

type supportTierGates struct {
	CI            string `yaml:"ci"`
	Testing       string `yaml:"testing"`
	Performance   string `yaml:"performance"`
	Compatibility string `yaml:"compatibility"`
	Accessibility string `yaml:"accessibility"`
	Maintenance   string `yaml:"maintenance"`
}

type supportTargetEntry struct {
	Tier          string   `yaml:"tier"`
	BlocksRelease bool     `yaml:"blocks_release"`
	Package       string   `yaml:"package"`
	Owner         string   `yaml:"owner"`
	CIWorkflows   []string `yaml:"ci_workflows"`
	CIGate        string   `yaml:"ci_gate"`
	TestGate      string   `yaml:"test_gate"`
	PerfGate      string   `yaml:"perf_gate"`
	PerfProfiles  []string `yaml:"perf_profiles"`
	CompatGate    string   `yaml:"compat_gate"`
	A11yGate      string   `yaml:"a11y_gate"`
	Docs          []string `yaml:"docs"`
	Notes         string   `yaml:"notes"`
}

type supportFeatureEntry struct {
	Tier           string   `yaml:"tier"`
	BlocksRelease  bool     `yaml:"blocks_release"`
	Owner          string   `yaml:"owner"`
	ModuleBoundary string   `yaml:"module_boundary"`
	Packages       []string `yaml:"packages"`
	CIWorkflows    []string `yaml:"ci_workflows"`
	CIGate         string   `yaml:"ci_gate"`
	TestGate       string   `yaml:"test_gate"`
	PerfGate       string   `yaml:"perf_gate"`
	CompatGate     string   `yaml:"compat_gate"`
	Docs           []string `yaml:"docs"`
	Notes          string   `yaml:"notes"`
}

type supportExternalModule struct {
	Repo      string   `yaml:"repo"`
	Scope     string   `yaml:"scope"`
	Rationale string   `yaml:"rationale"`
	Docs      []string `yaml:"docs"`
}

type perfBudgetsSummary struct {
	Version  int                           `yaml:"version"`
	Profiles map[string]perfProfileSummary `yaml:"profiles"`
}

type perfProfileSummary struct {
	OS string `yaml:"os"`
}

var canonicalSupportTiers = []string{
	"tier1",
	"tier2",
	"experimental",
}

// TestSupportTiersManifest verifies support-tiers.yaml against
// platform-capabilities.yaml, api-stability.yaml, accessibility-capabilities.yaml,
// perf-budgets.yaml, and files on disk so platform/feature support levels,
// release-blocking gates, ownership, and module boundaries never drift or
// contradict other governance manifests.
func TestSupportTiersManifest(t *testing.T) {
	supportData, err := os.ReadFile(filepath.Join(moduleRoot, "support-tiers.yaml"))
	if err != nil {
		t.Fatalf("read support-tiers.yaml: %v", err)
	}
	manifest, err := parseSupportTiers(supportData)
	if err != nil {
		t.Fatalf("parse support-tiers.yaml: %v", err)
	}

	capData, err := os.ReadFile(filepath.Join(moduleRoot, "platform-capabilities.yaml"))
	if err != nil {
		t.Fatalf("read platform-capabilities.yaml: %v", err)
	}
	platformCaps, err := parsePlatformCapabilities(capData)
	if err != nil {
		t.Fatalf("parse platform-capabilities.yaml: %v", err)
	}

	apiData, err := os.ReadFile(filepath.Join(moduleRoot, "api-stability.yaml"))
	if err != nil {
		t.Fatalf("read api-stability.yaml: %v", err)
	}
	apiStability, err := parseAPIStability(apiData)
	if err != nil {
		t.Fatalf("parse api-stability.yaml: %v", err)
	}

	a11yData, err := os.ReadFile(filepath.Join(moduleRoot, "accessibility-capabilities.yaml"))
	if err != nil {
		t.Fatalf("read accessibility-capabilities.yaml: %v", err)
	}
	a11yCaps, err := parseAccessibilityCapabilities(a11yData)
	if err != nil {
		t.Fatalf("parse accessibility-capabilities.yaml: %v", err)
	}

	perfData, err := os.ReadFile(filepath.Join(moduleRoot, "perf-budgets.yaml"))
	if err != nil {
		t.Fatalf("read perf-budgets.yaml: %v", err)
	}
	perfBudgets, err := parsePerfBudgetsSummary(perfData)
	if err != nil {
		t.Fatalf("parse perf-budgets.yaml: %v", err)
	}

	fileExists := func(relPath string) bool {
		info, err := os.Stat(filepath.Join(moduleRoot, filepath.FromSlash(relPath)))
		return err == nil && !info.IsDir()
	}
	dirExists := func(relPath string) bool {
		info, err := os.Stat(filepath.Join(moduleRoot, filepath.FromSlash(relPath)))
		return err == nil && info.IsDir()
	}

	errs := validateSupportTiers(
		manifest,
		canonicalCapabilityTargets,
		platformCaps,
		apiStability,
		a11yCaps,
		perfBudgets,
		fileExists,
		dirExists,
	)
	for _, msg := range errs {
		t.Error(msg)
	}
}

func TestValidateSupportTiersRejectsViolations(t *testing.T) {
	baseFixture := func() (
		supportTiersManifest,
		platformCapabilitiesManifest,
		apiStabilityManifest,
		accessibilityCapabilitiesManifest,
		perfBudgetsSummary,
	) {
		platformTargets := map[string]platformTargetSpec{}
		a11yTargets := map[string]accessibilityTargetProfile{}
		supportTargets := map[string]supportTargetEntry{}

		for _, target := range canonicalCapabilityTargets {
			tier := "tier1"
			blocksRelease := true
			maturity := "production"
			canvasOverall := "supported"
			workflows := []string{
				".github/workflows/check.yml",
				".github/workflows/test.yml",
				".github/workflows/release.yml",
			}
			var perfProfiles []string
			switch target {
			case "tvos", "watchos":
				tier = "tier2"
				blocksRelease = false
				workflows = []string{".github/workflows/check.yml"}
			case "tui", "miniprogram", "minigame", "harmonyos":
				tier = "experimental"
				blocksRelease = false
				maturity = "experimental"
				canvasOverall = "unsupported"
				workflows = []string{".github/workflows/test.yml"}
			case "linux":
				perfProfiles = []string{"linux-gtk-60hz"}
			}
			pkg := "internal/platform/" + target
			platformTargets[target] = platformTargetSpec{
				Package:   pkg,
				Maturity:  maturity,
				Mechanism: "native",
			}
			a11yTargets[target] = accessibilityTargetProfile{
				CanvasNode: accessibilityCanvasNodeProfile{Overall: canvasOverall},
				Verification: accessibilityVerificationProfile{
					AutomatedTests: []string{"nsgotest/a11y_contract_test.go"},
				},
			}
			supportTargets[target] = supportTargetEntry{
				Tier:          tier,
				BlocksRelease: blocksRelease,
				Package:       pkg,
				Owner:         "core-maintainers",
				CIWorkflows:   workflows,
				CIGate:        "CI gate",
				TestGate:      "Test gate",
				PerfGate:      "Perf gate",
				PerfProfiles:  perfProfiles,
				CompatGate:    "Compat gate",
				A11yGate:      "A11y gate",
				Docs:          []string{"ARCHITECTURE.md"},
				Notes:         "Notes.",
			}
		}

		manifest := supportTiersManifest{
			Version: 1,
			References: supportTierReferences{
				APIStability:              "api-stability.yaml",
				PlatformCapabilities:      "platform-capabilities.yaml",
				AccessibilityCapabilities: "accessibility-capabilities.yaml",
				PerfBudgets:               "perf-budgets.yaml",
				ArchitectureDoc:           "ARCHITECTURE.md",
				SupportTiersDoc:           "docs/architecture/support-tiers.md",
				RoadmapDoc:                "docs/roadmap.md",
			},
			Tiers: map[string]supportTierPolicy{
				"tier1": {
					Label:         "Tier 1",
					Summary:       "Release-blocking core tier.",
					BlocksRelease: true,
					Gates: supportTierGates{
						CI:            "ci",
						Testing:       "testing",
						Performance:   "perf",
						Compatibility: "compat",
						Accessibility: "a11y",
						Maintenance:   "maint",
					},
					PromotionCriteria: "promote",
					DemotionCriteria:  "demote",
				},
				"tier2": {
					Label:         "Tier 2",
					Summary:       "Secondary supported tier.",
					BlocksRelease: false,
					Gates: supportTierGates{
						CI:            "ci",
						Testing:       "testing",
						Performance:   "perf",
						Compatibility: "compat",
						Accessibility: "a11y",
						Maintenance:   "maint",
					},
					PromotionCriteria: "promote",
					DemotionCriteria:  "demote",
				},
				"experimental": {
					Label:         "Experimental",
					Summary:       "Non-blocking experimental tier.",
					BlocksRelease: false,
					Gates: supportTierGates{
						CI:            "ci",
						Testing:       "testing",
						Performance:   "perf",
						Compatibility: "compat",
						Accessibility: "a11y",
						Maintenance:   "maint",
					},
					PromotionCriteria: "promote",
					DemotionCriteria:  "demote",
				},
			},
			Targets: supportTargets,
			Features: map[string]supportFeatureEntry{
				"core_engine": {
					Tier:           "tier1",
					BlocksRelease:  true,
					Owner:          "core-maintainers",
					ModuleBoundary: "core-repo",
					Packages:       []string{".", "core"},
					CIWorkflows:    []string{".github/workflows/check.yml"},
					CIGate:         "ci",
					TestGate:       "test",
					PerfGate:       "perf",
					CompatGate:     "compat",
					Docs:           []string{"ARCHITECTURE.md"},
					Notes:          "Core engine.",
				},
				"editors": {
					Tier:           "tier2",
					BlocksRelease:  false,
					Owner:          "core-maintainers",
					ModuleBoundary: "extraction-candidate",
					Packages:       []string{"base/editor"},
					CIWorkflows:    []string{".github/workflows/check.yml"},
					CIGate:         "ci",
					TestGate:       "test",
					PerfGate:       "perf",
					CompatGate:     "compat",
					Docs:           []string{"docs/architecture/editor.md"},
					Notes:          "Editors.",
				},
				"gpu_3d": {
					Tier:           "experimental",
					BlocksRelease:  false,
					Owner:          "platform-experimental",
					ModuleBoundary: "core-repo",
					Packages:       []string{"gpu"},
					CIWorkflows:    []string{".github/workflows/test.yml"},
					CIGate:         "ci",
					TestGate:       "test",
					PerfGate:       "perf",
					CompatGate:     "compat",
					Docs:           []string{"docs/architecture/gpu.md"},
					Notes:          "3D GPU.",
				},
			},
			ExternalModules: []supportExternalModule{
				{
					Repo:      "github.com/nsgo-dev/game",
					Scope:     "Games",
					Rationale: "Decoupled cadence.",
					Docs:      []string{"ARCHITECTURE.md"},
				},
			},
		}

		platformCaps := platformCapabilitiesManifest{
			Version: 1,
			Targets: platformTargets,
		}
		apiStability := apiStabilityManifest{
			Version: 1,
			Packages: map[string]string{
				".":           "stable",
				"core":        "stable",
				"base/editor": "stable",
				"gpu":         "experimental",
			},
		}
		a11yCaps := accessibilityCapabilitiesManifest{
			Version: 1,
			Targets: a11yTargets,
		}
		perfBudgets := perfBudgetsSummary{
			Version: 1,
			Profiles: map[string]perfProfileSummary{
				"linux-gtk-60hz": {OS: "linux"},
			},
		}
		return manifest, platformCaps, apiStability, a11yCaps, perfBudgets
	}

	alwaysExist := func(string) bool { return true }

	m, pc, api, a11y, perf := baseFixture()
	if errs := validateSupportTiers(m, canonicalCapabilityTargets, pc, api, a11y, perf, alwaysExist, alwaysExist); len(errs) != 0 {
		t.Fatalf("valid fixture failed validation: %v", errs)
	}

	t.Run("missing_canonical_target", func(t *testing.T) {
		m, pc, api, a11y, perf := baseFixture()
		delete(m.Targets, "harmonyos")
		errs := validateSupportTiers(m, canonicalCapabilityTargets, pc, api, a11y, perf, alwaysExist, alwaysExist)
		assertContainsError(t, errs, `missing canonical target "harmonyos"`)
	})

	t.Run("experimental_target_cannot_block_release", func(t *testing.T) {
		m, pc, api, a11y, perf := baseFixture()
		entry := m.Targets["miniprogram"]
		entry.BlocksRelease = true
		m.Targets["miniprogram"] = entry
		errs := validateSupportTiers(m, canonicalCapabilityTargets, pc, api, a11y, perf, alwaysExist, alwaysExist)
		assertContainsError(t, errs, "experimental targets must declare blocks_release: false")
	})

	t.Run("experimental_feature_cannot_block_release", func(t *testing.T) {
		m, pc, api, a11y, perf := baseFixture()
		feat := m.Features["gpu_3d"]
		feat.BlocksRelease = true
		m.Features["gpu_3d"] = feat
		errs := validateSupportTiers(m, canonicalCapabilityTargets, pc, api, a11y, perf, alwaysExist, alwaysExist)
		assertContainsError(t, errs, "experimental features must declare blocks_release: false")
	})

	t.Run("tier1_target_must_block_release_and_declare_gates", func(t *testing.T) {
		m, pc, api, a11y, perf := baseFixture()
		entry := m.Targets["macos"]
		entry.BlocksRelease = false
		entry.PerfGate = ""
		m.Targets["macos"] = entry
		errs := validateSupportTiers(m, canonicalCapabilityTargets, pc, api, a11y, perf, alwaysExist, alwaysExist)
		assertContainsError(t, errs, "tier1 targets must declare blocks_release: true")
		assertContainsError(t, errs, "perf_gate must be non-empty")
	})

	t.Run("platform_maturity_contradiction", func(t *testing.T) {
		m, pc, api, a11y, perf := baseFixture()
		spec := pc.Targets["tui"]
		spec.Maturity = "production"
		pc.Targets["tui"] = spec
		errs := validateSupportTiers(m, canonicalCapabilityTargets, pc, api, a11y, perf, alwaysExist, alwaysExist)
		assertContainsError(t, errs, "contradicts platform-capabilities.yaml maturity")
	})

	t.Run("missing_public_package_from_features", func(t *testing.T) {
		m, pc, api, a11y, perf := baseFixture()
		api.Packages["cloud"] = "stable"
		errs := validateSupportTiers(m, canonicalCapabilityTargets, pc, api, a11y, perf, alwaysExist, alwaysExist)
		assertContainsError(t, errs, `public package "cloud" from api-stability.yaml is not assigned`)
	})

	t.Run("duplicate_public_package_across_features", func(t *testing.T) {
		m, pc, api, a11y, perf := baseFixture()
		feat := m.Features["editors"]
		feat.Packages = append(feat.Packages, "core")
		m.Features["editors"] = feat
		errs := validateSupportTiers(m, canonicalCapabilityTargets, pc, api, a11y, perf, alwaysExist, alwaysExist)
		assertContainsError(t, errs, `duplicate package "core"`)
	})

	t.Run("tier1_feature_cannot_own_experimental_package", func(t *testing.T) {
		m, pc, api, a11y, perf := baseFixture()
		api.Packages["core"] = "experimental"
		errs := validateSupportTiers(m, canonicalCapabilityTargets, pc, api, a11y, perf, alwaysExist, alwaysExist)
		assertContainsError(t, errs, `owns package "core" which is "experimental" in api-stability.yaml`)
	})

	t.Run("experimental_feature_cannot_own_stable_package", func(t *testing.T) {
		m, pc, api, a11y, perf := baseFixture()
		api.Packages["gpu"] = "stable"
		errs := validateSupportTiers(m, canonicalCapabilityTargets, pc, api, a11y, perf, alwaysExist, alwaysExist)
		assertContainsError(t, errs, `experimental feature cannot own stable package "gpu"`)
	})

	t.Run("unreferenced_perf_profile", func(t *testing.T) {
		m, pc, api, a11y, perf := baseFixture()
		perf.Profiles["windows-dwm-60hz"] = perfProfileSummary{OS: "windows"}
		errs := validateSupportTiers(m, canonicalCapabilityTargets, pc, api, a11y, perf, alwaysExist, alwaysExist)
		assertContainsError(t, errs, `perf-budgets.yaml profile "windows-dwm-60hz"`)
	})

	t.Run("missing_workflow_or_doc_on_disk", func(t *testing.T) {
		m, pc, api, a11y, perf := baseFixture()
		errs := validateSupportTiers(m, canonicalCapabilityTargets, pc, api, a11y, perf, func(p string) bool {
			return p != ".github/workflows/release.yml"
		}, alwaysExist)
		assertContainsError(t, errs, `workflow ".github/workflows/release.yml" does not exist`)
	})
}

func parseSupportTiers(data []byte) (supportTiersManifest, error) {
	var manifest supportTiersManifest
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&manifest); err != nil {
		return manifest, err
	}
	return manifest, nil
}

func parseAPIStability(data []byte) (apiStabilityManifest, error) {
	var manifest apiStabilityManifest
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&manifest); err != nil {
		return manifest, err
	}
	return manifest, nil
}

func parsePerfBudgetsSummary(data []byte) (perfBudgetsSummary, error) {
	var summary perfBudgetsSummary
	if err := yaml.Unmarshal(data, &summary); err != nil {
		return summary, err
	}
	return summary, nil
}

func validateSupportTiers(
	manifest supportTiersManifest,
	expectedTargets []string,
	platformCaps platformCapabilitiesManifest,
	apiStability apiStabilityManifest,
	a11yCaps accessibilityCapabilitiesManifest,
	perfBudgets perfBudgetsSummary,
	fileExists func(string) bool,
	dirExists func(string) bool,
) []string {
	var errs []string
	if manifest.Version != 1 {
		errs = append(errs, fmt.Sprintf("support-tiers.yaml version = %d, want 1", manifest.Version))
	}

	// Verify all top-level reference paths exist.
	refFiles := []struct {
		field string
		path  string
	}{
		{"api_stability", manifest.References.APIStability},
		{"platform_capabilities", manifest.References.PlatformCapabilities},
		{"accessibility_capabilities", manifest.References.AccessibilityCapabilities},
		{"perf_budgets", manifest.References.PerfBudgets},
		{"architecture_doc", manifest.References.ArchitectureDoc},
		{"support_tiers_doc", manifest.References.SupportTiersDoc},
		{"roadmap_doc", manifest.References.RoadmapDoc},
	}
	for _, ref := range refFiles {
		if strings.TrimSpace(ref.path) == "" {
			errs = append(errs, fmt.Sprintf("references.%s: must be non-empty", ref.field))
		} else if !fileExists(ref.path) {
			errs = append(errs, fmt.Sprintf("references.%s: file %q does not exist", ref.field, ref.path))
		}
	}

	// Verify the three canonical tier policies.
	tierSet := map[string]bool{}
	for _, tierName := range canonicalSupportTiers {
		tierSet[tierName] = true
		policy, ok := manifest.Tiers[tierName]
		if !ok {
			errs = append(errs, fmt.Sprintf("tiers: missing canonical tier %q", tierName))
			continue
		}
		if strings.TrimSpace(policy.Label) == "" {
			errs = append(errs, fmt.Sprintf("tiers.%s: label must be non-empty", tierName))
		}
		if strings.TrimSpace(policy.Summary) == "" {
			errs = append(errs, fmt.Sprintf("tiers.%s: summary must be non-empty", tierName))
		}
		if strings.TrimSpace(policy.PromotionCriteria) == "" {
			errs = append(errs, fmt.Sprintf("tiers.%s: promotion_criteria must be non-empty", tierName))
		}
		if strings.TrimSpace(policy.DemotionCriteria) == "" {
			errs = append(errs, fmt.Sprintf("tiers.%s: demotion_criteria must be non-empty", tierName))
		}
		if strings.TrimSpace(policy.Gates.CI) == "" ||
			strings.TrimSpace(policy.Gates.Testing) == "" ||
			strings.TrimSpace(policy.Gates.Performance) == "" ||
			strings.TrimSpace(policy.Gates.Compatibility) == "" ||
			strings.TrimSpace(policy.Gates.Accessibility) == "" ||
			strings.TrimSpace(policy.Gates.Maintenance) == "" {
			errs = append(errs, fmt.Sprintf("tiers.%s.gates: all six gate descriptions (ci, testing, performance, compatibility, accessibility, maintenance) must be non-empty", tierName))
		}
		if tierName == "tier1" && !policy.BlocksRelease {
			errs = append(errs, "tiers.tier1: blocks_release must be true")
		}
		if tierName == "experimental" && policy.BlocksRelease {
			errs = append(errs, "tiers.experimental: blocks_release must be false")
		}
	}
	for tierName := range manifest.Tiers {
		if !tierSet[tierName] {
			errs = append(errs, fmt.Sprintf("tiers: unknown tier %q", tierName))
		}
	}

	// Verify all 12 canonical targets and cross-check platform-capabilities,
	// accessibility-capabilities, and perf-budgets.
	expectedTargetSet := map[string]bool{}
	seenPerfProfiles := map[string]string{}

	for _, target := range expectedTargets {
		expectedTargetSet[target] = true
		entry, ok := manifest.Targets[target]
		if !ok {
			errs = append(errs, fmt.Sprintf("targets: missing canonical target %q", target))
			continue
		}
		if !tierSet[entry.Tier] {
			errs = append(errs, fmt.Sprintf("targets.%s: unknown tier %q", target, entry.Tier))
		} else {
			policy := manifest.Tiers[entry.Tier]
			if entry.BlocksRelease != policy.BlocksRelease {
				errs = append(errs, fmt.Sprintf("targets.%s: blocks_release = %v disagrees with tiers.%s.blocks_release (%v)", target, entry.BlocksRelease, entry.Tier, policy.BlocksRelease))
			}
		}
		if entry.Tier == "experimental" && entry.BlocksRelease {
			errs = append(errs, fmt.Sprintf("targets.%s: experimental targets must declare blocks_release: false", target))
		}
		if entry.Tier == "tier1" && !entry.BlocksRelease {
			errs = append(errs, fmt.Sprintf("targets.%s: tier1 targets must declare blocks_release: true", target))
		}

		if strings.TrimSpace(entry.Package) == "" {
			errs = append(errs, fmt.Sprintf("targets.%s: package must be non-empty", target))
		} else if !dirExists(entry.Package) {
			errs = append(errs, fmt.Sprintf("targets.%s: package directory %q does not exist", target, entry.Package))
		}
		if strings.TrimSpace(entry.Owner) == "" {
			errs = append(errs, fmt.Sprintf("targets.%s: owner must be non-empty", target))
		}
		if strings.TrimSpace(entry.CIGate) == "" {
			errs = append(errs, fmt.Sprintf("targets.%s: ci_gate must be non-empty", target))
		}
		if strings.TrimSpace(entry.TestGate) == "" {
			errs = append(errs, fmt.Sprintf("targets.%s: test_gate must be non-empty", target))
		}
		if strings.TrimSpace(entry.PerfGate) == "" {
			errs = append(errs, fmt.Sprintf("targets.%s: perf_gate must be non-empty", target))
		}
		if strings.TrimSpace(entry.CompatGate) == "" {
			errs = append(errs, fmt.Sprintf("targets.%s: compat_gate must be non-empty", target))
		}
		if strings.TrimSpace(entry.A11yGate) == "" {
			errs = append(errs, fmt.Sprintf("targets.%s: a11y_gate must be non-empty", target))
		}
		if strings.TrimSpace(entry.Notes) == "" {
			errs = append(errs, fmt.Sprintf("targets.%s: notes must be non-empty", target))
		}

		if len(entry.CIWorkflows) == 0 {
			errs = append(errs, fmt.Sprintf("targets.%s: must reference at least one CI workflow", target))
		}
		workflowSet := map[string]bool{}
		for _, wf := range entry.CIWorkflows {
			workflowSet[wf] = true
			if strings.TrimSpace(wf) == "" || !fileExists(wf) {
				errs = append(errs, fmt.Sprintf("targets.%s: workflow %q does not exist", target, wf))
			}
		}
		if entry.Tier == "tier1" {
			for _, requiredWF := range []string{
				".github/workflows/check.yml",
				".github/workflows/test.yml",
				".github/workflows/release.yml",
			} {
				if !workflowSet[requiredWF] {
					errs = append(errs, fmt.Sprintf("targets.%s: tier1 target must reference %q in ci_workflows", target, requiredWF))
				}
			}
		}

		if len(entry.Docs) == 0 {
			errs = append(errs, fmt.Sprintf("targets.%s: must reference at least one doc file", target))
		}
		for _, doc := range entry.Docs {
			if strings.TrimSpace(doc) == "" || !fileExists(doc) {
				errs = append(errs, fmt.Sprintf("targets.%s: doc %q does not exist", target, doc))
			}
		}

		// Cross-check platform-capabilities.yaml maturity and package.
		if capTarget, ok := platformCaps.Targets[target]; ok {
			if capTarget.Package != entry.Package {
				errs = append(errs, fmt.Sprintf("targets.%s: package %q disagrees with platform-capabilities.yaml package %q", target, entry.Package, capTarget.Package))
			}
			wantMaturity := "production"
			if entry.Tier == "experimental" {
				wantMaturity = "experimental"
			}
			if capTarget.Maturity != wantMaturity {
				errs = append(errs, fmt.Sprintf("targets.%s: tier %q contradicts platform-capabilities.yaml maturity %q (want %q)", target, entry.Tier, capTarget.Maturity, wantMaturity))
			}
		}

		// Cross-check accessibility-capabilities.yaml for Tier 1 targets.
		if a11yTarget, ok := a11yCaps.Targets[target]; ok && entry.Tier == "tier1" {
			if a11yTarget.CanvasNode.Overall == "unsupported" {
				errs = append(errs, fmt.Sprintf("targets.%s: tier1 target cannot have canvas_node.overall == unsupported in accessibility-capabilities.yaml", target))
			}
			if len(a11yTarget.Verification.AutomatedTests) == 0 {
				errs = append(errs, fmt.Sprintf("targets.%s: tier1 target must list automated accessibility tests in accessibility-capabilities.yaml", target))
			}
		}

		// Cross-check perf-budgets.yaml profiles.
		for _, profileID := range entry.PerfProfiles {
			prof, ok := perfBudgets.Profiles[profileID]
			if !ok {
				errs = append(errs, fmt.Sprintf("targets.%s: unknown perf_budgets profile %q", target, profileID))
				continue
			}
			if prof.OS != target {
				errs = append(errs, fmt.Sprintf("targets.%s: perf profile %q belongs to os %q", target, profileID, prof.OS))
			}
			if prev, dup := seenPerfProfiles[profileID]; dup {
				errs = append(errs, fmt.Sprintf("targets.%s: duplicate perf profile %q (already in %q)", target, profileID, prev))
				continue
			}
			seenPerfProfiles[profileID] = target
		}
	}
	for target := range manifest.Targets {
		if !expectedTargetSet[target] {
			errs = append(errs, fmt.Sprintf("targets: unknown target %q", target))
		}
	}

	var perfProfileIDs []string
	for id := range perfBudgets.Profiles {
		perfProfileIDs = append(perfProfileIDs, id)
	}
	slices.Sort(perfProfileIDs)
	for _, id := range perfProfileIDs {
		if _, ok := seenPerfProfiles[id]; !ok {
			errs = append(errs, fmt.Sprintf("perf-budgets.yaml profile %q (os %q) is not referenced by support-tiers.yaml", id, perfBudgets.Profiles[id].OS))
		}
	}

	// Verify feature areas and cross-check every public library package in api-stability.yaml.
	if len(manifest.Features) == 0 {
		errs = append(errs, "features: must declare at least one feature area")
	}
	var featureNames []string
	for name := range manifest.Features {
		featureNames = append(featureNames, name)
	}
	slices.Sort(featureNames)

	seenPackages := map[string]string{}
	for _, name := range featureNames {
		feat := manifest.Features[name]
		if !tierSet[feat.Tier] {
			errs = append(errs, fmt.Sprintf("features.%s: unknown tier %q", name, feat.Tier))
		} else {
			policy := manifest.Tiers[feat.Tier]
			if feat.BlocksRelease != policy.BlocksRelease {
				errs = append(errs, fmt.Sprintf("features.%s: blocks_release = %v disagrees with tiers.%s.blocks_release (%v)", name, feat.BlocksRelease, feat.Tier, policy.BlocksRelease))
			}
		}
		if feat.Tier == "experimental" && feat.BlocksRelease {
			errs = append(errs, fmt.Sprintf("features.%s: experimental features must declare blocks_release: false", name))
		}
		if feat.Tier == "tier1" && !feat.BlocksRelease {
			errs = append(errs, fmt.Sprintf("features.%s: tier1 features must declare blocks_release: true", name))
		}
		if strings.TrimSpace(feat.Owner) == "" {
			errs = append(errs, fmt.Sprintf("features.%s: owner must be non-empty", name))
		}
		switch feat.ModuleBoundary {
		case "core-repo", "extraction-candidate", "external-module":
		default:
			errs = append(errs, fmt.Sprintf("features.%s: unknown module_boundary %q (want core-repo, extraction-candidate, or external-module)", name, feat.ModuleBoundary))
		}
		if strings.TrimSpace(feat.CIGate) == "" {
			errs = append(errs, fmt.Sprintf("features.%s: ci_gate must be non-empty", name))
		}
		if strings.TrimSpace(feat.TestGate) == "" {
			errs = append(errs, fmt.Sprintf("features.%s: test_gate must be non-empty", name))
		}
		if strings.TrimSpace(feat.PerfGate) == "" {
			errs = append(errs, fmt.Sprintf("features.%s: perf_gate must be non-empty", name))
		}
		if strings.TrimSpace(feat.CompatGate) == "" {
			errs = append(errs, fmt.Sprintf("features.%s: compat_gate must be non-empty", name))
		}
		if strings.TrimSpace(feat.Notes) == "" {
			errs = append(errs, fmt.Sprintf("features.%s: notes must be non-empty", name))
		}
		if len(feat.CIWorkflows) == 0 {
			errs = append(errs, fmt.Sprintf("features.%s: must reference at least one CI workflow", name))
		}
		for _, wf := range feat.CIWorkflows {
			if strings.TrimSpace(wf) == "" || !fileExists(wf) {
				errs = append(errs, fmt.Sprintf("features.%s: workflow %q does not exist", name, wf))
			}
		}
		if len(feat.Docs) == 0 {
			errs = append(errs, fmt.Sprintf("features.%s: must reference at least one doc file", name))
		}
		for _, doc := range feat.Docs {
			if strings.TrimSpace(doc) == "" || !fileExists(doc) {
				errs = append(errs, fmt.Sprintf("features.%s: doc %q does not exist", name, doc))
			}
		}

		for _, pkg := range feat.Packages {
			apiTier, ok := apiStability.Packages[pkg]
			if !ok {
				errs = append(errs, fmt.Sprintf("features.%s: package %q is not listed in api-stability.yaml", name, pkg))
				continue
			}
			if prev, dup := seenPackages[pkg]; dup {
				errs = append(errs, fmt.Sprintf("features.%s: duplicate package %q (already in %q)", name, pkg, prev))
				continue
			}
			seenPackages[pkg] = name

			if (feat.Tier == "tier1" || feat.Tier == "tier2") && apiTier != "stable" {
				errs = append(errs, fmt.Sprintf("features.%s: %s feature owns package %q which is %q in api-stability.yaml (want stable)", name, feat.Tier, pkg, apiTier))
			}
			if feat.Tier == "experimental" && apiTier != "experimental" {
				errs = append(errs, fmt.Sprintf("features.%s: experimental feature cannot own stable package %q (api-stability.yaml says %q)", name, pkg, apiTier))
			}
		}
	}

	var apiPkgs []string
	for pkg := range apiStability.Packages {
		apiPkgs = append(apiPkgs, pkg)
	}
	slices.Sort(apiPkgs)
	for _, pkg := range apiPkgs {
		if _, ok := seenPackages[pkg]; !ok {
			errs = append(errs, fmt.Sprintf("public package %q from api-stability.yaml is not assigned to any feature area in support-tiers.yaml", pkg))
		}
	}

	// Verify external modules metadata and doc links.
	for i, mod := range manifest.ExternalModules {
		if strings.TrimSpace(mod.Repo) == "" {
			errs = append(errs, fmt.Sprintf("external_modules[%d]: repo must be non-empty", i))
		}
		if strings.TrimSpace(mod.Scope) == "" {
			errs = append(errs, fmt.Sprintf("external_modules[%d]: scope must be non-empty", i))
		}
		if strings.TrimSpace(mod.Rationale) == "" {
			errs = append(errs, fmt.Sprintf("external_modules[%d]: rationale must be non-empty", i))
		}
		if len(mod.Docs) == 0 {
			errs = append(errs, fmt.Sprintf("external_modules[%d]: must reference at least one doc file", i))
		}
		for _, doc := range mod.Docs {
			if strings.TrimSpace(doc) == "" || !fileExists(doc) {
				errs = append(errs, fmt.Sprintf("external_modules[%d]: doc %q does not exist", i, doc))
			}
		}
	}

	return errs
}
