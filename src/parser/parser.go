package parser

import (
	"errors"
	"fmt"
	"strings"
)

type Action string

const (
	Help    Action = "help"
	Run     Action = "run"
	Version Action = "version"
)

var names = map[string]Action{
	"run":     Run,
	"version": Version,
}

type Option struct {
	Action Action
	Script string
	Err    error
}

var VERSION = "dev"

func Parse(raw []string) Option {
	opt := Option{Action: Help}

	args := make([]string, 0, len(raw))
	for i := 0; i < len(raw); i++ {
		switch arg := raw[i]; arg {
		case "-h", "--help":
			return opt
		case "-v", "--version":
			opt.Action = Version
			return opt
		case "-c":
			if i+1 >= len(raw) {
				opt.Err = errors.New("-c needs a file")
				return opt
			}
			i++
			opt.Script = raw[i]
		default:
			args = append(args, arg)
		}
	}

	if len(args) == 0 {
		return opt
	}

	if strings.HasPrefix(args[0], "-") {
		opt.Err = fmt.Errorf("unknown option %q", args[0])
		return opt
	}

	action, ok := names[args[0]]
	if !ok {
		opt.Err = fmt.Errorf("unknown command %q", args[0])
		return opt
	}
	opt.Action, args = action, args[1:]

	for _, arg := range args {
		if strings.HasPrefix(arg, "-") {
			opt.Err = fmt.Errorf("unknown option %q", arg)
			return opt
		}
	}
	if len(args) > 0 {
		opt.Err = fmt.Errorf("unexpected argument %q", args[0])
	}

	return opt
}

func PrintHelp() {
	fmt.Printf(`Pind %s - keyboard and mouse manager with Lua scripting

USAGE:
  pind <command> [options]

COMMANDS:
  run                 Load the script and start managing devices
  version             Show version

OPTIONS:
  -c <file>           Lua script (default: ~/.config/pind/main.lua)
  -h, --help          Show this help
  -v, --version       Show version

EXAMPLES:
  pind run
  pind run -c ./main.lua

`, VERSION)
}
