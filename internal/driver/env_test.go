package driver

import (
	"reflect"
	"testing"
)

// TestEnvironmentEqualSeesEveryField changes each field of an Environment
// and verifies that Equal detects the difference.
func TestEnvironmentEqualSeesEveryField(t *testing.T) {
	typ := reflect.TypeFor[Environment]()
	for i := range typ.NumField() {
		var e Environment
		if !setEnvLeaf(reflect.ValueOf(&e).Elem().Field(i)) {
			t.Fatalf("cannot set %s", typ.Field(i).Name)
		}
		var zero Environment
		if e.Equal(zero) || zero.Equal(e) {
			t.Errorf("Equal misses %s", typ.Field(i).Name)
		}
		if !e.Equal(e) {
			t.Errorf("Equal disagrees with itself on %s", typ.Field(i).Name)
		}
	}
}

func setEnvLeaf(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.Bool:
		v.SetBool(true)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		v.SetInt(1)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		v.SetUint(1)
	case reflect.Float32, reflect.Float64:
		v.SetFloat(1)
	case reflect.String:
		v.SetString("a")
	case reflect.Struct:
		for _, field := range v.Fields() {
			if setEnvLeaf(field) {
				return true
			}
		}
		return false
	case reflect.Slice:
		v.Set(reflect.MakeSlice(v.Type(), 1, 1))
	case reflect.Map:
		m := reflect.MakeMap(v.Type())
		k := reflect.New(v.Type().Key()).Elem()
		val := reflect.New(v.Type().Elem()).Elem()
		setEnvLeaf(k)
		setEnvLeaf(val)
		m.SetMapIndex(k, val)
		v.Set(m)
	case reflect.Pointer:
		p := reflect.New(v.Type().Elem())
		setEnvLeaf(p.Elem())
		v.Set(p)
	default:
		return false
	}
	return true
}
