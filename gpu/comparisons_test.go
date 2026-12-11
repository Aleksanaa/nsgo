package gpu_test

import (
	"encoding/binary"
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo/gpu"
)

const comparisonWGSL = `
@group(0) @binding(0) var<storage, read> input: array<f32>;
@group(0) @binding(1) var<storage, read_write> out: array<u32>;

@compute @workgroup_size(1)
fn compare() {
  let n = input[0];
  var bits: u32 = 0u;
  if (n == n) { bits = bits | 1u; }
  if (n < 1.0) { bits = bits | 2u; }
  if (n <= 1.0) { bits = bits | 4u; }
  if (n > 1.0) { bits = bits | 8u; }
  if (n >= 1.0) { bits = bits | 16u; }
  if (n != n) { bits = bits | 32u; }
  let a = 1.0 < 2.0;
  let b = 2.0 < 1.0;
  if (a == b) { bits = bits | 64u; }
  if (a != b) { bits = bits | 128u; }
  if (a == a) { bits = bits | 256u; }
  out[0] = bits;
}
`

// The software device compares as IEEE 754 and WGSL do: with a NaN no ordered comparison holds and != does, and a bool compares its value (#2335).
func TestSoftwareDeviceComparesNaNAndBools(t *testing.T) {
	sr := gpu.NewSoftwareRenderer(4, 4, gpu.FormatUndefined)
	dev := sr.Device()
	mod := gpu.MustCompileWGSL(comparisonWGSL)

	in, err := dev.CreateBuffer(nil, gpu.BufferDesc{Label: "in", Usage: gpu.BufferUsageStorage, Data: packFloat32s(float32(math.NaN()))})
	if err != nil {
		t.Fatalf("CreateBuffer in: %v", err)
	}
	out, err := dev.CreateBuffer(nil, gpu.BufferDesc{Label: "out", Usage: gpu.BufferUsageStorage | gpu.UsageCopySrc, Data: packUint32s(0)})
	if err != nil {
		t.Fatalf("CreateBuffer out: %v", err)
	}
	bgl, err := dev.CreateBindGroupLayout(nil, []gpu.BindGroupLayoutEntry{
		{Binding: 0, Visibility: gpu.StageCompute, Type: gpu.BindingTypeReadOnlyStorageBuffer},
		{Binding: 1, Visibility: gpu.StageCompute, Type: gpu.BindingTypeStorageBuffer},
	})
	if err != nil {
		t.Fatalf("CreateBindGroupLayout: %v", err)
	}
	bg, err := dev.CreateBindGroup(nil, bgl, []gpu.BindGroupEntry{
		{Binding: 0, Buffer: in},
		{Binding: 1, Buffer: out},
	})
	if err != nil {
		t.Fatalf("CreateBindGroup: %v", err)
	}
	pipe, err := dev.CreateComputePipeline(nil, gpu.ComputePipelineDesc{
		Label:   "compare",
		Compute: gpu.ShaderStage{Module: mod, EntryPoint: "compare"},
		Layouts: []*gpu.BindGroupLayout{bgl},
	})
	if err != nil {
		t.Fatalf("CreateComputePipeline: %v", err)
	}
	enc := dev.BeginEncoder()
	cp := enc.BeginComputePass()
	cp.SetPipeline(pipe)
	cp.SetBindGroup(0, bg)
	if err := cp.Dispatch(1, 1, 1); err != nil {
		t.Fatalf("Dispatch: %v", err)
	}
	cp.End()
	dev.Submit(enc.Finish())
	if err := sr.LastError(); err != nil {
		t.Fatalf("SoftwareRenderer error: %v", err)
	}

	var got []byte
	dev.ReadBuffer(out, 0, 4, func(data []byte, err error) {
		if err != nil {
			t.Fatalf("ReadBuffer: %v", err)
		}
		got = data
	})
	if len(got) < 4 {
		t.Fatalf("read %d bytes, want 4", len(got))
	}
	if bits := binary.LittleEndian.Uint32(got); bits != 416 {
		t.Errorf("comparison bits = %d, want 416 (NaN is ordered by nothing and unequal to itself, a != b, a == a)", bits)
	}
}

const divZeroAndSlabWGSL = `
struct Params {
	fzero: f32,
	izero: i32,
	uzero: u32,
	neg_one: i32,
	min_i32: i32,
	_pad0: u32,
	_pad1: u32,
	_pad2: u32,
};

@group(0) @binding(0) var<uniform> p: Params;
@group(0) @binding(1) var<storage, read_write> outF: array<f32>;
@group(0) @binding(2) var<storage, read_write> outI: array<i32>;
@group(0) @binding(3) var<storage, read_write> outU: array<u32>;

fn slab_hit(orig: vec3<f32>, dir: vec3<f32>, bmin: vec3<f32>, bmax: vec3<f32>) -> vec3<f32> {
	let inv = vec3<f32>(1.0, 1.0, 1.0) / dir;
	let t0 = (bmin - orig) * inv;
	let t1 = (bmax - orig) * inv;
	let tmin = min(t0, t1);
	let tmax = max(t0, t1);
	let t_enter = max(max(tmin.x, tmin.y), tmin.z);
	let t_exit = min(min(tmax.x, tmax.y), tmax.z);
	var hit: f32 = 0.0;
	if (t_exit >= max(t_enter, 0.0)) {
		hit = 1.0;
	}
	return vec3<f32>(hit, t_enter, t_exit);
}

@compute @workgroup_size(1)
fn main() {
	// Float division and remainder by zero (IEEE 754 ±Inf / NaN).
	outF[0] = 1.0 / p.fzero;
	outF[1] = -1.0 / p.fzero;
	outF[2] = 0.0 / p.fzero;
	outF[3] = 5.0 % p.fzero;
	outF[4] = -5.0 % p.fzero;
	outF[5] = 0.0 % p.fzero;

	// Ray/AABB slab test with axis-aligned rays (dir has zero components).
	let bmin = vec3<f32>(2.0, 0.0, 0.0);
	let bmax = vec3<f32>(4.0, 1.0, 1.0);
	let hit1 = slab_hit(vec3<f32>(0.0, 0.5, 0.5), vec3<f32>(1.0, p.fzero, p.fzero), bmin, bmax);
	outF[6] = hit1.x;
	outF[7] = hit1.y;
	outF[8] = hit1.z;
	let miss1 = slab_hit(vec3<f32>(0.0, 2.0, 0.5), vec3<f32>(1.0, p.fzero, p.fzero), bmin, bmax);
	outF[9] = miss1.x;
	let hit2 = slab_hit(vec3<f32>(3.0, -1.0, 0.5), vec3<f32>(p.fzero, 1.0, p.fzero), bmin, bmax);
	outF[10] = hit2.x;
	outF[11] = hit2.y;

	// Signed i32 division and remainder by zero and MinInt32 / -1 (WGSL spec).
	outI[0] = 7 / p.izero;
	outI[1] = -7 / p.izero;
	outI[2] = 0 / p.izero;
	outI[3] = 7 % p.izero;
	outI[4] = -7 % p.izero;
	outI[5] = p.min_i32 / p.neg_one;
	outI[6] = p.min_i32 % p.neg_one;

	// Unsigned u32 division and remainder by zero (WGSL spec).
	outU[0] = 9u / p.uzero;
	outU[1] = 0u / p.uzero;
	outU[2] = 9u % p.uzero;
}
`

// The software device evaluates float x/0 as IEEE ±Inf/NaN (making float x%0 NaN and
// axis-aligned ray/AABB slab tests match hardware), integer e1/0 as e1, MinInt32/-1 as
// MinInt32, and integer e1%0 as 0 per WGSL (#3963).
func TestSoftwareDeviceDivisionByZeroAndSlabTest(t *testing.T) {
	sr := gpu.NewSoftwareRenderer(4, 4, gpu.FormatUndefined)
	dev := sr.Device()
	mod := gpu.MustCompileWGSL(divZeroAndSlabWGSL)

	var params [32]byte
	binary.LittleEndian.PutUint32(params[0:4], math.Float32bits(0))
	binary.LittleEndian.PutUint32(params[4:8], 0)
	binary.LittleEndian.PutUint32(params[8:12], 0)
	negOne := int32(-1)
	minI32 := int32(math.MinInt32)
	binary.LittleEndian.PutUint32(params[12:16], uint32(negOne))
	binary.LittleEndian.PutUint32(params[16:20], uint32(minI32))

	uBuf, err := dev.CreateBuffer(nil, gpu.BufferDesc{Label: "params", Usage: gpu.UsageUniform, Data: params[:]})
	if err != nil {
		t.Fatalf("CreateBuffer params: %v", err)
	}
	outF, err := dev.CreateBuffer(nil, gpu.BufferDesc{Label: "outF", Usage: gpu.UsageStorage | gpu.UsageCopySrc, Size: 12 * 4})
	if err != nil {
		t.Fatalf("CreateBuffer outF: %v", err)
	}
	outI, err := dev.CreateBuffer(nil, gpu.BufferDesc{Label: "outI", Usage: gpu.UsageStorage | gpu.UsageCopySrc, Size: 7 * 4})
	if err != nil {
		t.Fatalf("CreateBuffer outI: %v", err)
	}
	outU, err := dev.CreateBuffer(nil, gpu.BufferDesc{Label: "outU", Usage: gpu.UsageStorage | gpu.UsageCopySrc, Size: 3 * 4})
	if err != nil {
		t.Fatalf("CreateBuffer outU: %v", err)
	}
	bgl, err := dev.CreateBindGroupLayout(nil, []gpu.BindGroupLayoutEntry{
		{Binding: 0, Visibility: gpu.StageCompute, Type: gpu.BindingUniform},
		{Binding: 1, Visibility: gpu.StageCompute, Type: gpu.BindingStorage},
		{Binding: 2, Visibility: gpu.StageCompute, Type: gpu.BindingStorage},
		{Binding: 3, Visibility: gpu.StageCompute, Type: gpu.BindingStorage},
	})
	if err != nil {
		t.Fatalf("CreateBindGroupLayout: %v", err)
	}
	bg, err := dev.CreateBindGroup(nil, bgl, []gpu.BindGroupEntry{
		{Binding: 0, Buffer: uBuf},
		{Binding: 1, Buffer: outF},
		{Binding: 2, Buffer: outI},
		{Binding: 3, Buffer: outU},
	})
	if err != nil {
		t.Fatalf("CreateBindGroup: %v", err)
	}
	pipe, err := dev.CreateComputePipeline(nil, gpu.ComputePipelineDesc{
		Label:   "divzero",
		Compute: gpu.ShaderStage{Module: mod, EntryPoint: "main"},
		Layouts: []*gpu.BindGroupLayout{bgl},
	})
	if err != nil {
		t.Fatalf("CreateComputePipeline: %v", err)
	}

	enc := dev.BeginEncoder()
	cp := enc.BeginComputePass()
	cp.SetPipeline(pipe)
	cp.SetBindGroup(0, bg)
	if err := cp.Dispatch(1, 1, 1); err != nil {
		t.Fatalf("Dispatch: %v", err)
	}
	cp.End()
	dev.Submit(enc.Finish())
	if err := sr.LastError(); err != nil {
		t.Fatalf("SoftwareRenderer error: %v", err)
	}

	readWords := func(buf *gpu.Buffer, count int) []uint32 {
		t.Helper()
		var raw []byte
		dev.ReadBuffer(buf, 0, uint64(count*4), func(data []byte, err error) {
			if err != nil {
				t.Fatalf("ReadBuffer: %v", err)
			}
			raw = data
		})
		if len(raw) < count*4 {
			t.Fatalf("ReadBuffer len = %d, want %d", len(raw), count*4)
		}
		words := make([]uint32, count)
		for i := range count {
			words[i] = binary.LittleEndian.Uint32(raw[i*4 : (i+1)*4])
		}
		return words
	}

	fw := readWords(outF, 12)
	fvals := make([]float32, len(fw))
	for i, w := range fw {
		fvals[i] = math.Float32frombits(w)
	}
	if !math.IsInf(float64(fvals[0]), +1) {
		t.Errorf("1.0 / 0.0 = %v, want +Inf", fvals[0])
	}
	if !math.IsInf(float64(fvals[1]), -1) {
		t.Errorf("-1.0 / 0.0 = %v, want -Inf", fvals[1])
	}
	if !math.IsNaN(float64(fvals[2])) {
		t.Errorf("0.0 / 0.0 = %v, want NaN", fvals[2])
	}
	if !math.IsNaN(float64(fvals[3])) {
		t.Errorf("5.0 %% 0.0 = %v, want NaN", fvals[3])
	}
	if !math.IsNaN(float64(fvals[4])) {
		t.Errorf("-5.0 %% 0.0 = %v, want NaN", fvals[4])
	}
	if !math.IsNaN(float64(fvals[5])) {
		t.Errorf("0.0 %% 0.0 = %v, want NaN", fvals[5])
	}
	if fvals[6] != 1.0 || fvals[7] != 2.0 || fvals[8] != 4.0 {
		t.Errorf("axis-aligned +X slab hit = (hit=%v, tEnter=%v, tExit=%v), want (1, 2, 4)", fvals[6], fvals[7], fvals[8])
	}
	if fvals[9] != 0.0 {
		t.Errorf("axis-aligned +X slab miss = %v, want 0", fvals[9])
	}
	if fvals[10] != 1.0 || fvals[11] != 1.0 {
		t.Errorf("axis-aligned +Y slab hit = (hit=%v, tEnter=%v), want (1, 1)", fvals[10], fvals[11])
	}

	iw := readWords(outI, 7)
	wantI := []int32{7, -7, 0, 0, 0, math.MinInt32, 0}
	for i, want := range wantI {
		if got := int32(iw[i]); got != want {
			t.Errorf("outI[%d] = %d, want %d", i, got, want)
		}
	}

	uw := readWords(outU, 3)
	wantU := []uint32{9, 0, 0}
	for i, want := range wantU {
		if uw[i] != want {
			t.Errorf("outU[%d] = %d, want %d", i, uw[i], want)
		}
	}
}
