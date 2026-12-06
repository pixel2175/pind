package lua

import (
	"pind/src/core/evdev"
	"pind/src/core/state"
)

type module func(st *state.State, e *evdev.Evdev) any

var modules = map[string]module{
	"devices":  devicesModule,
	"keyboard": keyboardModule,
	"mouse":    mouseModule,
}

func api(st *state.State, e *evdev.Evdev) M {
	m := coreFuncs(st)
	for name, build := range modules {
		m[name] = build(st, e)
	}
	return m
}
