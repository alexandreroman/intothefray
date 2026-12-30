---
name: "The Hood scenario"
description: "The Hood is curated; insert ranks 1–7 recommended; modularsAside puts each lobby modular set in its own set-aside pile and chip"
type: project
---

# The Hood scenario

- The Hood scenario of The Hood scenario pack (`hood`) is curated
  (`the_hood.json`), checked against its 1A Contents and Setup and the
  card data. The villain stage holds The Hood (I), (II) and (III)
  (24001–24003), starting on (I) in Standard and (II) in Expert; the main
  scheme stage holds Making Connections, Promised Prosperity and Crime
  State (24004–24006). Not self-contained: the lobby offers the modular,
  Standard and Expert sets, Standard II and Expert II among them.
- 1A has the players choose seven modular sets and set them aside, then
  shuffle one at random into the encounter deck; 2A, 3A and The Hood (II)
  and (III) each shuffle in another. `modularsAside` on the scenario sends
  every modular set of the lobby into its own set-aside pile,
  `saside:<set>` (kind `aside`, owned by nobody, labelled with the set's
  name), every copy, Setup-keyword cards included; a set's own `setAside`
  cards go to the scenario's set-aside pile as usual. The encounter deck
  starts with the villain set, the Standard (and Expert) set and the
  heroes' obligations only.
- Each such pile is a chip on the villain's frame after Set-aside cards,
  named "Set-aside <set> cards" with the set's localized name, hidden once
  empty. Its box's "Shuffle into the encounter deck" moves the whole set
  in, one action; history reads "shuffled the set-aside <set> cards into
  the encounter deck". Beside it, "Shuffle on top of the encounter deck"
  (`shuffleIn` with `where: "top"`) shuffles the set alone and puts it on
  the deck, whose own order stays, as Mojo's Wheel of Genres asks (see
  [[project_mojo_mania_scenarios]]). In dock mode the chip line wraps
  upward, over the villain row; The Hood still sits right of the
  encounter deck.
- The scenario's curated `recommended` lists the seven sets the rules
  insert ranks easiest (its "lower difficulty" suggestion, ranks 1–7):
  Streets of Mayhem, Brothers Grimm, Ransacked Armory, State of
  Emergency, Beasty Boys, Mister Hyde, Sinister Syndicate. The lobby
  preselects them; the host swaps any of them for another modular set
  (ranks 2–8 for moderate, 3–9 for higher difficulty: Crossfire's Crew
  8, Wrecking Crew 9). The lobby enforces no count. Cerebro recommends
  none, and the 1A names none.
- Manual: the random picks (players roll, then shuffle that set in from
  its chip), Foul Play's facedown encounter cards, acceleration tokens,
  threat and counters. Campaign mode is out of scope.

**Why:** the scenario needs its seven sets preselected: a lobby with none sets
up a game without set-aside sets. User decision: one set-aside pile per set,
so each random pick is one shuffle-in from that set's chip, rather than moving
its cards one by one from a shared set-aside pile. Other curated data cannot
keep lobby modular sets out of the encounter deck, hence the generic
`modularsAside` flag; the random pick itself stays manual, as in
[[project_once_and_future_kang_scenario]].

**How to apply:** a scenario that sets its modular sets aside for later sets
`modularsAside`; one whose own rules set whole encounter sets aside names them
in `setsAside` ([[project_next_evolution_scenarios]]); single cards go in
`setAside`. See [[project_setup_scope]], [[project_scenario_required_sets]]
and [[project_table_layout]].
