//go:build !clingo || !cgo

package clingo_test

import (
	"errors"
	"github.com/orchestrate-devbox/clingo-go/src/clingo"
	"testing"
)

func TestControlUnavailable(t *testing.T) {
	c, err := clingo.NewControl(clingo.ControlOptions{})
	if c != nil || !errors.Is(err, clingo.ErrUnavailable) {
		t.Fatalf("%v %v", c, err)
	}
}
