package miniprogram

import "testing"

func TestKindString(t *testing.T) {
	for k, want := range map[Kind]string{None: "none", MiniProgram: "mini program", MiniGame: "mini game"} {
		if got := k.String(); got != want {
			t.Errorf("Kind(%d).String() = %q, want %q", int(k), got, want)
		}
	}
}
