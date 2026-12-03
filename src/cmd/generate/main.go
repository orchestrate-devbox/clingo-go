package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/orchestrate-devbox/clingo-go/src/clingo"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	max := flag.Int("models", 1, "maximum number of answer sets")
	timeout := flag.Duration("timeout", 30*time.Second, "solve deadline (grounding may be noninterruptible)")
	flag.Parse()
	if flag.NArg() == 0 {
		return fmt.Errorf("usage: generate [-models N] [-timeout duration] catalog.lp rules.lp [request.lp]")
	}
	var input strings.Builder
	for _, file := range flag.Args() {
		b, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		input.Write(b)
		input.WriteByte('\n')
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	ctx, cancel := context.WithTimeout(ctx, *timeout)
	defer cancel()
	result, err := clingo.Solve(ctx, clingo.Request{Program: input.String(), MaxModels: *max})
	if err != nil {
		return err
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(result)
}
