package ios

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestMapKeyboardTraits(t *testing.T) {
	got := mapKeyboardTraits(7, 7, 2, 1, true, true, true)
	want := driver.KeyboardTraits{
		Kind:                    driver.KeyboardInputEmail,
		ReturnKey:               driver.KeyboardReturnSend,
		Autocapitalization:      driver.KeyboardAutocapSentences,
		Secure:                  true,
		DarkAppearance:          true,
		HasFullAccess:           true,
		NeedsInputModeSwitchKey: true,
	}
	if got != want {
		t.Fatalf("mapKeyboardTraits = %+v, want %+v", got, want)
	}

	gotNum := mapKeyboardTraits(11, 6, 3, 2, false, false, false)
	if gotNum.Kind != driver.KeyboardInputNumberPad || gotNum.ReturnKey != driver.KeyboardReturnSearch || gotNum.Autocapitalization != driver.KeyboardAutocapAllCharacters || gotNum.DarkAppearance {
		t.Fatalf("mapKeyboardTraits numeric = %+v", gotNum)
	}
}
