package pluginsandbox

import "fmt"

// Plan resolves dependencies before the requested plugin.
func Plan(registry *Registry, root string) ([]Registration, error) {
	seen := make(map[string]bool)
	visiting := make(map[string]bool)
	var out []Registration
	var visit func(string) error
	visit = func(name string) error {
		if visiting[name] {
			return fmt.Errorf("%w: %s", ErrDependencyCycle, name)
		}
		if seen[name] {
			return nil
		}
		reg, err := registry.Resolve(name)
		if err != nil {
			return NormalizeError(name, err)
		}
		visiting[name] = true
		for _, dep := range reg.Descriptor.Dependencies {
			if err := visit(dep); err != nil {
				return err
			}
		}
		delete(visiting, name)
		seen[name] = true
		out = append(out, reg)
		return nil
	}
	if err := visit(root); err != nil {
		return nil, err
	}
	return out, nil
}
