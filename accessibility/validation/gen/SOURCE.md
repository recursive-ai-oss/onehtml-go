# Source data

`go run gen/main.go`, run from `accessibility/validation`, writes `catalogue_gen.go` from these files.

| File | Where it comes from | Licence |
|---|---|---|
| `wcag-criteria.json` | The success criteria (number, id, handle, level, versions) of <https://www.w3.org/WAI/WCAG22/wcag.json>; the file's prose and techniques are left out. SHA-256 of the source file: `b6bedebc86e96c4989722dd7ebb49eb604f8b832de04f7a570430c5ebee097e6`. | W3C Document License |
| `act-rules.json` | The W3C list of ACT rules: `wcag-mapping.json` of <https://github.com/w3c/wcag-act-rules> at commit `a7a18b1df1e60b1001fd27e443872ef04ba24c93`, reduced to id, name, type, status, requirement keys and inputs. SHA-256 of the source file: `5d111710f92de504b978bf77fc5ac488e9230dca36a619c7ad9ef058ff07c4f5`. | W3C Document License |
| `allowed-roles.json` | The first table of ARIA in HTML (<https://www.w3.org/TR/html-aria/>, fetched 2026-12-02), "HTML element / implicit ARIA semantics / allowances", one row per element, as text. | W3C Document License |
| `axe-rules.json` | Facts only (rule id, group, impact, tags, kinds of result, linked ACT rules) from the public rule description page of axe-core 4.14.0 (<https://github.com/dequelabs/axe-core/blob/v4.14.0/doc/rule-descriptions.md>). No axe-core code or text is copied. SHA-256: `287afb304de171027a3a4eec73bcce43efc074c0283094a4d8f52d3b14dd5fe4`. | Facts; no copyrightable text |
