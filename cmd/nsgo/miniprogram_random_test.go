package main

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"strings"
	"testing"

	"golang.org/x/crypto/chacha20"

	"github.com/nsgo-dev/nsgo/cmd/nsgo/internal/jsvm"
)

// randomTestPrelude runs before random.js and runtime.js in these tests: Math.random throws, so any use of it fails the test, and hex helpers carry bytes between Go and JS.
const randomTestPrelude = `
Math.random = function () { throw new Error('Math.random used') }
var console = { log() {}, warn() {}, error() {} }
function hex(a) { var s = ''; for (var i = 0; i < a.length; i++) s += (a[i] < 16 ? '0' : '') + a[i].toString(16); return s }
function unhex(s) { var a = new Uint8Array(s.length / 2); for (var i = 0; i < a.length; i++) a[i] = parseInt(s.substr(2 * i, 2), 16); return a }
function check(condition, message) { if (!condition) throw new Error(message) }
function words(b) { var w = new Uint32Array(b.length / 4); for (var i = 0; i < w.length; i++) w[i] = b[4*i] | (b[4*i+1] << 8) | (b[4*i+2] << 16) | (b[4*i+3] << 24); return w }
`

// randomModule runs random.js in vm and returns its exports.
func randomModule(t *testing.T, vm *jsvm.Runtime) jsvm.Value {
	t.Helper()
	src, err := miniprogramRuntime.ReadFile("miniprogram/common/nsgo/random.js")
	if err != nil {
		t.Fatal(err)
	}
	v, err := vm.RunString("(function (module) {\n" + string(src) + "\nreturn module.exports\n})({})")
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// runRandomModule runs random.js with randomTestPrelude, its exports in the global random.
func runRandomModule(t *testing.T) *jsvm.Runtime {
	t.Helper()
	vm := jsvm.New()
	if _, err := vm.RunString(randomTestPrelude); err != nil {
		t.Fatal(err)
	}
	vm.Set("random", randomModule(t, vm))
	return vm
}

func runJS(t *testing.T, vm *jsvm.Runtime, src string) string {
	t.Helper()
	v, err := vm.RunString(src)
	if err != nil {
		t.Fatal(err)
	}
	return v.String()
}

func unhexT(t *testing.T, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(strings.Join(strings.Fields(s), ""))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// generatorModel is random.js's generator in Go over x/crypto's ChaCha20: each read takes block 0's first 32 bytes as the next key and gives the keystream from block 1; a seed is XORed into the key.
type generatorModel struct{ key [32]byte }

func (m *generatorModel) seed(b []byte) {
	for i := range m.key {
		m.key[i] ^= b[i]
	}
}

func (m *generatorModel) read(n int) []byte {
	c, err := chacha20.NewUnauthenticatedCipher(m.key[:], make([]byte, 12))
	if err != nil {
		panic(err)
	}
	ks := make([]byte, 64+n)
	c.XORKeyStream(ks, ks)
	copy(m.key[:], ks[:32])
	return ks[64:]
}

// TestMiniProgramRandomChaCha20 checks random.js's ChaCha20 block against RFC 8439's test vectors and x/crypto's ChaCha20.
func TestMiniProgramRandomChaCha20(t *testing.T) {
	vm := runRandomModule(t)
	block := func(key, nonce []byte, counter uint32) string {
		return runJS(t, vm, fmt.Sprintf(`(function () { var out = new Uint8Array(64); random.chacha20Block(words(unhex(%q)), %d, words(unhex(%q)), out); return hex(out) })()`,
			hex.EncodeToString(key), counter, hex.EncodeToString(nonce)))
	}
	seq := make([]byte, 32)
	for i := range seq {
		seq[i] = byte(i)
	}
	// RFC 8439, 2.3.2.
	if got, want := block(seq, unhexT(t, "000000090000004a00000000"), 1), "10f1e7e4d13b5915500fdd1fa32071c4c7d1f4c733c068030422aa9ac3d46c4ed2826446079faa0914c2d705d98b02a2b5129cd1de164eb9cbd083e8a2503c4e"; got != want {
		t.Errorf("RFC 8439 2.3.2 block = %s, want %s", got, want)
	}
	// RFC 8439, A.1, test vectors #1 and #2.
	if got, want := block(make([]byte, 32), make([]byte, 12), 0), "76b8e0ada0f13d90405d6ae55386bd28bdd219b8a08ded1aa836efcc8b770dc7da41597c5157488d7724e03fb8d84a376a43b8f41518a11cc387b669b2ee6586"; got != want {
		t.Errorf("RFC 8439 A.1 #1 block = %s, want %s", got, want)
	}
	if got, want := block(make([]byte, 32), make([]byte, 12), 1), "9f07e7be5551387a98ba977c732d080dcb0f29a048e3656912c6533e32ee7aed29b721769ce64e43d57133b074d839d531ed1f28510afb45ace10a1f4b794d6f"; got != want {
		t.Errorf("RFC 8439 A.1 #2 block = %s, want %s", got, want)
	}
	// RFC 8439, 2.4.2: the keystream from counter 1 encrypts the sunscreen text.
	plain := []byte("Ladies and Gentlemen of the class of '99: If I could offer you only one tip for the future, sunscreen would be it.")
	nonce := unhexT(t, "000000000000004a00000000")
	var stream []byte
	for counter := uint32(1); len(stream) < len(plain); counter++ {
		stream = append(stream, unhexT(t, block(seq, nonce, counter))...)
	}
	cipher := make([]byte, len(plain))
	for i := range plain {
		cipher[i] = plain[i] ^ stream[i]
	}
	want := unhexT(t, `6e2e359a2568f98041ba0728dd0d6981e97e7aec1d4360c20a27afccfd9fae0bf91b65c5524733ab8f593dabcd62b3571639d624e65152ab8f530c359f0861d807ca0dbf500d6a6156a38e088a22b65e52bc514d16ccf806818ce91ab77937365af90bbf74a35be6b40b8eedf2785e42874d`)
	if !bytes.Equal(cipher, want) {
		t.Errorf("RFC 8439 2.4.2 ciphertext = %x, want %x", cipher, want)
	}
	// Keys, nonces and counters with every bit pattern, against x/crypto.
	for i, tc := range []struct {
		fill    byte
		counter uint32
	}{{0xff, 0xffffffff}, {0x80, 0x80000000}, {0x5a, 7}} {
		key := bytes.Repeat([]byte{tc.fill}, 32)
		key[i] ^= 0x13
		n := bytes.Repeat([]byte{tc.fill ^ 0x3c}, 12)
		c, err := chacha20.NewUnauthenticatedCipher(key, n)
		if err != nil {
			t.Fatal(err)
		}
		c.SetCounter(tc.counter)
		ks := make([]byte, 64)
		c.XORKeyStream(ks, ks)
		if got := block(key, n, tc.counter); got != hex.EncodeToString(ks) {
			t.Errorf("block(%x, %x, %d) = %s, want %x", key, n, tc.counter, got, ks)
		}
	}
}

// TestMiniProgramRandomGenerator checks the generator's stream against generatorModel, that it refuses reads before a seed and past the web's quota, and that different seeds give different streams.
func TestMiniProgramRandomGenerator(t *testing.T) {
	vm := runRandomModule(t)
	seed1 := bytes.Repeat([]byte{0xa7}, 32)
	seed1[0] = 1
	seed2 := bytes.Repeat([]byte{0x3c}, 32)
	runJS(t, vm, `var gen = random.createGenerator()
var refused = false
try { gen.getRandomValues(new Uint8Array(1)) } catch (e) { refused = /has a seed/.test(e.message) }
check(refused && !gen.seeded(), 'read before the seed')`)
	runJS(t, vm, fmt.Sprintf(`gen.seed(unhex(%q)); check(gen.seeded(), 'not seeded')`, hex.EncodeToString(seed1)))
	var m generatorModel
	m.seed(seed1)
	for _, n := range []int{0, 1, 31, 32, 33, 63, 64, 65, 1000, 65536} {
		got := runJS(t, vm, fmt.Sprintf(`hex(gen.getRandomValues(new Uint8Array(%d)))`, n))
		if want := hex.EncodeToString(m.read(n)); got != want {
			t.Fatalf("read of %d = %.80s..., want %.80s...", n, got, want)
		}
	}
	// A view into a larger buffer is filled in place, and wider integer arrays by their bytes.
	got := runJS(t, vm, `(function () { var b = new Uint8Array(20); var v = new Uint8Array(b.buffer, 4, 8); check(gen.getRandomValues(v) === v, 'returns another array'); return hex(b) })()`)
	if want := "00000000" + hex.EncodeToString(m.read(8)) + strings.Repeat("00", 8); got != want {
		t.Errorf("subarray read = %s, want %s", got, want)
	}
	got = runJS(t, vm, `(function () { var w = new Uint32Array(3); gen.getRandomValues(w); return hex(new Uint8Array(w.buffer)) })()`)
	if want := hex.EncodeToString(m.read(12)); got != want {
		t.Errorf("Uint32Array read = %s, want %s", got, want)
	}
	// A reseed is mixed into the key.
	runJS(t, vm, fmt.Sprintf(`gen.seed(unhex(%q))`, hex.EncodeToString(seed2)))
	m.seed(seed2)
	if got, want := runJS(t, vm, `hex(gen.getRandomValues(new Uint8Array(48)))`), hex.EncodeToString(m.read(48)); got != want {
		t.Errorf("read after reseed = %s, want %s", got, want)
	}
	runJS(t, vm, `var quota = false
try { gen.getRandomValues(new Uint8Array(65537)) } catch (e) { quota = /QuotaExceeded/.test(e.message) }
check(quota, 'read past 65536 bytes')
var short = false
try { random.createGenerator().seed(new Uint8Array(31)) } catch (e) { short = true }
check(short, 'short seed accepted')`)
	// Two generators with different seeds give different streams; the same seed gives the same.
	runJS(t, vm, fmt.Sprintf(`var a = random.createGenerator(), b = random.createGenerator(), c = random.createGenerator()
a.seed(unhex(%[1]q)); b.seed(unhex(%[2]q)); c.seed(unhex(%[1]q))
var x = hex(a.getRandomValues(new Uint8Array(64))), y = hex(b.getRandomValues(new Uint8Array(64))), z = hex(c.getRandomValues(new Uint8Array(64)))
check(x !== y, 'different seeds, same stream')
check(x === z, 'same seed, different stream')
check(x !== hex(a.getRandomValues(new Uint8Array(64))), 'a read repeated')`, hex.EncodeToString(seed1), hex.EncodeToString(seed2)))
}

// TestMiniProgramRandomHostSource checks that seeds come from the host's getRandomValues in each shape it has, that the generator reseeds from it in the background until stopped, and that a host without one, or whose source fails, starts from weak entropy and says so.
func TestMiniProgramRandomHostSource(t *testing.T) {
	vm := runRandomModule(t)
	seed1 := bytes.Repeat([]byte{0x11}, 32)
	seed2 := bytes.Repeat([]byte{0x22}, 32)
	runJS(t, vm, fmt.Sprintf(`var seeds = [unhex(%q), unhex(%q)], asked = []
function give(o) { asked.push(o.length); var s = seeds[asked.length - 1]; o.success({ randomValues: s.buffer.slice(0), errMsg: 'getRandomValues:ok' }) }
var timers = { queued: null, cleared: 0, setTimeout(f, ms) { check(ms === random.RESEED_MS, 'interval ' + ms); this.queued = f; return 7 }, clearTimeout(id) { check(id === 7, 'cleared ' + id); this.cleared++ } }
var gen = random.createGenerator(), seeding = null, failed = null
function noWeak() { throw new Error('weak entropy with a secure source') }
random.seed(gen, random.hostSource({ getRandomValues: give }), timers, noWeak).then(function (s) { seeding = s }).catch(function (e) { failed = e })`,
		hex.EncodeToString(seed1), hex.EncodeToString(seed2)))
	runJS(t, vm, `if (failed) throw failed
check(seeding && seeding.secure === true && asked.join() === '32' && timers.queued, 'seeded ' + asked.join())`)
	var m generatorModel
	m.seed(seed1)
	if got, want := runJS(t, vm, `hex(gen.getRandomValues(new Uint8Array(40)))`), hex.EncodeToString(m.read(40)); got != want {
		t.Errorf("read after host seed = %s, want %s", got, want)
	}
	// The background reseed takes the host's next bytes and queues the next one.
	runJS(t, vm, `var f = timers.queued; timers.queued = null; f()`)
	runJS(t, vm, `check(asked.join() === '32,32' && timers.queued, 'reseeded ' + asked.join())`)
	m.seed(seed2)
	if got, want := runJS(t, vm, `hex(gen.getRandomValues(new Uint8Array(40)))`), hex.EncodeToString(m.read(40)); got != want {
		t.Errorf("read after reseed = %s, want %s", got, want)
	}
	runJS(t, vm, `seeding.stop(); check(timers.cleared === 1, 'reseed timer kept')`)

	// WeChat mini games' UserCryptoManager, and a standard crypto object.
	runJS(t, vm, `var got = []
var manager = { getRandomValues(o) { got.push('manager'); o.success({ randomValues: new Uint8Array(o.length).fill(5).buffer }) } }
random.hostSource({ getUserCryptoManager: () => manager })(32).then(function (b) { got.push(hex(b)) })
random.hostSource({}, { getRandomValues(a) { a.fill(9); return a } })(4).then(function (b) { got.push(hex(b)) })
var direct = random.hostSource({ getRandomValues(o) { got.push('direct') }, getUserCryptoManager() { throw new Error('manager over direct') } })
direct(32)`)
	runJS(t, vm, `check(got.join() === 'manager,direct,' + '05'.repeat(32) + ',09090909', 'sources ' + got.join())`)

	// A host with no secure source, or whose source fails or answers short, starts from weak entropy, reports secure false, warns, and reseeds from weak entropy.
	runJS(t, vm, `check(random.hostSource({}) === null && random.hostSource(undefined, {}) === null, 'insecure host has a source')
var warned = []
console.warn = function (m) { warned.push(m) }
var weakFill = 0x40, weakAsked = []
function weak(n) { weakAsked.push(n); return new Uint8Array(n).fill(weakFill) }
var weakStarts = []
function weakStart(source) {
  var w = { gen: random.createGenerator(), timers: { queued: null, setTimeout(f) { this.queued = f; return 3 }, clearTimeout() {} }, seeding: null, error: null }
  random.seed(w.gen, source, w.timers, weak).then(function (s) { w.seeding = s }, function (e) { w.error = e })
  weakStarts.push(w)
}
weakStart(null)
weakStart(random.hostSource({ getRandomValues(o) { o.fail({ errMsg: 'getRandomValues:fail denied' }) } }))
weakStart(random.hostSource({ getRandomValues(o) { o.success({ randomValues: new ArrayBuffer(8) }) } }))`)
	runJS(t, vm, `weakStarts.forEach(function (w, i) {
  if (w.error) throw w.error
  check(w.seeding && w.seeding.secure === false && w.gen.seeded() && w.timers.queued, 'weak start ' + i)
})
check(weakAsked.join() === '32,32,32', 'weak entropy asked ' + weakAsked.join())
check(warned.length === 3 && warned.every(function (m) { return /weak entropy/.test(m) }), 'warnings ' + warned.join('|'))`)
	var weak generatorModel
	weak.seed(bytes.Repeat([]byte{0x40}, 32))
	want := hex.EncodeToString(weak.read(16))
	for i := range 3 {
		if got := runJS(t, vm, fmt.Sprintf(`hex(weakStarts[%d].gen.getRandomValues(new Uint8Array(16)))`, i)); got != want {
			t.Errorf("weak start %d read %s, want %s", i, got, want)
		}
	}
	runJS(t, vm, `weakFill = 0x41; var w0 = weakStarts[0], f0 = w0.timers.queued; w0.timers.queued = null; f0()`)
	runJS(t, vm, `check(weakAsked.join() === '32,32,32,32' && weakStarts[0].timers.queued, 'weak reseed ' + weakAsked.join())`)
	weak.seed(bytes.Repeat([]byte{0x41}, 32))
	if got, want := runJS(t, vm, `hex(weakStarts[0].gen.getRandomValues(new Uint8Array(16)))`), hex.EncodeToString(weak.read(16)); got != want {
		t.Errorf("read after weak reseed = %s, want %s", got, want)
	}

	// A failed reseed keeps the key and tries again.
	runJS(t, vm, `var calls = 0, t2 = { queued: null, setTimeout(f) { this.queued = f; return 1 }, clearTimeout() {} }
var g2 = random.createGenerator()
random.seed(g2, function (n) { calls++; return calls === 1 ? Promise.resolve(new Uint8Array(n).fill(1)) : Promise.reject(new Error('offline')) }, t2)`)
	runJS(t, vm, `var before = t2.queued; t2.queued = null; before()`)
	runJS(t, vm, `check(calls === 2 && t2.queued && g2.seeded(), 'failed reseed stopped reseeding'); g2.getRandomValues(new Uint8Array(8))`)
}

// TestMiniProgramRuntimeSeedsBeforeGo starts runtime.js with stand-in hosts: the seed comes from the host's getRandomValues before the module loads, Go's crypto then reads the generator, two starts with different seeds read different streams, and the bridge's secureRandom is true; a host without a secure source starts from weak entropy with secureRandom false.
func TestMiniProgramRuntimeSeedsBeforeGo(t *testing.T) {
	rt, err := miniprogramRuntime.ReadFile("miniprogram/common/nsgo/runtime.js")
	if err != nil {
		t.Fatal(err)
	}
	vm := runRandomModule(t)
	runJS(t, vm, `var exported = { module: { exports: {} } }
function require(name) {
  switch (name) {
    // The weak entropy of a start is the stand-in host's weakFill, logged; random.seed's third argument is the host.
    case './random.js': return Object.assign({}, random, { seed: function (g, source, host) { return random.seed(g, source, host, function (n) { host.log.push('weak:' + n); return new Uint8Array(n).fill(host.weakFill) }) } })
    case './config.js': return { platform: 'wechat', wasm: '/nsgo-app/app.wasm.br', subpackage: 'nsgo-app', env: {} }
    case './tree.js': return { Tree: class { add() {} take() { return {} } typed() {} scrolled() {} } }
    case './speak.js': return { createSpeaker: () => ({ available: false, voices() { return [] }, start() {}, stop() {}, close() {} }) }
    case './updates.js': return { updateManager: () => null }
    case './signin.js': return { available: () => false, signIn() {} }
    case './host.js': return { createHost: () => ({ apis: 0 }) }
    case './pixels.js': return { clear() {} }
    case './canvases.js': return { listen() {}, clear() {}, node() { return null } }
    case './api.js': return { globalOf() {}, apiOf() {} }
    case './atlas.js': return function () {}
    case './wasm_exec.js': return function (g) {
      g.Go = function () { this.importObject = {}; this.run = function () { g.nsgoMP.ready(); lastHost.log.push('run'); lastHost.g = g; return new Promise(function () {}) } }
    }
  }
  throw new Error('require ' + name)
}
var lastHost = null
function standIn(fill) {
  var host = { log: [], api: {}, g: null, app: null, error: null,
    loadSubpackage() { host.log.push('load'); return Promise.resolve() },
    instantiate() { host.log.push('instantiate'); return Promise.resolve({ instance: {} }) },
    device() { return { width: 375, height: 812 } }, measure() { return 0 },
    setTimeout() { return 1 }, clearTimeout() {}, on() {} }
  if (fill != null) host.random = random.hostSource({ getRandomValues(o) { host.log.push('seed:' + o.length); o.success({ randomValues: new Uint8Array(o.length).fill(fill).buffer }) } })
  else host.random = random.hostSource({})
  host.weakFill = 3
  return host
}
function launch(host) {
  lastHost = host
  exported.module.exports.start({ setData() {} }, host).then(function (app) { host.app = app }, function (e) { host.error = e })
}`)
	if _, err := vm.RunString("(function (module) {\n" + string(rt) + "\n})(exported.module)"); err != nil {
		t.Fatal(err)
	}
	runJS(t, vm, `var h1 = standIn(1); launch(h1)`)
	runJS(t, vm, `var h2 = standIn(2); launch(h2)`)
	runJS(t, vm, `var h3 = standIn(null); launch(h3)`)
	runJS(t, vm, `if (h1.error) throw h1.error
check(h1.log.join() === 'seed:32,load,instantiate,run', 'start order ' + h1.log.join())
if (h3.error) throw h3.error
check(h3.log.join() === 'weak:32,load,instantiate,run', 'weak start order ' + h3.log.join())
check(h1.g.nsgoMP.secureRandom === true && h2.g.nsgoMP.secureRandom === true, 'secure start reports weak')
check(h3.g.nsgoMP.secureRandom === false, 'weak start reports secure')`)
	for i, fill := range []byte{1, 2, 3} {
		var m generatorModel
		m.seed(bytes.Repeat([]byte{fill}, 32))
		got := runJS(t, vm, fmt.Sprintf(`hex(h%d.g.crypto.getRandomValues(new Uint8Array(32)))`, i+1))
		if want := hex.EncodeToString(m.read(32)); got != want {
			t.Errorf("start %d: Go's crypto read %s, want %s", i+1, got, want)
		}
	}
	runJS(t, vm, `h1.app.stop(); h3.app.stop()`)
}

// TestMiniProgramRandomWeakEntropy checks the weak entropy a host without a secure source is seeded from: Math.random's bytes with the wall clock, performance.now's microseconds and a call count XORed into the first three 8-byte words, so two calls in the same instant differ.
func TestMiniProgramRandomWeakEntropy(t *testing.T) {
	vm := runRandomModule(t)
	runJS(t, vm, `var draws = 0
Math.random = function () { draws++; return 0 }
var performance = { now: function () { return 2.5 } }
Date.now = function () { return 0x0102030405 }
var a = random.weakEntropy(32), b = random.weakEntropy(32)
check(a.length === 32 && draws === 64, 'draws ' + draws)
check(hex(a.subarray(0, 16)) === '0504030201000000' + 'c409000000000000', 'clock words ' + hex(a))
check(a[16] !== b[16] && hex(a.subarray(0, 16)) === hex(b.subarray(0, 16)), 'call count ' + hex(a) + ' ' + hex(b))
check(hex(a.subarray(24)) === '0000000000000000', 'Math.random bytes ' + hex(a))
Math.random = function () { return 0.5 }
check(random.weakEntropy(32)[31] === 128, 'Math.random not mixed')`)
}
