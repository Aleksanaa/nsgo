package engine

import (
	"slices"
	"testing"
)

func TestLaunchJSONRoundTrip(t *testing.T) {
	want := Launch{
		Files: []string{"/tmp/hello \"world\".txt", `C:\Users\demo\line1\nline2.md`},
		Links: []string{"nsgo://open?a=1&b=%20", "https://example.com/😀"},
	}
	raw := MarshalLaunchJSON(want, "New\tWindow")
	got, task, err := UnmarshalLaunchJSON(raw)
	if err != nil {
		t.Fatalf("UnmarshalLaunchJSON(%s): %v", raw, err)
	}
	if !slices.Equal(got.Files, want.Files) || !slices.Equal(got.Links, want.Links) || task != "New\tWindow" {
		t.Fatalf("round trip = (%+v, %q), want (%+v, %q)", got, task, want, "New\tWindow")
	}

	empty, task, err := UnmarshalLaunchJSON([]byte(`{"Files":null,"Links":[],"unknown":{"nested":[1,true]}}`))
	if err != nil || len(empty.Files) != 0 || len(empty.Links) != 0 || task != "" {
		t.Fatalf("empty decode = (%+v, %q, %v)", empty, task, err)
	}
}
