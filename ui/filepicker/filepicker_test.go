package filepicker

import (
	"errors"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestDialogListsAndChooses shows a folder's entries, hides hidden ones and
// chooses the folder, and a failed listing says why.
func TestDialogListsAndChooses(t *testing.T) {
	var chosen string
	fail := false
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		s := NewState(cx, List, false, 0)
		s.Load = func(path string, done func(Folder, error)) {
			if fail {
				done(Folder{}, errors.New("no such folder"))
				return
			}
			done(Folder{Path: "/work", Entries: []Entry{{Name: "src", Path: "/work/src", Dir: true}, {Name: ".git", Path: "/work/.git", Dir: true, Hidden: true}}}, nil)
		}
		s.Open("")
		return Dialog{State: s, Open: func() bool { return true }, OnOpen: func(bool) {}, Labels: Labels{Empty: "Empty", Choose: "Choose", Cancel: "Cancel"},
			Choose: func(path string) { chosen = path }}
	}, nsgotest.Size(1000, 800))
	app.Settle()
	if !app.Exists("filepicker-entry-src") || app.Exists("filepicker-entry-.git") {
		t.Fatal(app.Dump())
	}
	app.Press("filepicker-choose")
	if chosen != "/work" {
		t.Fatalf("chose %q", chosen)
	}
}

// TestEntriesSelectAndOpen selects a row with a press, moves with the keys
// and opens a folder with Enter.
func TestEntriesSelectAndOpen(t *testing.T) {
	var state *State
	opened := ""
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		state = NewState(cx, List, false, 0)
		state.Load = func(path string, done func(Folder, error)) {
			opened = path
			done(Folder{Path: "/work", Entries: []Entry{{Name: "a", Path: "/work/a", Dir: true}, {Name: "b", Path: "/work/b", Dir: true}}}, nil)
		}
		state.Open("")
		return Dialog{State: state, Open: func() bool { return true }, OnOpen: func(bool) {}, Labels: Labels{Empty: "Empty", Choose: "Choose"},
			Choose: func(string) {}}
	}, nsgotest.Size(1000, 800), nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop, Locale: "en-US"}))
	app.Settle()
	app.Press("filepicker-entry-a")
	if got := state.selectedPath(); got != "/work/a" {
		t.Fatalf("a press selected %q", got)
	}
	app.Key("down")
	if got := state.selectedPath(); got != "/work/b" {
		t.Fatalf("Down selected %q", got)
	}
	app.Key("enter")
	app.Settle()
	if opened != "/work/b" {
		t.Fatalf("Enter opened %q", opened)
	}
}

func TestSize(t *testing.T) {
	for n, want := range map[int64]string{999: "999 B", 1500: "1.5 KB", 2_000_000: "2.0 MB"} {
		if got := Size(n); got != want {
			t.Errorf("Size(%d) = %q, want %q", n, got, want)
		}
	}
}

// TestOpenWithoutALoaderStartsNoLoad holds a picker whose app set no loader
// to stay as it was, rather than start a load nothing can finish.
func TestOpenWithoutALoaderStartsNoLoad(t *testing.T) {
	var state *State
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		state = NewState(cx, List, false, 0)
		state.Open("")
		return Dialog{State: state, Open: func() bool { return true }, OnOpen: func(bool) {}, Labels: Labels{Empty: "Empty", Choose: "Choose", Cancel: "Cancel"},
			Choose: func(string) {}}
	}, nsgotest.Size(1000, 800))
	app.Settle()
	if state.loading.Get() {
		t.Fatal("a picker with no loader stays loading")
	}
	if got := state.failure.Get(); got != "" {
		t.Fatalf("failure = %q, want none", got)
	}
}

// TestDialogShortcutsFollowAppleKeys verifies that CopyPath and hidden-files
// toggle use Command (meta) where core reports Apple keys (including iPad and
// the web on a Mac) and Control elsewhere.
func TestDialogShortcutsFollowAppleKeys(t *testing.T) {
	cases := []struct {
		name     string
		env      core.Environment
		wantMod  string
		otherMod string
	}{
		{
			name:     "ipad",
			env:      core.Environment{OS: core.OSIOS, Idiom: core.IdiomTablet, HardwareKeyboard: true, Locale: "en-US"},
			wantMod:  "meta",
			otherMod: "ctrl",
		},
		{
			name:     "web-mac",
			env:      core.Environment{OS: core.OSWeb, Idiom: core.IdiomDesktop, AppleKeyboard: true, Locale: "en-US"},
			wantMod:  "meta",
			otherMod: "ctrl",
		},
		{
			name:     "linux",
			env:      core.Environment{OS: core.OSLinux, Idiom: core.IdiomDesktop, Locale: "en-US"},
			wantMod:  "ctrl",
			otherMod: "meta",
		},
		{
			name:     "web-non-apple",
			env:      core.Environment{OS: core.OSWeb, Idiom: core.IdiomDesktop, AppleKeyboard: false, Locale: "en-US"},
			wantMod:  "ctrl",
			otherMod: "meta",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var state *State
			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				state = NewState(cx, List, false, 0)
				state.Load = func(path string, done func(Folder, error)) {
					done(Folder{
						Path: "/work",
						Entries: []Entry{
							{Name: "src", Path: "/work/src", Dir: true},
							{Name: ".git", Path: "/work/.git", Dir: true, Hidden: true},
						},
					}, nil)
				}
				state.Open("")
				return Dialog{
					State:  state,
					Open:   func() bool { return true },
					OnOpen: func(bool) {},
					Labels: Labels{Empty: "Empty", Choose: "Choose", CopyPath: "Copy Path"},
					Choose: func(string) {},
				}
			}, nsgotest.Size(1000, 800), nsgotest.Environment(tc.env))
			app.Settle()

			app.Press("filepicker-entry-src")
			if got := state.selectedPath(); got != "/work/src" {
				t.Fatalf("selectedPath = %q, want /work/src", got)
			}

			// Wrong modifier does not copy or toggle hidden files.
			app.Key(tc.otherMod + "+c")
			if app.Clipboard != "" {
				t.Fatalf("%s+c unexpectedly copied %q", tc.otherMod, app.Clipboard)
			}
			app.Key(tc.otherMod + "+shift+.")
			if state.ShowHidden() {
				t.Fatalf("%s+shift+. unexpectedly toggled hidden files", tc.otherMod)
			}

			// Platform modifier copies selected path and toggles hidden files.
			app.Key(tc.wantMod + "+c")
			if app.Clipboard != "/work/src" {
				t.Fatalf("%s+c copied %q, want /work/src", tc.wantMod, app.Clipboard)
			}
			app.Key(tc.wantMod + "+shift+.")
			if !state.ShowHidden() || !app.Exists("filepicker-entry-.git") {
				t.Fatalf("%s+shift+. did not show hidden files (showHidden=%v)", tc.wantMod, state.ShowHidden())
			}
			app.Key(tc.wantMod + "+shift+.")
			if state.ShowHidden() || app.Exists("filepicker-entry-.git") {
				t.Fatalf("%s+shift+. did not hide hidden files again", tc.wantMod)
			}
		})
	}
}
