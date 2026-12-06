package lua

import (
	glua "github.com/pixel2175/gopher-lua"
	"pind/src/core/state"
	"pind/src/utils/log"
)

func Dispatch(st *state.State) {
	for {
		select {
		case <-st.Done:
			return
		case e := <-st.Events:
			fire(st, e)
		}
	}
}

func fire(st *state.State, e state.Event) {
	hooks := st.Hooks(e.Name)
	if len(hooks) == 0 {
		return
	}

	st.Lua.Mu.Lock()
	defer st.Lua.Mu.Unlock()
	L := st.Lua.Context
	if L == nil {
		return
	}

	args := arguments(e)
	for _, fn := range hooks {
		err := L.CallByParam(glua.P{Fn: fn, NRet: 0, Protect: true}, args...)
		if err != nil {
			log.Warn("%s hook: %v", e.Name, err)
		}
	}
}

func arguments(e state.Event) []glua.LValue {
	switch e.Name {
	case state.MouseMove:
		return []glua.LValue{glua.LNumber(e.X), glua.LNumber(e.Y), glua.LString(e.Device)}
	case state.DeviceAdded, state.DeviceRemoved:
		return []glua.LValue{glua.LString(e.Device), glua.LString(e.Path), glua.LString(e.Kind)}
	}
	return []glua.LValue{glua.LNumber(e.Code), glua.LString(e.Key), glua.LString(e.Device)}
}
