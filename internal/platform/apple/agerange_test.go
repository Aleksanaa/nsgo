//go:build darwin

package apple

import (
	"encoding/json"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestAgeRangeAnswerJSON(t *testing.T) {
	for _, tc := range []struct {
		name string
		raw  string
		want driver.AgeRangeAnswer
	}{
		{
			name: "guardian declared range",
			raw:  `{"lower":13,"upper":15,"declared":"guardianDeclared"}`,
			want: driver.AgeRangeAnswer{Range: driver.AgeRange{Lower: 13, Upper: 15, Declared: driver.AgeGuardianDeclared}},
		},
		{
			name: "open upper verified",
			raw:  `{"lower":18,"upper":0,"declared":"verified"}`,
			want: driver.AgeRangeAnswer{Range: driver.AgeRange{Lower: 18, Upper: 0, Declared: driver.AgeVerified}},
		},
		{
			name: "self declared",
			raw:  `{"lower":16,"upper":17,"declared":"selfDeclared"}`,
			want: driver.AgeRangeAnswer{Range: driver.AgeRange{Lower: 16, Upper: 17, Declared: driver.AgeSelfDeclared}},
		},
		{
			name: "declined",
			raw:  `{"declined":true}`,
			want: driver.AgeRangeAnswer{Range: driver.AgeRange{Declined: true}},
		},
		{
			name: "unsupported",
			raw:  `{"error":"unsupported","message":"not available"}`,
			want: driver.AgeRangeAnswer{Error: driver.AgeRangeUnsupported, Message: "not available"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var a ageRangeAnswer
			if err := json.Unmarshal([]byte(tc.raw), &a); err != nil {
				t.Fatal(err)
			}
			if got := *a.driver(); got != tc.want {
				t.Fatalf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestAgeRangeRequestJSON(t *testing.T) {
	data, err := json.Marshal(ageRangeRequest{Gates: []int{13, 16}, Presentation: 0x1234})
	if err != nil {
		t.Fatal(err)
	}
	const want = `{"gates":[13,16],"presentation":4660}`
	if string(data) != want {
		t.Fatalf("got %s, want %s", data, want)
	}
}

func TestAgeRangeUnsupportedWithoutLibrary(t *testing.T) {
	if AgeRangeAvailable() {
		t.Skip("this process's bundle has NSGoDeclaredAgeRange")
	}
	var got driver.Event
	HandleAgeRange(&driver.MountItem{
		Kind:    driver.ItemAgeRange,
		Count:   7,
		Payload: &driver.AgeRangeRequest{Gates: []int{13, 16}},
	}, 0, func(ev driver.Event) { got = ev })
	a, _ := got.Data.(*driver.AgeRangeAnswer)
	if got.Kind != driver.EventAgeRange || got.Count != 7 || a == nil || a.Error != driver.AgeRangeUnsupported {
		t.Fatalf("answer = %+v", got)
	}
}
