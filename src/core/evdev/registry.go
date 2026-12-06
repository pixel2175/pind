package evdev

import (
	"slices"
	"strings"
)

func (e *Evdev) list(kind Kind) map[string]*Device {
	if kind == Keyboard {
		return e.keyboards
	}
	return e.mice
}

func (e *Evdev) has(path string) bool {
	e.mu.RLock()
	defer e.mu.RUnlock()
	_, kbd := e.keyboards[path]
	_, mouse := e.mice[path]
	return kbd || mouse
}

func (e *Evdev) register(d *Device) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.list(d.Kind)[d.Path] = d
}

func (e *Evdev) take(path string, only *Device) *Device {
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, list := range []map[string]*Device{e.keyboards, e.mice} {
		d, ok := list[path]
		if !ok || (only != nil && d != only) {
			continue
		}
		delete(list, path)
		return d
	}
	return nil
}

func (e *Evdev) paths() []string {
	e.mu.RLock()
	defer e.mu.RUnlock()
	out := make([]string, 0, len(e.keyboards)+len(e.mice))
	for _, list := range []map[string]*Device{e.keyboards, e.mice} {
		for path := range list {
			out = append(out, path)
		}
	}
	return out
}

func (e *Evdev) snapshot(kind Kind) []Info {
	e.mu.RLock()
	defer e.mu.RUnlock()
	out := make([]Info, 0, len(e.list(kind)))
	for _, d := range e.list(kind) {
		out = append(out, d.Info)
	}
	slices.SortFunc(out, func(a, b Info) int { return strings.Compare(a.Path, b.Path) })
	return out
}

func (e *Evdev) Keyboards() []Info { return e.snapshot(Keyboard) }

func (e *Evdev) Mice() []Info { return e.snapshot(Mouse) }
