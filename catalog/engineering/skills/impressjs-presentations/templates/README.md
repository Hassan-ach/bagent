# Templates

Three starting points. Copy a template out of the skill directory before editing; the skill
directory is not a project.

## `project/` — classic 2D deck

Files:

```
project/
  index.html
  css/presentation.css
```

It expects these alongside it:

```
my-deck/
  index.html
  css/presentation.css
  css/impress-common.css
  js/impress.js
```

Get the two runtime files from the project root or CDN:

```bash
curl -fsSL https://cdn.jsdelivr.net/gh/impress/impress.js@2.0.0/js/impress.js \
  -o my-deck/js/impress.js
curl -fsSL https://cdn.jsdelivr.net/gh/impress/impress.js@2.0.0/css/impress-common.css \
  -o my-deck/css/impress-common.css
```

The HTML also has a pinned CDN fallback if the local file is missing.

The `#impress-help` div makes the help overlay appear for 7 seconds on load (and on `H`/`?`).
Remove that div if you do not want it; the rest of the deck does not depend on it.

## `3d-cube.html` — single-file 3D deck

Standalone. Uses the pinned CDN for `impress.js` and `impress-common.css`. Six faces around the
camera plus an outside view. Arrow keys are mapped to adjacent faces with the `goto` plugin.

For an offline version, replace the CDN script with a local `js/impress.js` and delete the CDN
stylesheets link (the template's own CSS covers the presentation; the common CSS only styles the
toolbar/help).

## `markdown.html` — Markdown-authored deck

Standalone. Uses the pinned CDN for `impress.js` and the separate `impress-extras` repository.
Six slides are generated from one `.markdown` container using `-----` separators.

For offline use, vendor `extras/` via a recursive clone of impress.js and replace the CDN URLs
with relative `extras/...` paths.

## Preview

```bash
cd my-deck
python3 -m http.server 8000
# open http://localhost:8000
```

Opening the file directly usually works, but a server avoids `file://` restrictions on fonts,
media, and extras.
