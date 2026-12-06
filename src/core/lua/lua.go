package lua

import (
	"fmt"
	"path/filepath"

	. "github.com/pixel2175/errs"
	glua "github.com/pixel2175/gopher-lua"
	"pind/src/core/evdev"
	"pind/src/core/state"
)

func Init(st *state.State, e *evdev.Evdev) (err error) {
	defer Catch(&err)

	L := glua.NewState()
	st.Lua.Mu.Lock()
	defer st.Lua.Mu.Unlock()
	st.Lua.Context = L

	L.SetGlobal("pind", toLua(L, api(st, e)))
	TryE(L.DoString(fmt.Sprintf("package.path = %q .. \"/?.lua;\" .. package.path", filepath.Dir(st.Script))))
	TryE(loadFile(L, st.Script))
	return
}

func Close(st *state.State) {
	st.Lua.Mu.Lock()
	defer st.Lua.Mu.Unlock()
	if st.Lua.Context != nil {
		st.Lua.Context.Close()
		st.Lua.Context = nil
	}
}

func loadFile(L *glua.LState, path string) (err error) {
	defer Catch(&err, func(e *error) { *e = describeLuaError(path, *e) })
	L.Push(TryV(L.LoadFile(path)))
	TryE(L.PCall(0, glua.MultRet, nil))
	return
}
