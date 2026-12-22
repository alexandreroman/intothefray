---
name: "Age of Apocalypse scenarios"
description: "Five scenarios curated; Four Horsemen in a random order; Prelate deck on side B; Dark Beast's three location sets aside whole"
type: project
---

# Age of Apocalypse scenarios

- The five scenarios of Age of Apocalypse (`aoa`) are curated: Unus,
  Four Horsemen, Apocalypse, Dark Beast and En Sabah Nur. Unus, Dark
  Beast and En Sabah Nur start on villain stage I in Standard and II in
  Expert; main schemes start on their first card, face 0. None is
  self-contained; the modular sets come from Cerebro.
- Four Horsemen has four villain stages, on side A in Standard and B in
  Expert. Setup lays them out in a random order (`shuffleStages`), the
  active counter under the leftmost. The four side schemes stay in the
  encounter deck: each player finds a random one by hand.
- Apocalypse has two villain cards, I/II and III/IV. Its "Contents" line
  starts Standard on II and Expert on III. The five Prelates form the
  shuffled "Prelate" deck (`discard: "none"`), which deals side B at both
  difficulties; setup reveals none. Heart of the Empire starts in play,
  The Tyrant's Throne is set aside.
- The Prelates (45179-45183) have no card back: side A is the campaign's
  Overseer, side B the Prelate. The `prelates` set is unlisted, since a
  modular set enters play on side A.
- Dark Beast sets Blue Moon, Genosha and Savage Land aside whole
  (`setsAside`), environment included. Players draw lots, take the
  environment out of its pile and shuffle the rest in. High-Tech Goggles
  starts in play in Expert, in the encounter deck in Standard.
- En Sabah Nur's villain cards have three faces: Biomorph (the starting
  form), Cyberpath and Giant; players flip through them.
- Unus requires the Infinites set. Gene Pool (Infinites), Ancient Ritual
  (Clan Akkaba) and the environments of Savage Land, Genosha and Blue
  Moon carry the Setup keyword and start in play from `sets.json`
  wherever their set joins the encounter deck.
- Manual: the reveals, Expert's facedown encounter cards, power counters,
  form changes, attaching. Campaign mode is out of scope.

**Why:** user decisions: the order of the Horsemen decides who acts next,
so setup draws it; the side schemes and Dark Beast's environment are
random picks the players make by hand.

**How to apply:** villains laid out in a random row use `shuffleStages`,
never a deck. See [[project_scenario_decks]],
[[project_scenario_required_sets]], [[project_set_setup]] and
[[project_setup_scope]].
