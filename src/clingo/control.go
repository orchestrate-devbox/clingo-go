package clingo

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"sync"
)

var ErrClosed = errors.New("clingo control closed")
var ErrUnknownAtom = errors.New("unknown symbolic atom")
var ErrNotExternal = errors.New("symbolic atom is not external")

type ControlOptions struct {
	Options         []string
	StatisticsLevel int
}
type Part struct {
	Name       string
	Parameters []Symbol
}
type TruthValue int

const (
	Free TruthValue = iota
	True
	False
)

type Assumption struct {
	Symbol   Symbol
	Positive bool
}
type SolveOptions struct {
	MaxModels   int
	Assumptions []Assumption
}
type SymbolicAtom struct {
	Symbol   Symbol
	Fact     bool
	External bool
}

// Atom constructs a positive function/constant symbol. Native calls validate it.
func Atom(name string, args ...Symbol) Symbol {
	return Symbol{Type: SymbolFunction, Name: name, Positive: true, Arguments: args}
}

// Number constructs an integer symbol.
func Number(n int32) Symbol { return Symbol{Type: SymbolNumber, Number: n} }

// String constructs a quoted ASP string symbol.
func String(s string) Symbol { return Symbol{Type: SymbolString, String: s} }

type controlBackend interface {
	add(string, []string, string) error
	ground([]Part) error
	solve(context.Context, SolveOptions) (Result, error)
	assign(Symbol, TruthValue) error
	release(Symbol) error
	atoms() ([]SymbolicAtom, error)
	statistics() (map[string]any, error)
	close()
}

type controlState struct {
	mu      sync.Mutex
	backend controlBackend
}

// Control owns a native solver. Calls are serialized; Close waits for any
// active operation. Callers must close it explicitly. Each operation locks
// its OS thread for native thread-local error retrieval.
type Control struct{ state *controlState }

func NewControl(options ControlOptions) (*Control, error) {
	if err := validateOptions(options.Options, options.StatisticsLevel); err != nil {
		return nil, err
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	backend, err := newBackend(options)
	if err != nil {
		return nil, err
	}
	return &Control{state: &controlState{backend: backend}}, nil
}
func (c *Control) with(fn func(controlBackend) error) error {
	if c == nil || c.state == nil {
		return ErrClosed
	}
	c.state.mu.Lock()
	defer c.state.mu.Unlock()
	if c.state.backend == nil {
		return ErrClosed
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	return fn(c.state.backend)
}
func (c *Control) Add(name string, parameters []string, program string) error {
	return c.with(func(b controlBackend) error {
		if name == "" || strings.ContainsRune(name, 0) || strings.ContainsRune(program, 0) {
			return ErrInvalidRequest
		}
		for _, p := range parameters {
			if p == "" || strings.ContainsRune(p, 0) {
				return ErrInvalidRequest
			}
		}
		return b.add(name, parameters, program)
	})
}
func (c *Control) Ground(parts []Part) error {
	return c.with(func(b controlBackend) error {
		if len(parts) == 0 {
			return ErrInvalidRequest
		}
		for _, p := range parts {
			if p.Name == "" || strings.ContainsRune(p.Name, 0) {
				return ErrInvalidRequest
			}
		}
		return b.ground(parts)
	})
}
func (c *Control) Solve(ctx context.Context, options SolveOptions) (r Result, err error) {
	err = c.with(func(b controlBackend) error {
		if ctx == nil || options.MaxModels < 1 {
			return ErrInvalidRequest
		}
		if e := ctx.Err(); e != nil {
			return e
		}
		r, err = b.solve(ctx, options)
		return err
	})
	return
}
func (c *Control) AssignExternal(s Symbol, v TruthValue) error {
	return c.with(func(b controlBackend) error {
		if v < Free || v > False {
			return fmt.Errorf("%w: invalid truth value", ErrInvalidRequest)
		}
		return b.assign(s, v)
	})
}
func (c *Control) ReleaseExternal(s Symbol) error {
	return c.with(func(b controlBackend) error { return b.release(s) })
}
func (c *Control) SymbolicAtoms() (r []SymbolicAtom, err error) {
	err = c.with(func(b controlBackend) error { r, err = b.atoms(); return err })
	return
}
func (c *Control) Statistics() (r map[string]any, err error) {
	err = c.with(func(b controlBackend) error { r, err = b.statistics(); return err })
	return
}
func (c *Control) Close() error {
	if c == nil || c.state == nil {
		return nil
	}
	c.state.mu.Lock()
	defer c.state.mu.Unlock()
	if c.state.backend != nil {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		c.state.backend.close()
		c.state.backend = nil
	}
	return nil
}
