package state

import (
	"errors"
	"sync"

	glua "github.com/pixel2175/gopher-lua"
)

const QueueSize = 4096

var ErrQueueFull = errors.New("event queue full")

type Lua struct {
	Context *glua.LState
	Mu      sync.Mutex
}

type State struct {
	Script string
	Events chan Event
	Done   chan struct{}
	Lua    Lua

	mu    sync.RWMutex
	hooks map[string][]*glua.LFunction
	once  sync.Once
}

func InitGlobals() *State {
	return &State{
		Events: make(chan Event, QueueSize),
		Done:   make(chan struct{}),
		hooks:  make(map[string][]*glua.LFunction),
	}
}

func (s *State) AddHook(name string, fn *glua.LFunction) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.hooks[name] = append(s.hooks[name], fn)
}

func (s *State) Hooks(name string) []*glua.LFunction {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]*glua.LFunction(nil), s.hooks[name]...)
}

func (s *State) Emit(e Event) error {
	select {
	case s.Events <- e:
		return nil
	default:
		return ErrQueueFull
	}
}

func (s *State) Stop() {
	s.once.Do(func() { close(s.Done) })
}
