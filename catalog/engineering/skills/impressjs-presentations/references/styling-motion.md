# Styling, Motion, Accessibility, Export

impress.js supplies positioning and camera transitions only. Every visual decision is yours. This
is a feature: a deck can look like a conference keynote, a technical diagram, a magazine spread, or
a museum wall. It also means there is no default style to fall back on.

## 1. CSS Architecture

Keep three layers separate:

1. **Surface** — `body`: the color/pattern seen between slides. This is the "world" background.
2. **Slide** — `.slide` (or another class on the step): the card/plane the audience reads.
3. **Content** — headings, body, figures, code, charts inside the slide.

Do not put visual styling on `.step` itself beyond sizing, because impress.js writes inline
transform/position styles to it:

```css
.step {
  position: relative;
  box-sizing: border-box;
  width: 1800px;
  height: 1000px;
  margin: 0;
  padding: 72px 96px;
}
```

The `margin: 0` matters. Examples that use `margin: 20px auto` rely on `.impress-enabled .step {
margin: 0 }` to remove it at runtime. If you copy an example and drop that rule, every step is
offset by its margin.

Use an inner wrapper when you need a transform:

```html
<div class="step" data-x="0" data-y="0">
  <div class="slide-inner">…</div>
</div>
```

```css
.slide-inner { transform: translateZ(40px); }
```

Never do this on `.step`; it fights the camera transform.

## 2. Surface and Depth

A presentation reads better when the surface has a subtle identity rather than pure white or pure
black:

```css
:root {
  --paper: #f6f2ea;
  --ink: #16181d;
  --muted: #5c6370;
  --accent: #c2410c;
  --line: rgba(22, 24, 29, .14);
}

body {
  background:
    radial-gradient(1200px 800px at 15% 0%, #fffaf2 0%, transparent 60%),
    repeating-linear-gradient(0deg, transparent 0 39px, rgba(22,24,29,.035) 39px 40px),
    var(--paper);
  color: var(--ink);
  font-family: ui-sans-serif, system-ui, -apple-system, "Segoe UI", sans-serif;
}
```

For 3D decks, the surface is visible around the cube/ring. A dark, low-contrast environment makes
the planes feel like objects in space:

```css
body { background: #070a12; color: #e8ecf5; }
.face { background: #101827; border: 1px solid rgba(255,255,255,.12); }
```

Avoid high-frequency background patterns behind text; they shimmer during camera movement.

## 3. Typography at Presentation Scale

Design against the target resolution, not a laptop viewport. At 1920x1080:

| Element | Suggested size |
|---|---|
| H1 / title | 110–160px |
| H2 | 72–96px |
| Body | 40–56px |
| Caption / source | 24–32px |
| Code | 28–36px, monospace |
| Notes | any; hidden from the deck |

Rules:

- One headline per slide. If the headline needs a comma, it is probably two slides.
- Maximum ~6 bullets, ~12 words per bullet.
- Body line-height 1.35–1.6; headings 1.05–1.2.
- Keep line length 45–75 characters; use a max-width on paragraph wrappers.
- Use a real type scale (ratio 1.25–1.5), not arbitrary sizes.
- For offline talks, prefer a system font stack. Web fonts require network or local installation.
- Avoid thin weights; projectors blur them. Use 400 for body, 600–800 for headings.

```css
.slide h1 { font-size: 128px; line-height: 1.05; letter-spacing: -.03em; margin: 0 0 .35em; }
.slide h2 { font-size: 84px;  line-height: 1.1;  letter-spacing: -.02em; margin: 0 0 .5em; }
.slide p, .slide li { font-size: 48px; line-height: 1.45; }
.slide .caption { font-size: 28px; color: var(--muted); }
```

Use `em`/`rem` inside the slide if you want a single scale control; `rem` is relative to the
document root, not the step, so `em` is usually more predictable inside a slide.

## 4. Layout Inside a Slide

Since the slide is a fixed pixel canvas, CSS grid is the cleanest layout tool:

```css
.slide {
  display: grid;
  grid-template-rows: auto 1fr auto;
  gap: 32px;
}

.slide .body { align-self: center; }
.slide .foot { align-self: end; font-size: 28px; color: var(--muted); }
```

Two-column slides:

```css
.slide.split { grid-template-columns: 1.1fr .9fr; grid-template-rows: auto 1fr; }
.slide.split .visual { align-self: center; justify-self: end; max-width: 100%; }
```

Avoid positioning content with absolute coordinates inside a slide unless it is decorative; the
slide itself is already positioned, and nested absolute layout becomes brittle when content
changes. Use grid/flex for everything that carries meaning.

## 5. Step States and Motion

impress.js gives each step one of three persistent classes and one active class:

- `.future` — not visited
- `.present` — currently on screen (persists during the transition out)
- `.past` — visited
- `.active` — currently at the camera center

Use `.present` for entrance animations:

```css
.rise {
  opacity: 0;
  transform: translateY(48px);
}
.present .rise {
  opacity: 1;
  transform: none;
  transition: opacity .7s ease, transform .7s cubic-bezier(.2, .8, .2, 1);
}
```

Stagger with a delay:

```html
<p class="rise" style="transition-delay:.10s">First</p>
<p class="rise" style="transition-delay:.22s">Second</p>
<p class="rise" style="transition-delay:.34s">Third</p>
```

Or in CSS:

```css
.present .rise:nth-child(2) { transition-delay: .12s; }
.present .rise:nth-child(3) { transition-delay: .24s; }
```

Keep entrance motion short (400–800ms). The camera transition is already moving; long content
animations stack into nausea.

### Direction-aware motion

The deck knows the current step via `body.impress-on-<id>`, so you can animate differently per
slide:

```css
/* Only on the "results" step: bars start short, then grow when the step is active. */
.impress-on-results .step.active .bar {
  transform: scaleY(1);
  transition: transform 1.2s cubic-bezier(.2, .8, .2, 1);
}
.bar { transform: scaleY(.2); transform-origin: bottom; }
```

### Substeps

Substeps are a separate, discrete reveal mechanism. Do not also animate them with `.present`; pick
one.

```css
.substep { opacity: 0; transform: translateX(-16px); transition: opacity .35s, transform .35s; }
.substep.substep-visible { opacity: 1; transform: none; }
```

### Continuous/decorative animation

CSS keyframes on inner elements are fine, but pause them when the step is not present:

```css
.orbit { animation: spin 18s linear infinite; animation-play-state: paused; }
.present .orbit { animation-play-state: running; }
```

This saves battery and avoids distracting motion on other slides.

## 6. 3D Styling

- Give faces a background and a border. A transparent plane with text is hard to read and hard to
  perceive in 3D.
- Use `backface-visibility: hidden` only when you are certain each face is viewed from the front;
  otherwise a face can disappear.
- `transform-style: preserve-3d` is already set by impress.js on steps; do not override it.
- Large `box-shadow` and `filter: blur()` on transformed planes are expensive and can rasterize
  poorly at high scale. Prefer borders, gradients, and subtle shadows.
- Text on a rotated plane can appear blurry. Increase font size and avoid fractional rotations.
- For a cube/ring, use a consistent face treatment (same radius, border, padding) so the geometry
  reads.

```css
.face {
  background: linear-gradient(160deg, #131a2a, #0b101b);
  border: 1px solid rgba(255,255,255,.14);
  border-radius: 24px;
  box-shadow: 0 30px 80px rgba(0,0,0,.45);
  padding: 64px;
}
```

## 7. Motion Performance

The camera animates a few large layers. Expensive content inside those layers hurts every
transition.

- Compress and preload images; use `width`/`height` attributes to avoid layout shifts.
- Avoid animating `filter`, `box-shadow`, `width`, or `height` during camera moves.
- Prefer `opacity` and `transform` for content animation.
- Add `will-change: transform, opacity` only to elements that are actively animating; remove it
  afterwards or scope it to `.present`.
- Keep the number of visible steps reasonable. The `mobile` plugin + CSS can hide non-neighbours
  on phones; on desktop, opacity is usually enough.
- Use `loading="lazy"` for below-the-fold images, but not for the first slide's hero image.
- Test with the real projector resolution; a 4K deck with huge PNGs can stutter on a laptop.

## 8. Accessibility

impress.js is a visual, motion-heavy runtime. Treat accessibility as a parallel deliverable, not a
CSS afterthought.

### Must-do

- Keep the DOM in reading order.
- Add `class="impress-not-supported"` to `<body>` and provide readable fallback CSS so no-JS and
  unsupported browsers still get the content.
- Add meaningful `alt` text to images; mark decorative images `alt=""`.
- Maintain contrast: 4.5:1 for body text, 3:1 for large text and UI boundaries.
- Do not encode meaning in color alone; pair with text, shape, or labels.
- Caption video and provide a transcript for audio.
- Keep focus styles visible on links/buttons.
- Use `prefers-reduced-motion` to make camera moves and content animation effectively instant.

```css
@media (prefers-reduced-motion: reduce) {
  #impress,
  #impress > div,
  .step,
  .step * {
    transition-duration: 1ms !important;
    transition-delay: 0ms !important;
    animation-duration: 1ms !important;
    animation-iteration-count: 1 !important;
  }
}
```

### Keyboard trap warning

The navigation plugin reserves **Tab** for slide navigation (to prevent focus-scroll breaking the
camera position). That means keyboard-only users cannot tab through links inside slides. If the deck
contains critical interactive content:

- provide a linear/no-JS version, or
- add an explicit accessible navigation mode that restores Tab inside the active step, or
- keep interactive controls to non-essential extras and document the keyboard shortcuts.

Do not claim full WCAG conformance for a deck that hijacks Tab and has no alternative.

### Reduced cognitive load

Spatial decks can disorient. Offer an overview step, keep the main path monotonic, and avoid
gratuitous rotation. For audiences sensitive to motion, reduced-motion mode should also disable
autoplay and decorative loops.

## 9. Print and PDF

A browser print of a live deck is not reliable: steps are absolutely positioned, transformed, and
scaled by JS. Two approaches work:

### A. Print stylesheet (handout)

Add a print override that linearizes the deck:

```css
@media print {
  @page { size: 297mm 167mm; margin: 0; } /* 16:9 A4 landscape-ish */

  html, body { height: auto !important; overflow: visible !important; background: #fff !important; }
  #impress, #impress > div {
    position: static !important;
    transform: none !important;
    perspective: none !important;
    width: auto !important;
    height: auto !important;
    top: auto !important;
    left: auto !important;
  }

  .step {
    position: static !important;
    transform: none !important;
    width: 100% !important;
    height: auto !important;
    min-height: 160mm;
    margin: 0 !important;
    padding: 18mm 22mm !important;
    opacity: 1 !important;
    page-break-after: always;
    break-after: page;
  }

  .step:last-child { page-break-after: auto; break-after: auto; }

  #impress-toolbar, .impress-progressbar, .impress-progress,
  #impress-help, .fallback-message { display: none !important; }

  .notes { display: none !important; }
}
```

This prints every step in DOM order. The inline transform on steps needs `!important` to override;
verify in Chrome and Firefox. Backgrounds are often disabled in print dialogs; enable "Background
graphics" or accept a white-background handout.

### B. Screenshot/PDF export

For pixel-perfect slides, navigate to each step and capture a screenshot at the target resolution,
then assemble a PDF. This preserves gradients, transparency, and motion's final state. It requires
a browser automation tool or a manual capture pass.

Do not promise a one-click PDF from the presentation runtime; plan the export path when the deck
is commissioned.

## 10. Theming with CSS Variables

A small token set keeps a deck coherent:

```css
:root {
  --paper: #f6f2ea;
  --ink: #16181d;
  --muted: #5c6370;
  --accent: #c2410c;
  --accent-2: #0f766e;
  --radius: 28px;
  --gap: 32px;
  --font-display: "Iowan Old Style", "Palatino Linotype", Georgia, serif;
  --font-body: ui-sans-serif, system-ui, -apple-system, "Segoe UI", sans-serif;
  --font-mono: ui-monospace, "SFMono-Regular", Menlo, Consolas, monospace;
}
```

Use the accent sparingly: one highlighted number, one rule, one keyword per slide. A deck where
every element is accented has no hierarchy.

## 11. Styling Pitfalls

| Pitfall | Consequence |
|---|---|
| Styling `.step` with `transform` | Camera and content transforms conflict |
| `width: 100%` on `.step` | Collapses because the canvas parent is zero-sized |
| `margin: auto` on `.step` without the enabled override | Every slide is offset from its coordinate |
| Huge `box-shadow`/blur on faces | Rasterization artifacts, stutter during transitions |
| Tiny text "to fit more" | Unreadable from the back of the room; split the slide |
| Low-contrast accent text | Fails accessibility and projectors wash it out |
| Animating everything on every step | Visual noise; the camera move is the main motion |
| Forgetting `.notes { display:none }` | Notes appear on the projected slide |
| Relying on hover | Touch devices and clickers cannot hover |
| Hiding `.future`/`.past` with `display:none` | The incoming step may be invisible during the transition |
