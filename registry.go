package pluginsandbox

import "sync"

// Registration joins public metadata to the private construction function.
type Registration struct {
	Descriptor Descriptor
	Factory    Factory
}

// Registry is safe for discovery while plugins are being installed.
type Registry struct {
	mu    sync.RWMutex
	items map[string]Registration
}

func NewRegistry() *Registry { return &Registry{items: make(map[string]Registration)} }

func (r *Registry) Register(d Descriptor, f Factory) error {
	if err := ValidateDescriptor(d); err != nil {
		return err
	}
	if f == nil {
		return ErrNilFactory
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.items[d.Name]; exists {
		return ErrDuplicatePlugin
	}
	r.items[d.Name] = Registration{Descriptor: d.Clone(), Factory: f}
	return nil
}

func (r *Registry) Resolve(name string) (Registration, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	reg, ok := r.items[name]
	if !ok {
		return Registration{}, ErrPluginNotFound
	}
	reg.Descriptor = reg.Descriptor.Clone()
	return reg, nil
}

func (r *Registry) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.items)
}
