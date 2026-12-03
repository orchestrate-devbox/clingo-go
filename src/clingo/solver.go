// Package clingo provides Go bindings for the native Clingo solver.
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
	Program         string
	MaxModels       int
	Options         []string // Additional long-form Clingo solver options.
	StatisticsLevel int      // 0 disables collection; 1 or 2 enables native statistics.
}

// SymbolType identifies the native ASP symbol kind.
type SymbolType string

const (
	SymbolInfimum  SymbolType = "infimum"
	SymbolNumber   SymbolType = "number"
	SymbolString   SymbolType = "string"
	SymbolFunction SymbolType = "function"
	SymbolSupremum SymbolType = "supremum"
)

// Symbol is an owned Go copy of a native symbol. Constants have zero
// arguments; tuples are function symbols with an empty name.
// Positive applies to function symbols (including classically negated atoms).
type Symbol struct {
	Type      SymbolType `json:"type"`
	Name      string     `json:"name,omitempty"`
	Number    int32      `json:"number,omitempty"`
	String    string     `json:"string,omitempty"`
	Arguments []Symbol   `json:"arguments,omitempty"`
	Positive  bool       `json:"positive"`
}

type Model struct {
	Symbols          []string `json:"symbols"`
	TypedSymbols     []Symbol `json:"typed_symbols"`
	Cost             []int64  `json:"cost"`
	OptimalityProven bool     `json:"optimality_proven"`
}

type Result struct {
	Status     Status         `json:"status"`
	Models     []Model        `json:"models"`
	Exhausted  bool           `json:"exhausted"`
	Statistics map[string]any `json:"statistics,omitempty"`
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
	if err := validateOptions(req.Options, req.StatisticsLevel); err != nil {
		return Result{}, err
	}
	return solveNative(ctx, req)
}

func validateOptions(options []string, level int) error {
	if level < 0 || level > 2 {
		return fmt.Errorf("%w: statistics level must be 0, 1 or 2", ErrInvalidRequest)
	}
	for _, opt := range options {
		name, _, _ := strings.Cut(opt, "=")
		if !strings.HasPrefix(name, "--") || len(name) <= 2 || strings.ContainsAny(name, " \t\r\n") || strings.ContainsRune(opt, 0) {
			return fmt.Errorf("%w: use long options in --name=value form", ErrInvalidRequest)
		}
		for _, reserved := range []string{"--models", "--stats", "--help", "--version", "--mode"} {
			if strings.HasPrefix(reserved, name) {
				return fmt.Errorf("%w: reserved option %s", ErrInvalidRequest, name)
			}
		}
	}
	return nil
}
