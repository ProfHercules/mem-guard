# mem-guard

Static analysis for unbounded memory growth in Go programs.

mem-guard detects loop and recursion patterns that can grow data structures without bound — the kind of latent bugs that cause OOMs in production after weeks of uptime.

## Install

    go install github.com/ProfHercules/mem-guard/cmd/mem-guard@latest

Or download a pre-built binary from the [releases page](https://github.com/ProfHercules/mem-guard/releases).

## Usage

    mem-guard ./...
    mem-guard -json ./...
    mem-guard -no-exit-code ./pkg/server

Exit codes: `0` clean, `1` error-severity findings, `2` usage or load failure.

## Patterns detected

- **AppendInLoop** — `append()` inside an unbounded loop
- **MapGrowInLoop** — map writes inside an unbounded loop
- **UnboundedConcat** — string concatenation inside an unbounded loop
- **GoroutineSpawnInLoop** — `go func()` inside an unbounded loop
- **RecursiveAccumulator** — recursive function that grows a `*[]T` or `map` parameter
- **CrossBoundaryGrowth** — unbounded loop that calls a function which grows a passed-by-reference collection
- **ChannelDrivenGrowth** — collecting channel values into a growing data structure

A loop is considered unbounded unless it is provably bounded (counted `for`, `range` over a collection, or `len()`-bounded exit).

## Library usage

```go
import memguard "github.com/ProfHercules/mem-guard"

findings, err := memguard.Analyze([]string{"./..."}, memguard.Options{})
if err != nil {
    log.Fatal(err)
}
for _, f := range findings {
    fmt.Println(f)
}
```

## License

MIT
