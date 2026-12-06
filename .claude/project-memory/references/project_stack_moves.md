---
name: "Moving card stacks"
description: "A stack is a chain; new cards go to its end, offset down-right, the first under a scheme centred on it unless hidden there; the main card moves the whole stack, a tucked card moves alone (drag, or Detach on touch)"
type: project
---

# Moving card stacks

On the table, a stack is a chain: a main card (no parent), then each tucked
card attached to the previous one. Every card has at most one card tucked
directly under it.

A card added to a stack (dropped on any card of it) attaches to the last
card of the chain, whatever card it was dropped on; the drop hint, its
outline and the history line name the stack's main card. A main card carries
its whole chain and appends it in order; a tucked card appends alone. There
is no way to insert a card in the middle of a chain.

A card from outside the table joins a stack the same way, in one action
(one undo step): a hand card or a pile's top card is played under it; the
top card of a deck dropped on a card is too. A player's main deck plays it
face down, a side deck or a non-encounter scenario deck as a plain drop
would. An encounter deck (classic or scenario) deals it face down, tucked,
to the player a deal at that spot goes to (`dealRecipient`); the history
line names the stack's main card.

Positions are automatic and the drop point is ignored: each tucked card lies
down and to the right of the previous one, `attachOffsetX` (10) right and
`attachOffsetY` (20) below, so every card stays readable. Under a main card
that shows a scheme face up (main scheme, side scheme or player side
scheme), the first tucked card is centred on it on both axes, as players lay
a card on a scheme, but never past the table's top or left edge (coordinates
stay at 0 or more); the cards after it keep the usual offset from the card
before them. A first card whose box fits within the scheme's (a side scheme
under a main scheme, such as Kang's Dominion under Kang's Wrath) would lie
hidden there: it takes the usual offset instead. The server knows each
face's size and whether it is a scheme from `Card.Shapes`, filled at setup
from the catalog, and sizes a card as the client draws it (face down: a
portrait back). A flip or a stage change of a stacked card places its stack
again, Zs untouched. The client does not predict that spot: a drop lands
where it was let go and slides to the server's layout. The chain takes fresh
Zs from `NextZ` (unique, positive), the main card on top and each card
beneath the previous one, which brings the stack to the top of the table as
a move does.

Moving the main card moves the whole stack. Moving a tucked card takes it
alone: the chain closes (the next card attaches to the previous one) and the
cards after the gap move up. Dropping a tucked card on its own stack moves
it to the end of the chain.

A tucked card comes off its stack by a drag or, on a touch screen, by the
inspector's Detach: a `detach` action (`ActDetach`, field `card`, `x`, `y`)
that the server performs as a move of a tucked card (`applyDetach` calls
`applyMove`) and refuses for a card tucked under none. The card keeps its
face, exhaustion and counters and takes a fresh Z. The client picks the
spot as for a played card (`detachSlot`, web/src/table/layout.ts, sharing
`slotInRow` with `freeSlot`): in the row of the stack's main card (its y),
the spots tried from that card's x on, so the card lands 40 past the last
thing of the row reaching past the stack, or in the first hole wide enough
after the stack. Unlike a move, a detach writes a history line ("detached
Web-Shooter from Rhino", the stack's main card named) and is undoable.

A tucked card leaving the table (discard, hand, deck) also goes alone and
the chain closes; the main card leaving the table takes the whole chain,
each card to its discard destination.

**Why:** players stack upgrades and attachments on a hero or a villain; a
chain keeps every card readable without hand placement, and an attachment
comes off its host by drag, or by Detach on touch, where the tucked card
lies mostly covered, without disturbing the others.

**How to apply:** keep the server's "carried cards" rule (whole chain for a
main card, nothing for a tucked card) and the client's `stackOf` in step;
never make a drag on a tucked card move its host. `placeStack`
(internal/game/apply.go) is the single place that places a chain;
`layOutStack` places it and gives fresh Zs. Appending to a chain and
closing one go through `layOutStack`, a flip and a stage change through
`placeStack`.
