package pluginsandbox

import "sort"

// List returns a name-sorted snapshot that callers may mutate safely.
func (r *Registry) List() []Descriptor {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Descriptor, 0, len(r.items))
	for _, reg := range r.items {
		out = append(out, reg.Descriptor.Clone())
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}
