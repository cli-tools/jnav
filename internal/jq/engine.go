package jq

import "context"

// Engine evaluates jq expressions against one JSON input.
type Engine interface {
	Eval(ctx context.Context, expr string, input []byte) ([][]byte, error)
}
