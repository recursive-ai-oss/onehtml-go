package onehtml_test

import (
	"fmt"
	"log"
	"strings"

	"recursiveai.org/go/onehtml"
)

// Parse a page, select elements, read their computed style and change one of
// them without touching any other byte.
func Example_quickStart() {
	doc, err := onehtml.Parse(strings.NewReader(`<style>a { color: green }</style>
<nav><a href="https://example.com/">Home</a></nav>`))
	if err != nil {
		log.Fatal(err)
	}
	links, err := doc.Select("nav a[href^='https://']")
	if err != nil {
		log.Fatal(err)
	}
	styles := doc.Style()
	for _, a := range links {
		href, _ := a.Get("href")
		fmt.Println(a.TextContent(), href, styles.ComputedStyle(a).Get("color"))
	}

	res := onehtml.Rewrite(doc, []onehtml.Edit{onehtml.SetAttribute(links[0], "rel", "noopener")})
	if !res.Applied() {
		log.Fatal(res.Reasons)
	}
	fmt.Println(string(res.Document))
	// Output:
	// Home https://example.com/ rgb(0, 128, 0)
	// <style>a { color: green }</style>
	// <nav><a href="https://example.com/" rel="noopener">Home</a></nav>
}
