// What the card boxes (Search, Look at top, Browse, the stage choice) show
// and offer: the pile names, the order of the tiles, and the actions of a
// tile. As in actions.ts, the client mirrors the server's permissions
// (internal/game/action.go) only to hide what would be refused.

import type {
  Action,
  CardView,
  PackFace,
  PileKind,
  PileView,
  Size,
  Stage,
  TableView,
  View,
} from '../lib/types';
import {
  discardPileOf,
  homeDeckFor,
  isDeck,
  pileName,
  type SetNames,
  type TableElement,
} from './actions';
import { freeSlot, isDiscardPile, isOutOfPlay } from './layout';
import { creditedSeatAmong, heroNoun, ownSeats, PILE_ENCOUNTER, seatPlayer } from './seats';

/** A box opened by the client alone: browsing a public pile, or choosing a stage card. */
export type LocalBox = { kind: 'browse'; pile: string } | { kind: 'stage'; stage: string };

/**
 * What a box shows, as the current view has it: the cards of a pile, top
 * first (a Look or a Search the server sent, or a public pile browsed), or
 * the cards of a stage. The box lists the cards of a stage and of an
 * out-of-play pile by card number instead (compareCardNumbers).
 */
export type ShownBox =
  | { kind: 'pile'; pile: PileView; mode: 'top' | 'search' | 'browse'; cards: readonly string[] }
  | { kind: 'stage'; stage: Stage };

/** How the stage choice names a face, as the history does: "Rhino (stage II)", "The Break-In! (1A)". */
export function stageFaceName(face: PackFace | undefined, index: number): string {
  if (!face) {
    return `Face ${index + 1}`;
  }
  const stage = stageLabel(face);
  return stage ? `${face.name} (${stage})` : face.name;
}

/**
 * How a stage card's face names its stage: a main scheme by its own number
 * ("1A"), any other stage card as "stage I". Undefined for a face without a stage.
 */
export function stageLabel(face: PackFace): string | undefined {
  if (!face.stage) {
    return undefined;
  }
  return face.type === 'main_scheme' ? face.stage : `stage ${face.stage}`;
}

/**
 * Orders cards by card number, their code: codes are zero-padded, so their text order is the
 * numeric one, "01043a" before "01043b". Cards without a code (face down) go last; cards of
 * one code by id, so that their order does not change with the pile's.
 */
export function compareCardNumbers(a: CardView, b: CardView): number {
  if (a.code === b.code) {
    return compareText(a.id, b.id);
  }
  if (a.code === undefined) {
    return 1;
  }
  if (b.code === undefined) {
    return -1;
  }
  return compareText(a.code, b.code);
}

// Plain code unit order: localeCompare could rank digits and letters otherwise.
function compareText(a: string, b: string): number {
  if (a < b) {
    return -1;
  }
  if (a > b) {
    return 1;
  }
  return 0;
}

/** An action of a tile, which its context menu lists (contextItems.ts). */
export interface TileAction {
  /** 'draw', 'play', 'discard', 'bottom' or 'shuffle'. */
  id: string;
  label: string;
  /** Built when chosen: Play looks for the first free slot then. */
  run: () => Action;
}

/** What the tile actions need to know about the table. */
export interface TileContext {
  view: View;
  /** The viewer's selected deck: a card of a pile that is not one of theirs is played to its row. */
  selected: number;
  sizeOf: (card: CardView) => Size;
}

/**
 * The name of a pile from the viewer's side, as the box titles say it: "Your deck", "Sam's
 * discard", "Your Invocation deck", "Sam's Invocation discard", "Set-aside Beasty Boys cards" (a
 * modular set set aside whole, named as `setNames` has it: see pileName). With several decks of
 * their own, the viewer reads which one: "Your Spider-Man deck" rather than "Your deck"
 * (heroNoun).
 */
export function pileTitle(pile: PileView, view: View, setNames?: SetNames): string {
  const owned = (noun: string) => ownedName(pile, view, noun);
  switch (pile.kind) {
    case 'deck':
      return owned('deck');
    case 'discard':
      return owned('discard');
    case 'sideDeck':
    case 'sideDiscard':
      return owned(pileName(pile));
    case 'aside':
      // The scenario's own set-aside cards and its modular sets set aside whole belong to nobody.
      return pile.owner === -1 ? pileName(pile, setNames) : owned('set-aside cards');
    default:
      // The encounter and scenario piles, the victory display and the scenario areas are shared:
      // nobody's.
      return pileName(pile);
  }
}

/**
 * The noun after "Your" for a pile of one of the viewer's own decks, its hero named first
 * (heroNoun); else after "<name>'s".
 */
function ownedName(pile: PileView, view: View, noun: string): string {
  if (ownSeats(view).includes(pile.owner)) {
    return `Your ${heroNoun(view, pile.owner, noun)}`;
  }
  return `${seatPlayer(view, pile.owner)?.name ?? 'Another player'}'s ${noun}`;
}

/**
 * Whether the viewer may shuffle a set-aside pile into the encounter deck from
 * its box: the scenario's own, a modular set's set aside whole (The Hood), or
 * that of one of their own seats (`seats`), once it holds cards and the table
 * (`piles`) has an encounter deck.
 */
export function canShuffleIn(
  pile: PileView,
  seats: readonly number[],
  piles: readonly PileView[],
): boolean {
  const allowed = pile.owner === -1 || seats.includes(pile.owner);
  return (
    pile.kind === 'aside' &&
    allowed &&
    pile.count > 0 &&
    piles.some((other) => other.id === PILE_ENCOUNTER)
  );
}

/** A player's decks and discard piles, whose cards their owner draws from a box. */
const PLAYER_PILES: readonly PileKind[] = ['deck', 'discard', 'sideDeck', 'sideDiscard'];

/**
 * The actions of a card in a pile box, in menu order: Draw from an own deck
 * (Take to hand from an own discard pile, side ones too: its cards are not
 * drawn, though both go to the hand), Play to
 * the first free slot of the credited deck's row (creditedSeat), face up even
 * out of a deck that hides its cards, Discard, Put at the bottom of the deck
 * (the deck it lies in for an encounter card in a player's deck), and Shuffle
 * into deck for the out-of-play and discard piles. Another player's decks or
 * set-aside cards cannot be touched.
 */
export function tileActions(card: CardView, pile: PileView, context: TileContext): TileAction[] {
  const seats = ownSeats(context.view);
  const own = seats.includes(pile.owner);
  const shared = pile.owner === -1;
  const outOfPlay = isOutOfPlay(pile);
  const discardPile = isDiscardPile(pile.kind);
  const privatePile = pile.kind === 'deck' || pile.kind === 'sideDeck' || pile.kind === 'aside';
  if (privatePile && !own && !shared) {
    return [];
  }

  const actions: TileAction[] = [];
  // An encounter card in a player's deck or discard pile (Mysterio) goes to that player's hand too.
  if (own && PLAYER_PILES.includes(pile.kind)) {
    actions.push({
      id: 'draw',
      label: discardPile ? 'Take to hand' : 'Draw',
      run: () => ({ kind: 'toHand', card: card.id }),
    });
  }
  const table = context.view.table;
  if (table) {
    actions.push({ id: 'play', label: 'Play', run: () => playAction(card, pile, table, context) });
  }

  // A card in a discard pile is discarded already; a side deck's card without one has nowhere to go.
  // A card of a deck whose cards are discarded to its bottom (Sense) is put there from that deck by
  // Put at the bottom of the deck.
  const piles = context.view.table?.piles ?? [];
  const discard = discardPileOf(card, piles);
  if (!discardPile && discard !== null && discard !== pile.id) {
    actions.push({
      id: 'discard',
      label: 'Discard',
      run: () => ({ kind: 'discard', card: card.id }),
    });
  }

  // A deck's card goes under its own deck; an out-of-play card under its home
  // deck, and an out-of-play or discarded card can be shuffled into it. Only
  // its owner (or anyone, for the encounter deck) may touch that home deck.
  const canGoHome = homeDeckFor(card, seats, piles) !== undefined;
  if (isDeck(pile) || (outOfPlay && canGoHome)) {
    actions.push({
      id: 'bottom',
      label: 'Put at the bottom of the deck',
      run: () => bottomOf(card, pile),
    });
  }
  if ((outOfPlay || discardPile) && canGoHome) {
    actions.push({
      id: 'shuffle',
      label: 'Shuffle into deck',
      run: () => ({ kind: 'toDeck', card: card.id, where: 'shuffle' }),
    });
  }
  return actions;
}

/**
 * The card put at the bottom of the deck it lies in. An encounter card in a player's deck
 * (Mysterio) names that deck: without it, the server sends the card to its home, the encounter
 * deck, not to the deck it is in.
 */
function bottomOf(card: CardView, pile: PileView): Action {
  if (isDeck(pile) && pile.owner !== card.owner) {
    return { kind: 'toDeck', card: card.id, where: 'bottom', pile: pile.id };
  }
  return { kind: 'toDeck', card: card.id, where: 'bottom' };
}

function playAction(
  card: CardView,
  pile: PileView,
  table: TableView,
  context: TileContext,
): Action {
  const { view, selected, sizeOf } = context;
  // The card first: an own card of a shared pile goes to its own deck's row.
  const touched: TableElement[] = [
    { kind: 'card', id: card.id },
    { kind: 'pile', id: pile.id },
  ];
  const seat = creditedSeatAmong(touched, view, selected) ?? selected;
  const { x, y } = freeSlot(card, table, seat, sizeOf);
  // An explicit Play shows the card, even out of a deck that hides its cards; a drag lands it face down.
  return { kind: 'play', card: card.id, x, y, faceUp: true };
}

// ---- The box's size outside dock mode ----

/** The box's widest, in px. */
const BOX_MAX_WIDTH = 1200;

/**
 * A tile's widest, in px: six columns in the widest box. The tiles follow the raised hand's
 * card where it matters, on a small window; a large screen's raised card would make a box of few
 * oversized cards.
 */
const BOX_TILE_MAX = 180;

// The room around the box and inside it, in px. Keep in step with .backdrop's padding and .box's
// border (Dialog.svelte), and with .mgrid's padding and gap (CardBox.svelte).
const BACKDROP_PADDING = 16;
const BOX_BORDER = 1;
const GRID_PADDING_X = 16;
const GRID_PADDING_Y = 14;
const GRID_GAP = 14;

// The box's header and footer on one line, in px. They mirror the CSS of CardBox.svelte and must
// change together: .mhead's padding and bottom border around its tallest item, the filter
// (.mhead .filter: its padding and border around a line of the page's 14px/1.4 text, tokens.css);
// .mfoot's padding and top border around its 40 px buttons (.btn-primary.compact, tokens.css).
// On a tablet (.app.tablet) the filter and the footer's buttons are 44 px high, a finger's target.
// A wrapped header is left out: every box of a window opens at the same size, whatever its title.
const HEAD_FRAME = 2 * 14 + 1;
const FILTER_HEIGHT = 2 * 7 + 2 * 1 + 14 * 1.4;
const FOOT_FRAME = 2 * 12 + 1;
const FOOT_BUTTON_HEIGHT = 40;
const TABLET_TARGET = 44;

// The share of the window's height a wide dialog's column takes at most: .box.wide's max-height,
// min(88vh, 100vh - 32px) (Dialog.svelte), the 32 px being the backdrop's padding.
const COLUMN_MAX_SHARE = 0.88;

/** A card is 1.4 times as high as wide: a box's 5:7 tile too. */
export const CARD_RATIO = 1.4;

/** The columns of a box's grid, the width of their tiles and the box's width, in px. */
interface BoxGrid {
  columns: number;
  tile: number;
  width: number;
}

/**
 * The grid of a box whose tiles are as wide as `raisedCard` (the raised hand's card, px), at most
 * BOX_TILE_MAX, in a window `windowWidth` px wide: as many columns as fit in the widest box the window allows, and
 * the box's width that holds just them, so that the grid's edges line up with its header.
 * `gutter` is the room the grid keeps for its scrollbar, 0 with overlay scrollbars. A window too
 * narrow for one tile shrinks it to fit.
 */
export function boxGrid(raisedCard: number, windowWidth: number, gutter: number): BoxGrid {
  const tile = Math.min(raisedCard, BOX_TILE_MAX);
  const room = Math.min(BOX_MAX_WIDTH, windowWidth - 2 * BACKDROP_PADDING);
  // The box is border-box sized (tokens.css): its border is part of its width.
  const frame = 2 * BOX_BORDER + 2 * GRID_PADDING_X + gutter;
  const inner = room - frame;
  const columns = Math.max(1, Math.floor((inner + GRID_GAP) / (tile + GRID_GAP)));
  const fitted = Math.max(0, Math.min(tile, inner));
  const width = columns * fitted + (columns - 1) * GRID_GAP + frame;
  return { columns, tile: fitted, width };
}

/**
 * The rows of tiles a box opens with, outside dock mode, for tiles `tile` px wide in a window
 * `windowHeight` px high: three when a box with three full rows, its header and its footer fits
 * in the dialog's column, else two. `tablet` (touch mode outside dock mode, the app's `tablet`
 * class) gives the header and the footer their taller targets. Never from what the box shows, so
 * that every box of a window opens at the same size. The window's height, not the part the
 * on-screen keyboard leaves: a keyboard opened on the filter never changes the rows of an open box.
 */
export function boxRows(tile: number, windowHeight: number, tablet: boolean): number {
  const column = Math.min(COLUMN_MAX_SHARE * windowHeight, windowHeight - 2 * BACKDROP_PADDING);
  const head = HEAD_FRAME + (tablet ? TABLET_TARGET : FILTER_HEIGHT);
  const threeRows = 3 * tile * CARD_RATIO + 2 * GRID_GAP + 2 * GRID_PADDING_Y;
  const foot = FOOT_FRAME + (tablet ? TABLET_TARGET : FOOT_BUTTON_HEIGHT);
  const box = 2 * BOX_BORDER + head + threeRows + foot;
  return box <= column ? 3 : 2;
}

// ---- The zoomed tile ----

/** The depth of a scrolling list's faded edge, in px: --scroll-fade-top and --scroll-fade-bottom (tokens.css). */
const SCROLL_FADE = 32;

/** How far a zoomed tile keeps from the grid's edges and faded edges, in px: it never touches the box's border. */
const ZOOM_MARGIN = 6;

/** A rectangle by its edges, in px. */
export interface Edges {
  left: number;
  top: number;
  right: number;
  bottom: number;
}

/** A rectangle by its corner and its size, in px. */
export interface Place {
  left: number;
  top: number;
  width: number;
  height: number;
}

/**
 * The room a zoomed tile shows whole in, in the grid's content, the space of a tile's offsetLeft
 * and offsetTop (the grid is its offset parent): the part of the grid that shows, `clientWidth` by
 * `clientHeight` scrolled `scrollTop` down, less its faded edges (`fades`, as scrollFade marks
 * them) and ZOOM_MARGIN all round.
 */
export function zoomRoom(
  grid: { clientWidth: number; clientHeight: number; scrollTop: number },
  fades: { top: boolean; bottom: boolean },
): Edges {
  const fadeTop = fades.top ? SCROLL_FADE : 0;
  const fadeBottom = fades.bottom ? SCROLL_FADE : 0;
  return {
    left: ZOOM_MARGIN,
    top: grid.scrollTop + fadeTop + ZOOM_MARGIN,
    right: grid.clientWidth - ZOOM_MARGIN,
    bottom: grid.scrollTop + grid.clientHeight - fadeBottom - ZOOM_MARGIN,
  };
}

/**
 * The translation, in px, that keeps `tile`, scaled by `scale` about its own middle, whole within
 * `room`. On each axis, none when it fits where it is, else the smallest that brings it inside, as
 * the hand's end cards move in as they pop; a tile larger than the room on that axis is centred on
 * it.
 */
export function zoomShift(tile: Place, scale: number, room: Edges): { x: number; y: number } {
  return {
    x: shiftWithin(tile.left, tile.width, scale, room.left, room.right),
    y: shiftWithin(tile.top, tile.height, scale, room.top, room.bottom),
  };
}

/**
 * How far a segment `size` long from `start`, scaled by `scale` about its middle, moves to lie
 * between `low` and `high`: see zoomShift.
 */
function shiftWithin(
  start: number,
  size: number,
  scale: number,
  low: number,
  high: number,
): number {
  const middle = start + size / 2;
  const half = (scale * size) / 2;
  if (2 * half > high - low) {
    return (low + high) / 2 - middle;
  }
  if (middle - half < low) {
    return low - (middle - half);
  }
  if (middle + half > high) {
    return high - (middle + half);
  }
  return 0;
}
