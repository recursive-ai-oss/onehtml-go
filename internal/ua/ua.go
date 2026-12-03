// Package ua holds the user agent style sheet of the HTML Standard, section
// "Rendering", as data. The text is generated; the Go files carry its source
// URL, date and checksum.
package ua

//go:generate go run ./gen -in rendering.html -out ua_gen.go

// Prose holds default rules the HTML Standard's rendering section states in
// prose instead of in a style sheet block: the page margin of the body
// element and the textarea box. They follow the sheet's
// blocks, in the same namespace. The last three rules are what browsers
// compute for the centred elements: center and caption are -webkit-center, a
// value that also centres block children, and th is -internal-center, centred unless its parent aligns text otherwise.
const Prose = `body { margin: 8px; }

textarea { display: inline-block; }

center, caption { text-align: -webkit-center; }
th { text-align: -internal-center; }
`
