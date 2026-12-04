---
name: "Once and Future Kang scenario"
description: "Kang is curated; Kang II/III set aside per difficulty; Stage 3 schemes deck; no obligations; game areas manual"
type: project
---

# Once and Future Kang scenario

- The Kang scenario of The Once and Future Kang (`toafk`) is curated
  (`kang.json`), checked against the 1A Setup and the rulebook. It is
  not self-contained: the lobby offers the modular, Standard and Expert
  sets, and Cerebro recommends Temporal.
- Expert mode swaps all six Kang villain cards for the Expert Kang set
  (`exp_kang`, 11034–11039) and adds the Expert set. The "Villain" stage
  holds both Kang (I), 11001 and 11034, starting on the one of the
  difficulty. `exp_kang` is `unlisted` (see [[project_set_setup]]).
- The scenario set-aside pile holds the four copies of Kang's Dominion
  (11023, listed four times in `setAside`), then, through
  `start.<difficulty>.setAside`, the four Kang (II) and Kang (III) of the
  difficulty played. A card another difficulty sets aside is out of the
  game: Standard Kang II/III never reach an Expert encounter deck.
- Kang (III) is a set-aside card, not a card of the villain stage: the
  rulebook carries no attachment or status from Kang (I) to (II) or
  (III), while a stage change carries them over (see
  [[project_stage_carry_over]]).
- The "Main scheme" stage holds Kang's Arrival, The Master of Time and
  Kang's Wrath. The four stage 3 schemes (11009–11012) form the shuffled
  "Stage 3 schemes" deck, laid out with the main scheme stage,
  `discard: "none"`: each player plays its top card for the random 3A
  pick that 2A asks for, and the unused ones stay in it.
- `noObligations`: setup adds no hero obligation to the encounter deck,
  as 1A removes them from the game; nemesis sets are set aside as usual,
  for Kang's Wrath 4B.
- Manual: the separate game areas (each player places their stage 3
  scheme and its Kang (II) in front of them), Kang's Dominion placed
  under 4A, acceleration on The Master of Time, turning Kang (I) over
  once defeated, threat and counters. Campaign mode is out of scope.

**Why:** user decision: as little automation as possible, the random
pick through a shuffled scenario deck as for the Sinister Six
([[project_sinister_motives_scenarios]]). Per-difficulty set-aside cards
and `noObligations` are generic scenario fields because curated data
could not express the Expert swap or the obligation removal otherwise.

**How to apply:** a scenario whose Expert mode replaces cards lists each
difficulty's in `start.<difficulty>.setAside`; a 1A that removes the
obligations sets `noObligations`. See [[project_scenario_decks]],
[[project_setup_scope]] and [[project_scenario_required_sets]].
