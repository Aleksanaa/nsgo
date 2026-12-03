package core

import "testing"

// HasSecureRandom is true until a platform reports WeakRandom, as only a mini program on a host without a secure random source does, and follows the environment each time it is reported.
func TestEnvHasSecureRandom(t *testing.T) {
	h := newHost(t, Size{Width: 100, Height: 100}, func(cx *Scope) Node {
		return View{}
	})
	h.commit()
	env := h.root.Env()
	if !env.HasSecureRandom() {
		t.Fatal("HasSecureRandom() = false before any environment")
	}
	for _, tc := range []struct {
		name string
		env  Environment
		want bool
	}{
		{"zero", Environment{}, true},
		{"weak mini program", Environment{OS: OSIOS, Idiom: IdiomPhone, Simulated: true, WeakRandom: true}, false},
		{"secure mini program", Environment{OS: OSAndroid, Idiom: IdiomPhone, Simulated: true}, true},
		{"desktop", Environment{OS: OSMacOS, Idiom: IdiomDesktop}, true},
	} {
		h.tree.SetEnvironment(tc.env)
		if got := env.HasSecureRandom(); got != tc.want {
			t.Errorf("%s: HasSecureRandom() = %v, want %v", tc.name, got, tc.want)
		}
	}
}
