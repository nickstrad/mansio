#!/usr/bin/env python3
"""Render architecture Markdown for GitHub and terminals from views.py."""
import argparse
import json
from pathlib import Path
import subprocess

from views import VIEWS

DOCS = Path(__file__).resolve().parent.parent


def render(title, nodes, edges, notes, terminal):
    # Both renditions share their node labels and numbered links.
    mermaid = ["graph TD"]
    for name, label in nodes.items():
        mermaid.append(f"    {name}[{json.dumps(label)}]")
    for number, (source, target, _) in enumerate(edges, 1):
        mermaid.append(f"    {source} -->|{number}| {target}")
    source = "\n".join(mermaid) + "\n"
    if terminal:
        diagram = subprocess.check_output(
            ["mermaid-ascii", "--ascii=false", "-x", "3", "-y", "1", "-p", "1"],
            input=source,
            text=True,
        )
        language = "text"
    else:
        diagram, language = source, "mermaid"

    diagram = "\n".join(line.rstrip() for line in diagram.splitlines())
    rows = ["| # | From | To | Relationship |", "| - | --- | --- | --- |"]
    for number, (origin, target, label) in enumerate(edges, 1):
        rows.append(f"| {number} | {nodes[origin]} | {nodes[target]} | {label} |")
    table = "\n".join(rows)
    markdown = f"# {title}\n\n```{language}\n{diagram.rstrip()}\n```\n\n{table}\n\n{notes}\n"
    return subprocess.check_output(["deno", "fmt", "--ext", "md", "-"], input=markdown, text=True)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check", action="store_true")
    args = parser.parse_args()
    stale = []
    for name, view in VIEWS.items():
        for kind in ("github", "terminal"):
            path = DOCS / f"{name}.{kind}.md"
            output = render(*view, terminal=kind == "terminal")
            if path.exists() and path.read_text() == output:
                continue
            if args.check:
                stale.append(path.name)
            else:
                path.write_text(output)
    if stale:
        parser.exit(1, "Stale diagrams: " + ", ".join(stale) + "\n")


if __name__ == "__main__":
    main()
