//go:build darwin && !nsgowatch

package gameservices

import (
	"bytes"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"unsafe"

	"github.com/ebitengine/purego"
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

func TestAppleAuthenticateCoalescesConcurrentCallers(t *testing.T) {
	var coord appleAuthCoordinator

	// 1. Overlapping calls before the first completes install only one handler
	//    and fan out the single completion result to every waiter once.
	var (
		installMu  sync.Mutex
		installs   int
		lastFinish func(Player, error)
		authed     atomic.Bool
		wantPlayer = Player{ID: "player-1", DisplayName: "Ada", Authenticated: true}
		resultsMu  sync.Mutex
		gotPlayers []Player
		gotErrs    []error
		doneCount  atomic.Int32
	)
	checkAuthed := func() (Player, bool) {
		if authed.Load() {
			return wantPlayer, true
		}
		return Player{}, false
	}
	install := func(finish func(Player, error)) bool {
		installMu.Lock()
		installs++
		lastFinish = finish
		installMu.Unlock()
		return true
	}

	const concurrentCallers = 8
	var wg sync.WaitGroup
	for range concurrentCallers {
		wg.Go(func() {
			coord.authenticate(func(p Player, err error) {
				doneCount.Add(1)
				resultsMu.Lock()
				gotPlayers = append(gotPlayers, p)
				gotErrs = append(gotErrs, err)
				resultsMu.Unlock()
			}, checkAuthed, install)
		})
	}
	wg.Wait()

	installMu.Lock()
	if installs != 1 {
		installMu.Unlock()
		t.Fatalf("install called %d times for %d overlapping calls, want 1", installs, concurrentCallers)
	}
	firstFinish := lastFinish
	installMu.Unlock()

	if doneCount.Load() != 0 {
		t.Fatalf("done ran %d times before handler completed, want 0", doneCount.Load())
	}

	// Complete first attempt with ErrCancelled; every waiter must receive it once.
	firstFinish(Player{}, ErrCancelled)
	// Duplicate invocation of the old handler must be ignored.
	firstFinish(wantPlayer, nil)

	if got := doneCount.Load(); got != concurrentCallers {
		t.Fatalf("done ran %d times, want %d", got, concurrentCallers)
	}
	for i, err := range gotErrs {
		if !errors.Is(err, ErrCancelled) {
			t.Fatalf("waiter %d err = %v, want ErrCancelled", i, err)
		}
	}

	// 2. A call after the previous auth failed must install a fresh handler,
	//    and stale callbacks from the previous handler cannot settle it.
	var secondDone atomic.Int32
	var secondPlayer Player
	var secondErr error
	coord.authenticate(func(p Player, err error) {
		secondDone.Add(1)
		secondPlayer = p
		secondErr = err
	}, checkAuthed, install)

	installMu.Lock()
	if installs != 2 {
		installMu.Unlock()
		t.Fatalf("install called %d times after retry, want 2", installs)
	}
	secondFinish := lastFinish
	installMu.Unlock()

	// Stale firstFinish must not settle the second generation.
	firstFinish(Player{}, ErrUnauthenticated)
	if secondDone.Load() != 0 {
		t.Fatal("stale handler settled a newer pending authentication")
	}

	authed.Store(true)
	secondFinish(wantPlayer, nil)
	if secondDone.Load() != 1 || secondErr != nil || secondPlayer != wantPlayer {
		t.Fatalf("retry result = (%+v, %v) count=%d, want (%+v, nil) count=1", secondPlayer, secondErr, secondDone.Load(), wantPlayer)
	}

	// 3. A call after authentication succeeded returns immediately without installing.
	var thirdDone int
	var thirdPlayer Player
	coord.authenticate(func(p Player, err error) {
		thirdDone++
		thirdPlayer = p
		if err != nil {
			t.Errorf("post-auth call err = %v, want nil", err)
		}
	}, checkAuthed, install)
	if thirdDone != 1 || thirdPlayer != wantPlayer {
		t.Fatalf("post-auth result = %+v count=%d, want %+v count=1", thirdPlayer, thirdDone, wantPlayer)
	}
	installMu.Lock()
	if installs != 2 {
		installMu.Unlock()
		t.Fatalf("post-auth call installed handler (installs=%d, want 2)", installs)
	}
	installMu.Unlock()

	// 4. Synchronous completion inside install and re-entrant Authenticate from
	//    within done must not deadlock.
	var syncCoord appleAuthCoordinator
	var syncCalls int
	syncCoord.authenticate(func(p Player, err error) {
		syncCalls++
		if !errors.Is(err, ErrUnauthenticated) {
			t.Errorf("first sync err = %v, want ErrUnauthenticated", err)
		}
		// Re-entrant call inside done starts cleanly.
		syncCoord.authenticate(func(p2 Player, err2 error) {
			syncCalls++
			if err2 != nil || p2 != wantPlayer {
				t.Errorf("re-entrant result = (%+v, %v), want (%+v, nil)", p2, err2, wantPlayer)
			}
		}, func() (Player, bool) { return Player{}, false }, func(finish func(Player, error)) bool {
			finish(wantPlayer, nil)
			return true
		})
	}, func() (Player, bool) { return Player{}, false }, func(finish func(Player, error)) bool {
		finish(Player{}, ErrUnauthenticated)
		return true
	})
	if syncCalls != 2 {
		t.Fatalf("sync + re-entrant callbacks = %d, want 2", syncCalls)
	}

	// 5. Failed install settles waiters with ErrUnavailable and resets pending.
	var failCoord appleAuthCoordinator
	var failErr error
	failCoord.authenticate(func(_ Player, err error) { failErr = err },
		func() (Player, bool) { return Player{}, false },
		func(func(Player, error)) bool { return false },
	)
	if !errors.Is(failErr, ErrUnavailable) {
		t.Fatalf("failed install err = %v, want ErrUnavailable", failErr)
	}
}

func TestAppleAuthenticateLocalPlayerObjCBlockFanOut(t *testing.T) {
	if _, err := purego.Dlopen("/System/Library/Frameworks/Foundation.framework/Foundation", purego.RTLD_NOW|purego.RTLD_GLOBAL); err != nil {
		t.Skipf("Foundation not loadable: %v", err)
	}

	type blockHeader struct {
		isa    unsafe.Pointer
		flags  int32
		res    int32
		invoke uintptr
	}
	invokeAuthBlock := func(b objc.Block, vc, errObj objc.ID) {
		raw := *(*unsafe.Pointer)(unsafe.Pointer(&b))
		header := (*blockHeader)(raw)
		var fn func(objc.Block, objc.ID, objc.ID)
		purego.RegisterFunc(&fn, header.invoke)
		fn(b, vc, errObj)
	}

	var (
		fakeMu       sync.Mutex
		authed       bool
		setCount     int
		storedBlock  objc.Block
		presentedVCs []objc.ID
	)
	fakeID := newNSString("G:fake-player")
	defer fakeID.Send(sel("release"))
	fakeName := newNSString("Fake Player")
	defer fakeName.Send(sel("release"))

	cls, err := objc.RegisterClass("NsgoFakeGKLocalPlayerAuthTest", objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{
		{
			Cmd: sel("isAuthenticated"),
			Fn: func(_ objc.ID, _ objc.SEL) bool {
				fakeMu.Lock()
				defer fakeMu.Unlock()
				return authed
			},
		},
		{
			Cmd: sel("gamePlayerID"),
			Fn: func(_ objc.ID, _ objc.SEL) objc.ID {
				return fakeID
			},
		},
		{
			Cmd: sel("displayName"),
			Fn: func(_ objc.ID, _ objc.SEL) objc.ID {
				return fakeName
			},
		},
		{
			Cmd: sel("setAuthenticateHandler:"),
			Fn: func(_ objc.ID, _ objc.SEL, b objc.Block) {
				fakeMu.Lock()
				setCount++
				if storedBlock != 0 {
					storedBlock.Release()
				}
				storedBlock = b.Copy()
				fakeMu.Unlock()
			},
		},
	})
	if err != nil {
		t.Fatalf("RegisterClass fake local player: %v", err)
	}
	lp := objc.ID(cls).Send(sel("new"))
	defer lp.Send(sel("release"))
	defer func() {
		fakeMu.Lock()
		if storedBlock != 0 {
			storedBlock.Release()
			storedBlock = 0
		}
		fakeMu.Unlock()
	}()

	var coord appleAuthCoordinator
	presentVC := func(vc objc.ID) {
		fakeMu.Lock()
		presentedVCs = append(presentedVCs, vc)
		fakeMu.Unlock()
	}

	var (
		got1, got2     Player
		err1, err2     error
		calls1, calls2 int
	)
	authenticateLocalPlayer(&coord, lp, func(p Player, err error) {
		calls1++
		got1, err1 = p, err
	}, presentVC)
	authenticateLocalPlayer(&coord, lp, func(p Player, err error) {
		calls2++
		got2, err2 = p, err
	}, presentVC)

	fakeMu.Lock()
	if setCount != 1 {
		fakeMu.Unlock()
		t.Fatalf("setAuthenticateHandler: called %d times for two overlapping calls, want 1", setCount)
	}
	blk := storedBlock
	fakeMu.Unlock()

	// Intermediate sign-in UI callback (vc != 0) presents VC without settling waiters.
	dummyVC := objc.ID(objc.GetClass("NSObject")).Send(sel("new"))
	defer dummyVC.Send(sel("release"))
	invokeAuthBlock(blk, dummyVC, 0)
	if calls1 != 0 || calls2 != 0 {
		t.Fatalf("callbacks fired on VC presentation: calls1=%d calls2=%d", calls1, calls2)
	}
	if len(presentedVCs) != 1 || presentedVCs[0] != dummyVC {
		t.Fatalf("presentedVCs = %v, want [%v]", presentedVCs, dummyVC)
	}

	// Sign-in completes: both waiters must run once with the authenticated Player.
	fakeMu.Lock()
	authed = true
	fakeMu.Unlock()
	invokeAuthBlock(blk, 0, 0)

	want := Player{ID: "G:fake-player", DisplayName: "Fake Player", Authenticated: true}
	if calls1 != 1 || err1 != nil || got1 != want {
		t.Fatalf("first caller = (%+v, %v) calls=%d, want (%+v, nil) calls=1", got1, err1, calls1, want)
	}
	if calls2 != 1 || err2 != nil || got2 != want {
		t.Fatalf("second caller = (%+v, %v) calls=%d, want (%+v, nil) calls=1", got2, err2, calls2, want)
	}

	// Subsequent call while authenticated returns immediately without setting handler again.
	var calls3 int
	var got3 Player
	authenticateLocalPlayer(&coord, lp, func(p Player, err error) {
		calls3++
		got3 = p
		if err != nil {
			t.Errorf("third caller err = %v, want nil", err)
		}
	}, presentVC)
	if calls3 != 1 || got3 != want {
		t.Fatalf("third caller = %+v calls=%d, want %+v calls=1", got3, calls3, want)
	}
	fakeMu.Lock()
	if setCount != 1 {
		fakeMu.Unlock()
		t.Fatalf("setAuthenticateHandler: called %d times after auth, want 1", setCount)
	}
	fakeMu.Unlock()
}
