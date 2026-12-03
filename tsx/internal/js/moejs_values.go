//go:build !js

package js

import (
	"math"
	"reflect"
	goruntime "runtime"
	"time"
	"weak"

	"github.com/MoeForge/moejs/engine"
)

// primitive is a JS primitive other than a symbol: undefined, null, a
// boolean, a number, a string or a bigint.
type primitive struct{ v engine.Value }

// Symbol is a JavaScript symbol, which any realm may use.
type Symbol struct{ s *engine.Symbol }

// Object is a JS object or function of a realm.
type Object struct {
	r *Runtime
	o *engine.Object
}

// Promise is a JS promise.
type Promise struct {
	r *Runtime
	o *engine.Object
}

func (p *Promise) State() PromiseState {
	s, _, _ := p.o.PromiseResult()
	switch s {
	case engine.PromiseFulfilled:
		return PromiseStateFulfilled
	case engine.PromiseRejected:
		return PromiseStateRejected
	}
	return PromiseStatePending
}

func (p *Promise) Result() Value {
	_, v, _ := p.o.PromiseResult()
	return p.r.wrap(v)
}

// ArrayBuffer is a JS ArrayBuffer, or the bytes Go gives one.
type ArrayBuffer struct {
	o    *engine.Object
	data []byte
}

// Bytes are the buffer's bytes, not a copy.
func (a ArrayBuffer) Bytes() []byte {
	if a.o == nil {
		return a.data
	}
	b, _ := a.o.BufferData()
	return b
}

func Undefined() Value           { return primitive{engine.Undefined()} }
func Null() Value                { return primitive{engine.Null()} }
func IsUndefined(v Value) bool   { p, ok := v.(primitive); return ok && p.v.IsUndefined() }
func IsNull(v Value) bool        { p, ok := v.(primitive); return ok && p.v.IsNull() }
func NewSymbol(s string) *Symbol { return &Symbol{engine.NewSymbol(engine.FromGoString(s))} }

// wrap makes a Value of an engine value.
func (r *Runtime) wrap(v engine.Value) Value {
	switch v.Type() {
	case engine.TypeObject:
		return r.object(v.AsObject())
	case engine.TypeSymbol:
		return &Symbol{v.AsSymbol()}
	case engine.TypeHole:
		return Undefined()
	}
	return primitive{v}
}

func (r *Runtime) wrapAll(vs []engine.Value) []Value {
	out := make([]Value, len(vs))
	for i, v := range vs {
		out[i] = r.wrap(v)
	}
	return out
}

func (r *Runtime) object(o *engine.Object) *Object {
	if o == nil {
		return nil
	}
	w := &Object{r: r, o: o}
	r.hold(w)
	return w
}

// raw is the engine value of v, undefined for nil.
func raw(v Value) engine.Value {
	switch v := v.(type) {
	case primitive:
		return v.v
	case *Object:
		if v == nil {
			return engine.Undefined()
		}
		return engine.ObjectValue(v.o)
	case *Symbol:
		return engine.SymbolValue(v.s)
	}
	return engine.Undefined()
}

func raws(vs []Value) []engine.Value {
	out := make([]engine.Value, len(vs))
	for i, v := range vs {
		out[i] = raw(v)
	}
	return out
}

// Export gives an integer as int64, else float64.
func (p primitive) Export() any {
	switch p.v.Type() {
	case engine.TypeBoolean:
		return p.v.AsBool()
	case engine.TypeNumber:
		f := p.v.AsNumber()
		if f == math.Trunc(f) && math.Abs(f) < 1<<53 && !(f == 0 && math.Signbit(f)) {
			return int64(f)
		}
		return f
	case engine.TypeString:
		return p.v.AsString().GoString()
	case engine.TypeBigInt:
		return p.v.AsBigInt().Big()
	}
	return nil
}

func (p primitive) ExportType() reflect.Type {
	if e := p.Export(); e != nil {
		return reflect.TypeOf(e)
	}
	return nil
}

func (p primitive) ToFloat() float64 {
	switch p.v.Type() {
	case engine.TypeBoolean:
		if p.v.AsBool() {
			return 1
		}
		return 0
	case engine.TypeNumber:
		return p.v.AsNumber()
	case engine.TypeString:
		return engine.StringToNumber(p.v.AsString())
	case engine.TypeBigInt:
		return p.v.AsBigInt().Float64()
	case engine.TypeNull:
		return 0
	}
	return math.NaN()
}

func (p primitive) ToInteger() int64 { return toInteger(p.ToFloat()) }

func toInteger(f float64) int64 {
	switch {
	case math.IsNaN(f):
		return 0
	case f >= math.MaxInt64:
		return math.MaxInt64
	case f <= math.MinInt64:
		return math.MinInt64
	}
	return int64(f)
}

func (p primitive) ToNumber() Value {
	if p.v.IsNumber() {
		return p
	}
	return primitive{engine.NumberValue(p.ToFloat())}
}

func (p primitive) ToString() Value {
	if p.v.IsString() {
		return p
	}
	return primitive{engine.StringValue(engine.FromGoString(p.String()))}
}

func (p primitive) String() string {
	switch p.v.Type() {
	case engine.TypeUndefined:
		return "undefined"
	case engine.TypeNull:
		return "null"
	case engine.TypeBoolean:
		if p.v.AsBool() {
			return "true"
		}
		return "false"
	case engine.TypeNumber:
		return engine.NumberToGoString(p.v.AsNumber())
	case engine.TypeString:
		return p.v.AsString().GoString()
	case engine.TypeBigInt:
		return p.v.AsBigInt().Big().String()
	}
	return ""
}

func (p primitive) ToBoolean() bool           { return engine.ToBoolean(p.v) }
func (p primitive) StrictEquals(o Value) bool { return engine.StrictEquals(p.v, raw(o)) }

func (s *Symbol) Export() any              { return s }
func (s *Symbol) ExportType() reflect.Type { return reflect.TypeOf(s) }
func (s *Symbol) ToInteger() int64         { panic(errSymbolNumber) }
func (s *Symbol) ToFloat() float64         { panic(errSymbolNumber) }
func (s *Symbol) ToNumber() Value          { panic(errSymbolNumber) }
func (s *Symbol) ToString() Value {
	return primitive{engine.StringValue(engine.FromGoString(s.String()))}
}
func (s *Symbol) ToBoolean() bool { return true }
func (s *Symbol) StrictEquals(v Value) bool {
	o, ok := v.(*Symbol)
	return ok && o.s == s.s
}

func (s *Symbol) String() string {
	if d := s.s.Description(); d != nil {
		return "Symbol(" + d.GoString() + ")"
	}
	return "Symbol()"
}

type symbolError string

func (e symbolError) Error() string { return string(e) }

const errSymbolNumber = symbolError("TypeError: Cannot convert a Symbol value to a number")

func (o *Object) ToBoolean() bool { return true }

func (o *Object) ToFloat() float64 {
	return o.r.must(func() (engine.Value, error) {
		f, err := o.r.realm.ToNumber(engine.ObjectValue(o.o))
		return engine.NumberValue(f), err
	}).AsNumber()
}

func (o *Object) ToInteger() int64 { return toInteger(o.ToFloat()) }
func (o *Object) ToNumber() Value  { return primitive{engine.NumberValue(o.ToFloat())} }
func (o *Object) ToString() Value {
	return primitive{engine.StringValue(engine.FromGoString(o.String()))}
}

func (o *Object) String() string {
	return o.r.must(func() (engine.Value, error) {
		s, err := o.r.realm.ToString(engine.ObjectValue(o.o))
		if err != nil {
			return engine.Undefined(), err
		}
		return engine.StringValue(s), nil
	}).AsString().GoString()
}

func (o *Object) StrictEquals(v Value) bool {
	ov, ok := v.(*Object)
	return ok && ov != nil && ov.o == o.o
}

func (o *Object) key(name string) engine.PropertyKey { return o.r.realm.KeyFromGoString(name) }

// Get returns the property name, nil when neither the object nor its
// prototypes have it.
func (o *Object) Get(name string) Value { return o.lookup(o.key(name)) }

func (o *Object) GetSymbol(s *Symbol) Value {
	if s == nil {
		return nil
	}
	return o.lookup(engine.SymbolKey(s.s))
}

func (o *Object) lookup(key engine.PropertyKey) Value {
	found := false
	v := o.r.must(func() (v engine.Value, err error) {
		v, found, err = o.o.Lookup(o.r.realm, key)
		return v, err
	})
	if !found {
		return nil
	}
	return o.r.wrap(v)
}

func (o *Object) Set(name string, value any) error { return o.set(o.key(name), value) }

func (o *Object) SetSymbol(s *Symbol, value any) error { return o.set(engine.SymbolKey(s.s), value) }

func (o *Object) set(key engine.PropertyKey, value any) error {
	v := raw(o.r.ToValue(value))
	return o.r.enter(func() error { return o.o.SetProp(o.r.realm, key, v) })
}

func descriptor(writable, configurable, enumerable Flag) engine.PropertyDescriptor {
	var d engine.PropertyDescriptor
	if writable != FLAG_NOT_SET {
		d.SetWritable(writable == FLAG_TRUE)
	}
	if configurable != FLAG_NOT_SET {
		d.SetConfigurable(configurable == FLAG_TRUE)
	}
	if enumerable != FLAG_NOT_SET {
		d.SetEnumerable(enumerable == FLAG_TRUE)
	}
	return d
}

func (o *Object) define(key engine.PropertyKey, d engine.PropertyDescriptor) error {
	return o.r.enter(func() error { return o.o.DefinePropertyOrThrow(o.r.realm, key, d) })
}

func (o *Object) DefineDataProperty(name string, value Value, writable, configurable, enumerable Flag) error {
	d := descriptor(writable, configurable, enumerable)
	d.SetValue(raw(value))
	return o.define(o.key(name), d)
}

func (o *Object) DefineDataPropertySymbol(s *Symbol, value Value, writable, configurable, enumerable Flag) error {
	d := descriptor(writable, configurable, enumerable)
	d.SetValue(raw(value))
	return o.define(engine.SymbolKey(s.s), d)
}

func (o *Object) DefineAccessorProperty(name string, getter, setter Value, configurable, enumerable Flag) error {
	d := descriptor(FLAG_NOT_SET, configurable, enumerable)
	if getter != nil {
		d.SetGet(raw(getter))
	}
	if setter != nil {
		d.SetSet(raw(setter))
	}
	return o.define(o.key(name), d)
}

// Keys are the object's own enumerable string keys.
func (o *Object) Keys() []string {
	var keys []engine.PropertyKey
	o.r.must(func() (v engine.Value, err error) {
		keys, err = o.r.realm.EnumerableOwnKeys(o.o)
		return engine.Undefined(), err
	})
	out := make([]string, 0, len(keys))
	for _, k := range keys {
		if k.IsIndex() {
			out = append(out, engine.NumberToGoString(float64(k.Index())))
		} else if k.IsString() {
			out = append(out, k.String().GoString())
		}
	}
	return out
}

func (o *Object) Prototype() *Object {
	var p *engine.Object
	o.r.must(func() (v engine.Value, err error) {
		p, err = o.r.realm.PrototypeOf(o.o)
		return engine.Undefined(), err
	})
	return o.r.object(p)
}

func (o *Object) SetPrototype(proto *Object) error {
	var p *engine.Object
	if proto != nil {
		p = proto.o
	}
	if !o.o.SetPrototypeOf(o.r.realm, p) {
		return o.r.wrapError(o.r.realm.TypeError("Cannot set the prototype"))
	}
	return nil
}

// ClassName is the object's class: an array's, a function's and an
// error's by their kind, others by their constructor's.
func (o *Object) ClassName() string {
	switch o.o.Class() {
	case engine.ClassArray:
		return "Array"
	case engine.ClassFunction:
		return "Function"
	case engine.ClassError:
		return "Error"
	}
	return o.o.ClassName()
}

// MarshalJSON writes the object as JSON.stringify does.
func (o *Object) MarshalJSON() ([]byte, error) {
	var s *engine.String
	err := o.r.enter(func() (err error) {
		s, err = o.r.realm.JSONStringify(engine.ObjectValue(o.o))
		return err
	})
	if err != nil {
		return nil, err
	}
	if s == nil {
		return []byte("null"), nil
	}
	return []byte(s.GoString()), nil
}

// goRef is the payload of an object made of a Go value, which it exports
// as.
type goRef struct{ v any }

// Export gives the object as Go reads it: a Go value as it is, an array as
// []any, a function as func(FunctionCall) Value, a promise as *Promise,
// a date as time.Time, and other objects as map[string]any.
func (o *Object) Export() any { return o.r.export(o.o, &exporting{seen: map[*engine.Object]any{}}) }

func (o *Object) ExportType() reflect.Type {
	switch o.o.Class() {
	case engine.ClassFunction:
		return reflect.TypeFor[func(FunctionCall) Value]()
	case engine.ClassArray:
		return reflect.TypeFor[[]any]()
	case engine.ClassPromise:
		return reflect.TypeFor[*Promise]()
	case engine.ClassArrayBuffer:
		return reflect.TypeFor[ArrayBuffer]()
	case engine.ClassDate:
		return reflect.TypeFor[time.Time]()
	case engine.ClassTypedArray:
		return reflect.TypeFor[[]byte]()
	case engine.ClassObject:
		if g, ok := o.o.Internal().(*goRef); ok {
			return reflect.TypeOf(g.v)
		}
	case engine.ClassNumber, engine.ClassString, engine.ClassBoolean:
		return reflect.TypeOf(o.Export())
	}
	return reflect.TypeFor[map[string]any]()
}

// exporting is an export under way: what it has exported of each object,
// so that a cycle gives the container already made, and how deep it is.
type exporting struct {
	seen  map[*engine.Object]any
	depth int
}

func (r *Runtime) export(o *engine.Object, x *exporting) any {
	if v, ok := x.seen[o]; ok {
		return v
	}
	switch o.Class() {
	case engine.ClassFunction:
		f, _ := AssertFunction(r.object(o))
		return func(call FunctionCall) Value {
			v, err := f(call.This, call.Arguments...)
			if err != nil {
				panic(err)
			}
			return v
		}
	case engine.ClassArray:
		n := o.ArrayLength()
		out := make([]any, n)
		x.seen[o] = out
		for i := range n {
			var v engine.Value
			r.must(func() (_ engine.Value, err error) {
				v, err = o.GetIndex(r.realm, i)
				return v, err
			})
			out[i] = r.exportDeep(v, x)
		}
		return out
	case engine.ClassPromise:
		return &Promise{r: r, o: o}
	case engine.ClassArrayBuffer:
		return ArrayBuffer{o: o}
	case engine.ClassTypedArray:
		b, _ := o.BufferData()
		return b
	case engine.ClassDate:
		ms, _ := o.DateValue()
		if math.IsNaN(ms) {
			return time.Time{}
		}
		return time.UnixMilli(int64(ms)).Add(time.Duration(math.Mod(ms, 1) * 1e6))
	case engine.ClassNumber, engine.ClassString, engine.ClassBoolean, engine.ClassBigInt:
		if v, ok := o.PrimitiveValue(); ok {
			return r.wrap(v).Export()
		}
	case engine.ClassObject:
		if g, ok := o.Internal().(*goRef); ok {
			return g.v
		}
	}
	m := map[string]any{}
	x.seen[o] = m
	obj := r.object(o)
	for _, k := range obj.Keys() {
		m[k] = r.exportDeep(raw(obj.Get(k)), x)
	}
	return m
}

// exportDeep exports a member of what is exported, throwing a RangeError
// past engine.MaxCallDepth levels, as a call that deep does.
func (r *Runtime) exportDeep(v engine.Value, x *exporting) any {
	if v.IsObject() {
		if x.depth >= engine.MaxCallDepth {
			panic(r.wrapError(r.realm.RangeError("Maximum call stack size exceeded")))
		}
		x.depth++
		defer func() { x.depth-- }()
		return r.export(v.AsObject(), x)
	}
	return r.wrap(v).Export()
}

// WeakObject holds an object without keeping it alive.
type WeakObject struct {
	r *Runtime
	p weak.Pointer[engine.Object]
}

// MakeWeak holds o weakly.
func MakeWeak(o *Object) WeakObject { return WeakObject{r: o.r, p: weak.Make(o.o)} }

// Value is the object, nil once it is collected.
func (w WeakObject) Value() *Object {
	if o := w.p.Value(); o != nil {
		return w.r.object(o)
	}
	return nil
}

// AddCleanup runs cleanup with arg once o is collected.
func AddCleanup[S any](o *Object, cleanup func(S), arg S) {
	goruntime.AddCleanup(o.o, cleanup, arg)
}
