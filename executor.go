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

func cloneBytes(src []byte) []byte { return append([]byte(nil), src...) }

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
		// Surface the request's cancellation so callers observe the timeout
		// instead of whatever the plugin returned once it finally noticed.
		if err := ctx.Err(); err != nil {
			return Result{}, err
		}
		return Result{}, NormalizeError(reg.Descriptor.Name, runErr)
	}
	return Result{Plugin: reg.Descriptor.Name, Output: cloneBytes(output), Duration: duration}, nil
}
