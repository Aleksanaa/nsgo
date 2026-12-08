package driver

import (
	"bytes"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// webSVGDoc holds the parsed root metadata and normalized opening tag of an
// SVG document for browser rendering on js/wasm without linking encoding/xml.
type webSVGDoc struct {
	box             svgBox
	width, height   Points
	aspectAX        float32
	aspectAY        float32
	aspectUniform   bool
	aspectSlice     bool
	openTag         string
	rest            string
	selfClosing     bool
	hasCurrentColor bool
	hasRootColor    bool
	hasText         bool
}

type xmlAttrSpan struct {
	name       string
	value      string
	start, end int
}

// parseWebSVG parses only the root <svg> element of data in pure Go (no
// encoding/xml) so the browser can parse and rasterize the full SVG natively.
func parseWebSVG(data []byte) (*webSVGDoc, error) {
	s := string(data)
	// Strip UTF-8 BOM if present.
	s = strings.TrimPrefix(s, "\xef\xbb\xbf")

	i := 0
	var doctype string
	for i < len(s) {
		i = skipXMLSpace(s, i)
		if i >= len(s) {
			return nil, errors.New("svg: no svg element")
		}
		if s[i] != '<' {
			return nil, errors.New("svg: unexpected character data before root element")
		}
		switch {
		case strings.HasPrefix(s[i:], "<!--"):
			end := strings.Index(s[i+4:], "-->")
			if end < 0 {
				return nil, errors.New("svg: unterminated comment")
			}
			i += 4 + end + 3
		case strings.HasPrefix(s[i:], "<?"):
			end := strings.Index(s[i+2:], "?>")
			if end < 0 {
				return nil, errors.New("svg: unterminated processing instruction")
			}
			i += 2 + end + 2
		case hasPrefixFold(s[i:], "<!DOCTYPE"):
			dtEnd, hasSubset, err := skipXMLDoctype(s, i)
			if err != nil {
				return nil, err
			}
			if hasSubset {
				doctype = s[i:dtEnd]
			}
			i = dtEnd
		case strings.HasPrefix(s[i:], "<!"):
			end := strings.IndexByte(s[i+2:], '>')
			if end < 0 {
				return nil, errors.New("svg: unterminated declaration")
			}
			i += 2 + end + 1
		default:
			goto rootTag
		}
	}
	return nil, errors.New("svg: no svg element")

rootTag:
	tagStart := i
	i++ // skip '<'
	if i >= len(s) || s[i] == '/' {
		return nil, errors.New("svg: no svg element")
	}
	nameStart := i
	for i < len(s) && isXMLNameChar(s[i]) {
		i++
	}
	fullName := s[nameStart:i]
	if fullName == "" {
		return nil, errors.New("svg: no svg element")
	}
	prefix, local := "", fullName
	if p, l, ok := strings.Cut(fullName, ":"); ok {
		prefix, local = p, l
	}
	if local != "svg" {
		return nil, fmt.Errorf("svg: root element is %q, not svg", local)
	}

	var attrs []xmlAttrSpan
	attrMap := make(map[string]string, 8)
	selfClosing := false
	tagClose := -1
	for i < len(s) {
		i = skipXMLSpace(s, i)
		if i >= len(s) {
			return nil, errors.New("svg: unterminated svg start tag")
		}
		if s[i] == '>' {
			tagClose = i + 1
			break
		}
		if strings.HasPrefix(s[i:], "/>") {
			selfClosing = true
			tagClose = i + 2
			break
		}
		aStart := i
		for i < len(s) && isXMLNameChar(s[i]) {
			i++
		}
		if i == aStart {
			return nil, errors.New("svg: malformed attribute in svg tag")
		}
		aName := s[aStart:i]
		i = skipXMLSpace(s, i)
		if i >= len(s) || s[i] != '=' {
			return nil, fmt.Errorf("svg: attribute %q missing '='", aName)
		}
		i++ // skip '='
		i = skipXMLSpace(s, i)
		if i >= len(s) || (s[i] != '"' && s[i] != '\'') {
			return nil, fmt.Errorf("svg: attribute %q missing quote", aName)
		}
		quote := s[i]
		i++
		vStart := i
		for i < len(s) && s[i] != quote {
			i++
		}
		if i >= len(s) {
			return nil, fmt.Errorf("svg: unterminated value for attribute %q", aName)
		}
		rawVal := s[vStart:i]
		i++ // skip closing quote
		val := unescapeXMLAttr(rawVal)
		attrs = append(attrs, xmlAttrSpan{name: aName, value: val, start: aStart, end: i})
		attrMap[aName] = val
	}
	if tagClose < 0 {
		return nil, errors.New("svg: unterminated svg start tag")
	}

	// Validate namespace on root <svg>.
	if prefix == "" {
		if ns := attrMap["xmlns"]; ns != "" && ns != "http://www.w3.org/2000/svg" && !strings.HasPrefix(ns, "&") {
			return nil, fmt.Errorf("svg: unsupported namespace %q", ns)
		}
	} else {
		if ns := attrMap["xmlns:"+prefix]; ns != "" && ns != "http://www.w3.org/2000/svg" && !strings.HasPrefix(ns, "&") {
			return nil, fmt.Errorf("svg: unsupported namespace %q", ns)
		}
	}

	// Fold inline style width/height declarations into sizing attributes,
	// matching the Go parser's root sizing behavior.
	widthAttr, hasW := attrMap["width"]
	heightAttr, hasH := attrMap["height"]
	if st, ok := attrMap["style"]; ok {
		for _, decl := range parseCSSDeclarations(st) {
			switch decl[0] {
			case "width":
				widthAttr, hasW = decl[1], true
			case "height":
				heightAttr, hasH = decl[1], true
			}
		}
	}
	vbAttr, hasVB := attrMap["viewBox"]
	box, width, height, ax, ay, uniform, slice, err := svgRootMetrics(vbAttr, hasVB, widthAttr, hasW, heightAttr, hasH, attrMap["preserveAspectRatio"])
	if err != nil {
		return nil, err
	}

	rest := s[tagClose:]
	hasRootColor := false
	if c := strings.TrimSpace(attrMap["color"]); c != "" && !strings.EqualFold(c, "currentColor") && !strings.EqualFold(c, "inherit") {
		hasRootColor = true
	}

	// Build normalized opening tag: keep non-layout attributes, normalize
	// xmlns/xmlns:xlink, viewBox, width, height and preserveAspectRatio so
	// browsers always render the SVG cleanly into our fitted rectangle.
	var b strings.Builder
	b.Grow(len(doctype) + (tagClose - tagStart) + 128)
	if doctype != "" {
		b.WriteString(doctype)
	}
	b.WriteByte('<')
	b.WriteString(fullName)

	hasValidXMLNS := false
	hasXLinkNS := false
	for _, a := range attrs {
		switch a.name {
		case "width", "height", "viewBox", "preserveAspectRatio":
			continue
		case "xmlns":
			if prefix == "" {
				if a.value != "http://www.w3.org/2000/svg" {
					// Replace entity-valued xmlns (e.g. Illustrator's "&ns_svg;") with the real SVG namespace.
					continue
				}
				hasValidXMLNS = true
			}
		case "xmlns:xlink":
			if a.value != "http://www.w3.org/1999/xlink" && strings.HasPrefix(a.value, "&") {
				continue
			}
			hasXLinkNS = true
		default:
			if prefix != "" && a.name == "xmlns:"+prefix {
				if a.value != "http://www.w3.org/2000/svg" {
					continue
				}
				hasValidXMLNS = true
			}
		}
		b.WriteByte(' ')
		b.WriteString(s[a.start:a.end])
	}
	if !hasValidXMLNS {
		if prefix == "" {
			b.WriteString(` xmlns="http://www.w3.org/2000/svg"`)
		} else {
			b.WriteString(` xmlns:`)
			b.WriteString(prefix)
			b.WriteString(`="http://www.w3.org/2000/svg"`)
		}
	}
	if !hasXLinkNS && bytes.Contains(data, []byte("xlink:")) {
		b.WriteString(` xmlns:xlink="http://www.w3.org/1999/xlink"`)
	}
	b.WriteString(` viewBox="`)
	writeSVGFloat(&b, box.x)
	b.WriteByte(' ')
	writeSVGFloat(&b, box.y)
	b.WriteByte(' ')
	writeSVGFloat(&b, box.w)
	b.WriteByte(' ')
	writeSVGFloat(&b, box.h)
	b.WriteByte('"')

	nw, nh := webSVGViewportSize(box.w, box.h)
	b.WriteString(` width="`)
	writeSVGFloat(&b, nw)
	b.WriteString(`" height="`)
	writeSVGFloat(&b, nh)
	b.WriteString(`" preserveAspectRatio="none"`)
	if selfClosing {
		b.WriteString("/>")
	} else {
		b.WriteByte('>')
	}

	return &webSVGDoc{
		box:             box,
		width:           width,
		height:          height,
		aspectAX:        ax,
		aspectAY:        ay,
		aspectUniform:   uniform,
		aspectSlice:     slice,
		openTag:         b.String(),
		rest:            rest,
		selfClosing:     selfClosing,
		hasCurrentColor: containsASCIIFold(data, "currentcolor"),
		hasRootColor:    hasRootColor,
		hasText:         hasSVGTextElement(rest),
	}, nil
}

// webSVGViewportSize returns positive SVG width/height attributes preserving
// the exact viewBox aspect ratio so browsers report non-zero naturalWidth and
// naturalHeight and keep small viewBoxes crisp across engines.
func webSVGViewportSize(vw, vh float32) (float32, float32) {
	nw, nh := vw, vh
	if nw <= 0 || nh <= 0 {
		return 1, 1
	}
	if min(nw, nh) < 1 {
		scale := 1 / min(nw, nh)
		if max(nw, nh)*scale > 4096 {
			scale = 4096 / max(nw, nh)
		}
		nw *= scale
		nh *= scale
	}
	return nw, nh
}

// prepareWebSVG produces the final UTF-8 SVG document bytes for color,
// injecting a zero-specificity :where(:root) color rule when the SVG uses
// currentColor and has no fixed root color attribute.
func prepareWebSVG(doc *webSVGDoc, color Color) []byte {
	if doc == nil {
		return nil
	}
	if color == 0 {
		color = RGB(0x000000)
	}
	if doc.selfClosing || !doc.hasCurrentColor || doc.hasRootColor {
		out := make([]byte, len(doc.openTag)+len(doc.rest))
		copy(out, doc.openTag)
		copy(out[len(doc.openTag):], doc.rest)
		return out
	}
	var cbuf [48]byte
	cssColor := appendWebSVGColor(cbuf[:0], color)
	const stylePrefix = "<style>:where(:root){color:"
	const styleSuffix = "}</style>"
	out := make([]byte, 0, len(doc.openTag)+len(stylePrefix)+len(cssColor)+len(styleSuffix)+len(doc.rest))
	out = append(out, doc.openTag...)
	out = append(out, stylePrefix...)
	out = append(out, cssColor...)
	out = append(out, styleSuffix...)
	out = append(out, doc.rest...)
	return out
}

func appendWebSVGColor(dst []byte, c Color) []byte {
	r := byte(c >> 24)
	g := byte(c >> 16)
	b := byte(c >> 8)
	a := byte(c)
	if a == 0xff {
		const hex = "0123456789abcdef"
		return append(dst, '#', hex[r>>4], hex[r&0xf], hex[g>>4], hex[g&0xf], hex[b>>4], hex[b&0xf])
	}
	dst = append(dst, "rgba("...)
	dst = strconv.AppendInt(dst, int64(r), 10)
	dst = append(dst, ',')
	dst = strconv.AppendInt(dst, int64(g), 10)
	dst = append(dst, ',')
	dst = strconv.AppendInt(dst, int64(b), 10)
	dst = append(dst, ',')
	dst = strconv.AppendFloat(dst, float64(a)/255, 'g', -1, 32)
	dst = append(dst, ')')
	return dst
}

func writeSVGFloat(b *strings.Builder, v float32) {
	var buf [24]byte
	b.Write(strconv.AppendFloat(buf[:0], float64(v), 'g', -1, 32))
}

func skipXMLSpace(s string, i int) int {
	for i < len(s) {
		switch s[i] {
		case ' ', '\t', '\r', '\n':
			i++
		default:
			return i
		}
	}
	return i
}

func isXMLNameChar(b byte) bool {
	return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9' ||
		b == '_' || b == '-' || b == '.' || b == ':' || b >= 0x80
}

func hasPrefixFold(s, prefix string) bool {
	if len(s) < len(prefix) {
		return false
	}
	return strings.EqualFold(s[:len(prefix)], prefix)
}

func skipXMLDoctype(s string, start int) (end int, hasSubset bool, err error) {
	i := start + len("<!DOCTYPE")
	depth := 1
	inBracket := false
	for i < len(s) {
		switch s[i] {
		case '"', '\'':
			q := s[i]
			i++
			for i < len(s) && s[i] != q {
				i++
			}
			if i >= len(s) {
				return 0, false, errors.New("svg: unterminated doctype string")
			}
			i++
		case '[':
			inBracket = true
			hasSubset = true
			i++
		case ']':
			inBracket = false
			i++
		case '<':
			if inBracket {
				depth++
			}
			i++
		case '>':
			if !inBracket {
				return i + 1, hasSubset, nil
			}
			if depth > 1 {
				depth--
			}
			i++
		default:
			i++
		}
	}
	return 0, false, errors.New("svg: unterminated doctype")
}

func unescapeXMLAttr(s string) string {
	if !strings.ContainsRune(s, '&') {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); {
		if s[i] != '&' {
			b.WriteByte(s[i])
			i++
			continue
		}
		semi := strings.IndexByte(s[i:], ';')
		if semi < 0 {
			b.WriteByte(s[i])
			i++
			continue
		}
		ent := s[i+1 : i+semi]
		switch ent {
		case "amp":
			b.WriteByte('&')
		case "lt":
			b.WriteByte('<')
		case "gt":
			b.WriteByte('>')
		case "quot":
			b.WriteByte('"')
		case "apos":
			b.WriteByte('\'')
		default:
			if len(ent) > 1 && ent[0] == '#' {
				base := 10
				digits := ent[1:]
				if digits[0] == 'x' || digits[0] == 'X' {
					base = 16
					digits = digits[1:]
				}
				if r, err := strconv.ParseUint(digits, base, 32); err == nil && r > 0 {
					b.WriteRune(rune(r))
					i += semi + 1
					continue
				}
			}
			b.WriteString(s[i : i+semi+1])
		}
		i += semi + 1
	}
	return b.String()
}

func containsASCIIFold(data []byte, lowerNeedle string) bool {
	n := len(lowerNeedle)
	if n == 0 || len(data) < n {
		return false
	}
	first := lowerNeedle[0]
	firstUpper := first
	if first >= 'a' && first <= 'z' {
		firstUpper = first - 'a' + 'A'
	}
	limit := len(data) - n
	for i := 0; i <= limit; i++ {
		if data[i] != first && data[i] != firstUpper {
			continue
		}
		match := true
		for j := 1; j < n; j++ {
			b := data[i+j]
			if b >= 'A' && b <= 'Z' {
				b += 'a' - 'A'
			}
			if b != lowerNeedle[j] {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}

func hasSVGTextElement(s string) bool {
	for i := 0; i < len(s); {
		j := strings.Index(s[i:], "<text")
		if j < 0 {
			return false
		}
		k := i + j + len("<text")
		if k < len(s) {
			switch s[k] {
			case ' ', '\t', '\r', '\n', '>', '/':
				return true
			}
		}
		i = k
	}
	return false
}
