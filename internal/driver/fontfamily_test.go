package driver

import (
	"encoding/binary"
	"reflect"
	"testing"
	"unicode/utf16"
)

func TestFontFamilies(t *testing.T) {
	got := FontFamilies(` Inter , "Noto Sans SC",'Brand, Inc', ui-monospace, sans-serif, "serif",`)
	want := []Family{{Name: "Inter"}, {Name: "Noto Sans SC"}, {Name: "Brand, Inc"}, {Kind: FamilyMonospace},
		{Kind: FamilySystem}, {Name: "serif"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v", got)
	}
	if got := FontFamilies(" , "); len(got) != 0 {
		t.Errorf("got %+v from nothing", got)
	}
}

func TestUprightEmoji(t *testing.T) {
	italic := TextStyle{Font: Font{Italic: true}}
	spans := func(s string) [][2]string {
		at := AttributedText{Text: s, Style: italic}
		UprightEmoji(&at)
		var out [][2]string
		for _, sp := range at.Spans {
			kind := "upright"
			if sp.Style.Font.Italic {
				kind = "italic"
			}
			out = append(out, [2]string{s[sp.Start:sp.End], kind})
		}
		return out
	}
	for _, c := range []struct {
		text string
		want [][2]string
	}{
		{"plain", nil},
		{"é only", nil},
		{"a😀b", [][2]string{{"a", "italic"}, {"😀", "upright"}, {"b", "italic"}}},
		{"👍🏽", [][2]string{{"👍🏽", "upright"}}},
		{"👩‍💻!", [][2]string{{"👩‍💻", "upright"}, {"!", "italic"}}},
		{"🇨🇳🇯🇵", [][2]string{{"🇨🇳", "upright"}, {"🇯🇵", "upright"}}},
		{"♥️", [][2]string{{"♥️", "upright"}}},
		{"♥", nil},
		{"😀︎", nil},
		{"1️⃣", [][2]string{{"1️⃣", "upright"}}},
	} {
		if got := spans(c.text); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%q: got %q, want %q", c.text, got, c.want)
		}
	}
}

func makeTestSFNT(sfntTag string, records []struct {
	platform, encoding, lang, nameID uint16
	value                            string
	macRoman                         bool
}) []byte {
	var strs []byte
	recBuf := make([]byte, 6+12*len(records))
	binary.BigEndian.PutUint16(recBuf[0:], 0)
	binary.BigEndian.PutUint16(recBuf[2:], uint16(len(records)))
	binary.BigEndian.PutUint16(recBuf[4:], uint16(len(recBuf)))
	for i, r := range records {
		off := len(strs)
		var raw []byte
		if r.macRoman {
			raw = []byte(r.value)
		} else {
			units := utf16.Encode([]rune(r.value))
			raw = make([]byte, len(units)*2)
			for k, u := range units {
				binary.BigEndian.PutUint16(raw[2*k:], u)
			}
		}
		strs = append(strs, raw...)
		p := 6 + 12*i
		binary.BigEndian.PutUint16(recBuf[p:], r.platform)
		binary.BigEndian.PutUint16(recBuf[p+2:], r.encoding)
		binary.BigEndian.PutUint16(recBuf[p+4:], r.lang)
		binary.BigEndian.PutUint16(recBuf[p+6:], r.nameID)
		binary.BigEndian.PutUint16(recBuf[p+8:], uint16(len(raw)))
		binary.BigEndian.PutUint16(recBuf[p+10:], uint16(off))
	}
	nameTbl := append(recBuf, strs...)
	// 12-byte offset table + 16-byte table record = 28 bytes header.
	out := make([]byte, 28+len(nameTbl))
	copy(out[:4], sfntTag)
	binary.BigEndian.PutUint16(out[4:], 1)
	copy(out[12:16], "name")
	binary.BigEndian.PutUint32(out[20:], 28)
	binary.BigEndian.PutUint32(out[24:], uint32(len(nameTbl)))
	copy(out[28:], nameTbl)
	return out
}

func TestFontDataFamilies(t *testing.T) {
	ttf := makeTestSFNT("\x00\x01\x00\x00", []struct {
		platform, encoding, lang, nameID uint16
		value                            string
		macRoman                         bool
	}{
		{3, 1, 0x0409, 1, "Brand Sans Bold", false},
		{3, 1, 0x0409, 16, "Brand Sans", false},
		{1, 0, 0, 16, "brand sans", true}, // case-insensitive duplicate
	})
	got := FontDataFamilies(ttf)
	want := []string{"Brand Sans Bold", "Brand Sans"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("TTF families = %v, want %v", got, want)
	}

	otf := makeTestSFNT("OTTO", []struct {
		platform, encoding, lang, nameID uint16
		value                            string
		macRoman                         bool
	}{
		{1, 0, 0, 1, "MacOnly", true},
		{3, 1, 0x0804, 16, "思源黑体", false},
	})
	if got := FontDataFamilies(otf); !reflect.DeepEqual(got, []string{"MacOnly", "思源黑体"}) {
		t.Fatalf("OTF families = %v, want [MacOnly 思源黑体]", got)
	}

	// Build a 2-face TTC pointing to adjusted copies of ttf and otf.
	off1 := uint32(12 + 8)
	off2 := off1 + uint32(len(ttf))
	ttc := make([]byte, int(off2)+len(otf))
	copy(ttc[:4], "ttcf")
	binary.BigEndian.PutUint32(ttc[4:], 0x00010000)
	binary.BigEndian.PutUint32(ttc[8:], 2)
	binary.BigEndian.PutUint32(ttc[12:], off1)
	binary.BigEndian.PutUint32(ttc[16:], off2)
	copy(ttc[off1:], ttf)
	binary.BigEndian.PutUint32(ttc[off1+20:], off1+28)
	copy(ttc[off2:], otf)
	binary.BigEndian.PutUint32(ttc[off2+20:], off2+28)
	if got := FontDataFamilies(ttc); !reflect.DeepEqual(got, []string{"Brand Sans Bold", "Brand Sans", "MacOnly", "思源黑体"}) {
		t.Fatalf("TTC families = %v", got)
	}

	for _, bad := range [][]byte{nil, []byte("font"), []byte("ttcf\x00\x01\x00\x00\x00\x00\x00\x05"), ttf[:10]} {
		if got := FontDataFamilies(bad); len(got) != 0 {
			t.Fatalf("invalid font %q returned %v, want nil", bad, got)
		}
	}
}
