# Troubleshooting

Debug in this order: **console errors → network 404s → step dataset → computed styles → geometry**.
Most impress.js problems are one of: the script did not run, a coordinate is inherited/unset, or a
CSS transform is fighting the camera.

## Quick Diagnostics

```js
// In the browser console after load:
impress.getConfig()                       // resolved width/height/perspective/duration
document.querySelectorAll(".step").length // should equal your slide count
document.body.className                   // expect impress-enabled, not impress-not-supported

Array.from(document.querySelectorAll(".step")).map(function (s) {
  return { id: s.id, x: s.dataset.x, y: s.dataset.y, z: s.dataset.z,
           scale: s.dataset.scale, rotate: s.dataset.rotate || s.dataset.rotateZ,
           relX: s.dataset.relX, relY: s.dataset.relY, relZ: s.dataset.relZ,
           class: s.className };
});
```

Try a direct jump:

```js
impress().goto("overview");
impress().goto(0, 0);   // first step, instant
```

## Blank Page / Nothing Happens

| Cause | Check / fix |
|---|---|
| Script 404 | Network tab. The path is relative to the HTML file, not the CSS file. |
| `impress().init()` missing or ran before `impress.js` | Put both at the end of `<body>`, in order. |
| JS error before init | Console. A typo in an inline script stops the whole block. |
| `#impress` id wrong | Root id must match `impress()` (default `impress`) or pass the id: `impress("root").init()`. |
| No `.step` elements | `document.querySelectorAll(".step").length` is 0. |
| Body still `impress-not-supported` | Feature test failed (old browser) or the script never ran. |
| Browser blocks 3D in a sandboxed iframe | Test the deck in a top-level tab. |

If the page shows the fallback message instead of slides, the browser failed the feature test or
impress.js did not load.

## All Slides Are Stacked on Top of Each Other

Cause: every step resolves to the same coordinates.

- With no `data-x` / `data-y`, the core default is 0.
- With the bundled `rel` plugin, missing coordinates inherit the previous step. A run of steps with
  no coordinates collapses onto the last position.
- A `data-rel-reset` was omitted between sections.

Fixes:

```html
<!-- absolute and explicit -->
<div class="step" data-x="0" data-y="0">1</div>
<div class="step" data-x="2000" data-y="0">2</div>

<!-- or reset at the section boundary -->
<div class="step" data-rel-reset data-rel-x="0" data-rel-y="1200">New row</div>
```

To return to the origin after a 3D step, set zeros explicitly; `data-x="0"` alone does not clear
`z` or rotations.

## Slide Is Offset by a Margin or Starts Off-Center

- A `.step` still has `margin: 20px auto` (common when copying an example). Add:

  ```css
  .impress-enabled .step { margin: 0; }
  ```

- A `.step` has `top`, `left`, `position: fixed`, or a `transform` in CSS. Remove it; impress.js
  owns positioning.
- You changed the root's target size but not the slide dimensions/pitch.

## `width: 100%` Collapses to Nothing

The step's parent is the zero-size canvas impress.js creates. Percentage sizes have no reference.
Use pixel dimensions (or size an inner element with `width: 100%` inside a fixed-size step).

## Slide Content Is Clipped or Overflows

- The step's fixed width/height is smaller than its content. Either increase the step or reduce the
  content; do not add `overflow: auto` to a slide the camera is showing.
- Padding is included only if `box-sizing: border-box`. Set it globally:

  ```css
  *, *::before, *::after { box-sizing: border-box; }
  ```

- Fixed target size differs from the design size. Check `data-width`/`data-height` and `.step`
  dimensions against the same reference.
- Browser zoom is not 100%. Reset it before judging layout.
- Long words don't wrap. Add `overflow-wrap: anywhere` on headings/paragraphs.

## Camera Moves but the Target Step Is Invisible

- The step is behind another plane in z. Check `data-z` and overlap.
- `.future` / `.past` CSS hides it, and the transition completes before `.present` / `.active` is
  added. Avoid `display: none` on the incoming step; use opacity or a transform that can animate.
- The step is rotated edge-on (90°/270° mismatch). Verify the rotation sign/multiple.
- The step is scaled to 0 or has a missing `data-scale`.
- The step is outside the camera frustum because its coordinates are far from the previous step;
  the camera still travels there, but a huge jump can look like a flash. Use an intermediate step
  or an overview.

## Transitions Are Too Fast, Too Slow, or Jerky

- `data-transition-duration` is milliseconds. `1000` = 1 second, not 1 ms.
- Per-step `data-transition-duration` overrides the root. Check the target step, not only the root.
- The camera uses a two-part transition (scale and translate/rotate, offset in time). Large zoom
  differences feel slower. Keep scale steps ≤ 4x per move, or add intermediate steps.
- Heavy content (large images, blur, shadows, many layers) causes dropped frames. Simplify.
- `prefers-reduced-motion` makes transitions instant by design; test with that setting off.

## 3D Face Is Mirrored, Sideways, or Disappears

- A rotation is off by 90° or 180°. Compare against the cube recipe in `layouts.md`.
- Top/bottom faces need a compensating `data-rotate-z` of ∓90° to keep text upright.
- `backface-visibility: hidden` hides a face viewed from behind. Remove it while debugging.
- The plane intersects another face; move it outward along its normal.
- A rotation order change (`data-rotate-order`) can land in a different orientation. Keep `xyz`
  unless you deliberately need another order.
- If only the text is mirrored but the plane looks right, the element is being viewed from the back;
  rotate the face 180° around Y (or fix the translation sign).

## Text Is Blurry or Shimmers During Motion

- CSS 3D rasterizes at a scale; fractional scales and rotations soften text. Use larger type,
  integer-ish scales, and avoid tiny rotations on text planes.
- Remove `filter: blur()`, large `box-shadow`, and semi-transparent overlays from animated layers.
- `will-change: transform` on many elements can increase memory pressure; scope it.
- Very large surfaces (e.g., a 6000px overview) may rasterize poorly when zoomed out. Simplify
  content at overview scale or hide it on the overview.
- Check device pixel ratio and browser zoom; a 125% OS scale can soften everything.

## Links, Buttons, and Forms Do Not Respond

- **3D layering:** another step's plane may be in front. Check z-order and `pointer-events`.
- **Pointer-events workaround:** decks often set `body { pointer-events: none }` and re-enable only
  `#impress` and the toolbar. A control outside those selectors becomes dead:

  ```css
  .impress-enabled { pointer-events: none; }
  .impress-enabled #impress,
  .impress-enabled #impress-toolbar { pointer-events: auto; }
  ```

  Add your control's container to the `auto` list.

- **Navigation plugin intercepts clicks:** it treats a click on an inactive step or an internal
  `#` link as a `goto`. An `<a href="#...">` used as a button will navigate. Use a `<button>` or
  `href="#"` with `preventDefault`, or point to a real URL.
- **Form plugin:** keys are stopped from reaching navigation while a control is focused. This is
  intended. Tab cannot move between fields (a known limitation).
- **Overlay covering everything:** the empty overview step or a full-bleed background step may sit
  on top. Set `pointer-events: none` on purely decorative steps.

## Keyboard Navigation Does Not Work

- `impress.js` must be loaded and `init()` called; navigation is a plugin inside it.
- A focused form field swallows keys by design; click the slide background first.
- Browser/OS shortcuts win when Ctrl/Alt/Meta is held.
- A custom `keydown` handler may call `preventDefault()`; check the console.
- If you removed the navigation plugin from a custom build, re-add it or wire your own `next()` /
  `prev()` handlers.
- On a presenter remote, PageUp/PageDown are the reliable keys; some remotes send F5/Esc, which may
  trigger fullscreen instead.

## Bookmark Hotkeys Do Nothing

- The `bookmark` plugin may not be in the prebuilt `js/impress.js` you are loading, even though it
  exists in `src/plugins/bookmark/` and in `build.js`. Check:

  ```bash
  grep -c "bookmark" js/impress.js
  ```

  If it is `0`, rebuild the distribution or load `src/plugins/bookmark/bookmark.js` before
  `impress().init()`.
- The target step must have an `id`.
- Use both key and code styles (`a`, `Digit1`, `KeyA`). Avoid reserved navigation keys.
- If another key handler calls `preventDefault()` or stops propagation, the bookmark listener may
  never run.

## Speaker Console Issues

- `P` opens a popup; popup blockers may silently block it. Allow popups for the origin.
- Notes are missing: each note must be `<div class="notes">` **inside** a step, and CSS must hide
  `.notes` in the main deck (the console reads the same DOM).
- Console shows the wrong slide: test with the deck served over HTTP, not `file://`.
- Popup opens but is blank: check that the deck's CSS/JS assets are reachable from the new window's
  origin.
- `R` resets the console timer; it only works inside the console window.

## Markdown Slides Show Raw Text

- The `.markdown` class is missing on the container.
- `extras/markdown/markdown.js` is not loaded before `impress.js` / `init()`.
- A separator is not exactly five dashes (`-----`) on its own line. More or fewer dashes won't
  split.
- The Markdown parser was not detected: check `window.markdown` or `window.marked` in the console.
- Indentation is inconsistent; the plugin strips the common leading whitespace, but mixed tabs and
  spaces can confuse it.
- Triple-backtick fences are not supported by the bundled Markdown.js parser. Use a four-space
  indented code block instead.
- The `data-markdown-dialect` value is not one of the bundled dialects (`Maruku` is available).
- Literal HTML in the Markdown text is parsed by the browser **before** Markdown runs. Writing
  `` `<pre><code>` `` in the HTML source creates real elements, so the code-span text disappears.
  Avoid literal tag syntax in prose; use an indented code block or describe the element by name.
  Raw HTML blocks are intentional Markdown input, not escaped text.

## Mermaid, Highlight, or MathJax Does Nothing

- Extras are not bundled in `js/impress.js`. Load their script tags explicitly.
- Load extras **before** `impress().init()`; the extras plugin converts Markdown and initializes
  Mermaid during pre-init.
- Mermaid: the element must have `class="mermaid"` and valid Mermaid syntax. Check the console for
  parse errors.
- Highlight.js: the element must be `<pre><code>…</code></pre>`, and its stylesheet must be loaded
  for visible colors.
- MathJax: use the config query string (`MathJax.js?config=TeX-AMS_CHTML`), and wait for its
  asynchronous typesetting before screenshotting.
- If using a CDN, pin a version and verify the file path exists in the repository tag.

## Autoplay Does Not Advance

- Value is seconds. `data-autoplay="10"` is 10 seconds.
- A per-step `data-autoplay="0"` disables it on that step.
- The plugin may be paused via the toolbar or an `impress:autoplay:pause` event.
- A `class="stop"` step intentionally blocks `next()`.
- Substep steps consume `next()` calls; autoplay reveals one substep per interval, which may feel
  like it is stuck.
- Media autoplay policies can block video, but not slide autoplay.

## Video or Audio Keeps Playing After Leaving the Step

- Set `data-media-autopause="true"` or `data-media-autostop="true"` on the step or root.
- If both are undefined, the plugin mirrors the autoplay setting; set them explicitly.
- A media element inside a step that is not a descendant of the active step is not managed.
- `autostop` resets to the beginning; `autopause` resumes where it left off.

## Mobile Looks Broken or Runs Slowly

- Use the mobile CSS to render only active/prev/next steps.
- Reduce 3D complexity, large images, shadows, and blur.
- Test in the actual mobile browser; desktop responsive mode does not reproduce GPU limits.
- Swipe conflicts with page scroll? Body overflow is hidden by impress.js; check custom CSS.
- iOS may require a user gesture before media plays.

## Fonts Look Wrong or Fall Back

- Web fonts loaded from a CDN fail offline. Vendor the font files and use `@font-face`, or use a
  system stack.
- `@import` in CSS delays rendering; prefer `<link>` tags and preload critical fonts.
- Font files blocked by `file://` CORS: serve over HTTP.

## Print / PDF Is a Mess

impress.js is a screen runtime with absolute transforms. Use the print override in
`styling-motion.md` or capture screenshots per step. Do not expect `Ctrl+P` to produce the deck
without extra CSS. Enable background graphics in the print dialog.

## Dynamic Content Does Not Appear

`goto()` re-reads step elements and coordinates on every transition, so adding/removing steps or
changing `data-*` attributes is supported. However:

- New steps need an `id` (or will get an auto id based on index).
- The step must be inside the root and have `class="step"`.
- Re-run `impress().goto(...)` to pick up the change.
- Do not write styles or classes on the root/canvas that impress.js manages.
- For a large DOM rewrite, call `impress().tear()`, change the DOM, then `impress().init()` again.

## Hash/URL Navigation Does Nothing

- The id in the link must match a step id exactly. Auto ids are `step-1`, `step-2`, … in DOM order.
- Links use `#id`; the runtime writes `#/id`. Both work, but `#/id` avoids native scrolling.
- If the deck is inside an iframe, the hash may belong to the parent page. Test the deck directly.
- A custom router or smooth-scroll library may intercept hash changes; remove it or integrate with
  `impress:stepenter`.

## You Changed `src/` and Nothing Changed in the Browser

`js/impress.js` is generated. Editing `src/impress.js` or a plugin does nothing until you run:

```bash
node build.js
```

Then hard-reload (cache). For deck authoring, there is no build step at all; edit HTML/CSS only.

## Structural Validator

```bash
python3 <skill-dir>/scripts/validate_deck.py index.html
```

It reports errors/warnings for the common structural mistakes. It does not replace opening the deck
in a browser: geometry and visual overlap still need human eyes.
