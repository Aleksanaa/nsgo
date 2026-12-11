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

	// LoadChunkFuncs lists optional extra Go function names (in addition to
	// core.LoadChunk and core.Deferred) that act as lazy-chunk load boundaries
	// during non-lazy reachability analysis.
	LoadChunkFuncs []string
}

// UnloadedTrap maps a lazy function's indirect table slot (PC_F) to the lazy
// chunk name and Go symbol name that owns it, so __nsgo.unloadedTrap(slot) can
// report which symbol and chunk were missing.
type UnloadedTrap struct {
	Slot   int32  `json:"slot"`
	Chunk  string `json:"chunk"`
	Symbol string `json:"symbol"`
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
	Mode          Mode
	Primary       []byte
	BootChunks    []WasmChunk
	LazyChunks    []WasmChunk
	DataChunks    []DataChunk
	UnloadedTraps []UnloadedTrap
	Stats         Stats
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

	// Scan linear-memory data segments for Go js/wasm function PCs (itabs,
	// static funcvals, closures, init tasks) and locate core.Deferred itabs.
	dataFuncRefs, dataAddrToFunc := scanDataFuncRefs(m.Data, numFuncs)
	deferredItabAddrs := map[int64]bool{}
	for addr, defIdx := range dataAddrToFunc {
		if isDeferredRenderFunc(m.FuncNames[numImports+defIdx]) && addr >= 24 {
			// On 64-bit wasm, internal/abi.ITab has a 24-byte header
			// (Inter, Type, Hash, _) before Fun[0].
			deferredItabAddrs[addr-24] = true
		}
	}

	// Scan direct calls and function-value references of every defined function once.
	callGraph := make([][]uint32, numFuncs)
	bodyEvents := make([][]bodyEvent, numFuncs)
	codeAddrTaken := make([]bool, numFuncs)
	usesDeferred := make([]bool, numFuncs)
	for i, body := range m.Bodies {
		scan, err := scanBody(body, uint32(i), numFuncs, dataAddrToFunc, deferredItabAddrs)
		if err != nil {
			return nil, fmt.Errorf("wasmsplit: scan function %d (%s): %w", i, m.FuncNames[numImports+uint32(i)], err)
		}
		callGraph[i] = scan.calls
		bodyEvents[i] = scan.events
		usesDeferred[i] = scan.usesDeferred
		for _, refDef := range scan.codeAddrTaken {
			codeAddrTaken[refDef] = true
		}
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
	lazyOwner := assignLazyChunks(
		m,
		numImports,
		callGraph,
		bodyEvents,
		dataFuncRefs,
		codeAddrTaken,
		usesDeferred,
		mustPrimary,
		opts.LazyChunks,
		opts.LoadChunkFuncs,
	)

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
	totalLazyFuncs := 0
	for i := range numFuncs {
		if name := lazyOwner[i]; name != "" {
			idx := lazyIdxByName[name]
			lazyPlans[idx].funcs = append(lazyPlans[idx].funcs, uint32(i))
			totalLazyFuncs++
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
		// Estimate primary fixed overhead (sections other than code + kept data + lazy trap stubs).
		fixedOverhead := m.SectionSizes[secType] + m.SectionSizes[secImport] +
			m.SectionSizes[secTable] + m.SectionSizes[secMemory] +
			m.SectionSizes[secGlobal] + m.SectionSizes[secExport] +
			m.SectionSizes[secElement] + totalLazyFuncs*12 + 4096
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
	primaryMod, crossCalls, traps, err := buildPrimary(m, numImports, primaryFuncs, ownerChunk, lazyOwner, neededHelpers, keepDataInPrimary, lowerGlobals)
	if err != nil {
		return nil, err
	}
	res.Primary = primaryMod.Encode(opts.KeepNames)
	res.UnloadedTraps = traps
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

func ensureFuncType(types *[]FuncType, want FuncType) uint32 {
	for i, ft := range *types {
		if slices.Equal(ft.Params, want.Params) && slices.Equal(ft.Results, want.Results) {
			return uint32(i)
		}
	}
	idx := uint32(len(*types))
	*types = append(*types, want)
	return idx
}

func buildPrimary(
	m *Module,
	numImports uint32,
	primaryFuncs []uint32,
	ownerChunk []int,
	lazyOwner []string,
	neededHelpers map[uint32]bool,
	keepData bool,
	lowerGlobals []byte,
) (*Module, int, []UnloadedTrap, error) {
	pm := cloneModuleHeader(m)
	pm.Tables = slices.Clone(m.Tables)
	pm.Memories = slices.Clone(m.Memories)
	if len(lowerGlobals) == 0 {
		pm.Globals = slices.Clone(m.Globals)
	}
	if keepData {
		pm.Data = slices.Clone(m.Data)
	}

	// Preserve existing imported function names and append the diagnostic trap
	// import __nsgo.unloadedTrap(slotIdx: i32) -> (). Appending after all
	// original imports keeps original import indices 0..numImports-1 unchanged
	// while shifting defined function indices in primary by +1.
	for i := range numImports {
		if name, ok := m.FuncNames[i]; ok {
			pm.FuncNames[i] = name
		}
	}
	trapImportTypeIdx := ensureFuncType(&pm.Types, FuncType{Params: []byte{valI32}})
	trapImportFuncIdx := numImports
	pm.Imports = append(pm.Imports, Import{
		Module:  "__nsgo",
		Name:    "unloadedTrap",
		Kind:    kindFunc,
		TypeIdx: trapImportTypeIdx,
	})
	pm.FuncNames[trapImportFuncIdx] = "__nsgo.unloadedTrap"
	primaryNumImports := numImports + 1

	// Map original defined func index -> new Wasm func index in primary.
	newFuncIdx := make(map[uint32]uint32, len(primaryFuncs))
	pm.FuncTypes = make([]uint32, 0, len(primaryFuncs)+1)
	pm.Bodies = make([][]byte, 0, len(primaryFuncs)+1)
	for pos, defIdx := range primaryFuncs {
		origIdx := numImports + defIdx
		newIdx := primaryNumImports + uint32(pos)
		newFuncIdx[defIdx] = newIdx
		pm.FuncTypes = append(pm.FuncTypes, m.FuncTypes[defIdx])
		if name, ok := m.FuncNames[origIdx]; ok {
			pm.FuncNames[newIdx] = name
		}
	}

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
			return nil, 0, nil, err
		}
		pm.Bodies = append(pm.Bodies, rewritten)
	}

	// Append a shared diagnostic trap stub for boot-chunk slots (instantiated
	// before Go runs) and per-slot diagnostic trap stubs for every lazy
	// function so calling an unloaded lazy function reports its exact slot,
	// symbol, and chunk name via __nsgo.unloadedTrap(slotIdx) before trapping.
	bootTrapIdx := primaryNumImports + uint32(len(pm.FuncTypes))
	pm.FuncTypes = append(pm.FuncTypes, 0)
	pm.FuncNames[bootTrapIdx] = "__nsgo_unloaded_chunk_trap"
	pm.Bodies = append(pm.Bodies, buildTrapStubBody(-1, trapImportFuncIdx))

	lazyStubIdx := map[uint32]uint32{}
	var traps []UnloadedTrap
	for defIdx := range uint32(len(m.Bodies)) {
		chunkName := lazyOwner[defIdx]
		if chunkName == "" {
			continue
		}
		slot := int32(funcValueOffset + defIdx)
		stubIdx := primaryNumImports + uint32(len(pm.FuncTypes))
		pm.FuncTypes = append(pm.FuncTypes, 0)
		pm.FuncNames[stubIdx] = fmt.Sprintf("__nsgo_unloaded_chunk_trap_%d", slot)
		pm.Bodies = append(pm.Bodies, buildTrapStubBody(slot, trapImportFuncIdx))
		lazyStubIdx[defIdx] = stubIdx
		traps = append(traps, UnloadedTrap{
			Slot:   slot,
			Chunk:  chunkName,
			Symbol: m.FuncNames[numImports+defIdx],
		})
	}

	// Remap original exports and append shared-state exports for secondary chunks.
	for _, exp := range m.Exports {
		e := exp
		if e.Kind == kindFunc && e.Index >= numImports {
			defIdx := e.Index - numImports
			idx, ok := newFuncIdx[defIdx]
			if !ok {
				return nil, 0, nil, fmt.Errorf("wasmsplit: exported function %q was moved out of primary", e.Name)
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
			return nil, 0, nil, fmt.Errorf("wasmsplit: helper function %d missing from primary", origIdx)
		}
		pm.Exports = append(pm.Exports, Export{
			Name:  fmt.Sprintf("__nsgo_f%d", origIdx),
			Kind:  kindFunc,
			Index: idx,
		})
	}

	// Populate the table with primary's functions and diagnostic trap stubs for split slots.
	elemFuncs := make([]uint32, len(m.Bodies))
	for i := range m.Bodies {
		if ownerChunk[i] == 0 {
			elemFuncs[i] = newFuncIdx[uint32(i)]
		} else if stubIdx, ok := lazyStubIdx[uint32(i)]; ok {
			elemFuncs[i] = stubIdx
		} else {
			elemFuncs[i] = bootTrapIdx
		}
	}
	pm.Elements = []ElementSegment{{
		TableIdx: 0,
		Offset:   funcValueOffset,
		Funcs:    elemFuncs,
	}}

	return pm, crossCalls, traps, nil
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
// function. It guarantees that:
//  1. No exported function, non-Go-ABI helper, init()-reachable function, or
//     function reachable from main.main / runtime.main before a core.LoadChunk
//     or core.Deferred boundary is ever moved into a lazy chunk.
//  2. Transitive package absorption only pulls in pure non-address-taken,
//     non-method helper packages exclusively called by one lazy chunk, so
//     shared packages implementing interfaces or closures used via indirect
//     calls always stay in primary.
func assignLazyChunks(
	m *Module,
	numImports uint32,
	callGraph [][]uint32,
	bodyEvents [][]bodyEvent,
	dataFuncRefs []bool,
	codeAddrTaken []bool,
	usesDeferred []bool,
	mustPrimary []bool,
	specs []LazyChunkSpec,
	extraBoundaryFuncs []string,
) []string {
	numFuncs := len(m.Bodies)
	owner := make([]string, numFuncs)
	if len(specs) == 0 || len(m.FuncNames) == 0 {
		return owner
	}

	// 0. Normalize package/symbol matchers to match Go's wasm name section
	// encoding (cmd/link/internal/wasm: nameRegexp replaces [^\w.] with '_'),
	// and classify direct spec matches up front so reachability knows which
	// function-value references cross a lazy spec boundary.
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

	directOwner := make([]string, numFuncs)
	ambiguous := make([]bool, numFuncs)
	for i := range numFuncs {
		name := m.FuncNames[numImports+uint32(i)]
		if name == "" {
			continue
		}
		for _, ns := range normSpecs {
			if matchesLazySpec(name, ns.pkgPref, ns.symNames) {
				if directOwner[i] == "" {
					directOwner[i] = ns.name
				} else if directOwner[i] != ns.name {
					directOwner[i] = ""
					ambiguous[i] = true
					break
				}
			}
		}
	}

	extraBoundaries := map[string]bool{}
	for _, fn := range extraBoundaryFuncs {
		fn = strings.TrimSpace(fn)
		if fn != "" {
			extraBoundaries[sanitizeWasmName(fn)] = true
		}
	}
	isBoundary := make([]bool, numFuncs)
	for i := range numFuncs {
		isBoundary[i] = isChunkLoadBoundaryFunc(m.FuncNames[numImports+uint32(i)], extraBoundaries)
	}

	// 1. Compute full non-lazy reachability from mustPrimary, startup init()
	// functions, and main.main / runtime.main, stopping traversal inside a
	// function when it invokes core.LoadChunk (or a declared chunk loader) and
	// not crossing into lazy-matched function values (core.Deferred.Content).
	primaryPinned := make([]bool, numFuncs)
	var queue []uint32
	for i := range numFuncs {
		name := m.FuncNames[numImports+uint32(i)]
		if mustPrimary[i] || isStartupFunc(name) || isMainEntryFunc(name) {
			primaryPinned[i] = true
			queue = append(queue, uint32(i))
		}
	}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		curName := m.FuncNames[numImports+cur]
		curStartup := isStartupFunc(curName)
		curDeferred := usesDeferred[cur]
		for _, ev := range bodyEvents[cur] {
			switch ev.kind {
			case eventCall:
				if ev.target < numImports {
					continue
				}
				tDef := ev.target - numImports
				if !primaryPinned[tDef] {
					primaryPinned[tDef] = true
					queue = append(queue, tDef)
				}
				// Stop tracing subsequent calls in this function once it has
				// invoked a chunk-load boundary (e.g. core.LoadChunk).
				if isBoundary[tDef] {
					goto nextFunc
				}
			case eventCodeFuncRef, eventDataFuncRef:
				refDef := ev.target
				if primaryPinned[refDef] {
					continue
				}
				refName := m.FuncNames[numImports+refDef]
				if curStartup {
					primaryPinned[refDef] = true
					queue = append(queue, refDef)
					continue
				}
				if directOwner[refDef] != "" {
					// Keep lazy-spec function values (such as core.Deferred.Content)
					// lazy unless they are sub-closures of an already-pinned function
					// (e.g. a goroutine or defer inside a pinned helper in a lazy pkg).
					if !curDeferred && isSubClosureOf(refName, curName) {
						primaryPinned[refDef] = true
						queue = append(queue, refDef)
					}
					continue
				}
				// Follow non-lazy function values (such as nsgo.Run(app.Root) or
				// boot goroutines), except anonymous sub-closures of a function
				// constructing core.Deferred which may wrap deferred lazy calls.
				if curDeferred && isSubClosureOf(refName, curName) {
					continue
				}
				primaryPinned[refDef] = true
				queue = append(queue, refDef)
			}
		}
	nextFunc:
	}

	// 2. Direct matches from specs. Functions reachable from non-lazy code or
	// matching two different lazy chunks stay in primary/boot.
	for i := range numFuncs {
		if primaryPinned[i] || ambiguous[i] || directOwner[i] == "" {
			continue
		}
		owner[i] = directOwner[i]
	}

	// 3. Package-level transitive ownership: pull an undeclared dependency
	// package into a single lazy chunk ONLY when:
	//   - it is called exclusively by functions owned by that lazy chunk,
	//   - none of its functions are primary-pinned, ambiguous, or preferred primary,
	//   - none of its functions are address-taken (referenced in linear-memory
	//     data segments like itabs/funcvals/init tasks or via i64.const) or
	//     methods that could be invoked indirectly through interfaces/reflect.
	pkgOf := make([]string, numFuncs)
	pkgFuncs := map[string][]uint32{}
	pkgPinned := map[string]bool{}
	for i := range numFuncs {
		name := m.FuncNames[numImports+uint32(i)]
		p := packageOfWasmName(name)
		pkgOf[i] = p
		if p != "" {
			pkgFuncs[p] = append(pkgFuncs[p], uint32(i))
			if primaryPinned[i] || ambiguous[i] || isPreferredPrimary(name) ||
				dataFuncRefs[i] || codeAddrTaken[i] || isMethodWasmName(p, name) {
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
				if !primaryPinned[defIdx] && !ambiguous[defIdx] && owner[defIdx] == "" {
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

func isMainEntryFunc(name string) bool {
	return name == "main.main" || name == "runtime.main"
}

func isDeferredRenderFunc(name string) bool {
	return name == "github.com_nsgo_dev_nsgo_core.Deferred.Render" ||
		name == "github.com_nsgo_dev_nsgo_core.__Deferred_.Render"
}

func isChunkLoadBoundaryFunc(name string, extra map[string]bool) bool {
	if name == "" {
		return false
	}
	switch name {
	case "github.com_nsgo_dev_nsgo_core.LoadChunk",
		"github.com_nsgo_dev_nsgo_internal_platform_web.wasmChunkLoader.LoadChunk",
		"github.com_nsgo_dev_nsgo_internal_platform_web.__wasmChunkLoader_.LoadChunk",
		"github.com_nsgo_dev_nsgo_internal_platform_miniprogram.mpChunkLoader.LoadChunk",
		"github.com_nsgo_dev_nsgo_internal_platform_miniprogram.__mpChunkLoader_.LoadChunk",
		"github.com_nsgo_dev_nsgo_internal_platform_harmonyos.harmonyChunkLoader.LoadChunk",
		"github.com_nsgo_dev_nsgo_internal_platform_harmonyos.__harmonyChunkLoader_.LoadChunk":
		return true
	}
	return extra[name]
}

// isSubClosureOf reports whether childName is a compiler-generated closure or
// defer/go wrapper nested inside parentName (e.g. "pkg.Fn.func1", "pkg.Fn.deferwrap1").
func isSubClosureOf(childName, parentName string) bool {
	if parentName == "" || !strings.HasPrefix(childName, parentName+".") {
		return false
	}
	return isSyntheticFuncSuffix(childName[len(parentName)+1:])
}

// isMethodWasmName reports whether a sanitized Go wasm function name denotes a
// method (or method-value wrapper) on a type in pkg.
func isMethodWasmName(pkg, name string) bool {
	if pkg == "" || !strings.HasPrefix(name, pkg+".") {
		return false
	}
	rest := name[len(pkg)+1:]
	if rest == "" {
		return false
	}
	if strings.HasPrefix(rest, "__") || strings.HasSuffix(rest, "_fm") {
		return true
	}
	before, after, ok := strings.Cut(rest, ".")
	if !ok {
		return false
	}
	// Generic top-level functions look like "Map_go.shape.int_" (optionally
	// followed by ".func1"), whereas generic value-receiver methods carry an
	// extra ".Method" after the closing "_" ("Box_go.shape.int_.Get").
	if strings.HasSuffix(before, "_go") && strings.HasPrefix(after, "shape.") {
		_, tail, ok := strings.Cut(after, "_.")
		if !ok {
			return false
		}
		after = tail
	}
	return !isSyntheticFuncSuffix(after)
}

func isSyntheticFuncSuffix(s string) bool {
	if s == "" {
		return true
	}
	seg, _, _ := strings.Cut(s, ".")
	if seg == "" {
		return true
	}
	for _, pref := range []string{"func", "deferwrap", "gowrap", "rangeyield"} {
		if rest, ok := strings.CutPrefix(seg, pref); ok && isAllDigits(rest) {
			return true
		}
	}
	return isAllDigits(seg)
}

func isAllDigits(s string) bool {
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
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
