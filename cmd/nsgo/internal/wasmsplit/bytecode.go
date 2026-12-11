package wasmsplit

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"slices"
)

const (
	// memRegBase is the linear-memory byte offset used by ModeMemRegs (Level 2)
	// to store Go's 8 wasm globals (SP, CTXT, g, RET0..3, PAUSE) when a host
	// cannot import/export mutable WebAssembly.Global values across instances.
	// Go's wasm_exec.js places argv/env starting at offset 4096 and linker data
	// starts at 4096+8192, leaving bytes [0..4095] completely reserved.
	memRegBase = 1024
)

// localDecl is one compressed local variable group in a Wasm function body.
type localDecl struct {
	count uint32
	typ   byte
}

func parseLocals(body []byte) ([]localDecl, int, error) {
	r := &reader{b: body}
	n, err := r.u32()
	if err != nil {
		return nil, 0, fmt.Errorf("wasmsplit: local decl count: %w", err)
	}
	decls := make([]localDecl, n)
	for i := range decls {
		cnt, err := r.u32()
		if err != nil {
			return nil, 0, fmt.Errorf("wasmsplit: local decl %d count: %w", i, err)
		}
		typ, err := r.byte()
		if err != nil {
			return nil, 0, fmt.Errorf("wasmsplit: local decl %d type: %w", i, err)
		}
		decls[i] = localDecl{count: cnt, typ: typ}
	}
	return decls, r.pos, nil
}

// ScanCalls returns all direct call target function indices referenced in a
// function body (deduplicated in encounter order).
func ScanCalls(body []byte) ([]uint32, error) {
	_, start, err := parseLocals(body)
	if err != nil {
		return nil, err
	}
	r := &reader{b: body, pos: start}
	seen := map[uint32]struct{}{}
	var out []uint32
	for r.pos < len(r.b) {
		op, err := r.byte()
		if err != nil {
			return nil, err
		}
		if op == 0x10 { // call
			target, err := r.u32()
			if err != nil {
				return nil, err
			}
			if _, ok := seen[target]; !ok {
				seen[target] = struct{}{}
				out = append(out, target)
			}
			continue
		}
		if err := skipImmediates(r, op); err != nil {
			return nil, err
		}
	}
	return out, nil
}

type bodyEventKind uint8

const (
	eventCall        bodyEventKind = iota // direct call (0x10), target is original Wasm func index
	eventCodeFuncRef                      // i64.const (PC_F<<16), target is defined func index
	eventDataFuncRef                      // i32/i64.const pointing to a data-segment funcval, target is defined func index
)

type bodyEvent struct {
	kind   bodyEventKind
	target uint32
}

type bodyScanResult struct {
	calls         []uint32
	events        []bodyEvent
	codeAddrTaken []uint32 // defined func indices referenced via i64.const (PC_F<<16)
	usesDeferred  bool
}

// scanBody scans a single function body in instruction order, collecting:
//   - deduplicated direct call targets (in first-encounter order),
//   - ordered call and function-value reference events (for boundary-aware
//     reachability analysis),
//   - defined functions whose PC (PC_F<<16) is taken directly as an i64.const,
//   - whether the body references a core.Deferred itab.
func scanBody(
	body []byte,
	selfDefIdx uint32,
	numFuncs int,
	dataAddrToFunc map[int64]uint32,
	deferredItabAddrs map[int64]bool,
) (bodyScanResult, error) {
	_, start, err := parseLocals(body)
	if err != nil {
		return bodyScanResult{}, err
	}
	r := &reader{b: body, pos: start}
	seenCall := map[uint32]struct{}{}
	seenCodeRef := map[uint32]struct{}{}
	maxPC := funcValueOffset + uint64(numFuncs)
	var res bodyScanResult
	for r.pos < len(r.b) {
		op, err := r.byte()
		if err != nil {
			return bodyScanResult{}, err
		}
		switch op {
		case 0x10: // call
			target, err := r.u32()
			if err != nil {
				return bodyScanResult{}, err
			}
			if _, ok := seenCall[target]; !ok {
				seenCall[target] = struct{}{}
				res.calls = append(res.calls, target)
			}
			res.events = append(res.events, bodyEvent{kind: eventCall, target: target})
		case 0x41: // i32.const
			v, err := r.s32()
			if err != nil {
				return bodyScanResult{}, err
			}
			if v > 0 {
				addr := int64(uint32(v))
				if deferredItabAddrs[addr] {
					res.usesDeferred = true
				}
				if defIdx, ok := dataAddrToFunc[addr]; ok {
					res.events = append(res.events, bodyEvent{kind: eventDataFuncRef, target: defIdx})
				}
			}
		case 0x42: // i64.const
			v, err := r.s64()
			if err != nil {
				return bodyScanResult{}, err
			}
			if v > 0 {
				if deferredItabAddrs[v] {
					res.usesDeferred = true
				}
				if defIdx, ok := dataAddrToFunc[v]; ok {
					res.events = append(res.events, bodyEvent{kind: eventDataFuncRef, target: defIdx})
				}
				uv := uint64(v)
				if uv&0xffff == 0 {
					pcF := uv >> 16
					if pcF >= funcValueOffset && pcF < maxPC {
						defIdx := uint32(pcF - funcValueOffset)
						// Every non-leaf Go js/wasm function pushes its own entry PC
						// ((funcValueOffset+self)<<16) in its morestack prologue;
						// ignore self-references here (taking a function's own value
						// goes through go:funcdesc in linear memory).
						if defIdx != selfDefIdx {
							if _, ok := seenCodeRef[defIdx]; !ok {
								seenCodeRef[defIdx] = struct{}{}
								res.codeAddrTaken = append(res.codeAddrTaken, defIdx)
							}
							res.events = append(res.events, bodyEvent{kind: eventCodeFuncRef, target: defIdx})
						}
					}
				}
			}
		default:
			if err := skipImmediates(r, op); err != nil {
				return bodyScanResult{}, err
			}
		}
	}
	return res, nil
}

// scanDataFuncRefs scans linear-memory data segments for 8-byte-aligned Go
// js/wasm function PCs (uint64((funcValueOffset + defIdx) << 16)), accounting
// for zero-runs omitted by Go's linker. It returns a boolean table indexed by
// defined function index and a map from each matching linear-memory address to
// its defined function index (used to resolve static funcval references).
func scanDataFuncRefs(data []DataSegment, numFuncs int) ([]bool, map[int64]uint32) {
	referenced := make([]bool, numFuncs)
	addrToFunc := make(map[int64]uint32)
	if len(data) == 0 || numFuncs == 0 {
		return referenced, addrToFunc
	}
	segs := make([]DataSegment, 0, len(data))
	for _, s := range data {
		if s.Offset >= 0 && len(s.Data) > 0 {
			segs = append(segs, s)
		}
	}
	slices.SortFunc(segs, func(a, b DataSegment) int {
		if a.Offset < b.Offset {
			return -1
		}
		if a.Offset > b.Offset {
			return 1
		}
		return 0
	})

	maxPC := funcValueOffset + uint64(numFuncs)
	var lastChecked int64 = -8
	curIdx := 0
	for si := range segs {
		seg := segs[si]
		segStart := int64(seg.Offset)
		segEnd := segStart + int64(len(seg.Data))
		startAddr := segStart &^ 7
		if startAddr <= lastChecked {
			startAddr = lastChecked + 8
		}
		endAddr := (segEnd - 1) &^ 7
		for addr := startAddr; addr <= endAddr; addr += 8 {
			lastChecked = addr
			for curIdx < len(segs) && int64(segs[curIdx].Offset)+int64(len(segs[curIdx].Data)) <= addr {
				curIdx++
			}
			var word [8]byte
			for k := curIdx; k < len(segs); k++ {
				ks := int64(segs[k].Offset)
				if ks >= addr+8 {
					break
				}
				ke := ks + int64(len(segs[k].Data))
				lo := max(addr, ks)
				hi := min(addr+8, ke)
				if lo < hi {
					copy(word[lo-addr:hi-addr], segs[k].Data[lo-ks:hi-ks])
				}
			}
			v := binary.LittleEndian.Uint64(word[:])
			if v&0xffff != 0 {
				continue
			}
			pcF := v >> 16
			if pcF >= funcValueOffset && pcF < maxPC {
				defIdx := uint32(pcF - funcValueOffset)
				referenced[defIdx] = true
				addrToFunc[addr] = defIdx
			}
		}
	}
	return referenced, addrToFunc
}

// buildTrapStubBody emits a Go-ABI (i32)->(i32) stub that invokes the imported
// diagnostic handler __nsgo.unloadedTrap(slotIdx) before executing unreachable.
func buildTrapStubBody(slotIdx int32, trapImportFuncIdx uint32) []byte {
	var b bytes.Buffer
	b.WriteByte(0x00) // 0 local declarations
	b.WriteByte(0x41) // i32.const slotIdx
	writeSleb(&b, int64(slotIdx))
	b.WriteByte(0x10) // call trapImportFuncIdx
	writeUleb(&b, uint64(trapImportFuncIdx))
	b.WriteByte(0x00) // unreachable (guarantees abort and satisfies i32 result)
	b.WriteByte(0x0b) // end
	return b.Bytes()
}

// CallTarget describes how a direct call to an original function index should
// be emitted in a rewritten module.
type CallTarget struct {
	// Indirect selects an indirect table call:
	//   i32.const TableSlot
	//   call_indirect TypeIdx 0
	// Used for cross-chunk calls to normal Go-ABI (i32)->(i32) functions.
	Indirect  bool
	FuncIdx   uint32 // used when !Indirect
	TableSlot int32  // used when Indirect
	TypeIdx   uint32 // used when Indirect (0 for Go-ABI functions)
}

// RewriteConfig controls function-body instruction rewriting.
type RewriteConfig struct {
	// ResolveCall maps an original Wasm function index to its rewritten call form.
	ResolveCall func(origFuncIdx uint32) (CallTarget, error)
	// LowerGlobals, when non-empty, lowers global.get/global.set for each
	// global index i (value type LowerGlobals[i]) to linear memory loads/stores
	// at memRegBase + i*8 (Level 2 / ModeMemRegs).
	LowerGlobals []byte
}

// RewriteFunc rewrites direct calls and (in ModeMemRegs) global accesses in a
// single WebAssembly function body.
func RewriteFunc(body []byte, numParams int, cfg RewriteConfig) ([]byte, error) {
	decls, codeStart, err := parseLocals(body)
	if err != nil {
		return nil, err
	}

	// Count existing locals so appended scratch locals (if ModeMemRegs needs
	// them for global.set) never shift existing local indices.
	totalLocals := uint32(numParams)
	for _, d := range decls {
		totalLocals += d.count
	}
	var needTmpI32, needTmpI64 bool
	var tmpI32, tmpI64 uint32
	if len(cfg.LowerGlobals) > 0 {
		if err := scanGlobalSets(body[codeStart:], cfg.LowerGlobals, &needTmpI32, &needTmpI64); err != nil {
			return nil, err
		}
		if needTmpI32 {
			tmpI32 = totalLocals
			totalLocals++
			decls = append(decls, localDecl{count: 1, typ: valI32})
		}
		if needTmpI64 {
			tmpI64 = totalLocals
			totalLocals++
			decls = append(decls, localDecl{count: 1, typ: valI64})
		}
	}

	var out bytes.Buffer
	out.Grow(len(body) + 32)
	writeUleb(&out, uint64(len(decls)))
	for _, d := range decls {
		writeUleb(&out, uint64(d.count))
		out.WriteByte(d.typ)
	}

	r := &reader{b: body, pos: codeStart}
	copyFrom := codeStart
	flush := func(upTo int) {
		if upTo > copyFrom {
			out.Write(body[copyFrom:upTo])
		}
	}

	for r.pos < len(r.b) {
		instrStart := r.pos
		op, err := r.byte()
		if err != nil {
			return nil, err
		}
		switch op {
		case 0x10: // call
			origIdx, err := r.u32()
			if err != nil {
				return nil, err
			}
			target, err := cfg.ResolveCall(origIdx)
			if err != nil {
				return nil, err
			}
			flush(instrStart)
			if target.Indirect {
				// Push table index onto the operand stack (pc_b is already on stack)
				// and dispatch through table 0 with Go's uniform (i32)->i32 signature.
				out.WriteByte(0x41) // i32.const
				writeSleb(&out, int64(target.TableSlot))
				out.WriteByte(0x11) // call_indirect
				writeUleb(&out, uint64(target.TypeIdx))
				writeUleb(&out, 0) // table 0
			} else {
				out.WriteByte(0x10) // call
				writeUleb(&out, uint64(target.FuncIdx))
			}
			copyFrom = r.pos

		case 0x23: // global.get
			gIdx, err := r.u32()
			if err != nil {
				return nil, err
			}
			if len(cfg.LowerGlobals) > 0 {
				if int(gIdx) >= len(cfg.LowerGlobals) {
					return nil, fmt.Errorf("wasmsplit: global.get index %d out of range", gIdx)
				}
				flush(instrStart)
				addr := int64(memRegBase + int(gIdx)*8)
				out.WriteByte(0x41) // i32.const addr
				writeSleb(&out, addr)
				switch cfg.LowerGlobals[gIdx] {
				case valI32:
					out.WriteByte(0x28) // i32.load
					writeUleb(&out, 2)  // align=4
					writeUleb(&out, 0)  // offset=0
				case valI64:
					out.WriteByte(0x29) // i64.load
					writeUleb(&out, 3)  // align=8
					writeUleb(&out, 0)  // offset=0
				default:
					return nil, fmt.Errorf("wasmsplit: unsupported lowered global type 0x%x", cfg.LowerGlobals[gIdx])
				}
				copyFrom = r.pos
			}

		case 0x24: // global.set
			gIdx, err := r.u32()
			if err != nil {
				return nil, err
			}
			if len(cfg.LowerGlobals) > 0 {
				if int(gIdx) >= len(cfg.LowerGlobals) {
					return nil, fmt.Errorf("wasmsplit: global.set index %d out of range", gIdx)
				}
				flush(instrStart)
				addr := int64(memRegBase + int(gIdx)*8)
				switch cfg.LowerGlobals[gIdx] {
				case valI32:
					out.WriteByte(0x21) // local.set tmpI32
					writeUleb(&out, uint64(tmpI32))
					out.WriteByte(0x41) // i32.const addr
					writeSleb(&out, addr)
					out.WriteByte(0x20) // local.get tmpI32
					writeUleb(&out, uint64(tmpI32))
					out.WriteByte(0x36) // i32.store
					writeUleb(&out, 2)  // align=4
					writeUleb(&out, 0)  // offset=0
				case valI64:
					out.WriteByte(0x21) // local.set tmpI64
					writeUleb(&out, uint64(tmpI64))
					out.WriteByte(0x41) // i32.const addr
					writeSleb(&out, addr)
					out.WriteByte(0x20) // local.get tmpI64
					writeUleb(&out, uint64(tmpI64))
					out.WriteByte(0x37) // i64.store
					writeUleb(&out, 3)  // align=8
					writeUleb(&out, 0)  // offset=0
				default:
					return nil, fmt.Errorf("wasmsplit: unsupported lowered global type 0x%x", cfg.LowerGlobals[gIdx])
				}
				copyFrom = r.pos
			}

		case 0xd2: // ref.func
			return nil, fmt.Errorf("wasmsplit: ref.func opcode is not supported in split modules")

		default:
			if err := skipImmediates(r, op); err != nil {
				return nil, err
			}
		}
	}
	flush(len(body))
	return out.Bytes(), nil
}

func scanGlobalSets(code []byte, globalTypes []byte, needI32, needI64 *bool) error {
	r := &reader{b: code}
	for r.pos < len(r.b) {
		op, err := r.byte()
		if err != nil {
			return err
		}
		if op == 0x24 { // global.set
			gIdx, err := r.u32()
			if err != nil {
				return err
			}
			if int(gIdx) >= len(globalTypes) {
				return fmt.Errorf("wasmsplit: global.set index %d out of range", gIdx)
			}
			switch globalTypes[gIdx] {
			case valI32:
				*needI32 = true
			case valI64:
				*needI64 = true
			}
			continue
		}
		if err := skipImmediates(r, op); err != nil {
			return err
		}
	}
	return nil
}

func skipMemArg(r *reader) error {
	if _, err := r.u32(); err != nil { // align
		return err
	}
	_, err := r.u32() // offset
	return err
}

func skipImmediates(r *reader, op byte) error {
	switch {
	case op == 0x00 || op == 0x01 || op == 0x05 || op == 0x0b || op == 0x0f || op == 0x1a || op == 0x1b:
		// unreachable, nop, else, end, return, drop, select
		return nil
	case op == 0x02 || op == 0x03 || op == 0x04:
		// block, loop, if: blocktype (s33)
		_, err := r.s64()
		return err
	case op == 0x0c || op == 0x0d:
		// br, br_if
		_, err := r.u32()
		return err
	case op == 0x0e:
		// br_table: vec(labelidx) + default labelidx
		n, err := r.u32()
		if err != nil {
			return err
		}
		for range n + 1 {
			if _, err := r.u32(); err != nil {
				return err
			}
		}
		return nil
	case op == 0x10:
		// call
		_, err := r.u32()
		return err
	case op == 0x11:
		// call_indirect: typeidx, tableidx
		if _, err := r.u32(); err != nil {
			return err
		}
		_, err := r.u32()
		return err
	case op == 0x1c:
		// typed select: vec(valtype)
		n, err := r.u32()
		if err != nil {
			return err
		}
		_, err = r.slice(int(n))
		return err
	case op >= 0x20 && op <= 0x26:
		// local.get/set/tee, global.get/set, table.get/set
		_, err := r.u32()
		return err
	case op >= 0x28 && op <= 0x3e:
		// scalar load/store
		return skipMemArg(r)
	case op == 0x3f || op == 0x40:
		// memory.size, memory.grow
		_, err := r.u32()
		return err
	case op == 0x41:
		_, err := r.s32()
		return err
	case op == 0x42:
		_, err := r.s64()
		return err
	case op == 0x43:
		_, err := r.slice(4)
		return err
	case op == 0x44:
		_, err := r.slice(8)
		return err
	case op >= 0x45 && op <= 0xc4:
		// all numeric, conversion, and sign-extension instructions
		return nil
	case op == 0xd0:
		// ref.null heaptype
		_, err := r.s64()
		return err
	case op == 0xd1:
		// ref.is_null
		return nil
	case op == 0xd2:
		// ref.func
		_, err := r.u32()
		return err
	case op == 0xfc:
		sub, err := r.u32()
		if err != nil {
			return err
		}
		switch sub {
		case 0, 1, 2, 3, 4, 5, 6, 7: // trunc_sat_*
			return nil
		case 8: // memory.init dataidx memidx
			if _, err := r.u32(); err != nil {
				return err
			}
			_, err := r.u32()
			return err
		case 9, 11, 13, 15, 16, 17: // data.drop, memory.fill, elem.drop, table.grow/size/fill
			_, err := r.u32()
			return err
		case 10, 12, 14: // memory.copy, table.init, table.copy
			if _, err := r.u32(); err != nil {
				return err
			}
			_, err := r.u32()
			return err
		default:
			return fmt.Errorf("wasmsplit: unsupported 0xfc sub-opcode %d", sub)
		}
	case op == 0xfd:
		sub, err := r.u32()
		if err != nil {
			return err
		}
		switch {
		case sub <= 11 || sub == 92 || sub == 93:
			// v128.load* / v128.store
			return skipMemArg(r)
		case sub == 12 || sub == 13:
			// v128.const / i8x16.shuffle
			_, err := r.slice(16)
			return err
		case sub >= 21 && sub <= 34:
			// extract_lane / replace_lane
			_, err := r.byte()
			return err
		case sub >= 84 && sub <= 91:
			// v128.load*_lane / v128.store*_lane
			if err := skipMemArg(r); err != nil {
				return err
			}
			_, err := r.byte()
			return err
		default:
			return nil
		}
	case op == 0xfe:
		sub, err := r.u32()
		if err != nil {
			return err
		}
		if sub == 0x03 { // atomic.fence
			_, err := r.byte()
			return err
		}
		return skipMemArg(r)
	default:
		return fmt.Errorf("wasmsplit: unsupported opcode 0x%02x", op)
	}
}
