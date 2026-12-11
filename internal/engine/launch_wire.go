package engine

import (
	"errors"
	"strconv"
	"strings"
)

// MaxLaunchPayload is the maximum size in bytes of a single-instance launch
// JSON payload handed off between processes on Windows and Unix.
const MaxLaunchPayload = 1 << 20

// MarshalLaunchJSON encodes l (plus an optional Windows jump-list task) as a
// JSON object matching {"files":[...],"links":[...],"task":"..."} without
// linking encoding/json.
func MarshalLaunchJSON(l Launch, task string) []byte {
	var b []byte
	b = append(b, '{')
	wrote := false
	if len(l.Files) > 0 {
		b = append(b, `"files":`...)
		b = appendJSONStringSlice(b, l.Files)
		wrote = true
	}
	if len(l.Links) > 0 {
		if wrote {
			b = append(b, ',')
		}
		b = append(b, `"links":`...)
		b = appendJSONStringSlice(b, l.Links)
		wrote = true
	}
	if task != "" {
		if wrote {
			b = append(b, ',')
		}
		b = append(b, `"task":`...)
		b = appendJSONString(b, task)
	}
	b = append(b, '}')
	return b
}

// UnmarshalLaunchJSON decodes a JSON object produced by MarshalLaunchJSON
// (or encoding/json on Launch / Windows launch) without linking encoding/json.
func UnmarshalLaunchJSON(data []byte) (l Launch, task string, err error) {
	p := jsonScanner{s: string(data)}
	p.skipWS()
	if !p.consume('{') {
		return l, "", errors.New("launch json: expected '{'")
	}
	p.skipWS()
	if p.consume('}') {
		return l, "", nil
	}
	for {
		p.skipWS()
		key, err := p.readString()
		if err != nil {
			return l, "", err
		}
		p.skipWS()
		if !p.consume(':') {
			return l, "", errors.New("launch json: expected ':'")
		}
		p.skipWS()
		switch strings.ToLower(key) {
		case "files":
			l.Files, err = p.readStringSlice()
		case "links":
			l.Links, err = p.readStringSlice()
		case "task":
			if p.consumeNull() {
				task = ""
			} else {
				task, err = p.readString()
			}
		default:
			err = p.skipValue()
		}
		if err != nil {
			return l, "", err
		}
		p.skipWS()
		if p.consume('}') {
			return l, task, nil
		}
		if !p.consume(',') {
			return l, "", errors.New("launch json: expected ',' or '}'")
		}
	}
}

func appendJSONStringSlice(dst []byte, items []string) []byte {
	dst = append(dst, '[')
	for i, s := range items {
		if i > 0 {
			dst = append(dst, ',')
		}
		dst = appendJSONString(dst, s)
	}
	return append(dst, ']')
}

type jsonScanner struct {
	s string
	i int
}

func (p *jsonScanner) skipWS() {
	for p.i < len(p.s) {
		switch p.s[p.i] {
		case ' ', '\t', '\r', '\n':
			p.i++
		default:
			return
		}
	}
}

func (p *jsonScanner) consume(c byte) bool {
	if p.i < len(p.s) && p.s[p.i] == c {
		p.i++
		return true
	}
	return false
}

func (p *jsonScanner) consumeNull() bool {
	if strings.HasPrefix(p.s[p.i:], "null") {
		p.i += 4
		return true
	}
	return false
}

func (p *jsonScanner) readString() (string, error) {
	if !p.consume('"') {
		return "", errors.New("launch json: expected string")
	}
	var out strings.Builder
	for p.i < len(p.s) {
		c := p.s[p.i]
		p.i++
		if c == '"' {
			return out.String(), nil
		}
		if c != '\\' {
			out.WriteByte(c)
			continue
		}
		if p.i >= len(p.s) {
			return "", errors.New("launch json: truncated escape")
		}
		e := p.s[p.i]
		p.i++
		switch e {
		case '"', '\\', '/':
			out.WriteByte(e)
		case 'b':
			out.WriteByte('\b')
		case 'f':
			out.WriteByte('\f')
		case 'n':
			out.WriteByte('\n')
		case 'r':
			out.WriteByte('\r')
		case 't':
			out.WriteByte('\t')
		case 'u':
			if p.i+4 > len(p.s) {
				return "", errors.New("launch json: truncated unicode escape")
			}
			v, err := strconv.ParseUint(p.s[p.i:p.i+4], 16, 32)
			if err != nil {
				return "", err
			}
			p.i += 4
			r := rune(v)
			if r >= 0xd800 && r <= 0xdbff && p.i+6 <= len(p.s) && p.s[p.i] == '\\' && p.s[p.i+1] == 'u' {
				if v2, err := strconv.ParseUint(p.s[p.i+2:p.i+6], 16, 32); err == nil && v2 >= 0xdc00 && v2 <= 0xdfff {
					r = 0x10000 + ((r - 0xd800) << 10) + (rune(v2) - 0xdc00)
					p.i += 6
				}
			}
			out.WriteRune(r)
		default:
			return "", errors.New("launch json: invalid escape")
		}
	}
	return "", errors.New("launch json: unterminated string")
}

func (p *jsonScanner) readStringSlice() ([]string, error) {
	if p.consumeNull() {
		return nil, nil
	}
	if !p.consume('[') {
		return nil, errors.New("launch json: expected '['")
	}
	p.skipWS()
	if p.consume(']') {
		return nil, nil
	}
	var out []string
	for {
		p.skipWS()
		s, err := p.readString()
		if err != nil {
			return nil, err
		}
		out = append(out, s)
		p.skipWS()
		if p.consume(']') {
			return out, nil
		}
		if !p.consume(',') {
			return nil, errors.New("launch json: expected ',' or ']'")
		}
	}
}

func (p *jsonScanner) skipValue() error {
	p.skipWS()
	if p.i >= len(p.s) {
		return errors.New("launch json: unexpected end")
	}
	switch p.s[p.i] {
	case '"':
		_, err := p.readString()
		return err
	case '{':
		p.i++
		p.skipWS()
		if p.consume('}') {
			return nil
		}
		for {
			p.skipWS()
			if _, err := p.readString(); err != nil {
				return err
			}
			p.skipWS()
			if !p.consume(':') {
				return errors.New("launch json: expected ':'")
			}
			if err := p.skipValue(); err != nil {
				return err
			}
			p.skipWS()
			if p.consume('}') {
				return nil
			}
			if !p.consume(',') {
				return errors.New("launch json: expected ','")
			}
		}
	case '[':
		p.i++
		p.skipWS()
		if p.consume(']') {
			return nil
		}
		for {
			if err := p.skipValue(); err != nil {
				return err
			}
			p.skipWS()
			if p.consume(']') {
				return nil
			}
			if !p.consume(',') {
				return errors.New("launch json: expected ','")
			}
		}
	default:
		for p.i < len(p.s) {
			switch p.s[p.i] {
			case ',', '}', ']', ' ', '\t', '\r', '\n':
				return nil
			}
			p.i++
		}
		return nil
	}
}
