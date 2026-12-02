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
| a11y-export | 1553 | 1553 | 0 | 0 | 0 | 0 | 1543 |
| a11y-tree | 3796 | 3734 | 0 | 42 | 20 | 0 | 3409 |
| aria-taxonomy | 217 | 217 | 0 | 0 | 0 | 0 | 150 |
| cascade | 1567 | 1544 | 0 | 3 | 20 | 0 | 1299 |
| catalogue | 461 | 448 | 0 | 0 | 13 | 0 | 446 |
| check | 121 | 119 | 0 | 2 | 0 | 0 | 119 |
| css-condition | 210 | 210 | 0 | 0 | 0 | 0 | 209 |
| css-keyframes | 142 | 142 | 0 | 0 | 0 | 0 | 141 |
| css-syntax | 543 | 543 | 0 | 0 | 0 | 0 | 542 |
| css-update | 124 | 124 | 0 | 0 | 0 | 0 | 123 |
| css-value | 1793 | 1790 | 0 | 3 | 0 | 0 | 1784 |
| dom | 367 | 367 | 0 | 0 | 0 | 0 | 366 |
| edit | 558 | 558 | 0 | 0 | 0 | 0 | 550 |
| encoding | 2129 | 2129 | 0 | 0 | 0 | 0 | 1121 |
| export | 87 | 87 | 0 | 0 | 0 | 0 | 86 |
| mutate | 182 | 180 | 0 | 2 | 0 | 0 | 179 |
| navigation | 142 | 142 | 0 | 0 | 0 | 0 | 125 |
| parse | 11322 | 11315 | 0 | 1 | 6 | 0 | 11316 |
| reading-view | 62 | 62 | 0 | 0 | 0 | 0 | 59 |
| rendered-facts | 91 | 91 | 0 | 0 | 0 | 0 | 90 |
| select | 2184 | 2180 | 0 | 0 | 4 | 0 | 2167 |
| serialize | 103 | 103 | 0 | 0 | 0 | 0 | 103 |
| source-map | 60 | 60 | 0 | 0 | 0 | 0 | 59 |
| validate | 1220 | 746 | 227 | 32 | 215 | 0 | 713 |
| **total** | **29034** | **28444** | **227** | **85** | **278** | **0** | **26699** |

No case fails. A *partial* validate case is one where the library reports
"cannot tell" and the expected answer is a verdict (ACT Rules Format 1.1,
section 4.14). Unsupported parse and a11y-tree cases run script. Unsupported cascade
cases need layout or container-query sizes. Unsupported select cases use the
column combinator, which matches only with table layout. Unsupported validate cases are for
rules the library does not implement or that need a rendered page, script,
frames or several pages; the catalogue rows for those rules are unsupported too.
