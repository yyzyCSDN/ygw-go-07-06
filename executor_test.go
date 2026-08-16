package pluginsandbox

import (
	"context"
	"errors"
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

func TestExecutorRejectsNilHandlerAndReleasesQuota(t *testing.T) {
	quota := NewQuota(1)
	executor := Executor{Policy: NewPolicy(), Quota: quota}
	reg := Registration{
		Descriptor: Descriptor{Name: "empty-loader", Version: "1"},
		Factory:    func() (Handler, error) { return nil, nil },
	}

	_, err := executor.Execute(context.Background(), reg, []byte("payload"))
	if !errors.Is(err, ErrNilHandler) {
		t.Fatalf("expected nil-handler classification, got %v", err)
	}
	if active := quota.Active(); active != 0 {
		t.Fatalf("quota was not released: active=%d", active)
	}
}
