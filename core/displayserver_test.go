package core

import (
	"slices"
	"testing"
)

func TestEnvDisplayServer(t *testing.T) {
	var seen []string
	h := newHost(t, Size{Width: 100, Height: 100}, func(cx *Scope) Node {
		cx.Effect(func() {
			seen = append(seen, cx.Env().DisplayServer())
		})
		return View{}
	})
	h.commit()
	env := h.root.Env()
	if got := env.DisplayServer(); got != "" {
		t.Fatalf("DisplayServer() = %q before any environment, want empty", got)
	}
	for _, tc := range []struct {
		name string
		env  Environment
		want string
	}{
		{"linux x11", Environment{OS: OSLinux, Idiom: IdiomDesktop, DisplayServer: "x11"}, "x11"},
		{"linux wayland", Environment{OS: OSLinux, Idiom: IdiomDesktop, DisplayServer: "wayland"}, "wayland"},
		{"macos empty", Environment{OS: OSMacOS, Idiom: IdiomDesktop}, ""},
	} {
		h.tree.SetEnvironment(tc.env)
		h.commit()
		if got := env.DisplayServer(); got != tc.want {
			t.Errorf("%s: DisplayServer() = %q, want %q", tc.name, got, tc.want)
		}
	}
	wantSeen := []string{"", "x11", "wayland", ""}
	if !slices.Equal(seen, wantSeen) {
		t.Errorf("Effect saw %q, want %q", seen, wantSeen)
	}
}
