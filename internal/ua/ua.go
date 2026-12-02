// Package ua holds the user agent style sheet of the HTML Standard, section
// "Rendering", as data. The text is generated; the Go files carry its source
// URL, date and checksum.
package ua

//go:generate go run ./gen -in rendering.html -out ua_gen.go

// Prose holds default rules the HTML Standard's rendering section states in
// prose instead of in a style sheet block: the page margin of the body
// element and the textarea box. They follow the sheet's
// blocks, in the same namespace.
const Prose = `body { margin: 8px; }

textarea { display: inline-block; }
`
