# fib-range

Print Fibonacci numbers from `F(0)` with `math/big`. The count is positional; `--limit` stops before the first term above a decimal integer.

```sh
go run . 100 --limit 50
```

```text
0
1
1
2
3
5
8
13
21
34
```

Without `--limit` the command prints the requested number of terms, including very large ones.

## Quick start

```sh
go build -o fib .
./fib 12
```

Or install directly:

```sh
go install github.com/over4n575/fib-range@latest
```

## How it works

`FibTerms` walks two `*big.Int` values and copies each current term into the result slice. The limit check happens before appending, so the output never includes a value greater than the limit.

The CLI accepts the count before or after flags, which keeps `fib 100 --limit 50` working as written.

## Options

| Input | Meaning |
| --- | --- |
| `count` | Number of terms to attempt. Defaults to `10`. |
| `--limit N` | Stop before the first term greater than `N`. |
| `--limit=N` | Same as above. |
| `-h`, `--help` | Print usage and exit. |

Exit status is `0` for a normal run, `2` for invalid input.

## Output

One decimal integer per line. Counts and limits may be arbitrarily large as long as the decimal string parses.

```sh
./fib 8 --limit=20
```

```text
0
1
1
2
3
5
8
13
```

## Development

```sh
go test ./...
go vet ./...
```

The tests cover the first ten terms, limit truncation, zero limits, large terms, and CLI parsing errors.

## Limits

No concurrency and no caching. A very large count allocates every requested term, so memory grows with the output size. Negative counts and negative limits are rejected.
