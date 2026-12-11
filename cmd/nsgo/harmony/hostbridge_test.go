package harmony

import (
	"strings"
	"testing"

	"github.com/evanw/esbuild/pkg/api"
	"github.com/nsgo-dev/nsgo/cmd/nsgo/internal/jsvm"
)

func loadHostBridge(t *testing.T) *jsvm.Runtime {
	t.Helper()
	source, err := templates.ReadFile("templates/entry/src/main/ets/pages/HostBridge.ets")
	if err != nil {
		t.Fatal(err)
	}
	js := api.Transform(string(source), api.TransformOptions{
		Loader:     api.LoaderTS,
		Format:     api.FormatIIFE,
		GlobalName: "hostbridge",
	})
	if len(js.Errors) > 0 {
		t.Fatal(js.Errors)
	}
	vm := jsvm.New()
	if _, err := vm.RunString(string(js.Code)); err != nil {
		t.Fatal(err)
	}
	return vm
}

// TestHostMeasureText runs the actual ArkTS measureTextJSON helper to verify
// fontFamily forwarding, monospace vs proportional width differences, the
// single-call fast path when unwrapped text (including explicit newlines) fits
// width, and wrapped measurement when text exceeds width.
func TestHostMeasureText(t *testing.T) {
	vm := loadHostBridge(t)
	script := `
	(function() {
		var density = 3;
		var pxToVp = function(px) { return px / density; };
		function makeMeasurer() {
			var calls = [];
			function measureFn(opts) {
				calls.push({
					textContent: opts.textContent,
					fontSize: opts.fontSize,
					fontWeight: opts.fontWeight,
					italic: opts.italic,
					hasFamily: Object.prototype.hasOwnProperty.call(opts, 'fontFamily'),
					fontFamily: opts.fontFamily,
					hasConstraint: Object.prototype.hasOwnProperty.call(opts, 'constraintWidth'),
					constraintWidth: opts.constraintWidth
				});
				var charVp = opts.fontFamily === 'monospace' ? 10 : 5;
				var lineH = opts.fontSize * 1.25;
				var explicitLines = opts.textContent.split('\n');
				if (opts.constraintWidth === undefined) {
					var maxW = 0;
					for (var i = 0; i < explicitLines.length; i++) {
						var lw = explicitLines[i].length * charVp;
						if (lw > maxW) maxW = lw;
					}
					return { width: maxW * density, height: explicitLines.length * lineH * density };
				}
				var cw = opts.constraintWidth;
				var totalLines = 0;
				for (var j = 0; j < explicitLines.length; j++) {
					var lenW = explicitLines[j].length * charVp;
					totalLines += Math.max(1, Math.ceil(lenW / cw));
				}
				// Mirror @ohos.measure: constrained width reports constraintWidth.
				return { width: cw * density, height: totalLines * lineH * density };
			}
			return { calls: calls, fn: measureFn };
		}

		// 1. Default font omits fontFamily; monospace forwards fontFamily and measures wider.
		var m1 = makeMeasurer();
		var prop = JSON.parse(hostbridge.measureTextJSON('iiii', 16, 400, false, '', 0, pxToVp, m1.fn));
		var mono = JSON.parse(hostbridge.measureTextJSON('iiii', 16, 400, true, 'monospace', 0, pxToVp, m1.fn));
		if (m1.calls.length !== 2) return 'expected 2 calls, got ' + m1.calls.length;
		if (m1.calls[0].hasFamily) return 'empty family should omit fontFamily';
		if (!m1.calls[1].hasFamily || m1.calls[1].fontFamily !== 'monospace') return 'monospace fontFamily not forwarded';
		if (m1.calls[1].italic !== true) return 'italic not forwarded';
		if (!(mono[0] > prop[0])) return 'expected monospace width ' + mono[0] + ' > proportional ' + prop[0];

		// 2. Bounded width that fits unwrapped text skips the redundant second call.
		var m2 = makeMeasurer();
		var fits = JSON.parse(hostbridge.measureTextJSON('iiii', 16, 400, false, 'monospace', 100, pxToVp, m2.fn));
		if (m2.calls.length !== 1) return 'fitting bounded text should make 1 call, got ' + m2.calls.length;
		if (m2.calls[0].hasConstraint) return 'first call should be unconstrained';
		if (m2.calls[0].fontFamily !== 'monospace') return 'fitting bounded text lost fontFamily';
		if (fits[0] !== 40 || fits[1] !== 20) return 'unexpected fitting size ' + JSON.stringify(fits);

		// 3. Explicit newlines whose longest line fits width also take the 1-call fast path with exact multi-line height.
		var m3 = makeMeasurer();
		var multiFit = JSON.parse(hostbridge.measureTextJSON('hi\nworld', 16, 400, false, 'monospace', 60, pxToVp, m3.fn));
		if (m3.calls.length !== 1) return 'fitting multiline text should make 1 call, got ' + m3.calls.length;
		if (multiFit[0] !== 50 || multiFit[1] !== 40) return 'unexpected multiline fitting size ' + JSON.stringify(multiFit);

		// 4. Bounded width narrower than unwrapped width makes the second constrained call and forwards fontFamily.
		var m4 = makeMeasurer();
		var wrapped = JSON.parse(hostbridge.measureTextJSON('abcdefghij', 16, 400, false, 'monospace', 40, pxToVp, m4.fn));
		if (m4.calls.length !== 2) return 'wrapping text should make 2 calls, got ' + m4.calls.length;
		if (m4.calls[0].hasConstraint) return 'first call must be unconstrained';
		if (!m4.calls[1].hasConstraint || m4.calls[1].constraintWidth !== 40) return 'second call missing constraintWidth=40';
		if (m4.calls[0].fontFamily !== 'monospace' || m4.calls[1].fontFamily !== 'monospace') return 'wrapped calls lost fontFamily';
		if (wrapped[0] !== 40 || wrapped[1] !== 60) return 'unexpected wrapped size ' + JSON.stringify(wrapped);

		return 'ok';
	})()
	`
	res, err := vm.RunString(script)
	if err != nil {
		t.Fatal(err)
	}
	if got := res.String(); got != "ok" {
		t.Fatalf("measureTextJSON test failed: %s", got)
	}
}

// TestHostCoalescingDispatcher runs the actual ArkTS CoalescingDispatcher under
// simulated 120 Hz TouchMove, scroll, and zoom storms with slow runJavaScript
// promises, checking bounded in-flight/pending counts, causal ordering around
// Down/Up/Cancel and scrollend, multi-scroll independence, and error recovery.
func TestHostCoalescingDispatcher(t *testing.T) {
	vm := loadHostBridge(t)
	script := `
	(function() {
		function makeRunner() {
			var pending = [];
			var delivered = [];
			var maxInFlight = 0;
			function run(js) {
				var entry = { script: js, resolve: null, reject: null };
				var p = new Promise(function(resolve, reject) {
					entry.resolve = resolve;
					entry.reject = reject;
				});
				pending.push(entry);
				if (pending.length > maxInFlight) maxInFlight = pending.length;
				return p;
			}
			function resolveNext() {
				if (pending.length === 0) return false;
				var item = pending.shift();
				delivered.push(item.script);
				item.resolve('');
				return true;
			}
			function rejectNext(err) {
				if (pending.length === 0) return false;
				var item = pending.shift();
				delivered.push('ERR:' + item.script);
				item.reject(err);
				return true;
			}
			return {
				run: run,
				pending: pending,
				delivered: delivered,
				getMaxInFlight: function() { return maxInFlight; },
				resolveNext: resolveNext,
				rejectNext: rejectNext
			};
		}

		// Expose helper to step microtasks from Go between Promise settlements.
		globalThis.__test = { makeRunner: makeRunner };
		return 'ready';
	})()
	`
	if _, err := vm.RunString(script); err != nil {
		t.Fatal(err)
	}

	// Each RunString drains the microtask queue at script completion in moejs,
	// so settling one pending Promise per RunString deterministically advances
	// the async chain.
	run := func(code string) string {
		t.Helper()
		v, err := vm.RunString(code)
		if err != nil {
			t.Fatalf("JS error in %s: %v", code, err)
		}
		return v.String()
	}

	// Scenario 1: 120 Hz TouchMove storm between Down and Up with slow runJavaScript.
	if got := run(`
		(function() {
			var r = __test.makeRunner();
			var d = new hostbridge.CoalescingDispatcher(r.run);
			globalThis.__s1 = { r: r, d: d };
			d.enqueue('Down(0,0)');
			for (var i = 1; i <= 120; i++) {
				d.enqueueCoalesced('touchmove', 'Move(' + i + ',' + (i * 2) + ')');
				if (d.pendingCount() > 1) return 'pending exceeded 1 during move burst: ' + d.pendingCount();
				if (r.pending.length !== 1) return 'in-flight exceeded 1 during move burst: ' + r.pending.length;
			}
			d.enqueue('Up(120,240)');
			if (d.pendingCount() !== 2) return 'expected [Move(120), Up] pending=2, got ' + d.pendingCount();
			if (r.pending.length !== 1) return 'expected 1 in flight before resolve, got ' + r.pending.length;
			return 'ok';
		})()
	`); got != "ok" {
		t.Fatalf("scenario 1 setup: %s", got)
	}
	for range 3 {
		run(`__s1.r.resolveNext()`)
	}
	if got := run(`
		(function() {
			var r = __s1.r, d = __s1.d;
			if (d.isInFlight() || d.pendingCount() !== 0) return 'dispatcher not idle';
			if (r.getMaxInFlight() !== 1) return 'maxInFlight=' + r.getMaxInFlight();
			var want = JSON.stringify(['Down(0,0)', 'Move(120,240)', 'Up(120,240)']);
			var got = JSON.stringify(r.delivered);
			return got === want ? 'ok' : 'got ' + got + ' want ' + want;
		})()
	`); got != "ok" {
		t.Fatalf("scenario 1 drain: %s", got)
	}

	// Scenario 2: 120 Hz scroll burst + scrollend and two independent scroll views.
	if got := run(`
		(function() {
			var r = __test.makeRunner();
			var d = new hostbridge.CoalescingDispatcher(r.run);
			globalThis.__s2 = { r: r, d: d };
			// First scroll starts immediately (in-flight).
			d.enqueueCoalesced('scroll:10', 'scroll(10,0,1)');
			for (var i = 2; i <= 120; i++) {
				d.enqueueCoalesced('scroll:10', 'scroll(10,0,' + i + ')');
				if (d.pendingCount() > 1) return 'scroll pending exceeded 1: ' + d.pendingCount();
			}
			// Concurrent scroll view 20 coalesces independently without overwriting 10.
			d.enqueueCoalesced('scroll:20', 'scroll(20,5,0)');
			d.enqueueCoalesced('scroll:20', 'scroll(20,15,0)');
			if (d.pendingCount() !== 2) return 'expected 2 pending (scroll:10 + scroll:20), got ' + d.pendingCount();
			// scrollend acts as a barrier after scroll(10,0,120).
			d.enqueue('scrollend(10)');
			// A subsequent scroll after scrollend must not merge before scrollend.
			d.enqueueCoalesced('scroll:10', 'scroll(10,0,125)');
			d.enqueueCoalesced('scroll:10', 'scroll(10,0,130)');
			return 'ok';
		})()
	`); got != "ok" {
		t.Fatalf("scenario 2 setup: %s", got)
	}
	for range 5 {
		run(`__s2.r.resolveNext()`)
	}
	if got := run(`
		(function() {
			var r = __s2.r, d = __s2.d;
			if (d.isInFlight() || d.pendingCount() !== 0) return 'dispatcher not idle';
			if (r.getMaxInFlight() !== 1) return 'maxInFlight=' + r.getMaxInFlight();
			var want = JSON.stringify([
				'scroll(10,0,1)',
				'scroll(10,0,120)',
				'scroll(20,15,0)',
				'scrollend(10)',
				'scroll(10,0,130)'
			]);
			var got = JSON.stringify(r.delivered);
			return got === want ? 'ok' : 'got ' + got + ' want ' + want;
		})()
	`); got != "ok" {
		t.Fatalf("scenario 2 drain: %s", got)
	}

	// Scenario 3: Multi-gesture Down/Move/Up/Cancel and zoom coalescing.
	if got := run(`
		(function() {
			var r = __test.makeRunner();
			var d = new hostbridge.CoalescingDispatcher(r.run);
			globalThis.__s3 = { r: r, d: d };
			d.enqueue('Down1');
			d.enqueueCoalesced('touchmove', 'Move1a');
			d.enqueueCoalesced('touchmove', 'Move1b');
			d.enqueue('Up1');
			d.enqueue('Down2');
			d.enqueueCoalesced('touchmove', 'Move2a');
			d.enqueueCoalesced('zoom:7', 'zoom(7,1.2)');
			d.enqueueCoalesced('touchmove', 'Move2b');
			d.enqueueCoalesced('zoom:7', 'zoom(7,2.0)');
			d.enqueue('Cancel2');
			return 'ok';
		})()
	`); got != "ok" {
		t.Fatalf("scenario 3 setup: %s", got)
	}
	for range 7 {
		run(`__s3.r.resolveNext()`)
	}
	if got := run(`
		(function() {
			var r = __s3.r, d = __s3.d;
			if (d.isInFlight() || d.pendingCount() !== 0) return 'dispatcher not idle';
			var want = JSON.stringify([
				'Down1', 'Move1b', 'Up1',
				'Down2', 'Move2b', 'zoom(7,2.0)', 'Cancel2'
			]);
			var got = JSON.stringify(r.delivered);
			return got === want ? 'ok' : 'got ' + got + ' want ' + want;
		})()
	`); got != "ok" {
		t.Fatalf("scenario 3 drain: %s", got)
	}

	// Scenario 4: Rejected Promise and synchronous throw do not wedge the queue.
	if got := run(`
		(function() {
			var r = __test.makeRunner();
			var calls = 0;
			var d = new hostbridge.CoalescingDispatcher(function(js) {
				calls++;
				if (js === 'THROW') throw new Error('boom');
				return r.run(js);
			});
			globalThis.__s4 = { r: r, d: d };
			d.enqueue('FAIL_ASYNC');
			d.enqueue('THROW');
			d.enqueue('RECOVERED');
			return 'ok';
		})()
	`); got != "ok" {
		t.Fatalf("scenario 4 setup: %s", got)
	}
	run(`__s4.r.rejectNext(new Error('js eval failed'))`)
	run(`__s4.r.resolveNext()`)
	if got := run(`
		(function() {
			var r = __s4.r, d = __s4.d;
			if (d.isInFlight() || d.pendingCount() !== 0) return 'dispatcher wedged after error';
			var want = JSON.stringify(['ERR:FAIL_ASYNC', 'RECOVERED']);
			var got = JSON.stringify(r.delivered);
			return got === want ? 'ok' : 'got ' + got + ' want ' + want;
		})()
	`); got != "ok" {
		t.Fatalf("scenario 4 drain: %s", got)
	}
}

// TestHostWiresMeasureAndCoalescing checks that Index.ets delegates
// Bridge.measure and touch/scroll/zoom/send dispatch to HostBridge.ets.
func TestHostWiresMeasureAndCoalescing(t *testing.T) {
	srcBytes, err := templates.ReadFile("templates/entry/src/main/ets/pages/Index.ets")
	if err != nil {
		t.Fatal(err)
	}
	src := string(srcBytes)
	for _, want := range []string{
		"from './HostBridge'",
		"measureTextJSON(",
		"mo.fontFamily = req.fontFamily;",
		"mo.constraintWidth = req.constraintWidth;",
		"new CoalescingDispatcher(",
		"this.dispatcher().enqueueCoalesced('touchmove', script);",
		"this.dispatcher().enqueue(script);",
		"this.dispatcher().enqueueCoalesced('scroll:' + id,",
		"this.dispatcher().enqueueCoalesced('zoom:' + id,",
		"this.dispatcher().enqueue(js);",
	} {
		if !strings.Contains(src, want) {
			t.Errorf("Index.ets missing HostBridge wiring %q", want)
		}
	}
}
