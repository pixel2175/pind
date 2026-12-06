package lua

import (
	"reflect"
	"strings"

	glua "github.com/pixel2175/gopher-lua"
)

type M = map[string]any

var (
	stateType = reflect.TypeFor[*glua.LState]()
	errorType = reflect.TypeFor[error]()
)

func toLua(L *glua.LState, v any) glua.LValue {
	if v == nil {
		return glua.LNil
	}
	if lv, ok := v.(glua.LValue); ok {
		return lv
	}

	rv := reflect.ValueOf(v)
	switch {
	case rv.CanInt():
		return glua.LNumber(rv.Int())
	case rv.CanUint():
		return glua.LNumber(rv.Uint())
	case rv.CanFloat():
		return glua.LNumber(rv.Float())
	}

	switch rv.Kind() {
	case reflect.Bool:
		return glua.LBool(rv.Bool())
	case reflect.String:
		return glua.LString(rv.String())
	case reflect.Func:
		return bind(L, rv)
	case reflect.Pointer:
		if rv.IsNil() {
			return glua.LNil
		}
		return toLua(L, rv.Elem().Interface())
	case reflect.Slice, reflect.Array:
		t := L.NewTable()
		for i := range rv.Len() {
			t.RawSetInt(i+1, toLua(L, rv.Index(i).Interface()))
		}
		return t
	case reflect.Map:
		t := L.NewTable()
		for it := rv.MapRange(); it.Next(); {
			t.RawSet(toLua(L, it.Key().Interface()), toLua(L, it.Value().Interface()))
		}
		return t
	case reflect.Struct:
		t := L.NewTable()
		for i := range rv.NumField() {
			f := rv.Type().Field(i)
			if f.IsExported() {
				t.RawSetString(strings.ToLower(f.Name), toLua(L, rv.Field(i).Interface()))
			}
		}
		return t
	}

	ud := L.NewUserData()
	ud.Value = v
	return ud
}
