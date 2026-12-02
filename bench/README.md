# Benchmarks

A separate module, so the library's `go.mod` stays free of dependencies. It
compares onehtml with the Go libraries that do the same job, through their
public APIs only:

- parsing against [golang.org/x/net/html](https://pkg.go.dev/golang.org/x/net/html)
  (the module pins v0.55.0; the rows in `docs/performance.md` were measured
  with v0.38.0 and are not re-measured);
- selecting against [cascadia](https://pkg.go.dev/github.com/andybalholm/cascadia)
  over x/net/html trees.

Nothing in Go computes the cascade, the accessibility tree or the accessibility
checks, so those rows are measured against absolute floors (`floors_test.go`).

```
cd bench
go test -run 'Equiv|Corpus' -v .                          # correctness first
go test -run '^$' -bench 'Parse|Select' -benchmem -count 3 .
go test -run '^$' -bench 'Cascade|Tree|Check|Rewrite|Restyle' -benchmem -count 3 .
```

**Correctness comes first.** `TestParseEquivalence` builds both trees for every
page of the corpus and compares them node by node (element names with
namespace, attributes in order, text with adjacent runs merged, comments,
doctype name). `TestSelectEquivalence` compares the elements each selector
matches, in document order. A row counts only when both tests pass. x/net/html is
run with scripting disabled, as onehtml is by default; with it enabled the
content of `<noscript>` is raw text instead of markup.

## Corpus

`testdata/` holds six synthetic pages written by `gen/main.go` (`go run ./gen`
regenerates them byte for byte): an article page in three sizes, a product
listing, a reference page and a page of legacy markup that leans on error
recovery. They are released under CC0.
