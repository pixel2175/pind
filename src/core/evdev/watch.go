package evdev

import (
	"bytes"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	. "github.com/pixel2175/errs"
	"pind/src/utils/log"
)

const (
	inotifyMask = syscall.IN_CREATE | syscall.IN_DELETE | syscall.IN_ATTRIB
	headerSize  = syscall.SizeofInotifyEvent
)

func newWatcher(path string) (f *os.File, err error) {
	defer Catch(&err)
	fd := TryV(syscall.InotifyInit1(syscall.IN_CLOEXEC | syscall.IN_NONBLOCK))
	f = os.NewFile(uintptr(fd), "inotify")
	ok := false
	defer func() {
		if ok {
			return
		}
		if cerr := f.Close(); cerr != nil {
			log.Warn("close inotify: %v", cerr)
		}
	}()
	TryV(syscall.InotifyAddWatch(fd, path, inotifyMask))
	ok = true
	return
}

func (e *Evdev) listen(f *os.File) {
	buf := make([]byte, 4096)
	for {
		n, err := f.Read(buf)
		if err != nil {
			if !errors.Is(err, os.ErrClosed) {
				log.Warn("watch: %v", err)
			}
			return
		}
		for off := 0; off+headerSize <= n; {
			mask := binary.NativeEndian.Uint32(buf[off+4:])
			size := int(binary.NativeEndian.Uint32(buf[off+12:]))
			end := off + headerSize + size
			if end > n {
				break
			}
			name := string(bytes.TrimRight(buf[off+headerSize:end], "\x00"))
			e.handle(mask, name)
			off = end
		}
	}
}

func (e *Evdev) handle(mask uint32, name string) {
	if !strings.HasPrefix(name, "event") {
		return
	}
	path := filepath.Join(dir, name)
	switch {
	case mask&syscall.IN_DELETE != 0:
		e.remove(path, nil)
	case mask&(syscall.IN_CREATE|syscall.IN_ATTRIB) != 0:
		e.attach(path)
	}
}

func (e *Evdev) attach(path string) {
	switch err := e.add(path); {
	case err == nil:
	case vanished(err):
	case errors.Is(err, os.ErrPermission):
	default:
		log.Warn("add %s: %v", path, err)
	}
}
