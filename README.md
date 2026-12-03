# clingo-go

[![CI](https://github.com/orchestrate-devbox/clingo-go/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/orchestrate-devbox/clingo-go/actions/workflows/ci.yml)

A small, independent Go interface to the native [Clingo](https://github.com/potassco/clingo) answer set solver. Calls the official C API through CGO, with no Python runtime, subprocess, or replacement solver.

## Requirements

- Go 1.25 or newer
- A C compiler and compatible Clingo 5.x development headers and shared library (CI builds upstream 5.8.0)
- CGO enabled and the `clingo` build tag

For a custom library installation, configure `CGO_CFLAGS`, `CGO_LDFLAGS`, and the platform's shared-library search path.

## Go API

```go
import (
    "context"
    "github.com/orchestrate-devbox/clingo-go/src/clingo"
)

result, err := clingo.Solve(context.Background(), clingo.Request{
    Program: "1 { a; b } 1. #show a/0. #show b/0.",
    MaxModels: 2,
})
```

The result contains the solver status, shown symbols, and whether the search was exhausted. Check the returned error before consuming the result.

Each request owns its own native control and solve handle. A positive model cap limits the number of returned answer sets. Context cancellation is supported during solving; synchronous grounding may not be interruptible. The package is not a uniform sampler and does not impose hard native memory limits. Only trusted ASP inputs should be used.

## Build and test

```sh
go test ./...
go vet ./...
CGO_ENABLED=1 go test -tags clingo ./...
CGO_ENABLED=1 go vet -tags clingo ./...
```

Without native support, the package compiles and returns an explicit unavailable error for valid solve requests. It does not simulate results.

## Docker example

The multi-stage Dockerfile builds upstream Clingo, runs both test suites, and packages a non-root example CLI with the native shared library.

```sh
docker build -t clingo-go .
docker run --rm clingo-go
docker run --rm clingo-go -models 10 /examples/sweet-shop/catalog.lp /examples/sweet-shop/rules.lp /examples/sweet-shop/request.lp
```

The examples keep domain facts, constraints, and request parameters in external ASP files. CI verifies the same solver interface against both domains.

See [CONTRACT.md](CONTRACT.md) for the public behavioral guarantees and limitations.

## License

The original Go integration, examples, and documentation are MIT licensed; see [LICENSE](LICENSE). Clingo is an upstream project with its own [MIT license](licenses/Clingo-MIT.txt). The Docker distribution retains the upstream notices. This is not an official Potassco project.
