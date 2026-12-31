---
name: "Mutant Genesis scenarios"
description: "Five scenarios curated; Mansion Attack villain and room decks, villains on side B in Expert; captives aside; Magneto ally in play"
type: project
---

# Mutant Genesis scenarios

- The five scenarios of Mutant Genesis (`mut_gen`) are curated:
  Sabretooth, Project Wideawake, Master Mold, Mansion Attack and Magneto
  (`magneto_villain`). All but Mansion Attack start on villain stage I in
  Standard and II in Expert; main schemes start on their first card,
  face 0. None is self-contained; the modular sets come from Cerebro.
- Required sets (`sets`): Zero Tolerance for Project Wideawake,
  Sentinels for Master Mold, Brotherhood for Mansion Attack. The two
  Sentinel sets swap roles: each is the other scenario's modular set.
- In play at setup: Find the Senator with Robert Kelly beside it, for
  the players to attach (Sabretooth); Operation Zero Tolerance and
  Mutants at the Mall (Project Wideawake); the Magneto ally, side B of
  the campaign card 32172, in the villain row for the players to hand
  to the first player (Master Mold); Save the School (Mansion Attack);
  Boarding Party (Magneto).
- Set aside: the four Captive allies (Project Wideawake), Orbital Decay
  (Magneto).
- Mansion Attack has no villain stage. Its four villains form the
  shuffled scenario deck labelled "Villains" (`discard: "none"`, villain
  backs); setup puts none in play: players reveal the first one. The
  label is plural because the encounter frame is captioned "Villain",
  and carries no "deck": menus and the history add it. In Expert every
  villain enters the table on side B, through `start.expert.decks` (see
  [[project_scenario_decks]]). The "Main scheme" stage holds 1A/1B,
  then the four 2A rooms (their common 2A side is "Attack on Xavier's")
  in a random order (`shuffle` on the stage), which its "Change card…"
  box keeps. A main scheme sent to the victory display ("Move to")
  makes the stage show the next room (see [[project_stage_carry_over]]);
  players flip it to 2B and move defeated villains to the victory
  display by hand.
- Manual: the 1B and villain When Revealed effects (Abduction
  Protocols, Sentinel minions), magnet counters, Operation Zero
  Tolerance's facedown cards, the flip sides (Protect the Senator,
  Jubilee, Sabotage Master Mold, Physical Strain), Save the School's
  win count. Campaign mode is out of scope; the campaign sets are
  unlisted (see [[project_set_setup]]).

**Why:** user decisions: Mansion Attack's villains leave play for the
victory display, so they come from a deck, as the Sinister Six's do
([[project_sinister_motives_scenarios]]); the players reveal every
villain themselves, and the deck deals the Expert side, so no villain
needs a manual flip. The rooms are the scheme stage's later cards, as
in every scenario, only shuffled, as the 1A Setup asks: the simplest
model. The rest follows
[[project_mad_titans_shadow_scenarios]]: printed setup cards placed,
attachments and control changes by hand.

**How to apply:** curate later boxes the same way; a deck whose cards
enter play on another side per difficulty uses
`start.<difficulty>.decks`; a stage whose later cards come in a random
order sets `shuffle`. See [[project_setup_scope]] and
[[project_scenario_required_sets]].
