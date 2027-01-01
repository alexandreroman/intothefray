// A double-size card is a normal card folded in two: turned over on the table, it opens like a book,
// or closes back (TableMotion #fold in motion.svelte.ts plays it). Three sides move, all about the
// middle of the crease, which is the middle of the open card:
// - the base, the open card clipped to the half that stays on the table;
// - the cover, the normal card, which lies over the base and swings up about the crease to edge-on;
// - the leaf, the open card clipped to its other half, the cover's inner side: it takes over from
//   edge-on, and lands flat beside the base.
// Edge-on, a side is not drawn at all (opacity): WebKit would still paint a sliver of it.
// Everything here is told as the card opens: it closes on the same keyframes, played in reverse.

import type { Size } from '../lib/types';

/** The cover swings half a turn about the crease: to edge-on, then the leaf lands flat. */
export const SWING_MS = 480;
/** A cover that stands upright over a half lying on its side first turns a quarter in its plane. */
export const QUARTER_TURN_MS = 180;

/** How the crease of an open card runs, through its middle. */
export type Crease = 'vertical' | 'horizontal';

/** How a card of that size folds in two; undefined for a normal card, which does not. */
export function creaseOf(size: Size): Crease | undefined {
  switch (size) {
    case 'dland':
      return 'vertical';
    case 'dstd':
      return 'horizontal';
    default:
      return undefined;
  }
}

/** A side as it is drawn, in its own units: both sides of a card share their top-left corner. */
interface Side {
  w: number;
  h: number;
}

/** The keyframes of each side, over the whole motion, as the card opens. */
export interface Fold {
  duration: number;
  /** The transform-origin of the cover, in its own box: the middle of the crease. The open card's is its own middle. */
  coverOrigin: string;
  cover: Keyframe[];
  leaf: Keyframe[];
  leafClip: string;
  base: Keyframe[];
  /** The base's shadow comes as the cover takes its own away: together, they would show twice as dark. */
  baseShade: Keyframe[];
  /** The base's tokens and tabs show once the cover, which carries them too, is out of sight. */
  baseCounters: Keyframe[];
}

// How far a clipped half still shows past the card's outer edges: its shadow, its tabs, its glow.
const CLIP_ROOM = '-80px';
const CLIPPED_AWAY = 'inset(0px 0px 100% 0px)';

/** The clips of an open card to each of its halves, cut along the crease. */
const HALF_CLIPS: Record<Crease, { base: string; leaf: string }> = {
  vertical: {
    base: `inset(${CLIP_ROOM} 50% ${CLIP_ROOM} ${CLIP_ROOM})`,
    leaf: `inset(${CLIP_ROOM} ${CLIP_ROOM} ${CLIP_ROOM} 50%)`,
  },
  horizontal: {
    base: `inset(${CLIP_ROOM} ${CLIP_ROOM} 50% ${CLIP_ROOM})`,
    leaf: `inset(50% ${CLIP_ROOM} ${CLIP_ROOM} ${CLIP_ROOM})`,
  },
};

/**
 * The turns about the crease that take the cover from flat to edge-on, and put the leaf edge-on
 * before it lands: both stand up toward the viewer.
 */
const EDGE_ON: Record<Crease, { cover: string; leaf: string; flat: string }> = {
  vertical: { cover: 'rotateY(90deg)', leaf: 'rotateY(-90deg)', flat: 'rotateY(0deg)' },
  horizontal: { cover: 'rotateX(-90deg)', leaf: 'rotateX(90deg)', flat: 'rotateX(0deg)' },
};

/**
 * The motion of a normal card, the cover, opening into a double one folded along that crease, seen
 * from that depth (a perspective() transform function).
 */
export function foldFrames(crease: Crease, open: Side, cover: Side, perspective: string): Fold {
  const half = crease === 'vertical' ? { w: open.w / 2, h: open.h } : { w: open.w, h: open.h / 2 };
  const turnsQuarter = half.w > half.h !== cover.w > cover.h;
  const quarterMs = turnsQuarter ? QUARTER_TURN_MS : 0;
  const duration = quarterMs + SWING_MS;
  const swingsAt = quarterMs / duration;
  const edgeOnAt = (quarterMs + SWING_MS / 2) / duration;
  const turn = EDGE_ON[crease];

  // The cover's middle, from the middle of the crease: in its own box, then over the base.
  const own = { x: (cover.w - open.w) / 2, y: (cover.h - open.h) / 2 };
  const onBase = { x: (half.w - open.w) / 2, y: (half.h - open.h) / 2 };
  // The same functions in every keyframe, so that each is interpolated on its own: the cover's
  // middle goes straight to the base's as it turns about it.
  const coverAt = (about: string, middle: { x: number; y: number }, degrees: number) =>
    `${perspective} ${about} translate(${middle.x}px, ${middle.y}px) rotate(${degrees}deg)` +
    ` translate(${-own.x}px, ${-own.y}px)`;
  const quarter = turnsQuarter ? 90 : 0;
  const coverEdgeOn = coverAt(turn.cover, onBase, quarter);
  const upright: Keyframe = {
    transform: coverAt(turn.flat, own, 0),
    opacity: 1,
    offset: 0,
    easing: 'ease-in-out',
  };

  const leafEdgeOn = `${perspective} ${turn.leaf}`;
  const clip = HALF_CLIPS[crease];
  // While the cover turns in its plane, the base would stick out from under it.
  const waiting: Keyframe[] = [
    { clipPath: CLIPPED_AWAY, offset: 0 },
    { clipPath: CLIPPED_AWAY, offset: swingsAt },
  ];

  return {
    duration,
    coverOrigin: `${open.w / 2}px ${open.h / 2}px`,
    cover: [
      ...(turnsQuarter ? [upright] : []),
      {
        transform: coverAt(turn.flat, onBase, quarter),
        opacity: 1,
        offset: swingsAt,
        easing: 'ease-in',
      },
      { transform: coverEdgeOn, opacity: 1, offset: edgeOnAt },
      { transform: coverEdgeOn, opacity: 0, offset: edgeOnAt },
      { transform: coverEdgeOn, opacity: 0, offset: 1 },
    ],
    leaf: [
      { transform: leafEdgeOn, opacity: 0, offset: 0 },
      { transform: leafEdgeOn, opacity: 0, offset: edgeOnAt },
      { transform: leafEdgeOn, opacity: 1, offset: edgeOnAt, easing: 'ease-out' },
      { transform: `${perspective} ${turn.flat}`, opacity: 1, offset: 1 },
    ],
    leafClip: clip.leaf,
    base: [
      ...(turnsQuarter ? waiting : []),
      { clipPath: clip.base, offset: swingsAt },
      { clipPath: clip.base, offset: 1 },
    ],
    baseShade: [
      { opacity: 0, offset: 0 },
      { opacity: 0, offset: swingsAt },
      { opacity: 1, offset: edgeOnAt },
      { opacity: 1, offset: 1 },
    ],
    baseCounters: [
      { opacity: 0, offset: 0 },
      { opacity: 0, offset: edgeOnAt },
      { opacity: 1, offset: 1 },
    ],
  };
}

/** The crease a card element is drawn with (CardView's data-crease); undefined for a normal card. */
function drawnCrease(card: HTMLElement): Crease | undefined {
  return card.dataset.crease as Crease | undefined;
}

/** The size a card is drawn at, as CardView sets it inline: a copy off the page has no other. */
function drawnSide(card: HTMLElement): Side {
  return { w: Number.parseFloat(card.style.width), h: Number.parseFloat(card.style.height) };
}

/**
 * How a card turned over from one side to the other opens or closes, and its motion; null when it
 * does not fold, and turns over as any card: both sides are double or neither is, it is exhausted,
 * or the sides do not share their top-left corner (dock mode drew it elsewhere).
 */
export function foldBetween(
  oldSide: HTMLElement,
  newSide: HTMLElement,
  perspective: string,
): { opens: boolean; fold: Fold } | null {
  const from = drawnCrease(oldSide);
  const to = drawnCrease(newSide);
  const crease = from ?? to;
  if (crease === undefined || (from !== undefined && to !== undefined)) {
    return null;
  }
  const tilted = [oldSide, newSide].some((side) => side.classList.contains('exhausted'));
  const sharesCorner =
    oldSide.style.left === newSide.style.left && oldSide.style.top === newSide.style.top;
  if (tilted || !sharesCorner) {
    return null;
  }
  const opens = to !== undefined;
  const [open, cover] = opens ? [newSide, oldSide] : [oldSide, newSide];
  return { opens, fold: foldFrames(crease, drawnSide(open), drawnSide(cover), perspective) };
}
