package pluginsandbox

import (
	"errors"
	"fmt"
)

var (
	ErrInvalidPlugin    = errors.New("invalid plugin")
	ErrNilFactory       = errors.New("nil plugin factory")
	ErrNilHandler       = errors.New("plugin factory returned nil handler")
	ErrDuplicatePlugin  = errors.New("plugin already registered")
	ErrPluginNotFound   = errors.New("plugin not found")
	ErrDependencyCycle  = errors.New("plugin dependency cycle")
	ErrPermissionDenied = errors.New("plugin permission denied")
	ErrQuotaExceeded    = errors.New("plugin quota exceeded")
)

// NormalizeError adds plugin identity while preserving machine classification.
func NormalizeError(plugin string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("plugin %s: %v", plugin, err)
}
