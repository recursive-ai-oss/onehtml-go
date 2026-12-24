// Package savehook lets the report exports save many suggested edits in one
// pass over a document, leaving out the ones that cannot be saved.
package savehook

// Edits is set by package onehtml. It takes a *onehtml.Document and a
// []onehtml.Edit and returns the *onehtml.EditFile of those that can be saved
// and, for each edit, its index in the file or -1. budget bounds the bytes of
// path and nodes and bytes of text read for the targets' fingerprints; edits
// past it are left out.
var Edits func(doc, edits any, budget int) (file any, at []int)
