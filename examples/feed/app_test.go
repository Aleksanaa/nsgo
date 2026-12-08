package main

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestMain(m *testing.M) { nsgotest.Main(m) }

func startDesktop(t *testing.T, w, h core.Points) *nsgotest.App {
	t.Helper()
	return nsgotest.Start(t, Root,
		nsgotest.Size(w, h),
		nsgotest.Environment(core.Environment{
			OS:           core.OSMacOS,
			Idiom:        core.IdiomDesktop,
			Locale:       "en-US",
			ReduceMotion: true,
		}),
	)
}

func startCompact(t *testing.T) *nsgotest.App {
	t.Helper()
	return nsgotest.Start(t, Root,
		nsgotest.Size(390, 844),
		nsgotest.Environment(core.Environment{
			OS:           core.OSAndroid,
			Idiom:        core.IdiomPhone,
			Locale:       "en-US",
			ReduceMotion: true,
		}),
	)
}

func TestExpandedSplitLayoutAndMultiLevelStack(t *testing.T) {
	app := startDesktop(t, 1160, 780)

	if !app.Exists("id:nav-rail") {
		t.Fatalf("expected nav rail in expanded window:\n%s", app.Dump())
	}
	if app.Exists("id:bottom-nav") {
		t.Fatalf("bottom nav should be hidden in expanded window")
	}
	if !app.Exists("id:desktop-splitter") {
		t.Fatalf("expected desktop splitter in expanded window")
	}
	if !app.Exists("text:Select a post to read") {
		t.Fatalf("expected empty detail placeholder initially")
	}

	// Open a post into the detail pane.
	app.Press("id:post-card-p1")
	if !app.Exists("id:detail-author") {
		t.Fatalf("expected post detail after tapping card:\n%s", app.Dump())
	}

	// Toggle like on the post.
	if !app.Exists("text:284") {
		t.Fatalf("expected initial like count 284")
	}
	app.Press("id:detail-like")
	if !app.Exists("text:285") {
		t.Fatalf("expected incremented like count 285")
	}

	// Push author page on top of post detail.
	app.Press("id:detail-author")
	if !app.Exists("text:@mirasato") {
		t.Fatalf("expected author detail page:\n%s", app.Dump())
	}

	// Pop back to post detail, then back to empty pane.
	app.Press("id:page-back >> nth=1")
	if !app.Exists("id:detail-topic") {
		t.Fatalf("expected post detail after popping author")
	}
	app.Press("id:page-back")
	if !app.Exists("text:Select a post to read") {
		t.Fatalf("expected empty detail placeholder after popping post")
	}
}

func TestCompactLayoutNavigationAndSheet(t *testing.T) {
	app := startCompact(t)

	if !app.Exists("id:bottom-nav") {
		t.Fatalf("expected bottom nav on compact screen:\n%s", app.Dump())
	}
	if app.Exists("id:nav-rail") {
		t.Fatalf("nav rail should be hidden on compact screen")
	}

	// Switch to Reviews tab inside Home pager.
	app.Press("id:home-tab-3")
	if !app.Exists("id:post-card-p6") {
		t.Fatalf("expected review post p6 on Reviews tab:\n%s", app.Dump())
	}

	// Push post detail and open share bottom sheet.
	app.Press("id:post-card-p6")
	app.Press("id:detail-share")
	if !app.Exists("id:sheet-surface") {
		t.Fatalf("expected share sheet to open:\n%s", app.Dump())
	}
	app.Press("id:sheet-close")
	if app.Exists("id:sheet-surface") {
		t.Fatalf("expected share sheet to close")
	}

	// Pop back to shell and visit Profile destination.
	app.Press("id:page-back")
	app.Press("id:nav-profile")
	if !app.Exists("id:appearance-dark") {
		t.Fatalf("expected profile appearance controls:\n%s", app.Dump())
	}
	app.Press("id:appearance-dark")
}

func TestDestinationsSwitch(t *testing.T) {
	app := startDesktop(t, 1160, 780)

	app.Press("id:nav-devices")
	if !app.Exists("id:topic-card-pixel-9") {
		t.Fatalf("expected devices list:\n%s", app.Dump())
	}
	app.Press("id:topic-card-pixel-9")
	if !app.Exists("text:★ 9.1") {
		t.Fatalf("expected topic detail page:\n%s", app.Dump())
	}

	app.Press("id:nav-explore")
	if !app.Exists("id:explore-topic-motion-ui") {
		t.Fatalf("expected explore topic chips:\n%s", app.Dump())
	}
}

func TestPageSlideTarget(t *testing.T) {
	tests := []struct {
		name                    string
		from, current, velocity float64
		want                    int
	}{
		{"small drag stays", 0, -40, -100, 0},
		{"past half advances", 0, -210, 0, 1},
		{"quick flick advances", 0, -30, -500, 1},
		{"quick flick back", -400, -370, 500, 0},
		{"clamped at end", -1200, -1350, -900, 3},
	}
	for _, tc := range tests {
		if got := pageSlideTarget(tc.from, tc.current, tc.velocity, 400, 4, false); got != tc.want {
			t.Errorf("%s: got %d, want %d", tc.name, got, tc.want)
		}
	}
}
