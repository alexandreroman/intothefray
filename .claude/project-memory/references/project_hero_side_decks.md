---
name: "Hero side decks"
description: "Hero extra decks are curated side decks of their own set only; Invocation own discard, Sense bottom; Ninja of encounter cards; set-aside"
type: project
---

# Hero side decks

A hero's fixed extra decks (marvelcdb set kind `hero_special`) are side decks,
configured in `packs/curated/sets.json` (`side`: label, top card faceup,
`discard` rule). The generator links each one to the hero of the same pack whose
set code prefixes the set code, in the printed order of the cards. Setup
shuffles them and places them after the hero's discard, with a minimum gap
before the identity. A side deck takes only the cards of its own set
(`Card.SideDeck`, set at setup). Doctor Strange's Invocation deck has its own
discard pile (`"own"`); Daredevil's Sense deck takes its discarded cards at its
bottom (`"bottom"`); Weather, Labor and Gift have the rule `"none"` (see
[[project_discard_destinations]]). The Invocation and Sense decks show their top
card faceup to everyone; the others lie facedown. Every side deck has a back of
its own (`back` in `side`), and the generator rejects a curated side deck
without one: every card of the set gets that classic back
(encounter for Gift and Ninja, player for the others), captioned at the bottom
with the deck's name, since no source hosts an image of the printed one. The
caption follows the card's home deck. Elektra's Ninja deck is a side deck of
encounter cards (`encounter: true` in `side`, which packgen accepts only with
the encounter back): its cards are owned by nobody, the Ninja deck takes them
back as cards of its set whoever owns them, and only Elektra's seat puts them
there. It lies facedown, with no `discard` rule: a Ninja card discarded while
at home in it goes to the encounter discard pile, or to the bottom of the
Ninja deck on a table without one (Wrecking Crew). Shuffled into the encounter
deck, a Ninja card is at home there like any encounter card: its back loses
the caption and a discard sends it to the encounter discard pile. Its
owner drags the Ninja deck's hidden top card onto the encounter deck: the
card goes on top, unshuffled (`toDeck` with `from`, the deck whose top card
the server picks; the pile view's `encounter` flag lets the client offer
the drop for a side deck of encounter cards only). Players shuffle the
encounter deck by hand when a card says so. The
cards a hero set lists in `setAside` (Iceman's Frostbite, Valkyrie's Death-Glow,
Rogue's Touched, Ironheart's other versions) go to the player's set-aside pile.
A hero set's `setup` (one list, whatever the difficulty; packgen accepts it
on hero sets only and refuses `inPlay` there) names the fixed cards its
identity's Setup puts in play: one copy each starts face up in the player's
row, right of the identity, out of the deck however many the deck list names
(Spectrum's Gamma, Photon and Pulsar). Monica Rambeau's Setup puts them in
play facedown, but a face-down table card hides its code from everyone, its
owner included, so three face-down forms would look alike: they start face
up and players turn them over by hand. A Setup that lets the player choose
stays manual: Storm picks her starting Weather card by hand.

**Why:** the discard rules follow the rules inserts (see
[[project_discard_destinations]]). One back for the whole deck keeps its
face-down top card hidden: a card with a back of its own would show which
card lies on top. Face and placement come from the FFG rules inserts and
marvelcdb card text. User decision for the Ninja deck: its cards are
encounter cards (mc4db faction `encounter`; FFG's Elektra preview), which
Elektra shuffles into the encounter deck and takes as facedown boost cards.

**How to apply:** add a new hero's extra deck or set-aside cards as
curated data in `sets.json`, never as per-hero code, and verify each
against the card text and the hero's rules insert.
