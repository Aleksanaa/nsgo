// Package wasmsplit splits a Go-compiled WebAssembly module (GOOS=js,
// GOARCH=wasm) into a primary module, optional boot/lazy secondary WebAssembly
// modules sharing the same linear memory and indirect function table, and
// optional externalized linear-memory data chunks.
//
// Go's wasm linker gives every normal Go function the uniform ABI
// (param i32) (result i32) and assigns each defined function i to slot
// 0x1000+i in a single indirect function table. Because goroutine unwind,
// resume (wasm_pc_f_loop), stack traces, pclntab, closures and interface tables
// all address functions by that table slot (PC_F), moving functions into
// secondary modules that populate their original table slots leaves the Go
// runtime completely unchanged.
package wasmsplit

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

const (
	// funcValueOffset matches Go's cmd/link/internal/wasm.funcValueOffset:
	// defined function i lives at indirect table slot funcValueOffset+i.
	funcValueOffset = 0x1000

	// Section IDs from the WebAssembly binary specification.
	secCustom   = 0
	secType     = 1
	secImport   = 2
	secFunction = 3
	secTable    = 4
	secMemory   = 5
	secGlobal   = 6
	secExport   = 7
	secStart    = 8
	secElement  = 9
	secCode     = 10
	secData     = 11
	secDataCnt  = 12

	// Import / export descriptor kinds.
	kindFunc   = 0x00
	kindTable  = 0x01
	kindMemory = 0x02
	kindGlobal = 0x03

	// Value types.
	valI32  = 0x7f
	valI64  = 0x7e
	valF32  = 0x7d
	valF64  = 0x7c
	valV128 = 0x7b
	valFunc = 0x70
)

var wasmMagic = []byte{0x00, 0x61, 0x73, 0x6d, 0x01, 0x00, 0x00, 0x00}

// Module is a parsed WebAssembly binary suitable for Go js/wasm splitting.
type Module struct {
	Types        []FuncType
	Imports      []Import
	FuncTypes    []uint32 // type index for each defined function
	Tables       []Table
	Memories     []Limits
	Globals      []Global
	Exports      []Export
	Start        *uint32
	Elements     []ElementSegment
	Bodies       [][]byte // raw function bodies (locals + instructions + end)
	Data         []DataSegment
	FuncNames    map[uint32]string // from custom "name" section (funcIdx -> name)
	CustomBefore []CustomSection   // preserved custom sections (e.g. go:buildid)
	CustomAfter  []CustomSection   // trailing custom sections (e.g. producers)
	SectionSizes map[uint8]int     // byte size of each section in the input
	RawSize      int
}

// FuncType is a WebAssembly function signature.
type FuncType struct {
	Params  []byte
	Results []byte
}

// Import is a WebAssembly module import entry.
type Import struct {
	Module    string
	Name      string
	Kind      byte
	TypeIdx   uint32 // kindFunc
	Table     Table  // kindTable
	Memory    Limits // kindMemory
	GlobalVal byte   // kindGlobal
	GlobalMut byte   // kindGlobal
}

// Limits describes WebAssembly table or memory limits.
type Limits struct {
	HasMax bool
	Min    uint32
	Max    uint32
}

// Table is a WebAssembly table declaration.
type Table struct {
	ElemType byte
	Limits   Limits
}

// Global is a WebAssembly global variable declaration.
type Global struct {
	ValType byte
	Mutable byte
	Init    []byte // init expr including terminating 0x0b
}

// Export is a WebAssembly export entry.
type Export struct {
	Name  string
	Kind  byte
	Index uint32
}

// ElementSegment is an active table element initializer targeting table 0.
type ElementSegment struct {
	TableIdx uint32
	Offset   int32
	Funcs    []uint32
}

// DataSegment is an active linear-memory data initializer targeting memory 0.
type DataSegment struct {
	MemIdx uint32
	Offset int32
	Data   []byte
}

// CustomSection is a WebAssembly custom section.
type CustomSection struct {
	Name string
	Data []byte
}

// NumFuncImports returns the number of imported functions in m.
func (m *Module) NumFuncImports() uint32 {
	var n uint32
	for _, imp := range m.Imports {
		if imp.Kind == kindFunc {
			n++
		}
	}
	return n
}

// Parse decodes a WebAssembly binary into a Module.
func Parse(src []byte) (*Module, error) {
	if len(src) < len(wasmMagic) || !bytes.Equal(src[:len(wasmMagic)], wasmMagic) {
		return nil, errors.New("wasmsplit: input is not a WebAssembly 1.0 binary")
	}
	r := &reader{b: src, pos: len(wasmMagic)}
	m := &Module{
		FuncNames:    map[uint32]string{},
		SectionSizes: map[uint8]int{},
		RawSize:      len(src),
	}
	seenStandard := false
	for r.pos < len(r.b) {
		id, err := r.byte()
		if err != nil {
			return nil, fmt.Errorf("wasmsplit: section id: %w", err)
		}
		size, err := r.u32()
		if err != nil {
			return nil, fmt.Errorf("wasmsplit: section %d size: %w", id, err)
		}
		payload, err := r.slice(int(size))
		if err != nil {
			return nil, fmt.Errorf("wasmsplit: section %d payload: %w", id, err)
		}
		m.SectionSizes[id] += int(size)
		sr := &reader{b: payload}
		switch id {
		case secCustom:
			name, err := sr.name()
			if err != nil {
				return nil, fmt.Errorf("wasmsplit: custom section name: %w", err)
			}
			rest := sr.rest()
			if name == "name" {
				if err := parseNameSection(rest, m.FuncNames); err != nil {
					return nil, err
				}
			} else if !seenStandard {
				m.CustomBefore = append(m.CustomBefore, CustomSection{Name: name, Data: rest})
			} else {
				m.CustomAfter = append(m.CustomAfter, CustomSection{Name: name, Data: rest})
			}
		case secType:
			seenStandard = true
			n, err := sr.u32()
			if err != nil {
				return nil, err
			}
			m.Types = make([]FuncType, n)
			for i := range m.Types {
				tag, err := sr.byte()
				if err != nil || tag != 0x60 {
					return nil, fmt.Errorf("wasmsplit: expected func type 0x60, got 0x%x", tag)
				}
				np, err := sr.u32()
				if err != nil {
					return nil, err
				}
				params, err := sr.slice(int(np))
				if err != nil {
					return nil, err
				}
				nr, err := sr.u32()
				if err != nil {
					return nil, err
				}
				results, err := sr.slice(int(nr))
				if err != nil {
					return nil, err
				}
				m.Types[i] = FuncType{Params: params, Results: results}
			}
		case secImport:
			seenStandard = true
			n, err := sr.u32()
			if err != nil {
				return nil, err
			}
			m.Imports = make([]Import, n)
			for i := range m.Imports {
				mod, err := sr.name()
				if err != nil {
					return nil, err
				}
				name, err := sr.name()
				if err != nil {
					return nil, err
				}
				kind, err := sr.byte()
				if err != nil {
					return nil, err
				}
				imp := Import{Module: mod, Name: name, Kind: kind}
				switch kind {
				case kindFunc:
					imp.TypeIdx, err = sr.u32()
				case kindTable:
					imp.Table, err = sr.table()
				case kindMemory:
					imp.Memory, err = sr.limits()
				case kindGlobal:
					imp.GlobalVal, err = sr.byte()
					if err == nil {
						imp.GlobalMut, err = sr.byte()
					}
				default:
					return nil, fmt.Errorf("wasmsplit: unsupported import kind 0x%x", kind)
				}
				if err != nil {
					return nil, err
				}
				m.Imports[i] = imp
			}
		case secFunction:
			seenStandard = true
			n, err := sr.u32()
			if err != nil {
				return nil, err
			}
			m.FuncTypes = make([]uint32, n)
			for i := range m.FuncTypes {
				m.FuncTypes[i], err = sr.u32()
				if err != nil {
					return nil, err
				}
			}
		case secTable:
			seenStandard = true
			n, err := sr.u32()
			if err != nil {
				return nil, err
			}
			m.Tables = make([]Table, n)
			for i := range m.Tables {
				m.Tables[i], err = sr.table()
				if err != nil {
					return nil, err
				}
			}
		case secMemory:
			seenStandard = true
			n, err := sr.u32()
			if err != nil {
				return nil, err
			}
			m.Memories = make([]Limits, n)
			for i := range m.Memories {
				m.Memories[i], err = sr.limits()
				if err != nil {
					return nil, err
				}
			}
		case secGlobal:
			seenStandard = true
			n, err := sr.u32()
			if err != nil {
				return nil, err
			}
			m.Globals = make([]Global, n)
			for i := range m.Globals {
				vt, err := sr.byte()
				if err != nil {
					return nil, err
				}
				mut, err := sr.byte()
				if err != nil {
					return nil, err
				}
				initExpr, err := sr.readConstExpr()
				if err != nil {
					return nil, err
				}
				m.Globals[i] = Global{ValType: vt, Mutable: mut, Init: initExpr}
			}
		case secExport:
			seenStandard = true
			n, err := sr.u32()
			if err != nil {
				return nil, err
			}
			m.Exports = make([]Export, n)
			for i := range m.Exports {
				name, err := sr.name()
				if err != nil {
					return nil, err
				}
				kind, err := sr.byte()
				if err != nil {
					return nil, err
				}
				idx, err := sr.u32()
				if err != nil {
					return nil, err
				}
				m.Exports[i] = Export{Name: name, Kind: kind, Index: idx}
			}
		case secStart:
			seenStandard = true
			idx, err := sr.u32()
			if err != nil {
				return nil, err
			}
			m.Start = &idx
		case secElement:
			seenStandard = true
			n, err := sr.u32()
			if err != nil {
				return nil, err
			}
			m.Elements = make([]ElementSegment, n)
			for i := range m.Elements {
				flags, err := sr.u32()
				if err != nil {
					return nil, err
				}
				if flags != 0 {
					return nil, fmt.Errorf("wasmsplit: unsupported element segment flags %d", flags)
				}
				off, err := sr.readI32InitExpr()
				if err != nil {
					return nil, err
				}
				nf, err := sr.u32()
				if err != nil {
					return nil, err
				}
				funcs := make([]uint32, nf)
				for j := range funcs {
					funcs[j], err = sr.u32()
					if err != nil {
						return nil, err
					}
				}
				m.Elements[i] = ElementSegment{TableIdx: 0, Offset: off, Funcs: funcs}
			}
		case secCode:
			seenStandard = true
			n, err := sr.u32()
			if err != nil {
				return nil, err
			}
			m.Bodies = make([][]byte, n)
			for i := range m.Bodies {
				bs, err := sr.u32()
				if err != nil {
					return nil, err
				}
				m.Bodies[i], err = sr.slice(int(bs))
				if err != nil {
					return nil, err
				}
			}
		case secData:
			seenStandard = true
			n, err := sr.u32()
			if err != nil {
				return nil, err
			}
			m.Data = make([]DataSegment, n)
			for i := range m.Data {
				flags, err := sr.u32()
				if err != nil {
					return nil, err
				}
				if flags != 0 {
					return nil, fmt.Errorf("wasmsplit: unsupported data segment flags %d", flags)
				}
				off, err := sr.readI32InitExpr()
				if err != nil {
					return nil, err
				}
				dl, err := sr.u32()
				if err != nil {
					return nil, err
				}
				data, err := sr.slice(int(dl))
				if err != nil {
					return nil, err
				}
				m.Data[i] = DataSegment{MemIdx: 0, Offset: off, Data: data}
			}
		case secDataCnt:
			seenStandard = true
			// Ignored on parse; reconstructed only if needed.
		default:
			return nil, fmt.Errorf("wasmsplit: unknown section id %d", id)
		}
	}
	if len(m.FuncTypes) != len(m.Bodies) {
		return nil, fmt.Errorf("wasmsplit: function section count (%d) != code section count (%d)", len(m.FuncTypes), len(m.Bodies))
	}
	return m, nil
}

func parseNameSection(data []byte, out map[uint32]string) error {
	r := &reader{b: data}
	for r.pos < len(r.b) {
		subID, err := r.byte()
		if err != nil {
			return err
		}
		size, err := r.u32()
		if err != nil {
			return err
		}
		sub, err := r.slice(int(size))
		if err != nil {
			return err
		}
		if subID != 0x01 {
			continue
		}
		sr := &reader{b: sub}
		n, err := sr.u32()
		if err != nil {
			return err
		}
		for range n {
			idx, err := sr.u32()
			if err != nil {
				return err
			}
			name, err := sr.name()
			if err != nil {
				return err
			}
			out[idx] = name
		}
	}
	return nil
}

// Encode serializes m into a valid WebAssembly 1.0 binary.
func (m *Module) Encode(includeNames bool) []byte {
	var out bytes.Buffer
	out.Write(wasmMagic)

	for _, c := range m.CustomBefore {
		writeCustomSection(&out, c.Name, c.Data)
	}
	if len(m.Types) > 0 {
		var sec bytes.Buffer
		writeUleb(&sec, uint64(len(m.Types)))
		for _, t := range m.Types {
			sec.WriteByte(0x60)
			writeUleb(&sec, uint64(len(t.Params)))
			sec.Write(t.Params)
			writeUleb(&sec, uint64(len(t.Results)))
			sec.Write(t.Results)
		}
		writeSection(&out, secType, sec.Bytes())
	}
	if len(m.Imports) > 0 {
		var sec bytes.Buffer
		writeUleb(&sec, uint64(len(m.Imports)))
		for _, imp := range m.Imports {
			writeStr(&sec, imp.Module)
			writeStr(&sec, imp.Name)
			sec.WriteByte(imp.Kind)
			switch imp.Kind {
			case kindFunc:
				writeUleb(&sec, uint64(imp.TypeIdx))
			case kindTable:
				writeTable(&sec, imp.Table)
			case kindMemory:
				writeLimits(&sec, imp.Memory)
			case kindGlobal:
				sec.WriteByte(imp.GlobalVal)
				sec.WriteByte(imp.GlobalMut)
			}
		}
		writeSection(&out, secImport, sec.Bytes())
	}
	if len(m.FuncTypes) > 0 {
		var sec bytes.Buffer
		writeUleb(&sec, uint64(len(m.FuncTypes)))
		for _, ti := range m.FuncTypes {
			writeUleb(&sec, uint64(ti))
		}
		writeSection(&out, secFunction, sec.Bytes())
	}
	if len(m.Tables) > 0 {
		var sec bytes.Buffer
		writeUleb(&sec, uint64(len(m.Tables)))
		for _, t := range m.Tables {
			writeTable(&sec, t)
		}
		writeSection(&out, secTable, sec.Bytes())
	}
	if len(m.Memories) > 0 {
		var sec bytes.Buffer
		writeUleb(&sec, uint64(len(m.Memories)))
		for _, mem := range m.Memories {
			writeLimits(&sec, mem)
		}
		writeSection(&out, secMemory, sec.Bytes())
	}
	if len(m.Globals) > 0 {
		var sec bytes.Buffer
		writeUleb(&sec, uint64(len(m.Globals)))
		for _, g := range m.Globals {
			sec.WriteByte(g.ValType)
			sec.WriteByte(g.Mutable)
			sec.Write(g.Init)
		}
		writeSection(&out, secGlobal, sec.Bytes())
	}
	if len(m.Exports) > 0 {
		var sec bytes.Buffer
		writeUleb(&sec, uint64(len(m.Exports)))
		for _, exp := range m.Exports {
			writeStr(&sec, exp.Name)
			sec.WriteByte(exp.Kind)
			writeUleb(&sec, uint64(exp.Index))
		}
		writeSection(&out, secExport, sec.Bytes())
	}
	if m.Start != nil {
		var sec bytes.Buffer
		writeUleb(&sec, uint64(*m.Start))
		writeSection(&out, secStart, sec.Bytes())
	}
	if len(m.Elements) > 0 {
		var sec bytes.Buffer
		writeUleb(&sec, uint64(len(m.Elements)))
		for _, elem := range m.Elements {
			writeUleb(&sec, uint64(elem.TableIdx))
			sec.WriteByte(0x41) // i32.const
			writeSleb(&sec, int64(elem.Offset))
			sec.WriteByte(0x0b) // end
			writeUleb(&sec, uint64(len(elem.Funcs)))
			for _, f := range elem.Funcs {
				writeUleb(&sec, uint64(f))
			}
		}
		writeSection(&out, secElement, sec.Bytes())
	}
	if len(m.Bodies) > 0 {
		var sec bytes.Buffer
		writeUleb(&sec, uint64(len(m.Bodies)))
		for _, body := range m.Bodies {
			writeUleb(&sec, uint64(len(body)))
			sec.Write(body)
		}
		writeSection(&out, secCode, sec.Bytes())
	}
	if len(m.Data) > 0 {
		var sec bytes.Buffer
		writeUleb(&sec, uint64(len(m.Data)))
		for _, seg := range m.Data {
			writeUleb(&sec, uint64(seg.MemIdx))
			sec.WriteByte(0x41) // i32.const
			writeSleb(&sec, int64(seg.Offset))
			sec.WriteByte(0x0b) // end
			writeUleb(&sec, uint64(len(seg.Data)))
			sec.Write(seg.Data)
		}
		writeSection(&out, secData, sec.Bytes())
	}
	for _, c := range m.CustomAfter {
		writeCustomSection(&out, c.Name, c.Data)
	}
	if includeNames && len(m.FuncNames) > 0 {
		var sub bytes.Buffer
		numImp := m.NumFuncImports()
		total := numImp + uint32(len(m.Bodies))
		var entries []struct {
			idx  uint32
			name string
		}
		for i := range total {
			if name, ok := m.FuncNames[i]; ok {
				entries = append(entries, struct {
					idx  uint32
					name string
				}{i, name})
			}
		}
		if len(entries) > 0 {
			writeUleb(&sub, uint64(len(entries)))
			for _, e := range entries {
				writeUleb(&sub, uint64(e.idx))
				writeStr(&sub, e.name)
			}
			var sec bytes.Buffer
			sec.WriteByte(0x01) // function names subsection
			writeUleb(&sec, uint64(sub.Len()))
			sec.Write(sub.Bytes())
			writeCustomSection(&out, "name", sec.Bytes())
		}
	}
	return out.Bytes()
}

// EncodeDataBlob packs linear-memory data segments into the compact NSGD
// binary format that runtime loaders write directly into instance.exports.mem.
//
// Format (all integers little-endian):
//   - 4 bytes magic: "NSGD"
//   - 4 bytes uint32: segment count
//   - For each segment: uint32 offset, uint32 length, <length> raw bytes
func EncodeDataBlob(segments []DataSegment) []byte {
	size := 8
	for _, s := range segments {
		size += 8 + len(s.Data)
	}
	buf := make([]byte, 0, size)
	buf = append(buf, 'N', 'S', 'G', 'D')
	buf = binary.LittleEndian.AppendUint32(buf, uint32(len(segments)))
	for _, s := range segments {
		buf = binary.LittleEndian.AppendUint32(buf, uint32(s.Offset))
		buf = binary.LittleEndian.AppendUint32(buf, uint32(len(s.Data)))
		buf = append(buf, s.Data...)
	}
	return buf
}

// DecodeDataBlob unpacks an NSGD binary blob into data segments.
func DecodeDataBlob(blob []byte) ([]DataSegment, error) {
	if len(blob) < 8 || string(blob[:4]) != "NSGD" {
		return nil, errors.New("wasmsplit: invalid NSGD data blob")
	}
	count := binary.LittleEndian.Uint32(blob[4:8])
	pos := 8
	out := make([]DataSegment, count)
	for i := range out {
		if pos+8 > len(blob) {
			return nil, io.ErrUnexpectedEOF
		}
		off := int32(binary.LittleEndian.Uint32(blob[pos : pos+4]))
		length := int(binary.LittleEndian.Uint32(blob[pos+4 : pos+8]))
		pos += 8
		if pos+length > len(blob) {
			return nil, io.ErrUnexpectedEOF
		}
		out[i] = DataSegment{MemIdx: 0, Offset: off, Data: blob[pos : pos+length]}
		pos += length
	}
	if pos != len(blob) {
		return nil, fmt.Errorf("wasmsplit: %d trailing bytes in NSGD data blob", len(blob)-pos)
	}
	return out, nil
}

// --- low-level binary reader/writer ---

type reader struct {
	b   []byte
	pos int
}

func (r *reader) byte() (byte, error) {
	if r.pos >= len(r.b) {
		return 0, io.ErrUnexpectedEOF
	}
	v := r.b[r.pos]
	r.pos++
	return v, nil
}

func (r *reader) slice(n int) ([]byte, error) {
	if n < 0 || r.pos+n > len(r.b) {
		return nil, io.ErrUnexpectedEOF
	}
	s := r.b[r.pos : r.pos+n]
	r.pos += n
	return s, nil
}

func (r *reader) rest() []byte {
	s := r.b[r.pos:]
	r.pos = len(r.b)
	return s
}

func (r *reader) u32() (uint32, error) {
	v, err := r.u64()
	if err != nil {
		return 0, err
	}
	if v > 0xffffffff {
		return 0, errors.New("wasmsplit: u32 overflow")
	}
	return uint32(v), nil
}

func (r *reader) u64() (uint64, error) {
	var result uint64
	var shift uint
	for {
		b, err := r.byte()
		if err != nil {
			return 0, err
		}
		result |= uint64(b&0x7f) << shift
		if b&0x80 == 0 {
			return result, nil
		}
		shift += 7
		if shift >= 70 {
			return 0, errors.New("wasmsplit: leb128 overflow")
		}
	}
}

func (r *reader) s32() (int32, error) {
	v, err := r.s64()
	if err != nil {
		return 0, err
	}
	return int32(v), nil
}

func (r *reader) s64() (int64, error) {
	var result int64
	var shift uint
	for {
		b, err := r.byte()
		if err != nil {
			return 0, err
		}
		result |= int64(b&0x7f) << shift
		shift += 7
		if b&0x80 == 0 {
			if shift < 64 && b&0x40 != 0 {
				result |= -1 << shift
			}
			return result, nil
		}
		if shift >= 70 {
			return 0, errors.New("wasmsplit: sleb128 overflow")
		}
	}
}

func (r *reader) name() (string, error) {
	n, err := r.u32()
	if err != nil {
		return "", err
	}
	s, err := r.slice(int(n))
	if err != nil {
		return "", err
	}
	return string(s), nil
}

func (r *reader) limits() (Limits, error) {
	flags, err := r.byte()
	if err != nil {
		return Limits{}, err
	}
	minV, err := r.u32()
	if err != nil {
		return Limits{}, err
	}
	var maxV uint32
	if flags&1 != 0 {
		maxV, err = r.u32()
		if err != nil {
			return Limits{}, err
		}
	}
	return Limits{HasMax: flags&1 != 0, Min: minV, Max: maxV}, nil
}

func (r *reader) table() (Table, error) {
	et, err := r.byte()
	if err != nil {
		return Table{}, err
	}
	lim, err := r.limits()
	if err != nil {
		return Table{}, err
	}
	return Table{ElemType: et, Limits: lim}, nil
}

func (r *reader) readConstExpr() ([]byte, error) {
	start := r.pos
	for {
		op, err := r.byte()
		if err != nil {
			return nil, err
		}
		switch op {
		case 0x0b: // end
			return r.b[start:r.pos], nil
		case 0x41: // i32.const
			if _, err := r.s32(); err != nil {
				return nil, err
			}
		case 0x42: // i64.const
			if _, err := r.s64(); err != nil {
				return nil, err
			}
		case 0x43: // f32.const
			if _, err := r.slice(4); err != nil {
				return nil, err
			}
		case 0x44: // f64.const
			if _, err := r.slice(8); err != nil {
				return nil, err
			}
		case 0x23: // global.get
			if _, err := r.u32(); err != nil {
				return nil, err
			}
		default:
			return nil, fmt.Errorf("wasmsplit: unsupported init expr opcode 0x%x", op)
		}
	}
}

func (r *reader) readI32InitExpr() (int32, error) {
	op, err := r.byte()
	if err != nil {
		return 0, err
	}
	if op != 0x41 {
		return 0, fmt.Errorf("wasmsplit: expected i32.const (0x41) in offset expr, got 0x%x", op)
	}
	v, err := r.s32()
	if err != nil {
		return 0, err
	}
	end, err := r.byte()
	if err != nil {
		return 0, err
	}
	if end != 0x0b {
		return 0, fmt.Errorf("wasmsplit: expected end (0x0b) in offset expr, got 0x%x", end)
	}
	return v, nil
}

func writeSection(out *bytes.Buffer, id byte, payload []byte) {
	out.WriteByte(id)
	writeUleb(out, uint64(len(payload)))
	out.Write(payload)
}

func writeCustomSection(out *bytes.Buffer, name string, data []byte) {
	var sec bytes.Buffer
	writeStr(&sec, name)
	sec.Write(data)
	writeSection(out, secCustom, sec.Bytes())
}

func writeStr(out *bytes.Buffer, s string) {
	writeUleb(out, uint64(len(s)))
	out.WriteString(s)
}

func writeLimits(out *bytes.Buffer, l Limits) {
	if l.HasMax {
		out.WriteByte(0x01)
		writeUleb(out, uint64(l.Min))
		writeUleb(out, uint64(l.Max))
	} else {
		out.WriteByte(0x00)
		writeUleb(out, uint64(l.Min))
	}
}

func writeTable(out *bytes.Buffer, t Table) {
	out.WriteByte(t.ElemType)
	writeLimits(out, t.Limits)
}

func writeUleb(out *bytes.Buffer, v uint64) {
	for {
		c := byte(v & 0x7f)
		v >>= 7
		if v != 0 {
			c |= 0x80
		}
		out.WriteByte(c)
		if v == 0 {
			return
		}
	}
}

func writeSleb(out *bytes.Buffer, v int64) {
	for {
		c := byte(v & 0x7f)
		s := byte(v & 0x40)
		v >>= 7
		done := (v == 0 && s == 0) || (v == -1 && s != 0)
		if !done {
			c |= 0x80
		}
		out.WriteByte(c)
		if done {
			return
		}
	}
}
