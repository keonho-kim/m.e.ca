#!/usr/bin/env python3
# Purpose: Check shared Markdown links, heading anchors and exact repository paths offline.
# Pattern: Read-only repository verification entry point.
# Usage: python3 scripts/test/documentation.py; unit tests supply temporary repository inventories.
# Related: scripts/test/documentation_test.py, docs/development.md, .github/workflows/contracts.yml.
"""Verify shared documentation without network access or generated application state."""

import html
from pathlib import Path
import re
import subprocess
from urllib.parse import unquote, urlsplit


INLINE_LINK = re.compile(r"!?\[[^\]\n]*\]\(\s*(<[^>]+>|[^\s)]+)(?:\s+['\"][^'\"]*['\"])?\s*\)")
REFERENCE = re.compile(r"^\s{0,3}\[([^\]]+)\]:\s*(<[^>]+>|\S+)")
REFERENCE_LINK = re.compile(r"\[([^\]\n]+)\]\[([^\]\n]*)\]")
INLINE_CODE = re.compile(r"(`+).*?\1")


def visible_lines(body):
    fence = ""
    frontmatter = body.startswith("---\n")
    for number, line in enumerate(body.splitlines(), 1):
        if frontmatter:
            if number > 1 and line.strip() == "---":
                frontmatter = False
            continue
        marker = re.match(r"^\s{0,3}(`{3,}|~{3,})", line)
        if marker:
            token = marker.group(1)
            if not fence:
                fence = token
            elif token[0] == fence[0] and len(token) >= len(fence):
                fence = ""
            continue
        if not fence and not line.startswith(("    ", "\t")):
            yield number, line


def heading_slug(heading):
    heading = re.sub(r"!?\[([^\]]*)\]\([^)]*\)", r"\1", heading)
    heading = html.unescape(re.sub(r"<[^>]+>", "", heading)).lower()
    return re.sub(r"[^\w\s-]", "", heading).replace(" ", "-")


def document_anchors(lines):
    anchors = set()
    previous = ""
    for _, line in lines:
        anchors.update(re.findall(r"\bid=['\"]([^'\"]+)['\"]", line))
        heading = re.match(r"^\s{0,3}#{1,6}\s+(.+?)(?:\s+#+)?\s*$", line)
        title = heading.group(1) if heading else ""
        if previous.strip() and re.fullmatch(r"\s{0,3}(?:={3,}|-{3,})\s*", line):
            title = previous.strip()
        if title:
            slug = heading_slug(title)
            candidate, suffix = slug, 0
            while candidate in anchors:
                suffix += 1
                candidate = f"{slug}-{suffix}"
            anchors.add(candidate)
        previous = line
    return anchors


def reference_key(label):
    return " ".join(label.split()).casefold()


def document_links(lines):
    references = {}
    for _, line in lines:
        definition = REFERENCE.match(line)
        if definition:
            references[reference_key(definition.group(1))] = definition.group(2).strip("<>")
    for number, original in lines:
        if REFERENCE.match(original):
            continue
        line = INLINE_CODE.sub("", original)
        for match in INLINE_LINK.finditer(line):
            yield number, match.group(1).strip("<>")
        line = INLINE_LINK.sub("", line)
        for match in REFERENCE_LINK.finditer(line):
            key = reference_key(match.group(2) or match.group(1))
            if key in references:
                yield number, references[key]
        line = REFERENCE_LINK.sub("", line)
        for label in re.findall(r"\[([^\]\n]+)\]", line):
            if reference_key(label) in references:
                yield number, references[reference_key(label)]


def check_documents(root, paths):
    root = Path(root).resolve()
    files = set(paths)
    known = files | {"."}
    for name in files:
        known.update(str(parent) for parent in Path(name).parents)
    documents = {}
    for name in sorted(files):
        if not name.endswith(".md") or name.startswith("third_party/"):
            continue
        lines = list(visible_lines((root / name).read_text(encoding="utf-8")))
        documents[name] = (document_anchors(lines), list(document_links(lines)))
    errors, checked = [], 0
    for name, (_, links) in documents.items():
        for number, target in links:
            parsed = urlsplit(html.unescape(target))
            if parsed.scheme or parsed.netloc:
                continue
            checked += 1
            path = unquote(parsed.path)
            destination = root / path.lstrip("/") if path.startswith("/") else (root / name).parent / path
            if not path:
                destination = root / name
            destination = destination.resolve()
            if not destination.is_relative_to(root):
                errors.append(f"{name}:{number}: link leaves the repository: {target}")
                continue
            relative = str(destination.relative_to(root))
            if relative not in known or not destination.exists():
                errors.append(f"{name}:{number}: missing or incorrectly cased path: {target}")
                continue
            if parsed.fragment and relative in documents:
                if unquote(parsed.fragment) not in documents[relative][0]:
                    errors.append(f"{name}:{number}: missing heading anchor: {target}")
    return len(documents), checked, errors


def repository_paths(root):
    result = subprocess.run(
        ["git", "-C", str(root), "ls-files", "--cached", "--others", "--exclude-standard", "-z"],
        check=True, stdout=subprocess.PIPE,
    )
    return [name for name in result.stdout.decode().split("\0") if name and (root / name).is_file()]


def main():
    root = Path(__file__).resolve().parents[2]
    documents, links, errors = check_documents(root, repository_paths(root))
    for error in errors:
        print(error)
    print(f"Checked {documents} shared Markdown documents and {links} local links; {len(errors)} errors.")
    return 1 if errors else 0


if __name__ == "__main__":
    raise SystemExit(main())
