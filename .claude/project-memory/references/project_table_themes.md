---
name: "Table themes and background art"
description: "Themes Official, Minimal, Night rooftop, Deep space; art layers fixed to the table or to the viewport"
type: project
---

# Table themes and background art

- Options offers four table themes: Official (flat ink with the dot grid),
  Minimal (drawn backs), Night rooftop and Deep space. Rooftop and space
  use the official card backs and first player token.
- A theme's background art has two kinds of layers, set per theme in
  `tokens.css`: table-fixed layers (`--table-grain`, drawn with the dots,
  they pan and zoom with the cards) and viewport-fixed layers
  (`--table-art`, the scroller's own background, they stay put while the
  table pans and zooms). The dot grid shows in every theme.
- Night rooftop: an asphalt tile on the table, a city skyline and a
  sodium haze along the bottom of the screen. Deep space: everything
  viewport-fixed, three star tiles of coprime sizes, a faint violet
  nebula centred on the screen and a teal glow in the bottom right corner.
- The art is procedural SVG under `web/public/table-art/`, written by
  `web/images/table-art.ts`; no Marvel art. Reserved colours (Fray red,
  Spark yellow, Signal blue) never appear in a background.
- Scrolling repaints nothing with these backgrounds (traced at DPR 1 and
  2); a zoom step costs about the same as the flat ink.

**Why:** chosen with the user from four mockups on a real table (comic
halftone, dark newsprint, night rooftop, deep space): the rooftop
and space themes. A sky at infinity does not pan with the cards, and stars
under a pixel would flicker when zoomed out. The violet nebula sits in the
centre: in a corner it lies under the villain deck and does not show.

**How to apply:** a new theme adds its keys in `lib/theme.ts`,
`table/theme.ts` and the Options labels, and its colours and art layers
under `[data-theme]`; keep strong detail at the screen edges, never under
the cards' usual places. Vector art ships as an SVG tile from the app
origin (the asphalt); raster art ships as an AVIF tile on the CDN. A
table-fixed SVG tile re-rasters at every zoom step, so keep it small and
simple. See
[[project_card_paint_cost]], [[project_visual_identity]].
