package main

import (
	"fmt"
	"math"
	"slices"
	"time"
)

// MergeAndroidReports combines an authoritative Android display/compositor
// trace report (Perfetto FrameTimeline or dumpsys gfxinfo framestats) with an
// nsgo test -fps report captured during the same run into one normalized
// android-combined Report.
//
// Display frame pacing (frame_time_ms, frame_interval_ms, dropped_frames_pct,
// jank_pct, input_to_display_ms, native_render, gpu) is taken from traceRep,
// while Go engine stage time, pipe IPC latency (batch hop + text RPC), Go GC,
// commit sizes, RSS, and CPU attribution are merged from nsgoRep. Per-phase
// breakdowns (e.g. fling-down, reversal, fling-up) are merged across both.
func MergeAndroidReports(traceRep, nsgoRep *Report) (*Report, error) {
	if traceRep == nil {
		return nil, fmt.Errorf("trace report is required")
	}
	if nsgoRep == nil {
		return nil, fmt.Errorf("nsgo-fps report is required")
	}
	if err := validateReport(traceRep); err != nil {
		return nil, fmt.Errorf("invalid trace report: %w", err)
	}
	if err := validateReport(nsgoRep); err != nil {
		return nil, fmt.Errorf("invalid nsgo report: %w", err)
	}
	if traceRep.Profile != nsgoRep.Profile {
		return nil, fmt.Errorf("cannot merge mismatched profiles: trace=%q nsgo=%q", traceRep.Profile, nsgoRep.Profile)
	}
	if traceRep.Workload != nsgoRep.Workload {
		return nil, fmt.Errorf("cannot merge mismatched workloads: trace=%q nsgo=%q", traceRep.Workload, nsgoRep.Workload)
	}
	hzTol := math.Max(1.0, traceRep.RefreshHz*0.02)
	if math.Abs(traceRep.RefreshHz-nsgoRep.RefreshHz) > hzTol {
		return nil, fmt.Errorf("cannot merge mismatched refresh rates: trace=%.2fHz nsgo=%.2fHz", traceRep.RefreshHz, nsgoRep.RefreshHz)
	}

	merged := &Report{
		Schema:        reportSchemaVersion,
		GeneratedAt:   time.Now().UTC().Format(time.RFC3339),
		Profile:       traceRep.Profile,
		Workload:      traceRep.Workload,
		RefreshHz:     traceRep.RefreshHz,
		SourceFormat:  "android-combined",
		Comparator:    firstNonEmpty(traceRep.Comparator, nsgoRep.Comparator),
		Hardware:      firstNonEmpty(traceRep.Hardware, nsgoRep.Hardware),
		Build:         firstNonEmpty(traceRep.Build, nsgoRep.Build),
		SampleCount:   traceRep.SampleCount,
		Partial:       traceRep.Partial || nsgoRep.Partial,
		PartialReason: firstNonEmpty(traceRep.PartialReason, nsgoRep.PartialReason),
		Metrics:       mergeMetrics(traceRep.Metrics, nsgoRep.Metrics),
	}

	merged.Notes = append(merged.Notes,
		fmt.Sprintf("merged display pacing from %s (%d samples) with engine/IPC telemetry from %s (%d samples)",
			firstNonEmpty(traceRep.SourceFormat, "trace"), traceRep.SampleCount,
			firstNonEmpty(nsgoRep.SourceFormat, "nsgo-fps"), nsgoRep.SampleCount))
	merged.Notes = append(merged.Notes, traceRep.Notes...)
	merged.Notes = append(merged.Notes, nsgoRep.Notes...)

	if len(traceRep.Phases) > 0 || len(nsgoRep.Phases) > 0 {
		phaseNames := map[string]bool{}
		for name := range traceRep.Phases {
			phaseNames[name] = true
		}
		for name := range nsgoRep.Phases {
			phaseNames[name] = true
		}
		names := make([]string, 0, len(phaseNames))
		for name := range phaseNames {
			names = append(names, name)
		}
		slices.Sort(names)

		merged.Phases = make(map[string]ReportMetrics, len(names))
		for _, name := range names {
			tm, hasTrace := traceRep.Phases[name]
			nm, hasNSGo := nsgoRep.Phases[name]
			switch {
			case hasTrace && hasNSGo:
				merged.Phases[name] = mergeMetrics(tm, nm)
			case hasTrace:
				merged.Phases[name] = tm
			default:
				merged.Phases[name] = nm
			}
		}
	}

	return merged, nil
}

func mergeMetrics(trace, nsgo ReportMetrics) ReportMetrics {
	out := trace
	if out.FrameCount == 0 {
		out.FrameCount = nsgo.FrameCount
	}
	if out.FPS == nil {
		out.FPS = clonePtr(nsgo.FPS)
	}
	out.FrameTimeMs = mergePercentiles(trace.FrameTimeMs, nsgo.FrameTimeMs)
	out.FrameIntervalMs = mergeIntervals(trace.FrameIntervalMs, nsgo.FrameIntervalMs)
	if out.DroppedFramesPct == nil {
		out.DroppedFramesPct = clonePtr(nsgo.DroppedFramesPct)
	}
	out.InputToDisplayMs = mergePercentiles(trace.InputToDisplayMs, nsgo.InputToDisplayMs)

	// Subsystem stages: keep Java UI & GPU from trace; take Go engine, pipe IPC, and GC from nsgo-fps.
	out.StageTimeMs = SubsystemStageMs{
		Engine:       preferPtr(nsgo.StageTimeMs.Engine, trace.StageTimeMs.Engine),
		IPC:          preferPtr(nsgo.StageTimeMs.IPC, trace.StageTimeMs.IPC),
		NativeRender: preferPtr(trace.StageTimeMs.NativeRender, nsgo.StageTimeMs.NativeRender),
		GPU:          preferPtr(trace.StageTimeMs.GPU, nsgo.StageTimeMs.GPU),
		GoGC:         preferPtr(nsgo.StageTimeMs.GoGC, trace.StageTimeMs.GoGC),
	}

	// CPU attribution: trace may carry full process/GPU breakdown; fill total/engine from nsgo-fps.
	out.CPUPct = SubsystemCPUMetrics{
		Total:        preferPtr(trace.CPUPct.Total, nsgo.CPUPct.Total),
		Engine:       preferPtr(nsgo.CPUPct.Engine, trace.CPUPct.Engine),
		IPC:          preferPtr(trace.CPUPct.IPC, nsgo.CPUPct.IPC),
		NativeRender: preferPtr(trace.CPUPct.NativeRender, nsgo.CPUPct.NativeRender),
		GPU:          preferPtr(trace.CPUPct.GPU, nsgo.CPUPct.GPU),
		GoGC:         preferPtr(trace.CPUPct.GoGC, nsgo.CPUPct.GoGC),
	}

	out.RSSMB = preferPtr(trace.RSSMB, nsgo.RSSMB)
	out.GC = GCMetrics{
		PauseP50Ms:   preferPtr(nsgo.GC.PauseP50Ms, trace.GC.PauseP50Ms),
		PauseP95Ms:   preferPtr(nsgo.GC.PauseP95Ms, trace.GC.PauseP95Ms),
		PauseP99Ms:   preferPtr(nsgo.GC.PauseP99Ms, trace.GC.PauseP99Ms),
		CyclesPerSec: preferPtr(nsgo.GC.CyclesPerSec, trace.GC.CyclesPerSec),
	}
	out.Commit = CommitMetrics{
		PerSec:    preferPtr(nsgo.Commit.PerSec, trace.Commit.PerSec),
		ItemsMean: preferPtr(nsgo.Commit.ItemsMean, trace.Commit.ItemsMean),
		ItemsP95:  preferPtr(nsgo.Commit.ItemsP95, trace.Commit.ItemsP95),
		BytesMean: preferPtr(nsgo.Commit.BytesMean, trace.Commit.BytesMean),
	}
	return out
}

func mergePercentiles(primary, fallback PercentileMetrics) PercentileMetrics {
	return PercentileMetrics{
		Mean: preferPtr(primary.Mean, fallback.Mean),
		P50:  preferPtr(primary.P50, fallback.P50),
		P95:  preferPtr(primary.P95, fallback.P95),
		P99:  preferPtr(primary.P99, fallback.P99),
		Max:  preferPtr(primary.Max, fallback.Max),
	}
}

func mergeIntervals(primary, fallback IntervalMetrics) IntervalMetrics {
	return IntervalMetrics{
		Mean:      preferPtr(primary.Mean, fallback.Mean),
		P50:       preferPtr(primary.P50, fallback.P50),
		P95:       preferPtr(primary.P95, fallback.P95),
		P99:       preferPtr(primary.P99, fallback.P99),
		Max:       preferPtr(primary.Max, fallback.Max),
		JitterP95: preferPtr(primary.JitterP95, fallback.JitterP95),
		JitterP99: preferPtr(primary.JitterP99, fallback.JitterP99),
	}
}

func preferPtr(primary, fallback *float64) *float64 {
	if primary != nil {
		return clonePtr(primary)
	}
	return clonePtr(fallback)
}

func clonePtr(p *float64) *float64 {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

func firstNonEmpty(values ...string) string {
	for _, s := range values {
		if s != "" {
			return s
		}
	}
	return ""
}
