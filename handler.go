package pluginsandbox

import "context"

// Handler performs one isolated plugin invocation.
type Handler interface {
	Run(context.Context, []byte) ([]byte, error)
}

// Factory creates invocation-local plugin state.
type Factory func() (Handler, error)

// HandlerFunc adapts a function to Handler.
type HandlerFunc func(context.Context, []byte) ([]byte, error)

func (f HandlerFunc) Run(ctx context.Context, input []byte) ([]byte, error) {
	return f(ctx, input)
}
