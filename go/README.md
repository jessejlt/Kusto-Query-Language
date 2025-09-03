# Go Parser Generation for Kusto Grammar

This directory contains tooling to generate a Go parser for the `Kql.g4` / `KqlTokens.g4` ANTLR4 grammar.

## Prerequisites

- Java 11+ (`java -version`)
- Go 1.22+
- `curl` for the download step

## Generate the Parser

From this `go` directory:

```bash
./generate.sh
```

This will:

1. Download `antlr-4.13.1-complete.jar` (if missing)
2. Run ANTLR with the Go target, generating code into `kqlparser/`
3. Produce visitor code (listeners disabled) so you can walk the tree

## Using the Parser

Example:

```go
import (
    "fmt"
    antlr "github.com/antlr/antlr4/runtime/Go/antlr/v4"
    kql "github.com/microsoft/Kusto-Query-Language/go/kqlparser"
)

func main() {
    tree, err := kql.ParseQuery("print 1")
    if err != nil { panic(err) }
    fmt.Println(kql.SimpleTreeString(tree, kql.NewKqlParser(nil).GetRuleNames()))
}
```

## Tests

After generation:

```bash
go test ./...
```

## Notes

- The grammar is large; generation may take a few seconds.
- Regeneration overwrites only generated `.go` files (it preserves `parse.go`).
- If you need listeners, remove `-no-listener` in `generate.sh`.
- For performance-sensitive usage, implement a custom error listener to short‑circuit after first error.

### Label Renaming (Go Compatibility)

The original grammar used common labels (e.g. `Expression=`, `Predicate=`, `Text=`, `Token=`, `Tokens+=`) that cause method name collisions in the Go target (field vs generated accessor). The generation script rewrites these labels to prefixed forms (`XExpr`, `XPred`, `XText`, `XToken`, `XTokens`) before invoking ANTLR. This avoids overriding required interface methods such as `GetText()`, `GetToken()` and `GetTokens()`.

If you add new labeled elements with names that coincide with public methods on ANTLR contexts, extend the sed rules in `generate.sh` accordingly.

### Generated Artifact Policy

Currently the repository keeps the generated parser sources (for consumers that do not have Java). Transient artifacts (`*.tokens`, `*.interp`, temp `_tmp_grammar/`, download jar) are ignored via `.gitignore` and safe to delete. To switch to on-demand generation only, ignore `kqlparser/*.go` and instruct users to run `generate.sh`.

## Future Enhancements

- Add custom error listener & richer error reporting
- Provide a higher-level AST layer (current output is the raw parse tree)
- Benchmark large query parsing
