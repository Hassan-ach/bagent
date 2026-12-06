# Layouts and 3D Geometry

Everything in impress.js is a camera move. A "slide" is a plane at `(x, y, z)` with a rotation and
a scale; the camera moves to the inverse of that state. Layout is therefore two questions:

1. Where do I put each step in world space?
2. What should the camera see on the way there?

## 1. The Coordinate System

```
        +------------------ +x
        |
        |
       +y
       /
      /
    +z  (toward the viewer)
```

- `+x` is right, `+y` is down, `+z` is toward the viewer.
- `data-x`, `data-y`, `data-z` position the **center** of the step.
- `data-z="-3000"` pushes a step far away; `data-z="500"` brings it closer.
- `data-scale="4"` makes a step occupy four times the canvas area of a scale-1 step. The camera
  scales by `1/4`, so the active step still appears at normal size; scale changes hierarchy and
  how much of the canvas the camera sees, not the font size on screen.
- `data-rotate="90"` rotates the step 90° clockwise around Z (screen normal).
- `data-rotate-x`, `data-rotate-y` tilt the plane in 3D.
- `data-perspective` controls how strong the 3D foreshortening feels. Lower values (500) are more
  dramatic; 1000 is the default; 0 removes perspective entirely.

Depth and scale are independent. `z` changes distance and perspective distortion; `scale` changes
how much canvas the step occupies and therefore the camera's field of view. For a flat 2D deck,
keep `z=0`, rotations at 0, and `data-perspective="0"` if you want to be certain no 3D creeps in.

## 2. Design Target and Step Size

Pick a target resolution and stay consistent:

```html
<div id="impress" data-width="1920" data-height="1080" data-max-scale="3">
```

For a classic 16:9 deck:

- step width 1800, height 1000 (60px breathing room on all sides at 1920x1080)
- horizontal pitch 2000, vertical pitch 1200 (200px gutters)
- content padding 72–96px
- body copy 40–56px, h1 96–140px, h2 64–88px at this design size

The pitch must be **larger than the step** in the direction you are traveling, otherwise slides
overlap when viewed from the overview. A 10–15% gutter is enough for a dense grid; 20% is safer for
a spatial deck where the camera passes near other slides.

Do not use percentages for step dimensions. The root's children are wrapped in a zero-size
canvas; `width: 100%` resolves to zero.

## 3. Classic Deck (Linear, Flat)

Use absolute coordinates generated from the grid formula:

```
x = column * pitchX
y = row    * pitchY
```

A three-column, two-row deck:

```html
<div id="s1" class="step" data-x="0"    data-y="0">…</div>
<div id="s2" class="step" data-x="2000" data-y="0">…</div>
<div id="s3" class="step" data-x="4000" data-y="0">…</div>
<div id="s4" class="step" data-x="0"    data-y="1200">…</div>
<div id="s5" class="step" data-x="2000" data-y="1200">…</div>
<div id="s6" class="step" data-x="4000" data-y="1200">…</div>
```

Reading order is left-to-right, then next row. The camera's path will snake or cut diagonally
depending on the order of elements; if you want a clean snake, order the HTML as
`0,0 → 2000,0 → 4000,0 → 4000,1200 → 2000,1200 → 0,1200`.

### Relative version

```html
<div id="s1" class="step" data-x="0" data-y="0">…</div>
<div id="s2" class="step" data-rel-x="2000">…</div>
<div id="s3" class="step" data-rel-x="2000">…</div>
<!-- drop below s3, then move left along the next row -->
<div id="s4" class="step" data-rel-reset data-rel-x="0" data-rel-y="1200">…</div>
<div id="s5" class="step" data-rel-x="-2000">…</div>
<div id="s6" class="step" data-rel-x="-2000">…</div>
```

Relative positioning is easier to edit but has inheritance traps:

- `data-rel-x` inherits, so every step keeps shifting by the last relative value unless reset.
- `data-rel-y` and `data-rel-z` also inherit independently.
- `data-rel-reset` clears all relative offsets; use it at the start of each row/section to stop
  drift. It does **not** reset the inherited absolute position; add explicit zeros if the new
  section must start at the origin.
- Setting an absolute `data-x` resets relative-x inheritance for that step only.

For agent-generated decks, **absolute coordinates are more predictable**. Use relative only when
the deck is explicitly designed to reflow, or for 3D ring/helix recipes where it is the point.

## 4. Overview Step

The overview is a normal step with no content, placed at the center of the layout, with a scale
large enough to show everything:

```
minScaleX = spanWidth  / targetWidth
minScaleY = spanHeight / targetHeight
overviewScale = max(minScaleX, minScaleY) * margin
```

where `spanWidth`/`spanHeight` are the bounding box of all slides (including their own sizes), and
`margin` is 1.1–1.25.

Example for the 3x2 grid above:

```
spanWidth  = 2 * 2000 + 1800 = 5800
spanHeight = 1200 + 1000     = 2200
scale      = max(5800/1920, 2200/1080) * 1.15 ≈ 3.47 → 4
center     = (2000, 600)
```

```html
<div id="overview" class="step overview"
     data-x="2000" data-y="600" data-scale="4"
     style="pointer-events: none;"></div>
```

```css
.overview { background: none; box-shadow: none; border: 0; }
#overview { display: none; }               /* optional: no empty card */
.impress-on-overview .step { opacity: 1; cursor: pointer; }
```

Make the overview non-clickable if it covers the deck; otherwise clicks land on the empty overview
instead of the slides. If you want the audience to click a slide from the overview, leave
`pointer-events` enabled and give the overview a transparent background.

The overview is usually the last element in the HTML so `next()` wraps there naturally. It should
also be reachable by URL (`#/overview`).

## 5. 2D Canvas and Mind-Map Layouts

A 2D canvas treats the deck as a map instead of a sequence. Common shapes:

- **Grid:** rows and columns for topics; use `data-goto` to branch.
- **Radial:** topic at `(0,0)`, branches around a circle.
- **Columns:** one vertical column per theme, with asides to the right.
- **Cluster:** related sub-topics in a tight group, separated by a large gutter from other groups.

Radial formula for `N` nodes around a center `(cx, cy)` at radius `R`:

```
angle = 2π * i / N
x = cx + R * cos(angle)
y = cy + R * sin(angle)
```

Keep node planes facing the camera (no rotation) for readability. Use `data-goto-key-list` to let
the presenter move around the map, and `bookmark` hotkeys for direct jumps.

### Connector lines (advanced)

impress.js only transforms `.step` elements. A background connector layer can be built as an
oversized, content-free step containing an SVG:

```html
<div id="map-connectors" class="step skip" data-x="0" data-y="0" data-scale="6"
     style="pointer-events:none;">
  <svg width="6000" height="4000" viewBox="-3000 -2000 6000 4000">
    <line x1="0" y1="0" x2="2000" y2="0" stroke="#334" stroke-width="4"/>
  </svg>
</div>
```

Place it first in the HTML (so it paints behind), give it `class="skip"` so `next()` bypasses it,
and keep it non-interactive. The SVG's coordinates are in the step's local space, then scaled by
`data-scale`. This is a manual technique; verify it on the real projector because the line layer
moves with the camera.

## 6. Zoom Storytelling

A zoom story uses scale as hierarchy:

- a wide "chapter" step at `data-scale="5"` establishes the whole picture
- a "detail" step at `data-scale="1"` sits at the world coordinate of one small part
- the camera appears to dive into that part

### Placing the detail step

If a parent step is centered at `(X, Y)` with scale `S`, a point at local offset `(u, v)` from the
parent's center appears in world space at:

```
detailX = X + u * S
detailY = Y + v * S
```

For a parent at `(0,0)` scale 4 and a keyword at local `(300, 100)`:

```
detailX = 0 + 300*4 = 1200
detailY = 0 + 100*4 = 400
```

```html
<div id="big-idea" class="step" data-x="0" data-y="0" data-scale="4">
  <p>We only win if <mark>onboarding</mark> is instant.</p>
</div>

<div id="onboarding-detail" class="step" data-x="1200" data-y="400" data-scale="1">
  <h2>Onboarding</h2>
  <p>Three steps, under 60 seconds.</p>
</div>
```

If the parent is rotated, rotate the offset first:

```
worldOffset = R(rotateZ) * (u * S, v * S)
detail = (X + worldOffset.x, Y + worldOffset.y)
```

Do not also apply the parent's rotation to the detail step; the detail should be readable.

### Multiple levels

Repeat the formula for each level, always using the **world** position of the parent:

```
level3 = level2 + offset2 * scale2
```

Keep scales descending (8 → 4 → 1) or ascending (1 → 4 → 8) so the audience understands whether
they are going deeper or pulling back. Random scale changes read as a glitch.

## 7. Depth (Z) Layouts

### Tunnel / fly-through

Put steps on the same x/y line, receding in z:

```html
<div class="step" data-x="0" data-y="0" data-z="0">First</div>
<div class="step" data-x="0" data-y="0" data-z="-1200">Second</div>
<div class="step" data-x="0" data-y="0" data-z="-2400">Third</div>
```

The camera flies forward through the planes. To keep apparent size constant as you recede,
increase `data-scale` proportionally with distance; to make each step feel farther, keep scale 1.

### Layer stack

Put related content at different z values with the same x/y:

```html
<div class="step" data-x="0" data-y="0" data-z="0">Base</div>
<div class="step" data-x="0" data-y="0" data-z="-600" data-scale="0.8">Layer 2</div>
<div class="step" data-x="0" data-y="0" data-z="-1200" data-scale="0.64">Layer 3</div>
```

The camera pushes through the stack. Use this for "peeling back layers" narratives; use the cube or
ring when the audience should perceive the structure itself.

## 8. Cube

A cube is six planes surrounding the camera. Use a square face size `S`; the offset from center is
`h = S/2`.

```html
<!-- S = 1000, h = 500 -->
<div id="front"  class="step face" data-x="0"    data-y="0"    data-z="500">Front</div>
<div id="right"  class="step face" data-x="500"  data-y="0"    data-z="0"
     data-rotate-y="90">Right</div>
<div id="back"   class="step face" data-x="0"    data-y="0"    data-z="-500"
     data-rotate-y="-180">Back</div>
<div id="left"   class="step face" data-x="-500" data-y="0"    data-z="0"
     data-rotate-y="-90">Left</div>
<div id="top"    class="step face" data-x="0"    data-y="-500" data-z="0"
     data-rotate-x="90"  data-rotate-z="-90">Top</div>
<div id="bottom" class="step face" data-x="0"    data-y="500"  data-z="0"
     data-rotate-x="-90" data-rotate-z="90">Bottom</div>

<div id="overview" class="step overview" data-x="0" data-y="0" data-z="1500"
     style="pointer-events:none;"></div>
```

Why the extra `rotate-z` on top/bottom: `rotate-x` tips the plane into the floor/ceiling, but the
text's "up" now points sideways. A compensating 90° Z rotation restores upright text when viewed
from inside the cube. If text reads sideways, adjust that Z rotation by ±90.

The overview at `z = 3h` places the camera outside the cube looking in. Increase z (or decrease
overview scale) to pull farther out.

Navigation: a cube is non-linear by nature. Either order the faces as a loop (front → right → back
→ left → front) or use `data-goto-key-list` so arrows feel like walking around the cube. The
official cube example uses a key list mapping arrows to adjacent faces plus `o` for overview.

## 9. Ring / Carousel

A ring places the camera on the rim of a regular polygon, looking at each face in turn. Use
`data-rel-position="relative"` so each offset is applied in the previous step's rotated frame.

For `N` slides, step angle `θ = 360 / N`, slide width `W`:

```
R  = (W / 2) / tan(θ / 2)        // inradius: adjacent planes just touch
dx = R * sin(θ)
dz = -R * (1 - cos(θ))
```

First step:

```html
<div id="ring-1" class="step ring" data-x="0" data-y="0" data-z="0"
     data-rotate-y="0" data-rel-position="relative">Slide 1</div>
```

Each subsequent step:

```html
<div id="ring-2" class="step ring"
     data-rel-rotate-y="45" data-rel-x="854" data-rel-z="-354">Slide 2</div>
<div id="ring-3" class="step ring"
     data-rel-rotate-y="45" data-rel-x="854" data-rel-z="-354">Slide 3</div>
```

For `N=8`, `θ=45°`, `W=1000`:

```
R  = 500 / tan(22.5°) ≈ 1207
dx = 1207 * sin(45°) ≈ 854
dz = -1207 * (1 - cos(45°)) ≈ -354
```

That is exactly the official 3D-positions ring. Tune `W` to include a gutter (`W = slideWidth +
gap`); a smaller R causes overlap, a larger R opens gaps between faces.

**Where is the ring center?** The first slide is on the rim; the center is `R` behind it along the
local -z axis. To place the ring center at world `(Cx, Cy, Cz)`, put the first slide at
`(Cx, Cy, Cz + R)`.

For a ring around the X axis (a vertical ferris wheel), swap the roles: use `data-rel-y` and
`data-rel-z` offsets with `data-rel-rotate-x`, and `R` derived from slide height.

Partial arc: use the same formulas with `θ = arcDegrees / (N - 1)`. The last slide's rotation will
be `(N-1)θ`, not 360; that is usually what you want for a fan.

## 10. Helix / Spiral

A helix is a ring plus vertical travel. With ring offsets from above and a vertical pitch `p`:

```html
<div id="h1" class="step" data-x="0" data-y="0" data-z="0" data-rel-position="relative">1</div>
<div id="h2" class="step" data-rel-rotate-y="30" data-rel-x="622" data-rel-z="-167"
     data-rel-y="350">2</div>
```

For `N=12`, `θ=30°`, `W=1000`: `R=1866`, `dx=933`, `dz=-250`. (Compute with the formula or
`scripts/layout.mjs`.) The `data-rel-y` offset is applied in the rotated frame; because the ring
rotates around Y, vertical movement stays vertical, so the stack spirals cleanly.

Use a helix for a chronological story with many chapters: each turn is a phase, each vertical
step is a beat. Keep the pitch larger than the slide height, or faces will intersect.

## 11. Free 3D Scatter

For an "ideas in space" deck, place steps anywhere with x/y/z and small rotations. Rules that keep
it legible:

- Keep rotations within ±15° for reading planes unless a face is deliberately oblique.
- Use z depth to separate layers by at least 400–600px.
- Keep the camera path monotonic in one axis so the audience can follow.
- Add an overview step that frames the whole cloud.
- Avoid two planes intersecting; text bleeding through another slide looks like a bug.

## 12. Relative Positioning Recipes

### Sequential horizontal deck

```html
<div class="step" data-x="0" data-y="0">1</div>
<div class="step" data-rel-x="2000">2</div>
<div class="step" data-rel-x="2000">3</div>
```

### Section break

```html
<div class="step" data-rel-reset data-rel-x="0" data-rel-y="1200">New row</div>
```

### Detached aside

```html
<div class="step" data-rel-to="chapter-2" data-rel-x="2000" data-rel-y="-800"
     data-rel-reset="all">Backup detail</div>
```

### 3D ring around an existing layout

```html
<div class="step" data-rel-to="intro" data-rel-position="relative"
     data-rel-x="0" data-rel-y="0" data-rel-z="1207">Ring slide 1</div>
<div class="step" data-rel-rotate-y="45" data-rel-x="854" data-rel-z="-354">Ring slide 2</div>
```

`data-rel-to` can only reference an earlier step. For a ring that must appear before its anchor in
document order, use absolute coordinates instead.

## 13. Using the Layout Generator

`<skill-dir>/scripts/layout.mjs` prints ready-to-paste HTML or numbers (`<skill-dir>` is the
directory containing `SKILL.md`):

```bash
node <skill-dir>/scripts/layout.mjs grid  --cols 3 --count 9 --width 1800 --height 1000 --gap 200
node <skill-dir>/scripts/layout.mjs ring  --count 8 --width 1000 --gap 0
node <skill-dir>/scripts/layout.mjs cube  --size 1000
node <skill-dir>/scripts/layout.mjs helix --count 12 --width 1000 --gap 0 --pitch 350
node <skill-dir>/scripts/layout.mjs zoom  --x 0 --y 0 --scale 4 --offset-x 300 --offset-y 100
node <skill-dir>/scripts/layout.mjs overview --min-x 0 --max-x 4000 --min-y 0 --max-y 1200
```

Use its output as a starting point, then adjust by eye in the browser. Geometry gets you close;
the projector decides the last 10%.

## 14. Layout Mistakes That Look Like Bugs

| Mistake | Symptom |
|---|---|
| Pitch smaller than step | Slides overlap in the overview and text bleeds through |
| Missing `data-rel-reset` | Every new row drifts further right/down than intended |
| Mixing absolute and relative coordinates without resetting | One slide jumps to an old inherited position |
| Using `data-scale` to "make text bigger" | The camera also zooms, so the transition changes; use font size for readability and scale for hierarchy |
| Putting a detail at the parent's center with scale 1 | Camera zooms to the same point; no visible detail. Offset the detail by `local * parentScale` |
| Cube face rotations off by 90/180 | Mirrored or sideways text |
| Ring `dx/dz` used without `data-rel-position="relative"` | The ring turns into a straight line after the first step |
| Overview at scale 1 | Camera sits inside the deck and sees one slide, not the whole map |
| All coordinates at 0 | All slides stack; this is the default with no `rel` attributes |
