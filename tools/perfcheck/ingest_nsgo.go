package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

type nsgoPerfSample struct {
	mark          string
	phase         string
	fps           float64
	frameMeanMs   float64
	frameP50Ms    *float64
	frameP95Ms    float64
	frameP99Ms    *float64
	frameMaxMs    float64
	intervalP50Ms *float64
	intervalP95Ms *float64
	intervalP99Ms *float64
	droppedPct    float64
	commitsPerSec float64
	appMs         float64
	coreMs        float64
	items         float64
	latencyMeanMs float64
	latencyP95Ms  *float64
	engineBusyPct float64
	gcCyclesSec   *float64
	gcPauseP95Ms  *float64
	gcPauseP99Ms  *float64
	textRTTMeanMs *float64
	textRTTP95Ms  *float64
	cpuPct        *float64
	gpuPct        *float64
	memoryMB      *float64
}

// ingestNSGoFPSLog parses `nsgo test -fps` output containing `perf mark` and
// `perf fps ...` lines into a normalized Report. If markFilter is non-empty,
// only samples whose active mark equals markFilter or starts with
// markFilter+":" are included.
func ingestNSGoFPSLog(data []byte, profile, workload, markFilter string, refreshHz float64) (*Report, error) {
	if refreshHz <= 0 {
		refreshHz = 60
	}
	scanner := bufio.NewScanner(bytes.NewReader(data))
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)

	var currentMark string
	var samples []nsgoPerfSample

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if idx := strings.Index(line, "nsgo: perf "); idx >= 0 {
			line = line[idx+len("nsgo: "):]
		} else if idx := strings.Index(line, "perf "); idx >= 0 && (idx == 0 || line[idx-1] == ' ' || line[idx-1] == '\t') {
			line = line[idx:]
		} else {
			continue
		}

		if rest, ok := strings.CutPrefix(line, "perf mark "); ok {
			name := strings.TrimSpace(rest)
			if name == "-" {
				currentMark = ""
			} else if !strings.HasPrefix(name, "frame clock ") {
				currentMark = name
			}
			continue
		}

		if rest, ok := strings.CutPrefix(line, "perf fps "); ok {
			if !matchesMark(currentMark, markFilter) {
				continue
			}
			s, err := parseNSGoPerfLine("fps " + rest)
			if err != nil {
				continue
			}
			s.mark = currentMark
			if markFilter != "" && strings.HasPrefix(currentMark, markFilter+":") {
				s.phase = strings.TrimPrefix(currentMark, markFilter+":")
			} else if _, phase, ok := strings.Cut(currentMark, ":"); ok {
				s.phase = phase
			}
			samples = append(samples, s)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan nsgo-fps log: %w", err)
	}
	if len(samples) == 0 {
		if markFilter != "" {
			return nil, fmt.Errorf("no nsgo perf samples matched mark %q", markFilter)
		}
		return nil, errors.New("no nsgo perf samples found in input")
	}

	rep := &Report{
		Schema:       reportSchemaVersion,
		Profile:      profile,
		Workload:     workload,
		RefreshHz:    refreshHz,
		SourceFormat: "nsgo-fps",
		SampleCount:  len(samples),
		Metrics:      aggregateNSGoSamples(samples, refreshHz),
	}

	phaseBuckets := map[string][]nsgoPerfSample{}
	for _, s := range samples {
		if s.phase != "" {
			phaseBuckets[s.phase] = append(phaseBuckets[s.phase], s)
		}
	}
	if len(phaseBuckets) > 0 {
		rep.Phases = make(map[string]ReportMetrics, len(phaseBuckets))
		for phase, bucket := range phaseBuckets {
			rep.Phases[phase] = aggregateNSGoSamples(bucket, refreshHz)
		}
	}
	return rep, nil
}

func matchesMark(current, filter string) bool {
	if filter == "" {
		return true
	}
	return current == filter || strings.HasPrefix(current, filter+":")
}

func parseNSGoPerfLine(line string) (nsgoPerfSample, error) {
	fields := strings.Fields(line)
	var s nsgoPerfSample
	if len(fields) < 10 || fields[0] != "fps" {
		return s, errors.New("not a perf snapshot line")
	}
	var err error
	if s.fps, err = strconv.ParseFloat(fields[1], 64); err != nil {
		return s, err
	}

	for i := 2; i < len(fields); i++ {
		switch fields[i] {
		case "frame":
			if i+1 < len(fields) {
				if v, ok := parseMsToken(fields[i+1]); ok {
					s.frameMeanMs = v
					i++
				}
			}
		frameLoop:
			for i+2 < len(fields) {
				key, val := fields[i+1], fields[i+2]
				v, ok := parseMsToken(val)
				if !ok {
					break
				}
				switch key {
				case "p50":
					s.frameP50Ms = ptr(v)
				case "p95":
					s.frameP95Ms = v
				case "p99":
					s.frameP99Ms = ptr(v)
				case "max":
					s.frameMaxMs = v
				default:
					break frameLoop
				}
				i += 2
			}
		case "interval":
		intervalLoop:
			for i+2 < len(fields) {
				key, val := fields[i+1], fields[i+2]
				v, ok := parseMsToken(val)
				if !ok {
					break
				}
				switch key {
				case "p50":
					s.intervalP50Ms = ptr(v)
				case "p95":
					s.intervalP95Ms = ptr(v)
				case "p99":
					s.intervalP99Ms = ptr(v)
				default:
					break intervalLoop
				}
				i += 2
			}
		case "dropped":
			if i+1 < len(fields) {
				if v, ok := parsePctToken(fields[i+1]); ok {
					s.droppedPct = v
					i++
				}
			}
		case "commits":
			if i+1 < len(fields) {
				if v, ok := parseRateToken(fields[i+1]); ok {
					s.commitsPerSec = v
					i++
				}
			}
		case "app":
			if i+1 < len(fields) {
				if v, ok := parseMsToken(fields[i+1]); ok {
					s.appMs = v
					i++
				}
			}
		case "core":
			if i+1 < len(fields) {
				if v, ok := parseMsToken(fields[i+1]); ok {
					s.coreMs = v
					i++
				}
			}
		case "items":
			if i+1 < len(fields) {
				if v, err := strconv.ParseFloat(fields[i+1], 64); err == nil {
					s.items = v
					i++
				}
			}
		case "latency":
			if i+1 < len(fields) {
				if v, ok := parseMsToken(fields[i+1]); ok {
					s.latencyMeanMs = v
					i++
				}
			}
			if i+2 < len(fields) && fields[i+1] == "p95" {
				if v, ok := parseMsToken(fields[i+2]); ok {
					s.latencyP95Ms = ptr(v)
					i += 2
				}
			}
		case "engine":
			if i+1 < len(fields) {
				if v, ok := parsePctToken(fields[i+1]); ok {
					s.engineBusyPct = v
					i++
				}
			}
		case "gc":
			if i+1 < len(fields) {
				if v, ok := parseRateToken(fields[i+1]); ok {
					s.gcCyclesSec = ptr(v)
					i++
				}
			}
		case "pause":
		pauseLoop:
			for i+2 < len(fields) {
				key, val := fields[i+1], fields[i+2]
				v, ok := parseMsToken(val)
				if !ok {
					break
				}
				switch key {
				case "p95":
					s.gcPauseP95Ms = ptr(v)
				case "p99":
					s.gcPauseP99Ms = ptr(v)
				default:
					break pauseLoop
				}
				i += 2
			}
		case "text":
			if i+3 < len(fields) && fields[i+1] == "round" && fields[i+2] == "trip" {
				if v, ok := parseMsToken(fields[i+3]); ok {
					s.textRTTMeanMs = ptr(v)
					i += 3
				}
				if i+2 < len(fields) && fields[i+1] == "p95" {
					if v, ok := parseMsToken(fields[i+2]); ok {
						s.textRTTP95Ms = ptr(v)
						i += 2
					}
				}
			}
		case "cpu":
			if i+1 < len(fields) {
				if v, ok := parsePctToken(fields[i+1]); ok {
					s.cpuPct = ptr(v)
					i++
				}
			}
		case "gpu":
			if i+1 < len(fields) {
				if v, ok := parsePctToken(fields[i+1]); ok {
					s.gpuPct = ptr(v)
					i++
				}
			}
		case "memory":
			if i+1 < len(fields) {
				if v, ok := parseMBToken(fields[i+1]); ok {
					s.memoryMB = ptr(v)
					i++
				}
			}
		}
	}
	return s, nil
}

func aggregateNSGoSamples(samples []nsgoPerfSample, refreshHz float64) ReportMetrics {
	var (
		fpsList     []float64
		frameMeans  []float64
		frameP50s   []float64
		frameP95s   []float64
		frameP99s   []float64
		frameMaxs   []float64
		ivP50s      []float64
		ivP95s      []float64
		ivP99s      []float64
		droppeds    []float64
		commits     []float64
		items       []float64
		engineMs    []float64
		ipcMs       []float64
		nativeMs    []float64
		engineBusy  []float64
		cpus        []float64
		gpus        []float64
		rssMBs      []float64
		gcCycles    []float64
		gcPauseP95s []float64
		gcPauseP99s []float64
	)

	for _, s := range samples {
		fpsList = append(fpsList, s.fps)
		frameMeans = append(frameMeans, s.frameMeanMs)
		if s.frameP50Ms != nil {
			frameP50s = append(frameP50s, *s.frameP50Ms)
		} else {
			frameP50s = append(frameP50s, s.frameMeanMs)
		}
		frameP95s = append(frameP95s, s.frameP95Ms)
		if s.frameP99Ms != nil {
			frameP99s = append(frameP99s, *s.frameP99Ms)
		} else {
			frameP99s = append(frameP99s, s.frameMaxMs)
		}
		frameMaxs = append(frameMaxs, s.frameMaxMs)
		if s.intervalP50Ms != nil && *s.intervalP50Ms > 0 {
			ivP50s = append(ivP50s, *s.intervalP50Ms)
		}
		if s.intervalP95Ms != nil && *s.intervalP95Ms > 0 {
			ivP95s = append(ivP95s, *s.intervalP95Ms)
		}
		if s.intervalP99Ms != nil && *s.intervalP99Ms > 0 {
			ivP99s = append(ivP99s, *s.intervalP99Ms)
		}
		droppeds = append(droppeds, s.droppedPct)
		commits = append(commits, s.commitsPerSec)
		items = append(items, s.items)
		engineMs = append(engineMs, s.appMs+s.coreMs)
		ipc := s.latencyMeanMs
		if s.textRTTMeanMs != nil {
			ipc += *s.textRTTMeanMs
		}
		ipcMs = append(ipcMs, ipc)
		nativeMs = append(nativeMs, s.frameMeanMs)
		engineBusy = append(engineBusy, s.engineBusyPct)
		if s.cpuPct != nil {
			cpus = append(cpus, *s.cpuPct)
		}
		if s.gpuPct != nil {
			gpus = append(gpus, *s.gpuPct)
		}
		if s.memoryMB != nil {
			rssMBs = append(rssMBs, *s.memoryMB)
		}
		if s.gcCyclesSec != nil {
			gcCycles = append(gcCycles, *s.gcCyclesSec)
		}
		if s.gcPauseP95Ms != nil {
			gcPauseP95s = append(gcPauseP95s, *s.gcPauseP95Ms)
		}
		if s.gcPauseP99Ms != nil {
			gcPauseP99s = append(gcPauseP99s, *s.gcPauseP99Ms)
		}
	}

	m := ReportMetrics{
		FrameCount: len(samples),
		FPS:        medianOf(fpsList),
		FrameTimeMs: PercentileMetrics{
			Mean: meanOf(frameMeans),
			P50:  medianOf(frameP50s),
			P95:  medianOf(frameP95s),
			P99:  medianOf(frameP99s),
			Max:  maxOf(frameMaxs),
		},
		DroppedFramesPct: meanOf(droppeds),
		JankPct:          meanOf(droppeds),
		CPUPct: SubsystemCPUMetrics{
			Total:  medianOf(cpus),
			Engine: medianOf(engineBusy),
			GPU:    medianOf(gpus),
		},
		StageTimeMs: SubsystemStageMs{
			Engine:       medianOf(engineMs),
			IPC:          medianOf(ipcMs),
			NativeRender: medianOf(nativeMs),
			GoGC:         medianOf(gcPauseP95s),
		},
		RSSMB: maxOf(rssMBs),
		GC: GCMetrics{
			PauseP95Ms:   medianOf(gcPauseP95s),
			PauseP99Ms:   medianOf(gcPauseP99s),
			CyclesPerSec: meanOf(gcCycles),
		},
		Commit: CommitMetrics{
			PerSec:    meanOf(commits),
			ItemsMean: meanOf(items),
			ItemsP95:  computePercentiles(items).P95,
		},
	}

	if len(ivP50s) > 0 || len(ivP95s) > 0 || len(ivP99s) > 0 {
		nominal := refreshPeriodMs(refreshHz)
		m.FrameIntervalMs.P50 = medianOf(ivP50s)
		m.FrameIntervalMs.P95 = medianOf(ivP95s)
		m.FrameIntervalMs.P99 = medianOf(ivP99s)
		if m.FrameIntervalMs.P95 != nil {
			m.FrameIntervalMs.JitterP95 = ptr(math.Abs(*m.FrameIntervalMs.P95 - nominal))
		}
	}

	return m
}

func parseMsToken(tok string) (float64, bool) {
	if !strings.HasSuffix(tok, "ms") {
		return 0, false
	}
	v, err := strconv.ParseFloat(strings.TrimSuffix(tok, "ms"), 64)
	return v, err == nil
}

func parsePctToken(tok string) (float64, bool) {
	if !strings.HasSuffix(tok, "%") {
		return 0, false
	}
	v, err := strconv.ParseFloat(strings.TrimSuffix(tok, "%"), 64)
	return v, err == nil
}

func parseRateToken(tok string) (float64, bool) {
	if !strings.HasSuffix(tok, "/s") {
		return 0, false
	}
	v, err := strconv.ParseFloat(strings.TrimSuffix(tok, "/s"), 64)
	return v, err == nil
}

func parseMBToken(tok string) (float64, bool) {
	if !strings.HasSuffix(tok, "MB") {
		return 0, false
	}
	v, err := strconv.ParseFloat(strings.TrimSuffix(tok, "MB"), 64)
	return v, err == nil
}
