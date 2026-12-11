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

type accessibilityCapabilitiesManifest struct {
	Version  int                                   `yaml:"version"`
	Contract accessibilityContractSpec             `yaml:"contract"`
	Targets  map[string]accessibilityTargetProfile `yaml:"targets"`
}

type accessibilityContractSpec struct {
	StandardItems    []string `yaml:"standard_items"`
	CanvasActions    []string `yaml:"canvas_actions"`
	CanvasNodeFields []string `yaml:"canvas_node_fields"`
}

type accessibilityTargetProfile struct {
	AssistiveTechnology string                            `yaml:"assistive_technology"`
	StandardViews       accessibilityStandardViewsProfile `yaml:"standard_views"`
	CanvasNode          accessibilityCanvasNodeProfile    `yaml:"canvas_node"`
	Verification        accessibilityVerificationProfile  `yaml:"verification"`
}

type accessibilityStandardViewsProfile struct {
	RolesLabelsHints            capabilityTargetStatus `yaml:"roles_labels_hints"`
	ValuesAndStates             capabilityTargetStatus `yaml:"values_and_states"`
	FocusAndTraversal           capabilityTargetStatus `yaml:"focus_and_traversal"`
	Actions                     capabilityTargetStatus `yaml:"actions"`
	LiveRegionsAndAnnouncements capabilityTargetStatus `yaml:"live_regions_and_announcements"`
}

type accessibilityCanvasNodeProfile struct {
	Overall            string `yaml:"overall"`
	FocusTraversal     string `yaml:"focus_traversal"`
	NameValueRoleState string `yaml:"name_value_role_state"`
	Actions            string `yaml:"actions"`
	LiveRegions        string `yaml:"live_regions"`
	GeometryUpdates    string `yaml:"geometry_updates"`
	Notes              string `yaml:"notes"`
	DegradedBehavior   string `yaml:"degraded_behavior"`
}

type accessibilityVerificationProfile struct {
	AutomatedTests   []string                         `yaml:"automated_tests"`
	RealScreenReader accessibilityScreenReaderVerdict `yaml:"real_screen_reader"`
}

type accessibilityScreenReaderVerdict struct {
	ScreenReader string `yaml:"screen_reader"`
	Status       string `yaml:"status"`
	VerifiedOn   string `yaml:"verified_on"`
	Notes        string `yaml:"notes"`
}

// TestAccessibilityCapabilitiesMatrix verifies accessibility-capabilities.yaml
// against internal/driver/{accessibility,canvas,mount}.go and the canonical
// 12-target list so every accessibility contract surface, CanvasNode capability,
// degraded behavior, automated test path, and real screen-reader verification
// state remains synchronized with code.
func TestAccessibilityCapabilitiesMatrix(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(moduleRoot, "accessibility-capabilities.yaml"))
	if err != nil {
		t.Fatalf("read accessibility-capabilities.yaml: %v", err)
	}
	manifest, err := parseAccessibilityCapabilities(data)
	if err != nil {
		t.Fatalf("parse accessibility-capabilities.yaml: %v", err)
	}

	canvasActions := parseDriverTypedConsts(t, filepath.Join(moduleRoot, "internal", "driver", "accessibility.go"), "CanvasAction")
	canvasNodeFields := parseStructFields(t, filepath.Join(moduleRoot, "internal", "driver", "canvas.go"), "CanvasNode")
	_, driverItemKinds := parseDriverMountKinds(t, filepath.Join(moduleRoot, "internal", "driver", "mount.go"))
	if len(canvasActions) == 0 {
		t.Fatal("parsed 0 CanvasAction constants from internal/driver/accessibility.go")
	}
	if len(canvasNodeFields) == 0 {
		t.Fatal("parsed 0 CanvasNode fields from internal/driver/canvas.go")
	}

	errs := validateAccessibilityCapabilities(
		manifest,
		canonicalCapabilityTargets,
		canvasActions,
		canvasNodeFields,
		driverItemKinds,
		func(relPath string) bool {
			info, err := os.Stat(filepath.Join(moduleRoot, filepath.FromSlash(relPath)))
			return err == nil && !info.IsDir()
		},
	)
	for _, msg := range errs {
		t.Error(msg)
	}
}

func TestValidateAccessibilityCapabilitiesRejectsGaps(t *testing.T) {
	baseManifest := func() accessibilityCapabilitiesManifest {
		targets := map[string]accessibilityTargetProfile{}
		for _, target := range canonicalCapabilityTargets {
			targets[target] = accessibilityTargetProfile{
				AssistiveTechnology: "Native AT",
				StandardViews: accessibilityStandardViewsProfile{
					RolesLabelsHints:            capabilityTargetStatus{Status: "supported"},
					ValuesAndStates:             capabilityTargetStatus{Status: "supported"},
					FocusAndTraversal:           capabilityTargetStatus{Status: "supported"},
					Actions:                     capabilityTargetStatus{Status: "supported"},
					LiveRegionsAndAnnouncements: capabilityTargetStatus{Status: "supported"},
				},
				CanvasNode: accessibilityCanvasNodeProfile{
					Overall:            "supported",
					FocusTraversal:     "supported",
					NameValueRoleState: "supported",
					Actions:            "supported",
					LiveRegions:        "supported",
					GeometryUpdates:    "supported",
					Notes:              "Supported natively.",
				},
				Verification: accessibilityVerificationProfile{
					AutomatedTests: []string{"nsgotest/a11y_contract_test.go"},
					RealScreenReader: accessibilityScreenReaderVerdict{
						ScreenReader: "ScreenReader",
						Status:       "pending",
						Notes:        "Manual hardware acceptance pending.",
					},
				},
			}
		}
		return accessibilityCapabilitiesManifest{
			Version: 1,
			Contract: accessibilityContractSpec{
				StandardItems:    []string{"ItemAnnounce", "ItemAccessibilityLabel", "ItemAccessibilityFocus"},
				CanvasActions:    []string{"CanvasActionActivate", "CanvasActionDismiss"},
				CanvasNodeFields: []string{"ID", "Label"},
			},
			Targets: targets,
		}
	}

	actions := map[string]bool{"CanvasActionActivate": true, "CanvasActionDismiss": true}
	fields := map[string]bool{"ID": true, "Label": true}
	items := map[string]bool{"ItemAnnounce": true, "ItemAccessibilityLabel": true, "ItemAccessibilityFocus": true}
	alwaysFile := func(string) bool { return true }

	if errs := validateAccessibilityCapabilities(baseManifest(), canonicalCapabilityTargets, actions, fields, items, alwaysFile); len(errs) != 0 {
		t.Fatalf("valid fixture failed validation: %v", errs)
	}

	t.Run("missing_target", func(t *testing.T) {
		m := baseManifest()
		delete(m.Targets, "watchos")
		errs := validateAccessibilityCapabilities(m, canonicalCapabilityTargets, actions, fields, items, alwaysFile)
		assertContainsError(t, errs, `missing canonical target "watchos"`)
	})

	t.Run("missing_canvas_action", func(t *testing.T) {
		m := baseManifest()
		m.Contract.CanvasActions = []string{"CanvasActionActivate"}
		errs := validateAccessibilityCapabilities(m, canonicalCapabilityTargets, actions, fields, items, alwaysFile)
		assertContainsError(t, errs, `driver.CanvasAction "CanvasActionDismiss"`)
	})

	t.Run("missing_canvas_node_field", func(t *testing.T) {
		m := baseManifest()
		m.Contract.CanvasNodeFields = []string{"ID"}
		errs := validateAccessibilityCapabilities(m, canonicalCapabilityTargets, actions, fields, items, alwaysFile)
		assertContainsError(t, errs, `driver.CanvasNode field "Label"`)
	})

	t.Run("unsupported_canvas_node_requires_degraded_behavior", func(t *testing.T) {
		m := baseManifest()
		p := m.Targets["watchos"]
		p.CanvasNode = accessibilityCanvasNodeProfile{
			Overall:            "unsupported",
			FocusTraversal:     "unsupported",
			NameValueRoleState: "unsupported",
			Actions:            "unsupported",
			LiveRegions:        "unsupported",
			GeometryUpdates:    "unsupported",
			Notes:              "Not exposed.",
		}
		m.Targets["watchos"] = p
		errs := validateAccessibilityCapabilities(m, canonicalCapabilityTargets, actions, fields, items, alwaysFile)
		assertContainsError(t, errs, "must declare non-empty degraded_behavior")
	})

	t.Run("unsupported_overall_cannot_have_supported_subcapability", func(t *testing.T) {
		m := baseManifest()
		p := m.Targets["harmonyos"]
		p.CanvasNode = accessibilityCanvasNodeProfile{
			Overall:            "unsupported",
			FocusTraversal:     "supported",
			NameValueRoleState: "unsupported",
			Actions:            "unsupported",
			LiveRegions:        "unsupported",
			GeometryUpdates:    "unsupported",
			Notes:              "Not exposed.",
			DegradedBehavior:   "Ignored cleanly.",
		}
		m.Targets["harmonyos"] = p
		errs := validateAccessibilityCapabilities(m, canonicalCapabilityTargets, actions, fields, items, alwaysFile)
		assertContainsError(t, errs, "cannot mark focus_traversal as supported when overall is unsupported")
	})

	t.Run("verified_screen_reader_requires_verified_on", func(t *testing.T) {
		m := baseManifest()
		p := m.Targets["macos"]
		p.Verification.RealScreenReader.Status = "verified"
		m.Targets["macos"] = p
		errs := validateAccessibilityCapabilities(m, canonicalCapabilityTargets, actions, fields, items, alwaysFile)
		assertContainsError(t, errs, "verified_on must be non-empty")
	})

	t.Run("missing_automated_test_file", func(t *testing.T) {
		m := baseManifest()
		errs := validateAccessibilityCapabilities(m, canonicalCapabilityTargets, actions, fields, items, func(string) bool { return false })
		assertContainsError(t, errs, "does not exist")
	})
}

func parseAccessibilityCapabilities(data []byte) (accessibilityCapabilitiesManifest, error) {
	var manifest accessibilityCapabilitiesManifest
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&manifest); err != nil {
		return manifest, err
	}
	return manifest, nil
}

func parseDriverTypedConsts(t *testing.T, path, typeName string) map[string]bool {
	t.Helper()
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, nil, 0)
	if err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}
	out := map[string]bool{}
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
			if currentType == typeName {
				for _, name := range vs.Names {
					if name.Name != "_" {
						out[name.Name] = true
					}
				}
			}
		}
	}
	return out
}

func parseStructFields(t *testing.T, path, structName string) map[string]bool {
	t.Helper()
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, nil, 0)
	if err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}
	out := map[string]bool{}
	for _, decl := range file.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.TYPE {
			continue
		}
		for _, spec := range gd.Specs {
			ts, ok := spec.(*ast.TypeSpec)
			if !ok || ts.Name.Name != structName {
				continue
			}
			st, ok := ts.Type.(*ast.StructType)
			if !ok {
				continue
			}
			for _, field := range st.Fields.List {
				for _, name := range field.Names {
					if name.IsExported() {
						out[name.Name] = true
					}
				}
			}
		}
	}
	return out
}

func validateAccessibilityCapabilities(
	manifest accessibilityCapabilitiesManifest,
	expectedTargets []string,
	driverCanvasActions, driverCanvasNodeFields, driverItemKinds map[string]bool,
	fileExists func(string) bool,
) []string {
	var errs []string
	if manifest.Version != 1 {
		errs = append(errs, fmt.Sprintf("accessibility-capabilities.yaml version = %d, want 1", manifest.Version))
	}

	// Validate contract.standard_items against driver.ItemKind.
	if len(manifest.Contract.StandardItems) == 0 {
		errs = append(errs, "contract.standard_items: must list accessibility driver.ItemKind constants")
	}
	seenStd := map[string]bool{}
	for _, item := range manifest.Contract.StandardItems {
		if !driverItemKinds[item] {
			errs = append(errs, fmt.Sprintf("contract.standard_items: unknown ItemKind %q", item))
		}
		if seenStd[item] {
			errs = append(errs, fmt.Sprintf("contract.standard_items: duplicate ItemKind %q", item))
		}
		seenStd[item] = true
	}

	// Validate contract.canvas_actions matches driver.CanvasAction constants 1:1.
	seenActions := map[string]bool{}
	for _, act := range manifest.Contract.CanvasActions {
		if !driverCanvasActions[act] {
			errs = append(errs, fmt.Sprintf("contract.canvas_actions: unknown CanvasAction %q", act))
		}
		if seenActions[act] {
			errs = append(errs, fmt.Sprintf("contract.canvas_actions: duplicate CanvasAction %q", act))
		}
		seenActions[act] = true
	}
	var missingActions []string
	for act := range driverCanvasActions {
		if !seenActions[act] {
			missingActions = append(missingActions, act)
		}
	}
	slices.Sort(missingActions)
	for _, act := range missingActions {
		errs = append(errs, fmt.Sprintf("driver.CanvasAction %q is missing from accessibility-capabilities.yaml", act))
	}

	// Validate contract.canvas_node_fields matches exported driver.CanvasNode fields 1:1.
	seenFields := map[string]bool{}
	for _, field := range manifest.Contract.CanvasNodeFields {
		if !driverCanvasNodeFields[field] {
			errs = append(errs, fmt.Sprintf("contract.canvas_node_fields: unknown CanvasNode field %q", field))
		}
		if seenFields[field] {
			errs = append(errs, fmt.Sprintf("contract.canvas_node_fields: duplicate CanvasNode field %q", field))
		}
		seenFields[field] = true
	}
	var missingFields []string
	for field := range driverCanvasNodeFields {
		if !seenFields[field] {
			missingFields = append(missingFields, field)
		}
	}
	slices.Sort(missingFields)
	for _, field := range missingFields {
		errs = append(errs, fmt.Sprintf("driver.CanvasNode field %q is missing from accessibility-capabilities.yaml", field))
	}

	// Validate every canonical target.
	expectedSet := map[string]bool{}
	for _, target := range expectedTargets {
		expectedSet[target] = true
		p, ok := manifest.Targets[target]
		if !ok {
			errs = append(errs, fmt.Sprintf("targets: missing canonical target %q", target))
			continue
		}
		if strings.TrimSpace(p.AssistiveTechnology) == "" {
			errs = append(errs, fmt.Sprintf("targets.%s: assistive_technology must be non-empty", target))
		}

		// Standard view capability cells.
		stdCells := []struct {
			name string
			cell capabilityTargetStatus
		}{
			{"roles_labels_hints", p.StandardViews.RolesLabelsHints},
			{"values_and_states", p.StandardViews.ValuesAndStates},
			{"focus_and_traversal", p.StandardViews.FocusAndTraversal},
			{"actions", p.StandardViews.Actions},
			{"live_regions_and_announcements", p.StandardViews.LiveRegionsAndAnnouncements},
		}
		for _, c := range stdCells {
			errs = append(errs, validateStatusCell(fmt.Sprintf("targets.%s.standard_views.%s", target, c.name), c.cell)...)
		}

		// CanvasNode capability cells.
		cn := p.CanvasNode
		errs = append(errs, validateCanvasNodeProfile(target, cn)...)

		// Verification section.
		if len(p.Verification.AutomatedTests) == 0 {
			errs = append(errs, fmt.Sprintf("targets.%s.verification.automated_tests: must list at least one test file", target))
		}
		for _, testPath := range p.Verification.AutomatedTests {
			if strings.TrimSpace(testPath) == "" || !fileExists(testPath) {
				errs = append(errs, fmt.Sprintf("targets.%s.verification.automated_tests: file %q does not exist", target, testPath))
			}
		}
		sr := p.Verification.RealScreenReader
		if strings.TrimSpace(sr.ScreenReader) == "" {
			errs = append(errs, fmt.Sprintf("targets.%s.verification.real_screen_reader: screen_reader must be non-empty", target))
		}
		switch sr.Status {
		case "verified":
			if strings.TrimSpace(sr.VerifiedOn) == "" {
				errs = append(errs, fmt.Sprintf("targets.%s.verification.real_screen_reader: verified_on must be non-empty when status is verified", target))
			}
		case "pending", "not_applicable":
		default:
			errs = append(errs, fmt.Sprintf("targets.%s.verification.real_screen_reader: unknown status %q (want verified, pending, or not_applicable)", target, sr.Status))
		}
		if strings.TrimSpace(sr.Notes) == "" {
			errs = append(errs, fmt.Sprintf("targets.%s.verification.real_screen_reader: notes must be non-empty", target))
		}
	}
	for target := range manifest.Targets {
		if !expectedSet[target] {
			errs = append(errs, fmt.Sprintf("targets: unknown target %q", target))
		}
	}

	return errs
}

func validateStatusCell(path string, cell capabilityTargetStatus) []string {
	var errs []string
	switch cell.Status {
	case "supported":
	case "partial":
		if strings.TrimSpace(cell.Notes) == "" {
			errs = append(errs, fmt.Sprintf("%s: partial entry must declare non-empty notes", path))
		}
	case "fallback", "unsupported":
		if strings.TrimSpace(cell.Notes) == "" {
			errs = append(errs, fmt.Sprintf("%s: %s entry must declare non-empty notes", path, cell.Status))
		}
		if strings.TrimSpace(cell.Fallback) == "" {
			errs = append(errs, fmt.Sprintf("%s: %s entry must declare non-empty fallback", path, cell.Status))
		}
	default:
		errs = append(errs, fmt.Sprintf("%s: unknown status %q (want supported, partial, fallback, or unsupported)", path, cell.Status))
	}
	return errs
}

func validateCanvasNodeProfile(target string, cn accessibilityCanvasNodeProfile) []string {
	var errs []string
	prefix := fmt.Sprintf("targets.%s.canvas_node", target)
	if !validA11yStatus(cn.Overall) {
		errs = append(errs, fmt.Sprintf("%s.overall: unknown status %q", prefix, cn.Overall))
	}
	sub := []struct {
		name   string
		status string
	}{
		{"focus_traversal", cn.FocusTraversal},
		{"name_value_role_state", cn.NameValueRoleState},
		{"actions", cn.Actions},
		{"live_regions", cn.LiveRegions},
		{"geometry_updates", cn.GeometryUpdates},
	}
	for _, s := range sub {
		if !validA11yStatus(s.status) {
			errs = append(errs, fmt.Sprintf("%s.%s: unknown status %q", prefix, s.name, s.status))
			continue
		}
		if cn.Overall == "unsupported" && s.status == "supported" {
			errs = append(errs, fmt.Sprintf("%s: cannot mark %s as supported when overall is unsupported", prefix, s.name))
		}
	}
	if strings.TrimSpace(cn.Notes) == "" {
		errs = append(errs, fmt.Sprintf("%s: notes must be non-empty", prefix))
	}
	if cn.Overall != "supported" && strings.TrimSpace(cn.DegradedBehavior) == "" {
		errs = append(errs, fmt.Sprintf("%s: %s entry must declare non-empty degraded_behavior", prefix, cn.Overall))
	}
	return errs
}

func validA11yStatus(status string) bool {
	switch status {
	case "supported", "partial", "fallback", "unsupported":
		return true
	}
	return false
}
