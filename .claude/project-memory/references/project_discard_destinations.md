---
name: "Discard destinations"
description: "A card goes to its home deck's discard: owner's pile, or \"own\" / \"bottom\" / \"none\"; side decks take only their own cards"
type: project
---

# Discard destinations

- A discarded card goes to its owner's discard pile: the encounter discard
  pile for a card owned by nobody, the player's discard pile for a player
  card. A side deck or a scenario deck departs from that only through its
  curated `discard` rule:
  - `"own"`: the deck has its own discard pile (Doctor Strange's
    Invocation, Red Skull's side-scheme deck, each Wrecking Crew encounter
    deck).
  - `"bottom"`: a discarded card goes to the bottom of its deck
    (Daredevil's Sense, Spiral's Show deck). Discard is offered (X,
    Backspace), and a card of it tucked under a card leaving the table goes
    to the bottom of its deck too.
  - `"none"`: its cards are never discarded; Discard is not offered, and
    a card of it tucked under a card leaving the table goes to the bottom
    of its deck (Storm's Weather, Hercules' Labor and Gift).
  - no rule: the owner's discard pile (Crossbones' Experimental Weapons:
    a weapon goes to the encounter discard pile, and Shuffle back of that
    pile takes it into the encounter deck; Elektra's Ninja deck, whose
    cards are owned by nobody: the encounter discard pile, or the deck's
    own bottom on a table without one).
- Discard 1/X from a deck follows the same rule: on a `"bottom"` deck it
  moves the top cards under the deck, one after another.
- A card keeps its home wherever it is discarded: Top of deck returns a
  weapon to the Experimental Weapons deck.
- A card's home is the deck a toDeck last put it into; a shuffle back leaves
  it as it is (a weapon shuffled into the encounter deck stays at home in
  Experimental Weapons), except for a card owned by nobody at home in a hero
  side deck: the deck a shuffle back puts it into becomes its home, so a Ninja
  card reshuffled into the encounter deck looks like any encounter card.
- A hero side deck takes only the cards of its own set (`Card.SideDeck`, set
  at setup), wherever they have been and whoever owns them: a Sense card
  shuffled into the player's deck may return to the Sense deck, a Ninja card
  owned by nobody to the Ninja deck, a player card of another set never enters
  it. Every other deck (a player's deck, the encounter deck, a scenario deck)
  takes any card of its owner: a player's cards go to that player's decks,
  cards owned by nobody to the encounter and scenario decks. A player's deck
  takes encounter cards too, which keep their encounter home there (see
  [[project_encounter_cards_in_player_cards]]), and the classic encounter deck
  takes a player's cards, which keep their player home (see
  [[project_player_cards_in_encounter_deck]]). A drag onto the deck puts the
  card on top (`toDeck` with `pile`), a Sense card included; the deck becomes
  its home, so its discard follows that deck's rule: a modular side scheme
  shuffled into Red Skull's side-scheme deck is discarded to that deck's
  discard pile. A deck other than the card's home takes a drop only right over
  it, and a card lying on it (a revealed card) takes the drop instead; the
  home deck takes a drop near it too, except a deck's own top card, which
  returns only when dropped right over the deck (see [[project_action_bars]]).
- A scenario with its own encounter decks has no classic encounter discard
  pile, so each of its decks states a rule of its own (checked by the pack
  generator). `"bottom"` is for side decks and for scenario decks that
  are not encounter decks; the generator rejects it on an encounter deck.

**Why:** user decision: one default rule with declared exceptions, each
exception backed by the official rules: The Rise of Red Skull rulebook
(weapons in play are part of the encounter deck; the side-scheme deck has
its own discard pile), the Storm insert (Weather supports are Permanent,
only swapped with a support of the player's choice from the Weather deck),
the Hercules insert (Gift and Labor cards never enter a deck, a discard
pile or a hand), Matt Murdock (a Sense upgrade leaving play goes to the
bottom of the Sense deck), Across the Mojoverse 1B (a Show environment
that would be discarded goes to the bottom of the show deck). A side deck
holds the cards of one set only, as at a real table.

**How to apply:** give a new side deck or scenario deck a `discard` rule
only when its rules name a destination other than the owner's discard
pile, as curated data. In code, each side and scenario deck pile records
its destination (`Pile.Discard`, set at setup: its own id for "bottom",
empty for "none"), read by `discardPileID`, `discardOf` and `discardTo`
(internal/game/apply.go) and mirrored by `deckDiscardOf` / `discardPileOf`
(web/src/table/actions.ts). `checkTakes` (apply.go) and `deckTakes`
(actions.ts) hold the side deck rule. See [[project_hero_side_decks]],
[[project_scenario_decks]] and [[project_red_skull_scenarios]].
