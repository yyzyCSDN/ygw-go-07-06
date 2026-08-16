# Plugin execution sandbox

This self-contained Go service registers trusted plugins, checks manifests and
permissions, resolves dependencies, enforces invocation quotas, executes work
with caller cancellation, and records audit events. Run the example with:

```sh
go run ./cmd/plugin-demo
```
