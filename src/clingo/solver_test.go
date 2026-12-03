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

func TestOptionValidation(t *testing.T) {
	for _, opt := range []string{"-n0", "--models=0", "--model=0", "--stats=2", "--stat=1", "--help", "--version", "--mode=gringo", "input.lp", "--seed=1\x00", "--", "--seed 1"} {
		req := clingo.Request{Program: "a.", MaxModels: 1, Options: []string{opt}}
		if _, err := clingo.Solve(context.Background(), req); !errors.Is(err, clingo.ErrInvalidRequest) {
			t.Fatalf("option %q: %v", opt, err)
		}
	}
	for _, level := range []int{-1, 3} {
		if _, err := clingo.Solve(context.Background(), clingo.Request{Program: "a.", MaxModels: 1, StatisticsLevel: level}); !errors.Is(err, clingo.ErrInvalidRequest) {
			t.Fatalf("statistics level %d: %v", level, err)
		}
	}
}
