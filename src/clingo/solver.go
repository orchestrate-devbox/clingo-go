// Package clingo exposes a small domain-independent constraint solver API.
package clingo

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

var ErrInvalidRequest = errors.New("invalid solve request")
var ErrUnavailable = errors.New("native Clingo unavailable")

type Status string

const (
	Satisfiable   Status = "satisfiable"
	Unsatisfiable Status = "unsatisfiable"
	Unknown       Status = "unknown"
)

type Request struct {
	Program   string
	MaxModels int
}

type Model struct {
	Symbols []string `json:"symbols"`
}

type Result struct {
	Status    Status  `json:"status"`
	Models    []Model `json:"models"`
	Exhausted bool    `json:"exhausted"`
}

func Solve(ctx context.Context, req Request) (Result, error) {
	if ctx == nil {
		return Result{}, fmt.Errorf("%w: nil context", ErrInvalidRequest)
	}
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	if strings.TrimSpace(req.Program) == "" || strings.ContainsRune(req.Program, 0) || req.MaxModels < 1 {
		return Result{}, fmt.Errorf("%w: nonempty NUL-free program and positive model cap required", ErrInvalidRequest)
	}
	return solveNative(ctx, req)
}
