# Source data

The three W3C documents in `spec/` are the sources of the generated tables, stored gzip-compressed as the W3C serves
them (fetched 2026-12-01):

| File | URL | Status |
|---|---|---|
| `wai-aria-1.3.html.gz` | <https://w3c.github.io/aria/> | WAI-ARIA 1.3, W3C Editor's Draft 26 November 2026 |
| `dpub-aria-1.1.html.gz` | <https://www.w3.org/TR/dpub-aria-1.1/> | Digital Publishing WAI-ARIA Module 1.1, W3C Recommendation |
| `graphics-aria-1.0.html.gz` | <https://www.w3.org/TR/graphics-aria-1.0/> | WAI-ARIA Graphics Module 1.0, W3C Recommendation |

Licence: W3C Document License (<https://www.w3.org/copyright/document-license/>); copying with attribution is allowed.

| File | SHA-256 |
|---|---|
| wai-aria-1.3.html.gz | 3464a0e11693ecbb8e8ea293e91cc10c590f195cea84781e711030929dc8f298 |
| dpub-aria-1.1.html.gz | 7f78c875631d3ed4f230b9fc9056ee112846bf53ab142c2335617efd1d95f009 |
| graphics-aria-1.0.html.gz | 0fad13a699a2482619899e6c6157c2f69a0bbc3400f5c5dd3c312f1bbf9664a0 |

`go generate ./internal/aria` regenerates `data_gen.go`; `go test ./internal/aria/gen` fails when it is stale.
