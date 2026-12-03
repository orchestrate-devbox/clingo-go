//go:build clingo && cgo

package clingo_test

import (
	"context"
	"errors"
	"testing"

	"github.com/orchestrate-devbox/clingo-go/src/clingo"
)

func TestControlExternalLifecycle(t *testing.T) {
	c, err := clingo.NewControl(clingo.ControlOptions{StatisticsLevel: 1})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if err = c.Add("base", nil, "#external blocked. a :- not blocked. #show a/0."); err != nil {
		t.Fatal(err)
	}
	if err = c.Ground([]clingo.Part{{Name: "base"}}); err != nil {
		t.Fatal(err)
	}
	s := clingo.Atom("blocked")
	for _, v := range []clingo.TruthValue{clingo.False, clingo.True, clingo.False} {
		if err = c.AssignExternal(s, v); err != nil {
			t.Fatal(err)
		}
		r, err := c.Solve(context.Background(), clingo.SolveOptions{MaxModels: 2})
		if err != nil || r.Status != clingo.Satisfiable || len(r.Models) != 1 {
			t.Fatalf("%+v %v", r, err)
		}
		if (len(r.Models[0].Symbols) == 0) != (v == clingo.True) {
			t.Fatalf("wrong external state: %+v", r)
		}
		if len(r.Statistics) == 0 {
			t.Fatal("missing stats")
		}
	}
	if err = c.AssignExternal(clingo.Atom("absent"), clingo.True); !errors.Is(err, clingo.ErrUnknownAtom) {
		t.Fatalf("unknown: %v", err)
	}
	if err = c.AssignExternal(clingo.Atom("a"), clingo.True); !errors.Is(err, clingo.ErrNotExternal) {
		t.Fatalf("nonexternal: %v", err)
	}
	if err = c.ReleaseExternal(s); err != nil {
		t.Fatal(err)
	}
	if err = c.AssignExternal(s, clingo.True); !errors.Is(err, clingo.ErrNotExternal) && !errors.Is(err, clingo.ErrUnknownAtom) {
		t.Fatalf("released: %v", err)
	}
	if err = c.Close(); err != nil {
		t.Fatal(err)
	}
	if err = c.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err = c.Solve(context.Background(), clingo.SolveOptions{MaxModels: 1}); !errors.Is(err, clingo.ErrClosed) {
		t.Fatalf("closed: %v", err)
	}
}

func TestControlPartsAndAssumptions(t *testing.T) {
	c, err := clingo.NewControl(clingo.ControlOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if err = c.Add("base", nil, "{a}. #show a/0. #show step/1."); err != nil {
		t.Fatal(err)
	}
	if err = c.Add("next", []string{"t"}, "step(t)."); err != nil {
		t.Fatal(err)
	}
	if err = c.Ground([]clingo.Part{{Name: "base"}}); err != nil {
		t.Fatal(err)
	}
	for i := int32(1); i <= 2; i++ {
		if err = c.Ground([]clingo.Part{{Name: "next", Parameters: []clingo.Symbol{clingo.Number(i)}}}); err != nil {
			t.Fatal(err)
		}
		r, e := c.Solve(context.Background(), clingo.SolveOptions{MaxModels: 3, Assumptions: []clingo.Assumption{{Symbol: clingo.Atom("a"), Positive: false}}})
		if e != nil || len(r.Models) != 1 || len(r.Models[0].Symbols) != int(i) || !r.Exhausted {
			t.Fatalf("assumption: %+v %v", r, e)
		}
		r, e = c.Solve(context.Background(), clingo.SolveOptions{MaxModels: 3})
		if e != nil || len(r.Models) != 2 || !r.Exhausted {
			t.Fatalf("assumption leaked: %+v %v", r, e)
		}
	}
	atoms, e := c.SymbolicAtoms()
	if e != nil || len(atoms) != 3 {
		t.Fatalf("atoms %+v %v", atoms, e)
	}
	if _, e = c.Statistics(); e != nil {
		t.Fatal(e)
	}
}
func TestControlCancelAndReuse(t *testing.T) {
	c, err := clingo.NewControl(clingo.ControlOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if err = c.Add("base", nil, "{a;b;c}."); err != nil {
		t.Fatal(err)
	}
	if err = c.Ground([]clingo.Part{{Name: "base"}}); err != nil {
		t.Fatal(err)
	}
	base, cancel := context.WithCancel(context.Background())
	defer cancel()
	ctx := &cancelOnPoll{Context: base, cancel: cancel}
	// Account for the persistent control's shorter setup path.
	// Use a context that cancels on the fourth Err check, while the handle is active.
	ctx.checks = 1
	if _, err = c.Solve(ctx, clingo.SolveOptions{MaxModels: 8}); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel: %v", err)
	}
	r, err := c.Solve(context.Background(), clingo.SolveOptions{MaxModels: 9})
	if err != nil || len(r.Models) != 8 || !r.Exhausted {
		t.Fatalf("reuse: %+v %v", r, err)
	}
}
func TestControlIndependentAndCopiedHandle(t *testing.T) {
	a, err := clingo.NewControl(clingo.ControlOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	b, err := clingo.NewControl(clingo.ControlOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	for _, c := range []*clingo.Control{a, b} {
		if err = c.Add("base", nil, "#external p. #show p/0."); err != nil {
			t.Fatal(err)
		}
		if err = c.Ground([]clingo.Part{{Name: "base"}}); err != nil {
			t.Fatal(err)
		}
	}
	if err = a.AssignExternal(clingo.Atom("p"), clingo.True); err != nil {
		t.Fatal(err)
	}
	r, err := b.Solve(context.Background(), clingo.SolveOptions{MaxModels: 1})
	if err != nil || len(r.Models) != 1 || len(r.Models[0].Symbols) != 0 {
		t.Fatalf("shared state: %+v %v", r, err)
	}
	copyOfA := *a
	if err = copyOfA.Close(); err != nil {
		t.Fatal(err)
	}
	if err = a.AssignExternal(clingo.Atom("p"), clingo.False); !errors.Is(err, clingo.ErrClosed) {
		t.Fatalf("copy lifecycle: %v", err)
	}
}
