---
name: "Automated setup scope"
description: "What 'Set up the table' does and what players do by hand: scheme on 1A, no threat, no opening hand draw"
type: project
---

# Automated setup scope

"Set up the table" places the villains and the main scheme on their stage 1A
face, builds and shuffles the encounter deck (with each hero's obligation,
unless the scenario sets `noObligations`, as Kang does; its modular sets join
it unless the scenario sets `modularsAside`, as The Hood does: each modular
set then waits whole, Setup-keyword cards included, in its own set-aside pile
`saside:<set>`, as do the sets a scenario lists in `setsAside`, Mister
Sinister's Flight for one) and the scenario's own decks, sets aside nemesis
sets, puts each identity in play (alter-ego face), with the fixed cards its
identity's Setup puts in play (Spectrum's energy forms, see
[[project_hero_side_decks]]), and shuffles each player deck. The scenario
cards placed in play are the environments the scenario puts into play as it
starts (Criminal Enterprise, Ultron Drones, Public Support), the side schemes
and minions its printed setup puts in play (the Wrecking Crew's four signature
side schemes, The Red House, Hela's Gnipahellir and Garm), the attachments or
allies it attaches to a stage, laid out by that stage for the players to
attach (Ronan's Universal Weapon, Tower Defense's Focused Defense, Hela's
captive Odin), and the allies its printed setup puts into play, for the
players to attach or hand to a player (Sabretooth's Robert Kelly, Master
Mold's Magneto). Setup places no threat and no token on any card. Starting
threat is outside the app's scope: the app never reads a face's
`startingThreat`, and packgen keeps the source value as is, with no curated
correction. Players do the rest by hand: they resolve the 1A Setup text,
advance the scheme to 1B, place the starting threat of every scheme in play,
place counters, draw their opening hand and mulligan. The one card setup puts
in a hand is a deck's Starting card (see [[project_starting_cards]]). A card a
Setup text has players search for or reveal from a deck (Klaw's Defense
Network, Mutagen Formula's Goblin Thralls, Tower Defense's Black Order
Besiegers) stays in the encounter deck.

The faces' `handSize` and `startingThreat` stay in the packs as
informational data: nothing reads them, since setup draws no hand and
places no threat.

**Why:** some heroes and cards change the opening draw, so drawing by hand
is simpler and always correct; players resolving the printed 1A Setup
keeps every scenario's setup faithful to the card text. Placing threat is a
player action by project principle: the table is a sandbox with no rules
automation. The Wrecking Crew insert places the side schemes before play
begins. `handSize` and `startingThreat` are printed card facts the
generator takes from the card data with the rest of a face; they cost
nothing in the packs, and dropping them would change the pack schema for
no gain.

**How to apply:** never add an automatic opening draw or automatic threat;
the Draw… and token actions cover them, and the cards' `handSize` and
`startingThreat` data is informational. A curated scenario starts its
scheme on face 0 and lists in `start.inPlay` only environments, side
schemes, minions its printed setup reveals (Hela's Garm), attachments
or allies laid out `with` a stage for the players to attach (Ronan's
Universal Weapon, Hela's captive Odin), and allies its printed setup
puts into play, which players attach or hand to a player (Sabretooth's
Robert Kelly, Master Mold's Magneto); `packs/packs_test.go` checks
both. See
[[project_scenario_decks]].
