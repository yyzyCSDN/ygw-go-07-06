package pluginsandbox

import "context"

type Sandbox struct {
	Registry *Registry
	Executor Executor
}

func (s Sandbox) Run(ctx context.Context, plugin string, input []byte) (Result, error) {
	plan, err := Plan(s.Registry, plugin)
	if err != nil {
		return Result{}, err
	}
	var result Result
	for _, reg := range plan {
		result, err = s.Executor.Execute(ctx, reg, input)
		if err != nil {
			return Result{}, err
		}
		input = result.Output
	}
	return result, nil
}
