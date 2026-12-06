package state

import "slices"

const (
	KeyDown       = "key_down"
	KeyUp         = "key_up"
	KeyRepeat     = "key_repeat"
	MouseDown     = "mouse_down"
	MouseUp       = "mouse_up"
	MouseMove     = "mouse_move"
	DeviceAdded   = "device_added"
	DeviceRemoved = "device_removed"
)

var Names = []string{
	KeyDown, KeyUp, KeyRepeat,
	MouseDown, MouseUp, MouseMove,
	DeviceAdded, DeviceRemoved,
}

type Event struct {
	Name   string
	Code   int
	Key    string
	X      int
	Y      int
	Device string
	Path   string
	Kind   string
}

func Valid(name string) bool {
	return slices.Contains(Names, name)
}
