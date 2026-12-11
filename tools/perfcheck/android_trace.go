package main

import (
	"bufio"
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
)

const maxFrameIntervalPauseMs = 200.0

type gfxInfoSection struct {
	label       string
	hasVis      bool
	visible     bool
	frameMs     []float64
	intervalsMs []float64
	inputLatMs  []float64
	nativeMs    []float64
	gpuMs       []float64
	dropCount   int
	jankCount   int
}

// ingestAndroidGfxInfo parses `adb shell dumpsys gfxinfo <pkg> framestats`
// output (containing one or more ---PROFILEDATA--- CSV sections) into a Report.
// Multiple ---PROFILEDATA--- sections are kept separate and never merged into
// one interval series; the primary visible surface with the most valid frames
// is selected. When expectedDurationSec > 0 and fewer than half of
// expectedDurationSec*refreshHz frames are captured, the Report is marked
// partial.
func ingestAndroidGfxInfo(data []byte, profile, workload string, refreshHz float64, expectedDurationSec int) (*Report, error) {
	if refreshHz <= 0 {
		refreshHz = 60
	}
	periodMs := refreshPeriodMs(refreshHz)

	scanner := bufio.NewScanner(bytes.NewReader(data))
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)

	var (
		inBlock     bool
		cols        map[string]int
		lastVsyncNs int64
		lastHeader  string
		current     *gfxInfoSection
		sections    []*gfxInfoSection
	)

	finishSection := func() {
		if current != nil && len(current.frameMs) > 0 {
			sections = append(sections, current)
		}
		current = nil
		cols = nil
		lastVsyncNs = 0
	}

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "---PROFILEDATA---" {
			if !inBlock {
				inBlock = true
				cols = nil
				lastVsyncNs = 0
				sec := &gfxInfoSection{label: lastHeader}
				if strings.Contains(lastHeader, "(visibility=0)") {
					sec.hasVis = true
					sec.visible = true
				} else if strings.Contains(lastHeader, "(visibility=") {
					sec.hasVis = true
					sec.visible = false
				}
				current = sec
			} else {
				inBlock = false
				finishSection()
			}
			continue
		}
		if !inBlock {
			if line != "" {
				lastHeader = line
			}
			continue
		}
		if line == "" || current == nil {
			continue
		}
		parts := strings.Split(strings.TrimSuffix(line, ","), ",")
		if cols == nil {
			cols = make(map[string]int, len(parts))
			for i, h := range parts {
				cols[strings.TrimSpace(h)] = i
			}
			continue
		}

		flags, okFlags := gfxInt64(parts, cols, "Flags")
		intended, okIntended := gfxInt64(parts, cols, "IntendedVsync")
		vsync, okVsync := gfxInt64(parts, cols, "Vsync")
		completed, okCompleted := gfxInt64(parts, cols, "FrameCompleted")
		if !okIntended || !okCompleted || intended <= 0 || completed <= intended {
			continue
		}
		// Bit 0 (FLAG_WINDOW_LAYOUT_CHANGED / outlier first frame) is skipped per Android gfxinfo spec.
		if okFlags && (flags&1) != 0 {
			continue
		}

		endNs := completed
		if gpuDone, ok := gfxInt64(parts, cols, "GpuCompleted"); ok && gpuDone > endNs && gpuDone < math.MaxInt64/2 {
			endNs = gpuDone
		}
		durMs := float64(endNs-intended) / 1e6
		current.frameMs = append(current.frameMs, durMs)
		if durMs > periodMs {
			current.dropCount++
			current.jankCount++
		}

		refVsync := intended
		if okVsync && vsync > 0 {
			refVsync = vsync
		}
		if lastVsyncNs > 0 && refVsync > lastVsyncNs {
			gapMs := float64(refVsync-lastVsyncNs) / 1e6
			if gapMs <= maxFrameIntervalPauseMs {
				current.intervalsMs = append(current.intervalsMs, gapMs)
			}
		}
		lastVsyncNs = refVsync

		presentNs := endNs
		if dispPresent, ok := gfxInt64(parts, cols, "DisplayPresentTime"); ok && dispPresent > intended && dispPresent < math.MaxInt64/2 {
			presentNs = dispPresent
		}
		if oldestIn, ok := gfxInt64(parts, cols, "OldestInputEvent"); ok && oldestIn > 0 && oldestIn < math.MaxInt64/2 && presentNs > oldestIn {
			current.inputLatMs = append(current.inputLatMs, float64(presentNs-oldestIn)/1e6)
		} else if handleIn, ok := gfxInt64(parts, cols, "HandleInputStart"); ok && handleIn > 0 && presentNs > handleIn {
			current.inputLatMs = append(current.inputLatMs, float64(presentNs-handleIn)/1e6)
		}

		if handleIn, okIn := gfxInt64(parts, cols, "HandleInputStart"); okIn {
			if syncQ, okSQ := gfxInt64(parts, cols, "SyncQueued"); okSQ && syncQ >= handleIn {
				current.nativeMs = append(current.nativeMs, float64(syncQ-handleIn)/1e6)
			}
		}
		if issueStart, okIS := gfxInt64(parts, cols, "IssueDrawCommandsStart"); okIS {
			if gpuDone, okGD := gfxInt64(parts, cols, "GpuCompleted"); okGD && gpuDone >= issueStart && gpuDone < math.MaxInt64/2 {
				current.gpuMs = append(current.gpuMs, float64(gpuDone-issueStart)/1e6)
			} else if completed >= issueStart {
				current.gpuMs = append(current.gpuMs, float64(completed-issueStart)/1e6)
			}
		}
	}
	finishSection()
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan gfxinfo: %w", err)
	}
	if len(sections) == 0 {
		return nil, errors.New("no valid framestats rows found in gfxinfo input")
	}

	primary := selectPrimaryGfxInfoSection(sections)
	dropPct := float64(primary.dropCount) / float64(len(primary.frameMs)) * 100
	jankPct := float64(primary.jankCount) / float64(len(primary.frameMs)) * 100

	metrics := ReportMetrics{
		FrameCount:       len(primary.frameMs),
		FrameTimeMs:      computePercentiles(primary.frameMs),
		FrameIntervalMs:  computeIntervalMetrics(primary.intervalsMs, refreshHz),
		DroppedFramesPct: ptr(dropPct),
		JankPct:          ptr(jankPct),
		JankFrames:       primary.jankCount,
		InputToDisplayMs: computePercentiles(primary.inputLatMs),
		StageTimeMs: SubsystemStageMs{
			NativeRender: medianOf(primary.nativeMs),
			GPU:          medianOf(primary.gpuMs),
		},
	}
	if metrics.FrameIntervalMs.Mean != nil && *metrics.FrameIntervalMs.Mean > 0 {
		metrics.FPS = ptr(1000.0 / *metrics.FrameIntervalMs.Mean)
	}

	rep := &Report{
		Schema:       reportSchemaVersion,
		Profile:      profile,
		Workload:     workload,
		RefreshHz:    refreshHz,
		SourceFormat: "gfxinfo",
		SampleCount:  len(primary.frameMs),
		Metrics:      metrics,
	}

	if len(sections) > 1 {
		label := primary.label
		if label == "" {
			label = "primary surface"
		}
		rep.Notes = append(rep.Notes, fmt.Sprintf("found %d ---PROFILEDATA--- sections; selected %q (%d frames) without merging other surfaces", len(sections), label, len(primary.frameMs)))
	}

	if expectedDurationSec > 0 {
		expectedFrames := float64(expectedDurationSec) * refreshHz
		if float64(len(primary.frameMs)) < expectedFrames*0.5 {
			rep.Partial = true
			rep.PartialReason = fmt.Sprintf("gfxinfo framestats captured %d frames vs %.0f expected (%ds at %.0fHz); dumpsys gfxinfo retains only the last ~120 frames, use Perfetto FrameTimeline for full-workload budgets",
				len(primary.frameMs), expectedFrames, expectedDurationSec, refreshHz)
			rep.Notes = append(rep.Notes, rep.PartialReason)
		}
	}

	return rep, nil
}

func selectPrimaryGfxInfoSection(sections []*gfxInfoSection) *gfxInfoSection {
	hasVisible := false
	for _, s := range sections {
		if s.hasVis && s.visible {
			hasVisible = true
			break
		}
	}
	var best *gfxInfoSection
	for _, s := range sections {
		if hasVisible && (!s.hasVis || !s.visible) {
			continue
		}
		if best == nil || len(s.frameMs) > len(best.frameMs) {
			best = s
		}
	}
	return best
}

func gfxInt64(parts []string, cols map[string]int, name string) (int64, bool) {
	idx, ok := cols[name]
	if !ok || idx < 0 || idx >= len(parts) {
		return 0, false
	}
	v, err := strconv.ParseInt(strings.TrimSpace(parts[idx]), 10, 64)
	if err != nil {
		return 0, false
	}
	return v, true
}

// FrameTimelineEntry represents one frame row from Android FrameTimeline /
// Perfetto SQL export or NSGo's structured Android fling-pacing trace.
type FrameTimelineEntry struct {
	VsyncID          int64    `json:"vsync_id,omitempty"`
	IntendedVsyncNs  int64    `json:"intended_vsync_ns,omitempty"`
	ActualStartNs    int64    `json:"actual_start_ns,omitempty"`
	ActualEndNs      int64    `json:"actual_end_ns,omitempty"`
	PresentTimeNs    int64    `json:"present_time_ns,omitempty"`
	DeadlineNs       int64    `json:"deadline_ns,omitempty"`
	JankType         string   `json:"jank_type,omitempty"`
	Phase            string   `json:"phase,omitempty"`
	InputToDisplayMs *float64 `json:"input_to_display_ms,omitempty"`
	GoEngineMs       *float64 `json:"go_engine_ms,omitempty"`
	IPCMs            *float64 `json:"ipc_ms,omitempty"`
	JavaUIMs         *float64 `json:"java_ui_ms,omitempty"`
	GPUMs            *float64 `json:"gpu_ms,omitempty"`
	GoGCMs           *float64 `json:"go_gc_ms,omitempty"`
	CPUTotalPct      *float64 `json:"cpu_total_pct,omitempty"`
	CPUEnginePct     *float64 `json:"cpu_engine_pct,omitempty"`
	CPUIPCPct        *float64 `json:"cpu_ipc_pct,omitempty"`
	CPUNativePct     *float64 `json:"cpu_native_pct,omitempty"`
	CPUGPUPct        *float64 `json:"cpu_gpu_pct,omitempty"`
	CPUGoGCPct       *float64 `json:"cpu_gc_pct,omitempty"`
	RSSMB            *float64 `json:"rss_mb,omitempty"`
	GCPauseMs        *float64 `json:"gc_pause_ms,omitempty"`
	GCCyclesPerSec   *float64 `json:"gc_cycles_per_sec,omitempty"`
	CommitItems      *float64 `json:"commit_items,omitempty"`
	CommitBytes      *float64 `json:"commit_bytes,omitempty"`
}

// ingestFrameTimeline parses Android FrameTimeline CSV or JSON traces into a
// normalized Report, preserving per-phase breakdown (e.g. fling-down, reversal,
// fling-up) and Java/Go/IPC/GPU/GC attribution.
func ingestFrameTimeline(data []byte, profile, workload string, refreshHz float64) (*Report, error) {
	if refreshHz <= 0 {
		refreshHz = 60
	}
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return nil, errors.New("empty frametimeline input")
	}

	var entries []FrameTimelineEntry
	var err error
	if trimmed[0] == '[' || trimmed[0] == '{' {
		entries, err = parseFrameTimelineJSON(trimmed)
	} else {
		entries, err = parseFrameTimelineCSV(trimmed)
	}
	if err != nil {
		return nil, err
	}
	if len(entries) == 0 {
		return nil, errors.New("no frametimeline rows found")
	}

	rep := &Report{
		Schema:       reportSchemaVersion,
		Profile:      profile,
		Workload:     workload,
		RefreshHz:    refreshHz,
		SourceFormat: "frametimeline",
		SampleCount:  len(entries),
		Metrics:      aggregateFrameTimeline(entries, refreshHz),
	}

	phaseBuckets := map[string][]FrameTimelineEntry{}
	for _, e := range entries {
		if p := strings.TrimSpace(e.Phase); p != "" {
			phaseBuckets[p] = append(phaseBuckets[p], e)
		}
	}
	if len(phaseBuckets) > 0 {
		rep.Phases = make(map[string]ReportMetrics, len(phaseBuckets))
		for phase, bucket := range phaseBuckets {
			rep.Phases[phase] = aggregateFrameTimeline(bucket, refreshHz)
		}
	}
	return rep, nil
}

func parseFrameTimelineJSON(data []byte) ([]FrameTimelineEntry, error) {
	if data[0] == '[' {
		var rows []FrameTimelineEntry
		if err := json.Unmarshal(data, &rows); err != nil {
			return nil, fmt.Errorf("parse frametimeline json array: %w", err)
		}
		return rows, nil
	}
	var wrapper struct {
		Frames []FrameTimelineEntry `json:"frames"`
	}
	if err := json.Unmarshal(data, &wrapper); err != nil {
		return nil, fmt.Errorf("parse frametimeline json object: %w", err)
	}
	return wrapper.Frames, nil
}

func parseFrameTimelineCSV(data []byte) ([]FrameTimelineEntry, error) {
	r := csv.NewReader(bytes.NewReader(data))
	r.TrimLeadingSpace = true
	header, err := r.Read()
	if err != nil {
		return nil, fmt.Errorf("read frametimeline csv header: %w", err)
	}
	cols := make(map[string]int, len(header))
	for i, h := range header {
		cols[strings.ToLower(strings.TrimSpace(h))] = i
	}
	if _, hasEnd := cols["actual_end_ns"]; !hasEnd {
		return nil, errors.New("frametimeline csv missing required actual_end_ns column")
	}

	var entries []FrameTimelineEntry
	for {
		rec, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read frametimeline csv row: %w", err)
		}
		var e FrameTimelineEntry
		e.VsyncID, _ = csvInt64(rec, cols, "vsync_id")
		e.IntendedVsyncNs, _ = csvInt64(rec, cols, "intended_vsync_ns")
		e.ActualStartNs, _ = csvInt64(rec, cols, "actual_start_ns")
		e.ActualEndNs, _ = csvInt64(rec, cols, "actual_end_ns")
		e.PresentTimeNs, _ = csvInt64(rec, cols, "present_time_ns")
		e.DeadlineNs, _ = csvInt64(rec, cols, "deadline_ns")
		e.JankType = csvString(rec, cols, "jank_type")
		e.Phase = csvString(rec, cols, "phase")
		e.InputToDisplayMs = csvOptFloat(rec, cols, "input_to_display_ms")
		e.GoEngineMs = csvOptFloat(rec, cols, "go_engine_ms")
		e.IPCMs = csvOptFloat(rec, cols, "ipc_ms")
		e.JavaUIMs = csvOptFloat(rec, cols, "java_ui_ms")
		e.GPUMs = csvOptFloat(rec, cols, "gpu_ms")
		e.GoGCMs = csvOptFloat(rec, cols, "go_gc_ms")
		e.CPUTotalPct = csvOptFloat(rec, cols, "cpu_total_pct")
		e.CPUEnginePct = csvOptFloat(rec, cols, "cpu_engine_pct")
		e.CPUIPCPct = csvOptFloat(rec, cols, "cpu_ipc_pct")
		e.CPUNativePct = csvOptFloat(rec, cols, "cpu_native_pct")
		e.CPUGPUPct = csvOptFloat(rec, cols, "cpu_gpu_pct")
		e.CPUGoGCPct = csvOptFloat(rec, cols, "cpu_gc_pct")
		e.RSSMB = csvOptFloat(rec, cols, "rss_mb")
		e.GCPauseMs = csvOptFloat(rec, cols, "gc_pause_ms")
		e.GCCyclesPerSec = csvOptFloat(rec, cols, "gc_cycles_per_sec")
		e.CommitItems = csvOptFloat(rec, cols, "commit_items")
		e.CommitBytes = csvOptFloat(rec, cols, "commit_bytes")
		entries = append(entries, e)
	}
	return entries, nil
}

func csvString(rec []string, cols map[string]int, name string) string {
	idx, ok := cols[name]
	if !ok || idx < 0 || idx >= len(rec) {
		return ""
	}
	return strings.TrimSpace(rec[idx])
}

func csvInt64(rec []string, cols map[string]int, name string) (int64, bool) {
	s := csvString(rec, cols, name)
	if s == "" {
		return 0, false
	}
	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, false
	}
	return v, true
}

func csvOptFloat(rec []string, cols map[string]int, name string) *float64 {
	s := csvString(rec, cols, name)
	if s == "" {
		return nil
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return nil
	}
	return ptr(v)
}

func aggregateFrameTimeline(entries []FrameTimelineEntry, refreshHz float64) ReportMetrics {
	periodMs := refreshPeriodMs(refreshHz)
	var (
		frameMs     []float64
		intervalsMs []float64
		inputLatMs  []float64
		engineMs    []float64
		ipcMs       []float64
		nativeMs    []float64
		gpuMs       []float64
		goGCMs      []float64
		cpuTotal    []float64
		cpuEngine   []float64
		cpuIPC      []float64
		cpuNative   []float64
		cpuGPU      []float64
		cpuGC       []float64
		rssMB       []float64
		gcPauses    []float64
		gcCycles    []float64
		commitItems []float64
		commitBytes []float64
		dropCount   int
		jankCount   int
		lastRefNs   int64
	)

	for _, e := range entries {
		startNs := e.IntendedVsyncNs
		if startNs <= 0 {
			startNs = e.ActualStartNs
		}
		if e.ActualEndNs <= startNs || startNs <= 0 {
			continue
		}
		durMs := float64(e.ActualEndNs-startNs) / 1e6
		frameMs = append(frameMs, durMs)

		overBudget := durMs > periodMs
		if overBudget {
			dropCount++
		}
		missedDeadline := e.DeadlineNs > 0 && e.ActualEndNs > e.DeadlineNs
		if overBudget || missedDeadline || isJankType(e.JankType) {
			jankCount++
		}

		refNs := e.PresentTimeNs
		if refNs <= 0 {
			refNs = e.ActualEndNs
		}
		if lastRefNs > 0 && refNs > lastRefNs {
			gapMs := float64(refNs-lastRefNs) / 1e6
			if gapMs <= maxFrameIntervalPauseMs {
				intervalsMs = append(intervalsMs, gapMs)
			}
		}
		lastRefNs = refNs

		appendOpt(&inputLatMs, e.InputToDisplayMs)
		appendOpt(&engineMs, e.GoEngineMs)
		appendOpt(&ipcMs, e.IPCMs)
		appendOpt(&nativeMs, e.JavaUIMs)
		appendOpt(&gpuMs, e.GPUMs)
		appendOpt(&goGCMs, e.GoGCMs)
		appendOpt(&cpuTotal, e.CPUTotalPct)
		appendOpt(&cpuEngine, e.CPUEnginePct)
		appendOpt(&cpuIPC, e.CPUIPCPct)
		appendOpt(&cpuNative, e.CPUNativePct)
		appendOpt(&cpuGPU, e.CPUGPUPct)
		appendOpt(&cpuGC, e.CPUGoGCPct)
		appendOpt(&rssMB, e.RSSMB)
		appendOpt(&gcPauses, e.GCPauseMs)
		appendOpt(&gcCycles, e.GCCyclesPerSec)
		appendOpt(&commitItems, e.CommitItems)
		appendOpt(&commitBytes, e.CommitBytes)
	}

	m := ReportMetrics{
		FrameCount:       len(frameMs),
		FrameTimeMs:      computePercentiles(frameMs),
		FrameIntervalMs:  computeIntervalMetrics(intervalsMs, refreshHz),
		InputToDisplayMs: computePercentiles(inputLatMs),
		CPUPct: SubsystemCPUMetrics{
			Total:        medianOf(cpuTotal),
			Engine:       medianOf(cpuEngine),
			IPC:          medianOf(cpuIPC),
			NativeRender: medianOf(cpuNative),
			GPU:          medianOf(cpuGPU),
			GoGC:         medianOf(cpuGC),
		},
		StageTimeMs: SubsystemStageMs{
			Engine:       medianOf(engineMs),
			IPC:          medianOf(ipcMs),
			NativeRender: medianOf(nativeMs),
			GPU:          medianOf(gpuMs),
			GoGC:         medianOf(goGCMs),
		},
		RSSMB: maxOf(rssMB),
		Commit: CommitMetrics{
			ItemsMean: meanOf(commitItems),
			ItemsP95:  computePercentiles(commitItems).P95,
			BytesMean: meanOf(commitBytes),
		},
	}

	if len(frameMs) > 0 {
		m.DroppedFramesPct = ptr(float64(dropCount) / float64(len(frameMs)) * 100)
		m.JankPct = ptr(float64(jankCount) / float64(len(frameMs)) * 100)
		m.JankFrames = jankCount
	}
	if m.FrameIntervalMs.Mean != nil && *m.FrameIntervalMs.Mean > 0 {
		m.FPS = ptr(1000.0 / *m.FrameIntervalMs.Mean)
	}
	if len(gcPauses) > 0 {
		p := computePercentiles(gcPauses)
		m.GC.PauseP50Ms = p.P50
		m.GC.PauseP95Ms = p.P95
		m.GC.PauseP99Ms = p.P99
	}
	m.GC.CyclesPerSec = meanOf(gcCycles)
	return m
}

func appendOpt(dst *[]float64, v *float64) {
	if v != nil {
		*dst = append(*dst, *v)
	}
}

func isJankType(jankType string) bool {
	s := strings.ToLower(strings.TrimSpace(jankType))
	return s != "" && s != "none" && s != "no jank" && s != "0"
}
