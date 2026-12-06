package lua

import (
	"pind/src/core/evdev"
	"pind/src/core/state"
)

func devicesModule(_ *state.State, e *evdev.Evdev) any {
	return M{
		"keyboards": e.Keyboards,
		"mice":      e.Mice,
	}
}
