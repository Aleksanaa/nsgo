package wasmsplit

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// Mode selects how split WebAssembly modules share state across instances.
type Mode string

const (
	// ModeShared (Level 3) shares linear memory, the indirect function table,
	// and Go's 8 mutable wasm globals across instances. This is standard
	// WebAssembly 1.0 + Mutable Globals and has the lowest runtime overhead.
	ModeShared Mode = "shared"

	// ModeMemRegs (Level 2) shares only linear memory and the indirect function
	// table, lowering Go's 8 wasm globals into reserved low linear memory
	// (bytes 1024..1087) so hosts that cannot import/export mutable globals
	// still run multi-module splits.
	ModeMemRegs Mode = "memregs"

	// ModeDataOnly (Level 1) keeps all functions in a single WebAssembly module
	// and externalizes linear-memory data segments into NSGD data chunks.
	// Compatible with any host that can instantiate one Go Wasm module.
	ModeDataOnly Mode = "data"
)

// LazyChunkSpec names an on-demand lazy chunk and the Go packages or symbols
// that anchor its split boundary.
type LazyChunkSpec struct {
	// Name is the chunk identifier passed to core.Deferred / core.LoadChunk.
	Name string
	// Packages are Go import path prefixes (e.g. "github.com/nsgo-dev/nsgo/ui/editor").
	Packages []string
	// Symbols are Go symbol prefixes or exact function names (e.g. "main.editorPage").
	Symbols []string
}

// Options configures Split.
type Options struct {
	// Mode selects Level 3 (ModeShared), Level 2 (ModeMemRegs), or Level 1
	// (ModeDataOnly). Empty defaults to ModeShared.
	Mode Mode

	// MaxWasmBytes is the soft uncompressed byte budget for each emitted .wasm
	// module (primary and each boot chunk). Zero disables size-based splitting
	// of boot functions (lazy chunks and data externalization still apply).
	MaxWasmBytes int

	// MaxDataBytes is the soft uncompressed byte budget for each externalized
	// NSGD data chunk when ExternalizeData is true. Zero emits a single data
	// chunk.
	MaxDataBytes int

	// ExternalizeData moves linear-memory data segments out of primary.wasm
	// into Result.DataChunks. Always treated as true in ModeDataOnly.
	ExternalizeData bool

	// KeepNames preserves the custom "name" section on emitted modules (useful
	// for debugging and dev builds).
	KeepNames bool

	// LazyChunks declares named on-demand chunks to carve out of primary/boot.
	LazyChunks []LazyChunkSpec
}

// WasmChunk is one secondary WebAssembly module sharing primary's memory and table.
type WasmChunk struct {
	Name      string // e.g. "boot-1" or lazy chunk name "editor"
	Bytes     []byte
	FuncCount int
}

// DataChunk is one externalized linear-memory data blob in NSGD binary format.
type DataChunk struct {
	Name         string // e.g. "data-0"
	Bytes        []byte
	SegmentCount int
	PayloadBytes int
}

// Stats summarizes the input module and split output.
type Stats struct {
	InputBytes        int
	InputCodeBytes    int
	InputDataBytes    int
	TotalFuncs        int
	PrimaryFuncs      int
	BootChunkFuncs    int
	LazyChunkFuncs    int
	CrossChunkCalls   int
	HelperImports     int
	ExternalDataBytes int
}

// Result holds the split WebAssembly artifacts.
type Result struct {
	Mode       Mode
	Primary    []byte
	BootChunks []WasmChunk
	LazyChunks []WasmChunk
	DataChunks []DataChunk
	Stats      Stats
}

// Inspect parses src and reports its section size breakdown without splitting.
func Inspect(src []byte) (Stats, error) {
	m, err := Parse(src)
	if err != nil {
		return Stats{}, err
	}
	var dataBytes int
	for _, seg := range m.Data {
		dataBytes += len(seg.Data)
	}
	return Stats{
		InputBytes:     len(src),
		InputCodeBytes: m.SectionSizes[secCode],
		InputDataBytes: dataBytes,
		TotalFuncs:     len(m.Bodies),
	}, nil
}

// Split splits a Go js/wasm WebAssembly binary according to opts.
func Split(src []byte, opts Options) (*Result, error) {
	m, err := Parse(src)
	if err != nil {
		return nil, err
	}
	mode := opts.Mode
	if mode == "" {
		mode = ModeShared
	}
	switch mode {
	case ModeShared, ModeMemRegs, ModeDataOnly:
	default:
		return nil, fmt.Errorf("wasmsplit: unknown split mode %q", mode)
	}

	if err := validateGoWasm(m); err != nil {
		return nil, err
	}

	numImports := m.NumFuncImports()
	numFuncs := len(m.Bodies)

	var inputDataBytes int
	for _, seg := range m.Data {
		inputDataBytes += len(seg.Data)
	}
	res := &Result{
		Mode: mode,
		Stats: Stats{
			InputBytes:     len(src),
			InputCodeBytes: m.SectionSizes[secCode],
			InputDataBytes: inputDataBytes,
			TotalFuncs:     numFuncs,
		},
	}

	// Level 1: single Wasm module with externalized data segments.
	if mode == ModeDataOnly {
		outMod := cloneModuleHeader(m)
		outMod.FuncTypes = slices.Clone(m.FuncTypes)
		outMod.Tables = slices.Clone(m.Tables)
		outMod.Memories = slices.Clone(m.Memories)
		outMod.Globals = slices.Clone(m.Globals)
		outMod.Exports = slices.Clone(m.Exports)
		outMod.Start = m.Start
		outMod.Elements = slices.Clone(m.Elements)
		outMod.Bodies = slices.Clone(m.Bodies)
		outMod.FuncNames = m.FuncNames
		res.DataChunks = splitDataSegments(m.Data, opts.MaxDataBytes)
		for _, dc := range res.DataChunks {
			res.Stats.ExternalDataBytes += dc.PayloadBytes
		}
		res.Primary = outMod.Encode(opts.KeepNames)
		res.Stats.PrimaryFuncs = numFuncs
		return res, nil
	}

	// Verify ModeMemRegs assumptions: all globals must be i32 or i64 initialized to 0.
	var lowerGlobals []byte
	if mode == ModeMemRegs {
		lowerGlobals = make([]byte, len(m.Globals))
		for i, g := range m.Globals {
			if g.ValType != valI32 && g.ValType != valI64 {
				return nil, fmt.Errorf("wasmsplit: ModeMemRegs unsupported global %d type 0x%x", i, g.ValType)
			}
			if !isZeroInitExpr(g.Init, g.ValType) {
				return nil, fmt.Errorf("wasmsplit: ModeMemRegs requires zero-initialized global %d", i)
			}
			lowerGlobals[i] = g.ValType
		}
	}

	// Scan direct calls of every defined function once.
	callGraph := make([][]uint32, numFuncs)
	for i, body := range m.Bodies {
		calls, err := ScanCalls(body)
		if err != nil {
			return nil, fmt.Errorf("wasmsplit: scan function %d (%s): %w", i, m.FuncNames[numImports+uint32(i)], err)
		}
		callGraph[i] = calls
	}

	// Identify must-stay-in-primary functions:
	// - exported functions (run, resume, getsp, wasmexport)
	// - non-Go-ABI functions (type index != 0, i.e. not (i32)->i32)
	// - critical runtime entry points (_rt0_wasm_js, wasm_pc_f_loop)
	exported := map[uint32]bool{}
	for _, exp := range m.Exports {
		if exp.Kind == kindFunc && exp.Index >= numImports {
			exported[exp.Index-numImports] = true
		}
	}
	mustPrimary := make([]bool, numFuncs)
	for i := range numFuncs {
		name := m.FuncNames[numImports+uint32(i)]
		if exported[uint32(i)] || m.FuncTypes[i] != 0 || isCriticalRuntimeFunc(name) {
			mustPrimary[i] = true
		}
	}

	// Chunk assignment per defined function:
	//   0       -> primary
	//   1..B    -> boot chunks
	//   B+1..   -> lazy chunks
	// First carve out lazy chunks (if any), then split remaining boot functions by size.
	lazyOwner := assignLazyChunks(m, numImports, callGraph, mustPrimary, opts.LazyChunks)

	// Collect lazy chunk membership in declared order.
	type chunkPlan struct {
		name  string
		lazy  bool
		funcs []uint32 // sorted defined function indices (0..numFuncs-1)
	}
	var lazyPlans []chunkPlan
	lazyMap := map[string]*chunkPlan{}
	for _, spec := range opts.LazyChunks {
		if _, exists := lazyMap[spec.Name]; exists {
			continue
		}
		cp := &chunkPlan{name: spec.Name, lazy: true}
		lazyMap[spec.Name] = cp
		lazyPlans = append(lazyPlans, *cp)
	}
	lazyIdxByName := map[string]int{}
	for i, lp := range lazyPlans {
		lazyIdxByName[lp.name] = i
	}
	for i := range numFuncs {
		if name := lazyOwner[i]; name != "" {
			idx := lazyIdxByName[name]
			lazyPlans[idx].funcs = append(lazyPlans[idx].funcs, uint32(i))
		}
	}
	// Drop empty lazy chunks (e.g. if all referenced symbols were pruned or unused).
	var activeLazy []chunkPlan
	for _, lp := range lazyPlans {
		if len(lp.funcs) > 0 {
			activeLazy = append(activeLazy, lp)
		}
	}

	// Partition non-lazy functions into primary and boot chunks.
	var primaryFuncs []uint32
	var bootPlans []chunkPlan
	var dataChunks []DataChunk
	keepDataInPrimary := !opts.ExternalizeData

	if opts.MaxWasmBytes > 0 {
		// Estimate primary fixed overhead (sections other than code + kept data).
		fixedOverhead := m.SectionSizes[secType] + m.SectionSizes[secImport] +
			m.SectionSizes[secTable] + m.SectionSizes[secMemory] +
			m.SectionSizes[secGlobal] + m.SectionSizes[secExport] +
			m.SectionSizes[secElement] + 4096
		if keepDataInPrimary {
			fixedOverhead += inputDataBytes
		}
		// If primary data + fixed overhead leaves too little room for code,
		// automatically externalize data segments so primary fits comfortably.
		if keepDataInPrimary && fixedOverhead > opts.MaxWasmBytes*6/10 {
			keepDataInPrimary = false
			fixedOverhead -= inputDataBytes
		}
		primaryBudget := max(opts.MaxWasmBytes-fixedOverhead, 64<<10)
		chunkBudget := max(opts.MaxWasmBytes-32<<10, 64<<10)

		// First reserve space for mustPrimary functions, then prefer keeping
		// runtime/core functions in primary before spilling remaining packages
		// in original linker order (which preserves package locality).
		inPrimary := make([]bool, numFuncs)
		primaryBytes := 0
		for i := range numFuncs {
			if lazyOwner[i] != "" {
				continue
			}
			if mustPrimary[i] {
				inPrimary[i] = true
				primaryBytes += len(m.Bodies[i]) + 8
			}
		}
		for i := range numFuncs {
			if lazyOwner[i] != "" || inPrimary[i] {
				continue
			}
			if isPreferredPrimary(m.FuncNames[numImports+uint32(i)]) {
				cost := len(m.Bodies[i]) + 8
				if primaryBytes+cost <= primaryBudget {
					inPrimary[i] = true
					primaryBytes += cost
				}
			}
		}
		var spill []uint32
		for i := range numFuncs {
			if lazyOwner[i] != "" {
				continue
			}
			if inPrimary[i] {
				primaryFuncs = append(primaryFuncs, uint32(i))
				continue
			}
			cost := len(m.Bodies[i]) + 8
			if len(spill) == 0 && primaryBytes+cost <= primaryBudget {
				inPrimary[i] = true
				primaryBytes += cost
				primaryFuncs = append(primaryFuncs, uint32(i))
			} else {
				spill = append(spill, uint32(i))
			}
		}
		if len(spill) > 0 {
			var cur []uint32
			curBytes := 0
			chunkNum := 1
			for _, defIdx := range spill {
				cost := len(m.Bodies[defIdx]) + 12 // slightly higher for cross-chunk call_indirect expansion
				if len(cur) > 0 && curBytes+cost > chunkBudget {
					bootPlans = append(bootPlans, chunkPlan{
						name:  fmt.Sprintf("boot-%d", chunkNum),
						funcs: cur,
					})
					chunkNum++
					cur = nil
					curBytes = 0
				}
				cur = append(cur, defIdx)
				curBytes += cost
			}
			if len(cur) > 0 {
				bootPlans = append(bootPlans, chunkPlan{
					name:  fmt.Sprintf("boot-%d", chunkNum),
					funcs: cur,
				})
			}
		}
	} else {
		for i := range numFuncs {
			if lazyOwner[i] == "" {
				primaryFuncs = append(primaryFuncs, uint32(i))
			}
		}
	}

	if !keepDataInPrimary {
		dataChunks = splitDataSegments(m.Data, opts.MaxDataBytes)
		for _, dc := range dataChunks {
			res.Stats.ExternalDataBytes += dc.PayloadBytes
		}
	}
	res.DataChunks = dataChunks

	allSecondary := make([]chunkPlan, 0, len(bootPlans)+len(activeLazy))
	allSecondary = append(allSecondary, bootPlans...)
	allSecondary = append(allSecondary, activeLazy...)

	// Fast path: nothing was split into secondary Wasm chunks.
	if len(allSecondary) == 0 {
		outMod := cloneModuleHeader(m)
		outMod.FuncTypes = slices.Clone(m.FuncTypes)
		outMod.Tables = slices.Clone(m.Tables)
		outMod.Memories = slices.Clone(m.Memories)
		outMod.Exports = slices.Clone(m.Exports)
		outMod.Start = m.Start
		outMod.Elements = slices.Clone(m.Elements)
		outMod.FuncNames = m.FuncNames
		if keepDataInPrimary {
			outMod.Data = slices.Clone(m.Data)
		}
		if len(lowerGlobals) == 0 {
			outMod.Globals = slices.Clone(m.Globals)
			outMod.Bodies = slices.Clone(m.Bodies)
		} else {
			outMod.Bodies = make([][]byte, numFuncs)
			for i, body := range m.Bodies {
				np := len(m.Types[m.FuncTypes[i]].Params)
				rewritten, err := RewriteFunc(body, np, RewriteConfig{
					ResolveCall:  func(idx uint32) (CallTarget, error) { return CallTarget{FuncIdx: idx}, nil },
					LowerGlobals: lowerGlobals,
				})
				if err != nil {
					return nil, err
				}
				outMod.Bodies[i] = rewritten
			}
		}
		res.Primary = outMod.Encode(opts.KeepNames)
		res.Stats.PrimaryFuncs = numFuncs
		return res, nil
	}

	// Map each defined function index -> owner chunk ID (0 = primary, 1.. = secondary).
	ownerChunk := make([]int, numFuncs)
	for ci, plan := range allSecondary {
		for _, defIdx := range plan.funcs {
			ownerChunk[defIdx] = ci + 1
		}
	}

	// Discover which non-Go-ABI primary functions are directly called by any
	// secondary chunk; primary must export them so secondary chunks can import them.
	neededHelpers := map[uint32]bool{} // origFuncIdx -> true
	for _, plan := range allSecondary {
		for _, defIdx := range plan.funcs {
			for _, target := range callGraph[defIdx] {
				if target < numImports {
					continue
				}
				tDef := target - numImports
				if ownerChunk[tDef] == 0 && m.FuncTypes[tDef] != 0 {
					neededHelpers[target] = true
				}
			}
		}
	}
	res.Stats.HelperImports = len(neededHelpers)

	// --- Build primary.wasm ---
	primaryMod, crossCalls, err := buildPrimary(m, numImports, primaryFuncs, ownerChunk, neededHelpers, keepDataInPrimary, lowerGlobals)
	if err != nil {
		return nil, err
	}
	res.Primary = primaryMod.Encode(opts.KeepNames)
	res.Stats.PrimaryFuncs = len(primaryFuncs)
	res.Stats.CrossChunkCalls += crossCalls

	// --- Build each secondary chunk ---
	for ci, plan := range allSecondary {
		secMod, cc, err := buildSecondary(m, numImports, ci+1, plan.funcs, callGraph, ownerChunk, lowerGlobals)
		if err != nil {
			return nil, fmt.Errorf("wasmsplit: build chunk %q: %w", plan.name, err)
		}
		res.Stats.CrossChunkCalls += cc
		chunk := WasmChunk{
			Name:      plan.name,
			Bytes:     secMod.Encode(opts.KeepNames),
			FuncCount: len(plan.funcs),
		}
		if plan.lazy {
			res.LazyChunks = append(res.LazyChunks, chunk)
			res.Stats.LazyChunkFuncs += len(plan.funcs)
		} else {
			res.BootChunks = append(res.BootChunks, chunk)
			res.Stats.BootChunkFuncs += len(plan.funcs)
		}
	}

	return res, nil
}

func validateGoWasm(m *Module) error {
	if len(m.Types) == 0 {
		return errors.New("wasmsplit: module has no type section")
	}
	t0 := m.Types[0]
	if len(t0.Params) != 1 || t0.Params[0] != valI32 || len(t0.Results) != 1 || t0.Results[0] != valI32 {
		return errors.New("wasmsplit: type 0 is not Go's (i32)->(i32) ABI")
	}
	if len(m.Tables) != 1 {
		return fmt.Errorf("wasmsplit: expected 1 table, got %d", len(m.Tables))
	}
	if len(m.Memories) != 1 {
		return fmt.Errorf("wasmsplit: expected 1 memory, got %d", len(m.Memories))
	}
	if len(m.Elements) != 1 || m.Elements[0].Offset != funcValueOffset || len(m.Elements[0].Funcs) != len(m.Bodies) {
		return errors.New("wasmsplit: element section does not match Go's linear PC_F table layout")
	}
	return nil
}

func cloneModuleHeader(m *Module) *Module {
	return &Module{
		Types:        slices.Clone(m.Types),
		Imports:      slices.Clone(m.Imports),
		CustomBefore: slices.Clone(m.CustomBefore),
		CustomAfter:  slices.Clone(m.CustomAfter),
		FuncNames:    map[uint32]string{},
	}
}

func buildPrimary(
	m *Module,
	numImports uint32,
	primaryFuncs []uint32,
	ownerChunk []int,
	neededHelpers map[uint32]bool,
	keepData bool,
	lowerGlobals []byte,
) (*Module, int, error) {
	pm := cloneModuleHeader(m)
	pm.Tables = slices.Clone(m.Tables)
	pm.Memories = slices.Clone(m.Memories)
	if len(lowerGlobals) == 0 {
		pm.Globals = slices.Clone(m.Globals)
	}
	if keepData {
		pm.Data = slices.Clone(m.Data)
	}

	// Map original defined func index -> new Wasm func index in primary.
	newFuncIdx := make(map[uint32]uint32, len(primaryFuncs))
	pm.FuncTypes = make([]uint32, 0, len(primaryFuncs)+1)
	pm.Bodies = make([][]byte, 0, len(primaryFuncs)+1)
	for pos, defIdx := range primaryFuncs {
		origIdx := numImports + defIdx
		newIdx := numImports + uint32(pos)
		newFuncIdx[defIdx] = newIdx
		pm.FuncTypes = append(pm.FuncTypes, m.FuncTypes[defIdx])
		if name, ok := m.FuncNames[origIdx]; ok {
			pm.FuncNames[newIdx] = name
		}
	}

	// Append a 1-instruction trap_unloaded stub (type 0: (i32)->(i32)) used as
	// the initial table entry for any function moved to a secondary chunk.
	trapIdx := numImports + uint32(len(primaryFuncs))
	pm.FuncTypes = append(pm.FuncTypes, 0)
	pm.FuncNames[trapIdx] = "__nsgo_unloaded_chunk_trap"
	trapBody := []byte{0x00, 0x00, 0x0b} // 0 locals, unreachable, end

	// Rewrite bodies of all functions kept in primary.
	crossCalls := 0
	for _, defIdx := range primaryFuncs {
		np := len(m.Types[m.FuncTypes[defIdx]].Params)
		rewritten, err := RewriteFunc(m.Bodies[defIdx], np, RewriteConfig{
			LowerGlobals: lowerGlobals,
			ResolveCall: func(origTarget uint32) (CallTarget, error) {
				if origTarget < numImports {
					return CallTarget{FuncIdx: origTarget}, nil
				}
				tDef := origTarget - numImports
				if idx, ok := newFuncIdx[tDef]; ok {
					return CallTarget{FuncIdx: idx}, nil
				}
				// Target moved to a secondary chunk: dispatch via indirect table slot.
				if m.FuncTypes[tDef] != 0 {
					return CallTarget{}, fmt.Errorf("wasmsplit: non-Go-ABI function %d moved out of primary", origTarget)
				}
				crossCalls++
				return CallTarget{
					Indirect:  true,
					TableSlot: int32(funcValueOffset + tDef),
					TypeIdx:   0,
				}, nil
			},
		})
		if err != nil {
			return nil, 0, err
		}
		pm.Bodies = append(pm.Bodies, rewritten)
	}
	pm.Bodies = append(pm.Bodies, trapBody)

	// Remap original exports and append shared-state exports for secondary chunks.
	for _, exp := range m.Exports {
		e := exp
		if e.Kind == kindFunc && e.Index >= numImports {
			defIdx := e.Index - numImports
			idx, ok := newFuncIdx[defIdx]
			if !ok {
				return nil, 0, fmt.Errorf("wasmsplit: exported function %q was moved out of primary", e.Name)
			}
			e.Index = idx
		}
		pm.Exports = append(pm.Exports, e)
	}
	if m.Start != nil {
		s := *m.Start
		if s >= numImports {
			s = newFuncIdx[s-numImports]
		}
		pm.Start = &s
	}

	// Export shared table.
	pm.Exports = append(pm.Exports, Export{Name: "__nsgo_tbl", Kind: kindTable, Index: 0})
	// Export mutable globals in ModeShared.
	if len(lowerGlobals) == 0 {
		for gi := range m.Globals {
			pm.Exports = append(pm.Exports, Export{
				Name:  fmt.Sprintf("__nsgo_g%d", gi),
				Kind:  kindGlobal,
				Index: uint32(gi),
			})
		}
	}
	// Export helper functions in deterministic order.
	helperOrigs := make([]uint32, 0, len(neededHelpers))
	for origIdx := range neededHelpers {
		helperOrigs = append(helperOrigs, origIdx)
	}
	slices.Sort(helperOrigs)
	for _, origIdx := range helperOrigs {
		defIdx := origIdx - numImports
		idx, ok := newFuncIdx[defIdx]
		if !ok {
			return nil, 0, fmt.Errorf("wasmsplit: helper function %d missing from primary", origIdx)
		}
		pm.Exports = append(pm.Exports, Export{
			Name:  fmt.Sprintf("__nsgo_f%d", origIdx),
			Kind:  kindFunc,
			Index: idx,
		})
	}

	// Populate the table with primary's functions and trapIdx for split slots.
	elemFuncs := make([]uint32, len(m.Bodies))
	for i := range m.Bodies {
		if ownerChunk[i] == 0 {
			elemFuncs[i] = newFuncIdx[uint32(i)]
		} else {
			elemFuncs[i] = trapIdx
		}
	}
	pm.Elements = []ElementSegment{{
		TableIdx: 0,
		Offset:   funcValueOffset,
		Funcs:    elemFuncs,
	}}

	return pm, crossCalls, nil
}

func buildSecondary(
	m *Module,
	numImports uint32,
	chunkID int,
	chunkFuncs []uint32,
	callGraph [][]uint32,
	ownerChunk []int,
	lowerGlobals []byte,
) (*Module, int, error) {
	sm := &Module{
		Types:     slices.Clone(m.Types),
		FuncNames: map[uint32]string{},
	}

	// Collect host imports and primary non-Go-ABI helper functions referenced by this chunk.
	usedHost := map[uint32]bool{}
	usedHelpers := map[uint32]bool{}
	for _, defIdx := range chunkFuncs {
		for _, target := range callGraph[defIdx] {
			if target < numImports {
				usedHost[target] = true
				continue
			}
			tDef := target - numImports
			if ownerChunk[tDef] == chunkID {
				continue
			}
			if m.FuncTypes[tDef] != 0 {
				usedHelpers[target] = true
			}
		}
	}

	// Build import section:
	// 1. Referenced host function imports (preserving original module/name).
	// 2. Referenced primary helper functions (module "__nsgo", name "f<origIdx>").
	// 3. Shared memory ("__nsgo", "mem") and shared table ("__nsgo", "tbl").
	// 4. Shared globals ("__nsgo", "g0".."gN") in ModeShared.
	importFuncMap := map[uint32]uint32{} // origFuncIdx -> local import func index
	var nextFuncIdx uint32

	hostKeys := make([]uint32, 0, len(usedHost))
	for idx := range usedHost {
		hostKeys = append(hostKeys, idx)
	}
	slices.Sort(hostKeys)
	for _, origIdx := range hostKeys {
		sm.Imports = append(sm.Imports, m.Imports[origIdx])
		importFuncMap[origIdx] = nextFuncIdx
		nextFuncIdx++
	}

	helperKeys := make([]uint32, 0, len(usedHelpers))
	for idx := range usedHelpers {
		helperKeys = append(helperKeys, idx)
	}
	slices.Sort(helperKeys)
	for _, origIdx := range helperKeys {
		defIdx := origIdx - numImports
		sm.Imports = append(sm.Imports, Import{
			Module:  "__nsgo",
			Name:    fmt.Sprintf("f%d", origIdx),
			Kind:    kindFunc,
			TypeIdx: m.FuncTypes[defIdx],
		})
		importFuncMap[origIdx] = nextFuncIdx
		nextFuncIdx++
	}

	// Memory & Table imports (min=0 with no max matches any exported memory/table size).
	sm.Imports = append(sm.Imports,
		Import{
			Module: "__nsgo",
			Name:   "mem",
			Kind:   kindMemory,
			Memory: Limits{Min: 0},
		},
		Import{
			Module: "__nsgo",
			Name:   "tbl",
			Kind:   kindTable,
			Table:  Table{ElemType: valFunc, Limits: Limits{Min: 0}},
		},
	)

	if len(lowerGlobals) == 0 {
		for gi, g := range m.Globals {
			sm.Imports = append(sm.Imports, Import{
				Module:    "__nsgo",
				Name:      fmt.Sprintf("g%d", gi),
				Kind:      kindGlobal,
				GlobalVal: g.ValType,
				GlobalMut: g.Mutable,
			})
		}
	}

	// Map each defined function in this chunk to its local Wasm function index.
	localFuncIdx := make(map[uint32]uint32, len(chunkFuncs))
	sm.FuncTypes = make([]uint32, len(chunkFuncs))
	for pos, defIdx := range chunkFuncs {
		idx := nextFuncIdx + uint32(pos)
		localFuncIdx[defIdx] = idx
		sm.FuncTypes[pos] = m.FuncTypes[defIdx]
		if name, ok := m.FuncNames[numImports+defIdx]; ok {
			sm.FuncNames[idx] = name
		}
	}

	// Rewrite each function body.
	sm.Bodies = make([][]byte, len(chunkFuncs))
	crossCalls := 0
	for pos, defIdx := range chunkFuncs {
		np := len(m.Types[m.FuncTypes[defIdx]].Params)
		rewritten, err := RewriteFunc(m.Bodies[defIdx], np, RewriteConfig{
			LowerGlobals: lowerGlobals,
			ResolveCall: func(origTarget uint32) (CallTarget, error) {
				if idx, ok := importFuncMap[origTarget]; ok {
					return CallTarget{FuncIdx: idx}, nil
				}
				if origTarget < numImports {
					return CallTarget{}, fmt.Errorf("wasmsplit: unmapped host import %d", origTarget)
				}
				tDef := origTarget - numImports
				if idx, ok := localFuncIdx[tDef]; ok {
					return CallTarget{FuncIdx: idx}, nil
				}
				crossCalls++
				return CallTarget{
					Indirect:  true,
					TableSlot: int32(funcValueOffset + tDef),
					TypeIdx:   0,
				}, nil
			},
		})
		if err != nil {
			return nil, 0, err
		}
		sm.Bodies[pos] = rewritten
	}

	// Emit compact active element segments patching this chunk's functions back
	// into their original PC_F slots in the imported table. Adjacent original
	// indices coalesce into a single segment.
	for i := 0; i < len(chunkFuncs); {
		startDef := chunkFuncs[i]
		funcs := []uint32{localFuncIdx[startDef]}
		j := i + 1
		for j < len(chunkFuncs) && chunkFuncs[j] == chunkFuncs[j-1]+1 {
			funcs = append(funcs, localFuncIdx[chunkFuncs[j]])
			j++
		}
		sm.Elements = append(sm.Elements, ElementSegment{
			TableIdx: 0,
			Offset:   int32(funcValueOffset + startDef),
			Funcs:    funcs,
		})
		i = j
	}

	return sm, crossCalls, nil
}

// assignLazyChunks computes a sound lazy-chunk assignment for each defined
// function. It guarantees that no exported function, non-Go-ABI helper, or
// init()-reachable function is ever moved into a lazy chunk, and pulls in
// transitive helper packages exclusively called by one lazy chunk.
func assignLazyChunks(
	m *Module,
	numImports uint32,
	callGraph [][]uint32,
	mustPrimary []bool,
	specs []LazyChunkSpec,
) []string {
	numFuncs := len(m.Bodies)
	owner := make([]string, numFuncs)
	if len(specs) == 0 || len(m.FuncNames) == 0 {
		return owner
	}

	// 1. Mark every function reachable from critical entry points or package
	// init() functions so startup can never call an unloaded lazy chunk.
	startupPinned := make([]bool, numFuncs)
	var queue []uint32
	for i := range numFuncs {
		name := m.FuncNames[numImports+uint32(i)]
		if mustPrimary[i] || isStartupFunc(name) {
			startupPinned[i] = true
			queue = append(queue, uint32(i))
		}
	}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, target := range callGraph[cur] {
			if target < numImports {
				continue
			}
			tDef := target - numImports
			if !startupPinned[tDef] {
				startupPinned[tDef] = true
				queue = append(queue, tDef)
			}
		}
	}

	// 2. Normalize package/symbol matchers to match Go's wasm name section
	// encoding (cmd/link/internal/wasm: nameRegexp replaces [^\w.] with '_').
	type normSpec struct {
		name     string
		pkgPref  []string
		symNames []string
	}
	normSpecs := make([]normSpec, len(specs))
	for i, s := range specs {
		ns := normSpec{name: s.Name}
		for _, p := range s.Packages {
			p = strings.TrimSpace(p)
			if p != "" {
				ns.pkgPref = append(ns.pkgPref, sanitizeWasmName(p))
			}
		}
		for _, sym := range s.Symbols {
			sym = strings.TrimSpace(sym)
			if sym != "" {
				ns.symNames = append(ns.symNames, sanitizeWasmName(sym))
			}
		}
		normSpecs[i] = ns
	}

	// Direct matches from specs. If a function matches two different lazy chunks,
	// keep it in primary/boot so both chunks can call it.
	ambiguous := make([]bool, numFuncs)
	for i := range numFuncs {
		if startupPinned[i] {
			continue
		}
		name := m.FuncNames[numImports+uint32(i)]
		if name == "" {
			continue
		}
		for _, ns := range normSpecs {
			if matchesLazySpec(name, ns.pkgPref, ns.symNames) {
				if owner[i] == "" {
					owner[i] = ns.name
				} else if owner[i] != ns.name {
					owner[i] = ""
					ambiguous[i] = true
					break
				}
			}
		}
	}

	// 3. Package-level transitive ownership: if a non-lazy package is called
	// exclusively by functions owned by a single lazy chunk (and has no
	// startup-pinned functions and no callers from outside that chunk), pull
	// the whole transitive dependency package into that lazy chunk too.
	pkgOf := make([]string, numFuncs)
	pkgFuncs := map[string][]uint32{}
	pkgPinned := map[string]bool{}
	for i := range numFuncs {
		p := packageOfWasmName(m.FuncNames[numImports+uint32(i)])
		pkgOf[i] = p
		if p != "" {
			pkgFuncs[p] = append(pkgFuncs[p], uint32(i))
			if startupPinned[i] || ambiguous[i] || isPreferredPrimary(m.FuncNames[numImports+uint32(i)]) {
				pkgPinned[p] = true
			}
		}
	}

	// Fixed-point propagation across transitive dependency packages.
	for changed := true; changed; {
		changed = false
		pkgCaller := map[string]string{} // pkg -> single lazy chunk name, or "*" if mixed/primary
		for caller := range numFuncs {
			callerOwner := owner[caller] // "" means primary/boot
			for _, target := range callGraph[caller] {
				if target < numImports {
					continue
				}
				tDef := target - numImports
				tp := pkgOf[tDef]
				if tp == "" || tp == pkgOf[caller] {
					continue
				}
				prev, seen := pkgCaller[tp]
				if !seen {
					if callerOwner == "" {
						pkgCaller[tp] = "*"
					} else {
						pkgCaller[tp] = callerOwner
					}
				} else if prev != callerOwner {
					pkgCaller[tp] = "*"
				}
			}
		}
		for pkg, onlyChunk := range pkgCaller {
			if onlyChunk == "" || onlyChunk == "*" || pkgPinned[pkg] {
				continue
			}
			for _, defIdx := range pkgFuncs[pkg] {
				if !startupPinned[defIdx] && !ambiguous[defIdx] && owner[defIdx] == "" {
					owner[defIdx] = onlyChunk
					changed = true
				}
			}
		}
	}

	return owner
}

func splitDataSegments(segments []DataSegment, maxBytes int) []DataChunk {
	if len(segments) == 0 {
		return nil
	}
	if maxBytes <= 0 {
		var payload int
		for _, s := range segments {
			payload += len(s.Data)
		}
		return []DataChunk{{
			Name:         "data-0",
			Bytes:        EncodeDataBlob(segments),
			SegmentCount: len(segments),
			PayloadBytes: payload,
		}}
	}
	var out []DataChunk
	var cur []DataSegment
	curSize := 8
	curPayload := 0
	flush := func() {
		if len(cur) == 0 {
			return
		}
		out = append(out, DataChunk{
			Name:         fmt.Sprintf("data-%d", len(out)),
			Bytes:        EncodeDataBlob(cur),
			SegmentCount: len(cur),
			PayloadBytes: curPayload,
		})
		cur = nil
		curSize = 8
		curPayload = 0
	}
	for _, seg := range segments {
		// Split an oversized single segment cleanly across chunk boundaries.
		data := seg.Data
		off := seg.Offset
		for len(data) > 0 {
			avail := maxBytes - curSize - 8
			if avail <= 0 {
				flush()
				avail = max(maxBytes-16, 1024)
			}
			take := min(len(data), avail)
			cur = append(cur, DataSegment{MemIdx: 0, Offset: off, Data: data[:take]})
			curSize += 8 + take
			curPayload += take
			off += int32(take)
			data = data[take:]
			if curSize >= maxBytes {
				flush()
			}
		}
	}
	flush()
	return out
}

func isZeroInitExpr(expr []byte, valType byte) bool {
	if valType == valI32 {
		return len(expr) == 3 && expr[0] == 0x41 && expr[1] == 0x00 && expr[2] == 0x0b
	}
	if valType == valI64 {
		return len(expr) == 3 && expr[0] == 0x42 && expr[1] == 0x00 && expr[2] == 0x0b
	}
	return false
}

func isCriticalRuntimeFunc(name string) bool {
	return name == "_rt0_wasm_js" ||
		name == "wasm_pc_f_loop" ||
		name == "wasm_pc_f_loop_export" ||
		strings.HasPrefix(name, "wasm_export_") ||
		name == "go_buildid" ||
		name == "go:buildid"
}

func isStartupFunc(name string) bool {
	if name == "" {
		return false
	}
	if isCriticalRuntimeFunc(name) {
		return true
	}
	// Package init functions (e.g. "pkg.init", "pkg.init.0", "pkg.init_0")
	if strings.HasSuffix(name, ".init") || strings.Contains(name, ".init.") || strings.Contains(name, ".inittask") {
		return true
	}
	return false
}

func isPreferredPrimary(name string) bool {
	if name == "" {
		return true
	}
	for _, pref := range []string{
		"runtime.",
		"runtime_",
		"internal_",
		"syscall_js.",
		"sync.",
		"sync_",
		"reflect.",
		"type_.",
		"go_.",
		"main.",
	} {
		if strings.HasPrefix(name, pref) {
			return true
		}
	}
	return false
}

// sanitizeWasmName mirrors Go's cmd/link/internal/wasm nameRegexp (`[^\w.]` -> `_`).
func sanitizeWasmName(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := range len(s) {
		c := s[i]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' || c == '.' {
			b.WriteByte(c)
		} else {
			b.WriteByte('_')
		}
	}
	return b.String()
}

func matchesLazySpec(funcName string, pkgPrefs, symNames []string) bool {
	for _, p := range pkgPrefs {
		if strings.HasPrefix(funcName, p+".") || strings.HasPrefix(funcName, p+"_") {
			return true
		}
	}
	for _, s := range symNames {
		if funcName == s || strings.HasPrefix(funcName, s+".") || strings.HasPrefix(funcName, s+"_") {
			return true
		}
	}
	return false
}

// packageOfWasmName extracts the sanitized package prefix from a Go wasm
// function name (e.g. "github.com_nsgo_dev_nsgo_ui_editor.__Editor_.Render" ->
// "github.com_nsgo_dev_nsgo_ui_editor", "encoding_json.Marshal" -> "encoding_json").
func packageOfWasmName(name string) string {
	if name == "" {
		return ""
	}
	// A Go package path with a domain (e.g. "github.com/a/b.Fn") has dots
	// before the first path separator ('_' after sanitization). Standard
	// library and main packages have no dot before their first '_'.
	firstDot := strings.IndexByte(name, '.')
	if firstDot < 0 {
		return ""
	}
	firstUnder := strings.IndexByte(name, '_')
	if firstUnder < 0 || firstDot < firstUnder {
		// Either no underscore at all ("fmt.Println") or a domain dot before
		// the first slash ("github.com_foo_bar.Fn") or a symbol containing an
		// underscore ("main.my_fn"). If there is a later dot after the first
		// underscore and the leading segment isn't a known non-domain root,
		// treat the prefix up to the first underscore as a domain.
		prefix := name[:firstDot]
		if firstUnder > firstDot && prefix != "main" && prefix != "runtime" && prefix != "type" {
			if nextDot := strings.IndexByte(name[firstUnder:], '.'); nextDot >= 0 {
				return name[:firstUnder+nextDot]
			}
		}
		return prefix
	}
	// Underscore comes before the first dot (e.g. "encoding_json.Marshal" or
	// "internal_abi.__Type_.Size"). The package ends at the first dot.
	return name[:firstDot]
}
