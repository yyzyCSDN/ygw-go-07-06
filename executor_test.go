package pluginsandbox

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestSandboxRunsDependenciesAndRecordsAudit(t *testing.T) {
	r := NewRegistry()
	factory := func(prefix string) Factory {
		return func() (Handler, error) {
			return HandlerFunc(func(_ context.Context, in []byte) ([]byte, error) { return []byte(prefix + string(in)), nil }), nil
		}
	}
	if err := r.Register(Descriptor{Name: "decode", Version: "1"}, factory("decoded:")); err != nil {
		t.Fatal(err)
	}
	if err := r.Register(Descriptor{Name: "inspect", Version: "1", Dependencies: []string{"decode"}}, factory("checked:")); err != nil {
		t.Fatal(err)
	}
	audit := &AuditLog{}
	s := Sandbox{Registry: r, Executor: Executor{Policy: NewPolicy(), Quota: NewQuota(2), Audit: audit}}
	result, err := s.Run(context.Background(), "inspect", []byte("payload"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(result.Output), "decoded:payload") {
		t.Fatalf("unexpected output %q", result.Output)
	}
	if len(audit.Snapshot()) != 2 {
		t.Fatalf("expected two audit events")
	}
}

// TestExecutorClonesOutputFromReusedBuffer is a regression test for plugins
// that reuse their own output buffer across invocations to avoid allocations.
// Each successful result must own independent bytes, so a later call cannot
// silently overwrite content already handed to the caller.
func TestExecutorClonesOutputFromReusedBuffer(t *testing.T) {
	var shared []byte // backing storage the plugin reuses on every call
	factory := func() (Handler, error) {
		return HandlerFunc(func(_ context.Context, in []byte) ([]byte, error) {
			shared = shared[:0]
			shared = append(shared, "out:"...)
			shared = append(shared, in...)
			return shared, nil
		}), nil
	}
	reg := Registration{Descriptor: Descriptor{Name: "reuse", Version: "1"}, Factory: factory}
	ex := Executor{Policy: NewPolicy(), Quota: NewQuota(1)}

	first, err := ex.Execute(context.Background(), reg, []byte("a"))
	if err != nil {
		t.Fatalf("first execute: %v", err)
	}
	second, err := ex.Execute(context.Background(), reg, []byte("bb"))
	if err != nil {
		t.Fatalf("second execute: %v", err)
	}

	if got := string(first.Output); got != "out:a" {
		t.Fatalf("first result mutated by later call: want %q, got %q", "out:a", got)
	}
	if got := string(second.Output); got != "out:bb" {
		t.Fatalf("second result unexpected: want %q, got %q", "out:bb", got)
	}
	// The two results must not share the plugin's reused backing storage.
	if len(first.Output) > 0 && len(second.Output) > 0 && &first.Output[0] == &second.Output[0] {
		t.Fatal("results share backing storage with the reused buffer")
	}
}

// TestExecutorPreservesEmptyOutput locks in normal empty-output behavior:
// both nil and empty []byte returned by a handler survive as empty output
// without being treated as a failure or silently growing.
func TestExecutorPreservesEmptyOutput(t *testing.T) {
	for name, out := range map[string][]byte{"nil": nil, "empty": {}} {
		reg := Registration{
			Descriptor: Descriptor{Name: "echo", Version: "1"},
			Factory: func() (Handler, error) {
				captured := out
				return HandlerFunc(func(_ context.Context, _ []byte) ([]byte, error) { return captured, nil }), nil
			},
		}
		ex := Executor{Policy: NewPolicy(), Quota: NewQuota(1)}
		result, err := ex.Execute(context.Background(), reg, []byte("input"))
		if err != nil {
			t.Fatalf("%s: unexpected error %v", name, err)
		}
		if len(result.Output) != 0 {
			t.Fatalf("%s: expected empty output, got %q", name, result.Output)
		}
		if !bytes.Equal(result.Output, nil) {
			t.Fatalf("%s: empty output should equal nil, got %q", name, result.Output)
		}
	}
}
