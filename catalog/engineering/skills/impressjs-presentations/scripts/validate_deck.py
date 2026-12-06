#!/usr/bin/env python3
"""Structural checks for an impress.js deck.

Usage:
    python3 validate_deck.py index.html [--strict]

Checks:
  - a #impress root and at least one .step
  - duplicate element ids
  - steps with no position attributes
  - transforms/positioning written directly on .step (conflicts with the camera)
  - percentage width/height on .step
  - impress.js and impress().init() wiring
  - internal link and goto targets
  - notes hidden by CSS
  - common extras/accessibility omissions

This is a static check. It cannot verify geometry, legibility, or motion.
"""

from __future__ import annotations

import argparse
import re
import sys
from html.parser import HTMLParser
from pathlib import Path

VOID = {
    "area", "base", "br", "col", "embed", "hr", "img", "input", "link",
    "meta", "param", "source", "track", "wbr",
}


class DeckParser(HTMLParser):
    def __init__(self) -> None:
        super().__init__(convert_charrefs=True)
        self.elements: list[dict] = []
        self.stack: list[dict] = []
        self.scripts: list[dict] = []
        self.styles: list[str] = []
        self._current_script: dict | None = None
        self._current_style: list[str] | None = None

    def handle_starttag(self, tag: str, attrs: list[tuple[str, str | None]]) -> None:
        record = {
            "tag": tag,
            "attrs": {k: (v if v is not None else "") for k, v in attrs},
            "classes": set((dict(attrs).get("class") or "").split()),
            "line": self.getpos()[0],
            "depth": len(self.stack),
        }
        self.elements.append(record)

        if tag == "script":
            self._current_script = record
            record["body"] = []
            self.scripts.append(record)
        elif tag == "style":
            self._current_style = []
            self.styles.append("")

        if tag not in VOID:
            self.stack.append(record)

    def handle_startendtag(self, tag: str, attrs: list[tuple[str, str | None]]) -> None:
        self.handle_starttag(tag, attrs)
        if tag not in VOID and self.stack and self.stack[-1]["tag"] == tag:
            self.stack.pop()

    def handle_endtag(self, tag: str) -> None:
        if tag == "script" and self._current_script is not None:
            self._current_script = None
        if tag == "style" and self._current_style is not None:
            self.styles[-1] = "".join(self._current_style)
            self._current_style = None
        while self.stack:
            record = self.stack.pop()
            if record["tag"] == tag:
                break

    def handle_data(self, data: str) -> None:
        if self._current_script is not None:
            self._current_script["body"].append(data)
        if self._current_style is not None:
            self._current_style.append(data)

    def close(self) -> None:
        super().close()
        if self._current_style is not None:
            self.styles[-1] = "".join(self._current_style)
            self._current_style = None


def main() -> int:
    ap = argparse.ArgumentParser(description="Check an impress.js deck's structure.")
    ap.add_argument("file", help="path to the presentation HTML file")
    ap.add_argument("--strict", action="store_true", help="treat warnings as failures")
    args = ap.parse_args()

    path = Path(args.file)
    if not path.is_file():
        print(f"error: no such file: {path}")
        return 1

    raw = path.read_text(encoding="utf-8", errors="replace")
    parser = DeckParser()
    parser.feed(raw)
    parser.close()

    errors: list[str] = []
    warnings: list[str] = []

    def err(msg: str) -> None:
        errors.append(msg)

    def warn(msg: str) -> None:
        warnings.append(msg)

    ids: dict[str, dict] = {}
    explicit_ids: set[str] = set()
    for el in parser.elements:
        eid = el["attrs"].get("id")
        if eid:
            explicit_ids.add(eid)
            if eid in ids:
                err(f"duplicate id '{eid}' (lines {ids[eid]['line']} and {el['line']})")
            else:
                ids[eid] = el

    roots = [e for e in parser.elements if e["attrs"].get("id") == "impress"]
    steps = [e for e in parser.elements if "step" in e["classes"]]
    root = roots[0] if roots else None

    # impress.js auto-assigns step-N in DOM order when a step has no id.
    missing_id_count = 0
    for i, step in enumerate(steps):
        if step["attrs"].get("id"):
            continue
        missing_id_count += 1
        candidate = f"step-{i + 1}"
        if candidate not in ids:
            ids[candidate] = step
        elif candidate not in explicit_ids:
            err(f"auto id '{candidate}' for step #{i + 1} collides with another step")
        else:
            warn(f"auto id '{candidate}' for step #{i + 1} collides with an explicit id")

    if missing_id_count:
        warn(f"{missing_id_count} step(s) have no explicit id; impress.js generates step-N, "
             "which changes if the DOM order changes")

    if not roots:
        err('no <div id="impress"> root found (or pass a different root id to impress())')
    elif len(roots) > 1:
        warn("more than one element uses id='impress'")

    if not steps:
        err("no elements with class='step' found")

    if root:
        rodata = root["attrs"]
        if "data-width" not in rodata or "data-height" not in rodata:
            warn("set data-width and data-height explicitly on #impress; defaults can change")
        for key in ("data-width", "data-height", "data-perspective", "data-transition-duration"):
            if key in rodata and not re.fullmatch(r"-?\d+(\.\d+)?", rodata[key].strip()):
                warn(f"{key}='{rodata[key]}' is not numeric")

    # Steps: position, transforms, sizing, ids
    missing_position = 0
    for i, step in enumerate(steps):
        a = step["attrs"]
        label = f"step '{a.get('id', f'#{i + 1}')}' (line {step['line']})"

        position_keys = ("data-x", "data-y", "data-z", "data-rel-x", "data-rel-y",
                         "data-rel-z", "data-rel-to", "data-rel-reset", "data-rel-position")
        if not any(k in a for k in position_keys):
            missing_position += 1

        style = a.get("style", "")
        if re.search(r"(^|;)\s*transform\s*:", style, re.I):
            err(f"{label} has an inline transform; impress.js owns the step transform")
        if re.search(r"(^|;)\s*position\s*:", style, re.I):
            warn(f"{label} sets position in its inline style; remove it and let impress.js position the step")
        if re.search(r"(^|;)\s*(top|left)\s*:", style, re.I):
            warn(f"{label} sets top/left; that offsets the step from its coordinate")
        if re.search(r"(^|;)\s*(width|height)\s*:\s*\d+(\.\d+)?%", style, re.I):
            err(f"{label} uses percentage width/height; steps are inside a zero-size canvas")

        scale = a.get("data-scale")
        if scale is not None:
            try:
                if float(scale) == 0:
                    err(f"{label} has data-scale='0' and will be invisible")
            except ValueError:
                warn(f"{label} has non-numeric data-scale='{scale}'")

        for key in ("data-x", "data-y", "data-z", "data-rotate", "data-rotate-x",
                    "data-rotate-y", "data-rotate-z"):
            if key in a:
                try:
                    float(a[key])
                except ValueError:
                    warn(f"{label} has non-numeric {key}='{a[key]}'")

        if "data-bookmark-key-list" in a and "id" not in a:
            err(f"{label} uses data-bookmark-key-list but has no id")

        # Nested steps are almost always a mistake
        if step["depth"] > 0:
            parent = next((e for e in reversed(parser.elements[:parser.elements.index(step)])
                           if "step" in e["classes"] and e["depth"] < step["depth"]), None)
            if parent:
                warn(f"{label} is nested inside another step; verify this is intentional")

    if missing_position:
        warn(f"{missing_position} step(s) have no position attributes; with the rel plugin they "
             "inherit the previous step and may stack. Add data-x/y or data-rel-*.")

    # Inline styles inside the root can be overwritten by impress.js
    if root:
        for el in parser.elements:
            if el["depth"] > root["depth"] and "step" not in el["classes"]:
                style = el["attrs"].get("style", "")
                if re.search(r"(^|;)\s*transform\s*:", style, re.I):
                    warn(f"element <{el['tag']}> inside the root has an inline transform "
                         f"(line {el['line']}); prefer an inner wrapper")

    # Wiring
    script_srcs = [s["attrs"].get("src", "") for s in parser.scripts]
    script_bodies = "\n".join("".join(s.get("body", [])) for s in parser.scripts)
    all_script_text = "\n".join(script_srcs) + "\n" + script_bodies

    has_impress = any(re.search(r"impress(\.min)?\.js(\?|$)", src) for src in script_srcs)
    if not has_impress and not re.search(r"window\.impress\s*=", script_bodies):
        err("could not find an impress.js script tag (or inline window.impress definition)")

    init_re = re.compile(r"impress\s*\([^)]*\)\s*\.\s*init\s*\(")
    if not init_re.search(all_script_text):
        err("could not find an impress().init() call")

    # Internal anchors
    for el in parser.elements:
        if el["tag"] == "a":
            href = el["attrs"].get("href", "")
            if href.startswith("#") and len(href) > 1 and not href.startswith("#/"):
                target = href[1:]
                if target and target not in ids:
                    warn(f"link href='{href}' (line {el['line']}) points to a missing id")
        if el["tag"] == "img" and "alt" not in el["attrs"]:
            warn(f"<img> without alt (line {el['line']})")

    # goto / bookmark targets
    for el in parser.elements:
        a = el["attrs"]
        targets: list[str] = []
        for key in ("data-goto", "data-goto-next", "data-goto-prev"):
            if key in a and a[key]:
                targets.append(a[key])
        for key in ("data-goto-next-list", "data-goto-key-list"):
            if key in a and key.endswith("-next-list"):
                targets.extend(a[key].split())
        for t in targets:
            if t and t not in ids:
                warn(f"{el['attrs'].get('id') or 'step element'} references missing goto target '{t}'")

    # Notes visibility. Include local linked stylesheets, not just <style> blocks.
    notes = [e for e in parser.elements if "notes" in e["classes"]]
    if notes:
        css_parts = list(parser.styles)
        for el in parser.elements:
            if el["tag"] != "link":
                continue
            if el["attrs"].get("rel", "").lower() != "stylesheet":
                continue
            href = el["attrs"].get("href", "")
            if not href or href.startswith(("http://", "https://", "//", "data:")):
                continue
            local = (path.parent / href.split("?")[0]).resolve()
            if local.is_file():
                try:
                    css_parts.append(local.read_text(encoding="utf-8", errors="replace"))
                except OSError:
                    pass
        css = "\n".join(css_parts)
        if not re.search(r"\.notes\s*\{[^}]*display\s*:\s*none", css, re.I | re.S):
            warn("speaker notes exist but no readable CSS rule hides .notes; verify external CSS")

    # Fallback / progressive enhancement
    body = next((e for e in parser.elements if e["tag"] == "body"), None)
    if body and "impress-not-supported" not in body["classes"]:
        warn("body lacks class='impress-not-supported'; no-JS visitors get no fallback layout")
    if not any("fallback-message" in e["classes"] for e in parser.elements):
        warn("no .fallback-message element; consider adding a no-JS notice")

    # Extras
    if re.search(r'class="[^"]*\bmarkdown\b', raw):
        if "markdown.js" not in raw and "marked" not in raw:
            err("a .markdown slide exists but neither extras/markdown/markdown.js nor marked is loaded")
    if re.search(r'class="[^"]*\bmermaid\b', raw) and "mermaid" not in raw:
        err("a .mermaid element exists but mermaid is not loaded")

    # Plugin UI vs base CSS
    has_toolbar = any(e["attrs"].get("id") == "impress-toolbar" for e in parser.elements)
    if has_toolbar and "impress-common.css" not in raw:
        warn("#impress-toolbar exists but impress-common.css is not linked; style it yourself")

    # Report
    md_containers = [e for e in parser.elements if "markdown" in e["classes"]]
    print(f"File:    {path}")
    print(f"Root:    {'yes' if root else 'missing'}")
    print(f"Steps:   {len(steps)} (static DOM)")
    print(f"Scripts: {len(parser.scripts)}")
    if md_containers:
        separators = len(re.findall(r"^-----\r?$", raw, re.M))
        print(f"Markdown: {len(md_containers)} container(s), {separators} separator(s); "
              "slides are generated at pre-init")
    print()

    if errors:
        print(f"Errors ({len(errors)}):")
        for msg in errors:
            print(f"  [x] {msg}")
        print()
    if warnings:
        print(f"Warnings ({len(warnings)}):")
        for msg in warnings:
            print(f"  [!] {msg}")
        print()

    if errors:
        print("Result: FAIL")
        return 1
    if warnings and args.strict:
        print("Result: FAIL (strict; warnings treated as errors)")
        return 1

    print("Result: PASS" + (" (with warnings)" if warnings else ""))
    return 0


if __name__ == "__main__":
    sys.exit(main())
