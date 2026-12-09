//go:build darwin

package apple

import (
	"slices"
	"testing"

	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/shaderir"
)

// TestGPUBindGroupsDirtyAndOffsetOnly verifies that bindGroups only binds
// dirty groups, honors shader stage visibility, emits offset-only updates when
// only dynamic offsets change on an already-bound group, skips no-op rebinds,
// and re-binds all groups when switching to a different pipeline.
func TestGPUBindGroupsDirtyAndOffsetOnly(t *testing.T) {
	const (
		bufCamera  driver.GPUID = 1
		bufObject  driver.GPUID = 2
		bufStatic  driver.GPUID = 3
		texAlbedo  driver.GPUID = 4
		sampLinear driver.GPUID = 5

		layoutCamera driver.GPUID = 10
		layoutMat    driver.GPUID = 11
		layoutScene  driver.GPUID = 12

		groupCamera driver.GPUID = 20
		groupMat    driver.GPUID = 21
		groupScene  driver.GPUID = 22
		groupSceneB driver.GPUID = 23
	)

	var ops []gpuBindOp
	r := &gpuRender{
		buffers: map[driver.GPUID]objc.ID{
			bufCamera: 0x101,
			bufObject: 0x102,
			bufStatic: 0x103,
		},
		textures: map[driver.GPUID]*gpuTexture{
			texAlbedo: {object: 0x201},
		},
		samplers: map[driver.GPUID]objc.ID{
			sampLinear: 0x301,
		},
		layouts:      map[driver.GPUID]*gpuBindGroupLayout{},
		groups:       map[driver.GPUID]*gpuBindGroup{},
		bindRecorder: func(op gpuBindOp) { ops = append(ops, op) },
	}

	// Layout 0: vertex-only camera uniform buffer.
	r.layouts[layoutCamera] = newBindGroupLayout(&driver.GPUBindGroupLayoutDesc{
		Entries: []driver.GPUBindGroupLayoutEntry{
			{Binding: 0, Visibility: driver.GPUStageVertex, Type: driver.GPUBindingUniform},
		},
	})
	// Layout 1: fragment-only albedo texture + sampler.
	r.layouts[layoutMat] = newBindGroupLayout(&driver.GPUBindGroupLayoutDesc{
		Entries: []driver.GPUBindGroupLayoutEntry{
			{Binding: 0, Visibility: driver.GPUStageFragment, Type: driver.GPUBindingTexture},
			{Binding: 1, Visibility: driver.GPUStageFragment, Type: driver.GPUBindingSampler},
		},
	})
	// Layout 2: two dynamic buffers listed out of binding order (binding 2 before binding 0)
	// plus a static buffer at binding 1.
	r.layouts[layoutScene] = newBindGroupLayout(&driver.GPUBindGroupLayoutDesc{
		Entries: []driver.GPUBindGroupLayoutEntry{
			{Binding: 2, Visibility: driver.GPUStageFragment, Type: driver.GPUBindingUniform, HasDynamicOffset: true},
			{Binding: 1, Visibility: driver.GPUStageVertex | driver.GPUStageFragment, Type: driver.GPUBindingUniform},
			{Binding: 0, Visibility: driver.GPUStageVertex, Type: driver.GPUBindingUniform, HasDynamicOffset: true},
		},
	})

	r.groups[groupCamera] = r.newBindGroup(&driver.GPUBindGroupDesc{
		Layout:  layoutCamera,
		Entries: []driver.GPUBindGroupEntry{{Binding: 0, Buffer: bufCamera, Offset: 16}},
	})
	r.groups[groupMat] = r.newBindGroup(&driver.GPUBindGroupDesc{
		Layout: layoutMat,
		Entries: []driver.GPUBindGroupEntry{
			{Binding: 0, Texture: texAlbedo},
			{Binding: 1, Sampler: sampLinear},
		},
	})
	r.groups[groupScene] = r.newBindGroup(&driver.GPUBindGroupDesc{
		Layout: layoutScene,
		Entries: []driver.GPUBindGroupEntry{
			{Binding: 0, Buffer: bufObject, Offset: 64},
			{Binding: 1, Buffer: bufStatic, Offset: 0},
			{Binding: 2, Buffer: bufObject, Offset: 128},
		},
	})
	r.groups[groupSceneB] = r.newBindGroup(&driver.GPUBindGroupDesc{
		Layout: layoutScene,
		Entries: []driver.GPUBindGroupEntry{
			{Binding: 0, Buffer: bufObject, Offset: 0},
			{Binding: 1, Buffer: bufStatic, Offset: 32},
			{Binding: 2, Buffer: bufObject, Offset: 0},
		},
	})

	p1 := &gpuPipeline{
		fragment: 0x999,
		slots: []gpuBindingSlot{
			{Group: 0, Binding: 0, Kind: shaderir.BindingUniformBuffer, Slot: 8},
			{Group: 1, Binding: 0, Kind: shaderir.BindingTexture, Slot: 0},
			{Group: 1, Binding: 1, Kind: shaderir.BindingSampler, Slot: 0},
			{Group: 2, Binding: 0, Kind: shaderir.BindingUniformBuffer, Slot: 9},
			{Group: 2, Binding: 1, Kind: shaderir.BindingUniformBuffer, Slot: 10},
			{Group: 2, Binding: 2, Kind: shaderir.BindingUniformBuffer, Slot: 11},
		},
	}
	p1.indexSlots()

	p2 := &gpuPipeline{
		fragment: 0, // depth-only pipeline with no fragment stage
		slots: []gpuBindingSlot{
			{Group: 0, Binding: 0, Kind: shaderir.BindingUniformBuffer, Slot: 12},
			{Group: 2, Binding: 0, Kind: shaderir.BindingUniformBuffer, Slot: 13},
		},
	}
	p2.indexSlots()

	var ps passState
	ps.pipeline = p1
	for _, cmd := range []driver.GPUCommand{
		{Kind: driver.GPUCmdSetBindGroup, Slot: 0, ID: groupCamera},
		{Kind: driver.GPUCmdSetBindGroup, Slot: 1, ID: groupMat},
		{Kind: driver.GPUCmdSetBindGroup, Slot: 2, ID: groupScene, DynamicOffsets: []uint32{256, 512}},
	} {
		if err := r.command(&ps, cmd); err != nil {
			t.Fatal(err)
		}
	}

	// First draw: full bind of groups 0, 1, 2 respecting stage visibility and sorted dynamic bindings.
	r.bindGroups(&ps)
	wantInitial := []gpuBindOp{
		{kind: gpuBindVertexBuffer, obj: 0x101, offset: 16, slot: 8},
		{kind: gpuBindFragmentTexture, obj: 0x201, slot: 0},
		{kind: gpuBindFragmentSampler, obj: 0x301, slot: 0},
		{kind: gpuBindVertexBuffer, obj: 0x102, offset: 64 + 256, slot: 9},
		{kind: gpuBindVertexBuffer, obj: 0x103, offset: 0, slot: 10},
		{kind: gpuBindFragmentBuffer, obj: 0x103, offset: 0, slot: 10},
		{kind: gpuBindFragmentBuffer, obj: 0x102, offset: 128 + 512, slot: 11},
	}
	if !slices.Equal(ops, wantInitial) {
		t.Fatalf("initial bind ops:\n got  %+v\n want %+v", ops, wantInitial)
	}

	// Dynamic offset update on group 2: only offset-only updates for group 2's dynamic buffers;
	// unchanged groups 0 and 1 and group 2's static buffer (slot 10) must not be touched.
	ops = ops[:0]
	if err := r.command(&ps, driver.GPUCommand{Kind: driver.GPUCmdSetBindGroup, Slot: 2, ID: groupScene, DynamicOffsets: []uint32{768, 1024}}); err != nil {
		t.Fatal(err)
	}
	r.bindGroups(&ps)
	wantDyn := []gpuBindOp{
		{kind: gpuBindVertexBufferOffset, offset: 64 + 768, slot: 9},
		{kind: gpuBindFragmentBufferOffset, offset: 128 + 1024, slot: 11},
	}
	if !slices.Equal(ops, wantDyn) {
		t.Fatalf("dynamic offset update ops:\n got  %+v\n want %+v", ops, wantDyn)
	}

	// Identical SetBindGroup is a no-op.
	ops = ops[:0]
	if err := r.command(&ps, driver.GPUCommand{Kind: driver.GPUCmdSetBindGroup, Slot: 2, ID: groupScene, DynamicOffsets: []uint32{768, 1024}}); err != nil {
		t.Fatal(err)
	}
	if ps.dirtyGroups != 0 {
		t.Fatalf("identical SetBindGroup marked dirtyGroups = %#x, want 0", ps.dirtyGroups)
	}

	// Switching group 2 to a different group ID full-binds only group 2 (groups 0 and 1 stay untouched).
	ops = ops[:0]
	if err := r.command(&ps, driver.GPUCommand{Kind: driver.GPUCmdSetBindGroup, Slot: 2, ID: groupSceneB, DynamicOffsets: []uint32{256, 512}}); err != nil {
		t.Fatal(err)
	}
	r.bindGroups(&ps)
	wantGroupB := []gpuBindOp{
		{kind: gpuBindVertexBuffer, obj: 0x102, offset: 256, slot: 9},
		{kind: gpuBindVertexBuffer, obj: 0x103, offset: 32, slot: 10},
		{kind: gpuBindFragmentBuffer, obj: 0x103, offset: 32, slot: 10},
		{kind: gpuBindFragmentBuffer, obj: 0x102, offset: 512, slot: 11},
	}
	if !slices.Equal(ops, wantGroupB) {
		t.Fatalf("group replacement ops:\n got  %+v\n want %+v", ops, wantGroupB)
	}

	// Switching pipeline invalidates boundIDs and re-binds all set groups for the new pipeline;
	// depth-only p2 has no fragment stage, so only vertex slots bind.
	ops = ops[:0]
	ps.pipeline = p2
	ps.boundIDs = [maxFastBindGroups]driver.GPUID{}
	ps.dirtyGroups = ps.setGroups
	r.bindGroups(&ps)
	wantP2 := []gpuBindOp{
		{kind: gpuBindVertexBuffer, obj: 0x101, offset: 16, slot: 12},
		{kind: gpuBindVertexBuffer, obj: 0x102, offset: 256, slot: 13},
	}
	if !slices.Equal(ops, wantP2) {
		t.Fatalf("pipeline switch ops:\n got  %+v\n want %+v", ops, wantP2)
	}
}

// TestGPUBindGroupsZeroAllocs verifies that updating dynamic offsets and
// binding dirty groups performs zero heap allocations in steady state.
func TestGPUBindGroupsZeroAllocs(t *testing.T) {
	const (
		bufID    driver.GPUID = 1
		layoutID driver.GPUID = 2
		groupID  driver.GPUID = 3
	)
	var calls int
	r := &gpuRender{
		buffers:      map[driver.GPUID]objc.ID{bufID: 0x101},
		layouts:      map[driver.GPUID]*gpuBindGroupLayout{},
		groups:       map[driver.GPUID]*gpuBindGroup{},
		bindRecorder: func(gpuBindOp) { calls++ },
	}
	r.layouts[layoutID] = newBindGroupLayout(&driver.GPUBindGroupLayoutDesc{
		Entries: []driver.GPUBindGroupLayoutEntry{
			{Binding: 0, Visibility: driver.GPUStageVertex, Type: driver.GPUBindingUniform, HasDynamicOffset: true},
		},
	})
	r.groups[groupID] = r.newBindGroup(&driver.GPUBindGroupDesc{
		Layout:  layoutID,
		Entries: []driver.GPUBindGroupEntry{{Binding: 0, Buffer: bufID}},
	})
	p := &gpuPipeline{
		fragment: 0x999,
		slots:    []gpuBindingSlot{{Group: 2, Binding: 0, Kind: shaderir.BindingUniformBuffer, Slot: 8}},
	}
	p.indexSlots()

	var ps passState
	ps.pipeline = p
	cmdA := driver.GPUCommand{Kind: driver.GPUCmdSetBindGroup, Slot: 2, ID: groupID, DynamicOffsets: []uint32{0}}
	cmdB := driver.GPUCommand{Kind: driver.GPUCmdSetBindGroup, Slot: 2, ID: groupID, DynamicOffsets: []uint32{256}}
	if err := r.command(&ps, cmdA); err != nil {
		t.Fatal(err)
	}
	r.bindGroups(&ps)

	toggle := false
	allocs := testing.AllocsPerRun(200, func() {
		toggle = !toggle
		if toggle {
			_ = r.command(&ps, cmdB)
		} else {
			_ = r.command(&ps, cmdA)
		}
		r.bindGroups(&ps)
	})
	if allocs != 0 {
		t.Fatalf("dynamic-offset bindGroups allocated %v times per draw, want 0", allocs)
	}
	if calls == 0 {
		t.Fatal("expected recorded Metal bind calls")
	}
}
