package crashreport

import (
	"bytes"
	"encoding/json"
	"testing"
)

// TestHeaderLineIsEncodersLine holds the header line apps write to what encoding/json's Encoder writes, so readers parse it as before.
func TestHeaderLineIsEncodersLine(t *testing.T) {
	values := []string{
		"", "darwin", "1.2.3 (45)", `quo"te\back`, "tab\tline\nfeed\rbell\x07\b\f\x00\x1f\x7f",
		"<html> & co", "雪 ☃ 😀", "line para ", "bad\xffutf8\xc3", "\xed\xa0\x80",
	}
	for _, v := range values {
		h := Header{Platform: v, Version: v + "v", Build: "b" + v, Kind: v}
		var want bytes.Buffer
		if err := json.NewEncoder(&want).Encode(h); err != nil {
			t.Fatal(err)
		}
		if got := h.appendLine(nil); !bytes.Equal(got, want.Bytes()) {
			t.Errorf("%q: line %q, encoding/json writes %q", v, got, want.Bytes())
		}
		var back Header
		if err := json.Unmarshal(h.appendLine(nil), &back); err != nil {
			t.Errorf("%q: %v", v, err)
		}
	}
}
