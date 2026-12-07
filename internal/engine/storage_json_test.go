package engine

import (
	"encoding/json"
	"maps"
	"testing"
)

func TestStringMapJSONRoundTrip(t *testing.T) {
	cases := []map[string]string{
		{},
		{"a": "1"},
		{"b": "two", "a": "one", "c": ""},
		{
			"quotes":   `hello "world" \ /`,
			"controls": "line1\nline2\r\t\b\f\x00\x1f",
			"unicode":  "你好世界 🚀 café \u2028\u2029",
			"empty":    "",
		},
	}
	for _, want := range cases {
		raw := encodeStringMap(want)
		// Must be valid JSON matching encoding/json's output.
		var std map[string]string
		if err := json.Unmarshal(raw, &std); err != nil {
			t.Fatalf("encodeStringMap(%v) produced invalid JSON %q: %v", want, raw, err)
		}
		if !maps.Equal(std, want) {
			t.Fatalf("std unmarshal mismatch: got %v, want %v", std, want)
		}
		got, err := decodeStringMap(raw)
		if err != nil {
			t.Fatalf("decodeStringMap(%q): %v", raw, err)
		}
		if !maps.Equal(got, want) {
			t.Fatalf("round-trip mismatch: got %v, want %v", got, want)
		}
	}
}

func TestDecodeStringMapSurrogatesAndWhitespace(t *testing.T) {
	raw := []byte(" \n\t { \"emoji\" : \"\\uD83D\\uDE80\" , \"esc\" : \"\\/\\b\\f\\n\\r\\t\\\"\\\\\" } \n ")
	got, err := decodeStringMap(raw)
	if err != nil {
		t.Fatalf("decodeStringMap: %v", err)
	}
	if got["emoji"] != "🚀" {
		t.Fatalf("emoji = %q, want 🚀", got["emoji"])
	}
	if got["esc"] != "/\b\f\n\r\t\"\\" {
		t.Fatalf("esc = %q", got["esc"])
	}
}

func TestDecodeStringMapErrors(t *testing.T) {
	for _, bad := range []string{
		"",
		"[]",
		`{"a": 1}`,
		`{"a": "b",}`,
		`{"a": "unterminated`,
		`{"a": "\x20"}`,
		`{"a": "b"} extra`,
	} {
		if _, err := decodeStringMap([]byte(bad)); err == nil {
			t.Errorf("decodeStringMap(%q) succeeded, want error", bad)
		}
	}
}
