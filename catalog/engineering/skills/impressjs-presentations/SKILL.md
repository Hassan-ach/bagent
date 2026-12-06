# impress.js Presentations

impress.js is a presentation framework built on CSS 3D transforms and transitions. There is no
slide template, no build step for authors, and no runtime framework: a deck is one HTML document
whose `.step` elements are positioned, rotated, and scaled on an infinite 3D canvas. The camera
flies between steps.

This skill covers authoring decks at any spatial complexity, plus bootstrapping a new project.

## When to Activate

- "Make me a presentation / deck / slide show" where a browser-native, spatial, or Prezi-like
  result is acceptable or requested
- "Use impress.js" or "start a new impress.js project"
- Converting an outline, Markdown, or existing deck into an impress.js deck
- Reworking an impress.js deck's layout, motion, styling, plugins, or 3D geometry
- Debugging blank, stacked, mirrored, mispositioned, or unclickable steps

If the user needs a conventional, editable `.pptx`, this is the wrong tool. If they need a
linear, zero-dependency HTML deck, a simpler slide framework may fit better; impress.js earns its
place when motion through 2D/3D space is part of the message.

## Non-Negotiables

1. **Step coordinates are the center of the step.** `data-x="2000"` puts the step's center at
   x=2000, not its top-left corner.
2. **Design in pixels at a declared target size.** Set `data-width` / `data-height` on
   `#impress` (defaults are 1920x1080) and write CSS as if that is the viewport. impress.js
   scales the whole canvas to the real window.
3. **Never use percentage width/height on `.step`.** Steps are wrapped in a zero-size canvas
   div, so `width: 100%` collapses. Use fixed `px` sizes.
4. **Never put `transform` or offset positioning (`top`, `left`, `margin`) on a `.step`.**
   impress.js writes those inline styles and owns the camera transform. Style an inner wrapper
   instead; leave the step as a clean fixed-size box.
5. **Every step needs a position.** Either absolute `data-x` / `data-y` / `data-z`, or relative
   `data-rel-*`. The bundled `rel` plugin makes missing coordinates inherit from the previous
   step; that is usually the cause of "all my slides are stacked on top of each other".
6. **Keep content in DOM order.** Keyboard, PageUp/PageDown, remote clickers, screen readers,
   and the no-JS fallback all follow document order.
7. **Test at the real aspect ratio.** A layout that fits 1920x1080 can break on a 4:3 projector.

## Pick the Format First

| Format | Use when | Layout recipe |
|---|---|---|
| Classic deck | Talk, pitch, lecture, training | Flat grid of fixed-size slides; see `references/layouts.md` |
| 2D canvas | Ideas branch in two directions; workshop maps | Wider grid or mind-map coordinates + overview step |
| 3D spatial | Product tour, architecture, "wow" keynote | Cube, ring, tunnel, helix, or free 3D |
| Zoom story | One idea contains the next; detail reveals | Large-scale parent step, child step at the detail's world coordinate |
| Nonlinear | Choose-your-own-path, demo branches, Q&A backup | `goto` key lists or `bookmark` hotkeys |
| Markdown-first | Fast authoring from notes | `.markdown` container + `-----` separators |
| Media-rich | Video, audio, code, diagrams, math | Core deck + `extras/` addons |
| Kiosk / auto-run | Lobby loop, booth, async viewing | `data-autoplay` + `stop` on the last step |
| Embedded | Deck inside a product or docs site | Iframe at the target aspect ratio; see `api-reference.md` |
| Single-file | Email, USB stick, offline handout | Inline CSS, vendored or CDN `impress.js` |

Read the matching reference before authoring:

- `references/layouts.md` — coordinate systems, grid/cube/ring/helix math, overview steps
- `references/api-reference.md` — every data attribute, CSS class, JS API, and event
- `references/plugins.md` — default plugins, extras, keyboard map, speaker console
- `references/styling-motion.md` — typography, animation, accessibility, print/PDF
- `references/troubleshooting.md` — symptom → cause → fix

When working inside an impress.js checkout, the canonical live examples are
`examples/classic-slides/` (traditional deck), `examples/cube/` (3D), `examples/3D-positions/`
(relative 3D), `examples/2D-navigation/` (nonlinear), and `examples/markdown/` (Markdown). Read
their HTML before inventing a new pattern.

## Workflow

### 1. Inventory the content

Before generating, establish the minimum brief (ask only for what is missing):

- audience and venue: live talk, classroom, booth loop, async link
- duration / step count: a 5-minute talk is not a 20-step deck
- format: flat, spatial, zoom story, nonlinear, Markdown-first
- delivery constraints: offline laptop, projector aspect ratio, no network, mobile
- visual direction: existing brand, references, light/dark, type tone

Then turn the source into a step list before touching coordinates. For each step capture:

- a short id (`title`, `problem`, `demo-2`) used in the URL and links
- the one idea it proves
- the content (title, body, visual, code, chart, media)
- speaker notes
- reveal order for bullets that should appear one at a time

One idea per step. If a slide has two headlines, it is two steps. Aim for 10–20 steps for a talk;
a spatial deck can carry more because the audience sees structure, not just sequence.

### 2. Choose a spatial structure

Sketch the path before writing coordinates. Decide:

- Does the story move left-to-right, in a grid, or through depth?
- Where is the "overview" moment that shows the whole argument?
- Which steps zoom into a detail, and which steps are full-screen?

Use one dominant axis for the main narrative and reserve the other axes for asides. A deck that
zig-zags in x, y, and z on every step feels random, not spatial.

### 3. Scaffold the project

**New project, local vendor (recommended for talks and offline use):**

```bash
mkdir -p my-deck/css my-deck/js
curl -fsSL https://cdn.jsdelivr.net/gh/impress/impress.js@2.0.0/js/impress.js \
  -o my-deck/js/impress.js
curl -fsSL https://cdn.jsdelivr.net/gh/impress/impress.js@2.0.0/css/impress-common.css \
  -o my-deck/css/impress-common.css
```

Copy `templates/project/index.html` and `templates/project/css/presentation.css` into the project,
then edit content. Serve it:

```bash
cd my-deck && python3 -m http.server 8000
# open http://localhost:8000
```

Opening `index.html` directly usually works, but a local server avoids `file://` restrictions on
media, fonts, and some extras.

A finished project is just static files — no bundler, package.json, or framework:

```
my-deck/
  index.html
  css/
    presentation.css       # your design
    impress-common.css     # optional plugin UI baseline
  js/
    impress.js             # vendored runtime
  assets/                  # images, fonts, video
```

If you use extras, vendor `extras/` (or load the pinned `impress-extras` CDN) and add their tags
before `impress.js`.

**New project against the CDN (no local runtime file, needs network):**

Use the fallback pattern so a local copy wins when present; a missing local file falls through to
the CDN (the browser logs a 404 for the local attempt, which is harmless):

```html
<script src="./js/impress.js"></script>
<script>
  window.impress || document.write(
    '<script src="https://cdn.jsdelivr.net/gh/impress/impress.js@2.0.0/js/impress.js">\x3C/script>'
  );
</script>
<script>impress().init();</script>
```

Pin a version (`@2.0.0`). The unpinned `gh/impress/impress.js/js/impress.js` URL tracks master and
can change under a talk.

**Vendor the full repository (when you want examples, extras, and CSS):**

```bash
git clone --depth 1 --recursive https://github.com/impress/impress.js.git vendor/impress.js
```

Then link `vendor/impress.js/js/impress.js`, `vendor/impress.js/css/impress-common.css`, and any
`vendor/impress.js/extras/...` files.

**Do not run the build** for a normal deck. `node build.js` is only for changing the library
itself; it concatenates `src/` into `js/impress.js` and produces the minified file.

### 4. Author the HTML

A minimal, correct deck:

```html
<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>Deck title</title>
  <link rel="stylesheet" href="./css/impress-common.css">
  <link rel="stylesheet" href="./css/presentation.css">
</head>
<body class="impress-not-supported">
  <div class="fallback-message">
    <p>Your browser does not support the CSS 3D features this presentation uses.</p>
    <p>The content below is still readable in document order.</p>
  </div>

  <div id="impress"
       data-width="1920" data-height="1080"
       data-max-scale="3" data-min-scale="0"
       data-perspective="1000"
       data-transition-duration="1000">

    <div id="title" class="step slide" data-x="0" data-y="0">
      <h1>Deck title</h1>
      <p class="byline">Name · 2026</p>
      <div class="notes">Open with the one sentence the audience must remember.</div>
    </div>

    <div id="problem" class="step slide" data-x="2000" data-y="0">
      <h2>The problem</h2>
      <p class="substep">Point one</p>
      <p class="substep">Point two</p>
      <div class="notes">Transition line…</div>
    </div>

    <div id="overview" class="step overview" data-x="1000" data-y="0" data-scale="3"
         style="pointer-events: none;"></div>
  </div>

  <div id="impress-toolbar"></div>
  <div class="impress-progressbar"><div></div></div>
  <div class="impress-progress"></div>
  <div id="impress-help"></div>

  <script src="./js/impress.js"></script>
  <script>impress().init();</script>
</body>
</html>
```

Authoring rules that prevent most bugs:

- Give every step a unique `id`; the URL becomes `#/<id>` during the presentation.
- Use `data-x` / `data-y` multiples of the slide pitch (for a 1800x1000 slide, a 2000x1200 pitch
  gives a 200px gutter).
- Use `data-rel-x` / `data-rel-y` when the deck should reflow as steps are inserted; see the
  inheritance warning below.
- Put speaker notes in `<div class="notes">` and hide `.notes` in CSS.
- Use `<div class="substep">` for bullet-by-bullet reveals.
- Add a final empty `.overview` step with a large `data-scale` to fly out and show the whole deck.
- Load `impress.js` at the end of `<body>`, then call `impress().init()`.

### 5. Style the deck

Start from `templates/project/css/presentation.css` or the single-file templates. The core
requirements are:

```css
.step {
  box-sizing: border-box;
  width: 1800px;
  height: 1000px;
  margin: 0;
  padding: 72px 96px;       /* or 0, with an inner .slide card */
}

.impress-enabled .step { opacity: 0.25; transition: opacity 600ms ease; }
.impress-enabled .step.active { opacity: 1; }
.notes { display: none; }
```

Everything visual — backgrounds, type, grids, animation — goes on `.slide` or inner wrappers,
never on the positioned `.step` transform.

### 6. Add only the plugins the deck needs

The distributed `js/impress.js` already contains the default plugins. Most stay dormant until
their expected HTML/attributes exist; navigation, resize, touch, form, mobile, and media state are
active on init. Add containers outside `#impress`:

```html
<div id="impress-toolbar"></div>                 <!-- nav buttons + step list -->
<div class="impress-progressbar"><div></div></div>
<div class="impress-progress"></div>
<div id="impress-help"></div>                    <!-- H opens help -->
```

Behavior is driven by attributes and classes, not JavaScript wiring:

- `data-autoplay="8"` — advance after 8s (root default, per-step override, `0` disables)
- `data-goto="next-step-id"` — jump when leaving this step
- `data-goto-key-list` + `data-goto-next-list` — arrow-key branching
- `data-bookmark-key-list="Digit1 KeyA"` — global hotkeys into a step
- `class="skip"` — skipped by next/prev but reachable by URL and goto
- `class="stop"` — next/prev cannot leave this step
- `class="substep"` — revealed one at a time
- `data-media-autoplay|autopause|autostop="true"` — media lifecycle
- `data-rel-position="relative"` + `data-rel-rotate-*` — 3D ring/cube math without absolute coordinates

Extras (`highlight.js`, `mermaid`, `markdown`, `MathJax`) are **not** in `js/impress.js`. Load their
own `<link>` / `<script>` tags before `impress().init()`. See `references/plugins.md`.

### 7. Validate before presenting

Run the bundled structural check. `<skill-dir>` is the directory containing this `SKILL.md`
(the installed copy under `~/.config/opencode/skills/impressjs-presentations/`, or
`<project>/.opencode/skills/impressjs-presentations/`):

```bash
python3 <skill-dir>/scripts/validate_deck.py path/to/index.html
# or copy it once into the deck:
cp <skill-dir>/scripts/validate_deck.py tools/validate_deck.py
python3 tools/validate_deck.py index.html
```

It catches duplicate ids, missing steps, missing `impress.js`, missing `init()`, transform on
`.step`, and broken percentage sizing. Then do the manual pass:

- [ ] Open in Chrome or Firefox; console has no errors
- [ ] Walk every step forward and backward; no skipped or duplicated content
- [ ] Every step is readable at 1920x1080 and 4:3
- [ ] Resize the window; layout scales without clipping
- [ ] Overview step frames the whole deck
- [ ] Links, buttons, and form fields are clickable
- [ ] Speaker notes are hidden in the deck and visible in the console (`P`)
- [ ] `H` help, `B` blackout, `F5` fullscreen work if advertised
- [ ] Touch swipe works if the deck will be presented from a tablet
- [ ] Autoplay and media stop at the right moments
- [ ] Deep links (`#/overview`) and `?impress-autoplay=5` work
- [ ] No-JS fallback shows readable content

## Coordinate Cheat Sheet

| Attribute | Effect | Default |
|---|---|---|
| `data-x`, `data-y` | Center position in px | 0 (or inherited via `rel`) |
| `data-z` | Depth; negative = farther from camera | 0 |
| `data-scale` | Canvas area multiplier; camera scales by 1/scale | 1 |
| `data-rotate` / `data-rotate-z` | Clockwise Z rotation in degrees | 0 |
| `data-rotate-x`, `data-rotate-y` | Rotation around X / Y in degrees | 0 |
| `data-rotate-order` | Order rotations are applied (`xyz` by default) | `xyz` |
| `data-transition-duration` | Per-step transition in ms | root value |
| `data-rel-x/y/z`, `data-rel-rotate-*` | Position/rotation relative to previous step | inherited |
| `data-rel-to` | Use an earlier step as the relative reference | previous step |
| `data-rel-position="relative"` | Apply relative offsets in the previous step's rotated frame | `absolute` |
| `data-rel-reset` / `="all"` | Zero inherited relative offsets (`all` also prevents rotation inheritance) | — |

Scale is relative to the canvas, not a CSS font-size multiplier. A step with `data-scale="4"`
occupies four times the canvas area of a scale-1 step; when the camera arrives it zooms out by 4,
so the step's content still fills the view normally. That is why a large scale is the standard
"show the whole map" overview trick: the step itself can be empty, and the camera pulls back.

## Geometry Recipes (short form)

**Classic grid** — slide 1800x1000, pitch 2000x1200:

```html
<div class="step" data-x="0"    data-y="0">…</div>
<div class="step" data-x="2000" data-y="0">…</div>
<div class="step" data-x="4000" data-y="0">…</div>
<div class="step" data-x="0"    data-y="1200">…</div>
```

**Overview** — center of the bounding box, scale to cover:

```html
<div id="overview" class="step overview"
     data-x="2000" data-y="600" data-scale="4"
     style="pointer-events:none;"></div>
```

**Cube** — 1000px faces, center at origin:

```html
<div class="step" data-x="0" data-y="0" data-z="500">Front</div>
<div class="step" data-x="500" data-y="0" data-z="0" data-rotate-y="90">Right</div>
<div class="step" data-x="0" data-y="0" data-z="-500" data-rotate-y="-180">Back</div>
<div class="step" data-x="-500" data-y="0" data-z="0" data-rotate-y="-90">Left</div>
<div class="step" data-x="0" data-y="-500" data-z="0"
     data-rotate-x="90" data-rotate-z="-90">Top</div>
<div class="step" data-x="0" data-y="500" data-z="0"
     data-rotate-x="-90" data-rotate-z="90">Bottom</div>
```

**Ring / carousel** — N slides, step angle `θ = 360/N`, slide width `W`:

```
R  = (W / 2) / tan(θ / 2)
dx = R * sin(θ)
dz = -R * (1 - cos(θ))
```

First step sets `data-rel-position="relative"`; every later step uses
`data-rel-rotate-y="θ" data-rel-x="dx" data-rel-z="dz"`. For a 1000px slide and 8 steps this is
`θ=45`, `R≈1207`, `dx≈854`, `dz≈-354` — the numbers used in the official ring example.

Full derivations and helix/zoom formulas: `references/layouts.md`.

## Common Failure Modes

| Symptom | Fix |
|---|---|
| All slides stacked | Missing `data-x/y`; `rel` inheritance pulled every step to the same point. Set explicit absolute coordinates. `data-rel-reset` stops relative drift but does not reset an inherited absolute position. |
| Steps offset from the window | `.step` still has a margin/`top`/`left`; set `margin: 0` and let impress.js position it. |
| `width: 100%` collapses | Step parent is zero-sized; use pixel dimensions. |
| Text/element rotated wrong | You put `transform` on `.step`; move it to an inner wrapper. |
| Content unclickable | 3D layering or `body { pointer-events:none }` workaround; re-enable on the step/controls. |
| 3D face is mirrored | Wrong sign/multiple of 90; compare with the cube recipe and `references/troubleshooting.md`. |
| Markdown shows raw text | `extras/markdown/markdown.js` not loaded, or separator is not exactly five dashes on its own line. |
| Transitions feel wrong | Per-step duration or `data-scale` jumps too large; tune duration, keep scale changes intentional. |
| Print/PDF is broken | impress.js is a screen runtime; print with the provided override or export screenshots. |

## Reference Map

- **API and attributes** → `references/api-reference.md`
- **Plugin behavior and extras** → `references/plugins.md`
- **2D/3D layouts, zoom, overview math** → `references/layouts.md`
- **Visual design, animation, a11y, export** → `references/styling-motion.md`
- **Debugging** → `references/troubleshooting.md`
- **Working starters** → `templates/project/`, `templates/3d-cube.html`, `templates/markdown.html`
- **Coordinate generator** → `<skill-dir>/scripts/layout.mjs`
- **Structural validator** → `<skill-dir>/scripts/validate_deck.py`
