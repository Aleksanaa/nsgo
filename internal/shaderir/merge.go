package shaderir

import "slices"

// MergeStages combines a vertex program vs and a separate fragment program fs
// into a single Program without discarding fragment bindings, helper functions,
// private globals, legacy uniforms/textures, or varying layouts. All resource,
// helper, private, uniform, texture, and fragment-stage varying/local indices
// referenced by fs are remapped into the merged program's index spaces.
//
// When vs and fs are the same program or either is nil, the non-nil program is
// returned as-is.
func MergeStages(vs, fs *Program) *Program {
	if vs == fs && vs != nil {
		return vs
	}
	if vs == nil {
		return fs
	}
	if fs == nil {
		return vs
	}

	out := *vs

	// 1. Merge @group/@binding resources and build fs binding remap table.
	out.Bindings = slices.Clone(vs.Bindings)
	bindingMap := make([]int, len(fs.Bindings))
	for i, fb := range fs.Bindings {
		mapped := -1
		for j, vb := range out.Bindings {
			if vb.Group == fb.Group && vb.Binding == fb.Binding && vb.Kind == fb.Kind && vb.Type.Equal(&fb.Type) {
				mapped = j
				break
			}
		}
		if mapped < 0 {
			mapped = len(out.Bindings)
			out.Bindings = append(out.Bindings, fb)
		}
		bindingMap[i] = mapped
	}

	// 2. Merge private globals and legacy uniforms/textures.
	privOffset := len(vs.Privates)
	out.Privates = append(slices.Clone(vs.Privates), fs.Privates...)

	uniOffset := len(vs.Uniforms)
	out.Uniforms = append(slices.Clone(vs.Uniforms), fs.Uniforms...)
	out.UniformNames = append(slices.Clone(vs.UniformNames), fs.UniformNames...)

	texOffset := vs.TextureCount
	out.TextureCount = vs.TextureCount + fs.TextureCount

	// 3. Assign non-colliding indices to fs helper functions.
	nextFuncIdx := 0
	for _, f := range vs.Funcs {
		if f.Index >= nextFuncIdx {
			nextFuncIdx = f.Index + 1
		}
	}
	funcMap := make(map[int]int, len(fs.Funcs))
	for _, f := range fs.Funcs {
		funcMap[f.Index] = nextFuncIdx
		nextFuncIdx++
	}

	r := stageRemapper{
		bindingMap: bindingMap,
		funcMap:    funcMap,
		privOffset: privOffset,
		uniOffset:  uniOffset,
		texOffset:  texOffset,
	}

	out.Funcs = slices.Clone(vs.Funcs)
	for _, f := range fs.Funcs {
		nf := f
		nf.Index = funcMap[f.Index]
		nf.InParams = slices.Clone(f.InParams)
		nf.OutParams = slices.Clone(f.OutParams)
		nf.Block = r.cloneBlock(f.Block, nil)
		out.Funcs = append(out.Funcs, nf)
	}

	// 4. Merge varyings by @location(N) and remap fragment-stage local indices.
	out.Varyings = slices.Clone(vs.Varyings)
	out.VaryingMeta = slices.Clone(vs.VaryingMeta)
	for len(out.VaryingMeta) < len(out.Varyings) {
		out.VaryingMeta = append(out.VaryingMeta, StageIO{Location: uint32(len(out.VaryingMeta))})
	}
	oldNV := len(fs.Varyings)
	varyingMap := make([]int, oldNV)
	for i, fv := range fs.Varyings {
		meta := StageIO{Location: uint32(i)}
		if i < len(fs.VaryingMeta) {
			meta = fs.VaryingMeta[i]
		}
		mapped := -1
		for j, vm := range out.VaryingMeta {
			if vm.Location == meta.Location {
				mapped = j
				break
			}
		}
		if mapped < 0 {
			mapped = len(out.Varyings)
			out.Varyings = append(out.Varyings, fv)
			out.VaryingMeta = append(out.VaryingMeta, meta)
		}
		varyingMap[i] = mapped
	}
	newNV := len(out.Varyings)
	deltaNV := newNV - oldNV

	remapFragLocal := func(idx int) int {
		if idx == 0 {
			return 0
		}
		if idx >= 1 && idx <= oldNV {
			return 1 + varyingMap[idx-1]
		}
		if idx > oldNV {
			return idx + deltaNV
		}
		return idx
	}

	out.FragmentFunc = FragmentFunc{
		Block: r.cloneBlock(fs.FragmentFunc.Block, remapFragLocal),
	}
	out.FragmentEntry = fs.FragmentEntry
	out.FragmentOutputs = slices.Clone(fs.FragmentOutputs)
	out.FragmentOutputMeta = slices.Clone(fs.FragmentOutputMeta)
	out.FragmentVoid = fs.FragmentVoid

	return &out
}

type stageRemapper struct {
	bindingMap []int
	funcMap    map[int]int
	privOffset int
	uniOffset  int
	texOffset  int
}

func (r *stageRemapper) cloneBlock(b *Block, remapLocal func(int) int) *Block {
	if b == nil {
		return nil
	}
	nb := &Block{
		LocalVars:           slices.Clone(b.LocalVars),
		LocalVarIndexOffset: b.LocalVarIndexOffset,
		Stmts:               make([]Stmt, len(b.Stmts)),
	}
	if remapLocal != nil && nb.LocalVarIndexOffset > 0 {
		nb.LocalVarIndexOffset = remapLocal(nb.LocalVarIndexOffset)
	}
	for i, s := range b.Stmts {
		nb.Stmts[i] = r.cloneStmt(s, remapLocal)
	}
	return nb
}

func (r *stageRemapper) cloneStmt(s Stmt, remapLocal func(int) int) Stmt {
	ns := s
	if len(s.Exprs) > 0 {
		ns.Exprs = make([]Expr, len(s.Exprs))
		for i, e := range s.Exprs {
			ns.Exprs[i] = r.cloneExpr(e, remapLocal)
		}
	}
	if len(s.Blocks) > 0 {
		ns.Blocks = make([]*Block, len(s.Blocks))
		for i, b := range s.Blocks {
			ns.Blocks[i] = r.cloneBlock(b, remapLocal)
		}
	}
	if remapLocal != nil {
		switch s.Type {
		case Init:
			ns.InitIndex = remapLocal(s.InitIndex)
		case For:
			ns.ForVarIndex = remapLocal(s.ForVarIndex)
		}
	}
	return ns
}

func (r *stageRemapper) cloneExpr(e Expr, remapLocal func(int) int) Expr {
	ne := e
	switch e.Type {
	case BindingVariable:
		if e.Index >= 0 && e.Index < len(r.bindingMap) {
			ne.Index = r.bindingMap[e.Index]
		}
	case FunctionExpr:
		if mapped, ok := r.funcMap[e.Index]; ok {
			ne.Index = mapped
		}
	case PrivateVariable:
		ne.Index = e.Index + r.privOffset
	case UniformVariable:
		ne.Index = e.Index + r.uniOffset
	case TextureVariable:
		ne.Index = e.Index + r.texOffset
	case LocalVariable:
		if remapLocal != nil {
			ne.Index = remapLocal(e.Index)
		}
	}
	if len(e.Exprs) > 0 {
		ne.Exprs = make([]Expr, len(e.Exprs))
		for i, sub := range e.Exprs {
			ne.Exprs[i] = r.cloneExpr(sub, remapLocal)
		}
	}
	return ne
}
