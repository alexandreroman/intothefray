// What changed on the table between two views, as the animations to play:
// cards that moved, changed, turned in, flew to a pile or entered the table
// from one, cards drawn into a hand or taken into one the viewer does not
// see, cards nobody sees passed from one pile to another, piles that were
// shuffled, and the markers (the first player token, the active counter)
// moved. Pure: the table plays the list (motion.svelte.ts).

import {
  MARKERS,
  markerPoint,
  type Area,
  type CardView,
  type LogView,
  type MarkerName,
  type PileView,
  type PlayerView,
  type Point,
  type TableView,
  type View,
  type Zone,
} from '../lib/types';
import { decksOf, discardPileOf, homeDeckOf, isEncounterCard, sideLabel } from './actions';
import { markerItemId } from './dockItems';
import { stackOf } from './drag';
import { isHidden } from './face';
import type { Landing } from './interaction.svelte';
import {
  heroNoun,
  isScenarioDeckId,
  isSideDeckId,
  ownSeats,
  PILE_ENCOUNTER,
  PILE_ENCOUNTER_DISCARD,
  PILE_SCENARIO_ASIDE,
  PILE_VICTORY,
  seatOf,
  seatPlayer,
} from './seats';

/** Where a card lies in a view: its zone, and its spot when it is on the table. */
interface Spot {
  zone: Zone;
  x: number;
  y: number;
}

export type Anim =
  /**
   * Moved on the table or between it and a hand; was is the id it had before, when it got a new one
   * (freshIdOf). The viewer's own drop tucked into a stack (dropped) slides from where it was let go.
   * A card tucked into a stack (tuck) slides in under it. The viewer's own drop in dock mode
   * (settles), which the flow draws in its slot rather than under its ghost, slides there from its
   * ghost and settles, as one motion.
   */
  | {
      kind: 'move';
      id: string;
      from: Spot;
      to: Spot;
      was?: string;
      dropped?: true;
      tuck?: Tuck;
      settles?: true;
    }
  | { kind: 'glow'; id: string; color: number }
  /** Exhausted or readied on the table: it tilts to its new angle. */
  | { kind: 'tilt'; id: string; exhausted: boolean }
  /**
   * The viewer's own drop that this view lays on the table, where it already lies: it settles there
   * from its ghost, held up where it landed. Out of a pile (fromPile), its ghost may be the pile's
   * unknown top card (unknownTopId). Not one tucked into a stack, which slides in under it.
   */
  | { kind: 'settle'; id: string; fromPile?: string }
  | { kind: 'turnIn'; id: string }
  /**
   * Turned over on the table: flipped, another face shown, or a hidden card come face up; or
   * taken face down off the table into the viewer's hand, where it turns face up.
   */
  | { kind: 'flip'; id: string }
  | { kind: 'shuffle'; pile: string }
  /** A side deck showing its top card turns a new one face up on it (revealedTops). */
  | { kind: 'reveal'; pile: string }
  /**
   * Gone to a pile: out of the table or the hand, or out of another pile
   * (fromPile). It turns over on the way when it lands on another side than
   * it left on (turnOf). The viewer's own drop (dropped) flies from where it
   * was let go.
   */
  | {
      kind: 'fly';
      id: string;
      toPile: string;
      fromPile?: string;
      turns?: Turn;
      dropped?: true;
    }
  /**
   * Come onto the table out of a pile. The viewer's own drop tucked into a stack (dropped) slides
   * from where it was let go. A card tucked into a stack (tuck) slides in under it. The viewer's own
   * drop in dock mode (settles), which the flow draws in its slot rather than under its ghost,
   * slides there from its ghost and settles, as one motion.
   */
  | { kind: 'enter'; id: string; fromPile: string; dropped?: true; tuck?: Tuck; settles?: true }
  /** Taken from the table into a hand the viewer does not see. */
  | { kind: 'away'; id: string }
  /** Put on a pile out of a hand the viewer does not see: the card when the pile shows it. */
  | { kind: 'arrive'; pile: string; card?: string }
  /**
   * Passed from a pile that does not show its cards to another (passes): nobody sees it, and it
   * flies there on its back. The viewer's own drop of a deck's top card (dropped) flies from where
   * it was let go.
   */
  | { kind: 'pass'; fromPile: string; toPile: string; dropped?: true }
  /**
   * Put at the bottom of a deck that does not show it: it flies there and slips under (slidUnder),
   * from the top of that deck when it was the card the deck showed (fromPile).
   */
  | { kind: 'under'; id: string; toPile: string; fromPile?: string }
  /**
   * Drawn into one of the viewer's hands out of a pile: face up all along when
   * the pile showed it, else coming out of the pile on its back.
   */
  | { kind: 'draw'; id: string; fromPile: string; faceUp: boolean }
  /**
   * Drawn by another seat, into a hand the viewer does not see: the card when
   * the pile showed it, none for a pile that does not.
   */
  | { kind: 'drawAway'; pile: string; card?: string }
  /** A marker (the first player token, the active counter) moved to another spot of the table. */
  | { kind: 'marker'; name: MarkerName; from: Point; to: Point };

/**
 * How a card flying to a pile turns over on its way: face up ('up'), leaving
 * on its back, or face down ('down'), leaving on its face.
 */
export type Turn = 'up' | 'down';

/**
 * A card tucked into a stack (tucksOf), which lies beneath the whole stack: it shifts out past its
 * spot drawn at z, above every card of the stack, then slides in under the stack.
 */
export interface Tuck {
  z: number;
}

type Fly = Extract<Anim, { kind: 'fly' }>;
type Pass = Extract<Anim, { kind: 'pass' }>;

/**
 * The viewer's own drop waiting for the view that shows it (interaction.landing):
 * the card it moved, every table or hand card that moved with it (a group's),
 * and whether it tucked them into a stack. Its ghosts lie where the drag layer
 * landed them (landingCorner): a card placed on the table outside dock mode on
 * its grid spot, any other drop where it was let go.
 */
export type OwnDrop = Pick<Landing, 'element' | 'card' | 'lifted' | 'tucks'>;

/**
 * Views further apart than this are not animated: after a reconnection, the
 * table jumps to its new state instead of replaying everything at once.
 */
export const MAX_APART_MS = 2000;

/** At most this many cards fly from one pile to another in one view (a shuffle back): the top ones. */
const MAX_PILE_FLIGHTS = 5;

const SHUFFLED = 'shuffled ';
// "put Web-Shooter at the bottom of their deck", "put 2 cards at the bottom of the encounter deck (Rhino, a card)".
const PUT = 'put ';
const AT_THE_BOTTOM = ' at the bottom of ';
// The card list a group's line ends with, after the pile it names: " (Rhino, a card)". A card name
// may hold brackets of its own: "(A.I.M. Interference ([energy]), Kang (Immortus))".
const GROUP_CARD_LIST = / \((?:[^()]|\([^()]*\))*\)$/;
// The line of an undo: 'undid “shuffled their deck”'.
const UNDID = 'undid ';

/**
 * The animations that take the table from prev to next. ownDrop is what the
 * viewer has just dropped, a card with its stack, and the other cards of a
 * group with it: on the table or in the hand, it already lies where it went,
 * and settles there (in dock mode, the flow draws it in a slot away from its
 * ghost, where dockMotions slides it); onto a pile, each of its cards flies
 * there from where it was let go. Tucked into a stack, it was let go anywhere
 * over it: each of its cards slides from there to its spot in the chain,
 * which the server lays out.
 */
export function diffViews(prev: View, next: View, ownDrop?: OwnDrop): Anim[] {
  const after = next.table;
  if (!prev.table || !after) {
    return [];
  }
  // The card that got a new id is followed under that id from the start.
  const fresh = freshIdOf(prev.table, after);
  const before = fresh ? withFreshId(prev.table, fresh) : prev.table;

  const droppedCard = ownDrop?.card;
  const dropped = new Set(ownDrop?.lifted);
  if (droppedCard) {
    // Not always lifted: a card played from a pile, or a hand reordered, lifts nothing.
    for (const id of stackOf(droppedCard, after.cards)) {
      dropped.add(id);
    }
  }
  if (fresh && dropped.has(fresh.was)) {
    dropped.add(fresh.id);
  }
  const tucked = ownDrop?.tucks === true;
  const previous = new Map(before.cards.map((card) => [card.id, card]));
  const lines = changedLines(prev.log, next.log);
  // The glow takes the colour of whoever wrote the latest line; without a new line, nothing glows.
  const actor = lines.at(-1)?.color ?? -1;
  const turned = turnedIn(before, after);
  const shrunk = shrunkHiddenPiles(before, after);
  // The viewer's own draw or deal, a deck dragged onto the hand or the table, already lies there.
  const draggedPile = ownDrop?.element.kind === 'pile' ? ownDrop.element.id : null;
  const tally = tallyOf(prev, next, before, after);
  const unders = slidUnder(lines, next, before, after);
  for (const under of unders) {
    takeOne(tally.growth, under.toPile);
  }

  const anims: Anim[] = [];
  for (const card of after.cards) {
    const was = previous.get(card.id);
    // A card never listed before is new in the view (arrivals).
    if (!was) {
      continue;
    }
    const travel = travelOf(was, card, before, after);
    // An exhausted or readied card tilts, moved or not; the viewer's own drop too, as the drop did not exhaust it.
    if (isTilted(was, card)) {
      anims.push({ kind: 'tilt', id: card.id, exhausted: !!card.exhausted });
    }
    // The viewer's own drop already lies where it went on the table or in the hand, unless it went
    // into a stack: it slides to its spot in the chain from where it was let go, moved or not. Out
    // of a pile, it enters from there (departures). Moved on the table by this view, it settles
    // where it lies: a view that did not move it, another player's before the drop's answer, finds
    // it where it was, out of sight under its ghost.
    if (dropped.has(card.id)) {
      if (travel?.kind === 'fly') {
        anims.push({ ...travel, dropped: true });
      } else if (tucked && isPlaced(was) && card.zone === 'table') {
        anims.push({
          kind: 'move',
          id: card.id,
          from: spotOf(was),
          to: spotOf(card),
          dropped: true,
        });
      } else if (!tucked && travel?.kind === 'move' && card.zone === 'table') {
        anims.push({ kind: 'settle', id: card.id });
      }
      continue;
    }
    if (travel?.kind === 'move' && card.id === fresh?.id) {
      // The screen still shows it under its old id.
      travel.was = fresh.was;
    }
    if (travel) {
      anims.push(travel);
    }
    const turns = turned.has(card.id);
    if (turns) {
      anims.push({ kind: 'turnIn', id: card.id });
    } else if (isTurnedOver(was, card, before)) {
      anims.push({ kind: 'flip', id: card.id });
    }
    const changed = was.zone === 'table' && card.zone === 'table' && hasChanged(was, card);
    if (actor >= 0 && (turns || changed)) {
      anims.push({ kind: 'glow', id: card.id, color: actor });
    }
  }
  const unslid = new Set(unders.map((under) => under.id));
  const own: OwnCards = { dropped, draggedPile, tucked };
  anims.push(...departures(before, after, own, unslid, tally));
  anims.push(...arrivals(before, after, own, shrunk, tally));
  anims.push(...unseenArrivals(after, tally));
  for (const draw of drawsOf(before, after, shrunk, ownSeats(next))) {
    // The card a hidden pile lost went into the hand: it passed to no other pile (passes).
    takeOne(tally.losses, draw.fromPile);
    if (!dropped.has(draw.id) && draw.fromPile !== draggedPile) {
      anims.push(draw);
    }
  }
  for (const away of drawnAway(tally.rises, before, after)) {
    if (away.kind === 'drawAway') {
      takeOne(tally.losses, away.pile);
    }
    anims.push(away);
  }
  anims.push(...passes(after, tally, draggedPile));
  for (const pile of shuffledPiles(lines, next, after.piles)) {
    anims.push({ kind: 'shuffle', pile });
  }
  anims.push(...unders);
  // A card that flies onto a pile turns over on its way there, if it does.
  const landing = new Set(dropped);
  for (const anim of anims) {
    if (anim.kind === 'fly') {
      landing.add(anim.id);
    }
  }
  for (const pile of revealedTops(before, after, landing)) {
    anims.push({ kind: 'reveal', pile });
  }
  for (const name of MARKERS) {
    const was = markerPoint(before, name);
    const now = markerPoint(after, name);
    const moved = was && now && (was.x !== now.x || was.y !== now.y);
    const own = ownDrop?.element.kind === 'marker' && ownDrop.element.name === name;
    if (moved && !own) {
      anims.push({ kind: 'marker', name, from: was, to: now });
    }
  }
  const tucks = tucksOf(before, after, lines, tucked ? (droppedCard ?? null) : null);
  for (const anim of anims) {
    if (anim.kind !== 'move' && anim.kind !== 'enter') {
      continue;
    }
    const tuck = tucks.get(anim.id);
    if (tuck) {
      anim.tuck = tuck;
    }
  }
  return inPileOrder(anims, after);
}

/**
 * Where the dock layout draws an item of the table (dockLayout.ts itemBox): a card by its id, a
 * marker by markerItemId.
 */
type DrawnAt = (id: string) => Point | null;

// What a card may also play while the flow slides it: neither moves it.
const BESIDE_A_SLIDE: ReadonlySet<Anim['kind']> = new Set(['tilt', 'glow']);

/**
 * Dock mode's changes to a view's animations. Its rows flow: a
 * card or a marker the view leaves where it lay on the table may be drawn
 * elsewhere, as cards come into its row or leave it, before it or beside it.
 * It slides there, as a moved card does, unless it already travels or turns
 * over; the motion measures where it shows (motion.svelte.ts). The viewer's
 * own drop on the table lies where the flow puts it, not under its ghost,
 * which stays where it was let go: it slides there from its ghost and
 * settles, as one motion (settles).
 */
export function dockMotions(
  anims: readonly Anim[],
  before: TableView,
  after: TableView,
  drawn: { before: DrawnAt; after: DrawnAt },
): Anim[] {
  const previous = new Map(before.cards.map((card) => [card.id, card]));
  const result = anims.map((anim): Anim => {
    if (anim.kind !== 'settle') {
      return anim;
    }
    if (anim.fromPile !== undefined) {
      return { kind: 'enter', id: anim.id, fromPile: anim.fromPile, dropped: true, settles: true };
    }
    const now = after.cards.find((card) => card.id === anim.id);
    const was = previous.get(anim.id) ?? now;
    if (now === undefined || was === undefined) {
      return anim;
    }
    return {
      kind: 'move',
      id: anim.id,
      from: spotOf(was),
      to: spotOf(now),
      dropped: true,
      settles: true,
    };
  });

  const busy = new Set<string>();
  for (const anim of result) {
    if ('id' in anim && !BESIDE_A_SLIDE.has(anim.kind)) {
      busy.add(anim.id);
    }
  }
  const drawnElsewhere = (id: string) => {
    const from = drawn.before(id);
    const to = drawn.after(id);
    return from !== null && to !== null && (from.x !== to.x || from.y !== to.y);
  };
  for (const card of after.cards) {
    const was = previous.get(card.id);
    const stays = was?.zone === 'table' && card.zone === 'table';
    if (stays && !busy.has(card.id) && drawnElsewhere(card.id)) {
      result.push({ kind: 'move', id: card.id, from: spotOf(was), to: spotOf(card) });
    }
  }
  for (const name of MARKERS) {
    const was = markerPoint(before, name);
    const now = markerPoint(after, name);
    const moves = result.some((anim) => anim.kind === 'marker' && anim.name === name);
    if (was && now && !moves && drawnElsewhere(markerItemId(name))) {
      result.push({ kind: 'marker', name, from: was, to: now });
    }
  }
  return result;
}

/**
 * The cards tucked into a stack from before to after, each with how it slides in under the stack
 * (Tuck): a card come onto the table into a stack, or attached to a card it did not lie under
 * before (one of another stack, or one after it in its own chain), and the cards it carries along,
 * still under the same card. A card attached higher up its own chain only closes the gap a card
 * leaving it left: it slides as any move does, and so does every card an undo puts back. ownTuck
 * is the card the viewer has just tucked into a stack: tucked, even when it keeps its spot (already
 * the end of its own chain).
 */
function tucksOf(
  before: TableView,
  after: TableView,
  lines: LogView[],
  ownTuck: string | null,
): Map<string, Tuck> {
  const tucks = new Map<string, Tuck>();
  if (onlyUndoes(lines)) {
    return tucks;
  }
  const previous = new Map(
    before.cards.filter((card) => card.zone === 'table').map((card) => [card.id, card]),
  );
  const current = new Map(after.cards.map((card) => [card.id, card]));
  for (const main of after.cards) {
    if (main.zone !== 'table' || main.parent !== undefined) {
      continue;
    }
    const chain = stackOf(main.id, after.cards);
    chain.forEach((id, i) => {
      const host = current.get(id)?.parent;
      if (host === undefined) {
        return;
      }
      const was = previous.get(id);
      const tucked =
        id === ownTuck ||
        (was?.parent === host ? tucks.has(host) : !liesBelow(was, host, previous));
      if (tucked) {
        // Above the main card, on top of the stack, a block of cards in the order of their chain.
        tucks.set(id, { z: main.z + chain.length - i });
      }
    });
  }
  return tucks;
}

/** Whether the card lay below host in its chain, as the table was: false when it was not on it. */
function liesBelow(
  card: CardView | undefined,
  host: string,
  table: ReadonlyMap<string, CardView>,
): boolean {
  const seen = new Set<string>();
  let above = card?.parent;
  // The seen set guards against a parent loop in a broken view.
  while (above !== undefined && !seen.has(above)) {
    if (above === host) {
      return true;
    }
    seen.add(above);
    above = table.get(above)?.parent;
  }
  return false;
}

/** Whether the new lines only undo earlier ones: the cards go back where they were. */
function onlyUndoes(lines: LogView[]): boolean {
  const done = lines.filter((line) => !line.undone);
  return done.length > 0 && done.every((line) => line.text.startsWith(UNDID));
}

/**
 * The animations with the cards flying onto each pile that lists its cards
 * put in the order they lie there, bottom first, every other animation left
 * where it is. The pile is drawn with the cards that have landed on it, its
 * top being the last of them: they land one after another in the order they
 * fly, so they must fly in pile order for the last one to land to be the top
 * it keeps. A card the pile does not list (under the top of a side deck)
 * lands first. A pile that does not list its cards (a deck) keeps its order.
 */
function inPileOrder(anims: Anim[], after: TableView): Anim[] {
  const ordered = new Map<string, Fly[]>();
  for (const pile of after.piles) {
    const cards = pile.cards;
    if (cards === undefined) {
      continue;
    }
    const flights = anims.filter(
      (anim): anim is Fly => anim.kind === 'fly' && anim.toPile === pile.id,
    );
    // A stable sort: the cards the pile does not list keep their order.
    flights.sort((a, b) => cards.indexOf(a.id) - cards.indexOf(b.id));
    ordered.set(pile.id, flights);
  }
  // Each flight to a pile takes the place of one of them, in turn.
  return anims.map((anim) => {
    const flights = anim.kind === 'fly' ? ordered.get(anim.toPile) : undefined;
    return flights?.shift() ?? anim;
  });
}

/** The lines already shown in prev whose text or time changed in next: a later change merged into them. */
export function mergedLines(prev: readonly LogView[], next: readonly LogView[]): number[] {
  const merged: number[] = [];
  const shared = Math.min(prev.length, next.length);
  for (let i = 0; i < shared; i++) {
    const before = prev[i];
    const after = next[i];
    if (before && after && (before.text !== after.text || before.at !== after.at)) {
      merged.push(i);
    }
  }
  return merged;
}

/** The lines of next that prev did not show: added, or merged into. */
function changedLines(prev: readonly LogView[], next: readonly LogView[]): LogView[] {
  const merged = new Set(mergedLines(prev, next));
  return next.filter((_, i) => i >= prev.length || merged.has(i));
}

/** A card the server gave a new id: the id it had, and the one it has. */
interface FreshId {
  was: string;
  id: string;
}

/**
 * The card the server just gave a new id, so that the other players cannot
 * follow it (renamedOnTheWay in internal/game/ids.go), when the viewer can: a
 * face-down table card taken into the viewer's hand, or that move undone.
 * Exactly one card left the view and one card came into it, the one from the
 * table face down and the other in the hand, or the other way round, with no
 * hidden pile losing a card: they are the same card. Null for any other
 * change.
 */
function freshIdOf(before: TableView, after: TableView): FreshId | null {
  const previous = new Set(before.cards.map((card) => card.id));
  const current = new Set(after.cards.map((card) => card.id));
  const gone = before.cards.filter((card) => !current.has(card.id));
  const come = after.cards.filter((card) => !previous.has(card.id));
  const was = gone[0];
  const card = come[0];
  if (gone.length !== 1 || come.length !== 1 || !was || !card || was.owner !== card.owner) {
    return null;
  }
  if (shrunkHiddenPiles(before, after).length > 0) {
    return null;
  }
  const faceDownOnTable = (c: CardView) => c.zone === 'table' && !!c.faceDown;
  const takenIntoHand = faceDownOnTable(was) && card.zone === 'hand';
  const putBackOnTable = was.zone === 'hand' && faceDownOnTable(card);
  return takenIntoHand || putBackOnTable ? { was: was.id, id: card.id } : null;
}

/** A table with the card that got a new id listed under that id. */
function withFreshId(table: TableView, fresh: FreshId): TableView {
  const cards = table.cards.map((card) =>
    card.id === fresh.was ? { ...card, id: fresh.id } : card,
  );
  return { ...table, cards };
}

/** Drawn where its place can be measured: on the table, or in the viewer's hand. */
function isPlaced(card: CardView): boolean {
  return card.zone === 'table' || card.zone === 'hand';
}

function spotOf(card: CardView): Spot {
  return { zone: card.zone, x: card.x, y: card.y };
}

/** A card that went somewhere else on the table or the hand, or onto a pile that shows its cards. */
function travelOf(was: CardView, card: CardView, before: TableView, after: TableView): Anim | null {
  if (!isPlaced(was)) {
    return null;
  }
  if (isPlaced(card)) {
    const moved = was.zone !== card.zone || was.x !== card.x || was.y !== card.y;
    return moved ? { kind: 'move', id: card.id, from: spotOf(was), to: spotOf(card) } : null;
  }
  const pile = after.piles.find((p) => p.cards?.includes(card.id));
  return pile ? flyOf(card.id, pile.id, undefined, before, after) : null;
}

/**
 * A card's flight to a pile, from another pile when fromPile is given,
 * turning over on the way when it lands on another side (turnOf).
 */
function flyOf(
  id: string,
  toPile: string,
  fromPile: string | undefined,
  before: TableView,
  after: TableView,
): Fly {
  const fly: Fly = { kind: 'fly', id, toPile };
  if (fromPile !== undefined) {
    fly.fromPile = fromPile;
  }
  const turns = turnOf(id, before, after);
  if (turns) {
    fly.turns = turns;
  }
  return fly;
}

/**
 * How a card flying to a pile turns over: it leaves on its face when the
 * viewer saw it where it left, and lands on its face when its new pile shows
 * it (showsFace); else on its back. None when both sides are the same.
 */
function turnOf(id: string, before: TableView, after: TableView): Turn | undefined {
  const leavesFaceUp = showsFace(id, before);
  const landsFaceUp = showsFace(id, after);
  if (leavesFaceUp === landsFaceUp) {
    return undefined;
  }
  return landsFaceUp ? 'up' : 'down';
}

/**
 * A table card that shows another side: flipped face down or face up, turned
 * to another face, or come face up out of a pile that does not show its
 * cards (a deck the viewer was looking through). A card that lay face down on
 * the table shows its face once in the viewer's hand: it turns over there too,
 * as a card of the hand played face down turns on the table.
 */
function isTurnedOver(was: CardView, card: CardView, before: TableView): boolean {
  if (card.zone === 'hand') {
    return was.zone === 'table' && !!was.faceDown && !isHidden(card);
  }
  if (card.zone !== 'table') {
    return false;
  }
  if (was.zone === 'table') {
    return was.face !== card.face || !!was.faceDown !== !!card.faceDown;
  }
  // An encounter card played out of the viewer's hand lands face down (Mysterio). A player card put
  // back face down by an undo just moves there.
  if (was.zone === 'hand') {
    return isEncounterCard(was) && !isHidden(was) && isHidden(card);
  }
  const wasPublic = before.piles.some((pile) => pile.cards?.includes(was.id));
  return was.zone === 'pile' && !wasPublic && !isHidden(card);
}

/** The piles that do not show their cards (a deck, the encounter deck) and lost some, as they are now. */
function shrunkHiddenPiles(before: TableView, after: TableView): PileView[] {
  return shrunkPiles(before, after)
    .map(({ pile }) => pile)
    .filter((pile) => pile.cards === undefined);
}

/** A pile that lost cards: as it was, and as it is now. */
interface Shrunk {
  was: PileView;
  pile: PileView;
}

function shrunkPiles(before: TableView, after: TableView): Shrunk[] {
  return after.piles.flatMap((pile) => {
    const was = before.piles.find((p) => p.id === pile.id);
    return was && pile.count < was.count ? [{ was, pile }] : [];
  });
}

type Draw = Extract<Anim, { kind: 'draw' }>;

/**
 * The cards come into the viewer's hands out of a pile, in hand order. A
 * card on the table before moves instead, and one passed from another hand
 * comes out of no pile. A hidden pile of another seat that shrank is that
 * seat's draw (drawnAway), never the viewer's.
 */
function drawsOf(before: TableView, after: TableView, shrunk: PileView[], own: number[]): Draw[] {
  const ours = shrunk.filter((pile) => own.includes(pile.owner) || pile.owner === -1);
  const previous = new Map(before.cards.map((card) => [card.id, card]));
  const current = new Map(after.cards.map((card) => [card.id, card]));
  const draws: Draw[] = [];
  // Object.entries widens the keys to strings: they are the hands' areas.
  const hands = Object.entries(after.hands ?? {}) as [Area, string[] | undefined][];
  for (const [area, hand] of hands) {
    for (const id of hand ?? []) {
      const card = current.get(id);
      const was = previous.get(id);
      if (!card || (was && was.zone !== 'pile')) {
        continue;
      }
      const origin = was ? listedOrigin(was, before) : hiddenOrigin(card, ours, seatOf(area));
      if (origin) {
        draws.push({ kind: 'draw', id, ...origin });
      }
    }
  }
  return draws;
}

/**
 * The pile a card listed in a pile came from: one that showed it, or the
 * deck the viewer was looking through, which showed it to the viewer only.
 */
function listedOrigin(was: CardView, before: TableView): Pick<Draw, 'fromPile' | 'faceUp'> | null {
  const shown = before.piles.find((pile) => pile.cards?.includes(was.id));
  if (shown) {
    return { fromPile: shown.id, faceUp: true };
  }
  const look = before.private;
  if (look?.cards.includes(was.id)) {
    return { fromPile: look.pile, faceUp: false };
  }
  return null;
}

/**
 * The pile a card never listed came from: a hidden pile that shrank, its
 * owner's deck first, then its owner's other piles, then a pile nobody owns
 * (the encounter deck). An encounter card (Mysterio) drawn into the hand of
 * `seat` came out of that seat's deck; one that came out of no shared pile
 * came out of a player's deck.
 */
function hiddenOrigin(
  card: CardView,
  shrunk: PileView[],
  seat?: number,
): Pick<Draw, 'fromPile' | 'faceUp'> | null {
  const owner = card.owner === -1 && seat !== undefined ? seat : card.owner;
  const pile =
    shrunk.find((p) => p.kind === 'deck' && p.owner === owner) ??
    shrunk.find((p) => p.owner === owner) ??
    shrunk.find((p) => p.owner === -1) ??
    (card.owner === -1 ? shrunk.find((p) => p.kind === 'deck') : undefined);
  return pile ? { fromPile: pile.id, faceUp: false } : null;
}

/**
 * The cards the other seats drew, which the viewer does not see: as many as
 * a seat's hand grew by, less the table cards taken into it (away), taken
 * from that seat's piles that shrank, its deck first, at most what each pile
 * lost. A card out of a pile that showed its cards is named, unless it shows
 * up somewhere else.
 */
function drawnAway(rises: Map<number, number>, before: TableView, after: TableView): Anim[] {
  const listed = new Set(after.cards.map((card) => card.id));
  const shrunk = shrunkPiles(before, after);
  const anims: Anim[] = [];
  for (const [seat, seatRise] of rises) {
    let rise = seatRise;
    if (rise <= 0) {
      continue;
    }
    const piles = shrunk.filter(({ pile }) => pile.owner === seat);
    const decksFirst = [
      ...piles.filter(({ pile }) => pile.kind === 'deck'),
      ...piles.filter(({ pile }) => pile.kind !== 'deck'),
    ];
    for (const { was, pile } of decksFirst) {
      if (rise === 0) {
        break;
      }
      // Top first: a pile lists its cards bottom to top.
      const gone = (was.cards ?? [])
        .filter((id) => !pile.cards?.includes(id) && !listed.has(id))
        .reverse();
      const taken = Math.min(rise, was.count - pile.count);
      for (let i = 0; i < taken; i++) {
        const card = gone[i];
        anims.push(
          card === undefined
            ? { kind: 'drawAway', pile: pile.id }
            : { kind: 'drawAway', pile: pile.id, card },
        );
      }
      rise -= taken;
    }
  }
  return anims;
}

/** How many cards each seat holds in its hand. */
function handCounts(view: View): Map<number, number> {
  const counts = new Map<number, number>();
  for (const player of view.players) {
    for (const deck of player.decks) {
      if (deck.area) {
        counts.set(seatOf(deck.area), deck.handCount);
      }
    }
  }
  return counts;
}

/**
 * What a change of view leaves to account for, used up as cards are matched
 * to it: no more cards go into a pile or come out of one than it gained or
 * lost.
 */
interface Tally {
  /** The cards each pile gained. */
  growth: Map<string, number>;
  /** The cards each pile that does not show its cards lost. */
  losses: Map<string, number>;
  /** The cards each hand the viewer does not see gained, by seat. */
  rises: Map<number, number>;
  /** The cards each hand the viewer does not see lost, by seat. */
  falls: Map<number, number>;
  /** The cards that flew from one pile to another (MAX_PILE_FLIGHTS). */
  flown: Map<string, number>;
}

function tallyOf(prev: View, next: View, before: TableView, after: TableView): Tally {
  const growth = new Map<string, number>();
  for (const pile of after.piles) {
    const was = before.piles.find((p) => p.id === pile.id);
    if (was && pile.count > was.count) {
      growth.set(pile.id, pile.count - was.count);
    }
  }
  const losses = new Map<string, number>();
  for (const { was, pile } of shrunkPiles(before, after)) {
    if (pile.cards === undefined) {
      losses.set(pile.id, was.count - pile.count);
    }
  }
  const own = ownSeats(next);
  const counts = handCounts(prev);
  const rises = new Map<number, number>();
  const falls = new Map<number, number>();
  for (const [seat, count] of handCounts(next)) {
    if (own.includes(seat)) {
      continue;
    }
    const change = count - (counts.get(seat) ?? count);
    if (change > 0) {
      rises.set(seat, change);
    } else if (change < 0) {
      falls.set(seat, -change);
    }
  }
  return { growth, losses, rises, falls, flown: new Map() };
}

/** Uses up one of a key's count; false when none is left. */
function takeOne<K>(counts: Map<K, number>, key: K): boolean {
  const left = counts.get(key) ?? 0;
  if (left <= 0) {
    return false;
  }
  counts.set(key, left - 1);
  return true;
}

/** Whether one more card may fly from one pile to another in this view. */
function admitFlight(tally: Tally, from: string, to: string): boolean {
  const pair = `${from} ${to}`;
  const flown = tally.flown.get(pair) ?? 0;
  if (flown >= MAX_PILE_FLIGHTS) {
    return false;
  }
  tally.flown.set(pair, flown + 1);
  return true;
}

/** A card a pile listed: a pile that shows its cards, or the viewer's look through a deck. */
interface Listed {
  id: string;
  pile: string;
}

/** The cards each pile of a table lists, top first, then those of the viewer's look. */
function listedCards(table: TableView): Listed[] {
  const listed: Listed[] = [];
  for (const pile of table.piles) {
    // A pile lists its cards bottom to top.
    for (const id of [...(pile.cards ?? [])].reverse()) {
      listed.push({ id, pile: pile.id });
    }
  }
  const look = table.private;
  if (look) {
    for (const id of look.cards) {
      listed.push({ id, pile: look.pile });
    }
  }
  return listed;
}

/** A card that left a pile or the view: it entered the table, flew to a pile, or went into a hand. */
type Departure = Extract<Anim, { kind: 'enter' | 'fly' | 'away' }>;

/** The viewer's own drop, as the cards leaving and coming into piles see it. */
interface OwnCards {
  /** The table and hand cards it moved. */
  dropped: Set<string>;
  /** The pile whose top card it dragged, null when it dragged none. */
  draggedPile: string | null;
  /** Whether it tucked them into a stack (OwnDrop). */
  tucked: boolean;
}

/**
 * The cards that left a pile, and those gone from the view: out of the table
 * or the hand, out of a pile that showed them, or out of the viewer's look
 * through a deck. A card come onto the table enters from its pile, and one
 * that another pile lists flies there from it. Placed cards first, then each
 * pile's cards top first, so that the top ones fly when a pile gives many
 * (MAX_PILE_FLIGHTS); they land in the order they lie on the pile they go to
 * (inPileOrder). The viewer's own drop out of a pile tucked into a stack
 * enters from where it was let go; otherwise on the table, it settles there.
 */
function departures(
  before: TableView,
  after: TableView,
  { dropped, draggedPile, tucked }: OwnCards,
  unslid: Set<string>,
  tally: Tally,
): Anim[] {
  const previous = new Map(before.cards.map((card) => [card.id, card]));
  const current = new Map(after.cards.map((card) => [card.id, card]));
  const anims: Anim[] = [];
  // A pile's drag carries its top card only.
  const draggedTop = listedCards(before).find((listed) => listed.pile === draggedPile)?.id;
  // The viewer's own drop, or the top of a pile they dragged, already lies where it went, unless it went
  // to a pile or into a stack: it flies or slides there from where it was let go. On the table, it
  // settles where it lies.
  const keep = (anim: Departure | null) => {
    if (!anim) {
      return;
    }
    const from = 'fromPile' in anim ? anim.fromPile : undefined;
    const own = dropped.has(anim.id) || (from === draggedPile && anim.id === draggedTop);
    if (!own) {
      anims.push(anim);
    } else if (anim.kind === 'fly' || (anim.kind === 'enter' && tucked)) {
      anims.push({ ...anim, dropped: true });
    } else if (anim.kind === 'enter') {
      anims.push({ kind: 'settle', id: anim.id, fromPile: anim.fromPile });
    }
  };
  for (const was of before.cards) {
    if (isPlaced(was) && !current.has(was.id) && !unslid.has(was.id)) {
      keep(vanished(was, undefined, before, after, tally));
    }
  }
  const seen = new Set<string>();
  for (const { id, pile } of listedCards(before)) {
    const was = previous.get(id);
    if (!was || seen.has(id)) {
      continue;
    }
    seen.add(id);
    const card = current.get(id);
    if (!card) {
      keep(vanished(was, pile, before, after, tally));
    } else if (card.zone === 'table') {
      // A card out of the viewer's look also turns over (isTurnedOver).
      keep({ kind: 'enter', id, fromPile: pile });
    } else if (card.zone === 'pile') {
      const to = after.piles.find((p) => p.cards?.includes(id));
      if (to && to.id !== pile && admitFlight(tally, pile, to.id)) {
        keep(flyOf(id, to.id, pile, before, after));
      }
    }
  }
  return anims;
}

/**
 * Where a card gone from the view went: a deck that takes it (decksOf: its
 * home deck first, else another deck of its owner) when that deck grew, a
 * card from a pile flying from it; else, from the table or the hand, the
 * hand of its owner when that hand, which the viewer does not see, grew.
 */
function vanished(
  was: CardView,
  from: string | undefined,
  before: TableView,
  after: TableView,
  tally: Tally,
): Departure | null {
  const home = homeDeckOf(was);
  // Covered on the pile it lies in (a side deck lists its top card only): the pile grew by the card on it.
  if (from === home) {
    return null;
  }
  const deck = decksOf(was, after.piles).find((pile) => (tally.growth.get(pile.id) ?? 0) > 0);
  if (deck) {
    takeOne(tally.growth, deck.id);
    if (from !== undefined && !admitFlight(tally, from, deck.id)) {
      return null;
    }
    return flyOf(was.id, deck.id, from, before, after);
  }
  if (from === undefined && takeOne(tally.rises, was.owner)) {
    return { kind: 'away', id: was.id };
  }
  return null;
}

/** Where a card new in the view came from: a pile that does not show its cards, or a hand the viewer does not see. */
type Origin = { pile: string } | { hand: number };

/**
 * A hidden pile that lost cards, as hiddenOrigin picks it, each pile giving at
 * most what it lost; else the hand of the card's owner when that hand lost
 * cards, or for an encounter card (Mysterio), a hand that lost cards.
 */
function originOf(card: CardView, shrunk: PileView[], tally: Tally): Origin | null {
  const giving = shrunk.filter((pile) => (tally.losses.get(pile.id) ?? 0) > 0);
  const pile = hiddenOrigin(card, giving)?.fromPile;
  if (pile !== undefined) {
    takeOne(tally.losses, pile);
    return { pile };
  }
  const seat = card.owner === -1 ? fallenHand(tally) : card.owner;
  return seat !== undefined && takeOne(tally.falls, seat) ? { hand: seat } : null;
}

/** A seat whose hand the viewer does not see lost cards not yet accounted for. */
function fallenHand(tally: Tally): number | undefined {
  for (const [seat, left] of tally.falls) {
    if (left > 0) {
      return seat;
    }
  }
  return undefined;
}

/**
 * The cards new in the view, out of a hidden pile or a hand the viewer does
 * not see (originOf). Onto the table, a card out of a pile enters from it,
 * and one that shows its face turns over as it lands, the viewer's own drop
 * included. Onto a pile that shows it, a card out of a pile flies there on
 * its back, the top ones when many came (MAX_PILE_FLIGHTS), landing bottom
 * first (inPileOrder), and one out of a hand rises into it. A card drawn into
 * the viewer's hand is a draw (drawsOf). The viewer's own drop of a deck's
 * hidden top card on a pile that shows it flies there from where it was let
 * go, on its back; tucked into a stack, it enters from where it was let go;
 * otherwise on the table, it settles there.
 */
function arrivals(
  before: TableView,
  after: TableView,
  { dropped, draggedPile, tucked }: OwnCards,
  shrunk: PileView[],
  tally: Tally,
): Anim[] {
  const previous = new Set(before.cards.map((card) => card.id));
  const current = new Map(after.cards.map((card) => [card.id, card]));
  const isOwnDrop = (id: string, origin: Origin) =>
    dropped.has(id) || ('pile' in origin && origin.pile === draggedPile);
  // The top card of a pile the viewer dragged lands on top of the pile it was dropped on.
  const isDroppedTop = (id: string, origin: Origin, pile: PileView) =>
    isOwnDrop(id, origin) && id === pile.cards?.at(-1);
  const anims: Anim[] = [];
  for (const card of after.cards) {
    const origin =
      previous.has(card.id) || card.zone !== 'table' ? null : originOf(card, shrunk, tally);
    if (!origin) {
      continue;
    }
    if ('pile' in origin && !isOwnDrop(card.id, origin)) {
      anims.push({ kind: 'enter', id: card.id, fromPile: origin.pile });
    } else if ('pile' in origin && tucked) {
      anims.push({ kind: 'enter', id: card.id, fromPile: origin.pile, dropped: true });
    } else if ('pile' in origin) {
      anims.push({ kind: 'settle', id: card.id, fromPile: origin.pile });
    }
    if (!isHidden(card)) {
      anims.push({ kind: 'flip', id: card.id });
    }
  }
  for (const pile of after.piles) {
    for (const id of [...(pile.cards ?? [])].reverse()) {
      const card = current.get(id);
      if (!card || previous.has(id)) {
        continue;
      }
      const origin = originOf(card, shrunk, tally);
      if (!origin) {
        continue;
      }
      if (!('pile' in origin)) {
        anims.push({ kind: 'arrive', pile: pile.id, card: id });
      } else if (admitFlight(tally, origin.pile, pile.id)) {
        const fly = flyOf(id, pile.id, origin.pile, before, after);
        anims.push(isDroppedTop(id, origin, pile) ? { ...fly, dropped: true } : fly);
      }
    }
  }
  return anims;
}

/**
 * The cards put on a hidden pile out of a hand the viewer does not see, which
 * nothing names: as many as the pile grew by and the hand lost, at most
 * MAX_PILE_FLIGHTS, out of its owner's hand first.
 */
function unseenArrivals(after: TableView, tally: Tally): Anim[] {
  const anims: Anim[] = [];
  for (const pile of after.piles) {
    if (pile.cards !== undefined) {
      continue;
    }
    let left = Math.min(tally.growth.get(pile.id) ?? 0, MAX_PILE_FLIGHTS);
    for (const seat of [pile.owner, ...tally.falls.keys()]) {
      while (left > 0 && takeOne(tally.falls, seat)) {
        takeOne(tally.growth, pile.id);
        anims.push({ kind: 'arrive', pile: pile.id });
        left--;
      }
    }
  }
  return anims;
}

/**
 * The cards passed from a pile that does not show its cards to another, which nobody sees (the top
 * card of Elektra's Ninja deck put on the encounter deck, or that drop undone): as many as such a
 * pile grew by that nothing else accounts for, out of the piles that lost cards nothing else
 * accounts for, at most MAX_PILE_FLIGHTS. The viewer's drag of a pile carries its top card only:
 * the first card out of it is their own drop.
 */
function passes(after: TableView, tally: Tally, draggedPile: string | null): Anim[] {
  const anims: Anim[] = [];
  let ownDropLeft = draggedPile !== null;
  const hidden = after.piles.filter((pile) => pile.cards === undefined);
  for (const pile of hidden) {
    for (const from of tally.losses.keys()) {
      if (from === pile.id) {
        continue;
      }
      while ((tally.growth.get(pile.id) ?? 0) > 0 && takeOne(tally.losses, from)) {
        takeOne(tally.growth, pile.id);
        if (!admitFlight(tally, from, pile.id)) {
          continue;
        }
        const pass: Pass = { kind: 'pass', fromPile: from, toPile: pile.id };
        if (ownDropLeft && from === draggedPile) {
          ownDropLeft = false;
          pass.dropped = true;
        }
        anims.push(pass);
      }
    }
  }
  return anims;
}

/**
 * The side decks showing their top card (topFaceUp) whose top is a card
 * nobody saw before: the previous top left, or the deck was shuffled. A card
 * put back on top was seen, face up, where it came from, and one that flies
 * there (landing) turns over on its way, if it does: neither turns there.
 */
function revealedTops(before: TableView, after: TableView, landing: Set<string>): string[] {
  const revealed: string[] = [];
  for (const pile of after.piles) {
    const top = pile.topFaceUp ? pile.cards?.at(-1) : undefined;
    const wasTop = before.piles.find((p) => p.id === pile.id)?.cards?.at(-1);
    if (top === undefined || top === wasTop || landing.has(top) || showsFace(top, before)) {
      continue;
    }
    revealed.push(pile.id);
  }
  return revealed;
}

/**
 * Whether a table shows a card's face: on the table, in a hand, or in a pile
 * that lists it. A card the viewer's look through a deck lists lies in that
 * deck, on its back.
 */
function showsFace(id: string, table: TableView): boolean {
  const card = table.cards.find((c) => c.id === id);
  if (!card || isHidden(card)) {
    return false;
  }
  return isPlaced(card) || table.piles.some((pile) => pile.cards?.includes(id));
}

/**
 * A card exhausted or readied where it lay on the table. One come onto the
 * table already exhausted, or exhausted in a hand or a pile, which draw it
 * upright, does not tilt.
 */
function isTilted(was: CardView, card: CardView): boolean {
  return was.zone === 'table' && card.zone === 'table' && !!was.exhausted !== !!card.exhausted;
}

/** Exhausted or readied, flipped, turned face up, or its tokens, statuses or modifiers changed. */
function hasChanged(was: CardView, card: CardView): boolean {
  return (
    !!was.exhausted !== !!card.exhausted ||
    was.face !== card.face ||
    !!was.faceDown !== !!card.faceDown ||
    !sameCounts(was.tokens, card.tokens) ||
    !sameCounts(was.status, card.status) ||
    !sameCounts(was.mods, card.mods)
  );
}

function sameCounts(a: Record<string, number> = {}, b: Record<string, number> = {}): boolean {
  const names = new Set([...Object.keys(a), ...Object.keys(b)]);
  return [...names].every((name) => (a[name] ?? 0) === (b[name] ?? 0));
}

/** The stage cards just chosen: another card of the pile, or the other face of the same card. */
function turnedIn(before: TableView, after: TableView): Set<string> {
  const turned = new Set<string>();
  for (const stage of after.stages) {
    const was = before.stages.find((s) => s.key === stage.key);
    if (!was) {
      continue;
    }
    const swapped = was.current !== stage.current;
    const oldFace = before.cards.find((card) => card.id === stage.current)?.face;
    const newFace = after.cards.find((card) => card.id === stage.current)?.face;
    if (swapped || oldFace !== newFace) {
      turned.add(stage.current);
    }
  }
  return turned;
}

/**
 * The piles that the new lines say were shuffled. A line names the pile
 * last: "shuffled their deck", "shuffled X into the encounter deck", "shuffled
 * X on top of the encounter deck". It is matched against every pile's name as the line's writer would say it,
 * the longest name winning ("Big Sam's deck" over "Sam's deck").
 */
function shuffledPiles(lines: LogView[], view: View, piles: PileView[]): string[] {
  const shuffled = new Set<string>();
  for (const line of lines) {
    if (line.undone || !line.text.startsWith(SHUFFLED)) {
      continue;
    }
    const pile = lastNamedPile(line, view, piles);
    if (pile !== null) {
      shuffled.add(pile);
    }
  }
  return [...shuffled];
}

type Under = Extract<Anim, { kind: 'under' }>;

/**
 * The cards just put at the bottom of a deck that does not list them, as
 * they left the view and their home deck grew: those a new line says were
 * "put … at the bottom of" that deck (one card, or a group; a card discarded
 * to the bottom of its deck too), and the side cards tucked under a card that
 * left the table, which go to the bottom of a side deck that never discards
 * its cards or discards them there (the line names only that card). Cards of
 * the table or the viewer's hand only, but the top card a named deck showed,
 * gone from the view: discarded to the bottom of its deck (Sense), it slips
 * under it from its top. A deck that lists the card (a side deck showing its
 * only card) shows it flying there instead (travelOf). The viewer's own drop
 * slips under too, from where it was dropped.
 */
function slidUnder(lines: LogView[], view: View, before: TableView, after: TableView): Under[] {
  const done = lines.filter((line) => !line.undone);
  const named = new Set<string>();
  for (const line of done) {
    if (line.text.startsWith(PUT) && line.text.includes(AT_THE_BOTTOM)) {
      const pile = lastNamedPile(line, view, after.piles);
      if (pile !== null) {
        named.add(pile);
      }
    }
  }
  // An undo puts cards back where they were: nothing is tucked away then.
  const acted = done.some((line) => !line.text.startsWith(UNDID));
  if (named.size === 0 && !acted) {
    return [];
  }

  const listed = new Set(after.cards.map((card) => card.id));
  const onTable = new Set(after.cards.filter((c) => c.zone === 'table').map((c) => c.id));
  const grew = (id: string) => {
    const was = before.piles.find((pile) => pile.id === id);
    const now = after.piles.find((pile) => pile.id === id);
    return was !== undefined && now !== undefined && now.count > was.count;
  };
  // A side or scenario deck's card goes under its deck when that deck discards its cards nowhere, or
  // to its own bottom (tuckedDestination).
  const goesUnderHome = (was: CardView) => {
    const discard = discardPileOf(was, after.piles);
    return discard === null || discard === homeDeckOf(was);
  };
  const tuckedAway = (was: CardView) =>
    acted &&
    was.parent !== undefined &&
    !onTable.has(was.parent) &&
    (isSideDeckId(homeDeckOf(was)) || isScenarioDeckId(homeDeckOf(was))) &&
    goesUnderHome(was);

  const anims: Under[] = [];
  for (const was of before.cards) {
    const home = homeDeckOf(was);
    const gone = isPlaced(was) && !listed.has(was.id) && grew(home);
    if (gone && (named.has(home) || tuckedAway(was))) {
      anims.push({ kind: 'under', id: was.id, toPile: home });
    }
  }
  for (const pile of before.piles) {
    if (!named.has(pile.id)) {
      continue;
    }
    for (const id of pile.cards ?? []) {
      if (!listed.has(id)) {
        anims.push({ kind: 'under', id, toPile: pile.id, fromPile: pile.id });
      }
    }
  }
  return anims;
}

/**
 * The pile a history line names last, as the line's writer says it: "shuffled
 * their deck", "put X at the bottom of the encounter deck". A group's line
 * names its pile before its card list, which is skipped: "put 2 cards at the
 * bottom of their deck (Rhino, a card)". The longest name wins ("Big Sam's
 * deck" over "Sam's deck"); null when the line names none.
 */
function lastNamedPile(line: LogView, view: View, piles: PileView[]): string | null {
  const writer = view.players.find((player) => player.color === line.color);
  const text = line.text.replace(GROUP_CARD_LIST, '');
  let best: { pile: string; name: string } | null = null;
  for (const pile of piles) {
    const name = narratedName(pile, writer, view);
    if (text.endsWith(` ${name}`) && (!best || name.length > best.name.length)) {
      best = { pile: pile.id, name };
    }
  }
  return best?.pile ?? null;
}

const SHARED_PILE_NAMES: Record<string, string> = {
  [PILE_ENCOUNTER]: 'the encounter deck',
  [PILE_ENCOUNTER_DISCARD]: 'the encounter discard pile',
  [PILE_VICTORY]: 'the victory display',
  [PILE_SCENARIO_ASIDE]: 'the set-aside cards',
};

const PILE_NOUNS: Partial<Record<PileView['kind'], string>> = {
  deck: 'deck',
  discard: 'discard pile',
  aside: 'set-aside cards',
};

/**
 * What the history calls a scenario deck, its discard pile, a scenario area or a modular set set
 * aside whole (Game.pileName): "Wrecker's encounter deck" for an encounter deck, "the Experimental
 * Weapons deck" for another, "The Collection" for an area, "the set-aside Beasty Boys cards" for a
 * set (the scenario's own set-aside pile has no label); undefined for any other pile.
 */
function scenarioName(pile: PileView): string | undefined {
  if (!pile.label || pile.owner !== -1) {
    return undefined;
  }
  switch (pile.kind) {
    case 'encounter':
      return `${pile.label}'s encounter deck`;
    case 'encounterDiscard':
      return `${pile.label}'s encounter discard pile`;
    case 'scenarioDeck':
      return `the ${pile.label} deck`;
    case 'scenarioDiscard':
      return `the ${pile.label} discard pile`;
    case 'scenarioArea':
      return pile.label;
    case 'aside':
      return `the set-aside ${pile.label} cards`;
    default:
      return undefined;
  }
}

/** What the history calls a pile of a player: "deck", "Invocation deck", "Invocation discard pile". */
function pileNoun(pile: PileView): string {
  const label = sideLabel(pile);
  switch (pile.kind) {
    case 'sideDeck':
      return `${label} deck`;
    case 'sideDiscard':
      return `${label} discard pile`;
    default:
      return PILE_NOUNS[pile.kind] ?? 'pile';
  }
}

/**
 * A pile's name in the history, written by the writer (Game.pileName in
 * narrate.go): the piles of any of the writer's seats are "their" piles, and
 * the pile of a player holding several decks adds the deck's hero ("their
 * Spider-Man deck", "Alex's Spider-Man deck").
 */
export function narratedName(pile: PileView, writer: PlayerView | undefined, view: View): string {
  const shared = SHARED_PILE_NAMES[pile.id];
  if (shared) {
    return shared;
  }
  const scenario = scenarioName(pile);
  if (scenario) {
    return scenario;
  }
  const noun = heroNoun(view, pile.owner, pileNoun(pile));
  const owner = seatPlayer(view, pile.owner);
  if (writer !== undefined && owner === writer) {
    return `their ${noun}`;
  }
  return `${owner?.name ?? 'another player'}'s ${noun}`;
}
