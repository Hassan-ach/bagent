#!/usr/bin/env node
/**
 * impress.js layout helper — prints ready-to-paste step snippets and geometry.
 *
 * No dependencies. Node 18+.
 *
 *   node layout.mjs grid  --cols 3 --count 9 --width 1800 --height 1000 --gap 200
 *   node layout.mjs ring  --count 8 --width 1000 --gap 0
 *   node layout.mjs cube  --size 1000
 *   node layout.mjs helix --count 12 --width 1000 --gap 0 --pitch 350
 *   node layout.mjs zoom  --x 0 --y 0 --scale 4 --offset-x 300 --offset-y 100
 *   node layout.mjs overview --min-x 0 --max-x 4000 --min-y 0 --max-y 1200
 *
 * Run with --help for the full list.
 */

const n = (v, fallback) => {
  const parsed = Number(v);
  return Number.isFinite(parsed) ? parsed : fallback;
};

const r = (v) => Math.round(v * 100) / 100;

const parseArgs = (argv) => {
  const out = {};
  for (let i = 0; i < argv.length; i++) {
    const token = argv[i];
    if (!token.startsWith("--")) continue;
    const key = token.slice(2);
    const next = argv[i + 1];
    if (next === undefined || next.startsWith("--")) {
      out[key] = true;
    } else {
      out[key] = next;
      i++;
    }
  }
  return out;
};

const usage = () => {
  console.log(`impress.js layout helper

Commands:
  grid      Flat grid of slides
            --cols 3 --count 9 --width 1800 --height 1000 --gap 200
            --class slide (default) | --class "slide dark"

  ring      Ring of N faces around the camera, using data-rel-position="relative"
            --count 8 --width 1000 --gap 0 --prefix ring
            Prints the step angle, radius, and per-slide offsets.

  cube      Six faces around the camera
            --size 1000 --prefix face

  helix     Ring plus vertical travel
            --count 12 --width 1000 --gap 0 --pitch 350 --prefix helix

  zoom      World coordinate of a detail inside a scaled parent
            --x 0 --y 0 --scale 4 --offset-x 300 --offset-y 100 --rotate 0
            --id detail --class step

  overview  Center and scale that frames a bounding box
            --min-x 0 --max-x 4000 --min-y 0 --max-y 1200
            --width 1920 --height 1080 --margin 1.15

Global: --target-width 1920 --target-height 1080
`);
};

const targetWidth = (args) => n(args["target-width"], 1920);
const targetHeight = (args) => n(args["target-height"], 1080);

const command = process.argv[2];
const args = parseArgs(process.argv.slice(3));

if (!command || command === "--help" || command === "help" || args.help) {
  usage();
  process.exit(0);
}

const emit = (lines) => console.log(lines.join("\n"));

if (command === "grid") {
  const cols = Math.max(1, Math.floor(n(args.cols, 3)));
  const count = Math.max(1, Math.floor(n(args.count, 6)));
  const width = n(args.width, 1800);
  const height = n(args.height, 1000);
  const gap = n(args.gap, 200);
  const cls = args.class || "slide";
  const pitchX = width + gap;
  const pitchY = height + gap;
  const rows = Math.ceil(count / cols);

  const lines = [
    `<!-- grid: ${count} slides, ${cols} columns, pitch ${r(pitchX)} x ${r(pitchY)} -->`,
    `<!-- bounding box: x ${r(-width / 2)} .. ${r((cols - 1) * pitchX + width / 2)}, ` +
      `y ${r(-height / 2)} .. ${r((rows - 1) * pitchY + height / 2)} -->`
  ];

  for (let i = 0; i < count; i++) {
    const col = i % cols;
    const row = Math.floor(i / cols);
    lines.push(
      `<div id="step-${i + 1}" class="step ${cls}" ` +
        `data-x="${r(col * pitchX)}" data-y="${r(row * pitchY)}">Slide ${i + 1}</div>`
    );
  }

  const spanW = (cols - 1) * pitchX + width;
  const spanH = (rows - 1) * pitchY + height;
  lines.push("");
  lines.push(
    `<!-- overview: data-x="${r(((cols - 1) * pitchX) / 2)}" ` +
      `data-y="${r(((rows - 1) * pitchY) / 2)}" ` +
      `data-scale="${Math.max(1, Math.ceil(Math.max(spanW / targetWidth(args), spanH / targetHeight(args)) * 1.15))}" -->`
  );

  emit(lines);
} else if (command === "ring") {
  const count = Math.max(3, Math.floor(n(args.count, 8)));
  const width = n(args.width, 1000);
  const gap = n(args.gap, 0);
  const prefix = args.prefix || "ring";
  const W = width + gap;
  const theta = 360 / count;
  const R = W / 2 / Math.tan((theta * Math.PI) / 360);
  const dx = R * Math.sin((theta * Math.PI) / 180);
  const dz = -R * (1 - Math.cos((theta * Math.PI) / 180));

  const lines = [
    `<!-- ring: N=${count}, step=${r(theta)}deg, faceWidth=${r(W)}, radius=${r(R)} -->`,
    `<!-- ring center is at z=${r(-R)} relative to the first slide -->`,
    `<div id="${prefix}-1" class="step" data-x="0" data-y="0" data-z="0" ` +
      `data-rotate-y="0" data-rel-position="relative">Slide 1</div>`
  ];

  for (let i = 1; i < count; i++) {
    lines.push(
      `<div id="${prefix}-${i + 1}" class="step" ` +
        `data-rel-rotate-y="${r(theta)}" data-rel-x="${r(dx)}" data-rel-z="${r(dz)}">` +
        `Slide ${i + 1}</div>`
    );
  }

  lines.push("");
  lines.push(`<!-- To center the ring at a world point, place slide 1 at z = centerZ + ${r(R)}. -->`);
  emit(lines);
} else if (command === "cube") {
  const size = n(args.size, 1000);
  const h = size / 2;
  const prefix = args.prefix || "face";

  emit([
    `<!-- cube: face ${r(size)}x${r(size)}, offset ${r(h)} -->`,
    `<div id="${prefix}-front" class="step" data-x="0" data-y="0" data-z="${r(h)}">Front</div>`,
    `<div id="${prefix}-right" class="step" data-x="${r(h)}" data-y="0" data-z="0" data-rotate-y="90">Right</div>`,
    `<div id="${prefix}-back" class="step" data-x="0" data-y="0" data-z="-${r(h)}" data-rotate-y="-180">Back</div>`,
    `<div id="${prefix}-left" class="step" data-x="-${r(h)}" data-y="0" data-z="0" data-rotate-y="-90">Left</div>`,
    `<div id="${prefix}-top" class="step" data-x="0" data-y="-${r(h)}" data-z="0" data-rotate-x="90" data-rotate-z="-90">Top</div>`,
    `<div id="${prefix}-bottom" class="step" data-x="0" data-y="${r(h)}" data-z="0" data-rotate-x="-90" data-rotate-z="90">Bottom</div>`,
    "",
    `<!-- outside view: data-x="0" data-y="0" data-z="${r(3 * h)}" data-scale="1" -->`
  ]);
} else if (command === "helix") {
  const count = Math.max(3, Math.floor(n(args.count, 12)));
  const width = n(args.width, 1000);
  const gap = n(args.gap, 0);
  const pitch = n(args.pitch, 350);
  const prefix = args.prefix || "helix";
  const W = width + gap;
  const theta = 360 / count;
  const R = W / 2 / Math.tan((theta * Math.PI) / 360);
  const dx = R * Math.sin((theta * Math.PI) / 180);
  const dz = -R * (1 - Math.cos((theta * Math.PI) / 180));

  const lines = [
    `<!-- helix: N=${count}, step=${r(theta)}deg, radius=${r(R)}, pitch=${r(pitch)} -->`,
    `<div id="${prefix}-1" class="step" data-x="0" data-y="0" data-z="0" ` +
      `data-rotate-y="0" data-rel-position="relative">Step 1</div>`
  ];

  for (let i = 1; i < count; i++) {
    lines.push(
      `<div id="${prefix}-${i + 1}" class="step" ` +
        `data-rel-rotate-y="${r(theta)}" data-rel-x="${r(dx)}" data-rel-y="${r(pitch)}" ` +
        `data-rel-z="${r(dz)}">Step ${i + 1}</div>`
    );
  }

  emit(lines);
} else if (command === "zoom") {
  const x = n(args.x, 0);
  const y = n(args.y, 0);
  const scale = n(args.scale, 4);
  const ox = n(args["offset-x"], 0);
  const oy = n(args["offset-y"], 0);
  const rotate = n(args.rotate, 0);
  const rad = (rotate * Math.PI) / 180;
  const rx = ox * Math.cos(rad) - oy * Math.sin(rad);
  const ry = ox * Math.sin(rad) + oy * Math.cos(rad);
  const dx = x + rx * scale;
  const dy = y + ry * scale;
  const id = args.id || "detail";
  const cls = args.class || "step";

  emit([
    `<!-- parent: x=${r(x)} y=${r(y)} scale=${r(scale)} rotate=${r(rotate)} -->`,
    `<!-- local offset: ${r(ox)}, ${r(oy)} -->`,
    `<div id="${id}" class="${cls}" data-x="${r(dx)}" data-y="${r(dy)}" data-scale="1">Detail</div>`
  ]);
} else if (command === "overview") {
  const minX = n(args["min-x"], 0);
  const maxX = n(args["max-x"], 4000);
  const minY = n(args["min-y"], 0);
  const maxY = n(args["max-y"], 1200);
  const width = n(args.width, targetWidth(args));
  const height = n(args.height, 1080);
  const margin = n(args.margin, 1.15);
  const cx = (minX + maxX) / 2;
  const cy = (minY + maxY) / 2;
  const spanW = Math.abs(maxX - minX);
  const spanH = Math.abs(maxY - minY);
  const scale = Math.max(spanW / width, spanH / height) * margin;

  emit([
    `<!-- bounding box: ${r(minX)},${r(minY)} .. ${r(maxX)},${r(maxY)} -->`,
    `<div id="overview" class="step overview" data-x="${r(cx)}" data-y="${r(cy)}" ` +
      `data-scale="${r(scale)}" style="pointer-events: none;"></div>`
  ]);
} else {
  console.error(`Unknown command: ${command}`);
  usage();
  process.exit(1);
}
