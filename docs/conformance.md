# Conformance

The library is checked against the onehtml conformance kit, a language-neutral
suite of cases taken from the specifications' own test suites (html5lib-tests,
WHATWG and CSS working group tests, WPT, W3C ACT rules, axe-core outcomes,
Chrome accessibility captures) and our own. Results of this library through the
kit's adapter, with the C# onehtml library for comparison. A case the library
does not follow is a recorded deviation with its reason; "unsupported" means the
case needs something the library by design does not do (running script, layout,
a rendered page).

| Suite | Cases | Pass | Partial | Deviation | Unsupported | Fail | C# library: pass |
|---|---:|---:|---:|---:|---:|---:|---:|
| parse (tree construction, tokenizer, encoding) | 8888 | 8882 | 0 | 0 | 6 | 0 | 8882 |
| select | 1931 | 1931 | 0 | 0 | 0 | 0 | 1920 |
| css-syntax | 305 | 305 | 0 | 0 | 0 | 0 | 304 |
| cascade | 1113 | 1092 | 0 | 1 | 20 | 0 | 903 |
| edit | 156 | 156 | 0 | 0 | 0 | 0 | 153 |
| a11y-tree | 2700 | 2636 | 0 | 44 | 20 | 0 | 2571 |
| reading-view | 16 | 16 | 0 | 0 | 0 | 0 | 15 |
| validate | 1168 | 680 | 227 | 32 | 229 | 0 | 672 |

No case fails. A *partial* validate case is one where the library reports
"cannot tell" and the expected answer is a verdict (ACT Rules Format 1.1,
section 4.14). The six unsupported parse cases run script. Unsupported cascade
cases need layout or container-query sizes. Unsupported validate cases are for
rules the library does not implement or that need a rendered page, script,
frames or several pages.
