package pluginsandbox

import "fmt"

type Permission string

const (
	PermissionReadConfig Permission = "read-config"
	PermissionEmitEvent  Permission = "emit-event"
)

// Policy is an immutable allow-list for one sandbox installation.
type Policy struct{ allowed map[Permission]struct{} }

func NewPolicy(permissions ...Permission) Policy {
	allowed := make(map[Permission]struct{}, len(permissions))
	for _, p := range permissions {
		allowed[p] = struct{}{}
	}
	return Policy{allowed: allowed}
}

func (p Policy) Check(d Descriptor) error {
	for _, wanted := range d.Permissions {
		if _, ok := p.allowed[wanted]; !ok {
			return fmt.Errorf("plugin %s requests %s: %w", d.Name, wanted, ErrPermissionDenied)
		}
	}
	return nil
}
