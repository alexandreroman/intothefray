---
name: "Mojo Mania scenarios"
description: "Magog, Spiral and Mojo curated; Show deck built from the picked modular sets; set-aside sets shuffled on top; fixed preselection"
type: project
---

# Mojo Mania scenarios

- The three scenarios of Mojo Mania (`mojo`) are curated: Magog, Spiral
  and Mojo. None is self-contained; main schemes start on face 0 (1A).
  Magog has one villain card, side A in Standard and side B in Expert;
  Spiral and Mojo start on stage I in Standard and II in Expert, Spiral
  on her Escaped side (face 0).
- In play at setup: The Champion and The Challengers on their Booing
  Crowd side (Magog), The Search for Spiral (Spiral), Wheel of Genres on
  its Spinning side (Mojo).
- Spiral's "Show" deck (`discard: "bottom"`) holds Cornered! and the Show
  environment of each modular set the host picks (`modularCards`, see
  [[project_scenario_decks]]). Setup puts no show in play: the players
  reveal the first one, and shuffle Cornered! back if it comes up first.
- Mojo sets `modularsAside`, as The Hood does: each modular set waits in
  its own set-aside pile. The players pick a set at random, reveal its
  Show environment from the pile's box, then use "Shuffle into the
  encounter deck" (1B) or "Shuffle on top of the encounter deck" (Wheel
  of Genres).
- Preselected modular sets, curated since Cerebro recommends none: Crime
  (Magog); Crime, Fantasy, Horror (Spiral); Crime, Fantasy (Mojo). The
  rules ask Mojo for one set plus one per hero: two is the solo count,
  and the host adds one per extra hero. The lobby enforces no count.
- Longshot is a listed modular set, never preselected: it does not count
  among the sets a scenario asks for.
- Manual: ratings and teleport counters, threat on characters, the flips,
  the random picks, and discarding the previous Setting environment.

**Why:** user decisions: the players reveal the first show themselves, as
Mansion Attack's villains ([[project_mutant_genesis_scenarios]]); a fixed
preselection needs no code, where a random draw would be a new lobby
feature; shuffling a set on top is the scenario's central mechanic, used
at each turn of the wheel.

**How to apply:** a deck built from the host's modular sets uses
`modularCards`; a scenario that brings its modular sets in one at a time
uses `modularsAside`. See [[project_the_hood_scenario]],
[[project_discard_destinations]] and [[project_setup_scope]].
