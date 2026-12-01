# Source data

`entities.json` is the list of named character references of the WHATWG HTML Standard, fetched on
2026-12-01 from <https://html.spec.whatwg.org/entities.json>. The standard's data is published under
CC0 / BSD-3-Clause terms. SHA-256: `d741d877ac77c4194c4ad526b5b4a19aef8dfe411ab840a466891cdbb9f362e6`.

`go run gen/main.go`, run from `internal/entities`, regenerates `table_gen.go`.
