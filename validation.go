package pluginsandbox

import (
	"encoding/json"
	"fmt"
	"strings"
)

func ParseManifest(data []byte) (Descriptor, error) {
	var d Descriptor
	if err := json.Unmarshal(data, &d); err != nil {
		return Descriptor{}, fmt.Errorf("decode plugin manifest: %w", err)
	}
	if err := ValidateDescriptor(d); err != nil {
		return Descriptor{}, err
	}
	return d, nil
}

// ValidateDescriptor rejects identities that cannot safely enter the catalog.
func ValidateDescriptor(d Descriptor) error {
	if strings.TrimSpace(d.Name) == "" {
		return fmt.Errorf("%w: plugin name is empty", ErrInvalidPlugin)
	}
	if strings.TrimSpace(d.Version) == "" {
		return fmt.Errorf("%w: plugin %q has no version", ErrInvalidPlugin, d.Name)
	}
	for _, dep := range d.Dependencies {
		if dep == "" || dep == d.Name {
			return fmt.Errorf("%w: invalid dependency %q", ErrInvalidPlugin, dep)
		}
	}
	return nil
}
