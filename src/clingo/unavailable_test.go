//go:build !clingo || !cgo

package clingo_test

import (
	"context"
	"errors"
	"testing"

	"github.com/orchestrate-devbox/clingo-go/src/clingo"
)

func TestNoSilentFallback(t *testing.T) {
	if _, err := clingo.Solve(context.Background(), clingo.Request{Program: "a.", MaxModels: 1}); !errors.Is(err, clingo.ErrUnavailable) {
		t.Fatalf("want native unavailable, got %v", err)
	}
}
