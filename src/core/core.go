package core

import (
	"os"
	"os/signal"
	"syscall"

	"pind/src/core/evdev"
	"pind/src/core/lua"
	"pind/src/core/state"
	"pind/src/parser"
	"pind/src/utils/log"
	. "github.com/pixel2175/errs"
)

func Run(opt *parser.Option) (err error) {
	defer Catch(&err)

	st := state.InitGlobals()
	TryE(st.SetScript(opt.Script))

	ed := TryV(evdev.Init(st))
	defer func() {
		if cerr := ed.Close(); cerr != nil {
			log.Warn("evdev: %v", cerr)
		}
	}()

	defer lua.Close(st)
	TryE(lua.Init(st, ed))
	go lua.Dispatch(st)

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	log.Info("running %s", st.Script)
	<-sig
	st.Stop()
	return
}
