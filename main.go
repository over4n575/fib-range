package main

import (
	"errors"
	"fmt"
	"io"
	"math/big"
	"os"
	"strconv"
	"strings"
)

const usage = `usage: fib [count] [--limit N]

Print Fibonacci numbers from F(0). The count defaults to 10.
--limit stops before the first term greater than N.`

type config struct {
	count int
	limit *big.Int
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	for _, arg := range args {
		if arg == "-h" || arg == "--help" {
			fmt.Fprintln(stdout, usage)
			return 0
		}
	}
	cfg, err := parseArgs(args)
	if err != nil {
		fmt.Fprintf(stderr, "fib: %v\n", err)
		fmt.Fprintln(stderr, usage)
		return 2
	}
	for _, term := range FibTerms(cfg.count, cfg.limit) {
		fmt.Fprintln(stdout, term.String())
	}
	return 0
}

func parseArgs(args []string) (config, error) {
	cfg := config{count: 10}
	seenCount := false
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--limit" || arg == "-limit":
			i++
			if i >= len(args) {
				return cfg, errors.New("missing value for --limit")
			}
			if err := setLimit(&cfg, args[i]); err != nil {
				return cfg, err
			}
		case strings.HasPrefix(arg, "--limit="):
			if err := setLimit(&cfg, strings.TrimPrefix(arg, "--limit=")); err != nil {
				return cfg, err
			}
		case strings.HasPrefix(arg, "-"):
			return cfg, fmt.Errorf("unknown flag %q", arg)
		default:
			if seenCount {
				return cfg, errors.New("count supplied more than once")
			}
			n, err := strconv.Atoi(arg)
			if err != nil {
				return cfg, fmt.Errorf("count must be an integer: %q", arg)
			}
			cfg.count = n
			seenCount = true
		}
	}
	if cfg.count < 0 {
		return cfg, errors.New("count must be zero or greater")
	}
	return cfg, nil
}

func setLimit(cfg *config, raw string) error {
	n, ok := new(big.Int).SetString(raw, 10)
	if !ok {
		return fmt.Errorf("limit must be an integer: %q", raw)
	}
	if n.Sign() < 0 {
		return errors.New("limit must be zero or greater")
	}
	cfg.limit = n
	return nil
}
