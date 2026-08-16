package pluginsandbox

import (
	"context"
	"time"
)

type Result struct {
	Plugin   string
	Output   []byte
	Duration time.Duration
}

// cloneBytes returns an independent copy of src so the sandbox never shares
// mutable backing storage with a handler; a nil src stays nil.
func cloneBytes(src []byte) []byte {
	if src == nil {
		return nil
	}
	out := make([]byte, len(src))
	copy(out, src)
	return out
}

type Executor struct {
	Policy Policy
	Quota  *Quota
	Audit  *AuditLog
}

func (e Executor) Execute(ctx context.Context, reg Registration, input []byte) (Result, error) {
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	if err := e.Policy.Check(reg.Descriptor); err != nil {
		return Result{}, err
	}
	if err := e.Quota.Acquire(); err != nil {
		return Result{}, err
	}
	defer e.Quota.Release()
	handler, err := reg.Factory()
	if err != nil {
		return Result{}, NormalizeError(reg.Descriptor.Name, err)
	}
	if handler == nil {
		return Result{}, NormalizeError(reg.Descriptor.Name, ErrNilHandler)
	}
	started := time.Now()
	output, runErr := handler.Run(ctx, cloneBytes(input))
	duration := time.Since(started)
	if e.Audit != nil {
		e.Audit.Append(AuditEvent{Plugin: reg.Descriptor.Name, Success: runErr == nil, At: time.Now(), Duration: duration})
	}
	if runErr != nil {
		return Result{}, NormalizeError(reg.Descriptor.Name, runErr)
	}
	// Clone the output so a handler that reuses an internal buffer cannot
	// mutate results already handed to the caller on a later invocation.
	return Result{Plugin: reg.Descriptor.Name, Output: cloneBytes(output), Duration: duration}, nil
}
