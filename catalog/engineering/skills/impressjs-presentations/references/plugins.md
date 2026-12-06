# Plugins and Extras

`js/impress.js` is the core plus the default plugins. Default plugins are dormant unless the deck
provides the expected HTML/attributes, with a few exceptions (resize, navigation, touch, form,
mobile, media state tracking) that activate on init.

Load order: plugin code is already inside `js/impress.js`. Extras are separate files in `extras/`
and must be loaded with their own tags **before** `impress().init()`.

> **Verify the prebuilt file.** The generated `js/impress.js` can lag behind `src/`. In this
> checkout, `bookmark` is in `build.js` and `src/plugins/bookmark/`, but the prebuilt
> `js/impress.js` does not contain it (`grep -c bookmark js/impress.js` → 0). If a deck depends on
> a plugin, check for it in the file you actually ship, then either rebuild (`npm install` →
> `node build.js`) or load that plugin source before `init()`. The same applies to pinned CDN
> builds.

## Default Plugin Summary

| Plugin | Activates when | Main surface |
|---|---|---|
| `navigation` | always | Keyboard, click, link navigation |
| `touch` | touch device | Swipe gestures |
| `resize` | always | Rescales after window resize |
| `rel` | always | `data-rel-*` positioning |
| `goto` | `data-goto*` attributes | Nonlinear jumps |
| `bookmark` | `data-bookmark-key-list` | Global hotkeys into steps |
| `skip` | `.skip` class | Bypass a step in linear navigation |
| `stop` | `.stop` class | Prevent leaving a step |
| `substep` | `.substep` elements | Reveal bullets one at a time |
| `autoplay` | `data-autoplay` or URL param | Timed auto-advance |
| `toolbar` | `<div id="impress-toolbar">` | Shared UI container |
| `navigation-ui` | toolbar present | Back/forward/step picker |
| `progress` | `.impress-progressbar` / `.impress-progress` | Progress bar and counter |
| `help` | `<div id="impress-help">` | Keyboard help overlay |
| `impressConsole` | `P` key | Speaker console window |
| `blackout` | `B` / `.` key | Blank the screen |
| `fullscreen` | `F5` key | Fullscreen presentation |
| `mouse-timeout` | always | `body.impress-mouse-timeout` after 3s idle |
| `mobile` | mobile OS detected | `body.impress-mobile`, `.prev` / `.next` classes |
| `media` | `<audio>` / `<video>` in steps | Media play/pause lifecycle |
| `form` | form controls | Stops key leakage, blurs on leave |
| `extras` | extras scripts loaded | Markdown/Mermaid/Highlight init |

## Navigation

Built-in controls:

- **Next:** Space, Right, Down, PageDown, Tab
- **Previous:** Left, Up, PageUp, Shift+Tab
- Click an inactive step to jump to it.
- Click an internal `#step-id` link to jump to it.

The navigation plugin ignores modified key presses (Ctrl/Alt/Meta) so browser shortcuts still
work, and it forces Tab to move slides because otherwise focus-scrolling breaks the transform
position.

## Toolbar, Progress, Help

These are pure HTML hooks outside the root:

```html
<div id="impress-toolbar"></div>
<div class="impress-progressbar"><div></div></div>
<div class="impress-progress"></div>
<div id="impress-help"></div>
```

Minimal CSS is provided by `css/impress-common.css`. Add your own styling if you do not use that
file:

```css
.impress-enabled #impress-toolbar {
  position: fixed; right: 1rem; bottom: 1rem; z-index: 10; opacity: .65;
}
.impress-enabled #impress-toolbar > span { margin-right: .75rem; }
body.impress-mouse-timeout #impress-toolbar { display: none; }

.impress-progressbar {
  position: absolute; left: 6rem; right: 6rem; bottom: 1rem;
  border-radius: 999px; border: 2px solid rgba(100,100,100,.2);
}
.impress-progressbar div {
  width: 0; height: 3px; border-radius: 999px;
  background: currentColor; transition: width 1s linear;
}
.impress-progress {
  position: absolute; left: 1.5rem; bottom: 1rem; opacity: .6;
}
```

`navigation-ui` adds Back / Forward buttons and a `<select>` of steps to the toolbar. Its option
labels use each step's `title` attribute when present, otherwise the id.

Help opens on load and toggles with `H` or `?`. Hide it automatically with the mouse-timeout
class if it is distracting.

## Speaker Console (`P`)

Add notes inside any step:

```html
<div class="notes">
  Say this out loud. The audience will not see it here.
</div>
```

```css
.notes { display: none; }
```

Press `P` to open a separate console window with current slide, next slide, notes, timer, and
navigation. Popup blockers can suppress it; test once per browser. The console also supports
`R` to reset the timer. It works best when the deck is served from a normal origin.

## Blackout, Fullscreen

- `B` or `.` toggles a black screen. Useful for questions and demos.
- `F5` enters/starts fullscreen; `Esc` exits. Browser-native `F11` also works but may not play
  nicely with the console.

No HTML is required for either.

## Substeps

```html
<div class="step">
  <h2>Three points</h2>
  <p class="substep">First</p>
  <p class="substep">Second</p>
  <p class="substep">Third</p>
</div>
```

```css
.substep { opacity: 0; transform: translateY(12px); transition: opacity .4s, transform .4s; }
.substep.substep-visible { opacity: 1; transform: none; }
```

`next()` reveals one substep before leaving the step; `prev()` hides one before leaving.
`goto()` ignores substeps and goes straight to the target. Optional ordering:

```html
<p class="substep" data-substep-order="2">Second in HTML, second shown</p>
<p class="substep" data-substep-order="1">First shown</p>
```

Classes: `.substep-visible` (revealed so far), `.substep-active` (most recent).

## Nonlinear Navigation

### goto

```html
<!-- Always jump to this step when leaving -->
<div class="step" data-goto="demo-3">…</div>

<!-- Different destinations for next/prev -->
<div class="step" data-goto-next="demo-3" data-goto-prev="title">…</div>

<!-- Arrow keys branch -->
<div class="step"
     data-goto-key-list="ArrowUp ArrowDown ArrowRight ArrowLeft"
     data-goto-next-list="detail-a detail-b demo-3 title">…</div>
```

Key names are `KeyboardEvent.key` values (`ArrowUp`, `Digit1`, `KeyA`, `Escape`, …). The
`data-goto-key-list` and `data-goto-next-list` arrays must be the same length and order.

`goto` is a pre-stepleave plugin: it rewrites the destination during `goto()`, including when
`next()`/`prev()` initiated it.

### bookmark

```html
<div id="appendix-costs" class="step"
     data-bookmark-key-list="Digit1 KeyA 1 a">
  Backup slide
</div>
```

Global hotkeys jump directly into a step from anywhere. The list accepts both `KeyboardEvent.key`
and `KeyboardEvent.code` styles (`a`, `A`, `Digit1`, `KeyA`, …). If several steps share a key, the
key cycles through them. The step must have an `id`. Avoid reserved keys: `H`, `?`, `B`, `.`, `P`,
`R`, `F5`, `Esc`, arrows, space, tab, PageUp/PageDown.

Use `goto` when the author controls the path; use `bookmark` when the presenter needs random
access to backup material.

## Skip and Stop

```html
<!-- Reachable by URL/goto, skipped by next/prev -->
<div class="step skip">Optional deep dive</div>

<!-- next/prev cannot leave this step; use on the final slide -->
<div class="step stop">Thank you</div>
```

`skip` skips consecutive skipped steps too. `stop` rewrites the destination to the current step,
so a clicker cannot wrap the deck back to slide 1.

## Autoplay

```html
<div id="impress" data-autoplay="8">
  <div class="step" data-autoplay="15">Longer pause here</div>
  <div class="step" data-autoplay="0">Wait for a human</div>
</div>
```

- Root value is the default in seconds; per-step value overrides.
- `0` disables auto-advance on that step.
- URL override: `index.html?impress-autoplay=5`.
- The toolbar gets a play/pause button when autoplay is enabled.
- Pausing fires `impress:autoplay:pause`; resuming fires `impress:autoplay:play`.

For a kiosk, combine autoplay with `class="stop"` on the last step or a `goto` loop.

## Media

```html
<div id="impress" data-media-autoplay="true" data-media-autopause="true">
  <div class="step" data-media-autostop="true">
    <video src="demo.mp4" controls></video>
  </div>
</div>
```

| Attribute | Effect |
|---|---|
| `data-media-autoplay="true"` | Play when entering the step. |
| `data-media-autopause="true"` | Pause on leave, keep position, resume on re-enter. |
| `data-media-autostop="true"` | Pause and reset to start on leave. |

Attributes are inherited: media element → step → root. `autostop` wins over `autopause` when both
are true. Leaving a step removes all media state classes. Use
`<video onended="impress().next()">` to advance at the end of a clip.

Body classes for styling: `impress-media-video-playing`, `impress-media-video-paused`,
`impress-media-audio-playing`, `impress-media-audio-paused`.

Autoplay media is blocked by browsers until a user gesture; the first slide interaction usually
unlocks it. Mention this for kiosk setups.

## Mobile

The mobile plugin adds `body.impress-mobile` and `.prev` / `.next` to adjacent steps. Heavy 3D is
expensive on phones; use it to render only the active neighbourhood:

```css
body.impress-mobile .step { display: none; }
body.impress-mobile .step.active,
body.impress-mobile .step.present,
body.impress-mobile .step.prev,
body.impress-mobile .step.next { display: block; }
```

Caveat: `goto`/`skip`/`bookmark` jumps can make `.prev`/`.next` inaccurate; `.active` is always
correct.

## Forms

The form plugin stops key events from reaching the navigation plugin while a form control is
focused, and blurs controls on step leave. This lets users type `p` in a field without opening the
console. Known limitation: Tab cannot move between form fields, because Tab is reserved for slide
navigation. Design forms to be click-driven, or add explicit "Next field" affordances.

## Extras (Separate Files)

Extras live in `extras/` and are not bundled. Load the script and any CSS before `impress.js` and
`init()`.

### Markdown

```html
<link rel="stylesheet" href="extras/highlight/styles/github.css">
<script src="extras/markdown/markdown.js"></script>
<script src="extras/highlight/highlight.pack.js"></script>
<script src="js/impress.js"></script>
<script>impress().init();</script>
```

```html
<div id="intro" class="step slide markdown" data-x="0" data-y="0">
# Markdown deck

* One bullet
* Another

-----

# Second slide

Five dashes on their own line separate slides.
</div>
```

Behavior:

- Every `.markdown` element is converted during pre-init.
- The separator is exactly five dashes on a line by itself (`^-----$`, multiline).
- Cloned separator slides inherit the original element's classes/attributes, including
  `data-rel-*`. Position the first slide and let relative inheritance flow.
- The first slide keeps the original `id`; later slides get automatic ids.
- Common leading indentation is stripped before parsing.
- Use four-space indented code blocks. The bundled Markdown.js parser does not support triple-
  backtick fences; they render as inline code.
- `data-markdown-dialect="Maruku"` selects a bundled dialect (the default is Gruber's Markdown).
- If `window.marked` exists, it is preferred over the bundled parser; otherwise `window.markdown`
  is used.
- Highlight.js colors `<pre><code>` blocks after conversion.

CDN alternative: extras are a git submodule of impress.js and are **not** published under
`impress.js@2.0.0/extras/...` (that URL returns 404). Load them from the separate
`impress-extras` repository and pin a commit:

```html
<script src="https://cdn.jsdelivr.net/gh/impress/impress-extras@6230c2f/markdown/markdown.js"></script>
<script src="https://cdn.jsdelivr.net/gh/impress/impress-extras@6230c2f/highlight/highlight.pack.js"></script>
<link rel="stylesheet"
      href="https://cdn.jsdelivr.net/gh/impress/impress-extras@6230c2f/highlight/styles/github.css">
```

For offline talks, vendor `extras/` from a recursive clone instead of relying on the CDN:

```bash
git clone --depth 1 --recursive https://github.com/impress/impress.js.git vendor/impress.js
# vendor/impress.js/extras/ now contains markdown/, highlight/, mermaid/, mathjax/
```

### Highlight.js

Load its stylesheet and script. The extras plugin calls `hljs.initHighlightingOnLoad()` and the
rest is automatic for `<pre><code class="language-js">` blocks.

### Mermaid

```html
<link rel="stylesheet" href="extras/mermaid/mermaid.forest.css">
<script src="extras/mermaid/mermaid.min.js"></script>
```

```html
<div class="mermaid">
graph LR
  A[Idea] --> B[Prototype] --> C[Talk]
</div>
```

The extras plugin calls `mermaid.initialize({ startOnLoad: true })`. Diagram text must not contain
HTML that Mermaid would misinterpret; use its own syntax. Give the container a fixed size that
fits your slide.

### MathJax

```html
<script src="extras/mathjax/MathJax.js?config=TeX-AMS_CHTML"></script>
```

MathJax initializes itself; no extras wiring is required. Use `\( … \)` for inline math and
`$$ … $$` for display math. Pick a config that matches the output you want (`TeX-AMS_CHTML`,
`TeX-AMS_SVG`, etc.). The full MathJax tree is large; it is a poor fit for a single-file deck.

## Plugin Events You May Need

| Event | Purpose |
|---|---|
| `impress:autoplay:pause` / `impress:autoplay:play` | Pause/resume autoplay from custom UI. |
| `impress:toolbar:appendChild` | Add a widget to the toolbar (`detail.element`, `detail.group`). |
| `impress:console:registerKeyEvent` | Register a key handler inside the console window. |
| `impress:help:add` | Add a row to the help overlay. |

For custom plugins, the extension points are `impress.addPreInitPlugin(fn, weight)` and
`impress.addPreStepLeavePlugin(fn, weight)`. Pre-init plugins run before core parses steps
(useful for filters like `rel`). Pre-stepleave plugins can rewrite or cancel a transition by
mutating `event.detail` or returning `false`.
