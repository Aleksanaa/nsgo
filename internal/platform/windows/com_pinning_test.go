//go:build windows

package windows

import (
	"runtime"
	"testing"
	"unsafe"
	"weak"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func churnAndGC() {
	for range 4 {
		junk := make([][]byte, 64)
		for i := range junk {
			junk[i] = make([]byte, 4096)
			junk[i][0] = byte(i)
		}
		runtime.KeepAlive(junk)
		runtime.GC()
	}
}

func uiaPinCount() int {
	uiaElementsMu.Lock()
	defer uiaElementsMu.Unlock()
	return len(uiaElements)
}

func dropTargetPinCount() int {
	dropTargetsMu.Lock()
	defer dropTargetsMu.Unlock()
	return len(dropTargets)
}

func toastFactoryPinCount() int {
	toastFactories.Lock()
	defer toastFactories.Unlock()
	return len(toastFactories.items)
}

func TestUIAElementPinnedAcrossForgetPartsAndGC(t *testing.T) {
	origDisconnect := disconnectUIAProvider
	var disconnected []*uiaElement
	disconnectUIAProvider = func(e *uiaElement) {
		disconnected = append(disconnected, e)
	}
	defer func() { disconnectUIAProvider = origDisconnect }()

	v := &view{
		id:      2,
		kind:    driver.KindCanvas,
		drawing: &driver.Drawing{Nodes: make([]driver.CanvasNode, 2)},
	}
	w := &window{hwnd: 1, views: []*view{nil, nil, v}}

	var wp weak.Pointer[uiaElement]
	func() {
		e := w.element(2, 1)
		if refs := uiaAddRef(&e.simple); refs != 1 {
			t.Fatalf("uiaAddRef = %d, want 1", refs)
		}
		wp = weak.Make(e)
		w.forgetParts(2, 0, 2)
		if w.uia[uiaKey(2, 1)] != nil {
			t.Fatal("forgetParts left provider in w.uia")
		}
		if !e.disconnected.Load() {
			t.Fatal("forgetParts did not mark provider disconnected")
		}
	}()

	if len(disconnected) != 1 {
		t.Fatalf("disconnected %d providers, want 1", len(disconnected))
	}
	// Clear slice holding the strong reference before GC.
	disconnected = nil

	churnAndGC()

	if got := uiaPinCount(); got != 1 {
		t.Fatalf("uiaElements pin count = %d while COM ref held, want 1", got)
	}

	func() {
		e := wp.Value()
		if e == nil {
			t.Fatal("uiaElement collected while COM refcount > 0")
		}
		var out unsafe.Pointer
		if hr := uiaQueryInterface(&e.simple, &iidRawElementProviderFragment, &out); hr != sOK || out == nil {
			t.Fatalf("QueryInterface(Fragment) = %#x, out=%v", hr, out)
		}
		frag := (*uiaIface)(out)
		if refs := uiaRelease(frag); refs != 1 {
			t.Fatalf("first Release = %d, want 1", refs)
		}
		if got := uiaPinCount(); got != 1 {
			t.Fatalf("uiaElements pin count = %d after intermediate Release, want 1", got)
		}
		if refs := uiaRelease(&e.simple); refs != 0 {
			t.Fatalf("final Release = %d, want 0", refs)
		}
	}()

	if got := uiaPinCount(); got != 0 {
		t.Fatalf("uiaElements leaked %d entries after final Release", got)
	}
	churnAndGC()
	if wp.Value() != nil {
		t.Fatal("uiaElement remained reachable after final Release")
	}
}

func TestUIAForgetUIADisconnectsRootLastAndKeepsPinned(t *testing.T) {
	origDisconnect := disconnectUIAProvider
	var keys []uint64
	disconnectUIAProvider = func(e *uiaElement) {
		keys = append(keys, uiaKey(e.id, e.part))
	}
	defer func() { disconnectUIAProvider = origDisconnect }()

	v := &view{
		id:      2,
		kind:    driver.KindCanvas,
		drawing: &driver.Drawing{Nodes: make([]driver.CanvasNode, 1)},
	}
	w := &window{hwnd: 1, views: []*view{nil, nil, v}}

	var wp weak.Pointer[uiaElement]
	func() {
		root := w.element(0, 0)
		_ = w.element(2, 0)
		_ = w.element(2, 1)
		uiaAddRef(&root.simple)
		wp = weak.Make(root)
		w.forgetUIA()
		if w.uia != nil {
			t.Fatal("forgetUIA did not clear w.uia")
		}
	}()

	if len(keys) != 3 {
		t.Fatalf("disconnected %d keys (%v), want 3", len(keys), keys)
	}
	if keys[len(keys)-1] != uiaKey(0, 0) {
		t.Fatalf("root provider was not disconnected last: order = %v", keys)
	}

	churnAndGC()

	func() {
		root := wp.Value()
		if root == nil {
			t.Fatal("root uiaElement collected while COM refcount > 0")
		}
		if _, alive := root.alive(); alive {
			t.Fatal("disconnected root uiaElement still reports alive")
		}
		var out unsafe.Pointer
		if hr := uiaQueryInterface(&root.simple, &iidRawElementProviderFragRoot, &out); hr != sOK || out == nil {
			t.Fatalf("QueryInterface(FragmentRoot) = %#x, out=%v", hr, out)
		}
		if refs := uiaRelease((*uiaIface)(out)); refs != 1 {
			t.Fatalf("first Release = %d, want 1", refs)
		}
		if refs := uiaRelease(&root.simple); refs != 0 {
			t.Fatalf("final Release = %d, want 0", refs)
		}
	}()

	if got := uiaPinCount(); got != 0 {
		t.Fatalf("uiaElements leaked %d entries after root final Release", got)
	}
	churnAndGC()
	if wp.Value() != nil {
		t.Fatal("root uiaElement remained reachable after final Release")
	}
}

func TestDropTargetPinnedAcrossRevokeDropAndGC(t *testing.T) {
	origOleInit := callOleInitialize
	origOleUninit := callOleUninitialize
	origReg := callRegisterDragDrop
	origRev := callRevokeDragDrop
	defer func() {
		callOleInitialize = origOleInit
		callOleUninitialize = origOleUninit
		callRegisterDragDrop = origReg
		callRevokeDragDrop = origRev
	}()

	var registered *dropTarget
	callOleInitialize = func() uintptr { return sOK }
	callOleUninitialize = func() {}
	callRegisterDragDrop = func(_, _ uintptr) uintptr {
		// Real RegisterDragDrop calls AddRef on the registered IDropTarget.
		if registered != nil {
			dropAddRef(registered)
		}
		return sOK
	}
	callRevokeDragDrop = func(_ uintptr) uintptr {
		// Real RevokeDragDrop releases the registration reference.
		if registered != nil {
			dropRelease(registered)
			registered = nil
		}
		return sOK
	}

	v := &view{id: 1, events: 1 << driver.EventFileDrop}
	w := &window{hwnd: 1, drops: map[*view]bool{v: true}}

	var wp weak.Pointer[dropTarget]
	func() {
		// Simulate RegisterDragDrop + an active DoDragDrop retaining an extra COM ref.
		tObj := newDropTarget(w)
		registered = tObj
		if hr := callRegisterDragDrop(w.hwnd, uintptr(unsafe.Pointer(tObj))); failed(hr) {
			t.Fatalf("registerDragDrop failed: %#x", hr)
		}
		w.drop = tObj
		dropAddRef(tObj) // active drag holds an extra ref (refs = 3)
		wp = weak.Make(tObj)

		w.revokeDrop() // RevokeDragDrop -> refs=2, Go release -> refs=1
		if w.drop != nil {
			t.Fatal("revokeDrop did not clear w.drop")
		}
	}()

	churnAndGC()

	if got := dropTargetPinCount(); got != 1 {
		t.Fatalf("dropTargets pin count = %d while COM ref held, want 1", got)
	}

	func() {
		tObj := wp.Value()
		if tObj == nil {
			t.Fatal("dropTarget collected while COM refcount > 0")
		}
		var out unsafe.Pointer
		if hr := dropQueryInterface(tObj, &iidDropTarget, &out); hr != sOK || out == nil {
			t.Fatalf("dropQueryInterface = %#x, out=%v", hr, out)
		}
		if refs := dropRelease((*dropTarget)(out)); refs != 1 {
			t.Fatalf("intermediate dropRelease = %d, want 1", refs)
		}
		if refs := dropRelease(tObj); refs != 0 {
			t.Fatalf("final dropRelease = %d, want 0", refs)
		}
	}()

	if got := dropTargetPinCount(); got != 0 {
		t.Fatalf("dropTargets leaked %d entries after final Release", got)
	}
	churnAndGC()
	if wp.Value() != nil {
		t.Fatal("dropTarget remained reachable after final Release")
	}
}

func TestDropTargetFailureDoesNotLeakPinAndPairsOLE(t *testing.T) {
	origOleInit := callOleInitialize
	origOleUninit := callOleUninitialize
	origReg := callRegisterDragDrop
	origRev := callRevokeDragDrop
	defer func() {
		callOleInitialize = origOleInit
		callOleUninitialize = origOleUninit
		callRegisterDragDrop = origReg
		callRevokeDragDrop = origRev
	}()

	var oleInits, oleUninits int
	var regHR uintptr = sOK
	callOleInitialize = func() uintptr {
		oleInits++
		return sOK
	}
	callOleUninitialize = func() {
		oleUninits++
	}
	callRegisterDragDrop = func(_, _ uintptr) uintptr { return regHR }
	callRevokeDragDrop = func(_ uintptr) uintptr { return sOK }

	v := &view{id: 1, events: 1 << driver.EventFileDrop}
	w := &window{hwnd: 1, drops: map[*view]bool{}}

	// Multiple 0 -> 1 -> 0 transitions initialize OLE once for the window.
	for range 3 {
		w.drops[v] = true
		w.updateDrop()
		if w.drop == nil {
			t.Fatal("updateDrop did not register drop target")
		}
		delete(w.drops, v)
		w.updateDrop()
		if w.drop != nil {
			t.Fatal("updateDrop did not revoke drop target")
		}
	}
	if oleInits != 1 || oleUninits != 0 {
		t.Fatalf("OLE counts after 3 drop cycles = (%d init, %d uninit), want (1, 0)", oleInits, oleUninits)
	}
	if got := dropTargetPinCount(); got != 0 {
		t.Fatalf("dropTargets leaked %d entries after revoke cycles", got)
	}

	// RegisterDragDrop failure must release and unpin the newly created dropTarget.
	regHR = 0x80004005 // E_FAIL
	w.drops[v] = true
	w.updateDrop()
	if w.drop != nil {
		t.Fatal("failed RegisterDragDrop left w.drop set")
	}
	if got := dropTargetPinCount(); got != 0 {
		t.Fatalf("dropTargets leaked %d entries after RegisterDragDrop failure", got)
	}

	// Window destroy balances OleInitialize exactly once (and is idempotent).
	w.uninitOLE()
	w.uninitOLE()
	if oleInits != 1 || oleUninits != 1 {
		t.Fatalf("OLE counts after uninitOLE = (%d init, %d uninit), want (1, 1)", oleInits, oleUninits)
	}

	// Failed OleInitialize (RPC_E_CHANGED_MODE) must not pair with OleUninitialize.
	callOleInitialize = func() uintptr {
		oleInits++
		return 0x80010106 // RPC_E_CHANGED_MODE
	}
	w2 := &window{hwnd: 2, drops: map[*view]bool{v: true}}
	w2.updateDrop()
	if w2.oleInitialized || w2.drop != nil {
		t.Fatal("RPC_E_CHANGED_MODE must not mark OLE initialized or register drop target")
	}
	w2.uninitOLE()
	if oleUninits != 1 {
		t.Fatalf("OleUninitialize called on failed OleInitialize: uninits=%d, want 1", oleUninits)
	}
}

func TestToastClassFactoryPinnedAcrossUnregisterAndGC(t *testing.T) {
	toastActivation.Lock()
	origCLSID, origCookie, origFactory := toastActivation.clsid, toastActivation.cookie, toastActivation.factory
	toastActivation.clsid, toastActivation.cookie, toastActivation.factory = guid{}, 0, nil
	toastActivation.Unlock()
	defer func() {
		toastActivation.Lock()
		toastActivation.clsid, toastActivation.cookie, toastActivation.factory = origCLSID, origCookie, origFactory
		toastActivation.Unlock()
	}()

	var wp weak.Pointer[toastClassFactory]
	func() {
		f := newToastClassFactory()
		toastActivation.Lock()
		toastActivation.cookie = 0
		toastActivation.factory = f
		toastActivation.Unlock()

		// Simulate COM RPC activation holding a reference beyond Go's registration.
		if refs := toastClassFactoryAddRef(f); refs != 2 {
			t.Fatalf("toastClassFactoryAddRef = %d, want 2", refs)
		}
		wp = weak.Make(f)

		unregisterToastActivator()
		toastActivation.Lock()
		stillSet := toastActivation.factory != nil
		toastActivation.Unlock()
		if stillSet {
			t.Fatal("unregisterToastActivator did not clear toastActivation.factory")
		}
	}()

	churnAndGC()

	if got := toastFactoryPinCount(); got != 1 {
		t.Fatalf("toastFactories pin count = %d while COM ref held, want 1", got)
	}

	func() {
		f := wp.Value()
		if f == nil {
			t.Fatal("toastClassFactory collected while COM refcount > 0")
		}
		var out unsafe.Pointer
		if hr := toastClassFactoryQueryInterface(f, &iidClassFactory, &out); hr != sOK || out == nil {
			t.Fatalf("toastClassFactoryQueryInterface = %#x, out=%v", hr, out)
		}
		if refs := toastClassFactoryRelease((*toastClassFactory)(out)); refs != 1 {
			t.Fatalf("intermediate Release = %d, want 1", refs)
		}
		if refs := toastClassFactoryRelease(f); refs != 0 {
			t.Fatalf("final Release = %d, want 0", refs)
		}
	}()

	if got := toastFactoryPinCount(); got != 0 {
		t.Fatalf("toastFactories leaked %d entries after final Release", got)
	}
	churnAndGC()
	if wp.Value() != nil {
		t.Fatal("toastClassFactory remained reachable after final Release")
	}
}
