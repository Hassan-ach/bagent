# impress.js API Reference

Reference for the core behavior a deck author actually touches. Based on the 2.0.0 source in this
repository.

## 1. Document Structure

```html
<body class="impress-not-supported">
  <div class="fallback-message">…</div>

  <div id="impress" data-width="1920" data-height="1080">
    <div class="step" data-x="0" data-y="0">First step</div>
    <div class="step" data-x="2000" data-y="0">Second step</div>
  </div>

  <div id="impress-toolbar"></div>
  <div class="impress-progressbar"><div></div></div>
  <div class="impress-progress"></div>
  <div id="impress-help"></div>

  <script src="js/impress.js"></script>
  <script>impress().init();</script>
</body>
```

- `#impress` is the root. It can be any element with that id if you pass `impress("id")`.
- All presentation content must be inside the root. Content outside is not transformed.
- `impress().init()` must run after the root and steps exist in the DOM. Putting the script at the
  end of `<body>` is the simplest reliable pattern.
- The root's children are moved into an internal zero-size `div` canvas. This is why percentage
  sizing on steps does not work.

## 2. Root Attributes

| Attribute | Default | Meaning |
|---|---|---|
| `data-width` | `1920` | Target design width in px. CSS should be authored as if the viewport is this wide. |
| `data-height` | `1080` | Target design height in px. |
| `data-max-scale` | `3` | Upper bound on window scaling. Set `1` to never enlarge content on big screens. |
| `data-min-scale` | `0` | Lower bound on window scaling. `0` means no minimum. |
| `data-perspective` | `1000` | CSS perspective in px. `0` disables 3D perspective for a flat deck. |
| `data-transition-duration` | `1000` | Default transition in ms. Can be overridden per step. |
| `data-autoplay` | none | Seconds between automatic `next()` calls; `0` disables. |
| `data-media-autoplay` etc. | none | Media defaults inherited by steps and media elements. |

Older decks often use `data-width="1024" data-height="768"` because those were the pre-1.2
defaults. Do not mix design targets: pick one and size all steps against it.

Window scaling is `min(innerWidth / data-width, innerHeight / data-height)`, clamped by
`data-min-scale` / `data-max-scale`. The canvas is centered in the window, so a deck designed at
16:9 will letterbox on a 4:3 projector rather than reflow.

## 3. Step Attributes

A step is any element inside the root with `class="step"`. Its content is positioned with the
element's center at the configured coordinates.

| Attribute | Default | Meaning |
|---|---|---|
| `id` | auto `step-N` | URL fragment and `goto()` identifier. Always set a meaningful, unique id. |
| `data-x` | `0` / inherited | Center X in px. Positive is right. |
| `data-y` | `0` / inherited | Center Y in px. Positive is down. |
| `data-z` | `0` / inherited | Center Z in px. Negative moves away from the camera. |
| `data-scale` | `1` | Canvas size multiplier. The camera scales by `1 / data-scale`, so active content renders at normal size while occupying more canvas. |
| `data-rotate` | `0` | Alias for `data-rotate-z`. Degrees clockwise. |
| `data-rotate-x` | `0` | Rotation around X axis, degrees. |
| `data-rotate-y` | `0` | Rotation around Y axis, degrees. |
| `data-rotate-z` | `0` | Rotation around Z axis, degrees. |
| `data-rotate-order` | `xyz` | Order in which rotations are applied. Each of x/y/z may appear once. |
| `data-transition-duration` | root value | Transition time into this step, ms. |
| `data-autoplay` | root value | Seconds on this step before auto-advance; `0` disables. |

Coordinates are the **center**, not the top-left. A step with width 1800 at `data-x="0"` spans
x = -900 … +900.

Rotation order matters because each rotation is relative to the element's already-rotated frame.
`data-rotate-order="zyx"` can reach orientations that `xyz` cannot; see the 3D-rotations example.

## 4. Relative Positioning (`rel` plugin)

`rel` is included in the distributed `js/impress.js` and runs before init. It changes the default
for `data-x` / `data-y` / `data-z` from `0` to "inherit the previous step".

| Attribute | Meaning |
|---|---|
| `data-rel-x`, `data-rel-y`, `data-rel-z` | Offset from the previous step (or `data-rel-to` step). |
| `data-rel-rotate-x/y/z` | Rotation offset from the reference step. |
| `data-rel-to="step-id"` | Use that earlier step as the reference. Only earlier steps are allowed. |
| `data-rel-position="relative"` | Apply offsets in the previous step's rotated coordinate frame. Inherited by later steps. Default is `absolute` (world axes). |
| `data-rel-reset` | Equivalent to zeroing `rel-x/y/z` and `rel-rotate-x/y/z` for this step. Absolute position still inherits unless set. |
| `data-rel-reset="all"` | Also prevents rotation inheritance / applies zero rotations for the relative calculation. |

Units may be plain px or screen-relative:

```html
<div class="step" data-rel-x="1.5w" data-rel-y="1h">
```

`w` is the target width and `h` the target height.

Critical interactions:

- Setting the matching absolute attribute (`data-x`, `data-y`, `data-z`, or a rotation) ignores
  that relative value **and resets inheritance** for it.
- To return to the origin after a step with a non-zero coordinate, set the absolute value
  explicitly (`data-x="0" data-y="0" data-z="0"`). `data-rel-reset` only zeros the *relative*
  offsets; it does not reset an inherited absolute position.
- `data-rel-x` alone does not reset `y` or `z`; they continue to inherit. This is a feature for
  linear decks and a bug source when mixing layouts. Use `data-rel-reset` at section boundaries
  to stop relative drift, then add absolute zeros if the next section must start at the origin.
- With `data-rel-position="relative"` and `data-rel-to`, rotations and offsets are inherited from
  the referenced step too.

Legacy decks written before `rel` existed may need explicit zeros where they relied on
"missing = 0".

## 5. CSS State Classes

### On step elements

| Class | When |
|---|---|
| `.future` | Not yet visited. Added to all steps at init. |
| `.present` | Currently displayed. Replaces `.future` / `.past` on entry. |
| `.past` | Visited at least once. |
| `.active` | The step at the center of the camera right now. |

`.present` is the right hook for entrance animations. `.active` is the right hook for the "current
slide is opaque" treatment. They are usually the same step, but `.present` persists until the next
step is entered while `.active` flips at the start of the transition.

### On `<body>`

| Class | Meaning |
|---|---|
| `impress-not-supported` | Browser lacks required features. Add it in HTML for no-JS fallback; impress.js removes it on success. |
| `impress-supported` | Features passed. |
| `impress-disabled` | Before `init()` completes. |
| `impress-enabled` | After `init()`. Use this to scope presentation-only styles and to neutralize the fallback layout. |
| `impress-on-<step-id>` | The current step id, e.g. `impress-on-overview`. Enables global styling and "show only on this step" effects. |
| `impress-mobile` | Mobile plugin detected a mobile OS. |
| `impress-mouse-timeout` | Mouse idle for 3 seconds; removed on movement/click/touch. |
| `impress-media-video-playing`, `impress-media-video-paused`, `impress-media-audio-playing`, `impress-media-audio-paused` | Media plugin state for the current step. |

Example — reveal the whole deck on the overview step:

```css
.impress-enabled .step { opacity: .25; }
.impress-enabled .step.active { opacity: 1; }
.impress-on-overview .step { opacity: 1; cursor: pointer; }
```

## 6. JavaScript API

```js
var api = impress();          // default root id "impress"
var api = impress("root");    // custom root id
```

`impress()` returns a cached instance per root id. Calling it again does not reinitialize.

| Method | Behavior |
|---|---|
| `api.init()` | Initializes the presentation. Triggers `impress:init` on the root. Safe to call once. |
| `api.goto(target, [duration])` | Go to a step by index (negative counts from the end), id string, or element. Returns the step element or `false`. Optional duration in ms. |
| `api.next([event])` | Next step in document order, wrapping to the first. |
| `api.prev([event])` | Previous step, wrapping to the last. |
| `api.swipe(pct)` | Semi-internal; animates a partial swipe between `-1` and `1`. Used by the touch plugin. |
| `api.tear()` | Removes impress.js DOM changes and forgets the instance. Use before substantial DOM rewrites, then `init()` again. |
| `api.lib` | Internal utilities (`util`, `gc`, `rotation`) used by plugins. Not a stable app API. |

`impress.getConfig()` returns the resolved root configuration after init.

`goto()` re-reads all step attributes before every transition. That means you can add/remove steps
or change coordinates at runtime and the next `goto()` picks them up. Prefer setting attributes
over writing styles inside the root.

## 7. Events

| Event | Target | Detail |
|---|---|---|
| `impress:init` | root (`#impress`) | `{ api }` — the same object `impress()` returns. |
| `impress:stepenter` | entered step | Fired after the transition completes. |
| `impress:stepleave` | left step | `{ next }` — the step about to be entered. Fired when the transition starts. |
| `impress:steprefresh` | current step | Fired on every `goto`, including a redraw of the same step after resize. |
| `impress:help:add` | document | Plugins add rows to the help dialog. |

Listening pattern:

```js
document.addEventListener("impress:init", function (event) {
  var api = event.detail.api;
  console.log("initialized", event.target.id);
});

document.getElementById("impress").addEventListener("impress:stepenter", function (event) {
  console.log("entered", event.target.id);
});
```

Events bubble, so `document` works. Use the api from `event.detail.api` rather than calling
`impress()` again inside plugins.

## 8. URL and Deep Links

- During the presentation the URL hash is set to `#/<step-id>` after each step enter.
- `#/` is used deliberately so the browser does not scroll to the element before impress.js runs.
- Links such as `<a href="#demo-2">` are intercepted by the navigation plugin and call `goto()`;
  they also work as ordinary anchors in the no-JS fallback.
- `window.location.hash = "#/overview"` and hash changes navigate.
- Give important backup slides stable ids so they can be linked from Q&A.

## 9. Fallback / Progressive Enhancement

Add `class="impress-not-supported"` to `<body>` manually so no-JS visitors get a readable linear
document. impress.js swaps it for `impress-supported` when the browser passes its feature test.

```css
.impress-not-supported .fallback-message { display: block; }
.impress-supported .fallback-message { display: none; }

.impress-not-supported #impress { max-width: 70ch; margin: 0 auto; }
.impress-not-supported .step {
  display: block;
  position: static;
  width: auto;
  height: auto;
  margin: 2rem 0;
  opacity: 1;
}
```

Do not hide all steps behind `.future`/`.present` CSS without a fallback path.

## 10. Build, Version, Browser Support

- Runtime requirement: a modern browser with CSS 3D transforms, CSS transitions, `classList`, and
  `dataset`. Chrome, Firefox, and Safari are the reliable targets; legacy IE is not a target for
  new decks even though some versions reportedly render them.
- No framework, no jQuery, no runtime dependency.
- `js/impress.js` is a generated concatenation of `src/impress.js`, `src/lib/*`, and the default
  plugins. Do not hand-edit it if you can edit `src/` and run `node build.js`.
- Build (only for library changes):

```bash
npm install
node build.js      # writes js/impress.js, js/impress.min.js, js/impress.min.js.map
npm run all        # build + karma tests + lint
node build.js      # also regenerates examples/index.html
```

- This checkout identifies itself as version 2.0.0. Pin that version in CDN links. The package
  metadata is older than the source header, so trust the CDN tag or the source version, not
  `package.json`.
- `file://` works for a simple deck; use a local HTTP server when loading fonts, media, or extras.

## 11. Embedding in Another Page

impress.js is page-global by design: it sets `html`/`body` height, hides body overflow, computes
scale from `window.innerWidth` / `innerHeight`, and writes `impress-*` classes to `<body>`. Putting
a deck inside a small `<div>` will not make it scale to that div; it scales to the window.

For embedding, use an `<iframe>` sized to the deck's aspect ratio (for example 16:9) and give the
iframe its own document. This isolates the body classes, hash, keyboard handlers, and scrolling.
Multiple roots on one page are technically possible with `impress("rootA")` / `impress("rootB")`,
but body state is shared and only one deck can be the active "page"; iframes are the reliable
isolation boundary.
