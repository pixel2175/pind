package evdev

import (
	"errors"
	"io"
	"os"
	"syscall"

	ev "github.com/holoplot/go-evdev"
	. "github.com/pixel2175/errs"
	"pind/src/core/state"
	"pind/src/utils/log"
)

const batch = 64

var (
	keyEvents    = [3]string{state.KeyUp, state.KeyDown, state.KeyRepeat}
	buttonEvents = [2]string{state.MouseUp, state.MouseDown}
)

func gone(err error) bool {
	return errors.Is(err, syscall.ENODEV) ||
		errors.Is(err, os.ErrClosed) ||
		errors.Is(err, io.EOF) ||
		errors.Is(err, errClosed)
}

func (e *Evdev) read(d *Device) {
	defer e.remove(d.Path, d)
	if err := e.grab(d); err != nil {
		if gone(err) {
			return
		}
		log.Warn("grab %s: %v (events will not be forwarded)", d.Path, err)
	}
	if err := e.pump(d); err != nil && !gone(err) {
		log.Warn("read %s: %v", d.Path, err)
	}
}

func (e *Evdev) pump(d *Device) (err error) {
	defer Catch(&err)
	for {
		events := TryV(d.dev.ReadSlice(batch))
		for i := range events {
			e.translate(d, &events[i])
			e.forward(d, &events[i])
		}
	}
}

func (e *Evdev) translate(d *Device, in *ev.InputEvent) {
	switch in.Type {
	case ev.EV_KEY:
		e.key(d, in)
	case ev.EV_REL:
		switch in.Code {
		case ev.REL_X:
			d.dx += int(in.Value)
		case ev.REL_Y:
			d.dy += int(in.Value)
		}
	case ev.EV_SYN:
		if in.Code == ev.SYN_REPORT {
			e.motion(d)
		}
	}
}

func (e *Evdev) key(d *Device, in *ev.InputEvent) {
	code, value := int(in.Code), int(in.Value)
	name, table := KeyName(code), keyEvents[:]
	if code >= ev.BTN_MISC {
		name, table = ButtonName(code), buttonEvents[:]
	}
	if value < 0 || value >= len(table) {
		return
	}
	e.emit(state.Event{Name: table[value], Code: code, Key: name, Device: d.Name, Path: d.Path})
}

func (e *Evdev) motion(d *Device) {
	if d.dx == 0 && d.dy == 0 {
		return
	}
	e.emit(state.Event{Name: state.MouseMove, X: d.dx, Y: d.dy, Device: d.Name, Path: d.Path})
	d.dx, d.dy = 0, 0
}
