package main

import (
	"context"
	"fmt"
	"strings"

	sandbox "example.com/ygw-go-07-06"
)

func main() {
	registry := sandbox.NewRegistry()
	_ = registry.Register(sandbox.Descriptor{Name: "uppercase", Version: "1.0.0"}, func() (sandbox.Handler, error) {
		return sandbox.HandlerFunc(func(_ context.Context, input []byte) ([]byte, error) {
			return []byte(strings.ToUpper(string(input))), nil
		}), nil
	})
	audit := &sandbox.AuditLog{}
	runner := sandbox.Sandbox{Registry: registry, Executor: sandbox.Executor{Policy: sandbox.NewPolicy(), Quota: sandbox.NewQuota(2), Audit: audit}}
	result, err := runner.Run(context.Background(), "uppercase", []byte("plugin ready"))
	if err != nil {
		panic(err)
	}
	fmt.Printf("%s (%d audit event)\n", result.Output, len(audit.Snapshot()))
}
