package shaderir

import (
	"encoding/binary"
	"errors"
	"fmt"
	"go/constant"
	"go/token"
	"math"
)

const (
	irMagic        = "NSIR"
	irVersion      = 2
	maxDecodeDepth = 128
	maxSliceLen    = 1 << 20
)

// ShaderKind identifies how a serialized shader is loaded at run time.
type ShaderKind uint8

const (
	// KindFragmentKage is a Kage fragment shader loaded by core.LoadShaderIR or gpu.LoadShaderIR.
	KindFragmentKage ShaderKind = 1
	// KindFragmentWGSL is a WGSL view/effect fragment shader loaded by core.LoadShaderIR.
	KindFragmentWGSL ShaderKind = 2
	// KindPipeline is a WGSL or Kage GPU render/compute pipeline loaded by gpu.LoadShaderIR.
	KindPipeline ShaderKind = 3
)

// FragmentUniform describes one uniform member of a WGSL view/effect shader.
type FragmentUniform struct {
	Name  string
	Lanes int
	Vec3  bool
}

// PipelineVariant holds the precompiled IR for an alternate entry-point selection
// of a multi-entry GPU shader module.
type PipelineVariant struct {
	Vertex   string
	Fragment string
	Compute  string
	Program  *Program
}

// CompiledShader is the precompiled representation of a Kage fragment shader,
// a WGSL view/effect fragment shader, or a GPU render/compute shader module.
type CompiledShader struct {
	Kind    ShaderKind
	Program *Program

	// WGSL fragment metadata (KindFragmentWGSL).
	Animated bool
	Inputs   uint8
	Uniforms []FragmentUniform

	// GPU pipeline metadata (KindPipeline).
	VertexEntries   []string
	FragmentEntries []string
	ComputeEntries  []string
	Variants        []PipelineVariant
}

// MarshalShader encodes s into NSGo's compact binary shader IR format.
func MarshalShader(s *CompiledShader) ([]byte, error) {
	if s == nil || s.Program == nil {
		return nil, errors.New("shaderir: cannot marshal nil shader program")
	}
	if s.Kind != KindFragmentKage && s.Kind != KindFragmentWGSL && s.Kind != KindPipeline {
		return nil, fmt.Errorf("shaderir: unknown shader kind %d", s.Kind)
	}
	var e irEncoder
	e.buf = append(e.buf, irMagic...)
	e.u8(irVersion)
	e.u8(uint8(s.Kind))
	if err := e.program(s.Program); err != nil {
		return nil, err
	}
	switch s.Kind {
	case KindFragmentWGSL:
		e.bool(s.Animated)
		e.u8(s.Inputs)
		e.uvarint(uint64(len(s.Uniforms)))
		for _, u := range s.Uniforms {
			e.str(u.Name)
			e.uvarint(uint64(u.Lanes))
			e.bool(u.Vec3)
		}
	case KindPipeline:
		e.strings(s.VertexEntries)
		e.strings(s.FragmentEntries)
		e.strings(s.ComputeEntries)
		e.uvarint(uint64(len(s.Variants)))
		for _, v := range s.Variants {
			e.str(v.Vertex)
			e.str(v.Fragment)
			e.str(v.Compute)
			if err := e.program(v.Program); err != nil {
				return nil, err
			}
		}
	}
	return e.buf, nil
}

// UnmarshalShader decodes binary shader IR written by MarshalShader.
func UnmarshalShader(data []byte) (*CompiledShader, error) {
	if len(data) < len(irMagic)+2 {
		return nil, errors.New("shaderir: truncated shader IR header")
	}
	if string(data[:len(irMagic)]) != irMagic {
		return nil, errors.New("shaderir: invalid shader IR magic")
	}
	d := irDecoder{data: data[len(irMagic):]}
	ver, err := d.u8()
	if err != nil {
		return nil, err
	}
	if ver != 1 && ver != irVersion {
		return nil, fmt.Errorf("shaderir: unsupported shader IR version %d", ver)
	}
	d.version = ver
	kindByte, err := d.u8()
	if err != nil {
		return nil, err
	}
	kind := ShaderKind(kindByte)
	if kind != KindFragmentKage && kind != KindFragmentWGSL && kind != KindPipeline {
		return nil, fmt.Errorf("shaderir: unknown shader kind %d", kind)
	}
	prog, err := d.program()
	if err != nil {
		return nil, err
	}
	out := &CompiledShader{Kind: kind, Program: prog}
	switch kind {
	case KindFragmentWGSL:
		out.Animated, err = d.bool()
		if err != nil {
			return nil, err
		}
		out.Inputs, err = d.u8()
		if err != nil {
			return nil, err
		}
		n, err := d.count()
		if err != nil {
			return nil, err
		}
		if n > 0 {
			out.Uniforms = make([]FragmentUniform, n)
			for i := range n {
				name, err := d.str()
				if err != nil {
					return nil, err
				}
				lanes, err := d.uvarintInt()
				if err != nil {
					return nil, err
				}
				vec3, err := d.bool()
				if err != nil {
					return nil, err
				}
				out.Uniforms[i] = FragmentUniform{Name: name, Lanes: lanes, Vec3: vec3}
			}
		}
	case KindPipeline:
		if out.VertexEntries, err = d.strings(); err != nil {
			return nil, err
		}
		if out.FragmentEntries, err = d.strings(); err != nil {
			return nil, err
		}
		if out.ComputeEntries, err = d.strings(); err != nil {
			return nil, err
		}
		n, err := d.count()
		if err != nil {
			return nil, err
		}
		if n > 0 {
			out.Variants = make([]PipelineVariant, n)
			for i := range n {
				v, err := d.str()
				if err != nil {
					return nil, err
				}
				f, err := d.str()
				if err != nil {
					return nil, err
				}
				c, err := d.str()
				if err != nil {
					return nil, err
				}
				vp, err := d.program()
				if err != nil {
					return nil, err
				}
				out.Variants[i] = PipelineVariant{Vertex: v, Fragment: f, Compute: c, Program: vp}
			}
		}
	}
	if len(d.data) != 0 {
		return nil, fmt.Errorf("shaderir: %d trailing bytes in shader IR", len(d.data))
	}
	return out, nil
}

// MarshalProgram encodes a standalone Program into binary IR.
func MarshalProgram(p *Program) ([]byte, error) {
	return MarshalShader(&CompiledShader{Kind: KindFragmentKage, Program: p})
}

// UnmarshalProgram decodes a standalone Program encoded by MarshalProgram.
func UnmarshalProgram(data []byte) (*Program, error) {
	s, err := UnmarshalShader(data)
	if err != nil {
		return nil, err
	}
	return s.Program, nil
}

const (
	constNone uint8 = iota
	constBool
	constInt64
	constUint64
	constBigInt
	constFloat64
)

const (
	stmtHasExprs uint8 = 1 << iota
	stmtHasBlocks
	stmtHasFor
	stmtHasInitIndex
)

const (
	exprHasExprs uint64 = 1 << iota
	exprHasConst
	exprHasBuiltin
	exprHasSwizzle
	exprHasIndex
	exprHasOp
	exprUnsigned
	exprUntyped
	exprHasStructType
)

type irEncoder struct {
	buf []byte
}

func (e *irEncoder) u8(v uint8) { e.buf = append(e.buf, v) }

func (e *irEncoder) bool(v bool) {
	if v {
		e.u8(1)
	} else {
		e.u8(0)
	}
}

func (e *irEncoder) uvarint(v uint64) {
	e.buf = binary.AppendUvarint(e.buf, v)
}

func (e *irEncoder) varint(v int64) {
	e.buf = binary.AppendVarint(e.buf, v)
}

func (e *irEncoder) str(s string) {
	e.uvarint(uint64(len(s)))
	e.buf = append(e.buf, s...)
}

func (e *irEncoder) strings(ss []string) {
	e.uvarint(uint64(len(ss)))
	for _, s := range ss {
		e.str(s)
	}
}

func (e *irEncoder) typ(t Type) {
	e.uvarint(uint64(t.Main))
	e.varint(int64(t.Length))
	e.uvarint(uint64(len(t.Sub)))
	for _, sub := range t.Sub {
		e.typ(sub)
	}
	e.strings(t.FieldNames)
}

func (e *irEncoder) types(ts []Type) {
	e.uvarint(uint64(len(ts)))
	for _, t := range ts {
		e.typ(t)
	}
}

func (e *irEncoder) stageIOs(ios []StageIO) {
	e.uvarint(uint64(len(ios)))
	for _, io := range ios {
		e.str(io.Name)
		e.uvarint(uint64(io.Location))
		e.u8(uint8(io.Builtin))
		e.u8(uint8(io.Interpolation))
	}
}

func (e *irEncoder) bindings(bs []Binding) {
	e.uvarint(uint64(len(bs)))
	for _, b := range bs {
		e.uvarint(uint64(b.Group))
		e.uvarint(uint64(b.Binding))
		e.str(b.Name)
		e.u8(uint8(b.Kind))
		e.typ(b.Type)
		e.u8(uint8(b.StorageFormat))
		e.u8(uint8(b.StorageAccess))
	}
}

func (e *irEncoder) constant(v constant.Value) error {
	if v == nil || v.Kind() == constant.Unknown {
		e.u8(constNone)
		return nil
	}
	switch v.Kind() {
	case constant.Bool:
		e.u8(constBool)
		e.bool(constant.BoolVal(v))
	case constant.Int:
		if x, exact := constant.Int64Val(v); exact {
			e.u8(constInt64)
			e.varint(x)
		} else if u, exact := constant.Uint64Val(v); exact {
			e.u8(constUint64)
			e.uvarint(u)
		} else {
			e.u8(constBigInt)
			e.str(v.ExactString())
		}
	case constant.Float:
		f, _ := constant.Float64Val(v)
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return fmt.Errorf("shaderir: non-finite float constant %v", v)
		}
		e.u8(constFloat64)
		e.buf = binary.LittleEndian.AppendUint64(e.buf, math.Float64bits(f))
	default:
		return fmt.Errorf("shaderir: unsupported constant kind %v", v.Kind())
	}
	return nil
}

func (e *irEncoder) expr(x Expr) error {
	e.u8(uint8(x.Type))
	var flags uint64
	if len(x.Exprs) > 0 {
		flags |= exprHasExprs
	}
	if x.Const != nil && x.Const.Kind() != constant.Unknown {
		flags |= exprHasConst
	}
	if x.BuiltinFunc != "" {
		flags |= exprHasBuiltin
	}
	if x.Swizzling != "" || x.SwizzlingSet != 0 {
		flags |= exprHasSwizzle
	}
	if x.Index != 0 {
		flags |= exprHasIndex
	}
	if x.Op != 0 {
		flags |= exprHasOp
	}
	if x.Unsigned {
		flags |= exprUnsigned
	}
	if x.Untyped {
		flags |= exprUntyped
	}
	if x.StructType != nil {
		flags |= exprHasStructType
	}
	e.uvarint(flags)
	if flags&exprHasExprs != 0 {
		e.uvarint(uint64(len(x.Exprs)))
		for _, sub := range x.Exprs {
			if err := e.expr(sub); err != nil {
				return err
			}
		}
	}
	if flags&exprHasConst != 0 {
		if err := e.constant(x.Const); err != nil {
			return err
		}
	}
	if flags&exprHasBuiltin != 0 {
		e.str(string(x.BuiltinFunc))
	}
	if flags&exprHasSwizzle != 0 {
		e.str(x.Swizzling)
		e.u8(uint8(x.SwizzlingSet))
	}
	if flags&exprHasIndex != 0 {
		e.varint(int64(x.Index))
	}
	if flags&exprHasOp != 0 {
		e.uvarint(uint64(x.Op))
	}
	if flags&exprHasStructType != 0 {
		e.typ(*x.StructType)
	}
	return nil
}

func (e *irEncoder) stmt(s Stmt) error {
	e.u8(uint8(s.Type))
	var flags uint8
	if len(s.Exprs) > 0 {
		flags |= stmtHasExprs
	}
	if len(s.Blocks) > 0 {
		flags |= stmtHasBlocks
	}
	if s.Type == For || s.ForVarType.Main != None || s.ForVarIndex != 0 || s.ForInit != nil || s.ForEnd != nil || s.ForOp != 0 || s.ForDelta != nil {
		flags |= stmtHasFor
	}
	if s.InitIndex != 0 {
		flags |= stmtHasInitIndex
	}
	e.u8(flags)
	if flags&stmtHasExprs != 0 {
		e.uvarint(uint64(len(s.Exprs)))
		for _, x := range s.Exprs {
			if err := e.expr(x); err != nil {
				return err
			}
		}
	}
	if flags&stmtHasBlocks != 0 {
		e.uvarint(uint64(len(s.Blocks)))
		for _, b := range s.Blocks {
			if err := e.block(b); err != nil {
				return err
			}
		}
	}
	if flags&stmtHasFor != 0 {
		e.typ(s.ForVarType)
		e.varint(int64(s.ForVarIndex))
		if err := e.constant(s.ForInit); err != nil {
			return err
		}
		if err := e.constant(s.ForEnd); err != nil {
			return err
		}
		e.uvarint(uint64(s.ForOp))
		if err := e.constant(s.ForDelta); err != nil {
			return err
		}
	}
	if flags&stmtHasInitIndex != 0 {
		e.varint(int64(s.InitIndex))
	}
	return nil
}

func (e *irEncoder) block(b *Block) error {
	if b == nil {
		e.u8(0)
		return nil
	}
	e.u8(1)
	e.types(b.LocalVars)
	e.varint(int64(b.LocalVarIndexOffset))
	e.uvarint(uint64(len(b.Stmts)))
	for _, s := range b.Stmts {
		if err := e.stmt(s); err != nil {
			return err
		}
	}
	return nil
}

func (e *irEncoder) program(p *Program) error {
	if p == nil {
		return errors.New("shaderir: nil program")
	}
	e.buf = append(e.buf, p.SourceID[:]...)
	e.strings(p.UniformNames)
	e.types(p.Uniforms)
	e.types(p.Privates)
	e.types(p.Workgroups)
	e.varint(int64(p.TextureCount))
	e.types(p.Attributes)
	e.types(p.Varyings)

	e.uvarint(uint64(len(p.Funcs)))
	for _, fn := range p.Funcs {
		e.varint(int64(fn.Index))
		e.types(fn.InParams)
		e.types(fn.OutParams)
		e.typ(fn.Return)
		if err := e.block(fn.Block); err != nil {
			return err
		}
	}
	if err := e.block(p.VertexFunc.Block); err != nil {
		return err
	}
	if err := e.block(p.FragmentFunc.Block); err != nil {
		return err
	}
	e.uvarint(uint64(p.ComputeFunc.WorkgroupSize[0]))
	e.uvarint(uint64(p.ComputeFunc.WorkgroupSize[1]))
	e.uvarint(uint64(p.ComputeFunc.WorkgroupSize[2]))
	if err := e.block(p.ComputeFunc.Block); err != nil {
		return err
	}

	e.stageIOs(p.AttributeMeta)
	e.stageIOs(p.VaryingMeta)
	e.types(p.FragmentOutputs)
	e.stageIOs(p.FragmentOutputMeta)
	e.bool(p.FragmentVoid)
	e.bindings(p.Bindings)
	e.str(p.VertexEntry)
	e.str(p.FragmentEntry)
	e.str(p.ComputeEntry)
	return nil
}

type irDecoder struct {
	data    []byte
	depth   int
	version uint8
}

func (d *irDecoder) u8() (uint8, error) {
	if len(d.data) < 1 {
		return 0, errors.New("shaderir: unexpected EOF")
	}
	v := d.data[0]
	d.data = d.data[1:]
	return v, nil
}

func (d *irDecoder) bool() (bool, error) {
	v, err := d.u8()
	if err != nil {
		return false, err
	}
	if v > 1 {
		return false, fmt.Errorf("shaderir: invalid bool byte %d", v)
	}
	return v == 1, nil
}

func (d *irDecoder) uvarint() (uint64, error) {
	v, n := binary.Uvarint(d.data)
	if n <= 0 {
		return 0, errors.New("shaderir: invalid uvarint")
	}
	d.data = d.data[n:]
	return v, nil
}

func (d *irDecoder) varint() (int64, error) {
	v, n := binary.Varint(d.data)
	if n <= 0 {
		return 0, errors.New("shaderir: invalid varint")
	}
	d.data = d.data[n:]
	return v, nil
}

func (d *irDecoder) uvarintInt() (int, error) {
	v, err := d.uvarint()
	if err != nil {
		return 0, err
	}
	if v > math.MaxInt {
		return 0, errors.New("shaderir: integer overflow")
	}
	return int(v), nil
}

func (d *irDecoder) varintInt() (int, error) {
	v, err := d.varint()
	if err != nil {
		return 0, err
	}
	if v < math.MinInt || v > math.MaxInt {
		return 0, errors.New("shaderir: integer overflow")
	}
	return int(v), nil
}

func (d *irDecoder) count() (int, error) {
	v, err := d.uvarint()
	if err != nil {
		return 0, err
	}
	if v > maxSliceLen || v > uint64(len(d.data)) {
		return 0, fmt.Errorf("shaderir: invalid length %d", v)
	}
	return int(v), nil
}

func (d *irDecoder) str() (string, error) {
	n, err := d.count()
	if err != nil {
		return "", err
	}
	if n == 0 {
		return "", nil
	}
	s := string(d.data[:n])
	d.data = d.data[n:]
	return s, nil
}

func (d *irDecoder) strings() ([]string, error) {
	n, err := d.count()
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, nil
	}
	out := make([]string, n)
	for i := range n {
		s, err := d.str()
		if err != nil {
			return nil, err
		}
		out[i] = s
	}
	return out, nil
}

func (d *irDecoder) pushDepth() error {
	d.depth++
	if d.depth > maxDecodeDepth {
		return errors.New("shaderir: maximum nesting depth exceeded")
	}
	return nil
}

func (d *irDecoder) popDepth() { d.depth-- }

func (d *irDecoder) typ() (Type, error) {
	if err := d.pushDepth(); err != nil {
		return Type{}, err
	}
	defer d.popDepth()
	main, err := d.uvarintInt()
	if err != nil {
		return Type{}, err
	}
	length, err := d.varintInt()
	if err != nil {
		return Type{}, err
	}
	sub, err := d.types()
	if err != nil {
		return Type{}, err
	}
	fields, err := d.strings()
	if err != nil {
		return Type{}, err
	}
	if BasicType(main) == Array && (len(sub) != 1 || length < 0) {
		return Type{}, fmt.Errorf("shaderir: invalid array type (sub=%d, length=%d)", len(sub), length)
	}
	return Type{
		Main:       BasicType(main),
		Length:     length,
		Sub:        sub,
		FieldNames: fields,
	}, nil
}

func (d *irDecoder) types() ([]Type, error) {
	n, err := d.count()
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, nil
	}
	out := make([]Type, n)
	for i := range n {
		t, err := d.typ()
		if err != nil {
			return nil, err
		}
		out[i] = t
	}
	return out, nil
}

func (d *irDecoder) stageIOs() ([]StageIO, error) {
	n, err := d.count()
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, nil
	}
	out := make([]StageIO, n)
	for i := range n {
		name, err := d.str()
		if err != nil {
			return nil, err
		}
		loc, err := d.uvarint()
		if err != nil {
			return nil, err
		}
		if loc > math.MaxUint32 {
			return nil, errors.New("shaderir: location overflow")
		}
		builtin, err := d.u8()
		if err != nil {
			return nil, err
		}
		interp, err := d.u8()
		if err != nil {
			return nil, err
		}
		out[i] = StageIO{
			Name:          name,
			Location:      uint32(loc),
			Builtin:       StageBuiltin(builtin),
			Interpolation: Interpolation(interp),
		}
	}
	return out, nil
}

func (d *irDecoder) bindings() ([]Binding, error) {
	n, err := d.count()
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, nil
	}
	out := make([]Binding, n)
	for i := range n {
		grp, err := d.uvarint()
		if err != nil {
			return nil, err
		}
		bnd, err := d.uvarint()
		if err != nil {
			return nil, err
		}
		if grp > math.MaxUint32 || bnd > math.MaxUint32 {
			return nil, errors.New("shaderir: binding index overflow")
		}
		name, err := d.str()
		if err != nil {
			return nil, err
		}
		kind, err := d.u8()
		if err != nil {
			return nil, err
		}
		t, err := d.typ()
		if err != nil {
			return nil, err
		}
		sf, err := d.u8()
		if err != nil {
			return nil, err
		}
		sa, err := d.u8()
		if err != nil {
			return nil, err
		}
		out[i] = Binding{
			Group:         uint32(grp),
			Binding:       uint32(bnd),
			Name:          name,
			Kind:          BindingKind(kind),
			Type:          t,
			StorageFormat: StorageTextureFormat(sf),
			StorageAccess: StorageAccess(sa),
		}
	}
	return out, nil
}

func (d *irDecoder) constant() (constant.Value, error) {
	kind, err := d.u8()
	if err != nil {
		return nil, err
	}
	switch kind {
	case constNone:
		return nil, nil
	case constBool:
		b, err := d.bool()
		if err != nil {
			return nil, err
		}
		return constant.MakeBool(b), nil
	case constInt64:
		v, err := d.varint()
		if err != nil {
			return nil, err
		}
		return constant.MakeInt64(v), nil
	case constUint64:
		v, err := d.uvarint()
		if err != nil {
			return nil, err
		}
		return constant.MakeUint64(v), nil
	case constBigInt:
		s, err := d.str()
		if err != nil {
			return nil, err
		}
		v := constant.MakeFromLiteral(s, token.INT, 0)
		if v.Kind() != constant.Int {
			return nil, fmt.Errorf("shaderir: invalid big int constant %q", s)
		}
		return v, nil
	case constFloat64:
		if len(d.data) < 8 {
			return nil, errors.New("shaderir: truncated float constant")
		}
		bits := binary.LittleEndian.Uint64(d.data[:8])
		d.data = d.data[8:]
		f := math.Float64frombits(bits)
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return nil, errors.New("shaderir: non-finite float constant")
		}
		return constant.MakeFloat64(f), nil
	default:
		return nil, fmt.Errorf("shaderir: unknown constant tag %d", kind)
	}
}

func (d *irDecoder) expr() (Expr, error) {
	if err := d.pushDepth(); err != nil {
		return Expr{}, err
	}
	defer d.popDepth()
	typ, err := d.u8()
	if err != nil {
		return Expr{}, err
	}
	flags, err := d.uvarint()
	if err != nil {
		return Expr{}, err
	}
	out := Expr{
		Type:     ExprType(typ),
		Unsigned: flags&exprUnsigned != 0,
		Untyped:  flags&exprUntyped != 0,
	}
	if flags&exprHasExprs != 0 {
		n, err := d.count()
		if err != nil {
			return Expr{}, err
		}
		out.Exprs = make([]Expr, n)
		for i := range n {
			sub, err := d.expr()
			if err != nil {
				return Expr{}, err
			}
			out.Exprs[i] = sub
		}
	}
	if flags&exprHasConst != 0 {
		c, err := d.constant()
		if err != nil {
			return Expr{}, err
		}
		out.Const = c
	}
	if flags&exprHasBuiltin != 0 {
		s, err := d.str()
		if err != nil {
			return Expr{}, err
		}
		out.BuiltinFunc = BuiltinFunc(s)
	}
	if flags&exprHasSwizzle != 0 {
		s, err := d.str()
		if err != nil {
			return Expr{}, err
		}
		set, err := d.u8()
		if err != nil {
			return Expr{}, err
		}
		out.Swizzling = s
		out.SwizzlingSet = SwizzlingSet(set)
	}
	if flags&exprHasIndex != 0 {
		idx, err := d.varintInt()
		if err != nil {
			return Expr{}, err
		}
		out.Index = idx
	}
	if flags&exprHasOp != 0 {
		op, err := d.uvarintInt()
		if err != nil {
			return Expr{}, err
		}
		out.Op = Op(op)
	}
	if flags&exprHasStructType != 0 {
		st, err := d.typ()
		if err != nil {
			return Expr{}, err
		}
		out.StructType = &st
	}
	return out, nil
}

func (d *irDecoder) stmt() (Stmt, error) {
	if err := d.pushDepth(); err != nil {
		return Stmt{}, err
	}
	defer d.popDepth()
	typ, err := d.u8()
	if err != nil {
		return Stmt{}, err
	}
	flags, err := d.u8()
	if err != nil {
		return Stmt{}, err
	}
	out := Stmt{Type: StmtType(typ)}
	if flags&stmtHasExprs != 0 {
		n, err := d.count()
		if err != nil {
			return Stmt{}, err
		}
		out.Exprs = make([]Expr, n)
		for i := range n {
			x, err := d.expr()
			if err != nil {
				return Stmt{}, err
			}
			out.Exprs[i] = x
		}
	}
	if flags&stmtHasBlocks != 0 {
		n, err := d.count()
		if err != nil {
			return Stmt{}, err
		}
		out.Blocks = make([]*Block, n)
		for i := range n {
			b, err := d.block()
			if err != nil {
				return Stmt{}, err
			}
			out.Blocks[i] = b
		}
	}
	if flags&stmtHasFor != 0 {
		if out.ForVarType, err = d.typ(); err != nil {
			return Stmt{}, err
		}
		if out.ForVarIndex, err = d.varintInt(); err != nil {
			return Stmt{}, err
		}
		if out.ForInit, err = d.constant(); err != nil {
			return Stmt{}, err
		}
		if out.ForEnd, err = d.constant(); err != nil {
			return Stmt{}, err
		}
		op, err := d.uvarintInt()
		if err != nil {
			return Stmt{}, err
		}
		out.ForOp = Op(op)
		if out.ForDelta, err = d.constant(); err != nil {
			return Stmt{}, err
		}
	}
	if flags&stmtHasInitIndex != 0 {
		if out.InitIndex, err = d.varintInt(); err != nil {
			return Stmt{}, err
		}
	}
	return out, nil
}

func (d *irDecoder) block() (*Block, error) {
	if err := d.pushDepth(); err != nil {
		return nil, err
	}
	defer d.popDepth()
	present, err := d.u8()
	if err != nil {
		return nil, err
	}
	if present == 0 {
		return nil, nil
	}
	if present != 1 {
		return nil, fmt.Errorf("shaderir: invalid block marker %d", present)
	}
	localVars, err := d.types()
	if err != nil {
		return nil, err
	}
	offset, err := d.varintInt()
	if err != nil {
		return nil, err
	}
	n, err := d.count()
	if err != nil {
		return nil, err
	}
	var stmts []Stmt
	if n > 0 {
		stmts = make([]Stmt, n)
		for i := range n {
			s, err := d.stmt()
			if err != nil {
				return nil, err
			}
			stmts[i] = s
		}
	}
	return &Block{
		LocalVars:           localVars,
		LocalVarIndexOffset: offset,
		Stmts:               stmts,
	}, nil
}

func (d *irDecoder) program() (*Program, error) {
	if len(d.data) < len(SourceID{}) {
		return nil, errors.New("shaderir: truncated SourceID")
	}
	p := &Program{}
	copy(p.SourceID[:], d.data[:len(p.SourceID)])
	d.data = d.data[len(p.SourceID):]

	var err error
	if p.UniformNames, err = d.strings(); err != nil {
		return nil, err
	}
	if p.Uniforms, err = d.types(); err != nil {
		return nil, err
	}
	if len(p.UniformNames) != len(p.Uniforms) {
		return nil, fmt.Errorf("shaderir: uniform names count %d != uniform types count %d", len(p.UniformNames), len(p.Uniforms))
	}
	if p.Privates, err = d.types(); err != nil {
		return nil, err
	}
	if d.version >= 2 {
		if p.Workgroups, err = d.types(); err != nil {
			return nil, err
		}
	}
	if p.TextureCount, err = d.varintInt(); err != nil {
		return nil, err
	}
	if p.TextureCount < 0 {
		return nil, fmt.Errorf("shaderir: negative texture count %d", p.TextureCount)
	}
	if p.Attributes, err = d.types(); err != nil {
		return nil, err
	}
	if p.Varyings, err = d.types(); err != nil {
		return nil, err
	}

	nFuncs, err := d.count()
	if err != nil {
		return nil, err
	}
	if nFuncs > 0 {
		p.Funcs = make([]Func, nFuncs)
		for i := range nFuncs {
			idx, err := d.varintInt()
			if err != nil {
				return nil, err
			}
			inP, err := d.types()
			if err != nil {
				return nil, err
			}
			outP, err := d.types()
			if err != nil {
				return nil, err
			}
			ret, err := d.typ()
			if err != nil {
				return nil, err
			}
			blk, err := d.block()
			if err != nil {
				return nil, err
			}
			p.Funcs[i] = Func{
				Index:     idx,
				InParams:  inP,
				OutParams: outP,
				Return:    ret,
				Block:     blk,
			}
		}
	}
	if p.VertexFunc.Block, err = d.block(); err != nil {
		return nil, err
	}
	if p.FragmentFunc.Block, err = d.block(); err != nil {
		return nil, err
	}
	for i := range 3 {
		v, err := d.uvarint()
		if err != nil {
			return nil, err
		}
		if v > math.MaxUint32 {
			return nil, errors.New("shaderir: workgroup size overflow")
		}
		p.ComputeFunc.WorkgroupSize[i] = uint32(v)
	}
	if p.ComputeFunc.Block, err = d.block(); err != nil {
		return nil, err
	}

	if p.AttributeMeta, err = d.stageIOs(); err != nil {
		return nil, err
	}
	if p.VaryingMeta, err = d.stageIOs(); err != nil {
		return nil, err
	}
	if p.FragmentOutputs, err = d.types(); err != nil {
		return nil, err
	}
	if p.FragmentOutputMeta, err = d.stageIOs(); err != nil {
		return nil, err
	}
	if p.FragmentVoid, err = d.bool(); err != nil {
		return nil, err
	}
	if p.Bindings, err = d.bindings(); err != nil {
		return nil, err
	}
	if p.VertexEntry, err = d.str(); err != nil {
		return nil, err
	}
	if p.FragmentEntry, err = d.str(); err != nil {
		return nil, err
	}
	if p.ComputeEntry, err = d.str(); err != nil {
		return nil, err
	}
	return p, nil
}
