package wasmsplit

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestDataBlobRoundTrip(t *testing.T) {
	in := []DataSegment{
		{Offset: 12288, Data: []byte("hello")},
		{Offset: 20480, Data: []byte{0, 1, 2, 3, 255}},
	}
	blob := EncodeDataBlob(in)
	got, err := DecodeDataBlob(blob)
	if err != nil {
		t.Fatalf("DecodeDataBlob: %v", err)
	}
	if len(got) != len(in) {
		t.Fatalf("len = %d, want %d", len(got), len(in))
	}
	for i := range in {
		if got[i].Offset != in[i].Offset || !bytes.Equal(got[i].Data, in[i].Data) {
			t.Fatalf("seg %d = %+v, want %+v", i, got[i], in[i])
		}
	}
}

func TestPackageOfWasmName(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"fmt.Println", "fmt"},
		{"encoding_json.Marshal", "encoding_json"},
		{"internal_abi.__Type_.Size", "internal_abi"},
		{"github.com_nsgo_dev_nsgo_ui_editor.__Editor_.Render", "github.com_nsgo_dev_nsgo_ui_editor"},
		{"go.yaml.in_yaml_v3.Unmarshal", "go.yaml.in_yaml_v3"},
		{"main.my_helper.func1", "main"},
		{"runtime.gcWriteBarrier", "runtime"},
	}
	for _, tc := range cases {
		if got := packageOfWasmName(tc.in); got != tc.want {
			t.Errorf("packageOfWasmName(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestIsMethodWasmName(t *testing.T) {
	cases := []struct {
		name string
		want bool
	}{
		{"fmt.Println", false},
		{"example.com_app_helper.Compute", false},
		{"example.com_app_helper.Compute.func1", false},
		{"example.com_app_helper.Compute.func1.1", false},
		{"example.com_app_helper.Compute.deferwrap1", false},
		{"example.com_app_helper.Compute.gowrap1", false},
		{"example.com_app_helper.init.0", false},
		{"example.com_app_helper.Map_go.shape.int_", false},
		{"example.com_app_helper.Map_go.shape.int_.func1", false},
		{"example.com_app_helper.Fancy.Format", true},
		{"example.com_app_helper.__Fancy_.Format", true},
		{"example.com_app_helper.Fancy.Format_fm", true},
		{"example.com_app_helper.Box_go.shape.int_.Get", true},
		{"example.com_app_helper.__Box_go.shape.int__.Get", true},
	}
	for _, tc := range cases {
		pkg := packageOfWasmName(tc.name)
		if got := isMethodWasmName(pkg, tc.name); got != tc.want {
			t.Errorf("isMethodWasmName(%q, %q) = %v, want %v", pkg, tc.name, got, tc.want)
		}
	}
}

func TestScanDataFuncRefs(t *testing.T) {
	// Encode three function PCs:
	// - defIdx 5 at aligned offset 0x2000 (full 8 bytes)
	// - defIdx 12 at aligned offset 0x2010 with leading 2 zero bytes and trailing
	//   4 zero bytes stripped (mirrors Go's writeDataSec zero-omission)
	// - defIdx 19 split across two segments within the same 8-byte word at 0x2020
	// Plus a non-entry PC (PC_B != 0) at 0x2030 and an out-of-range PC at 0x2040.
	fullWord := func(pcF uint64, pcB uint64) []byte {
		var buf [8]byte
		binary.LittleEndian.PutUint64(buf[:], (pcF<<16)|pcB)
		return buf[:]
	}
	w12 := fullWord(funcValueOffset+12, 0)
	w19 := fullWord(funcValueOffset+19, 0)

	segs := []DataSegment{
		{Offset: 0x2000, Data: fullWord(funcValueOffset+5, 0)},
		{Offset: 0x2012, Data: w12[2:4]}, // stripped leading 00 00 and trailing 00 00 00 00
		{Offset: 0x2022, Data: w19[2:3]},
		{Offset: 0x2023, Data: w19[3:4]},
		{Offset: 0x2030, Data: fullWord(funcValueOffset+7, 1)},    // PC_B=1 -> ignore
		{Offset: 0x2040, Data: fullWord(funcValueOffset+9999, 0)}, // out of range -> ignore
	}

	refs, addrToFunc := scanDataFuncRefs(segs, 32)
	for _, want := range []struct {
		defIdx uint32
		addr   int64
	}{
		{5, 0x2000},
		{12, 0x2010},
		{19, 0x2020},
	} {
		if !refs[want.defIdx] {
			t.Errorf("defIdx %d not marked referenced", want.defIdx)
		}
		if got, ok := addrToFunc[want.addr]; !ok || got != want.defIdx {
			t.Errorf("addrToFunc[0x%x] = (%d, %v), want (%d, true)", want.addr, got, ok, want.defIdx)
		}
	}
	if refs[7] {
		t.Errorf("non-entry PC (PC_B=1) defIdx 7 should not be marked referenced")
	}
}

func TestAssignLazyChunksSoundness(t *testing.T) {
	// Helper to encode a minimal Wasm function body with ordered calls and i64.consts.
	encodeBody := func(ops ...func(b *bytes.Buffer)) []byte {
		var b bytes.Buffer
		b.WriteByte(0x00) // 0 locals
		for _, fn := range ops {
			fn(&b)
		}
		b.WriteByte(0x41) // i32.const 0
		b.WriteByte(0x00)
		b.WriteByte(0x0b) // end
		return b.Bytes()
	}
	emitCall := func(funcIdx uint32) func(*bytes.Buffer) {
		return func(b *bytes.Buffer) {
			b.WriteByte(0x10)
			writeUleb(b, uint64(funcIdx))
			b.WriteByte(0x1a) // drop
		}
	}
	emitI64 := func(v int64) func(*bytes.Buffer) {
		return func(b *bytes.Buffer) {
			b.WriteByte(0x42)
			writeSleb(b, v)
			b.WriteByte(0x1a) // drop
		}
	}

	// Synthetic module (0 host imports):
	//  0: main.main            -> calls lazy.EarlyHelper (3), core.LoadChunk (1), lazy.Run (4); refs main.Root (2) via funcval
	//  1: github.com_nsgo_dev_nsgo_core.LoadChunk
	//  2: main.Root            -> calls lazy.RootEarly (5); refs lazy.Page (6) via funcval (simulating core.Deferred.Content)
	//  3: example.com_app_lazy.EarlyHelper
	//  4: example.com_app_lazy.Run         -> calls pure.Calc (7), shared.Direct (8)
	//  5: example.com_app_lazy.RootEarly
	//  6: example.com_app_lazy.Page
	//  7: example.com_app_pure.Calc        (pure helper pkg, no methods, not address-taken)
	//  8: example.com_app_shared.Direct    (shared pkg with itab method 9)
	//  9: example.com_app_shared.Badge.String (referenced in linear-memory data itab)
	const (
		fMain = iota
		fLoadChunk
		fRoot
		fEarlyHelper
		fLazyRun
		fRootEarly
		fLazyPage
		fPureCalc
		fSharedDirect
		fSharedString
		numFuncs
	)

	const (
		addrRootFuncVal = 0x2000
		addrPageFuncVal = 0x2008
		addrSharedItab  = 0x2020
	)
	pcBytes := func(defIdx uint32) []byte {
		var buf [8]byte
		binary.LittleEndian.PutUint64(buf[:], uint64(funcValueOffset+defIdx)<<16)
		return buf[:]
	}

	m := &Module{
		Types:     []FuncType{{Params: []byte{valI32}, Results: []byte{valI32}}},
		FuncTypes: make([]uint32, numFuncs),
		Tables:    []Table{{ElemType: valFunc, Limits: Limits{Min: funcValueOffset + numFuncs}}},
		Memories:  []Limits{{Min: 1}},
		FuncNames: map[uint32]string{
			fMain:         "main.main",
			fLoadChunk:    "github.com_nsgo_dev_nsgo_core.LoadChunk",
			fRoot:         "main.Root",
			fEarlyHelper:  "example.com_app_lazy.EarlyHelper",
			fLazyRun:      "example.com_app_lazy.Run",
			fRootEarly:    "example.com_app_lazy.RootEarly",
			fLazyPage:     "example.com_app_lazy.Page",
			fPureCalc:     "example.com_app_pure.Calc",
			fSharedDirect: "example.com_app_shared.Direct",
			fSharedString: "example.com_app_shared.Badge.String",
		},
		Bodies: [][]byte{
			fMain:         encodeBody(emitI64(addrRootFuncVal), emitCall(fEarlyHelper), emitCall(fLoadChunk), emitCall(fLazyRun)),
			fLoadChunk:    encodeBody(),
			fRoot:         encodeBody(emitCall(fRootEarly), emitI64(addrPageFuncVal)),
			fEarlyHelper:  encodeBody(),
			fLazyRun:      encodeBody(emitCall(fPureCalc), emitCall(fSharedDirect)),
			fRootEarly:    encodeBody(),
			fLazyPage:     encodeBody(),
			fPureCalc:     encodeBody(),
			fSharedDirect: encodeBody(),
			fSharedString: encodeBody(),
		},
		Data: []DataSegment{
			{Offset: addrRootFuncVal, Data: pcBytes(fRoot)},
			{Offset: addrPageFuncVal, Data: pcBytes(fLazyPage)},
			{Offset: addrSharedItab, Data: pcBytes(fSharedString)},
		},
	}

	dataRefs, addrToFunc := scanDataFuncRefs(m.Data, numFuncs)
	callGraph := make([][]uint32, numFuncs)
	bodyEvents := make([][]bodyEvent, numFuncs)
	codeAddrTaken := make([]bool, numFuncs)
	usesDeferred := make([]bool, numFuncs)
	for i, body := range m.Bodies {
		scan, err := scanBody(body, uint32(i), numFuncs, addrToFunc, nil)
		if err != nil {
			t.Fatalf("scanBody(%d): %v", i, err)
		}
		callGraph[i] = scan.calls
		bodyEvents[i] = scan.events
		usesDeferred[i] = scan.usesDeferred
		for _, r := range scan.codeAddrTaken {
			codeAddrTaken[r] = true
		}
	}

	owner := assignLazyChunks(
		m,
		0,
		callGraph,
		bodyEvents,
		dataRefs,
		codeAddrTaken,
		usesDeferred,
		make([]bool, numFuncs),
		[]LazyChunkSpec{{
			Name:     "feat",
			Packages: []string{"example.com/app/lazy"},
		}},
		nil,
	)

	want := map[uint32]string{
		fMain:         "",
		fLoadChunk:    "",
		fRoot:         "",
		fEarlyHelper:  "",     // direct call from main before core.LoadChunk -> pinned!
		fRootEarly:    "",     // direct call from main.Root (reached via funcval) -> pinned!
		fLazyRun:      "feat", // called only after core.LoadChunk -> lazy!
		fLazyPage:     "feat", // referenced only as funcval (core.Deferred.Content) -> lazy!
		fPureCalc:     "feat", // pure helper pkg called only by feat -> absorbed!
		fSharedDirect: "",     // shared pkg has itab/method -> must stay in primary!
		fSharedString: "",     // shared pkg method -> must stay in primary!
	}
	for idx, wantOwner := range want {
		if owner[idx] != wantOwner {
			t.Errorf("owner[%d (%s)] = %q, want %q", idx, m.FuncNames[idx], owner[idx], wantOwner)
		}
	}
}

func runSplitInBun(t *testing.T, bunPath, wasmExecPath string, res *Result, extraEnv map[string]string) (string, error) {
	t.Helper()
	runDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(runDir, "primary.wasm"), res.Primary, 0o644); err != nil {
		t.Fatal(err)
	}
	type manifestChunk struct {
		Name string `json:"name"`
		File string `json:"file"`
	}
	var manifest struct {
		Boot  []manifestChunk   `json:"boot"`
		Lazy  []manifestChunk   `json:"lazy"`
		Data  []manifestChunk   `json:"data"`
		Traps map[string]string `json:"traps,omitempty"`
	}
	for _, bc := range res.BootChunks {
		f := bc.Name + ".wasm"
		if err := os.WriteFile(filepath.Join(runDir, f), bc.Bytes, 0o644); err != nil {
			t.Fatal(err)
		}
		manifest.Boot = append(manifest.Boot, manifestChunk{Name: bc.Name, File: f})
	}
	for _, lc := range res.LazyChunks {
		f := "lazy-" + lc.Name + ".wasm"
		if err := os.WriteFile(filepath.Join(runDir, f), lc.Bytes, 0o644); err != nil {
			t.Fatal(err)
		}
		manifest.Lazy = append(manifest.Lazy, manifestChunk{Name: lc.Name, File: f})
	}
	for _, dc := range res.DataChunks {
		f := dc.Name + ".nsgd"
		if err := os.WriteFile(filepath.Join(runDir, f), dc.Bytes, 0o644); err != nil {
			t.Fatal(err)
		}
		manifest.Data = append(manifest.Data, manifestChunk{Name: dc.Name, File: f})
	}
	if len(res.UnloadedTraps) > 0 {
		manifest.Traps = make(map[string]string, len(res.UnloadedTraps))
		for _, tr := range res.UnloadedTraps {
			manifest.Traps[strconv.Itoa(int(tr.Slot))] = tr.Chunk + ":" + tr.Symbol
		}
	}
	mBytes, _ := json.Marshal(manifest)
	if err := os.WriteFile(filepath.Join(runDir, "manifest.json"), mBytes, 0o644); err != nil {
		t.Fatal(err)
	}

	runnerJS := `
import fs from "node:fs";
import path from "node:path";

const runDir = process.argv[2];
const wasmExec = process.argv[3];
await import(wasmExec);

const manifest = JSON.parse(fs.readFileSync(path.join(runDir, "manifest.json"), "utf8"));
const go = new globalThis.Go();
if (process.env.TEST_SKIP_LOAD === "1") {
  globalThis.__testSkipLoad = true;
}

function primarySplitImports(baseImports, traps) {
  return Object.assign({}, baseImports, {
    __nsgo: {
      unloadedTrap(slot) {
        const entry = traps && traps[slot];
        const sep = typeof entry === "string" ? entry.indexOf(":") : -1;
        const msg =
          sep > 0
            ? ` + "`nsgo: called unloaded lazy function ${entry.slice(sep + 1)} from chunk \"${entry.slice(0, sep)}\" (table slot ${slot})`" + `
            : entry
              ? ` + "`nsgo: called unloaded lazy function ${entry} (table slot ${slot})`" + `
              : ` + "`nsgo: called unloaded split function (table slot ${slot})`" + `;
        console.error(msg);
        throw new Error(msg);
      },
    },
  });
}

function splitImports(baseImports, primary) {
  const nsgo = { mem: primary.exports.mem, tbl: primary.exports.__nsgo_tbl };
  for (const [k, v] of Object.entries(primary.exports)) {
    if (k.startsWith("__nsgo_")) nsgo[k.slice(7)] = v;
  }
  return Object.assign({}, baseImports, { __nsgo: nsgo });
}

function applyDataBlob(memory, buf) {
  const view = new DataView(buf.buffer, buf.byteOffset, buf.byteLength);
  if (view.getUint32(0, true) !== 0x4447534e) throw new Error("invalid NSGD magic");
  const count = view.getUint32(4, true);
  const dst = new Uint8Array(memory.buffer);
  let pos = 8;
  for (let i = 0; i < count; i++) {
    const off = view.getUint32(pos, true);
    const len = view.getUint32(pos + 4, true);
    pos += 8;
    dst.set(buf.subarray(pos, pos + len), off);
    pos += len;
  }
}

const hasSecondary = Boolean(manifest.boot?.length || manifest.lazy?.length);
const primaryImports = hasSecondary
  ? primarySplitImports(go.importObject, manifest.traps)
  : go.importObject;
const primaryBytes = fs.readFileSync(path.join(runDir, "primary.wasm"));
const primary = (await WebAssembly.instantiate(primaryBytes, primaryImports)).instance;

for (const d of manifest.data || []) {
  applyDataBlob(primary.exports.mem, fs.readFileSync(path.join(runDir, d.file)));
}

const secImports = hasSecondary ? splitImports(go.importObject, primary) : null;

for (const b of manifest.boot || []) {
  const bytes = fs.readFileSync(path.join(runDir, b.file));
  await WebAssembly.instantiate(bytes, secImports);
}

const lazyMap = new Map((manifest.lazy || []).map((c) => [c.name, c.file]));
const loadedLazy = new Set();
globalThis.__testLoadChunk = (name, done) => {
  if (loadedLazy.has(name) || !lazyMap.has(name)) {
    done();
    return;
  }
  const bytes = fs.readFileSync(path.join(runDir, lazyMap.get(name)));
  WebAssembly.instantiate(bytes, secImports).then(() => {
    loadedLazy.add(name);
    done();
  }, (err) => {
    console.error("LAZY_ERR:", err);
    process.exit(1);
  });
};

await go.run(primary);
`
	runnerPath := filepath.Join(runDir, "run.mjs")
	if err := os.WriteFile(runnerPath, []byte(runnerJS), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(bunPath, "run", runnerPath, runDir, wasmExecPath)
	cmd.Env = os.Environ()
	for k, v := range extraEnv {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// TestSplitRealGoWasm compiles a real Go js/wasm program containing goroutines,
// channels, closures, interfaces, reflection, panic/recover, and a lazy
// package, splits it in all three modes (Level 3 shared, Level 2 memregs,
// Level 1 data-only), and executes every split output end-to-end in Bun (JSC)
// with Go's real wasm_exec.js.
func TestSplitRealGoWasm(t *testing.T) {
	bunPath, err := exec.LookPath("bun")
	if err != nil {
		t.Skip("bun not installed; skipping real WebAssembly execution test")
	}

	tmp := t.TempDir()
	modDir := filepath.Join(tmp, "app")
	lazyDir := filepath.Join(modDir, "lazyfeat")
	subDir := filepath.Join(modDir, "lazyhelper")
	for _, d := range []string{modDir, lazyDir, subDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}

	if err := os.WriteFile(filepath.Join(modDir, "go.mod"), []byte("module example.com/splittest\n\ngo 1.24\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// lazyhelper is a pure (non-address-taken, non-method) transitive dependency
	// called ONLY by lazyfeat; it is NOT listed in LazyChunkSpec.Packages,
	// verifying sound transitive package ownership.
	if err := os.WriteFile(filepath.Join(subDir, "helper.go"), []byte(`package lazyhelper

import "fmt"

//go:noinline
func Compute(n int) string {
	return fmt.Sprintf("sq:%d", n*n)
}
`), 0o644); err != nil {
		t.Fatal(err)
	}

	// lazyfeat exercises goroutines, channels, closures, interfaces, and
	// panic/recover inside a dynamically loaded lazy chunk.
	if err := os.WriteFile(filepath.Join(lazyDir, "feat.go"), []byte(`package lazyfeat

import (
	"fmt"
	"example.com/splittest/lazyhelper"
)

func Run(n int) (out string) {
	ch := make(chan string, 1)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				ch <- fmt.Sprintf("recovered(%v):%s", r, lazyhelper.Compute(n))
			}
		}()
		panic("boom")
	}()
	return <-ch
}
`), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(modDir, "main.go"), []byte(`package main

import (
	"fmt"
	"reflect"
	"syscall/js"
	"time"

	"example.com/splittest/lazyfeat"
)

type sample struct {
	A int
	B string
}

//go:noinline
func loadChunk(name string) {
	loader := js.Global().Get("__testLoadChunk")
	if loader.IsUndefined() {
		return
	}
	done := make(chan struct{})
	cb := js.FuncOf(func(this js.Value, args []js.Value) any {
		close(done)
		return nil
	})
	defer cb.Release()
	loader.Invoke(name, cb)
	<-done
}

func main() {
	// Exercise goroutines, timers, reflection, closures in boot chunks.
	ch := make(chan string, 1)
	go func() {
		time.Sleep(5 * time.Millisecond)
		v := reflect.ValueOf(sample{A: 7, B: "boot"})
		ch <- fmt.Sprintf("%s-%d", v.FieldByName("B").String(), v.FieldByName("A").Int())
	}()
	fmt.Println("BOOT:" + <-ch)

	// Load the lazy chunk on demand, then call into it.
	loadChunk("feat")
	fmt.Println("LAZY:" + lazyfeat.Run(9))
}
`), 0o644); err != nil {
		t.Fatal(err)
	}

	wasmPath := filepath.Join(tmp, "app.wasm")
	build := exec.Command("go", "build", "-o", wasmPath, ".")
	build.Dir = modDir
	build.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build js/wasm failed: %v\n%s", err, out)
	}
	rawWasm, err := os.ReadFile(wasmPath)
	if err != nil {
		t.Fatal(err)
	}

	gorootOut, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		t.Fatal(err)
	}
	wasmExecPath := filepath.Join(strings.TrimSpace(string(gorootOut)), "lib", "wasm", "wasm_exec.js")

	stats, err := Inspect(rawWasm)
	if err != nil {
		t.Fatalf("Inspect: %v", err)
	}
	t.Logf("raw Go wasm: total=%d code=%d data=%d funcs=%d", stats.InputBytes, stats.InputCodeBytes, stats.InputDataBytes, stats.TotalFuncs)

	runHarness := func(t *testing.T, res *Result) string {
		t.Helper()
		out, err := runSplitInBun(t, bunPath, wasmExecPath, res, nil)
		if err != nil {
			t.Fatalf("bun execution failed: %v\n%s", err, out)
		}
		return out
	}

	wantBoot := "BOOT:boot-7"
	wantLazy := "LAZY:recovered(boom):sq:81"

	t.Run("Level3_Shared_BootAndLazyAndData", func(t *testing.T) {
		res, err := Split(rawWasm, Options{
			Mode:            ModeShared,
			MaxWasmBytes:    len(rawWasm) / 3,
			MaxDataBytes:    256 << 10,
			ExternalizeData: true,
			LoadChunkFuncs:  []string{"main.loadChunk"},
			LazyChunks: []LazyChunkSpec{{
				Name:     "feat",
				Packages: []string{"example.com/splittest/lazyfeat"},
			}},
		})
		if err != nil {
			t.Fatalf("Split(ModeShared): %v", err)
		}
		if len(res.BootChunks) == 0 {
			t.Fatalf("expected boot chunks, got 0 (stats=%+v)", res.Stats)
		}
		if len(res.LazyChunks) != 1 || res.LazyChunks[0].Name != "feat" {
			t.Fatalf("expected lazy chunk feat, got %d chunks", len(res.LazyChunks))
		}
		// Both lazyfeat and its pure transitive-only dependency lazyhelper should be in the lazy chunk.
		hasHelper := slices.ContainsFunc(res.UnloadedTraps, func(tr UnloadedTrap) bool {
			return tr.Chunk == "feat" && strings.Contains(tr.Symbol, "lazyhelper.Compute")
		})
		if !hasHelper {
			t.Fatalf("expected pure transitive dependency lazyhelper.Compute in lazy chunk, traps=%+v", res.UnloadedTraps)
		}
		if len(res.DataChunks) == 0 {
			t.Fatalf("expected externalized data chunks")
		}
		t.Logf("Level3: primary=%dB boot=%d chunks (%d funcs) lazy=%d funcs data=%d chunks crossCalls=%d helpers=%d",
			len(res.Primary), len(res.BootChunks), res.Stats.BootChunkFuncs, res.Stats.LazyChunkFuncs,
			len(res.DataChunks), res.Stats.CrossChunkCalls, res.Stats.HelperImports)

		out := runHarness(t, res)
		if !strings.Contains(out, wantBoot) || !strings.Contains(out, wantLazy) {
			t.Fatalf("unexpected output:\n%s\nwant %q and %q", out, wantBoot, wantLazy)
		}
	})

	t.Run("Level2_MemRegs_NoGlobals", func(t *testing.T) {
		res, err := Split(rawWasm, Options{
			Mode:           ModeMemRegs,
			MaxWasmBytes:   len(rawWasm) / 3,
			LoadChunkFuncs: []string{"main.loadChunk"},
			LazyChunks: []LazyChunkSpec{{
				Name:     "feat",
				Packages: []string{"example.com/splittest/lazyfeat"},
			}},
		})
		if err != nil {
			t.Fatalf("Split(ModeMemRegs): %v", err)
		}
		// Verify primary and secondary declare/import ZERO globals.
		pm, err := Parse(res.Primary)
		if err != nil {
			t.Fatal(err)
		}
		if len(pm.Globals) != 0 {
			t.Fatalf("Level2 primary still has %d globals", len(pm.Globals))
		}
		for _, exp := range pm.Exports {
			if exp.Kind == kindGlobal {
				t.Fatalf("Level2 primary exports global %q", exp.Name)
			}
		}
		for _, bc := range res.BootChunks {
			sm, err := Parse(bc.Bytes)
			if err != nil {
				t.Fatal(err)
			}
			for _, imp := range sm.Imports {
				if imp.Kind == kindGlobal {
					t.Fatalf("Level2 chunk %q imports global %q", bc.Name, imp.Name)
				}
			}
		}
		out := runHarness(t, res)
		if !strings.Contains(out, wantBoot) || !strings.Contains(out, wantLazy) {
			t.Fatalf("unexpected output:\n%s\nwant %q and %q", out, wantBoot, wantLazy)
		}
	})

	t.Run("Level1_DataOnly", func(t *testing.T) {
		res, err := Split(rawWasm, Options{
			Mode:         ModeDataOnly,
			MaxDataBytes: 256 << 10,
		})
		if err != nil {
			t.Fatalf("Split(ModeDataOnly): %v", err)
		}
		if len(res.BootChunks) != 0 || len(res.LazyChunks) != 0 {
			t.Fatalf("Level1 must not emit secondary wasm chunks")
		}
		if len(res.DataChunks) < 2 {
			t.Fatalf("expected >= 2 data chunks, got %d", len(res.DataChunks))
		}
		pm, err := Parse(res.Primary)
		if err != nil {
			t.Fatal(err)
		}
		if len(pm.Data) != 0 {
			t.Fatalf("Level1 primary still has %d inline data segments", len(pm.Data))
		}
		out := runHarness(t, res)
		if !strings.Contains(out, wantBoot) || !strings.Contains(out, wantLazy) {
			t.Fatalf("unexpected output:\n%s\nwant %q and %q", out, wantBoot, wantLazy)
		}
	})
}

// TestSplitSoundnessRealGoWasm verifies the soundness invariants for #3831 in a
// real Go js/wasm binary executed end-to-end in Bun:
//  1. A shared package implementing an interface called indirectly from primary
//     and directly from a lazy chunk stays in primary and runs before loadChunk.
//  2. Primary directly calling a helper in a lazy-matched package before
//     loadChunk pins that helper in primary and does not trap before loadChunk.
//  3. Invoking a genuinely unloaded lazy function reports the missing symbol
//     and chunk name through __nsgo.unloadedTrap instead of opaque unreachable.
func TestSplitSoundnessRealGoWasm(t *testing.T) {
	bunPath, err := exec.LookPath("bun")
	if err != nil {
		t.Skip("bun not installed; skipping real WebAssembly execution test")
	}

	tmp := t.TempDir()
	modDir := filepath.Join(tmp, "app")
	sharedDir := filepath.Join(modDir, "sharedpkg")
	lazyDir := filepath.Join(modDir, "lazyfeat")
	for _, d := range []string{modDir, sharedDir, lazyDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}

	if err := os.WriteFile(filepath.Join(modDir, "go.mod"), []byte("module example.com/soundtest\n\ngo 1.24\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// sharedpkg implements fmt.Stringer (called ONLY indirectly from primary
	// via interface dispatch) AND has DirectTag (called directly ONLY by lazyfeat).
	if err := os.WriteFile(filepath.Join(sharedDir, "shared.go"), []byte(`package sharedpkg

import "fmt"

type Badge struct {
	Label string
}

//go:noinline
func (b Badge) String() string {
	return "badge(" + b.Label + ")"
}

//go:noinline
func DirectTag(s string) string {
	return fmt.Sprintf("tag[%s]", s)
}
`), 0o644); err != nil {
		t.Fatal(err)
	}

	// lazyfeat is declared lazy, but EarlyHelper (with its own closure) is
	// directly called by primary before loadChunk, while Run is only called
	// after loadChunk (or via lazyEntry when testing the diagnostic trap).
	if err := os.WriteFile(filepath.Join(lazyDir, "feat.go"), []byte(`package lazyfeat

import (
	"fmt"
	"example.com/soundtest/sharedpkg"
)

//go:noinline
func earlyInternal(s string) string {
	ch := make(chan string, 1)
	go func() { ch <- "early:" + s }()
	return <-ch
}

//go:noinline
func EarlyHelper() string {
	return earlyInternal("ok")
}

//go:noinline
func Run(n int) string {
	return fmt.Sprintf("%s:%d", sharedpkg.DirectTag("lazy"), n*2)
}
`), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(modDir, "main.go"), []byte(`package main

import (
	"fmt"
	"syscall/js"

	"example.com/soundtest/lazyfeat"
	"example.com/soundtest/sharedpkg"
)

//go:noinline
func loadChunk(name string) {
	loader := js.Global().Get("__testLoadChunk")
	if loader.IsUndefined() {
		return
	}
	done := make(chan struct{})
	cb := js.FuncOf(func(this js.Value, args []js.Value) any {
		close(done)
		return nil
	})
	defer cb.Release()
	loader.Invoke(name, cb)
	<-done
}

//go:noinline
func formatStringer(s fmt.Stringer) string {
	return s.String()
}

var deferredRun = lazyfeat.Run

func main() {
	// (a) Indirect interface call into sharedpkg BEFORE loadChunk (no direct
	// call from primary into sharedpkg).
	fmt.Println("SHARED_IFACE:" + formatStringer(sharedpkg.Badge{Label: "primary"}))

	// (b) Direct call into lazy-matched package BEFORE loadChunk.
	fmt.Println("EARLY_HELPER:" + lazyfeat.EarlyHelper())

	// (c) When TEST_SKIP_LOAD=1, deliberately call the unloaded lazy function
	// pointer before loadChunk to verify the diagnostic trap message.
	if js.Global().Get("__testSkipLoad").Truthy() {
		fmt.Println("UNLOADED:" + deferredRun(21))
		return
	}

	loadChunk("feat")
	fmt.Println("LAZY:" + lazyfeat.Run(21))
}
`), 0o644); err != nil {
		t.Fatal(err)
	}

	wasmPath := filepath.Join(tmp, "app.wasm")
	build := exec.Command("go", "build", "-o", wasmPath, ".")
	build.Dir = modDir
	build.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build js/wasm failed: %v\n%s", err, out)
	}
	rawWasm, err := os.ReadFile(wasmPath)
	if err != nil {
		t.Fatal(err)
	}

	gorootOut, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		t.Fatal(err)
	}
	wasmExecPath := filepath.Join(strings.TrimSpace(string(gorootOut)), "lib", "wasm", "wasm_exec.js")

	res, err := Split(rawWasm, Options{
		Mode:           ModeShared,
		MaxWasmBytes:   len(rawWasm) / 3,
		LoadChunkFuncs: []string{"main.loadChunk"},
		LazyChunks: []LazyChunkSpec{{
			Name:     "feat",
			Packages: []string{"example.com/soundtest/lazyfeat"},
		}},
	})
	if err != nil {
		t.Fatalf("Split: %v", err)
	}
	if len(res.LazyChunks) != 1 || res.LazyChunks[0].Name != "feat" {
		t.Fatalf("expected 1 lazy chunk feat, got %d", len(res.LazyChunks))
	}

	// Verify (a) sharedpkg stayed out of lazy chunk, (b) EarlyHelper stayed out
	// of lazy chunk, and (c) lazyfeat.Run IS in the lazy chunk and UnloadedTraps.
	var hasLazyRun bool
	for _, tr := range res.UnloadedTraps {
		if strings.Contains(tr.Symbol, "sharedpkg.") {
			t.Errorf("sharedpkg symbol %q was moved into lazy chunk %q; must stay in primary", tr.Symbol, tr.Chunk)
		}
		if strings.Contains(tr.Symbol, "lazyfeat.EarlyHelper") || strings.Contains(tr.Symbol, "lazyfeat.earlyInternal") {
			t.Errorf("primary-called lazyfeat helper %q was moved into lazy chunk %q; must stay in primary", tr.Symbol, tr.Chunk)
		}
		if tr.Chunk == "feat" && tr.Symbol == "example.com_soundtest_lazyfeat.Run" {
			hasLazyRun = true
		}
	}
	if !hasLazyRun {
		t.Fatalf("expected example.com_soundtest_lazyfeat.Run in UnloadedTraps, got %+v", res.UnloadedTraps)
	}

	// Normal execution: (a) and (b) succeed before loadChunk, then lazy chunk runs.
	out, err := runSplitInBun(t, bunPath, wasmExecPath, res, nil)
	if err != nil {
		t.Fatalf("bun execution failed: %v\n%s", err, out)
	}
	for _, want := range []string{
		"SHARED_IFACE:badge(primary)",
		"EARLY_HELPER:early:ok",
		"LAZY:tag[lazy]:42",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q:\n%s", want, out)
		}
	}

	// Deliberately calling the unloaded lazy function must fail with a diagnostic
	// naming the missing symbol and chunk instead of opaque RuntimeError: unreachable.
	trapOut, trapErr := runSplitInBun(t, bunPath, wasmExecPath, res, map[string]string{
		"TEST_SKIP_LOAD": "1",
	})
	if trapErr == nil {
		t.Fatalf("expected calling unloaded lazy function to trap, succeeded with:\n%s", trapOut)
	}
	if !strings.Contains(trapOut, "example.com_soundtest_lazyfeat.Run") || !strings.Contains(trapOut, `chunk "feat"`) {
		t.Fatalf("unloaded trap output missing symbol/chunk diagnostics:\n%s", trapOut)
	}
}
