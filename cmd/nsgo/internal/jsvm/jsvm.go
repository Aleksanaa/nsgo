// Package jsvm runs the scripts the tool ships, the mini-program and
// HarmonyOS runtimes', on moejs for their tests: a script's values, Go
// functions JS calls and JS functions Go calls.
package jsvm

import (
	"errors"
	"fmt"
	"reflect"

	"github.com/MoeForge/moejs"
	"github.com/MoeForge/moejs/engine"
)

// Runtime is a realm whose builtins scripts may patch.
type Runtime struct{ rt *moejs.Runtime }

// Value is a JavaScript value of a Runtime.
type Value struct {
	vm *Runtime
	v  engine.Value
}

// FunctionCall is a call of a Go function from JS.
type FunctionCall struct{ Arguments []Value }

// Argument returns argument i, undefined when missing.
func (c FunctionCall) Argument(i int) Value {
	if i < len(c.Arguments) {
		return c.Arguments[i]
	}
	return Value{v: engine.Undefined()}
}

// New returns a runtime.
func New() *Runtime { return &Runtime{rt: moejs.NewRuntime(moejs.Options{MutableIntrinsics: true})} }

func (vm *Runtime) realm() *engine.Realm { return vm.rt.Realm() }

func (vm *Runtime) value(v engine.Value) Value { return Value{vm: vm, v: v} }

// RunString runs src as a script, returning its completion value.
func (vm *Runtime) RunString(src string) (Value, error) {
	s, err := moejs.CompileScript("script.js", src)
	if err != nil {
		return Value{}, err
	}
	v, err := vm.rt.RunScript(s)
	return vm.value(v), err
}

// Get returns the global name.
func (vm *Runtime) Get(name string) Value { return vm.value(vm.Global().get(name)) }

// Set sets the global name to v, converted as ToValue does.
func (vm *Runtime) Set(name string, v any) {
	if err := vm.realm().Global.SetProp(vm.realm(), vm.realm().KeyFromGoString(name), vm.ToValue(v).v); err != nil {
		panic(err)
	}
}

// Global is the global object.
func (vm *Runtime) Global() Value { return vm.value(engine.ObjectValue(vm.realm().Global)) }

// NewObject returns a new plain object.
func (vm *Runtime) NewObject() Value { return vm.value(engine.ObjectValue(vm.realm().NewObject())) }

// ToValue makes a JS value of a Go one: a Value as itself, a function as
// a JS function, a map's values converted in turn, and other values as
// moejs's FromGo converts them.
func (vm *Runtime) ToValue(v any) Value {
	switch x := v.(type) {
	case Value:
		return x
	case func(FunctionCall) Value:
		return vm.value(vm.rt.Function("", 0, func(r *engine.Realm, _ engine.Value, args []engine.Value) (engine.Value, error) {
			call := FunctionCall{Arguments: make([]Value, len(args))}
			for i, a := range args {
				call.Arguments[i] = vm.value(a)
			}
			return x(call).v, nil
		}))
	case map[string]any:
		o := vm.realm().NewObject()
		for k, e := range x {
			o.CreateDataProperty(vm.realm(), vm.realm().KeyFromGoString(k), vm.ToValue(e).v)
		}
		return vm.value(engine.ObjectValue(o))
	}
	if fv := reflect.ValueOf(v); fv.Kind() == reflect.Func {
		return vm.value(vm.rt.Function("", 0, func(r *engine.Realm, _ engine.Value, args []engine.Value) (engine.Value, error) {
			ft := fv.Type()
			in := make([]reflect.Value, ft.NumIn())
			for i := range in {
				a := Value{vm: vm, v: engine.Arg(args, i)}
				switch t := ft.In(i); t {
				case reflect.TypeFor[Value]():
					in[i] = reflect.ValueOf(a)
				case reflect.TypeFor[string]():
					in[i] = reflect.ValueOf(a.String())
				default:
					return engine.Undefined(), fmt.Errorf("jsvm: cannot pass %s as %v", a, t)
				}
			}
			out := fv.Call(in)
			if len(out) == 0 {
				return engine.Undefined(), nil
			}
			return vm.ToValue(out[0].Interface()).v, nil
		}))
	}
	if v == nil {
		return vm.value(engine.Null())
	}
	r, err := vm.rt.FromGo(v)
	if err != nil {
		panic(err)
	}
	return vm.value(r)
}

// ExportTo sets *target, a func(string) string, to call the JS function v.
func (vm *Runtime) ExportTo(v Value, target *func(string) string) error {
	f, ok := AssertFunction(v)
	if !ok {
		return errors.New("jsvm: not a function")
	}
	*target = func(s string) string {
		res, err := f(Undefined(), vm.ToValue(s))
		if err != nil {
			panic(err)
		}
		return res.String()
	}
	return nil
}

// Undefined is undefined.
func Undefined() Value { return Value{v: engine.Undefined()} }

// AssertFunction returns v as a function Go calls.
func AssertFunction(v Value) (func(this Value, args ...Value) (Value, error), bool) {
	if !engine.IsCallable(v.v) {
		return nil, false
	}
	return func(this Value, args ...Value) (Value, error) {
		in := make([]engine.Value, len(args))
		for i, a := range args {
			in[i] = a.v
		}
		res, err := v.vm.rt.CallFunction(v.v, this.v, in...)
		return v.vm.value(res), err
	}, true
}

func (v Value) get(name string) engine.Value {
	if !v.v.IsObject() {
		return engine.Undefined()
	}
	r, err := v.vm.rt.Get(v.v, name)
	if err != nil {
		panic(err)
	}
	return r
}

// Get returns the property name of an object, undefined for others.
func (v Value) Get(name string) Value { return v.vm.value(v.get(name)) }

// Set sets the property name of an object.
func (v Value) Set(name string, x any) {
	if err := v.v.AsObject().SetProp(v.vm.realm(), v.vm.realm().KeyFromGoString(name), v.vm.ToValue(x).v); err != nil {
		panic(err)
	}
}

// ToObject returns v, which tests read as an object.
func (v Value) ToObject(*Runtime) Value { return v }

// String is v as String(v) gives it.
func (v Value) String() string {
	if v.vm == nil {
		return v.v.String()
	}
	s, err := v.vm.realm().ToString(v.v)
	if err != nil {
		panic(err)
	}
	return s.GoString()
}

// ToBoolean is v's truth.
func (v Value) ToBoolean() bool { return engine.ToBoolean(v.v) }

// Export is v as moejs's ToGo gives it.
func (v Value) Export() any {
	if v.vm == nil {
		return nil
	}
	return v.vm.realm().ToGo(v.v)
}

// IsUndefined reports whether v is undefined.
func (v Value) IsUndefined() bool { return v.v.IsUndefined() }
