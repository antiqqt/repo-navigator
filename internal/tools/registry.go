package tools

import (
	"errors"
	"fmt"
	"sync"
)

// Registry holds named Tool instances resolved at runtime wiring.
type Registry struct {
	mu    sync.RWMutex
	items map[string]Tool
}

func NewRegistry() *Registry {
	return &Registry{
		items: make(map[string]Tool),
	}
}

func (r *Registry) Register(t Tool) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	name := t.Name()
	if _, ok := r.items[name]; ok {
		return fmt.Errorf("duplicate tool: %s", name)
	}
	r.items[name] = t
	return nil
}

func (r *Registry) Get(name string) (Tool, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	t, ok := r.items[name]
	return t, ok
}

func (r *Registry) All() []Tool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Tool, 0, len(r.items))
	for _, t := range r.items {
		out = append(out, t)
	}
	return out
}

var ErrMissingTool = errors.New("tool not registered")
