//go:build clingo && cgo

package clingo_test

import (
	"context"
	"errors"
	"testing"

	"github.com/orchestrate-devbox/clingo-go/src/clingo"
)

func TestNativeTypedSymbols(t *testing.T) {
	program := `-f(0,"",g(-2),(1,"x"),#inf,#sup). #show -f/6.`
	result, err := clingo.Solve(context.Background(), clingo.Request{Program: program, MaxModels: 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Models) != 1 || len(result.Models[0].TypedSymbols) != 1 {
		t.Fatalf("unexpected result: %+v", result)
	}
	symbol := result.Models[0].TypedSymbols[0]
	if symbol.Type != clingo.SymbolFunction || symbol.Name != "f" || symbol.Positive || len(symbol.Arguments) != 6 {
		t.Fatalf("unexpected symbol: %+v", symbol)
	}
	args := symbol.Arguments
	if args[0].Type != clingo.SymbolNumber || args[0].Number != 0 ||
		args[1].Type != clingo.SymbolString || args[1].String != "" ||
		args[2].Type != clingo.SymbolFunction || args[2].Name != "g" || !args[2].Positive || len(args[2].Arguments) != 1 || args[2].Arguments[0].Number != -2 ||
		args[3].Type != clingo.SymbolFunction || args[3].Name != "" || len(args[3].Arguments) != 2 ||
		args[4].Type != clingo.SymbolInfimum || args[5].Type != clingo.SymbolSupremum {
		t.Fatalf("unexpected arguments: %+v", args)
	}
}

func TestNativeSolverOptions(t *testing.T) {
	req := clingo.Request{Program: "{a;b;c}.", MaxModels: 2, Options: []string{"--seed=42", "--rand-freq=0.5"}}
	result, err := clingo.Solve(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Models) != 2 || result.Exhausted {
		t.Fatalf("unexpected result: %+v", result)
	}
	req.Options = []string{"--not-a-real-clingo-option"}
	if _, err := clingo.Solve(context.Background(), req); err == nil {
		t.Fatal("unknown native option accepted")
	}
}

func TestNativeOptimization(t *testing.T) {
	result, err := clingo.Solve(context.Background(), clingo.Request{
		Program:   "1 { pick(1); pick(2) } 1. #minimize { X@1 : pick(X) }. #show pick/1.",
		MaxModels: 10, Options: []string{"--opt-mode=optN"},
	})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, model := range result.Models {
		if model.OptimalityProven {
			if len(model.Cost) != 1 || model.Cost[0] != 1 || len(model.Symbols) != 1 || model.Symbols[0] != "pick(1)" {
				t.Fatalf("unexpected optimum: %+v", model)
			}
			found = true
		}
	}
	if !found {
		t.Fatalf("no proven optimum: %+v", result)
	}
}

func TestNativeStatistics(t *testing.T) {
	for _, level := range []int{1, 2} {
		result, err := clingo.Solve(context.Background(), clingo.Request{Program: "a.", MaxModels: 2, StatisticsLevel: level})
		if err != nil {
			t.Fatal(err)
		}
		summary, ok := result.Statistics["summary"].(map[string]any)
		if !ok {
			t.Fatalf("missing statistics summary: %+v", result.Statistics)
		}
		times, ok := summary["times"].(map[string]any)
		if !ok {
			t.Fatalf("missing times: %+v", summary)
		}
		if total, ok := times["total"].(float64); !ok || total < 0 {
			t.Fatalf("invalid time: %+v", times)
		}
	}
}

// Cancel at the first polling check after the native solve handle resumes.
// Using a controlled context avoids a timing-dependent hard solver problem.
type cancelOnPoll struct {
	context.Context
	cancel context.CancelFunc
	checks int
}

func (c *cancelOnPoll) Err() error {
	c.checks++
	if c.checks == 5 {
		c.cancel()
	}
	return c.Context.Err()
}

func TestNativeCancellationDuringSolve(t *testing.T) {
	base, cancel := context.WithCancel(context.Background())
	defer cancel()
	ctx := &cancelOnPoll{Context: base, cancel: cancel}
	if _, err := clingo.Solve(ctx, clingo.Request{Program: "{a;b;c}.", MaxModels: 8}); !errors.Is(err, context.Canceled) {
		t.Fatalf("want cancellation, got %v", err)
	}
	result, err := clingo.Solve(context.Background(), clingo.Request{Program: "a.", MaxModels: 2})
	if err != nil || result.Status != clingo.Satisfiable {
		t.Fatalf("solve after cancellation: %+v, %v", result, err)
	}
}

func TestNativeOptimizationRespectsModelCap(t *testing.T) {
	for _, level := range []int{0, 2} {
		result, err := clingo.Solve(context.Background(), clingo.Request{
			Program:   "1 { pick(1); pick(2); pick(3) } 1. #minimize { X@1 : pick(X) }. #show pick/1.",
			MaxModels: 1, Options: []string{"--opt-mode=optN"}, StatisticsLevel: level,
		})
		if err != nil {
			t.Fatal(err)
		}
		if result.Status != clingo.Satisfiable || result.Exhausted || len(result.Models) != 1 {
			t.Fatalf("unexpected capped optimization: %+v", result)
		}
		if level > 0 && len(result.Statistics) == 0 {
			t.Fatal("missing statistics")
		}
	}
}
