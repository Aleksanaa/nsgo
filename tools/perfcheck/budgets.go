package main

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

const defaultBudgetsPath = "perf-budgets.yaml"

// BudgetManifest models perf-budgets.yaml.
type BudgetManifest struct {
	Version   int                     `yaml:"version"`
	Workloads map[string]WorkloadSpec `yaml:"workloads"`
	Profiles  map[string]ProfileSpec  `yaml:"profiles"`
	Budgets   []BudgetEntry           `yaml:"budgets"`
}

// WorkloadSpec defines one fixed benchmark workload.
type WorkloadSpec struct {
	Description     string   `yaml:"description"`
	Test            string   `yaml:"test"`
	Package         string   `yaml:"package"`
	Mark            string   `yaml:"mark"`
	Phases          []string `yaml:"phases,omitempty"`
	Dataset         string   `yaml:"dataset,omitempty"`
	DurationSeconds int      `yaml:"duration_seconds"`
	WarmupSeconds   int      `yaml:"warmup_seconds"`
	Comparators     []string `yaml:"comparators,omitempty"`
}

// ProfileSpec defines one hardware/OS/refresh-rate measurement profile.
type ProfileSpec struct {
	OS                string  `yaml:"os"`
	Arch              string  `yaml:"arch"`
	Backend           string  `yaml:"backend"`
	Build             string  `yaml:"build"`
	RefreshHz         float64 `yaml:"refresh_hz"`
	Viewport          string  `yaml:"viewport"`
	RealDevice        bool    `yaml:"real_device"`
	Environment       string  `yaml:"environment"`
	HardwareReference string  `yaml:"hardware_reference"`
}

// NominalPeriodMs returns the ideal frame interval (1000 / RefreshHz) in milliseconds.
func (p ProfileSpec) NominalPeriodMs() float64 {
	if p.RefreshHz <= 0 {
		return 0
	}
	return 1000.0 / p.RefreshHz
}

// BudgetEntry declares explicit regression thresholds for one (profile, workload) pair.
type BudgetEntry struct {
	Profile          string               `yaml:"profile"`
	Workload         string               `yaml:"workload"`
	BaselineStatus   string               `yaml:"baseline_status"`
	HistoricalNote   string               `yaml:"historical_note,omitempty"`
	FrameTimeMs      PercentileBudget     `yaml:"frame_time_ms"`
	FrameIntervalMs  IntervalBudget       `yaml:"frame_interval_ms"`
	DroppedFramesPct *float64             `yaml:"dropped_frames_pct,omitempty"`
	JankPct          *float64             `yaml:"jank_pct,omitempty"`
	InputToDisplayMs PercentileBudget     `yaml:"input_to_display_ms"`
	CPUPct           SubsystemCPUBudget   `yaml:"cpu_pct"`
	StageTimeMs      SubsystemStageBudget `yaml:"stage_time_ms"`
	RSSMB            *float64             `yaml:"rss_mb,omitempty"`
	GC               GCBudget             `yaml:"gc"`
	Commit           CommitBudget         `yaml:"commit"`
}

// PercentileBudget holds non-decreasing P50/P95/P99 ceilings in milliseconds.
type PercentileBudget struct {
	P50 *float64 `yaml:"p50,omitempty"`
	P95 *float64 `yaml:"p95,omitempty"`
	P99 *float64 `yaml:"p99,omitempty"`
}

// IntervalBudget holds frame interval percentile and pacing jitter ceilings in milliseconds.
type IntervalBudget struct {
	P50       *float64 `yaml:"p50,omitempty"`
	P95       *float64 `yaml:"p95,omitempty"`
	P99       *float64 `yaml:"p99,omitempty"`
	JitterP95 *float64 `yaml:"jitter_p95,omitempty"`
}

// SubsystemCPUBudget holds CPU usage ceilings (% of one core) by subsystem.
type SubsystemCPUBudget struct {
	Total        *float64 `yaml:"total,omitempty"`
	Engine       *float64 `yaml:"engine,omitempty"`
	IPC          *float64 `yaml:"ipc,omitempty"`
	NativeRender *float64 `yaml:"native_render,omitempty"`
	GPU          *float64 `yaml:"gpu,omitempty"`
	GoGC         *float64 `yaml:"go_gc,omitempty"`
}

// SubsystemStageBudget holds per-frame wall-time ceilings (ms) by subsystem.
type SubsystemStageBudget struct {
	Engine       *float64 `yaml:"engine,omitempty"`
	IPC          *float64 `yaml:"ipc,omitempty"`
	NativeRender *float64 `yaml:"native_render,omitempty"`
	GPU          *float64 `yaml:"gpu,omitempty"`
	GoGC         *float64 `yaml:"go_gc,omitempty"`
}

// GCBudget holds Go GC pause and frequency ceilings.
type GCBudget struct {
	PauseP95Ms   *float64 `yaml:"pause_p95_ms,omitempty"`
	PauseP99Ms   *float64 `yaml:"pause_p99_ms,omitempty"`
	CyclesPerSec *float64 `yaml:"cycles_per_sec,omitempty"`
}

// CommitBudget holds commit size ceilings.
type CommitBudget struct {
	ItemsMean *float64 `yaml:"items_mean,omitempty"`
	ItemsP95  *float64 `yaml:"items_p95,omitempty"`
	BytesMean *float64 `yaml:"bytes_mean,omitempty"`
}

var validOS = []string{"linux", "windows", "android", "darwin", "ios", "web"}
var validBaselineStatuses = []string{"pending_hardware_capture", "captured"}

func parseBudgets(data []byte) (*BudgetManifest, error) {
	var m BudgetManifest
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&m); err != nil {
		return nil, fmt.Errorf("parse perf budgets: %w", err)
	}
	if err := validateManifest(&m); err != nil {
		return nil, err
	}
	return &m, nil
}

func readBudgets(root, manifestPath string) (*BudgetManifest, error) {
	full := manifestPath
	if !filepath.IsAbs(full) {
		full = filepath.Join(root, filepath.FromSlash(manifestPath))
	}
	data, err := os.ReadFile(full)
	if err != nil {
		return nil, err
	}
	return parseBudgets(data)
}

func validateManifest(m *BudgetManifest) error {
	var errs []error
	if m.Version != 1 {
		errs = append(errs, fmt.Errorf("perf budgets version %d is not supported (want 1)", m.Version))
	}
	if len(m.Workloads) == 0 {
		errs = append(errs, errors.New("perf budgets declares no workloads"))
	}
	if len(m.Profiles) == 0 {
		errs = append(errs, errors.New("perf budgets declares no profiles"))
	}
	if len(m.Budgets) == 0 {
		errs = append(errs, errors.New("perf budgets declares no budget entries"))
	}

	for name, w := range m.Workloads {
		if strings.TrimSpace(name) == "" {
			errs = append(errs, errors.New("workload name must be non-empty"))
		}
		if strings.TrimSpace(w.Description) == "" {
			errs = append(errs, fmt.Errorf("workload %q: description is required", name))
		}
		if strings.TrimSpace(w.Test) == "" {
			errs = append(errs, fmt.Errorf("workload %q: test is required", name))
		}
		if strings.TrimSpace(w.Package) == "" {
			errs = append(errs, fmt.Errorf("workload %q: package is required", name))
		}
		if strings.TrimSpace(w.Mark) == "" {
			errs = append(errs, fmt.Errorf("workload %q: mark is required", name))
		}
		if w.DurationSeconds <= 0 {
			errs = append(errs, fmt.Errorf("workload %q: duration_seconds must be > 0", name))
		}
		if w.WarmupSeconds < 0 {
			errs = append(errs, fmt.Errorf("workload %q: warmup_seconds must be >= 0", name))
		}
	}

	osCovered := map[string]bool{}
	hasAndroid60Device := false
	hasAndroid120Device := false
	for name, p := range m.Profiles {
		if strings.TrimSpace(name) == "" {
			errs = append(errs, errors.New("profile name must be non-empty"))
		}
		if !slices.Contains(validOS, p.OS) {
			errs = append(errs, fmt.Errorf("profile %q: unknown os %q", name, p.OS))
		}
		if strings.TrimSpace(p.Arch) == "" {
			errs = append(errs, fmt.Errorf("profile %q: arch is required", name))
		}
		if strings.TrimSpace(p.Backend) == "" {
			errs = append(errs, fmt.Errorf("profile %q: backend is required", name))
		}
		if p.Build != "release" && p.Build != "debug" {
			errs = append(errs, fmt.Errorf("profile %q: build must be release or debug, got %q", name, p.Build))
		}
		if !validPositive(p.RefreshHz) || p.RefreshHz < 24 || p.RefreshHz > 1000 {
			errs = append(errs, fmt.Errorf("profile %q: refresh_hz %.2f out of valid range [24, 1000]", name, p.RefreshHz))
		}
		if strings.TrimSpace(p.Viewport) == "" {
			errs = append(errs, fmt.Errorf("profile %q: viewport is required", name))
		}
		if strings.TrimSpace(p.Environment) == "" {
			errs = append(errs, fmt.Errorf("profile %q: environment is required", name))
		}
		osCovered[p.OS] = true
		if p.OS == "android" && p.RealDevice {
			if math.Abs(p.RefreshHz-60) < 1 {
				hasAndroid60Device = true
			}
			if math.Abs(p.RefreshHz-120) < 1 {
				hasAndroid120Device = true
			}
		}
	}

	for _, requiredOS := range []string{"linux", "windows", "android"} {
		if !osCovered[requiredOS] {
			errs = append(errs, fmt.Errorf("perf budgets must include at least one %q profile", requiredOS))
		}
	}
	if !hasAndroid60Device || !hasAndroid120Device {
		errs = append(errs, errors.New("perf budgets must include real-device Android 60 Hz and 120 Hz profiles"))
	}

	seen := map[string]bool{}
	for i, b := range m.Budgets {
		prefix := fmt.Sprintf("budgets[%d] (%s/%s)", i, b.Profile, b.Workload)
		prof, okP := m.Profiles[b.Profile]
		if !okP {
			errs = append(errs, fmt.Errorf("%s: unknown profile %q", prefix, b.Profile))
		}
		if _, okW := m.Workloads[b.Workload]; !okW {
			errs = append(errs, fmt.Errorf("%s: unknown workload %q", prefix, b.Workload))
		}
		key := b.Profile + "/" + b.Workload
		if seen[key] {
			errs = append(errs, fmt.Errorf("%s: duplicate budget entry", prefix))
		}
		seen[key] = true

		if !slices.Contains(validBaselineStatuses, b.BaselineStatus) {
			errs = append(errs, fmt.Errorf("%s: invalid baseline_status %q", prefix, b.BaselineStatus))
		}

		errs = append(errs, validatePercentiles(prefix+".frame_time_ms", b.FrameTimeMs)...)
		errs = append(errs, validatePercentiles(prefix+".frame_interval_ms", PercentileBudget{
			P50: b.FrameIntervalMs.P50, P95: b.FrameIntervalMs.P95, P99: b.FrameIntervalMs.P99,
		})...)
		if okP && b.FrameIntervalMs.P50 != nil && *b.FrameIntervalMs.P50 < prof.NominalPeriodMs()*0.95 {
			errs = append(errs, fmt.Errorf("%s.frame_interval_ms.p50 (%.2f ms) is below nominal refresh period (%.2f ms)",
				prefix, *b.FrameIntervalMs.P50, prof.NominalPeriodMs()))
		}
		if err := validateOptionalNonNeg(prefix+".frame_interval_ms.jitter_p95", b.FrameIntervalMs.JitterP95); err != nil {
			errs = append(errs, err)
		}
		if err := validateOptionalPct(prefix+".dropped_frames_pct", b.DroppedFramesPct); err != nil {
			errs = append(errs, err)
		}
		if err := validateOptionalPct(prefix+".jank_pct", b.JankPct); err != nil {
			errs = append(errs, err)
		}
		errs = append(errs, validatePercentiles(prefix+".input_to_display_ms", b.InputToDisplayMs)...)

		for name, val := range map[string]*float64{
			"cpu_pct.total":         b.CPUPct.Total,
			"cpu_pct.engine":        b.CPUPct.Engine,
			"cpu_pct.ipc":           b.CPUPct.IPC,
			"cpu_pct.native_render": b.CPUPct.NativeRender,
			"cpu_pct.gpu":           b.CPUPct.GPU,
			"cpu_pct.go_gc":         b.CPUPct.GoGC,
			"stage_time_ms.engine":  b.StageTimeMs.Engine,
			"stage_time_ms.ipc":     b.StageTimeMs.IPC,
			"stage_time_ms.native":  b.StageTimeMs.NativeRender,
			"stage_time_ms.gpu":     b.StageTimeMs.GPU,
			"stage_time_ms.go_gc":   b.StageTimeMs.GoGC,
			"rss_mb":                b.RSSMB,
			"gc.pause_p95_ms":       b.GC.PauseP95Ms,
			"gc.pause_p99_ms":       b.GC.PauseP99Ms,
			"gc.cycles_per_sec":     b.GC.CyclesPerSec,
			"commit.items_mean":     b.Commit.ItemsMean,
			"commit.items_p95":      b.Commit.ItemsP95,
			"commit.bytes_mean":     b.Commit.BytesMean,
		} {
			if err := validateOptionalNonNeg(prefix+"."+name, val); err != nil {
				errs = append(errs, err)
			}
		}
		if b.GC.PauseP95Ms != nil && b.GC.PauseP99Ms != nil && *b.GC.PauseP95Ms > *b.GC.PauseP99Ms {
			errs = append(errs, fmt.Errorf("%s.gc: pause_p95_ms (%.2f) > pause_p99_ms (%.2f)", prefix, *b.GC.PauseP95Ms, *b.GC.PauseP99Ms))
		}
		if b.Commit.ItemsMean != nil && b.Commit.ItemsP95 != nil && *b.Commit.ItemsMean > *b.Commit.ItemsP95 {
			errs = append(errs, fmt.Errorf("%s.commit: items_mean (%.2f) > items_p95 (%.2f)", prefix, *b.Commit.ItemsMean, *b.Commit.ItemsP95))
		}
	}

	return errors.Join(errs...)
}

func (m *BudgetManifest) FindBudget(profile, workload string) (*BudgetEntry, bool) {
	for i := range m.Budgets {
		if m.Budgets[i].Profile == profile && m.Budgets[i].Workload == workload {
			return &m.Budgets[i], true
		}
	}
	return nil, false
}

func validPositive(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0) && v > 0
}

func validateOptionalNonNeg(name string, v *float64) error {
	if v == nil {
		return nil
	}
	if math.IsNaN(*v) || math.IsInf(*v, 0) || *v < 0 {
		return fmt.Errorf("%s must be finite and >= 0, got %v", name, *v)
	}
	return nil
}

func validateOptionalPct(name string, v *float64) error {
	if v == nil {
		return nil
	}
	if math.IsNaN(*v) || math.IsInf(*v, 0) || *v < 0 || *v > 100 {
		return fmt.Errorf("%s must be in [0, 100], got %v", name, *v)
	}
	return nil
}

func validatePercentiles(name string, p PercentileBudget) []error {
	var errs []error
	for k, v := range map[string]*float64{"p50": p.P50, "p95": p.P95, "p99": p.P99} {
		if err := validateOptionalNonNeg(name+"."+k, v); err != nil {
			errs = append(errs, err)
		}
	}
	if p.P50 != nil && p.P95 != nil && *p.P50 > *p.P95 {
		errs = append(errs, fmt.Errorf("%s: p50 (%.2f) > p95 (%.2f)", name, *p.P50, *p.P95))
	}
	if p.P95 != nil && p.P99 != nil && *p.P95 > *p.P99 {
		errs = append(errs, fmt.Errorf("%s: p95 (%.2f) > p99 (%.2f)", name, *p.P95, *p.P99))
	}
	if p.P50 != nil && p.P99 != nil && *p.P50 > *p.P99 {
		errs = append(errs, fmt.Errorf("%s: p50 (%.2f) > p99 (%.2f)", name, *p.P50, *p.P99))
	}
	return errs
}
