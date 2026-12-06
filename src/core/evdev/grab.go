package evdev

import (
	"errors"
	"time"

	ev "github.com/holoplot/go-evdev"
	. "github.com/pixel2175/errs"
	"pind/src/utils/log"
)

const (
	idleTries = 60
	idleDelay = 50 * time.Millisecond
)

func (d *Device) idle() (ok bool, err error) {
	err = d.with(func(dev *ev.InputDevice) error {
		held, err := dev.State(ev.EV_KEY)
		if err != nil {
			return err
		}
		ok = true
		for _, down := range held {
			if down {
				ok = false
				break
			}
		}
		return nil
	})
	return
}

func (e *Evdev) grab(d *Device) (err error) {
	defer Catch(&err)
	for i := 0; !TryV(d.idle()); i++ {
		if i == idleTries {
			log.Warn("%s: keys still held, grabbing anyway", d.Path)
			break
		}
		time.Sleep(idleDelay)
	}
	TryE(d.with(func(dev *ev.InputDevice) error { return dev.Grab() }))
	d.grabbed = true
	return
}

func (e *Evdev) target(kind Kind) *Virtual {
	if kind == Keyboard {
		return e.Keyboard
	}
	return e.Mouse
}

func (e *Evdev) forward(d *Device, in *ev.InputEvent) {
	if !d.grabbed {
		return
	}
	if in.Type == ev.EV_SYN && in.Code == ev.SYN_DROPPED {
		d.frame = d.frame[:0]
		return
	}
	d.frame = append(d.frame, *in)
	if in.Type != ev.EV_SYN || in.Code != ev.SYN_REPORT {
		return
	}
	if err := e.target(d.Kind).Forward(d.frame); err != nil && !errors.Is(err, errClosed) && e.due() {
		log.Warn("forward %s: %v", d.Path, err)
	}
	d.frame = d.frame[:0]
}
