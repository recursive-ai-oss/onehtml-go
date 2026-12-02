# Source data

`langs_gen.go` lists the language subtags of the IANA Language Subtag Registry (RFC 5646), File-Date 2026-11-30,
fetched on 2026-12-01 from <https://www.iana.org/assignments/language-subtag-registry/language-subtag-registry>.
The registry is dedicated to the public domain (CC0 1.0) by the IANA and IETF Trust licensing statement of
10 November 2021. SHA-256 of the registry file: `8e63b8727190f7cf5749eab38213958292d08d81da84efadf252ad2186aad113`.

The file is not checked in (730 KB). Download it, then run `go run gen/main.go language-subtag-registry` from
`internal/langtag`.
