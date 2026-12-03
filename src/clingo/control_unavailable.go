//go:build !clingo || !cgo

package clingo

func newBackend(ControlOptions) (controlBackend, error) { return nil, ErrUnavailable }
