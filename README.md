# clingo-go

[![CI](https://github.com/orchestrate-devbox/clingo-go/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/orchestrate-devbox/clingo-go/actions/workflows/ci.yml)

Minimal Go bindings for the [Clingo](https://github.com/potassco/clingo) answer set solver, using its native C API through CGO.

## Requirements

- Go 1.25+
- C compiler and Clingo 5.8-compatible headers and shared library
- CGO enabled

Install the package:

```sh
go get github.com/orchestrate-devbox/clingo-go/src/clingo
```

For a nonstandard library location, set `CGO_CFLAGS`, `CGO_LDFLAGS` and the platform's shared-library search path.

## Usage

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/orchestrate-devbox/clingo-go/src/clingo"
)

func main() {
    result, err := clingo.Solve(context.Background(), clingo.Request{
        Program: "1 { a; b } 1.",
        MaxModels: 2,
    })
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println(result)
}
```

```sh
CGO_ENABLED=1 go run -tags clingo .
```

`Solve` returns the solver status, shown symbols and whether the search was exhausted. Each call owns and releases its native solver resources. Use a positive model limit. Context cancellation is supported during solving, but grounding may not be interruptible. Use trusted ASP input only. Builds without the native tag return an explicit unavailable error.

## Results and options

Each model exposes the original shown-symbol strings in `Symbols` and native,
recursively typed copies in `TypedSymbols` (numbers, strings, functions,
tuples, classical negation, and the infimum/supremum symbols).
The two slices have matching order. `Cost` contains Clingo's optimization
cost vector and `OptimalityProven` reflects the native per-model flag.

Pass additional native options in `Request.Options`, using long-form
`--name=value` arguments, for example `--seed=42` and `--rand-freq=0.5`.
Clingo validates its supported options. Model limits and statistics are
controlled separately by `MaxModels` and `StatisticsLevel` (0, 1, or 2).
Model limits bound returned models, not solver memory or runtime. Optimization
may stop before optimality is proven; inspect the returned metadata. Native
enumeration modes can change the semantics of returned models. Randomized
search is not uniform sampling.

Set `StatisticsLevel: 1` or `2` to receive a Go-owned copy of the native
statistics tree in `Result.Statistics` (maps, arrays and numeric values).
Keys and availability follow Clingo's version and configuration. Without this
option, statistics are omitted. Cancellation returns a context error, not a
partial result.

## Testing

```sh
go test ./...
CGO_ENABLED=1 go test -tags clingo ./...
```

To build Clingo 5.8.0 and run both test suites in a container:

```sh
docker build -t clingo-go-test .
```

## License

[MIT](LICENSE). Clingo retains its [upstream MIT license](licenses/Clingo-MIT.txt). This is an independent integration, not an official Potassco project.

## Persistent controls

For repeated solves, use a control with explicit lifetime management.
The existing one-shot `Solve` API is unchanged.

```go
c, err := clingo.NewControl(clingo.ControlOptions{})
if err != nil {
    return err
}
defer c.Close()

if err := c.Add("base", nil, "{a}. #external blocked. :- a, blocked."); err != nil {
    return err
}
if err := c.Ground([]clingo.Part{{Name: "base"}}); err != nil {
    return err
}
if err := c.AssignExternal(clingo.Atom("blocked"), clingo.True); err != nil {
    return err
}
result, err := c.Solve(ctx, clingo.SolveOptions{MaxModels: 1})
```

`Add` accepts named parameterized program parts. `Ground` accepts typed
parameters. `AssignExternal` supports True, False and Free; `ReleaseExternal`
relinquishes external control. Unknown or non-external atoms return explicit
errors. Temporary `SolveOptions.Assumptions` refer to existing symbolic atoms.
`SymbolicAtoms` and `Statistics` return owned Go copies; statistics are
available after a completed solve and invalidated by mutations.

Controls serialize individual operations, including Close, and may be used
from different goroutines. A sequence of operations is not an atomic
transaction; callers must coordinate it. Explicitly Close every control;
there is no finalizer. Grounding is synchronous and not context-interruptible.
A solve observes cancellation once it acquires the control lock. Native
errors in an Add or Ground may leave partial native state: discard that
control rather than assuming rollback. Incremental ASP must be authored
with correct grounding and external lifetimes; adding facts does not
automatically re-ground old rules.

Without native build support, NewControl returns ErrUnavailable.
