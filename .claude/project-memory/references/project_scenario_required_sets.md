---
name: "Scenario required sets"
description: "Curated scenario `sets` names encounter sets its rules require besides the villain set; setup adds them, the lobby never offers them"
type: project
---

# Scenario required sets

- A curated scenario's `sets` lists the encounter sets the main scheme's
  "Contents" line requires besides the villain set and the Standard and
  Expert sets (Taskmaster: Hydra Patrol). Setup puts them in the classic
  encounter deck as it does a modular set, with their Setup-keyword cards
  in play. The lobby does not offer them as modular sets, and a game
  config naming one as a modular set is invalid.
- A set with a card in the scenario's `setAside`, other than the villain
  set, is excluded the same way: the index lists it in the scenario's
  `sets` after the required sets (Escape the Museum: Ship Command), while
  setup adds only the required sets to the encounter deck.
- `setsAside` lists the required sets the 1A sets aside whole (Mister
  Sinister: Flight, Super Strength, Telepathy; Dark Beast: Blue Moon,
  Genosha, Savage Land). Each waits in its own
  set-aside pile, Setup-keyword cards included, as a modular set does
  under `modularsAside`; the index lists it in the scenario's `sets`. A
  set is in `sets` or in `setsAside`, never both.
- A card of a required set that the scenario places itself (in play or
  set aside) stays out of that set's pile: Project Wideawake's
  Operation Zero Tolerance starts in play and is not in the encounter
  deck with the rest of Zero Tolerance.
- The modular sets the "Contents" line names come from the Cerebro
  recommendations, which the lobby preselects.

**Why:** a required set is part of the scenario, not a host choice;
Cerebro's recommendations cover only the modular sets.

**How to apply:** when adding a scenario, read its 1A "Contents" line:
required sets go in `sets`, or in `setsAside` when the 1A sets them aside
whole; a set the scenario uses as its own deck goes in `decks`
(Crossbones' Experimental Weapons). See
[[project_red_skull_scenarios]] and [[project_scenario_decks]].
