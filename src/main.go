package main

import (
	"os"

	. "github.com/pixel2175/errs"
	"pind/src/parser"
	"pind/src/core"
	"pind/src/utils/log"
)

func main() {
	var err error
	defer Catch(&err, func(err *error) {
		log.Die((*err).Error())
	})

	opt := parser.Parse(os.Args[1:])

	if opt.Err != nil {
		log.Die("%v (see `pind --help`)", opt.Err)
	}

	switch opt.Action {
	case parser.Help:
		parser.PrintHelp()
	case parser.Version:
		log.Info(log.Title("Version"), "Pind %s", parser.VERSION)
	default:
		TryE(core.Run(&opt))
	}
}
