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

// TestExecutePropagatesCancellationToRunningPlugin guards the running-plugin
// cancellation path: the request context must reach the handler so a blocking
// plugin ends promptly, and the caller must observe the cancellation error
// rather than the plugin's own result. Audit and quota stay consistent.
func TestExecutePropagatesCancellationToRunningPlugin(t *testing.T) {
	// The handler blocks until the request context is cancelled. Its own
	// completion channel never closes, so a prompt return can only happen if
	// the cancellation signal reached the running handler.
	started := make(chan struct{})
	ownComplete := make(chan struct{})
	t.Cleanup(func() { close(ownComplete) })

	factory := func() (Handler, error) {
		return HandlerFunc(func(ctx context.Context, in []byte) ([]byte, error) {
			close(started)
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-ownComplete:
				return []byte("own-result"), nil
			}
		}), nil
	}
	reg := Registration{Descriptor: Descriptor{Name: "slow", Version: "1"}, Factory: factory}

	audit := &AuditLog{}
	quota := NewQuota(1)
	exec := Executor{Policy: NewPolicy(), Quota: quota, Audit: audit}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	type execResult struct {
		res Result
		err error
	}
	done := make(chan execResult, 1)
	go func() {
		res, err := exec.Execute(ctx, reg, []byte("payload"))
		done <- execResult{res, err}
	}()

	// Wait until the handler is confirmed to be blocking, then cancel.
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("handler never started blocking")
	}
	cancel()

	select {
	case r := <-done:
		if r.err == nil {
			t.Fatal("expected cancellation error, got nil")
		}
		if !errors.Is(r.err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", r.err)
		}
		if r.res.Plugin != "" || r.res.Output != nil {
			t.Fatalf("expected empty result on cancellation, got %#v", r.res)
		}
	case <-time.After(time.Second):
		t.Fatal("Execute did not return promptly after cancellation")
	}

	// Audit must record the cancelled run as a failure; the quota slot must be
	// released.
	snap := audit.Snapshot()
	if len(snap) != 1 {
		t.Fatalf("expected one audit event, got %d", len(snap))
	}
	if snap[0].Plugin != "slow" || snap[0].Success {
		t.Fatalf("unexpected audit event: %#v", snap[0])
	}
	if active := quota.Active(); active != 0 {
		t.Fatalf("quota slot not released, active=%d", active)
	}
}
