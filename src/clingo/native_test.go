//go:build clingo && cgo

package clingo_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/orchestrate-devbox/clingo-go/src/clingo"
)

func TestNativeSatisfiability(t *testing.T) {
	r, err := clingo.Solve(context.Background(), clingo.Request{Program: "1 {a;b} 1. #show a/0. #show b/0.", MaxModels: 3})
	if err != nil {
		t.Fatal(err)
	}
	if r.Status != clingo.Satisfiable || !r.Exhausted || len(r.Models) != 2 {
		t.Fatalf("unexpected result: %+v", r)
	}
	seen := map[string]bool{}
	for _, m := range r.Models {
		if len(m.Symbols) != 1 {
			t.Fatalf("invalid model: %+v", m)
		}
		seen[m.Symbols[0]] = true
	}
	if !seen["a"] || !seen["b"] {
		t.Fatalf("missing models: %v", seen)
	}
}

func TestNativeUnsatisfiable(t *testing.T) {
	r, err := clingo.Solve(context.Background(), clingo.Request{Program: "a. :- a.", MaxModels: 1})
	if err != nil {
		t.Fatal(err)
	}
	if r.Status != clingo.Unsatisfiable || !r.Exhausted || len(r.Models) != 0 {
		t.Fatalf("unexpected result: %+v", r)
	}
}
func TestNativeModelCap(t *testing.T) {
	r, err := clingo.Solve(context.Background(), clingo.Request{Program: "{a;b;c}.", MaxModels: 2})
	if err != nil {
		t.Fatal(err)
	}
	if r.Status != clingo.Satisfiable || r.Exhausted || len(r.Models) != 2 {
		t.Fatalf("unexpected result: %+v", r)
	}
}
func TestNativeInvalidProgram(t *testing.T) {
	if _, err := clingo.Solve(context.Background(), clingo.Request{Program: "broken(.", MaxModels: 1}); err == nil {
		t.Fatal("invalid program accepted")
	}
}
func TestNativeEmptyShownModel(t *testing.T) {
	r, err := clingo.Solve(context.Background(), clingo.Request{Program: "a. #show.", MaxModels: 2})
	if err != nil {
		t.Fatal(err)
	}
	if r.Status != clingo.Satisfiable || len(r.Models) != 1 || len(r.Models[0].Symbols) != 0 {
		t.Fatalf("unexpected result: %+v", r)
	}
}
func TestDomainIndependence(t *testing.T) {
	for _, tc := range []struct {
		domain string
		want   int
	}{
		{"computers", 3},
		{"sweet-shop", 3},
	} {
		t.Run(tc.domain, func(t *testing.T) {
			var program strings.Builder
			for _, name := range []string{"catalog.lp", "rules.lp", "request.lp"} {
				b, err := os.ReadFile(filepath.Join("..", "..", "examples", tc.domain, name))
				if err != nil {
					t.Fatal(err)
				}
				program.Write(b)
				program.WriteByte('\n')
			}
			r, err := clingo.Solve(context.Background(), clingo.Request{Program: program.String(), MaxModels: 10})
			if err != nil {
				t.Fatal(err)
			}
			if r.Status != clingo.Satisfiable || !r.Exhausted || len(r.Models) != tc.want {
				t.Fatalf("unexpected result: %+v", r)
			}
		})
	}
}
func TestNativeConcurrentControls(t *testing.T) {
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r, err := clingo.Solve(context.Background(), clingo.Request{Program: "a. #show a/0.", MaxModels: 1})
			if err != nil || r.Status != clingo.Satisfiable || len(r.Models) != 1 {
				t.Errorf("unexpected concurrent result: %+v, %v", r, err)
			}
		}()
	}
	wg.Wait()
}
