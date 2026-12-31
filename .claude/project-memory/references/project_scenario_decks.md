---
name: "Scenario decks and several villains"
description: "Curated scenario decks apart from the classic encounter deck, several villain stages, a manual active counter; Wrecking Crew, Crossbones, Red Skull"
type: project
---

# Scenario decks and several villains

- A curated scenario describes its own decks (`decks` in the scenario
  file): built from sets or card lists, shuffled or in order, with a
  `discard` rule (see [[project_discard_destinations]]), and either an
  encounter deck (dealt from, boosts dealt from, revealed) or not. They
  belong to the scenario, not a seat: pile ids `enc:<key>` / `encd:<key>`
  for encounter decks, `sdeck:<key>` / `sdisc:<key>` for the others. An
  encounter scenario deck replaces the classic encounter deck.
- A scenario deck lies at the standard pile size; `compact` on a deck
  draws it and its discard smaller (see [[project_table_layout]]).
- A non-encounter scenario deck belongs to nobody: any player drags it. The drag
  plays its top card face up where it lands, tucked under the card it is dropped
  on (one action, as a side deck's top): a play naming the `sdeck:` pile.
  Dropped on the pile its cards are discarded to, it discards the top card;
  dropped right over the deck, it does nothing (beside it, it is played
  where it lands); no hand takes it. The dragging
  player sees the card's back until it lands and turns over; the others see the
  back travel with the drag, then the card enter from the deck and turn over.
- A card revealed on a scenario deck lies over it: a press there drags
  that card, which moves or attaches as any table card does.
- A scenario has any number of villain and main scheme stages. A stage can
  be laid out with a scenario deck (`deck`), and an in-play card with a
  stage (`with`), so each villain sits with its deck and side scheme.
- The active counter is a movable marker, like the first player token:
  dragged by hand, animated for everyone, no history line and no Undo.
  `active` names the stage it starts under. Nothing moves it
  automatically: the rotation stays manual.
- A scenario's `start.<difficulty>.decks` gives, per deck key, the face
  its cards enter the table on through a play, a reveal or a deal
  (`face`): Mansion Attack's villains enter on side B in Expert (see
  [[project_mutant_genesis_scenarios]]). The deck pile records the face
  (`Pile.Face`). Packgen checks it against the cards the deck really
  holds and refuses a face on an encounter deck, whose face-down deals
  would show it.
- A stage's `shuffle` has setup shuffle its cards after the first
  listed one (Mansion Attack's 2A rooms after 1A; packgen wants 3 cards
  or more). The stage is marked `Stage.Shuffled`, and its "Change
  card…" box lists its cards in that order instead of by card number.
- The cards a scenario deck takes (its sets' cards and its listed cards)
  stay out of the classic encounter deck, so a villain-set card a deck
  lists exists once, in that deck.
- A scenario's `shuffleStages` lists stages whose places in the villain's
  row setup shuffles among themselves (the Four Horsemen); each stage's
  deck and side cards follow it. `active` naming one of them means its
  place: the counter starts under the stage that took it.
- A deck's `label` goes without the word "deck", which the history adds:
  "Show", "Prelate".
- A deck's `modularCards` lists cards it takes from the modular sets the
  host picks: the Show environments of Spiral's Show deck (see
  [[project_mojo_mania_scenarios]]). They stay out of the encounter deck
  and of their set's set-aside pile; a listed card whose set is not
  picked is not in the game. Packgen wants each one in a modular set.
- A deck's `drawn` (`from`, `oneOf`) has setup move one random card of
  each group from another deck of the scenario to this one, in secret:
  Baron Zemo's hidden evidence (see
  [[project_agents_of_shield_scenarios]]).
- A self-contained scenario uses only its own cards: the lobby offers no
  modular, Standard or Expert set, and setup adds no obligation and no
  nemesis set.
- The Wrecking Crew (`wrecking_crew.json`) has four villains, each with
  its own encounter deck, discard pile and side scheme, Breakout last, the
  active counter under Wrecker, self-contained.
  Crossbones and Red Skull use non-encounter decks next to the classic
  encounter deck (see [[project_red_skull_scenarios]]).

**Why:** user decision: generic building blocks rather than a one-off
case, so that Sinister Six, Four Horsemen, Tower Defense and the
scenarios with extra decks (Crossbones, Red Skull, Thanos, M.O.D.O.K.,
Spiral, Mansion Attack, Morlock Siege, Future Past) need curated data
only, or data plus small additions. The app is a sandbox with no rules
automation; the Wrecking Crew rules insert states the setup.

**How to apply:** add a scenario with extra decks or several villains as
curated data, never as per-scenario code, checked against its rules
insert. See [[project_setup_scope]] and
[[project_table_layout]]; stage changes follow
[[project_stage_carry_over]].
