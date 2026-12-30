---
name: "Revealed card is its deck's top card"
description: "Reveal on the encounter and scenario decks, own decks and face-down side decks; a revealed card counts as its deck's top card"
type: project
---

# Revealed card is its deck's top card

- Reveal puts a deck's top card face up on the table, lying on that deck
  (`OnPile`), visible to all. It exists on the encounter deck (default
  action, `reveal` names no pile), on a scenario deck (default action
  too, naming its `pile`), on a player's own deck and on an own side deck
  that hides its top card (Labor, Gift, Weather): there it sends `pile`,
  comes right after Draw X, and Draw 1 stays the default.
  A side deck showing its top card (Invocation, Sense) has no Reveal.
- Only the deck's owner reveals a player deck; one revealed card per deck
  at a time.
- On every deck, the encounter deck included, a revealed card counts strictly
  as the deck's top card for every deck action: Draw 1 / X, Discard 1 / X, Set
  aside X, Deal, Top X, Search, Shuffle (and shuffles into the deck), playing
  the top, putting a card on top, every count limit and the menu header's
  count.
- Played as the deck's top (a deck-top play, or Play from a card box),
  the revealed card is taken as it lies, as a move takes it: it keeps its
  face (a flipped face stays), its tokens and the cards tucked under it,
  nothing is renamed, and its history line names it (see
  [[project_face_down_cards]] for the other cards of a hidden deck).
- Every deck action that covers a revealed card (a draw, a discard or a
  set-aside of the top, a deal, a Top X reorder, a shuffle, a shuffle in, a
  card put on top of the deck or shuffled into it) gives new ids to the cards
  that covering hides: the cards tucked under the revealed card that drop to
  the bottom of a deck, and the revealed card itself under a card put on top
  of it. A shuffle of the deck they drop into renames them anyway.
- An open Look (Top X) or Search box keeps following a revealed card
  covered by a card put on top, under its new id. Only a view that
  already holds the card gets that id; the cards tucked under it leave
  the views as they drop out of sight.
- A Top X reorder of a deck with a revealed card takes that card back
  into the deck, face down, wherever the reorder puts it. Such a reorder
  is a tracked, undoable action with a line ("put X back into their
  deck") and gives the reordered cards new ids, as a shuffle does, so
  nobody can follow the revealed card into the deck. A reorder with no
  revealed card only arranges the deck: no line, no undo, same ids.
- A revealed card carries tokens (damage, threat, counters,
  acceleration): its menu has the token submenu and the token keys work
  on it (e.g. counters on the card revealed on Hercules' Labor deck).
  It is not in play otherwise: it is never exhausted (Ready all leaves it
  out) and carries no status or modifier; the server refuses those
  actions on it (`inPlayCard`), and its menu has no Exhaust, status or
  modifier submenus, their keys doing nothing on it. Its menu also has
  Flip, Discard, Move to and the arrow.
- Its tokens stay on it when it is played or moved onto the table, and
  go when it leaves the table: back into its deck (any deck action that
  takes it, a Top X reorder, a Flip face down), into a hand or to a
  discard pile.
- On a player's own deck or side deck, the revealed card's menu starts
  with Draw (W, default): a draw of 1 from that deck (`pile` = its deck),
  which takes the revealed card. Other players, and a card revealed on
  the encounter deck, get no Draw.
- A Flip that turns a revealed card face down puts it back on top of its
  deck under a new id ("put X back on top of their deck"); a flip to
  another face keeps it revealed.
- History: "revealed Rhino" on the encounter deck; "revealed X from their
  deck" / "… from their Labor deck" on a player's deck.
- On its deck, a revealed card lies in the deck's portrait slot (a
  landscape card turned a quarter). Dragged, it lies as the table draws
  it: a landscape card (a side scheme) turns a quarter clockwise to lie
  landscape, about the point held, which stays on the same spot of its
  art (`motion.turnOffPile`, `MOVE_MS`; none under reduced motion). Other
  players see its ghost landscape at once. Dropped on the table, it lands
  where its landscape ghost lies; dropped back on its deck, it flies from
  that ghost, turning a quarter as any landscape card put on a deck.

**Why:** user decision: a revealed card stands for its deck's top card,
so every deck action treats it as such; once picked up, it is a card in
play and shows as one.

**How to apply:** one generic rule in internal/game: `coveredFor`
(apply.go) puts the revealed cards back on top of the deck an action acts
on (`actedDeck`), in a copy of the table, and names the cards covering
hides (`hiddenByCovering`). `resolveOnTable` picks their new ids and
renames them before resolving the kind, `apply` gives them before
performing it (`splitRenames`), the open views first for the revealed
cards (`revealedRenames`, `renameInViews`), and a rebuild renames them
again on the table it meets (`renamedAgain`). Views and a deck-top play use
`deckCards`; `applyPlay` (apply.go) plays a revealed card as it lies:
it moves it as `applyMove` does, or attaches it as `tuckUnder` does.
`resolveReorderTop` records the renames of a reorder that takes a
revealed card back. On the web, `deckCount` (actions.ts) counts the
revealed card in count limits and in the pile menu header. See also
[[project_face_down_cards]] and [[project_action_bars]].
