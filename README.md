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
