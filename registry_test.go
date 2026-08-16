package pluginsandbox

import (
	"context"
	"testing"
)

func TestRegistryReturnsDetachedSortedDescriptors(t *testing.T) {
	r := NewRegistry()
	f := func() (Handler, error) {
		return HandlerFunc(func(context.Context, []byte) ([]byte, error) { return nil, nil }), nil
	}
	for _, d := range []Descriptor{{Name: "zip", Version: "1"}, {Name: "alpha", Version: "1", Dependencies: []string{"zip"}}} {
		if err := r.Register(d, f); err != nil {
			t.Fatal(err)
		}
	}
	got := r.List()
	if len(got) != 2 || got[0].Name != "alpha" {
		t.Fatalf("unexpected catalog: %#v", got)
	}
	got[0].Dependencies[0] = "changed"
	again, _ := r.Resolve("alpha")
	if again.Descriptor.Dependencies[0] != "zip" {
		t.Fatal("registry metadata was mutated by caller")
	}
}
