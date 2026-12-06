package evdev

import (
	"errors"
	"os"
	"sync"
	"sync/atomic"
	"time"

	. "github.com/pixel2175/errs"
	"pind/src/core/state"
	"pind/src/utils/log"
)

const (
	dir    = "/dev/input"
	settle = 300 * time.Millisecond
)

type Evdev struct {
	Keyboard *Virtual
	Mouse    *Virtual

	st *state.State

	life    sync.Mutex
	closing bool

	mu        sync.RWMutex // guards keyboards and mice
	keyboards map[string]*Device
	mice      map[string]*Device
	watcher   *os.File
	warned    atomic.Int64
}

func Init(st *state.State) (e *Evdev, err error) {
	defer Catch(&err, func(*error) {
		if cerr := e.Close(); cerr != nil {
			log.Warn("cleanup: %v", cerr)
		}
		e = nil
	})
	e = &Evdev{
		st:        st,
		keyboards: make(map[string]*Device),
		mice:      make(map[string]*Device),
	}
	e.Keyboard = TryV(newKeyboard())
	e.Mouse = TryV(newMouse())
	time.Sleep(settle)
	e.watcher = TryV(newWatcher(dir))
	TryE(e.scan())
	go e.listen(e.watcher)
	return
}

func (e *Evdev) Close() error {
	var watch error
	if e.watcher != nil {
		watch = e.watcher.Close()
	}
	e.life.Lock()
	e.closing = true
	for _, path := range e.paths() {
		e.detach(path, nil)
	}
	e.life.Unlock()
	return errors.Join(watch, e.Keyboard.Close(), e.Mouse.Close())
}
