package lua

import (
	"fmt"
	"strings"

	. "github.com/pixel2175/errs"
	glua "github.com/pixel2175/gopher-lua"
	"pind/src/core/state"
)

func coreFuncs(st *state.State) M {
	return M{
		"on": func(name string, fn *glua.LFunction) {
			if !state.Valid(name) {
				TryE(fmt.Errorf("unknown event %q (expected one of: %s)", name, strings.Join(state.Names, ", ")))
			}
			st.AddHook(name, fn)
		},
	}
}
