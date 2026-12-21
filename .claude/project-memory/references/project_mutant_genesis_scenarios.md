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
  shuffled "Villain deck" (`discard: "none"`, villain backs), whose top
  card starts in play; its four 2A rooms form the shuffled "Main scheme
  deck" laid out with the 1A/1B stage. In Expert every villain enters
  the table on side B, through `start.expert.decks` (see
  [[project_scenario_decks]]). Players play the next villain and the
  next room, flip a room to 2B, and move defeated villains and
  completed rooms to the victory display by hand; 1B stays on the table
  as the stage card.
- Manual: the 1B and villain When Revealed effects (Abduction
  Protocols, Sentinel minions), magnet counters, Operation Zero
  Tolerance's facedown cards, the flip sides (Protect the Senator,
  Jubilee, Sabotage Master Mold, Physical Strain), Save the School's
  win count. Campaign mode is out of scope; the campaign sets are
  unlisted (see [[project_set_setup]]).

**Why:** user decisions: Mansion Attack's villains leave play for the
victory display, so they come from a deck, as the Sinister Six's do
([[project_sinister_motives_scenarios]]); setup reveals the first one
and the deck deals the Expert side, so no villain needs a manual flip;
the rooms deck keeps their order hidden and lets completed rooms reach
the victory display. The rest follows
[[project_mad_titans_shadow_scenarios]]: printed setup cards placed,
attachments and control changes by hand.

**How to apply:** curate later boxes the same way; a deck whose cards
enter play on another side per difficulty, or whose top card starts in
play, uses `start.<difficulty>.decks`. See [[project_setup_scope]] and
[[project_scenario_required_sets]].
