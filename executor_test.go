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

// TestExecutorNilHandlerReturnsCreationError covers the abnormal factory that
// returns a nil handler with no error. The executor must surface this as an
// explicit creation failure (ErrNilHandler) instead of panicking on Run, and
// the invocation slot must still be released so later calls are admitted.
func TestExecutorNilHandlerReturnsCreationError(t *testing.T) {
	r := NewRegistry()
	if err := r.Register(Descriptor{Name: "ghost", Version: "1"}, func() (Handler, error) { return nil, nil }); err != nil {
		t.Fatal(err)
	}
	if err := r.Register(Descriptor{Name: "echo", Version: "1"}, func() (Handler, error) {
		return HandlerFunc(func(_ context.Context, in []byte) ([]byte, error) { return []byte(string(in)), nil }), nil
	}); err != nil {
		t.Fatal(err)
	}
	quota := NewQuota(1)
	exec := Executor{Policy: NewPolicy(), Quota: quota, Audit: &AuditLog{}}

	ghost, err := r.Resolve("ghost")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := exec.Execute(context.Background(), ghost, []byte("payload")); !errors.Is(err, ErrNilHandler) {
		t.Fatalf("expected ErrNilHandler, got %v", err)
	}
	if quota.Active() != 0 {
		t.Fatalf("quota not released after nil handler: %d", quota.Active())
	}

	// The freed slot must admit a normal invocation afterwards.
	echo, err := r.Resolve("echo")
	if err != nil {
		t.Fatal(err)
	}
	res, err := exec.Execute(context.Background(), echo, []byte("payload"))
	if err != nil {
		t.Fatalf("normal execution failed after nil handler: %v", err)
	}
	if string(res.Output) != "payload" {
		t.Fatalf("unexpected output %q", res.Output)
	}
	if quota.Active() != 0 {
		t.Fatalf("quota not released after normal run: %d", quota.Active())
	}
}

// TestExecutorNormalFactoryRunsAndReleasesQuota covers the normal factory
// path: execution returns the handler output, an audit event is recorded, and
// the quota slot is released once the call completes.
func TestExecutorNormalFactoryRunsAndReleasesQuota(t *testing.T) {
	r := NewRegistry()
	if err := r.Register(Descriptor{Name: "echo", Version: "1"}, func() (Handler, error) {
		return HandlerFunc(func(_ context.Context, in []byte) ([]byte, error) { return []byte(string(in)), nil }), nil
	}); err != nil {
		t.Fatal(err)
	}
	quota := NewQuota(1)
	audit := &AuditLog{}
	exec := Executor{Policy: NewPolicy(), Quota: quota, Audit: audit}

	echo, err := r.Resolve("echo")
	if err != nil {
		t.Fatal(err)
	}
	res, err := exec.Execute(context.Background(), echo, []byte("payload"))
	if err != nil {
		t.Fatal(err)
	}
	if string(res.Output) != "payload" {
		t.Fatalf("unexpected output %q", res.Output)
	}
	if quota.Active() != 0 {
		t.Fatalf("quota not released after run: %d", quota.Active())
	}
	events := audit.Snapshot()
	if len(events) != 1 || !events[0].Success || events[0].Plugin != "echo" {
		t.Fatalf("unexpected audit events: %#v", events)
	}
}
