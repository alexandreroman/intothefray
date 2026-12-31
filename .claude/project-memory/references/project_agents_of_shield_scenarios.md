---
name: "Agents of S.H.I.E.L.D. scenarios"
description: "Five scenarios curated; Zemo's evidence drawn in secret into two decks; Thunderbolt minions and Holding Cells in decks; no evidence grid"
type: project
---

# Agents of S.H.I.E.L.D. scenarios

- The five scenarios of Agents of S.H.I.E.L.D. (`aos`) are curated:
  Black Widow (`black_widow_villain`), Batroc, M.O.D.O.K. (id
  `m.o.d.o.k.`, file `modok.json`), Thunderbolts and Baron Zemo. None is
  self-contained; main schemes start on their first card, face 0. Black
  Widow starts on villain stage I in Standard and II in Expert; the others
  start on side A in Standard and B in Expert. Side A and side B of Baron
  Zemo are two cards (A1/A2 and B1/B2), both in his stage.
- In play at setup: Alert Level on its Low side (Batroc); Justice, Like
  Lightning (Thunderbolts); the three Board Member environments (Baron
  Zemo), through their set's `inPlay`.
- Set aside: the four Rescued Captive allies (Batroc).
- M.O.D.O.K. has two shuffled decks: "Holding Cell" (`discard:
  "bottom"`, as a rescued Inhuman leaving play goes back under it) and
  "Adaptoid environment" (`discard: "none"`), named as the main scheme
  names its cards: "upgrade" is another card type. Setup reveals no card
  of them: the players reveal the first Holding Cell, which holds its
  lock counters on the deck, and one Adaptoid environment, two in Expert.
- Thunderbolts has a "Thunderbolts" deck made of the Elite Thunderbolt
  minion of each modular set the host picks (`modularCards`, which lists
  those of every pack); the rest of each set joins the encounter deck,
  and so does Jolt, who is not Elite. Players reveal one each, then
  attach the next to Justice, Like Lightning.
- The rules ask Thunderbolts for one such set plus one per hero.
  Gravitational Pull and Hard Sound are preselected, the solo count; the
  host adds one per extra hero. The lobby enforces nothing.
- Baron Zemo requires the S.H.I.E.L.D. Executive Board set (`sets`). Setup
  prepares the evidence: "A.I.M. evidence" holds one random means, motive
  and opportunity, "S.H.I.E.L.D. evidence" the six other cards, shuffled
  (`drawn`, see [[project_scenario_decks]]). Nobody sees the draw.
- The app shows no grid of the evidence combinations: it is on the
  campaign log, the last page of the box's rulebook, and players cross
  the combinations out there.
- S.H.I.E.L.D. Executive Board stays a listed modular set: the rulebook
  allows it in any scenario, outside the count of modular sets.
- Manual: the searches, reveals, flips, attaching, every counter (secret,
  lock, threat on Alert Level) and the accusation. Campaign mode is out
  of scope.

**Why:** user decisions: the evidence is a secret the players deduce, so
only setup can draw it; the grid is a rules aid, outside a setup-only
sandbox; the players reveal the first cards of a deck themselves, as in
every other box ([[project_mutant_genesis_scenarios]]); a fixed
preselection needs no lobby feature ([[project_mojo_mania_scenarios]]).

**How to apply:** a modular set of a later pack with an Elite Thunderbolt
minion adds that minion to the deck's `modularCards` in
`thunderbolts.json`. See [[project_scenario_required_sets]],
[[project_set_setup]] and [[project_setup_scope]].
