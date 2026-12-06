package evdev

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"time"

	. "github.com/pixel2175/errs"
	"pind/src/core/state"
	"pind/src/utils/log"
)

func vanished(err error) bool {
	return errors.Is(err, os.ErrNotExist) || errors.Is(err, syscall.ENODEV)
}

func (e *Evdev) add(path string) (err error) {
	defer Catch(&err)
	e.life.Lock()
	defer e.life.Unlock()
	if e.closing || e.has(path) {
		return
	}
	d := TryV(open(path))
	if d == nil {
		return
	}
	e.register(d)
	e.emit(state.Event{Name: state.DeviceAdded, Device: d.Name, Path: d.Path, Kind: string(d.Kind)})
	go e.read(d)
	return
}

func (e *Evdev) remove(path string, only *Device) {
	e.life.Lock()
	defer e.life.Unlock()
	e.detach(path, only)
}

func (e *Evdev) detach(path string, only *Device) {
	d := e.take(path, only)
	if d == nil {
		return
	}
	if err := d.close(); err != nil {
		log.Warn("close %s: %v", path, err)
	}
	e.emit(state.Event{Name: state.DeviceRemoved, Device: d.Name, Path: d.Path, Kind: string(d.Kind)})
}

func (e *Evdev) scan() (err error) {
	defer Catch(&err)
	paths := TryV(filepath.Glob(filepath.Join(dir, "event*")))
	denied := 0
	for _, path := range paths {
		switch err := e.add(path); {
		case err == nil, vanished(err):
		case errors.Is(err, os.ErrPermission):
			denied++
		default:
			log.Warn("add %s: %v", path, err)
		}
	}
	if denied > 0 {
		log.Warn("%d input devices are not readable (permission denied)", denied)
	}
	return
}

func (e *Evdev) emit(evt state.Event) {
	if err := e.st.Emit(evt); err != nil && e.due() {
		log.Warn("%v: dropping %s events", err, evt.Name)
	}
}

func (e *Evdev) due() bool {
	now := time.Now().UnixNano()
	last := e.warned.Load()
	return now-last > int64(time.Second) && e.warned.CompareAndSwap(last, now)
}
