# Source data

`encodings.json` and `indexes.json` are the machine-readable data of the WHATWG Encoding Standard,
fetched on 2026-12-01 from <https://encoding.spec.whatwg.org/encodings.json> and
<https://encoding.spec.whatwg.org/indexes.json>. The standard's text and data are published under CC BY 4.0 (BSD-3-Clause for code), see `THIRD-PARTY-NOTICES.md`.

| File | SHA-256 |
|---|---|
| `encodings.json` | `078212b3697f60b81225b6671bd9da2604497abff0aa8e96e4d46605c02ac9e7` |
| `indexes.json` | `b7c8961095f0b4cae8f4a16a5011e7c84047a60c1277e28ee8df9e56074ee509` |

`go run gen/main.go`, run from `internal/encoding`, regenerates `tables_gen.go`.
