package lua

import (
	"fmt"
	"reflect"

	. "github.com/pixel2175/errs"
	glua "github.com/pixel2175/gopher-lua"
)

func bind(L *glua.LState, fn reflect.Value) *glua.LFunction {
	ft := fn.Type()
	return L.NewFunction(func(L *glua.LState) int {
		var err error
		defer Catch(&err, func(e *error) { L.RaiseError("%s", *e) })

		var in []reflect.Value
		if ft.NumIn() > 0 && ft.In(0) == stateType {
			in = append(in, reflect.ValueOf(L))
		}
		for n := 1; len(in) < ft.NumIn(); n++ {
			in = append(in, argument(L, n, ft.In(len(in))))
		}

		out := fn.Call(in)
		if n := len(out); n > 0 && ft.Out(n-1) == errorType {
			failed, _ := out[n-1].Interface().(error)
			TryE(failed)
			out = out[:n-1]
		}
		for _, v := range out {
			L.Push(toLua(L, v.Interface()))
		}
		return len(out)
	})
}

func argument(L *glua.LState, n int, t reflect.Type) reflect.Value {
	var v any
	switch t.Kind() {
	case reflect.String:
		v = L.CheckString(n)
	case reflect.Int:
		v = L.CheckInt(n)
	case reflect.Float64:
		v = float64(L.CheckNumber(n))
	case reflect.Bool:
		v = L.CheckBool(n)
	default:
		v = L.CheckAny(n)
	}

	out := reflect.New(t).Elem()
	if v != nil {
		rv := reflect.ValueOf(v)
		if !rv.Type().ConvertibleTo(t) {
			L.ArgError(n, fmt.Sprintf("unexpected %s", L.Get(n).Type()))
		}
		out.Set(rv.Convert(t))
	}
	return out
}
