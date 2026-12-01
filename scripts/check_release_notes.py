#!/usr/bin/env python3
"""Fail when a release's first three note bullets hold Markdown.

The update feed and the in-app update banner show the first three "- "
bullets of docs/release-notes/<version>.md verbatim as plain text (AGENTS.md,
Release and handoff), so **bold**, `code` or [links](url) there show their
marks. Notes from 3.4.8 on are checked; older ones are already published.
"""
import pathlib
import re
import sys

ROOT = pathlib.Path(__file__).resolve().parent.parent
FIRST_CHECKED = (3, 4, 8)
MARKUP = re.compile(r"\*\*|__|`|\[[^\]]*\]\([^)]*\)|(^|\s)[*_][^\s*_]")


def version_of(path):
    match = re.fullmatch(r"(\d+)\.(\d+)\.(\d+)(?:-test\.\d+)?", path.stem)
    return tuple(int(part) for part in match.groups()) if match else None


def problems():
    found = []
    for path in sorted((ROOT / "docs" / "release-notes").glob("*.md")):
        version = version_of(path)
        if version is None or version < FIRST_CHECKED:
            continue
        bullets = [line for line in path.read_text(encoding="utf-8").splitlines() if re.match(r"^\s*-\s+", line)]
        for line in bullets[:3]:
            text = re.sub(r"^\s*-\s+", "", line).strip()
            if MARKUP.search(text):
                found.append(f"{path.relative_to(ROOT)}: Markdown in an update-banner bullet: {text[:80]}")
    return found


if __name__ == "__main__":
    issues = problems()
    for issue in issues:
        print(issue)
    sys.exit(1 if issues else 0)
