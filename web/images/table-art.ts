// Writes the table art of the halftone, newsprint, rooftop and space themes into public/table-art/,
// where tokens.css draws it from: `node images/table-art.ts`, from web/. Every piece is drawn here, by
// code, as a small SVG: a tile that repeats, or a picture as large as the box it is drawn in. The
// random parts (skyline, stars) come from a fixed seed, so a run writes the same files again.

import { mkdirSync, writeFileSync } from 'node:fs';
import path from 'node:path';

const OUT = path.join(import.meta.dirname, '../public/table-art');

/** A seeded random source in [0, 1) (mulberry32). */
function seeded(seed: number): () => number {
  let state = seed;
  return () => {
    state = (state + 0x6d2b79f5) | 0;
    let t = Math.imul(state ^ (state >>> 15), 1 | state);
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
}

/** A number for an SVG attribute: one decimal is finer than a screen pixel at these sizes. */
function n(value: number): string {
  return String(Math.round(value * 10) / 10);
}

function svg(attributes: string, body: string): string {
  return `<svg xmlns="http://www.w3.org/2000/svg" ${attributes}>\n${body}\n</svg>\n`;
}

/*
  A comic halftone screen at 45°, as large as its box: each cell of the screen is a radial ramp, the
  light from the top right corner lifts it, and a threshold turns it into a dot, so a dot grows with
  the light, as in print. The dots are drawn once, by a filter on a still image: nothing on the table
  carries it.
*/
function halftone(): string {
  // The pitch of the screen, well apart from the 10px grid dots and not a multiple of them.
  const pitch = 22;
  return svg(
    'width="100%" height="100%"',
    `<defs>
  <radialGradient id="cell">
    <stop offset="0" stop-color="#fff"/>
    <stop offset="1" stop-color="#000"/>
  </radialGradient>
  <pattern id="screen" width="${pitch}" height="${pitch}" patternUnits="userSpaceOnUse"
    patternTransform="rotate(45)">
    <rect width="${pitch}" height="${pitch}" fill="url(#cell)"/>
  </pattern>
  <radialGradient id="light" gradientUnits="userSpaceOnUse" cx="100%" cy="0" r="85%">
    <stop offset="0" stop-color="#fff" stop-opacity="0.7"/>
    <stop offset="0.35" stop-color="#fff" stop-opacity="0.42"/>
    <stop offset="0.75" stop-color="#fff" stop-opacity="0.1"/>
    <stop offset="1" stop-color="#fff" stop-opacity="0"/>
  </radialGradient>
  <radialGradient id="glow" gradientUnits="userSpaceOnUse" cx="100%" cy="0" r="95%">
    <stop offset="0" stop-color="#fff" stop-opacity="0.34"/>
    <stop offset="0.4" stop-color="#fff" stop-opacity="0.12"/>
    <stop offset="1" stop-color="#fff" stop-opacity="0.05"/>
  </radialGradient>
  <!-- A cool violet grey where the ramp passes 0.8: a 2.2px dot in the dark, about 7px in the light. -->
  <filter id="threshold" x="0" y="0" width="100%" height="100%" color-interpolation-filters="sRGB">
    <feColorMatrix values="0 0 0 0 0.6  0 0 0 0 0.59  0 0 0 0 0.7  24 0 0 0 -19.2"/>
  </filter>
  <!-- The dots brighten towards the light as they grow. -->
  <mask id="brighten" maskUnits="userSpaceOnUse" x="0" y="0" width="100%" height="100%">
    <rect width="100%" height="100%" fill="url(#glow)"/>
  </mask>
</defs>
<g mask="url(#brighten)">
  <g filter="url(#threshold)">
    <rect width="100%" height="100%" fill="url(#screen)"/>
    <rect width="100%" height="100%" fill="url(#light)"/>
  </g>
</g>`,
  );
}

/*
  The paper of an old comic page, 256px square: wide soft patches of pulp, a few long fibres and a fine
  tooth, all a little lighter than the ground. stitchTiles makes the noise wrap at the tile's edges.
*/
function paper(): string {
  const tint = '0 0 0 0 0.93  0 0 0 0 0.88  0 0 0 0 0.79';
  return svg(
    'width="256" height="256"',
    `<filter id="paper" x="0" y="0" width="100%" height="100%" color-interpolation-filters="sRGB">
  <feTurbulence type="fractalNoise" baseFrequency="0.03" numOctaves="3" seed="4" stitchTiles="stitch"/>
  <feColorMatrix values="${tint}  0.08 0 0 0 -0.03" result="pulp"/>
  <feTurbulence type="turbulence" baseFrequency="0.035 0.012" numOctaves="2" seed="9" stitchTiles="stitch"/>
  <feColorMatrix values="${tint}  -1.2 0 0 0 0.07" result="fibres"/>
  <feTurbulence type="fractalNoise" baseFrequency="0.8" numOctaves="1" seed="2" stitchTiles="stitch"/>
  <feColorMatrix values="${tint}  0.24 0 0 0 -0.11" result="tooth"/>
  <feMerge>
    <feMergeNode in="pulp"/>
    <feMergeNode in="fibres"/>
    <feMergeNode in="tooth"/>
  </feMerge>
</filter>
<rect width="256" height="256" filter="url(#paper)"/>`,
  );
}

/* A rooftop's asphalt, 200px square: light grains of aggregate, darker pits and a soft wear. */
function asphalt(): string {
  const grey = '0 0 0 0 0.8  0 0 0 0 0.82  0 0 0 0 0.86';
  return svg(
    'width="200" height="200"',
    `<filter id="asphalt" x="0" y="0" width="100%" height="100%" color-interpolation-filters="sRGB">
  <feTurbulence type="fractalNoise" baseFrequency="0.02" numOctaves="3" seed="12" stitchTiles="stitch"/>
  <feColorMatrix values="${grey}  0.06 0 0 0 -0.025" result="wear"/>
  <feTurbulence type="fractalNoise" baseFrequency="0.55" numOctaves="2" seed="5" stitchTiles="stitch"/>
  <feColorMatrix values="${grey}  0.6 0 0 0 -0.38" result="stones"/>
  <feTurbulence type="fractalNoise" baseFrequency="0.7" numOctaves="1" seed="8" stitchTiles="stitch"/>
  <feColorMatrix values="0 0 0 0 0  0 0 0 0 0  0 0 0 0 0  -0.9 0 0 0 0.3" result="pits"/>
  <feMerge>
    <feMergeNode in="wear"/>
    <feMergeNode in="pits"/>
    <feMergeNode in="stones"/>
  </feMerge>
</filter>
<rect width="200" height="200" filter="url(#asphalt)"/>`,
  );
}

/** A rectangle as a path segment: many of them make one path. */
function box(x: number, y: number, w: number, h: number): string {
  return `M${n(x)} ${n(y)}h${n(w)}v${n(h)}h${n(-w)}z`;
}

/*
  A city skyline, a 1200 × 160 tile that repeats sideways: a back row of taller towers, a front row
  of lower blocks with water towers, a few antennae and a handful of dim lit windows. Both rows are
  only a few percent darker than the asphalt, a mood rather than a picture.
*/
function skyline(): string {
  const width = 1200;
  const height = 160;
  const random = seeded(1939);
  const between = (low: number, high: number) => low + random() * (high - low);
  const back: string[] = [];
  const front: string[] = [];
  const windows: string[] = [];

  /** Lays one row of buildings from edge to edge, the last one ending on the tile's edge. */
  function row(
    into: string[],
    widths: [number, number],
    heights: [number, number],
    extra: (x: number, top: number, w: number, h: number) => void,
  ): void {
    let x = 0;
    while (x < width) {
      let w = between(...widths);
      if (width - (x + w) < widths[0]) {
        w = width - x;
      }
      const h = between(...heights);
      into.push(box(x, height - h, w, h));
      extra(x, height - h, w, h);
      x += w;
    }
  }

  /** A few lit windows on a facade, on its own grid of floors. */
  function light(x: number, top: number, w: number, h: number, chance: number): void {
    if (random() > chance) {
      return;
    }
    const count = 1 + Math.floor(random() * 3);
    for (let i = 0; i < count; i++) {
      const wx = x + 6 + Math.floor(random() * Math.max(1, (w - 14) / 7)) * 7;
      const wy = top + 10 + Math.floor(random() * Math.max(1, (h - 24) / 9)) * 9;
      const opacity = n(between(0.16, 0.32));
      windows.push(
        `<rect x="${n(wx)}" y="${n(wy)}" width="2.4" height="3.2" opacity="${opacity}"/>`,
      );
    }
  }

  row(back, [44, 110], [70, 128], (x, top, w, h) => {
    // A tall tower steps back once at its top, and the tallest carry an antenna.
    if (h > 100 && random() < 0.6) {
      const inset = w * between(0.18, 0.3);
      back.push(box(x + inset, top - between(8, 16), w - 2 * inset, 20));
    }
    if (h > 112 && random() < 0.7) {
      const ax = x + w * between(0.3, 0.7);
      back.push(box(ax, top - between(20, 30), 1.4, 32));
    }
    light(x, top, w, h, 0.3);
  });

  row(front, [60, 150], [26, 70], (x, top, w, h) => {
    if (w > 70 && random() < 0.4) {
      // A water tower: legs, a tank and a cone of a roof.
      const tx = x + between(10, w - 30);
      front.push(
        box(tx + 2, top - 9, 1.4, 10),
        box(tx + 8, top - 9, 1.4, 10),
        box(tx + 14, top - 9, 1.4, 10),
      );
      front.push(box(tx, top - 22, 17, 13));
      front.push(`M${n(tx - 1)} ${n(top - 22)}l${n(9.5)} -7l${n(9.5)} 7z`);
    } else if (random() < 0.2) {
      front.push(box(x + w * between(0.2, 0.8), top - 14, 1.2, 15));
    }
    light(x, top, w, h, 0.25);
  });

  return svg(
    `width="${width}" height="${height}" viewBox="0 0 ${width} ${height}"`,
    `<path fill="#0a0b0e" d="${back.join('')}"/>
<path fill="#07080a" d="${front.join('')}"/>
<g fill="#d9a15e">
${windows.join('\n')}
</g>`,
  );
}

/** How a layer of stars is drawn: its tile, how many stars, how large and bright. */
type StarLayer = {
  size: number;
  count: number;
  radius: [number, number];
  opacity: [number, number];
  /** How many of the stars get a faint halo. */
  halos: number;
  seed: number;
};

// Stars mostly white, a few warm or faintly lilac: never a blue that could read as the signal blue.
const STAR_COLORS = ['#ecebf4', '#ecebf4', '#ecebf4', '#f4e6d2', '#e2dcf6'];

/*
  One layer of stars, a square tile. The layers' tiles have sizes that share no factor, so laid over
  one another their repeats do not line up where the eye would catch them.
*/
function stars(layer: StarLayer): string {
  const random = seeded(layer.seed);
  const between = (low: number, high: number) => low + random() * (high - low);
  // Clear of the tile's edges, so that no star or halo is cut where the tile repeats.
  const margin = 6;
  const circles: string[] = [];
  for (let i = 0; i < layer.count; i++) {
    const x = between(margin, layer.size - margin);
    const y = between(margin, layer.size - margin);
    const r = between(...layer.radius);
    const color = STAR_COLORS[Math.floor(random() * STAR_COLORS.length)];
    if (i < layer.halos) {
      circles.push(
        `<circle cx="${n(x)}" cy="${n(y)}" r="${n(r * 3)}" fill="${color}" opacity="0.06"/>`,
      );
    }
    const opacity = n(between(...layer.opacity));
    circles.push(
      `<circle cx="${n(x)}" cy="${n(y)}" r="${n(r)}" fill="${color}" opacity="${opacity}"/>`,
    );
  }
  return svg(`width="${layer.size}" height="${layer.size}"`, circles.join('\n'));
}

/*
  A faint nebula, as large as its box: violet and dim magenta in the top left corner, deep teal in the
  bottom right one, broken into clouds by a noise mask, over a softer unbroken wash of the same.
*/
function nebula(): string {
  return svg(
    'width="100%" height="100%"',
    `<defs>
  <radialGradient id="violet" gradientUnits="userSpaceOnUse" cx="0" cy="0" r="70%">
    <stop offset="0" stop-color="#7448a8" stop-opacity="0.22"/>
    <stop offset="0.5" stop-color="#5e3a8c" stop-opacity="0.07"/>
    <stop offset="1" stop-color="#5e3a8c" stop-opacity="0"/>
  </radialGradient>
  <radialGradient id="magenta" gradientUnits="userSpaceOnUse" cx="22%" cy="6%" r="32%">
    <stop offset="0" stop-color="#8c3a78" stop-opacity="0.12"/>
    <stop offset="1" stop-color="#8c3a78" stop-opacity="0"/>
  </radialGradient>
  <radialGradient id="teal" gradientUnits="userSpaceOnUse" cx="100%" cy="100%" r="60%">
    <stop offset="0" stop-color="#1c6a60" stop-opacity="0.2"/>
    <stop offset="0.5" stop-color="#1c5a56" stop-opacity="0.06"/>
    <stop offset="1" stop-color="#1c5a56" stop-opacity="0"/>
  </radialGradient>
  <g id="washes">
    <rect width="100%" height="100%" fill="url(#violet)"/>
    <rect width="100%" height="100%" fill="url(#magenta)"/>
    <rect width="100%" height="100%" fill="url(#teal)"/>
  </g>
  <filter id="cloud" x="0" y="0" width="100%" height="100%" color-interpolation-filters="sRGB">
    <feTurbulence type="fractalNoise" baseFrequency="0.0032" numOctaves="4" seed="5"/>
    <feColorMatrix values="0 0 0 0 1  0 0 0 0 1  0 0 0 0 1  2.6 0 0 0 -0.85"/>
  </filter>
  <mask id="clouds" maskUnits="userSpaceOnUse" x="0" y="0" width="100%" height="100%">
    <rect width="100%" height="100%" filter="url(#cloud)"/>
  </mask>
</defs>
<use href="#washes" opacity="0.45"/>
<use href="#washes" mask="url(#clouds)"/>`,
  );
}

const FILES: Record<string, string> = {
  'halftone.svg': halftone(),
  'paper.svg': paper(),
  'asphalt.svg': asphalt(),
  'skyline.svg': skyline(),
  'stars-far.svg': stars({
    size: 263,
    count: 9,
    radius: [0.45, 0.6],
    opacity: [0.22, 0.4],
    halos: 0,
    seed: 3,
  }),
  'stars-mid.svg': stars({
    size: 419,
    count: 9,
    radius: [0.6, 0.85],
    opacity: [0.3, 0.55],
    halos: 0,
    seed: 7,
  }),
  'stars-near.svg': stars({
    size: 691,
    count: 7,
    radius: [0.9, 1.3],
    opacity: [0.45, 0.75],
    halos: 2,
    seed: 11,
  }),
  'nebula.svg': nebula(),
};

mkdirSync(OUT, { recursive: true });
for (const [name, content] of Object.entries(FILES)) {
  writeFileSync(path.join(OUT, name), content);
}
