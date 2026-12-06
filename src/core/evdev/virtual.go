package evdev

import (
	"fmt"
	"sync"

	ev "github.com/holoplot/go-evdev"
	. "github.com/pixel2175/errs"
)

const (
	virtualPrefix = "pind virtual"
	busVirtual    = 0x06
	keyOk         = 0x160
	keyMax        = 0x2ff
)

type Virtual struct {
	mu     sync.Mutex
	dev    *ev.InputDevice
	keys   map[ev.EvCode]bool
	closed bool
}

func newVirtual(name string, caps map[ev.EvType][]ev.EvCode) (v *Virtual, err error) {
	defer Catch(&err)
	id := ev.InputID{BusType: busVirtual, Vendor: 1, Product: 1, Version: 1}
	dev := TryV(ev.CreateDevice(name, id, caps))
	keys := make(map[ev.EvCode]bool, len(caps[ev.EV_KEY]))
	for _, code := range caps[ev.EV_KEY] {
		keys[code] = true
	}
	return &Virtual{dev: dev, keys: keys}, nil
}

func newKeyboard() (*Virtual, error) {
	codes := make([]ev.EvCode, 0, keyMax)
	for code := 1; code < ev.BTN_MISC; code++ {
		codes = append(codes, ev.EvCode(code))
	}
	for code := keyOk; code <= keyMax; code++ {
		codes = append(codes, ev.EvCode(code))
	}
	return newVirtual(virtualPrefix+" keyboard", map[ev.EvType][]ev.EvCode{ev.EV_KEY: codes})
}

func newMouse() (*Virtual, error) {
	return newVirtual(virtualPrefix+" mouse", map[ev.EvType][]ev.EvCode{
		ev.EV_KEY: {
			ev.BTN_LEFT, ev.BTN_RIGHT, ev.BTN_MIDDLE, ev.BTN_SIDE, ev.BTN_EXTRA,
			ev.BTN_FORWARD, ev.BTN_BACK, ev.BTN_TASK,
		},
		ev.EV_REL: {
			ev.REL_X, ev.REL_Y, ev.REL_WHEEL, ev.REL_HWHEEL,
			ev.REL_WHEEL_HI_RES, ev.REL_HWHEEL_HI_RES,
		},
	})
}

func (v *Virtual) Forward(events []ev.InputEvent) (err error) {
	defer Catch(&err)
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.closed {
		return errClosed
	}
	for i := range events {
		TryE(v.dev.WriteOne(&events[i]))
	}
	return
}

func (v *Virtual) write(events ...ev.InputEvent) error {
	return v.Forward(append(events, ev.InputEvent{Type: ev.EV_SYN, Code: ev.SYN_REPORT}))
}

func (v *Virtual) Key(code int, value int32) error {
	c := ev.EvCode(code)
	if int(c) != code || !v.keys[c] {
		return fmt.Errorf("code %d is not supported by the virtual device", code)
	}
	return v.write(ev.InputEvent{Type: ev.EV_KEY, Code: c, Value: value})
}

func (v *Virtual) Tap(code int) (err error) {
	defer Catch(&err)
	TryE(v.Key(code, 1))
	return v.Key(code, 0)
}

func (v *Virtual) Move(dx, dy int) error {
	if dx != int(int32(dx)) || dy != int(int32(dy)) {
		return fmt.Errorf("movement %d,%d is out of range", dx, dy)
	}
	var events []ev.InputEvent
	if dx != 0 {
		events = append(events, ev.InputEvent{Type: ev.EV_REL, Code: ev.REL_X, Value: int32(dx)})
	}
	if dy != 0 {
		events = append(events, ev.InputEvent{Type: ev.EV_REL, Code: ev.REL_Y, Value: int32(dy)})
	}
	if len(events) == 0 {
		return nil
	}
	return v.write(events...)
}

func (v *Virtual) Close() (err error) {
	defer Catch(&err)
	if v == nil {
		return
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.closed {
		return
	}
	v.closed = true
	TryE(ev.DestroyDevice(v.dev))
	return v.dev.Close()
}
