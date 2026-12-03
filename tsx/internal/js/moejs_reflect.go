//go:build !js

package js

import (
	"fmt"
	"reflect"
	"time"

	"github.com/MoeForge/moejs/engine"
)

var (
	valueType     = reflect.TypeFor[Value]()
	objectType    = reflect.TypeFor[*Object]()
	errorType     = reflect.TypeFor[error]()
	callType      = reflect.TypeFor[FunctionCall]()
	anyType       = reflect.TypeFor[any]()
	timeType      = reflect.TypeFor[time.Time]()
	stringMapType = reflect.TypeFor[map[string]any]()
)

// ToValue makes a JS value of a Go one: primitives as
// themselves, functions as JS functions converting their arguments and
// results, slices and maps as arrays and objects of their items, and
// other values as objects whose prototype holds their fields and
// methods, exported back as the value.
func (r *Runtime) ToValue(i any) Value {
	switch v := i.(type) {
	case nil:
		return Null()
	case Value:
		if o, ok := v.(*Object); ok && o == nil {
			return Null()
		}
		return v
	case *Promise:
		if v == nil {
			return Null()
		}
		return r.object(v.o)
	case ArrayBuffer:
		if v.o != nil {
			return r.object(v.o)
		}
		return r.object(r.NewArrayBuffer(v.data).o)
	case *ArrayBuffer:
		return r.ToValue(*v)
	case string:
		return primitive{engine.StringValue(engine.FromGoString(v))}
	case bool:
		return primitive{engine.Bool(v)}
	case int:
		return primitive{engine.NumberValue(float64(v))}
	case int64:
		return primitive{engine.NumberValue(float64(v))}
	case int32:
		return primitive{engine.NumberValue(float64(v))}
	case uint32:
		return primitive{engine.NumberValue(float64(v))}
	case float64:
		return primitive{engine.NumberValue(v)}
	case float32:
		return primitive{engine.NumberValue(float64(v))}
	case func(FunctionCall) Value:
		return r.function("", v)
	case func(ConstructorCall) *Object:
		return r.constructor(v)
	}
	return r.reflectValue(reflect.ValueOf(i))
}

func (r *Runtime) reflectValue(v reflect.Value) Value {
	if v.IsValid() && v.CanInterface() {
		switch x := v.Interface().(type) {
		case Value, *Promise, ArrayBuffer, *ArrayBuffer, func(FunctionCall) Value, func(ConstructorCall) *Object:
			return r.ToValue(x)
		}
	}
	switch v.Kind() {
	case reflect.Invalid:
		return Null()
	case reflect.Bool:
		return primitive{engine.Bool(v.Bool())}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return primitive{engine.NumberValue(float64(v.Int()))}
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return primitive{engine.NumberValue(float64(v.Uint()))}
	case reflect.Float32, reflect.Float64:
		return primitive{engine.NumberValue(v.Float())}
	case reflect.String:
		return primitive{engine.StringValue(engine.FromGoString(v.String()))}
	case reflect.Func:
		if v.IsNil() {
			return Null()
		}
		return r.reflectFunc(v)
	case reflect.Slice, reflect.Array:
		if v.Kind() == reflect.Slice && v.IsNil() {
			return Null()
		}
		items := make([]engine.Value, v.Len())
		for i := range items {
			items[i] = raw(r.reflectValue(v.Index(i)))
		}
		return r.object(r.realm.NewArrayFromSlice(items))
	case reflect.Map:
		if v.IsNil() {
			return Null()
		}
		o := r.realm.NewObject()
		it := v.MapRange()
		for it.Next() {
			key := r.realm.KeyFromGoString(fmt.Sprint(it.Key().Interface()))
			o.CreateDataProperty(r.realm, key, raw(r.reflectValue(it.Value())))
		}
		return r.object(o)
	case reflect.Interface:
		if v.IsNil() {
			return Null()
		}
		return r.ToValue(v.Elem().Interface())
	case reflect.Pointer:
		if v.IsNil() {
			return Null()
		}
	}
	if v.Type() == timeType {
		return r.object(r.realm.NewDate(v.Interface().(time.Time)))
	}
	return r.goObject(v)
}

// goObject makes an object of a Go value: its prototype holds the type's
// methods and fields, and the object the value.
func (r *Runtime) goObject(v reflect.Value) *Object {
	o := r.realm.NewObjectWithProto(r.proto(v.Type()))
	o.SetInternal(&goRef{v.Interface()})
	return r.object(o)
}

func (r *Runtime) receiver(this engine.Value) (reflect.Value, bool) {
	if !this.IsObject() {
		return reflect.Value{}, false
	}
	g, ok := this.AsObject().Internal().(*goRef)
	if !ok {
		return reflect.Value{}, false
	}
	return reflect.ValueOf(g.v), true
}

func (r *Runtime) hostFunc(name string, fn func(this engine.Value, args []engine.Value) engine.Value) *engine.Object {
	return r.realm.NewHostFunction(engine.FromGoString(name), 0, func(_ *engine.Realm, this engine.Value, args []engine.Value) (res engine.Value, err error) {
		defer func() {
			if p := recover(); p != nil {
				e, ok := r.thrown(p)
				if !ok {
					panic(p)
				}
				res, err = engine.Undefined(), e
			}
		}()
		return fn(this, args), nil
	})
}

func (r *Runtime) proto(t reflect.Type) *engine.Object {
	if p, ok := r.protos[t]; ok {
		return p
	}
	p := r.realm.NewObject()
	r.protos[t] = p
	for i := range t.NumMethod() {
		m := t.Method(i)
		name := r.mapper.MethodName(t, m)
		if name == "" {
			continue
		}
		index := i
		f := r.hostFunc(name, func(this engine.Value, args []engine.Value) engine.Value {
			recv, ok := r.receiver(this)
			if !ok {
				panic(r.NewTypeError("%s called on another object", name))
			}
			return r.callReflect(recv.Method(index), this, args)
		})
		p.CreateDataProperty(r.realm, r.realm.KeyFromGoString(name), engine.ObjectValue(f))
	}
	st := t
	if st.Kind() == reflect.Pointer {
		st = st.Elem()
	}
	if st.Kind() == reflect.Struct {
		for _, f := range reflect.VisibleFields(st) {
			if !f.IsExported() || f.Anonymous {
				continue
			}
			name := r.mapper.FieldName(st, f)
			if name == "" {
				continue
			}
			index := f.Index
			field := func(this engine.Value) reflect.Value {
				recv, ok := r.receiver(this)
				if !ok {
					panic(r.NewTypeError("%s read on another object", name))
				}
				if recv.Kind() == reflect.Pointer {
					recv = recv.Elem()
				}
				return recv.FieldByIndex(index)
			}
			get := r.hostFunc(name, func(this engine.Value, _ []engine.Value) engine.Value {
				return raw(r.reflectValue(field(this)))
			})
			set := r.hostFunc(name, func(this engine.Value, args []engine.Value) engine.Value {
				fv := field(this)
				if !fv.CanSet() || len(args) == 0 {
					return engine.Undefined()
				}
				x, err := r.exportAs(r.wrap(args[0]), fv.Type())
				if err != nil {
					panic(r.NewTypeError("%s: %v", name, err))
				}
				fv.Set(x)
				return engine.Undefined()
			})
			var d engine.PropertyDescriptor
			d.SetGet(engine.ObjectValue(get))
			d.SetSet(engine.ObjectValue(set))
			d.SetConfigurable(true)
			d.SetEnumerable(true)
			p.DefineOwnProperty(r.realm, r.realm.KeyFromGoString(name), d)
		}
	}
	return p
}

// reflectFunc makes a JS function of a Go function of any type.
func (r *Runtime) reflectFunc(fn reflect.Value) *Object {
	return r.object(r.hostFunc("", func(this engine.Value, args []engine.Value) engine.Value {
		return r.callReflect(fn, this, args)
	}))
}

// callReflect calls fn with JS's arguments converted to its parameters,
// and makes its results JS's: none undefined, one itself, and a trailing
// error thrown.
func (r *Runtime) callReflect(fn reflect.Value, this engine.Value, args []engine.Value) engine.Value {
	ft := fn.Type()
	if ft.NumIn() == 1 && ft.In(0) == callType && !ft.IsVariadic() {
		out := fn.Call([]reflect.Value{reflect.ValueOf(FunctionCall{This: r.wrap(this), Arguments: r.wrapAll(args)})})
		return r.results(out)
	}
	n := ft.NumIn()
	in := make([]reflect.Value, 0, max(n, len(args)))
	for i := range n {
		t := ft.In(i)
		if ft.IsVariadic() && i == n-1 {
			et := t.Elem()
			for _, a := range args[min(i, len(args)):] {
				x, err := r.exportAs(r.wrap(a), et)
				if err != nil {
					panic(r.NewTypeError("argument %d: %v", i, err))
				}
				in = append(in, x)
			}
			break
		}
		a := Undefined()
		if i < len(args) {
			a = r.wrap(args[i])
		}
		x, err := r.exportAs(a, t)
		if err != nil {
			panic(r.NewTypeError("argument %d: %v", i, err))
		}
		in = append(in, x)
	}
	return r.results(fn.Call(in))
}

func (r *Runtime) results(out []reflect.Value) engine.Value {
	if n := len(out); n > 0 && out[n-1].Type() == errorType {
		if err, _ := out[n-1].Interface().(error); err != nil {
			panic(r.NewGoError(err))
		}
		out = out[:n-1]
	}
	switch len(out) {
	case 0:
		return engine.Undefined()
	case 1:
		if out[0].Type() == valueType && out[0].IsNil() {
			return engine.Undefined()
		}
		return raw(r.reflectValue(out[0]))
	}
	items := make([]engine.Value, len(out))
	for i, o := range out {
		items[i] = raw(r.reflectValue(o))
	}
	return engine.ObjectValue(r.realm.NewArrayFromSlice(items))
}

// exportAs converts v to a Go value of type t: a Value as itself, a
// function as a Go function calling it, and containers member by member.
func (r *Runtime) exportAs(v Value, t reflect.Type) (reflect.Value, error) {
	if v == nil {
		v = Undefined()
	}
	switch t {
	case valueType:
		return reflect.ValueOf(&v).Elem(), nil
	case objectType:
		if o, ok := v.(*Object); ok {
			return reflect.ValueOf(o), nil
		}
		if IsUndefined(v) || IsNull(v) {
			return reflect.Zero(t), nil
		}
		return reflect.ValueOf(r.ToObject(v)), nil
	case anyType:
		e := v.Export()
		if e == nil {
			return reflect.Zero(t), nil
		}
		return reflect.ValueOf(e), nil
	case callType:
		return reflect.Value{}, fmt.Errorf("cannot convert to %v", t)
	}
	if IsUndefined(v) || IsNull(v) {
		return reflect.Zero(t), nil
	}
	if e := v.Export(); e != nil {
		if ev := reflect.ValueOf(e); ev.Type().AssignableTo(t) {
			if _, plain := e.(map[string]any); !plain || t == stringMapType || t.Kind() == reflect.Interface {
				out := reflect.New(t).Elem()
				out.Set(ev)
				return out, nil
			}
		}
	}
	out := reflect.New(t).Elem()
	switch t.Kind() {
	case reflect.Bool:
		out.SetBool(v.ToBoolean())
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		out.SetInt(v.ToInteger())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		out.SetUint(uint64(v.ToInteger()))
	case reflect.Float32, reflect.Float64:
		out.SetFloat(v.ToFloat())
	case reflect.String:
		out.SetString(v.String())
	case reflect.Slice:
		o, ok := v.(*Object)
		if !ok {
			return out, fmt.Errorf("cannot convert %s to %v", v, t)
		}
		n := int(o.Get("length").ToInteger())
		s := reflect.MakeSlice(t, n, n)
		for i := range n {
			item := o.lookup(engine.IndexKey(uint32(i)))
			x, err := r.exportAs(item, t.Elem())
			if err != nil {
				return out, err
			}
			s.Index(i).Set(x)
		}
		out.Set(s)
	case reflect.Map:
		o, ok := v.(*Object)
		if !ok {
			return out, fmt.Errorf("cannot convert %s to %v", v, t)
		}
		m := reflect.MakeMap(t)
		for _, k := range o.Keys() {
			kv, err := r.exportAs(r.ToValue(k), t.Key())
			if err != nil {
				return out, err
			}
			x, err := r.exportAs(o.Get(k), t.Elem())
			if err != nil {
				return out, err
			}
			m.SetMapIndex(kv, x)
		}
		out.Set(m)
	case reflect.Struct:
		o, ok := v.(*Object)
		if !ok {
			return out, fmt.Errorf("cannot convert %s to %v", v, t)
		}
		for _, f := range reflect.VisibleFields(t) {
			if !f.IsExported() || f.Anonymous {
				continue
			}
			fv := o.Get(r.mapper.FieldName(t, f))
			if fv == nil {
				continue
			}
			x, err := r.exportAs(fv, f.Type)
			if err != nil {
				return out, err
			}
			out.FieldByIndex(f.Index).Set(x)
		}
	case reflect.Pointer:
		x, err := r.exportAs(v, t.Elem())
		if err != nil {
			return out, err
		}
		p := reflect.New(t.Elem())
		p.Elem().Set(x)
		out.Set(p)
	case reflect.Func:
		f, ok := AssertFunction(v)
		if !ok {
			return out, fmt.Errorf("cannot convert %s to %v", v, t)
		}
		out.Set(reflect.MakeFunc(t, func(in []reflect.Value) []reflect.Value {
			args := make([]Value, len(in))
			for i, a := range in {
				args[i] = r.reflectValue(a)
			}
			res, err := f(Undefined(), args...)
			if err != nil {
				panic(err)
			}
			outs := make([]reflect.Value, t.NumOut())
			for i := range outs {
				outs[i] = reflect.Zero(t.Out(i))
			}
			if t.NumOut() > 0 {
				if x, err := r.exportAs(res, t.Out(0)); err == nil {
					outs[0] = x
				}
			}
			return outs
		}))
	case reflect.Interface:
		e := v.Export()
		if e != nil && reflect.TypeOf(e).Implements(t) {
			out.Set(reflect.ValueOf(e))
		} else if e != nil {
			return out, fmt.Errorf("cannot convert %s to %v", v, t)
		}
	default:
		return out, fmt.Errorf("cannot convert %s to %v", v, t)
	}
	return out, nil
}
