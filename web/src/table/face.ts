import { byId } from '../lib/byId';
import type { Back, CardView, PileView } from '../lib/types';
import { sideLabel } from './actions';

/** The types of the schemes, as pack.IsSchemeFace (internal/pack/types.go) lists them. */
export const SCHEME_TYPES: readonly string[] = ['main_scheme', 'side_scheme', 'player_side_scheme'];

/** A face-down card, or one the viewer may not see (no code), shows only its back. */
export function isHidden(card: CardView): boolean {
  return !!card.faceDown || !card.code;
}

const ENCOUNTER_BACKS: readonly PileView['kind'][] = [
  'encounter',
  'encounterDiscard',
  'scenarioDeck',
  'scenarioDiscard',
];

/** The decks whose view carries the back of their top card (topBack): every deck but a side deck. */
const TOP_BACK_KINDS: readonly PileView['kind'][] = ['deck', 'encounter', 'scenarioDeck'];

/**
 * The back a pile shows when its top card is not known: a side deck may have its own. The deck, the
 * ghost of its dragged top card and the other players' stand-in for it all draw this back.
 */
export function pileBack(pile: PileView): Back {
  // A deck other than a side deck shows the back of its top card: an encounter card's put on a
  // player's deck (Mysterio), a player's card's put on the encounter deck (Double-Cross), a
  // villain's in the Sinister Six's set-aside villains deck.
  if (TOP_BACK_KINDS.includes(pile.kind) && pile.topBack) {
    return pile.topBack;
  }
  if (pile.kind === 'sideDeck' && pile.back) {
    return pile.back;
  }
  return ENCOUNTER_BACKS.includes(pile.kind) ? 'encounter' : 'player';
}

/** The caption of a side deck's own back: its label ("Labor"); none for any other pile. */
export function pileCaption(pile: PileView): string | undefined {
  return pile.kind === 'sideDeck' && pile.back ? sideLabel(pile) : undefined;
}

/**
 * The caption a card's back shows: the label of its side deck (`home`) when
 * that deck has its own back, else none.
 */
export function backCaption(card: CardView, piles: readonly PileView[]): string | undefined {
  const home = card.home === undefined ? undefined : byId(piles).get(card.home);
  return home ? pileCaption(home) : undefined;
}
