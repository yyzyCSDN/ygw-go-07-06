package pluginsandbox

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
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

func TestExecutorPropagatesCancellationToRunningPlugin(t *testing.T) {
	started := make(chan struct{})
	reg := Registration{
		Descriptor: Descriptor{Name: "waiter", Version: "1"},
		Factory: func() (Handler, error) {
			return HandlerFunc(func(ctx context.Context, _ []byte) ([]byte, error) {
				close(started)
				<-ctx.Done()
				return nil, ctx.Err()
			}), nil
		},
	}
	audit := &AuditLog{}
	quota := NewQuota(1)
	executor := Executor{Policy: NewPolicy(), Quota: quota, Audit: audit}
	ctx, cancel := context.WithCancel(context.Background())
	result := make(chan error, 1)
	go func() {
		_, err := executor.Execute(ctx, reg, nil)
		result <- err
	}()

	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("plugin did not start")
	}
	cancel()

	select {
	case err := <-result:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected cancellation, got %v", err)
		}
	case <-time.After(100 * time.Millisecond):
		t.Fatal("running plugin did not observe cancellation promptly")
	}
	if active := quota.Active(); active != 0 {
		t.Fatalf("quota was not released: active=%d", active)
	}
	events := audit.Snapshot()
	if len(events) != 1 || events[0].Success {
		t.Fatalf("expected one failed audit event, got %#v", events)
	}
}
