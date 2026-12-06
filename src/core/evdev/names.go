package evdev

import ev "github.com/holoplot/go-evdev"

const maxKey = 255

var buttons = map[int]string{
	ev.BTN_LEFT:   "BTN_LEFT",
	ev.BTN_RIGHT:  "BTN_RIGHT",
	ev.BTN_MIDDLE: "BTN_MIDDLE",
	ev.BTN_SIDE:   "BTN_SIDE",
	ev.BTN_EXTRA:  "BTN_EXTRA",
}

func KeyName(code int) string {
	return ev.CodeName(ev.EV_KEY, ev.EvCode(code))
}

func ButtonName(code int) string {
	if name, ok := buttons[code]; ok {
		return name
	}
	return KeyName(code)
}

func KeyCodes() map[string]int {
	out := make(map[string]int, maxKey)
	for code := 1; code <= maxKey; code++ {
		if name := KeyName(code); name != "unknown" {
			out[name] = code
		}
	}
	return out
}

func ButtonCodes() map[string]int {
	out := make(map[string]int, len(buttons))
	for code, name := range buttons {
		out[name] = code
	}
	return out
}
