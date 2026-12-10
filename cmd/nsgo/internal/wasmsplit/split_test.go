package wasmsplit

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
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

	// lazyhelper is a transitive dependency called ONLY by lazyfeat; it is NOT
	// listed in LazyChunkSpec.Packages, verifying transitive package ownership.
	if err := os.WriteFile(filepath.Join(subDir, "helper.go"), []byte(`package lazyhelper

import "fmt"

type Formatter interface {
	Format(n int) string
}

type Fancy struct{ Prefix string }

func (f Fancy) Format(n int) string {
	return fmt.Sprintf("%s:%d", f.Prefix, n*n)
}

func Compute(n int) string {
	var f Formatter = Fancy{Prefix: "sq"}
	return f.Format(n)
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
		runDir := t.TempDir()
		if err := os.WriteFile(filepath.Join(runDir, "primary.wasm"), res.Primary, 0o644); err != nil {
			t.Fatal(err)
		}
		type manifestChunk struct {
			Name string `json:"name"`
			File string `json:"file"`
		}
		var manifest struct {
			Boot []manifestChunk `json:"boot"`
			Lazy []manifestChunk `json:"lazy"`
			Data []manifestChunk `json:"data"`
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

const primaryBytes = fs.readFileSync(path.join(runDir, "primary.wasm"));
const primary = (await WebAssembly.instantiate(primaryBytes, go.importObject)).instance;

for (const d of manifest.data || []) {
  applyDataBlob(primary.exports.mem, fs.readFileSync(path.join(runDir, d.file)));
}

const secImports = (manifest.boot?.length || manifest.lazy?.length)
  ? splitImports(go.importObject, primary)
  : null;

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
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("bun execution failed: %v\n%s", err, out)
		}
		return string(out)
	}

	wantBoot := "BOOT:boot-7"
	wantLazy := "LAZY:recovered(boom):sq:81"

	t.Run("Level3_Shared_BootAndLazyAndData", func(t *testing.T) {
		res, err := Split(rawWasm, Options{
			Mode:            ModeShared,
			MaxWasmBytes:    len(rawWasm) / 3,
			MaxDataBytes:    256 << 10,
			ExternalizeData: true,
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
		// Both lazyfeat and its transitive-only dependency lazyhelper should have been pulled into lazy chunk!
		if res.LazyChunks[0].FuncCount < 2 {
			t.Fatalf("expected >= 2 funcs in lazy chunk (lazyfeat + lazyhelper), got %d", res.LazyChunks[0].FuncCount)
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
			Mode:         ModeMemRegs,
			MaxWasmBytes: len(rawWasm) / 3,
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
