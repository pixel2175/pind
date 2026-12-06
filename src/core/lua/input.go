package lua

import (
	. "github.com/pixel2175/errs"
	glua "github.com/pixel2175/gopher-lua"
	"pind/src/core/evdev"
	"pind/src/core/state"
)

func keyboardModule(_ *state.State, e *evdev.Evdev) any {
	return M{
		"down":  func(key glua.LValue) { TryE(e.Keyboard.Key(keyCode(key), 1)) },
		"up":    func(key glua.LValue) { TryE(e.Keyboard.Key(keyCode(key), 0)) },
		"press": func(key glua.LValue) { TryE(e.Keyboard.Tap(keyCode(key))) },
	}
}

func mouseModule(_ *state.State, e *evdev.Evdev) any {
	return M{
		"move":  func(dx, dy int) { TryE(e.Mouse.Move(dx, dy)) },
		"down":  func(btn glua.LValue) { TryE(e.Mouse.Key(buttonCode(btn), 1)) },
		"up":    func(btn glua.LValue) { TryE(e.Mouse.Key(buttonCode(btn), 0)) },
		"click": func(btn glua.LValue) { TryE(e.Mouse.Tap(buttonCode(btn))) },
	}
}
