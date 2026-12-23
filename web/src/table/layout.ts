import { CARD_ASPECT } from '../lib/cardArt';
import {
  MARKERS,
  markerPoint,
  type CardView,
  type MarkerName,
  type PileKind,
  type PileView,
  type Point,
  type Size,
  type TableView,
} from '../lib/types';
import { ceilTo, GRID } from './grid';
import { isEncounterCard, pileName, type SetNames } from './actions';
import { asideId, modularAsideSet, PILE_SCENARIO_ASIDE, PILE_VICTORY } from './seats';

/** The farthest a card can lie on the table, both ways, in table units: the server's bound. */
export const TABLE_LIMIT = 20000;

export interface Box {
  w: number;
  h: number;
  /** The image is turned a quarter to fit a portrait slot. */
  rotated: boolean;
}

// A card on the table, by size, in table units. The hand and the preview have their own sizes.
const SIZES: Record<Size, { w: number; h: number }> = {
  std: { w: 112, h: 157 },
  land: { w: 157, h: 112 },
  dstd: { w: 157, h: 224 },
  dland: { w: 224, h: 157 },
};

/** Whether a card of that size lies landscape: wider than tall. */
export function isLandscape(size: Size): boolean {
  return size === 'land' || size === 'dland';
}

/** A portrait card on the table, in table units. */
export const PORTRAIT_CARD = SIZES.std;

/** A compact pile (a compact scenario deck or its discard pile), in table units. */
const COMPACT_PILE = { w: 80, h: 112 } as const;

/** The box a pile takes on the table: compact for a compact scenario deck, else a portrait card. */
export function pileBox(pile: PileView): { w: number; h: number } {
  return pile.compact ? COMPACT_PILE : PORTRAIT_CARD;
}

// Free room past the rightmost and the lowest item of the table, once they reach the edge of what
// shows, so that a card can always be dropped beyond them. The bottom room also keeps the last
// row clear of the floating hand.
const FREE_ROOM_RIGHT = 200;
const FREE_ROOM_BOTTOM = 300;

// The surface never grows past where a card can lie plus the largest card, 224 units long.
const SURFACE_LIMIT = TABLE_LIMIT + 224;

const OUT_OF_PLAY_KINDS: readonly PileKind[] = ['scenarioArea', 'victory', 'aside'];

// The hand's fan, its lengths sized for the 185 px hand cards.
const FAN_RADIUS = 1260;
const FAN_MAX_STEP_DEG = 5;
const FAN_MAX_TOTAL_DEG = 44;
const FAN_OVERLAP = 40;
// Kept free beside the row for 185 px cards, and the share of a card the tilted outer cards take
// beyond it. The cards turn around a point below their bottom edge (Hand.svelte's
// transform-origin 50% 110%), so at the full 22° the top corners of 185 × 259 outer cards reach
// about 12 px past the width on each side. Reserving that overhang instead would pack a 10-card
// hand tighter. The overhang grows with the card: a larger card keeps a
// room as much larger (fanPositions), and its corners as little past the width, in proportion.
const FAN_SIDE_ROOM = 112;
const FAN_TILT_ROOM = 0.35;

/** The box a card takes on the table. */
export function cardBox(size: Size, opts: { faceDown?: boolean; onPile?: boolean }): Box {
  if (opts.faceDown) {
    return { ...PORTRAIT_CARD, rotated: false };
  }
  const { w, h } = SIZES[size];
  const landscape = w > h;
  if (landscape && opts.onPile) {
    // Piles are portrait: the slot is the landscape box turned a quarter.
    return { w: h, h: w, rotated: true };
  }
  return { w, h, rotated: false };
}

/**
 * A scenario area, victory display or set-aside pile. They are not drawn on the
 * table: the chips on their owner's frame open them (outOfPlayChips).
 */
export function isOutOfPlay(pile: PileView): boolean {
  return OUT_OF_PLAY_KINDS.includes(pile.kind);
}

/** A discard pile of any kind: a player's, the encounter deck's, a side deck's or a scenario deck's. */
export function isDiscardPile(kind: PileKind): boolean {
  return (
    kind === 'discard' ||
    kind === 'encounterDiscard' ||
    kind === 'sideDiscard' ||
    kind === 'scenarioDiscard'
  );
}

/** Where a card or a pile lies on the table, in table units. */
interface Footprint {
  id: string;
  x: number;
  y: number;
  w: number;
  h: number;
  /** An exhausted card is drawn turned: see visualBox. */
  exhausted?: boolean;
}

/** How far an exhausted card is turned, in degrees. Keep in step with --exhaust-angle (tokens.css). */
export const EXHAUST_DEGREES = 15;
const EXHAUST_RADIANS = (EXHAUST_DEGREES * Math.PI) / 180;

/**
 * The left, right and bottom edges an item shows: an exhausted card is
 * turned, and its bounding box grows around the same centre (w·cos + h·sin
 * wide, w·sin + h·cos tall).
 */
export function visualBox(item: Footprint): { left: number; right: number; bottom: number } {
  if (!item.exhausted) {
    return { left: item.x, right: item.x + item.w, bottom: item.y + item.h };
  }
  const cos = Math.cos(EXHAUST_RADIANS);
  const sin = Math.sin(EXHAUST_RADIANS);
  const turnedWidth = item.w * cos + item.h * sin;
  const turnedHeight = item.w * sin + item.h * cos;
  const middle = item.x + item.w / 2;
  return {
    left: middle - turnedWidth / 2,
    right: middle + turnedWidth / 2,
    bottom: item.y + item.h / 2 + turnedHeight / 2,
  };
}

/** The cards lying on the table, then the piles drawn there, with the room each takes. */
export function footprints(
  cards: CardView[],
  piles: PileView[],
  sizeOf: (c: CardView) => Size,
): Footprint[] {
  const onTable = cards
    .filter((c) => c.zone === 'table')
    .map((c) => {
      const { w, h } = cardBox(sizeOf(c), { faceDown: c.faceDown, onPile: !!c.onPile });
      return { id: c.id, x: c.x, y: c.y, w, h, exhausted: c.exhausted };
    });
  const stacked = piles
    .filter((p) => !isOutOfPlay(p))
    .map((p) => ({ id: p.id, x: p.x, y: p.y, ...pileBox(p) }));
  return [...onTable, ...stacked];
}

/**
 * The size of the table's surface, in table units, along each axis: what
 * shows of it (`visible`) while its items fit there, so that it does not
 * scroll; once they reach past it, free room beyond the rightmost or the
 * lowest item, up to where a card lying at the server's bound ends.
 */
export function surfaceSize(
  cards: CardView[],
  piles: PileView[],
  sizeOf: (c: CardView) => Size,
  visible: { w: number; h: number },
): { w: number; h: number } {
  const boxes = footprints(cards, piles, sizeOf).map(visualBox);
  // Rounded up: a turned card's box ends between two units.
  const right = Math.ceil(Math.max(0, ...boxes.map((box) => box.right)));
  const bottom = Math.ceil(Math.max(0, ...boxes.map((box) => box.bottom)));
  return {
    w: axisSize(right, visible.w, FREE_ROOM_RIGHT),
    h: axisSize(bottom, visible.h, FREE_ROOM_BOTTOM),
  };
}

/**
 * How far right the table's content reaches, in table units: its cards and
 * piles, and the frames around the owners' piles. The surface starts at 0,
 * so this is the width the fit zoom brings into view.
 */
export function contentWidth(
  cards: CardView[],
  piles: PileView[],
  sizeOf: (c: CardView) => Size,
): number {
  const items = footprints(cards, piles, sizeOf).map((item) => visualBox(item).right);
  const frames = ownerFrames(piles).map((frame) => frame.x + frame.w);
  // Rounded up: a turned card's box ends between two units.
  return Math.ceil(Math.max(0, ...items, ...frames));
}

/** One axis of the surface: the items' end, the length that shows, and the free room past them. */
function axisSize(end: number, visible: number, freeRoom: number): number {
  if (end <= visible) {
    return visible;
  }
  return Math.max(visible, Math.min(SURFACE_LIMIT, end + freeRoom));
}

/** The frame drawn around an owner's deck and discard pile, in table units. */
export interface OwnerFrame {
  /** The seat of the player, or -1 for the villain (the encounter deck and its discard pile). */
  owner: number;
  /** The label of the scenario deck this frame holds with its discard pile; none for any other frame. */
  label?: string;
  x: number;
  y: number;
  w: number;
  h: number;
}

// Room between the piles and their frame: the count pill under a pile stays inside. The owner's
// name line lies from 30 to 8 units above the frame (Surface.svelte): 10 units past the 30 the
// server leaves above the piles (setup.go), into the empty bottom of the row above, or into the
// scroller's padding for the villain's frame.
const FRAME_PADDING = 10;

/** The label a pile frames itself by: a scenario deck and its discard pile have a frame of their own. */
export function frameLabel(pile: PileView): string | undefined {
  return pile.owner === -1 && pile.label ? pile.label : undefined;
}

/**
 * A frame around each owner's deck and discard pile, with their side decks
 * and side discard piles (the encounter deck and its discard pile for the
 * villain), from where the piles lie, in the order the owners first appear.
 */
export function ownerFrames(piles: PileView[]): OwnerFrame[] {
  const byFrame = new Map<string, PileView[]>();
  for (const pile of piles) {
    // Every pile drawn on the table is framed; the out-of-play ones open from chips instead.
    if (!isOutOfPlay(pile)) {
      const key = `${pile.owner}:${frameLabel(pile) ?? ''}`;
      byFrame.set(key, [...(byFrame.get(key) ?? []), pile]);
    }
  }
  return [...byFrame.values()].map((own) => {
    const owner = own[0]?.owner ?? -1;
    const label = own[0] && frameLabel(own[0]);
    const left = Math.min(...own.map((p) => p.x)) - FRAME_PADDING;
    const top = Math.min(...own.map((p) => p.y)) - FRAME_PADDING;
    const right = Math.max(...own.map((p) => p.x + pileBox(p).w)) + FRAME_PADDING;
    const bottom = Math.max(...own.map((p) => p.y + pileBox(p).h)) + FRAME_PADDING;
    const frame = { owner, x: left, y: top, w: right - left, h: bottom - top };
    return label === undefined ? frame : { ...frame, label };
  });
}

/** An out-of-play pile, as the chip on its owner's frame shows it. */
export interface OutOfPlayChip {
  /** The pile the chip opens. */
  pile: string;
  kind: 'scenarioArea' | 'victory' | 'aside';
  /**
   * What the pile is: a scenario area's label ("The Collection"), "Victory display", "Set-aside
   * cards", "Set-aside Beasty Boys cards" (pileName).
   */
  label: string;
  count: number;
}

/**
 * The chips of an owner's frame, for the out-of-play piles the table has:
 * the scenario's own areas (The Collection) by their label, the victory
 * display, the scenario's set-aside cards, then each modular set it sets
 * aside whole (The Hood), named as `setNames` has it, on the villain's frame
 * (owner -1); a player's own set-aside cards on theirs. A set's chip goes once
 * its pile is empty: the set is in the encounter deck. The sets keep the
 * view's order. The pile ids are the server's (internal/game/state.go).
 */
export function outOfPlayChips(
  owner: number,
  piles: readonly PileView[],
  setNames?: SetNames,
): OutOfPlayChip[] {
  const setAside = { kind: 'aside', label: 'Set-aside cards' } as const;
  if (owner !== -1) {
    return chipsOf([{ ...setAside, pile: asideId(owner) }], piles);
  }
  const victory = { pile: PILE_VICTORY, kind: 'victory', label: 'Victory display' } as const;
  const areas = piles
    .filter((pile) => pile.kind === 'scenarioArea')
    .map((pile) => ({ pile: pile.id, kind: 'scenarioArea', label: pile.label ?? '' }) as const);
  const modularSets = piles
    .filter((pile) => modularAsideSet(pile.id) !== null && pile.count > 0)
    .map((pile) => ({ pile: pile.id, kind: 'aside', label: pileName(pile, setNames) }) as const);
  return chipsOf(
    [...areas, victory, { ...setAside, pile: PILE_SCENARIO_ASIDE }, ...modularSets],
    piles,
  );
}

/** The chips of the wanted piles the table has, with their counts. */
function chipsOf(
  wanted: readonly Omit<OutOfPlayChip, 'count'>[],
  piles: readonly PileView[],
): OutOfPlayChip[] {
  return wanted.flatMap((chip) => {
    const pile = piles.find((p) => p.id === chip.pile);
    return pile ? [{ ...chip, count: pile.count }] : [];
  });
}

/**
 * The chips of each frame, aligned with `frames`: the villain's chips go on the first frame owned by
 * the villain (several frames share owner -1 when the scenario has decks of its own). `setNames`
 * names the modular sets set aside whole (outOfPlayChips).
 */
export function chipsByFrame(
  frames: readonly OwnerFrame[],
  piles: readonly PileView[],
  setNames?: SetNames,
): OutOfPlayChip[][] {
  const seen = new Set<number>();
  return frames.map((frame) => {
    if (seen.has(frame.owner)) {
      return [];
    }
    seen.add(frame.owner);
    return outOfPlayChips(frame.owner, piles, setNames);
  });
}

export interface FanSlot {
  x: number;
  y: number;
  angle: number;
}

/** The first player token, in table units. */
export const FIRST_PLAYER_BOX = { w: 84, h: 70 } as const;

/** The active counter, in table units. */
const ACTIVE_COUNTER_BOX = { w: 70, h: 70 } as const;

/** Each marker's box, in table units. */
export const MARKER_BOXES: Record<MarkerName, { w: number; h: number }> = {
  firstPlayer: FIRST_PLAYER_BOX,
  active: ACTIVE_COUNTER_BOX,
};

/** A card in the hand: about two thirds larger than a card on the table at 100 % (112 × 157). */
export const HAND_CARD = { w: 185, h: 259 } as const;

/** A card in the hand on a narrow screen (900 px wide or less). */
export const HAND_CARD_NARROW = { w: 140, h: 196 } as const;

// A small screen's hand card (a phone, either way up): a quarter of the window's width, within
// these bounds. 151 px is the desktop card as the resting hand shows it (185 px at 82 %).
const SMALL_HAND_CARD_MIN_W = 64;
const SMALL_HAND_CARD_MAX_W = 151;
const SMALL_HAND_CARD_SHARE = 0.25;
const HAND_CARD_RATIO = HAND_CARD.h / HAND_CARD.w;

/** The hand's padding above, below and on each side of its cards, in px: Hand.svelte draws it. */
export const HAND_PADDING = { top: 26, bottom: 18, side: 18 } as const;
const HAND_PADDING_Y = HAND_PADDING.top + HAND_PADDING.bottom;

/**
 * The resting hand shows its base card (HAND_CARD, HAND_CARD_NARROW or
 * smallHandCard) at this scale, from its bottom edge: Hand.svelte draws the
 * raised card at handRestScale to match.
 */
export const HAND_REST_SCALE = 0.82;

/**
 * How far the resting hand drops below its raised place, in px, but on a
 * small screen or a narrow touch screen (900 px wide or less), which drop by
 * smallHandDrop instead (Table.svelte, baseHandDrop).
 */
export const HAND_REST_DROP = 140;

/**
 * A hand card on a small screen (600 px wide or less, or 500 px tall or
 * less), in px: a quarter of the window's width, between 64 and 151 px wide,
 * and never so tall that the raised hand takes more than half the window's
 * height (a phone held sideways).
 */
export function smallHandCard(window: { w: number; h: number }): { w: number; h: number } {
  const fromWidth = window.w * SMALL_HAND_CARD_SHARE;
  const fromHeight = halfHeightCardWidth(window.h);
  const w = Math.floor(
    Math.max(SMALL_HAND_CARD_MIN_W, Math.min(SMALL_HAND_CARD_MAX_W, fromWidth, fromHeight)),
  );
  return { w, h: Math.round(w * HAND_CARD_RATIO) };
}

/**
 * How far the resting hand drops on a small screen or a narrow touch screen,
 * in px: the share of its card height that HAND_REST_DROP is of the desktop
 * card's, so that as much of each card shows.
 */
export function smallHandDrop(cardHeight: number): number {
  return Math.round((cardHeight * HAND_REST_DROP) / HAND_CARD.h);
}

/**
 * The widest hand card that keeps the raised hand, its padding included, to
 * half the window's height, in px: a phone held sideways.
 */
function halfHeightCardWidth(windowHeight: number): number {
  return (windowHeight / 2 - HAND_PADDING_Y) / HAND_CARD_RATIO;
}

/**
 * The height of the resting hand that shows above the window's bottom edge, in
 * px, for its base card and the drop that goes with it.
 */
export function restingStrip(cardHeight: number, drop: number): number {
  return Math.max(0, Math.round(HAND_REST_SCALE * (HAND_PADDING_Y + cardHeight) - drop));
}

// The preview's frame (.peek, Table.svelte): at most 380 px wide, its 10 px padding and 1 px border
// included, never wider than 45 % of the table area, nor taller than the window less 200 px. Keep
// in step with .peek (Table.svelte).
const PREVIEW_MAX_W = 380;
const PREVIEW_AREA_SHARE = 0.45;
const PREVIEW_ROOM_Y = 200;
const PREVIEW_PADDING = 10;
const PREVIEW_BORDER = 1;

/** The raised hand's cards are this share of the preview's card. */
const RAISED_HAND_SHARE = 0.8;

/** On a tablet, where the raised hand stays out of the table's way, they are this share of it. */
const TABLET_RAISED_HAND_SHARE = 0.65;

/**
 * The width of the portrait card the preview shows, in px, from the table
 * area's width (`area.w`) and the window's height (`area.h`), as .peek's CSS
 * sizes it: its frame, less the padding and the border inside it.
 */
export function previewCardWidth(area: { w: number; h: number }): number {
  // The CSS adds the padding only to the width the height allows, not the border.
  const fromHeight = (area.h - PREVIEW_ROOM_Y) * CARD_ASPECT + 2 * PREVIEW_PADDING;
  const frame = Math.min(PREVIEW_MAX_W, area.w * PREVIEW_AREA_SHARE, fromHeight);
  return Math.max(0, frame - 2 * (PREVIEW_PADDING + PREVIEW_BORDER));
}

/**
 * A card of the raised hand, in px: 80 % of the preview's card (see
 * previewCardWidth for `area`), 65 % on a tablet (a touch screen outside dock
 * mode), never smaller than the base card the resting hand shows, and on a
 * small screen never so tall that the raised hand takes more than half the
 * window's height. The preview's card, kept 200 px shorter than the window,
 * leaves room enough for a tablet's selected card, or a card a mouse or a pen
 * hovers, to pop whole in the window (touchPop, hoverPop).
 */
export function raisedHandCard(
  base: { w: number; h: number },
  area: { w: number; h: number },
  opts: { small: boolean; tablet: boolean },
): { w: number; h: number } {
  const share = opts.tablet ? TABLET_RAISED_HAND_SHARE : RAISED_HAND_SHARE;
  let w = Math.round(share * previewCardWidth(area));
  if (opts.small) {
    w = Math.min(w, Math.floor(halfHeightCardWidth(area.h)));
  }
  if (w <= base.w) {
    return base;
  }
  return { w, h: Math.round(w * HAND_CARD_RATIO) };
}

/**
 * How much larger a hand card selected on a tablet pops: Hand.svelte draws it
 * at this scale. A finger hovers nothing, so only that card pops; a mouse or a
 * pen pops the hovered card at HOVER_POP_SCALE.
 */
export const TOUCH_POP_SCALE = 1.15;

/**
 * How much larger the hand card a mouse or a pen hovers pops: Hand.svelte
 * draws it at this scale, and so a card kept up after a reorder, or selected
 * outside a tablet.
 */
export const HOVER_POP_SCALE = 1.3;

/**
 * How far the hand card a mouse or a pen hovers rises from its slot as it
 * pops, in px, unless it takes more to show whole above the window's bottom
 * edge (hoverPop).
 */
export const HOVER_POP_RISE = 31;

/**
 * Where a hand card selected on a tablet pops to, in px: the translation
 * Hand.svelte draws it at, popped at TOUCH_POP_SCALE and tilted as on `slot`,
 * in place of its sag on the arc. Its lowest corner then rests on the hand's
 * bottom padding line, as the bottom edge of the middle card at rest does,
 * whatever its slot: the whole card shows above the window's bottom edge, the
 * sagging end cards included. Across, it moves only as far as it takes to
 * keep within `room`, the raised fan's (in px from the hand's middle, as
 * `slot.x`): popped, a tilted end card reaches past it.
 */
export function touchPop(
  slot: FanSlot,
  card: { w: number; h: number },
  room: { left: number; right: number },
): { x: number; y: number } {
  return {
    x: popShift(slot, card, TOUCH_POP_SCALE, room),
    y: restingPopY(slot, card, TOUCH_POP_SCALE),
  };
}

/**
 * Where a hand card a mouse or a pen hovers pops to, in px: the translation
 * Hand.svelte draws it at, popped at HOVER_POP_SCALE and tilted as on `slot`,
 * in place of its sag on the arc; and so a card kept up after a reorder, or
 * selected outside a tablet. It rises HOVER_POP_RISE from its slot, but a
 * sagging end card rises as far as it takes for its lowest corner to rest on
 * the hand's bottom padding line, as touchPop's does: the whole card shows
 * above the window's bottom edge. Across, it moves only as far as it takes to
 * keep within `room`, the raised fan's (as touchPop's).
 */
export function hoverPop(
  slot: FanSlot,
  card: { w: number; h: number },
  room: { left: number; right: number },
): { x: number; y: number } {
  const risen = slot.y - HOVER_POP_RISE;
  return {
    x: popShift(slot, card, HOVER_POP_SCALE, room),
    y: Math.min(risen, restingPopY(slot, card, HOVER_POP_SCALE)),
  };
}

/**
 * How far a hand card popped at `scale` and tilted as on `slot` moves across,
 * in px, to keep within `room`: not at all unless it reaches past it.
 */
function popShift(
  slot: FanSlot,
  card: { w: number; h: number },
  scale: number,
  room: { left: number; right: number },
): number {
  // Scaled about its pivot, the popped card is drawn as a larger card on the same slot would be.
  const popped = { w: scale * card.w, h: scale * card.h };
  const reach = fanExtent([slot], popped);
  if (reach.left < room.left) {
    return room.left - reach.left;
  }
  if (reach.right > room.right) {
    return room.right - reach.right;
  }
  return 0;
}

/**
 * The translation down, in px, that rests the lowest corner of a hand card
 * popped at `scale` and tilted as on `slot` on the hand's bottom padding line,
 * where the bottom edge of the middle card at rest lies.
 */
function restingPopY(slot: FanSlot, card: { w: number; h: number }, scale: number): number {
  const angle = toRadians(slot.angle);
  // The card turns and scales about a point this far below its bottom edge (FAN_PIVOT).
  const pivotDrop = (FAN_PIVOT - 1) * card.h;
  // Popped and tilted, its lowest corner, a bottom one, lies this far below that point.
  const lowestCorner =
    scale * ((card.w / 2) * Math.abs(Math.sin(angle)) - pivotDrop * Math.cos(angle));
  return -pivotDrop - lowestCorner;
}

/**
 * The scale the resting hand is drawn at, from its bottom edge: its raised
 * cards then show as large as its base cards at HAND_REST_SCALE.
 */
export function handRestScale(base: { w: number }, raised: { w: number }): number {
  // The ratio first: an unchanged card keeps HAND_REST_SCALE exactly.
  return HAND_REST_SCALE * (base.w / raised.w);
}

/**
 * How far the resting hand drops below its raised place, in px, so that its
 * raised cards, drawn at handRestScale, show as tall a part above the window's
 * bottom edge as the base card at HAND_REST_SCALE dropped by `baseDrop`. The
 * cards are measured, not the hand's box: its top padding lies above them.
 */
export function handRestDrop(
  base: { w: number; h: number },
  baseDrop: number,
  raised: { w: number; h: number },
): number {
  const baseShown = HAND_REST_SCALE * (base.h + HAND_PADDING.bottom) - baseDrop;
  const scale = handRestScale(base, raised);
  return Math.max(0, Math.round(scale * (raised.h + HAND_PADDING.bottom) - baseShown));
}

/** How far a hand's room lies in from the left and right edges of the table, in px. */
export interface HandInsets {
  left: number;
  right: number;
}

const toRadians = (degrees: number) => (degrees * Math.PI) / 180;

/** The least share of each card's width a raised fan shows, beside the next card (filledHandCard). */
const FILLED_FAN_MIN_SHOW = 0.25;

/** The room between two resting fans side by side, as seen, in px. */
export const HANDS_GAP = 48;

/**
 * Where two resting fans lie side by side, HANDS_GAP apart and centred
 * together: the offset of each one's middle from the middle of the hands'
 * room, in px as seen, given each fan's width as seen (restingFanWidth).
 */
export function fanOffsets(first: number, second: number): [number, number] {
  const total = first + HANDS_GAP + second;
  return [(first - total) / 2, (total - second) / 2];
}

// A hand card turns on the arc about a point below its bottom middle, at this share of its height
// from its top. Keep in step with .fan's transform-origin (Hand.svelte).
export const FAN_PIVOT = 1.1;

/** How a hand card is drawn on the screen: its middle, its upright width and its clockwise tilt. */
export interface HandPose {
  centre: Point;
  width: number;
  degrees: number;
}

/**
 * What draws a hand card at `from` instead of `to`, its own pose: a scale and a clockwise turn
 * about `pivot`, then a shift, all on the screen. The turn and the scale take its middle around the
 * pivot, which the shift makes up for.
 */
export function poseShift(
  from: HandPose,
  to: HandPose,
  pivot: Point,
): { x: number; y: number; scale: number; degrees: number } {
  const scale = to.width > 0 ? from.width / to.width : 1;
  const degrees = from.degrees - to.degrees;
  const cos = Math.cos(toRadians(degrees));
  const sin = Math.sin(toRadians(degrees));
  const armX = to.centre.x - pivot.x;
  const armY = to.centre.y - pivot.y;
  return {
    x: from.centre.x - pivot.x - scale * (armX * cos - armY * sin),
    y: from.centre.y - pivot.y - scale * (armX * sin + armY * cos),
    scale,
    degrees,
  };
}

/**
 * How far the fan's cards reach left and right of the hand's middle, in px,
 * as drawn: each card is tilted on the arc about a point below its bottom
 * middle, so that the end cards' top outer corners reach past their slots. An
 * empty hand keeps a card's room.
 */
export function fanExtent(
  slots: FanSlot[],
  card: { w: number; h: number },
): { left: number; right: number } {
  if (slots.length === 0) {
    return { left: -card.w / 2, right: card.w / 2 };
  }
  const xs = slots.flatMap((slot) => cornerXs(slot, card));
  return { left: Math.min(...xs), right: Math.max(...xs) };
}

/** Where the corners of a card on its slot lie across, as drawn on the arc. */
function cornerXs(slot: FanSlot, card: { w: number; h: number }): number[] {
  const angle = toRadians(slot.angle);
  const top = -FAN_PIVOT * card.h;
  const bottom = (1 - FAN_PIVOT) * card.h;
  const corners = [
    { x: -card.w / 2, y: top },
    { x: card.w / 2, y: top },
    { x: -card.w / 2, y: bottom },
    { x: card.w / 2, y: bottom },
  ];
  // Turned clockwise on the screen, where y grows downward.
  return corners.map((corner) => slot.x + corner.x * Math.cos(angle) - corner.y * Math.sin(angle));
}

/**
 * How wide the fan of a resting hand of `n` cards shows on the screen, in px:
 * its cards laid out for a hand `handWidth` wide (restingFanPositions), tilted
 * end cards included, at the rest scale.
 */
export function restingFanWidth(
  n: number,
  handWidth: number,
  restCard: { w: number },
  raisedCard: { w: number; h: number },
): number {
  const extent = fanExtent(restingFanPositions(n, handWidth, restCard.w, raisedCard.w), raisedCard);
  return handRestScale(restCard, raisedCard) * (extent.right - extent.left);
}

/**
 * Lays out `n` cards of a resting hand (restingFanPositions): the cards
 * overlap by 40, more when the row does not fit `width` (keeping 112 plus
 * 35 % of a card for the tilted outer cards, the 112 growing with a card
 * wider than 185), and turn 5 degrees apart, 44 at most in total. Each card
 * sags by how far a circle of radius 1260 falls away from its top at that
 * angle.
 *
 * Coordinates are relative to the fan centre, the middle of the middle card:
 * `x` grows to the right, `y` grows downward (outer cards sit lower), `angle`
 * is in degrees, clockwise.
 */
export function fanPositions(n: number, width: number, cardWidth: number = HAND_CARD.w): FanSlot[] {
  if (n <= 0) {
    return [];
  }
  const gaps = Math.max(1, n - 1);
  const roomy = cardWidth - FAN_OVERLAP;
  // A card up to the desktop's keeps FAN_SIDE_ROOM; a larger one keeps a room in proportion
  // to its width, as its corners swing out in proportion.
  const sideRoom = FAN_SIDE_ROOM * Math.max(1, cardWidth / HAND_CARD.w);
  const fitted = (width - sideRoom - (1 + FAN_TILT_ROOM) * cardWidth) / gaps;
  // Never below 0: with no room at all, the cards pile up rather than swap places.
  return arcSlots(n, Math.max(0, Math.min(roomy, fitted)));
}

/**
 * Lays out `n` cards of a raised hand over the whole of `width`, as
 * fanPositions does, but for its pitch: the largest that keeps the fan as
 * drawn (fanExtent, tilted end cards included) within `width`, the cards
 * still overlapping by 40 at least. The end cards' outer corners reach the
 * farthest, so that the drawn width grows with the pitch by one pitch per
 * gap from that of the cards piled up. Never below 0: with no room at all,
 * the cards pile up.
 */
export function filledFanPositions(
  n: number,
  width: number,
  card: { w: number; h: number },
): FanSlot[] {
  if (n <= 0) {
    return [];
  }
  const gaps = Math.max(1, n - 1);
  const piled = fanExtent(arcSlots(n, 0), card);
  const fitted = (width - (piled.right - piled.left)) / gaps;
  return arcSlots(n, Math.max(0, Math.min(card.w - FAN_OVERLAP, fitted)));
}

/**
 * The raised card of a fan of `n` cards over `width` (filledFanPositions):
 * `card`, shrunk so that each card shows at least FILLED_FAN_MIN_SHOW of its
 * width beside the next one, never below `base`. The fan of piled cards is
 * drawn in proportion to the card, so that the widest card that fits follows
 * from that of a card 1 px wide.
 */
export function filledHandCard(
  card: { w: number; h: number },
  base: { w: number; h: number },
  n: number,
  width: number,
): { w: number; h: number } {
  if (n <= 1) {
    return card;
  }
  const piled = fanExtent(arcSlots(n, 0), { w: 1, h: HAND_CARD_RATIO });
  const widest = Math.floor(width / ((n - 1) * FILLED_FAN_MIN_SHOW + piled.right - piled.left));
  // The sizes themselves, so that an unchanged card keeps its rest scale exactly (handRestScale).
  if (widest >= card.w) {
    return card;
  }
  if (widest <= base.w) {
    return base;
  }
  return { w: widest, h: Math.round(widest * HAND_CARD_RATIO) };
}

/**
 * Lays out `n` cards `pitch` apart on the fan's arc: they turn 5 degrees
 * apart, 44 at most in total, and each sags by how far a circle of radius
 * 1260 falls away from its top at its angle.
 */
function arcSlots(n: number, pitch: number): FanSlot[] {
  const gaps = Math.max(1, n - 1);
  const step = Math.min(FAN_MAX_STEP_DEG, FAN_MAX_TOTAL_DEG / gaps);
  return Array.from({ length: n }, (_, i) => {
    const t = i - (n - 1) / 2;
    const angle = t * step;
    return {
      x: t * pitch,
      y: FAN_RADIUS * (1 - Math.cos(toRadians(angle))),
      angle,
    };
  });
}

/**
 * The fan of the resting hand, in the raised hand's px: laid out for the base
 * card the resting hand shows (`restCardWidth`), then spread by as much as the
 * rest scale (handRestScale) draws the raised card (`cardWidth`) smaller. On
 * screen, the resting fan is then the base card's at HAND_REST_SCALE.
 */
export function restingFanPositions(
  n: number,
  width: number,
  restCardWidth: number,
  cardWidth: number,
): FanSlot[] {
  const spread = cardWidth / restCardWidth;
  return fanPositions(n, width, restCardWidth).map((slot) => ({
    x: slot.x * spread,
    y: slot.y * spread,
    angle: slot.angle,
  }));
}

// The free slot of a player's row: room for the played card with 40 free on
// each side, as the setup leaves between the cards it puts in play
// (internal/game/setup.go). Turned 15° when exhausted, a portrait card reaches
// about 18 further on each side: 40 lets two neighbours both be exhausted
// without overlapping. The row is as high as a portrait card.
const SLOT_ROW_HEIGHT = PORTRAIT_CARD.h;
export const SLOT_GAP = 40;

/** A card slot of a row: a portrait card and the gap after it, 152 units. */
export const CARD_SLOT = PORTRAIT_CARD.w + SLOT_GAP;

/** What the free slot of a row depends on: what lies on the table. */
type SlotTable = Pick<TableView, 'cards' | 'piles' | 'firstPlayer' | 'active'>;

/**
 * The free slot for a played card, from the hand or from a pile box: the
 * first spot of the player's row, from its deck on, where the card, as wide as
 * it lands, keeps 40 free on each side. The spots tried are the deck's x and
 * the spot 40 past the right edge of each thing in the row, taken up to the
 * grid, from left to right: the card lands right after the last card or pile
 * of the row, or in the first hole wide enough before it. On a fresh row, the
 * deck, the discard pile, any side piles and the identity lie closer together
 * than that, so the card lands after the identity. The row is the height of
 * the player's deck (the top of the table, from x 0, without one). Every
 * table card and pile reaching into the row is in the way, and so is every
 * marker the table has.
 */
export function freeSlot(
  played: CardView,
  table: SlotTable,
  seat: number,
  sizeOf: (card: CardView) => Size,
): { x: number; y: number } {
  // Played from the hand or explicitly from a pile, a card lands face up (applyPlay, internal/game/apply.go),
  // but an encounter card out of a hand (playedFaceDown), dealt face down as encounter cards are.
  const faceDown = played.zone === 'hand' && isEncounterCard(played);
  const width = cardBox(sizeOf(played), { faceDown }).w;
  const deck = table.piles.find((pile) => pile.kind === 'deck' && pile.owner === seat);
  return slotInRow(width, { x: deck?.x ?? 0, y: deck?.y ?? 0 }, table, sizeOf);
}

/**
 * Where a card taken off its stack goes (the inspector's Detach): in the row of
 * its stack, as a played card lands in a player's row (freeSlot), the spots
 * tried starting from the stack's main card, `host`, so that the card lands
 * past the stack, or in the first hole wide enough after it. The card lies as
 * it shows, face down or not; it is not in its own way.
 */
export function detachSlot(
  detached: CardView,
  host: CardView,
  table: SlotTable,
  sizeOf: (card: CardView) => Size,
): { x: number; y: number } {
  const width = cardBox(sizeOf(detached), { faceDown: detached.faceDown }).w;
  const others = { ...table, cards: table.cards.filter((card) => card.id !== detached.id) };
  return slotInRow(width, { x: host.x, y: host.y }, others, sizeOf);
}

/**
 * The first spot of the row starting at `start`, from its x on, where a card
 * that wide keeps SLOT_GAP free on each side: the start itself, or SLOT_GAP
 * past the right edge of a thing in the row, taken up to the grid, from left
 * to right. Every table card and pile reaching into the row, as high as a
 * portrait card, is in the way, and so is every marker the table has.
 */
function slotInRow(
  width: number,
  start: { x: number; y: number },
  table: SlotTable,
  sizeOf: (card: CardView) => Size,
): { x: number; y: number } {
  const { y } = start;
  const markers = MARKERS.flatMap((name) => {
    const at = markerPoint(table, name);
    return at ? [{ id: name, ...at, ...MARKER_BOXES[name] }] : [];
  });
  const items = [...footprints(table.cards, table.piles, sizeOf), ...markers].filter(
    (item) => item.y < y + SLOT_ROW_HEIGHT && visualBox(item).bottom > y,
  );
  const isFree = (x: number) =>
    items.every((item) => {
      const box = visualBox(item);
      return box.right <= x - SLOT_GAP || box.left >= x + width + SLOT_GAP;
    });
  const pastItems = items
    .map((item) => ceilTo(visualBox(item).right + SLOT_GAP, GRID))
    .filter((x) => x >= start.x);
  const candidates = [start.x, ...pastItems].sort((a, b) => a - b);
  // The last spot lies past every item, so there is always a free one.
  return { x: candidates.find(isFree) ?? Math.max(...candidates), y };
}
