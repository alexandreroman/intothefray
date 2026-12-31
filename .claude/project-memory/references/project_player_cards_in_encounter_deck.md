---
name: "Player cards in the encounter deck"
description: "The classic encounter deck takes a player's card from its owner; it keeps owner and home; set-aside box shuffles it in"
type: project
---

# Player cards in the encounter deck

- The classic encounter deck (`enc`) takes a seat's card, on top, at the
  bottom or shuffled in (toDeck with `pile: "enc"`), from that card's
  owner only. Scenario decks, encounter or not, take no player card.
- The card keeps its owner and its player home: a discard sends it where
  its home deck's cards go (its owner's discard pile). Cards discarded from
  the encounter deck's top go to the encounter discard pile, player cards
  included, as for any deck's top.
- The encounter deck's view carries the back of its top card (`topBack`):
  card backs are not hidden information. A card entering the face-down deck
  takes a fresh id.
- The table offers it as a drop right over the encounter deck, and as the
  set-aside box's per-card "Shuffle into encounter deck" for the viewer's own
  cards. A player card's "Move to" lists no encounter deck entry.
- "The top 10 cards of the encounter deck" (Double-Cross) is not modelled:
  the cards are shuffled into the whole deck.

**Why:** user decision for Double-Cross (63034), whose When Defeated shuffles
its Linked player treacheries Backstab, Misdirect and Sabotage into the
encounter deck. It mirrors Mysterio's encounter cards in a player's deck (see
[[project_encounter_cards_in_player_cards]]) so later cards need no code. A
"Move to" entry on every player card would be too noisy.

**How to apply:** keep player cards' ownership and home as they are; the
rules live in `checkTakes` / `takesForeignCard` (internal/game/apply.go),
mirrored by `deckTakes` (web/src/table/actions.ts). See
[[project_discard_destinations]] and [[project_deck_set_aside]].
