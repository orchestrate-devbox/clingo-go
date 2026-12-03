package clingo_test

import (
	"context"
	"errors"
	"testing"

	"github.com/orchestrate-devbox/clingo-go/src/clingo"
)

func TestInputContract(t *testing.T) {
	for _, req := range []clingo.Request{
		{Program: "", MaxModels: 1},
		{Program: "a.\x00", MaxModels: 1},
		{Program: "a.", MaxModels: 0},
		{Program: "a.", MaxModels: -1},
	} {
		if _, err := clingo.Solve(context.Background(), req); !errors.Is(err, clingo.ErrInvalidRequest) {
			t.Fatalf("want invalid request, got %v", err)
		}
	}
}
func TestCancelledBeforeSolve(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := clingo.Solve(ctx, clingo.Request{Program: "a.", MaxModels: 1}); !errors.Is(err, context.Canceled) {
		t.Fatalf("want canceled, got %v", err)
	}
}
