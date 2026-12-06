package state

import (
	"os"
	"path/filepath"

	. "github.com/pixel2175/errs"
)

func (self *State) SetScript(path string) (err error) {
	defer Catch(&err)
	if path == "" {
		path = filepath.Join(TryV(os.UserConfigDir()), "pind", "main.lua")
	}
	path = TryV(filepath.Abs(path))
	TryV(os.Stat(path))
	self.Script = path
	return
}
