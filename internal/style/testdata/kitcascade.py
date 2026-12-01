#!/usr/bin/env python3
"""Write the kit's single-element cascade cases as JSON for TestKitCascadeValues.

    python3 kitcascade.py <onehtml-kit checkout> <output.json>
    ONEHTML_CASCADE_SIMPLE=<output.json> go test -run KitCascade -v ./internal/style

A case is kept when it asks about one element, #target, whose only styling is its
own style attribute plus, optionally, a rule for #container (its parent); the
expected values then follow from the declarations alone, with no document.
"""
import html
import json
import re
import sys
from collections import Counter
from pathlib import Path

kit, out = Path(sys.argv[1]), sys.argv[2]
sys.path.insert(0, str(kit / "tools"))
from onehtml_kit import sources_wpt_style as w  # noqa: E402

src = kit / "suites/cascade/wpt"
meta = json.load(open(src / "source.json"))
cases = []
for f in sorted(src.glob(meta["files"])):
    for c in w.read_wpt_style(meta, src, f, Counter()):
        cases.append(c)

keep = []
for c in cases:
    inp = c.input.decode("utf8", "replace")
    if len(c.variants) != 1 or c.requires:
        continue
    v = c.variants[0]
    if v.get("elements") != [{"id": "target"}] or v.get("context"):
        continue
    parent, bad = "", False
    for body in re.findall(r"<style\b[^>]*>(.*?)</style>", inp, re.S | re.I):
        body = re.sub(r"/\*.*?\*/", "", body, flags=re.S)
        rest = re.sub(r"#\w+\s*\{[^}]*\}", "", body)
        if rest.strip() or re.search(r"#(?!container)\w+\s*\{", body):
            bad = True
        m = re.search(r"#container\s*\{([^}]*)\}", body)
        if m:
            parent += m.group(1)
    if bad:
        continue
    markup = re.sub(r"<script\b[^>]*>.*?</script>", "", inp, flags=re.S | re.I)
    styles = re.findall(r"""style\s*=\s*(?:"([^"]*)"|'([^']*)')""", markup)
    m = re.search(r"""<(\w+)[^>]*\bid\s*=\s*["']?target["']?[^>]*>""", markup)
    if len(styles) != 1 or not m or "style" not in m.group(0):
        continue
    vals = c.expect.get("values")
    if not vals or len(vals) != 1:
        continue
    keep.append({"id": c.id, "parent": parent, "decl": html.unescape(styles[0][0] or styles[0][1]), "expect": vals[0]})
json.dump(keep, open(out, "w"))
print(len(keep), "cases")
