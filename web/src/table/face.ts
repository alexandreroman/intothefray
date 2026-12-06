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

/**
 * The back a pile shows when its top card is not known: a side deck may have its own. The deck, the
 * ghost of its dragged top card and the other players' stand-in for it all draw this back.
 */
export function pileBack(pile: PileView): Back {
  // A player's deck or a scenario deck shows the back of its top card: an encounter card's put on a
  // player's deck (Mysterio), a villain's in the Sinister Six's set-aside villains deck.
  if ((pile.kind === 'deck' || pile.kind === 'scenarioDeck') && pile.topBack) {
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
