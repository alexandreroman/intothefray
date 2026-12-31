---
name: "NeXt Evolution scenarios"
description: "Five scenarios curated; Marauders in a villain deck; Hope Summers in play; Sinister's power sets aside, one pile each"
type: project
---

# NeXt Evolution scenarios

- The five scenarios of NeXt Evolution (`next_evol`) are curated:
  Morlock Siege, On the Run, Juggernaut, Mister Sinister and Stryfe.
  Juggernaut, Mister Sinister and Stryfe start on villain stage I in
  Standard and II in Expert; main schemes start on their first card,
  face 0. None is self-contained; the modular sets come from Cerebro.
- Morlock Siege and On the Run have no villain stage. The seven
  Marauders (set `marauders`) form the shuffled scenario deck labelled
  "Villains" (the encounter frame is captioned "Villain";
  `discard: "none"`), on side B in Expert through
  `start.expert.decks`; setup puts none in play: players reveal the
  first one. On the Run uses one villain only: the others stay in the
  deck, and players take the minion with the same title out of the
  encounter deck by hand.
- Required sets (`sets`): Mutant Slayers for On the Run; Hope Summers
  for Juggernaut, Mister Sinister and Stryfe.
- In play at setup: Routed on its Standard or Expert side (Morlock
  Siege), Hope's Captor (On the Run), Juggernaut's Helmet (Juggernaut),
  Stryfe's Grasp (Stryfe), and the Hope Summers ally, through her set's
  `inPlay`, for the players to hand to the first player.
- Set aside: Hide! and the four Morlock allies (Morlock Siege); Flight,
  Super Strength and Telepathy, each whole in its own set-aside pile
  through `setsAside` (Mister Sinister).
- Mister Sinister's five main schemes stay in printed order: players
  pick the random stage 2 cards themselves with "Change card…".
- Flight, Super Strength and Telepathy, picked as modular sets in another
  scenario, start their Setup-keyword attachment in play (`sets.json`).
- Manual: attaching, defeated villains under Routed, the 1B effects,
  momentum and knock counters, flips. Campaign mode is out of scope.

**Why:** user decisions: a villain drawn at random comes from a deck, as
in Mansion Attack ([[project_mutant_genesis_scenarios]]), with curated
data only; a random pick among main schemes is a manual step that needs
no engine feature; Sinister gains one power set at a time, so each set
has its own pile to shuffle in, as The Hood's modular sets do.

**How to apply:** a scenario whose rules set whole encounter sets aside
names them in `setsAside`. See [[project_scenario_required_sets]],
[[project_set_villains]], [[project_set_setup]] and
[[project_setup_scope]].
