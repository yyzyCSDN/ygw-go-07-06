package pluginsandbox

// Descriptor is the stable identity and declared contract of a plugin.
type Descriptor struct {
	Name         string
	Version      string
	Dependencies []string
	Permissions  []Permission
}

// Clone keeps registry callers from sharing mutable descriptor slices.
func (d Descriptor) Clone() Descriptor {
	d.Dependencies = append([]string(nil), d.Dependencies...)
	d.Permissions = append([]Permission(nil), d.Permissions...)
	return d
}
