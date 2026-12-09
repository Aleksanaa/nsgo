package logging

import (
	"slices"
	"testing"
)

func TestParseLevel(t *testing.T) {
	for _, test := range []struct {
		in    string
		level Level
		ok    bool
	}{
		{"debug", Debug, true},
		{"INFO", Info, true},
		{" warn ", Warn, true},
		{"warning", Warn, true},
		{"error", Error, true},
		{"verbose", Info, false},
		{"", Info, false},
	} {
		level, ok := ParseLevel(test.in)
		if level != test.level || ok != test.ok {
			t.Fatalf("ParseLevel(%q) = %v, %v; want %v, %v", test.in, level, ok, test.level, test.ok)
		}
	}
}

func TestLevelsFilter(t *testing.T) {
	t.Cleanup(func() { SetLevel(Info); SetSink(nil) })
	var got []Level
	SetSink(func(level Level, message string) { got = append(got, level) })
	SetLevel(Warn)

	Debugf("debug")
	Infof("info")
	Warnf("warn")
	Errorf("error")

	if !slices.Equal(got, []Level{Warn, Error}) {
		t.Fatalf("written levels = %v, want [warn error]", got)
	}
}

func TestSinkReceivesTheMessage(t *testing.T) {
	t.Cleanup(func() { SetLevel(Info); SetSink(nil) })
	var message string
	SetSink(func(_ Level, text string) { message = text })
	Errorf("the app's storage %s", "could not be read")
	if message != "the app's storage could not be read" {
		t.Fatalf("message = %q", message)
	}
}

func TestEnabled(t *testing.T) {
	t.Cleanup(func() { SetLevel(Info) })
	SetLevel(Warn)
	if Enabled(Debug) || Enabled(Info) || !Enabled(Warn) || !Enabled(Error) {
		t.Fatal("Enabled disagrees with the level set")
	}
}
