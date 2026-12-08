package playpreflight

import (
	"encoding/binary"
	"fmt"
	"math/bits"
)

const (
	elfMagic  = 0x7f454c46 // "\x7fELF"
	elfPTLoad = 1
	page16KB  = 16384
)

// elfProgramHeaderEnd returns the byte offset immediately after the ELF program
// header table, if buf contains a valid ELF header.
func elfProgramHeaderEnd(buf []byte) (uint64, bool) {
	if len(buf) < 52 || binary.BigEndian.Uint32(buf[:4]) != elfMagic {
		return 0, false
	}
	var bo binary.ByteOrder
	switch buf[5] {
	case 1:
		bo = binary.LittleEndian
	case 2:
		bo = binary.BigEndian
	default:
		return 0, false
	}
	var phOff uint64
	var phSize, phNum uint16
	switch buf[4] {
	case 1: // ELF32
		phOff = uint64(bo.Uint32(buf[28:32]))
		phSize = bo.Uint16(buf[42:44])
		phNum = bo.Uint16(buf[44:46])
	case 2: // ELF64
		if len(buf) < 64 {
			return 0, false
		}
		phOff = bo.Uint64(buf[32:40])
		phSize = bo.Uint16(buf[54:56])
		phNum = bo.Uint16(buf[56:58])
	default:
		return 0, false
	}
	if phNum == 0 || phSize == 0 {
		return 0, false
	}
	tableSize := uint64(phNum) * uint64(phSize)
	if phOff > ^uint64(0)-tableSize {
		return 0, false
	}
	return phOff + tableSize, true
}

// CheckELFAlignment parses an ELF header and returns the minimum PT_LOAD
// segment alignment across all loadable segments.
func CheckELFAlignment(buf []byte) (ELFInfo, bool) {
	if len(buf) < 52 || binary.BigEndian.Uint32(buf[:4]) != elfMagic {
		return ELFInfo{}, false
	}
	var bo binary.ByteOrder
	switch buf[5] {
	case 1:
		bo = binary.LittleEndian
	case 2:
		bo = binary.BigEndian
	default:
		return ELFInfo{}, false
	}

	var is64 bool
	var phOff uint64
	var phSize, phNum uint16
	switch buf[4] {
	case 1: // ELF32
		phOff = uint64(bo.Uint32(buf[28:32]))
		phSize = bo.Uint16(buf[42:44])
		phNum = bo.Uint16(buf[44:46])
		if phSize < 32 {
			return ELFInfo{}, false
		}
	case 2: // ELF64
		if len(buf) < 64 {
			return ELFInfo{}, false
		}
		is64 = true
		phOff = bo.Uint64(buf[32:40])
		phSize = bo.Uint16(buf[54:56])
		phNum = bo.Uint16(buf[56:58])
		if phSize < 56 {
			return ELFInfo{}, false
		}
	default:
		return ELFInfo{}, false
	}

	if phNum == 0 {
		return ELFInfo{}, false
	}

	var minAlign uint64
	foundLoad := false
	bufLen := uint64(len(buf))
	for i := range uint64(phNum) {
		off := phOff + i*uint64(phSize)
		if off < phOff || off+uint64(phSize) > bufLen {
			break
		}
		pType := bo.Uint32(buf[off : off+4])
		if pType != elfPTLoad {
			continue
		}
		foundLoad = true
		var pAlign uint64
		if is64 {
			pAlign = bo.Uint64(buf[off+48 : off+56])
		} else {
			pAlign = uint64(bo.Uint32(buf[off+28 : off+32]))
		}
		if pAlign > 0 && (minAlign == 0 || pAlign < minAlign) {
			minAlign = pAlign
		}
	}
	if !foundLoad {
		return ELFInfo{}, false
	}
	return ELFInfo{MinAlign: minAlign, Is64: is64}, true
}

// AlignmentLabel formats a byte alignment as e.g. "4KB (2^12)" or "16KB (2^14)".
func AlignmentLabel(align uint64) string {
	if align == 0 {
		return "unknown"
	}
	if bits.OnesCount64(align) == 1 && align >= 1024 {
		pow := bits.TrailingZeros64(align)
		return fmt.Sprintf("%dKB (2^%d)", align/1024, pow)
	}
	return fmt.Sprintf("%d bytes", align)
}
