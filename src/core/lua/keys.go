package lua

import (
	"fmt"
	"strings"

	. "github.com/pixel2175/errs"
	glua "github.com/pixel2175/gopher-lua"
	"pind/src/core/evdev"
)

var (
	keyCodes    = evdev.KeyCodes()
	buttonCodes = evdev.ButtonCodes()
)

func code(v glua.LValue, names map[string]int, prefix string) int {
	switch v := v.(type) {
	case glua.LNumber:
		return int(v)
	case glua.LString:
		name := strings.ToUpper(string(v))
		if !strings.HasPrefix(name, prefix) {
			name = prefix + name
		}
		if c, ok := names[name]; ok {
			return c
		}
		TryE(fmt.Errorf("unknown name %q", string(v)))
	default:
		TryE(fmt.Errorf("expected a number or a name, got %s", v.Type()))
	}
	return 0
}

func keyCode(v glua.LValue) int { return code(v, keyCodes, "KEY_") }

func buttonCode(v glua.LValue) int { return code(v, buttonCodes, "BTN_") }
