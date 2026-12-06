---
name: "Hand card sizes"
description: "Raised hand cards are 80 % of the preview's card (65 % on a tablet), card box cards too, at most 180 px, the hovered one zoomed; the resting hand shows the base card at 82 %"
type: project
---

# Hand card sizes

- The raised (open) hand's cards are 80 % of the portrait card the preview
  (`.peek`) shows at the current window size, 65 % on a tablet (touch mode
  outside dock mode: about 233 × 326 at 1180 × 820), never smaller than the
  base card, and on a small screen never taller than half the window with
  the hand's padding (`raisedHandCard`, its `tablet` option).
- The base card defines the resting look: 185 × 259 px on a wide screen,
  140 × 196 at ≤ 900 px wide, and on a small screen a quarter of the
  window's width, 64 to 151 px, capped by half its height.
- The resting hand draws the raised cards as large as the base card at
  `HAND_REST_SCALE` (82 %), on the base card's fan, and drops them so that
  they show as tall a part as the base card dropped by its base drop
  (140 px on a wide screen; on a small screen, and on a narrow touch
  screen, the same share of its card, `smallHandDrop`: about 70 px of the
  narrow card shows on a tablet upright, a finger's target)
  (`handRestScale`, `restingFanPositions`, `handRestDrop` in
  `web/src/table/layout.ts`). The small-screen controls clear the strip
  `restingStrip` gives for the base card.
- The preview shows at most a 358 px wide portrait card (a 380 px frame;
  520 px for a landscape card), within 45 % of the table and the
  window's height.
- Under a mouse or a pen, a hovered hand card pops at `scale(1.3)`, 31 px
  up from its slot; the pop and the preview's own size are independent of
  the hand. A sagging or tilted end card rises and moves in as far as it
  takes for the whole card to show within the fan's room and above the
  window's bottom edge (`hoverPop` in `web/src/table/layout.ts`), as a
  tablet's selected card does (`touchPop`).
- On a tablet, a finger hovers nothing: no hovered card pops, only the card
  selected by a tap, at `TOUCH_POP_SCALE` (1.15). It leaves its sag on the
  arc: its lowest corner rests on the hand's bottom padding line, and a
  tilted end card moves in to stay within the fan's room, so that the whole
  card shows in the window at any slot (`touchPop` in
  `web/src/table/layout.ts`).
- At every width, a raised hand's fan spreads from the hands' room's left
  edge (past the hero selector when it shows) to the table's right edge,
  over the bottom right controls (under the veil while it is raised),
  less the hand's 18 px side padding, centred in that room (see
  [[project_multi_deck]]). Its pitch is the widest that keeps the drawn
  fan, tilted end cards included, within that width, and at most the card
  less 40 px (`filledFanPositions`). Its cards shrink so that each shows
  at least a quarter of its width (`FILLED_FAN_MIN_SHOW`,
  `filledHandCard`), never below the base card. The room is what the
  table has, so a table narrowed by the history panel counts as narrow.
  The resting hand keeps to the hands' room and looks the same at every
  width.
- A card box (search, look at the top, browse, stage choice) shows its
  cards as wide as the raised hand's card (`raisedHandCard`, the tablet
  share included), at most 180 px (`BOX_TILE_MAX`), in fixed columns, as
  many as fit in its 1200 px: six on a large screen (from a 1216 px wide
  window; the 1200 px box holds six beside a classic scrollbar up to 16 px
  wide), five on a tablet on its side (1180 × 820), three on a tablet
  upright (820 px wide). The box is as wide as its columns, so the grid
  lines up with its header (`tileWidth` of `CardBox.svelte`, `boxGrid` in
  `web/src/table/boxes.ts`). A landscape card lies across its 5:7 tile.
  The box takes that card before a crowded fan shrinks it
  (`filledHandCard`), so its size never follows the hand's count.
- A card box opens three rows of tiles high when three full rows, its
  one-line header and its footer fit in the dialog's column
  (`min(88vh, 100vh - 32px)`), two rows otherwise, the rest scrolling
  (`boxRows` in `web/src/table/boxes.ts`). The rows follow the tile width,
  the window's height (`innerHeight`, never the part an on-screen keyboard
  leaves) and the tablet's 44 px targets only, so every box of a window
  opens at the same size whatever it holds. With 180 px tiles, three rows
  show from a 1073 px high window (1087 px on a tablet).
- Under a mouse or a pen, the hovered card box tile's card zooms as a
  hovered hand card pops: `HOVER_POP_SCALE` (1.3), the same timing, a held
  card's shade, on `scale` only. It zooms about the card's own middle,
  edge tiles included: a copy drawn over the box (`.tile-zoom` in
  `CardBox.svelte`), out of the scrolling grid that would clip it, free
  to reach over the header, the footer and the box's border. The tile at
  rest under it keeps the pointer, as the hand's slots do. Moving from one
  card to another, the card zooming in always lies over the one shrinking
  back (`.leaving`, a lower z-index), whatever their order in the grid,
  and its ring fades out over the shrink. A tile whose card the grid cuts
  takes no hover, ring or zoom (`shownWhole` in `web/src/table/boxes.ts`;
  a card under a faded edge counts as shown in full); a click still opens
  its menu. A wheel or a scroll over the grid puts the box at rest at
  once, the zoomed copy gone without its shrink, until the pointer really
  moves again. A finger zooms nothing; dock mode has no zoom.
- In dock mode the hand is not drawn as a fan: it opens from the dock as
  a carousel sheet (see [[project_touch_phone_table]]), and card boxes
  fill the screen with tiles 104 px wide at least, filling the row. These
  sizes apply to the fan.

**Why:** decided with the user: the raised hand is for
reading cards, so it follows the preview's size, while the resting hand
stays a compact strip out of the way. On a tablet the raised hand stays out
of the table's way, hence the smaller share, and a selected card shows
whole, hence its smaller pop placed inside the window. The preview keeps
its own size (at most a 358 px wide card) rather than growing with large
screens. On a narrow screen, room matters more than size: the user wants
the raised hand to use the screen's width and accepts smaller cards to keep
each one readable. Card boxes are read like the raised hand, so wherever
the hand is a fan their cards take its size on a small screen; elsewhere
they stay at most 180 px wide, six to a row on a large screen, rather than
growing with the hand (user decision). Tiles under a mouse or a pen zoom
on hover so that a card reads without opening anything, as the hand's
hovered card does, centred on the card, the card zooming in always on top,
its ring fading out; a cut card takes no hover, and a scroll leaves no card
hovered (user decisions). A tall window shows a third row of
tiles rather than larger ones, so that more cards show at once (user
decision).

**How to apply:** `previewCardWidth` mirrors `.peek`'s CSS; change both
together, and size hand changes through the base and raised cards.
