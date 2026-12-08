//go:build darwin && !nsgowatch

package gameservices

import (
	"bytes"
	"testing"
	"unsafe"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
)

func TestAppleGameKitHelpers(t *testing.T) {
	if !loadGameKit() {
		t.Skip("GameKit.framework not loadable in this environment")
	}

	// NSString <-> Go string round trip (empty, ASCII, Unicode).
	for _, want := range []string{"", "leaderboard.high_score", "玩家 🏆"} {
		ns := newNSString(want)
		if ns == 0 {
			t.Fatalf("newNSString(%q) returned 0", want)
		}
		got := goString(ns)
		ns.Send(sel("release"))
		if got != want {
			t.Fatalf("round-trip %q: got %q", want, got)
		}
	}

	// Nil safety for responds and readPlayer.
	if responds(0, sel("isAuthenticated")) {
		t.Fatal("responds(0, ...) should be false")
	}
	if p := readPlayer(0); p != (Player{}) {
		t.Fatalf("readPlayer(0) = %+v, want zero Player", p)
	}

	// Scope mappings match GameKit constants.
	if gkPlayerScope(Global) != gkPlayerScopeGlobal || gkPlayerScope(Friends) != gkPlayerScopeFriends {
		t.Fatal("unexpected player scope mapping")
	}
	if gkTimeScope(Today) != gkTimeScopeToday || gkTimeScope(Week) != gkTimeScopeWeek || gkTimeScope(AllTime) != gkTimeScopeAllTime {
		t.Fatal("unexpected time scope mapping")
	}

	// Delegate class registers cleanly without crashing.
	if d := gameCenterDelegate(); d == 0 {
		t.Fatal("gameCenterDelegate returned 0")
	}

	// Calling localPlayer and reading its authenticated state must never crash.
	if lp := localPlayer(); lp != 0 {
		_ = readPlayer(lp)
		_ = readTeamPlayerID(lp)
	}
	if readTeamPlayerID(0) != "" {
		t.Fatal("readTeamPlayerID(0) should be empty")
	}
	_ = mainBundleID()
	if nsError(objc.ID(0)) != nil {
		t.Fatal("nsError(0) should be nil")
	}

	// NSData -> Go []byte round trip (nil, empty, binary bytes including NUL).
	if got := goBytes(0); got != nil {
		t.Fatalf("goBytes(0) = %x, want nil", got)
	}
	dataCls := objc.ID(objc.GetClass("NSData"))
	emptyData := dataCls.Send(sel("data"))
	if got := goBytes(emptyData); got != nil {
		t.Fatalf("goBytes(empty) = %x, want nil", got)
	}
	wantBytes := []byte{0x00, 0x01, 0xfe, 0xff, 0x42}
	nsData := dataCls.Send(sel("dataWithBytes:length:"), unsafe.Pointer(unsafe.SliceData(wantBytes)), uint(len(wantBytes)))
	if got := goBytes(nsData); !bytes.Equal(got, wantBytes) {
		t.Fatalf("goBytes round trip: got %x, want %x", got, wantBytes)
	}

	// NSURL -> Go string round trip.
	if got := nsURLString(0); got != "" {
		t.Fatalf("nsURLString(0) = %q, want empty", got)
	}
	wantURL := "https://static.gc.apple.com/public-key/gc-prod-11.cer"
	nsURLStr := newNSString(wantURL)
	defer nsURLStr.Send(sel("release"))
	nsURL := objc.ID(objc.GetClass("NSURL")).Send(sel("URLWithString:"), nsURLStr)
	if got := nsURLString(nsURL); got != wantURL {
		t.Fatalf("nsURLString round trip: got %q, want %q", got, wantURL)
	}

	// Creating and releasing the 5-argument identity verification block must succeed.
	block := objcblock.New(func(_ objc.Block, _, _, _ objc.ID, _ uint64, _ objc.ID) {})
	block.Release()
}
