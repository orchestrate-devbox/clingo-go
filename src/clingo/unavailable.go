//go:build !clingo || !cgo

package clingo

import (
	"context"
	"fmt"
)

func solveNative(_ context.Context, _ Request) (Result, error) {
	return Result{}, fmt.Errorf("%w: build with CGO_ENABLED=1 and -tags clingo against libclingo", ErrUnavailable)
}
