#!/usr/bin/env python3
"""Generate the public p03 schema unit and its typed native bridge from requested bounds."""
import json
import sys
from pathlib import Path

def name(pair):
    return "R" + "_".join(str(n).replace("-", "m") for n in pair)


def render(lang, pairs, path):
    declarations = []
    reads, writes = [], []
    for pair in sorted(pairs):
        low, high = pair
        ident = name(pair)
        default = min(max(0, low), high)
        declarations.append(f"type {ident} {{\n value int64 = {default} | min = {low}, max = {high}\n}}")
        if lang == "kotlin":
            reads.append(f'            "{ident}" -> {ident}.read(reader)')
            writes.append(f'            "{ident}" -> {ident}.write(writer, value)')
        else:
            reads.append(f'          case "{ident}" => {ident}.read(reader)')
            writes.append(f'          case "{ident}" => {ident}.write(writer, value)')
    (path / "unit").mkdir()
    (path / "unit" / "Trial.schema").write_text("package trial\n\n" + "\n".join(declarations) + "\n")
    ext = "kt" if lang == "kotlin" else "scala"
    template = Path(__file__).with_name("p03-bridge." + ext + ".in").read_text()
    bridge = template.replace("@READ@", "\n".join(reads)).replace("@WRITE@", "\n".join(writes))
    (path / ("Bridge." + ext)).write_text(bridge)


if __name__ == "__main__":
    bounds = json.loads(Path(sys.argv[1]).read_text())
    render("kotlin", [tuple(map(int, pair)) for pair in bounds], Path.cwd())
