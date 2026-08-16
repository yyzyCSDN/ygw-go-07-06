package pluginsandbox

import (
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

func TestExecuteOwnsSuccessfulOutput(t *testing.T) {
	buffer := make([]byte, 16)
	handler := HandlerFunc(func(_ context.Context, input []byte) ([]byte, error) {
		copy(buffer, input)
		return buffer[:len(input)], nil
	})
	reg := Registration{
		Descriptor: Descriptor{Name: "buffered", Version: "1"},
		Factory:    func() (Handler, error) { return handler, nil },
	}
	executor := Executor{Policy: NewPolicy(), Quota: NewQuota(1)}

	first, err := executor.Execute(context.Background(), reg, []byte("first"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := executor.Execute(context.Background(), reg, []byte("other")); err != nil {
		t.Fatal(err)
	}
	if got := string(first.Output); got != "first" {
		t.Fatalf("completed result changed to %q", got)
	}
}
