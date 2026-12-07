package engine

import (
	"errors"
	"maps"
	"slices"
	"strconv"
	"unicode/utf16"
	"unicode/utf8"
)

// encodeStringMap encodes entries as a JSON object without importing encoding/json,
// keeping reflect and encoding/json unlinked from apps that do not otherwise use JSON.
func encodeStringMap(entries map[string]string) []byte {
	if len(entries) == 0 {
		return []byte("{}")
	}
	keys := slices.Sorted(maps.Keys(entries))
	b := make([]byte, 0, len(entries)*32+2)
	b = append(b, '{')
	for i, k := range keys {
		if i > 0 {
			b = append(b, ',')
		}
		b = appendJSONString(b, k)
		b = append(b, ':')
		b = appendJSONString(b, entries[k])
	}
	b = append(b, '}')
	return b
}

func appendJSONString(b []byte, s string) []byte {
	b = append(b, '"')
	start := 0
	for i := 0; i < len(s); {
		if c := s[i]; c < utf8.RuneSelf {
			if c >= 0x20 && c != '"' && c != '\\' && c != '<' && c != '>' && c != '&' {
				i++
				continue
			}
			b = append(b, s[start:i]...)
			switch c {
			case '"', '\\':
				b = append(b, '\\', c)
			case '\b':
				b = append(b, '\\', 'b')
			case '\f':
				b = append(b, '\\', 'f')
			case '\n':
				b = append(b, '\\', 'n')
			case '\r':
				b = append(b, '\\', 'r')
			case '\t':
				b = append(b, '\\', 't')
			default:
				const hex = "0123456789abcdef"
				b = append(b, '\\', 'u', '0', '0', hex[c>>4], hex[c&0xf])
			}
			i++
			start = i
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && size == 1 {
			b = append(b, s[start:i]...)
			b = append(b, `\ufffd`...)
			i++
			start = i
			continue
		}
		if r == '\u2028' || r == '\u2029' {
			b = append(b, s[start:i]...)
			b = append(b, `\u202`...)
			b = append(b, byte('8'+(r-'\u2028')))
			i += size
			start = i
			continue
		}
		i += size
	}
	b = append(b, s[start:]...)
	b = append(b, '"')
	return b
}

var errInvalidStorageJSON = errors.New("invalid storage JSON")

// decodeStringMap decodes a JSON object (or null) of string values into a map.
func decodeStringMap(data []byte) (map[string]string, error) {
	p := jsonParser{b: data}
	p.skipWS()
	if p.consumeLiteral("null") {
		p.skipWS()
		if p.i != len(p.b) {
			return nil, errInvalidStorageJSON
		}
		return nil, nil
	}
	if !p.consumeByte('{') {
		return nil, errInvalidStorageJSON
	}
	p.skipWS()
	out := map[string]string{}
	if p.consumeByte('}') {
		p.skipWS()
		if p.i != len(p.b) {
			return nil, errInvalidStorageJSON
		}
		return out, nil
	}
	for {
		p.skipWS()
		k, err := p.readString()
		if err != nil {
			return nil, err
		}
		p.skipWS()
		if !p.consumeByte(':') {
			return nil, errInvalidStorageJSON
		}
		p.skipWS()
		v, err := p.readString()
		if err != nil {
			return nil, err
		}
		out[k] = v
		p.skipWS()
		if p.consumeByte('}') {
			break
		}
		if !p.consumeByte(',') {
			return nil, errInvalidStorageJSON
		}
	}
	p.skipWS()
	if p.i != len(p.b) {
		return nil, errInvalidStorageJSON
	}
	return out, nil
}

type jsonParser struct {
	b []byte
	i int
}

func (p *jsonParser) skipWS() {
	for p.i < len(p.b) {
		switch p.b[p.i] {
		case ' ', '\t', '\r', '\n':
			p.i++
		default:
			return
		}
	}
}

func (p *jsonParser) consumeByte(c byte) bool {
	if p.i < len(p.b) && p.b[p.i] == c {
		p.i++
		return true
	}
	return false
}

func (p *jsonParser) consumeLiteral(lit string) bool {
	if len(p.b)-p.i < len(lit) {
		return false
	}
	for j := range len(lit) {
		if p.b[p.i+j] != lit[j] {
			return false
		}
	}
	p.i += len(lit)
	return true
}

func (p *jsonParser) readString() (string, error) {
	if !p.consumeByte('"') {
		return "", errInvalidStorageJSON
	}
	start := p.i
	var buf []byte
	for p.i < len(p.b) {
		c := p.b[p.i]
		if c == '"' {
			if buf == nil {
				s := string(p.b[start:p.i])
				p.i++
				return s, nil
			}
			buf = append(buf, p.b[start:p.i]...)
			p.i++
			return string(buf), nil
		}
		if c < 0x20 {
			return "", errInvalidStorageJSON
		}
		if c == '\\' {
			buf = append(buf, p.b[start:p.i]...)
			p.i++
			if p.i >= len(p.b) {
				return "", errInvalidStorageJSON
			}
			esc := p.b[p.i]
			p.i++
			switch esc {
			case '"', '\\', '/':
				buf = append(buf, esc)
			case 'b':
				buf = append(buf, '\b')
			case 'f':
				buf = append(buf, '\f')
			case 'n':
				buf = append(buf, '\n')
			case 'r':
				buf = append(buf, '\r')
			case 't':
				buf = append(buf, '\t')
			case 'u':
				r, err := p.readHex4()
				if err != nil {
					return "", err
				}
				if utf16.IsSurrogate(r) {
					if p.i+6 <= len(p.b) && p.b[p.i] == '\\' && p.b[p.i+1] == 'u' {
						saved := p.i
						p.i += 2
						r2, err := p.readHex4()
						if err == nil {
							r = utf16.DecodeRune(r, r2)
						} else {
							p.i = saved
							r = utf8.RuneError
						}
					} else {
						r = utf8.RuneError
					}
				}
				buf = utf8.AppendRune(buf, r)
			default:
				return "", errInvalidStorageJSON
			}
			start = p.i
			continue
		}
		p.i++
	}
	return "", errInvalidStorageJSON
}

func (p *jsonParser) readHex4() (rune, error) {
	if p.i+4 > len(p.b) {
		return 0, errInvalidStorageJSON
	}
	v, err := strconv.ParseUint(string(p.b[p.i:p.i+4]), 16, 32)
	if err != nil {
		return 0, errInvalidStorageJSON
	}
	p.i += 4
	return rune(v), nil
}
