package evdev

import (
	"errors"
	"os"
	"slices"
	"strings"
	"sync"

	ev "github.com/holoplot/go-evdev"
	. "github.com/pixel2175/errs"
	"pind/src/utils/log"
)

type Kind string

const (
	Keyboard Kind = "keyboard"
	Mouse    Kind = "mouse"
)

var errClosed = errors.New("device closed")

type Info struct {
	Name string
	Path string
}

type Device struct {
	Info
	Kind    Kind
	dev     *ev.InputDevice
	dx      int
	dy      int
	grabbed bool
	frame   []ev.InputEvent

	mu     sync.Mutex
	closed bool
}

func classify(keys, rels []ev.EvCode) Kind {
	switch {
	case slices.Contains(keys, ev.KEY_A) &&
		slices.Contains(keys, ev.KEY_ENTER) &&
		slices.Contains(keys, ev.KEY_SPACE):
		return Keyboard
	case slices.Contains(rels, ev.REL_X) &&
		slices.Contains(rels, ev.REL_Y) &&
		slices.Contains(keys, ev.BTN_LEFT):
		return Mouse
	}
	return ""
}

func open(path string) (d *Device, err error) {
	defer Catch(&err)
	dev := TryV(ev.OpenWithFlags(path, os.O_RDONLY))
	defer func() {
		if d != nil {
			return
		}
		if cerr := dev.Close(); cerr != nil {
			log.Warn("close %s: %v", path, cerr)
		}
	}()

	name := TryV(dev.Name())
	if strings.HasPrefix(name, virtualPrefix) {
		return
	}

	kind := classify(dev.CapableEvents(ev.EV_KEY), dev.CapableEvents(ev.EV_REL))
	if kind == "" {
		return
	}
	return &Device{Info: Info{Name: name, Path: path}, Kind: kind, dev: dev}, nil
}

func (d *Device) with(fn func(*ev.InputDevice) error) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.closed {
		return errClosed
	}
	return fn(d.dev)
}

func (d *Device) close() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.closed {
		return nil
	}
	d.closed = true
	return d.dev.Close()
}
