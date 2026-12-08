package appattest

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"unicode/utf8"
)

const maxCBORDepth = 16

type cborPair struct {
	key   any
	value any
}

type cborMap []cborPair

func (m cborMap) getString(k string) (any, bool) {
	for _, p := range m {
		if ks, ok := p.key.(string); ok && ks == k {
			return p.value, true
		}
	}
	return nil, false
}

func (m cborMap) getInt(k int64) (any, bool) {
	for _, p := range m {
		switch kv := p.key.(type) {
		case int64:
			if kv == k {
				return p.value, true
			}
		case uint64:
			if k >= 0 && kv == uint64(k) {
				return p.value, true
			}
		}
	}
	return nil, false
}

// decodeCBOR decodes a single complete CBOR value and rejects trailing bytes.
func decodeCBOR(data []byte) (any, error) {
	val, rest, err := decodeOneCBOR(data)
	if err != nil {
		return nil, err
	}
	if len(rest) != 0 {
		return nil, errors.New("cbor: trailing bytes after top-level item")
	}
	return val, nil
}

// decodeOneCBOR decodes the leading CBOR value from data and returns it with
// any unread trailing slice.
func decodeOneCBOR(data []byte) (any, []byte, error) {
	d := cborDecoder{data: data}
	val, err := d.readValue(0)
	if err != nil {
		return nil, nil, err
	}
	return val, d.data[d.pos:], nil
}

type cborDecoder struct {
	data []byte
	pos  int
}

func (d *cborDecoder) remaining() int {
	return len(d.data) - d.pos
}

func (d *cborDecoder) readByte() (byte, error) {
	if d.pos >= len(d.data) {
		return 0, errors.New("cbor: unexpected end of input")
	}
	b := d.data[d.pos]
	d.pos++
	return b, nil
}

func (d *cborDecoder) readBytes(n int) ([]byte, error) {
	if n < 0 || n > d.remaining() {
		return nil, errors.New("cbor: unexpected end of input")
	}
	out := d.data[d.pos : d.pos+n]
	d.pos += n
	return out, nil
}

func (d *cborDecoder) readUintArg(info byte) (uint64, error) {
	switch {
	case info < 24:
		return uint64(info), nil
	case info == 24:
		b, err := d.readByte()
		return uint64(b), err
	case info == 25:
		b, err := d.readBytes(2)
		if err != nil {
			return 0, err
		}
		return uint64(binary.BigEndian.Uint16(b)), nil
	case info == 26:
		b, err := d.readBytes(4)
		if err != nil {
			return 0, err
		}
		return uint64(binary.BigEndian.Uint32(b)), nil
	case info == 27:
		b, err := d.readBytes(8)
		if err != nil {
			return 0, err
		}
		return binary.BigEndian.Uint64(b), nil
	default:
		return 0, fmt.Errorf("cbor: invalid additional info %d", info)
	}
}

func (d *cborDecoder) readLength(info byte) (int, error) {
	n, err := d.readUintArg(info)
	if err != nil {
		return 0, err
	}
	if n > uint64(d.remaining()) || n > math.MaxInt {
		return 0, errors.New("cbor: length exceeds remaining input")
	}
	return int(n), nil
}

func (d *cborDecoder) readValue(depth int) (any, error) {
	if depth > maxCBORDepth {
		return nil, errors.New("cbor: nesting depth exceeded")
	}
	initial, err := d.readByte()
	if err != nil {
		return nil, err
	}
	major := initial >> 5
	info := initial & 0x1f

	switch major {
	case 0: // unsigned integer
		return d.readUintArg(info)

	case 1: // negative integer (-1 - n)
		n, err := d.readUintArg(info)
		if err != nil {
			return nil, err
		}
		if n > math.MaxInt64 {
			return nil, errors.New("cbor: negative integer out of int64 range")
		}
		return -1 - int64(n), nil

	case 2: // byte string
		if info == 31 {
			return d.readIndefiniteBytes(2, depth+1)
		}
		n, err := d.readLength(info)
		if err != nil {
			return nil, err
		}
		raw, err := d.readBytes(n)
		if err != nil {
			return nil, err
		}
		out := make([]byte, len(raw))
		copy(out, raw)
		return out, nil

	case 3: // text string (UTF-8)
		if info == 31 {
			raw, err := d.readIndefiniteBytes(3, depth+1)
			if err != nil {
				return nil, err
			}
			if !utf8.Valid(raw) {
				return nil, errors.New("cbor: invalid UTF-8 text string")
			}
			return string(raw), nil
		}
		n, err := d.readLength(info)
		if err != nil {
			return nil, err
		}
		raw, err := d.readBytes(n)
		if err != nil {
			return nil, err
		}
		if !utf8.Valid(raw) {
			return nil, errors.New("cbor: invalid UTF-8 text string")
		}
		return string(raw), nil

	case 4: // array
		if info == 31 {
			var out []any
			for {
				if d.pos >= len(d.data) {
					return nil, errors.New("cbor: unterminated indefinite array")
				}
				if d.data[d.pos] == 0xff {
					d.pos++
					return out, nil
				}
				elem, err := d.readValue(depth + 1)
				if err != nil {
					return nil, err
				}
				out = append(out, elem)
			}
		}
		n, err := d.readLength(info)
		if err != nil {
			return nil, err
		}
		out := make([]any, n)
		for i := range n {
			elem, err := d.readValue(depth + 1)
			if err != nil {
				return nil, err
			}
			out[i] = elem
		}
		return out, nil

	case 5: // map
		return d.readMap(info, depth+1)

	case 6: // semantic tag: consume tag number and unwrap tagged item
		if _, err := d.readUintArg(info); err != nil {
			return nil, err
		}
		return d.readValue(depth + 1)

	case 7: // simple values and floats
		switch info {
		case 20:
			return false, nil
		case 21:
			return true, nil
		case 22, 23:
			return nil, nil
		case 24:
			v, err := d.readByte()
			if err != nil {
				return nil, err
			}
			return v, nil
		case 25: // float16
			b, err := d.readBytes(2)
			if err != nil {
				return nil, err
			}
			return binary.BigEndian.Uint16(b), nil
		case 26: // float32
			b, err := d.readBytes(4)
			if err != nil {
				return nil, err
			}
			return math.Float32frombits(binary.BigEndian.Uint32(b)), nil
		case 27: // float64
			b, err := d.readBytes(8)
			if err != nil {
				return nil, err
			}
			return math.Float64frombits(binary.BigEndian.Uint64(b)), nil
		default:
			if info < 20 {
				return info, nil
			}
			return nil, fmt.Errorf("cbor: unexpected simple value %d", info)
		}
	}
	return nil, errors.New("cbor: unsupported major type")
}

func (d *cborDecoder) readIndefiniteBytes(wantMajor byte, depth int) ([]byte, error) {
	if depth > maxCBORDepth {
		return nil, errors.New("cbor: nesting depth exceeded")
	}
	var out []byte
	for {
		if d.pos >= len(d.data) {
			return nil, errors.New("cbor: unterminated indefinite string")
		}
		if d.data[d.pos] == 0xff {
			d.pos++
			return out, nil
		}
		b, err := d.readByte()
		if err != nil {
			return nil, err
		}
		if b>>5 != wantMajor || b&0x1f == 31 {
			return nil, errors.New("cbor: invalid chunk inside indefinite string")
		}
		n, err := d.readLength(b & 0x1f)
		if err != nil {
			return nil, err
		}
		chunk, err := d.readBytes(n)
		if err != nil {
			return nil, err
		}
		out = append(out, chunk...)
	}
}

func (d *cborDecoder) readMap(info byte, depth int) (cborMap, error) {
	if depth > maxCBORDepth {
		return nil, errors.New("cbor: nesting depth exceeded")
	}
	seenStrings := map[string]bool{}
	seenInts := map[int64]bool{}
	seenUints := map[uint64]bool{}

	recordKey := func(k any) error {
		switch v := k.(type) {
		case string:
			if seenStrings[v] {
				return fmt.Errorf("cbor: duplicate map key %q", v)
			}
			seenStrings[v] = true
		case int64:
			if seenInts[v] {
				return fmt.Errorf("cbor: duplicate map key %d", v)
			}
			seenInts[v] = true
		case uint64:
			if v <= math.MaxInt64 && seenInts[int64(v)] {
				return fmt.Errorf("cbor: duplicate map key %d", v)
			}
			if seenUints[v] {
				return fmt.Errorf("cbor: duplicate map key %d", v)
			}
			seenUints[v] = true
		}
		return nil
	}

	if info == 31 {
		var out cborMap
		for {
			if d.pos >= len(d.data) {
				return nil, errors.New("cbor: unterminated indefinite map")
			}
			if d.data[d.pos] == 0xff {
				d.pos++
				return out, nil
			}
			k, err := d.readValue(depth)
			if err != nil {
				return nil, err
			}
			if err := recordKey(k); err != nil {
				return nil, err
			}
			v, err := d.readValue(depth)
			if err != nil {
				return nil, err
			}
			out = append(out, cborPair{key: k, value: v})
		}
	}

	n, err := d.readLength(info)
	if err != nil {
		return nil, err
	}
	// Each map entry needs at least 2 bytes (key + value).
	if n > d.remaining()/2 {
		return nil, errors.New("cbor: map length exceeds remaining input")
	}
	out := make(cborMap, 0, n)
	for range n {
		k, err := d.readValue(depth)
		if err != nil {
			return nil, err
		}
		if err := recordKey(k); err != nil {
			return nil, err
		}
		v, err := d.readValue(depth)
		if err != nil {
			return nil, err
		}
		out = append(out, cborPair{key: k, value: v})
	}
	return out, nil
}
