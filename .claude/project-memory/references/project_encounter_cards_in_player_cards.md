---
name: "Encounter cards in a player's cards"
description: "A player's deck, hand and discard pile hold encounter cards (Mysterio): toDeck, shuffle, toPile; played face down from a hand"
type: project
---

# Encounter cards in a player's cards

- A player's deck takes a card owned by nobody, other than a stage card:
  on top, at the bottom or shuffled in (toDeck with `pile: "deck:pN"`).
  A player's discard pile takes one by hand (toPile, target
  `disc:pN`), face up. Side decks take only their own set's cards; a
  player's card never enters another seat's deck or discard pile.
- Drawn, an encounter card joins the hand like any card; one in a
  player's deck or discard pile, or revealed on that deck, may go to that
  player's hand, as their own cards may. Played from the hand it lands
  face down, dealt, unless the play asks for face up.
- Only a discard pile's owner adds an encounter card to it.
- The card keeps its encounter owner and home: a discard sends it to the
  encounter discard pile (or its scenario deck's); cards discarded from a
  deck's top go to that deck's discard pile, encounter cards included.
- A deck's view carries the back of its top card (`topBack`), so a
  player's deck shows an encounter back when one is on top: card backs
  are not hidden information.
- The table offers these moves for the viewer's own decks and discard
  piles: drops and "Move to".

**Why:** Mysterio's rules add encounter cards to a player's deck, hand
and discard pile; the main scheme has the player deal a drawn one face
down by hand. The rule is generic so any later scenario doing the same
needs no code; no effect is automated, as the sandbox wants (see
[[project_objective]]).

**How to apply:** keep encounter cards' ownership as is; resolving
"deal it to yourself" stays a player action. See
[[project_discard_destinations]] and
[[project_sinister_motives_scenarios]].
