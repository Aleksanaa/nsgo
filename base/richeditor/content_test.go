package richeditor

import "testing"

func TestWordToken(t *testing.T) {
	for _, tc := range []struct {
		s    string
		want bool
	}{
		{"", false},
		{"a", true},
		{"a_1", true},
		{"9", true},
		{"a-b", false},
		{"a b", false},
		{"é", false},
	} {
		if got := wordToken(tc.s); got != tc.want {
			t.Errorf("wordToken(%q) = %v, want %v", tc.s, got, tc.want)
		}
	}
}
