package game

import (
	"cmp"
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
)

// Kind names a type of action a player can perform at the table.
type Kind string

// Action kinds. They carry the Act prefix because the Kind* names are taken
// by PileKind.
const (
	ActMove    Kind = "move"
	ActAttach  Kind = "attach"
	ActDetach  Kind = "detach"
	ActToHand  Kind = "toHand"
	ActToDeck  Kind = "toDeck"
	ActDiscard Kind = "discard"
	ActToPile  Kind = "toPile"
	ActPlay    Kind = "play"

	ActExhaust     Kind = "exhaust"
	ActReadyAll    Kind = "readyAll"
	ActFlip        Kind = "flip"
	ActToken       Kind = "token"
	ActStatus      Kind = "status"
	ActModifier    Kind = "modifier"
	ActChooseStage Kind = "chooseStage"

	ActDraw        Kind = "draw"
	ActReveal      Kind = "reveal"
	ActDeal        Kind = "deal"
	ActDiscardTop  Kind = "discardTop"
	ActAsideTop    Kind = "asideTop"
	ActShuffle     Kind = "shuffle"
	ActShuffleBack Kind = "shuffleBack"
	ActShuffleIn   Kind = "shuffleIn"
	ActReorderTop  Kind = "reorderTop"
	ActHandOrder   Kind = "handOrder"
	ActMarker      Kind = "marker"
	ActArrowAdd    Kind = "arrowAdd"
	ActArrowClear  Kind = "arrowClear"

	ActGroup Kind = "group"
)

// Action is one resolved player action. Which fields matter depends on Kind;
// the others stay zero.
type Action struct {
	Kind   Kind   `json:"kind"`
	Card   string `json:"card,omitempty"`
	Target string `json:"target,omitempty"` // card id (attach, arrow, play or deal under it) or pile id
	Pile   string `json:"pile,omitempty"`   // also the deck a play takes the top of, or a toDeck goes to (toDeckID)
	From   string `json:"from,omitempty"`   // the deck a toDeck takes the top card of, Card then (resolveOnTable)
	Area   Area   `json:"area,omitempty"`   // whose hand (handOrder; filled by resolve for a draw), who is dealt to (deal)
	X      int    `json:"x,omitempty"`
	Y      int    `json:"y,omitempty"`
	// FaceUp marks an explicit Play: the card lands face up, even out of a
	// pile that hides its cards (see landsFaceDown). A drag and drop sends
	// none.
	FaceUp bool     `json:"faceUp,omitempty"`
	N      int      `json:"n,omitempty"`
	Name   string   `json:"name,omitempty"` // token, status or modifier name, or the marker moved
	Delta  int      `json:"delta,omitempty"`
	Face   int      `json:"face,omitempty"`  // chosen stage face; resulting face of a flip
	Where  string   `json:"where,omitempty"` // "top" | "bottom" | "shuffle"; a shuffleIn takes "top" or nothing
	Stage  string   `json:"stage,omitempty"`
	Cards  []string `json:"cards,omitempty"` // resolved: ids taken from a pile top (top first), new orders
	// Renames maps old ids to the new ids resolve gave cards so that nobody
	// can follow them. An action that covers a revealed card renames the
	// cards covering hides first (see hiddenByCovering), then the others on
	// the table that leaves. A shuffle renames every card of the shuffled
	// pile, Cards then holding the new order in new ids; a shuffleIn on top of
	// a deck shuffles, and renames, the cards it moves only. A reorder of the top
	// that takes a revealed card back renames the reordered cards, its Cards
	// staying in their old ids (see resolveReorderTop). The cards an action
	// takes out of sight on their way get new ids too (see renamedOnTheWay).
	Renames map[string]string `json:"renames,omitempty"`
	Seat    int               `json:"seat,omitempty"` // acting seat, filled server-side (arrows)
	// Seats is filled by resolve for an arrow clear of a player holding
	// several decks: every seat of that player, whose arrows it clears; a
	// client's value is ignored. Without it, an arrow clear clears the arrows
	// of Seat.
	Seats []int `json:"seats,omitempty"`
	// Exhausted and FaceDown are the state an exhaust or a flip leads to,
	// filled by resolve: replaying them on a rebuilt table sets that state
	// instead of toggling whatever the card shows there.
	Exhausted *bool `json:"exhausted,omitempty"`
	FaceDown  *bool `json:"faceDown,omitempty"`
	// Actions are the sub-actions of a group, all of one kind, performed in
	// order as a single action: several cards moved at once.
	Actions []Action `json:"actions,omitempty"`
}

// Limits applied to client-provided numbers.
const (
	maxCoordinate = 20000 // table coordinates are 0..maxCoordinate
	maxCount      = 99    // cards per draw/discard, counter delta magnitude, and a stored modifier (±99)
)

// actor is who performs an action: the credited seat, which the event records,
// and every seat of its player. A player may use the hands, decks, set-aside
// and discard piles of all their seats, whichever one is credited.
type actor struct {
	seat  int
	seats []int // in order; the first one is the home seat
}

// actorOf returns the actor credited to seat, with every seat of its player.
func (g *Game) actorOf(seat int) actor {
	return actor{seat: seat, seats: g.seatsOf(g.seatPlayer(seat))}
}

// owns reports whether owner, the Owner of a card or pile, is one of the
// actor's seats.
func (w actor) owns(owner int) bool {
	return slices.Contains(w.seats, owner)
}

// ownsArea reports whether area is the area of one of the actor's seats.
func (w actor) ownsArea(area Area) bool {
	seat, ok := areaSeat(area)
	return ok && w.owns(seat)
}

// homeArea returns the area of the actor's home seat, where their private
// view lives: one per player, whatever pile it opens.
func (w actor) homeArea() Area {
	return PlayerArea(w.seats[0])
}

// resolve checks that who may perform a, and fills the fields the client
// cannot decide: the acting seat, the cards drawn and the outcome of every
// shuffle. The returned action is what gets applied and recorded, so
// replaying it needs no randomness. g is never modified.
func resolve(g *Game, who actor, a Action, rng *rand.Rand) (Action, error) {
	if g.Table == nil {
		return Action{}, fmt.Errorf("%w: the game has no table", ErrPhase)
	}
	a = withoutUnreadFields(a)
	if who.seat < 0 || who.seat >= g.seatCount() {
		return Action{}, forbidden("seat %d is not at this table", who.seat)
	}
	if err := checkLimits(a); err != nil {
		return Action{}, err
	}
	if a.Area != "" && !g.seatedArea(a.Area) {
		return Action{}, invalid("unknown area %q", a.Area)
	}

	// The client never chooses who acts.
	a.Seat = who.seat
	if a.Kind == ActGroup {
		return resolveGroup(g, who, a, rng)
	}
	return resolveOnTable(g.Table, who, a, rng)
}

// namedKinds are the kinds that read Action.Name.
var namedKinds = map[Kind]bool{
	ActToken:    true,
	ActStatus:   true,
	ActModifier: true,
	ActMarker:   true,
}

// withoutUnreadFields returns a without the lists, maps, flags, name and
// source deck its kind does not read: whatever a client sends there would be
// recorded and replayed for nothing. Renames, Seats, Exhausted and FaceDown
// are never the client's: resolve fills them for the kinds that read them,
// Cards too, but for the client's orders of a reorder of a deck's top or of a
// hand. Each sub-action of a group is resolved in turn, which drops its own
// unread fields.
func withoutUnreadFields(a Action) Action {
	if a.Kind != ActReorderTop && a.Kind != ActHandOrder {
		a.Cards = nil
	}
	if a.Kind != ActGroup {
		a.Actions = nil
	}
	if !namedKinds[a.Kind] {
		a.Name = ""
	}
	if a.Kind != ActPlay {
		a.FaceUp = false
	}
	if a.Kind != ActToDeck {
		a.From = ""
	}
	a.Renames = nil
	a.Seats = nil
	a.Exhausted = nil
	a.FaceDown = nil
	return a
}

// resolveOnTable resolves a, any kind but a group, on the table as apply
// will see it: with the card revealed on the deck a acts on back in it and
// the cards covering hides renamed (see coveredFor), so that the recorded
// cards are those apply takes. It picks every new id, a client choosing none:
// those of the cards covering hides, those of a shuffle, and those of the
// cards a takes out of sight (see renamedOnTheWay). A rebuild resolves its
// shuffles again here too (see replayEvent). A toDeck that names the deck it
// takes the top card of (Action.From) gets that card first: covering depends
// on the card it moves (see actedDeck).
func resolveOnTable(original *Table, who actor, a Action, rng *rand.Rand) (Action, error) {
	if a.Kind == ActToDeck && a.From != "" {
		top, err := fromDeckTop(original, who, a)
		if err != nil {
			return Action{}, err
		}
		a.Card = top
	}
	t, hidden, err := original.coveredFor(a, PlayerArea(who.seat))
	if err != nil {
		return Action{}, err
	}
	// The new ids of the whole action: those of the cards covering hides, then
	// those its kind picks, then those of the cards it takes out of sight.
	renames := map[string]string{}
	if len(hidden) > 0 {
		// t is a copy of original whenever covering hides a card.
		addFreshIDs(t, renames, hidden, rng)
		renameCards(t, renames)
	}
	a.Renames = nil
	resolved, err := resolveKind(original, t, who, a, rng)
	if err != nil {
		return resolved, err
	}
	maps.Copy(renames, resolved.Renames)
	addFreshIDs(t, renames, t.renamedOnTheWay(resolved), rng)
	if len(renames) > 0 {
		resolved.Renames = renames
	}
	return resolved, nil
}

// resolveKind resolves a on t, the table as apply will see it (see
// resolveOnTable); original is the table before covering.
func resolveKind(original, t *Table, who actor, a Action, rng *rand.Rand) (Action, error) {
	switch a.Kind {
	case ActMove, ActDetach, ActToken, ActStatus, ActModifier, ActChooseStage, ActDiscard:
		return a, checkCards(t, who, a.Card)
	case ActExhaust:
		return resolveExhaust(t, who, a)
	case ActReadyAll:
		return resolveReadyAll(t, a)
	case ActFlip:
		return resolveFlip(t, who, a)
	case ActAttach, ActArrowAdd:
		return a, checkCards(t, who, a.Card, a.Target)
	case ActPlay:
		return resolvePlay(t, who, a)
	case ActToHand:
		return resolveToHand(t, who, a)
	case ActToDeck:
		return resolveToDeck(t, who, a, rng)
	case ActToPile:
		return resolveToPile(t, who, a)
	case ActReveal:
		return resolveReveal(t, who, a)
	case ActDeal:
		return resolveDeal(t, who, a)
	case ActMarker:
		if t.marker(a.Name) == nil {
			return Action{}, invalid("no marker %q on the table", a.Name)
		}
		return a, nil
	case ActArrowClear:
		// A player's arrows are credited to any of their seats. Seat alone
		// tells the seat of a one-deck player: only a player with several
		// records them.
		if len(who.seats) > 1 {
			a.Seats = slices.Clone(who.seats)
		}
		return a, nil
	case ActDraw:
		return resolveDraw(t, who, a)
	case ActHandOrder:
		return resolveHandOrder(who, a)
	case ActDiscardTop:
		return resolveDiscardTop(t, who, a, rng)
	case ActAsideTop:
		return resolveAsideTop(t, who, a)
	case ActReorderTop:
		return resolveReorderTop(original, t, who, a, rng)
	case ActShuffle:
		return resolveShuffle(t, who, a, rng)
	case ActShuffleBack:
		return resolveShuffleBack(t, who, a, rng)
	case ActShuffleIn:
		return resolveShuffleIn(t, who, a, rng)
	default:
		return Action{}, invalid("unknown action kind %q", a.Kind)
	}
}

// groupableKinds are the kinds a group may hold: the ways a card leaves its
// place by a drag, none of which shuffles.
var groupableKinds = map[Kind]bool{
	ActMove:    true,
	ActToHand:  true,
	ActToDeck:  true,
	ActDiscard: true,
	ActToPile:  true,
}

// resolveGroup checks a group: 2 to maxCount sub-actions of one groupable
// kind and one Where, none a shuffle into a deck, each on its own card, none
// carried by another's (see carried). Every sub-action is resolved for who on
// the table the previous ones leave, as applyGroup performs them, so that its
// new ids are those apply expects and differ from those picked before. The
// first error rejects the whole group.
func resolveGroup(g *Game, who actor, a Action, rng *rand.Rand) (Action, error) {
	if len(a.Actions) < 2 || len(a.Actions) > maxCount {
		return a, invalid("a group holds 2 to %d actions, not %d", maxCount, len(a.Actions))
	}
	kind := a.Actions[0].Kind
	if !groupableKinds[kind] {
		return a, invalid("%q actions cannot be grouped", kind)
	}

	t := g.Table
	cards := map[string]bool{}
	for _, sub := range a.Actions {
		if sub.Kind != kind {
			return a, invalid("a group mixes %q and %q actions", kind, sub.Kind)
		}
		if sub.Kind == ActToDeck && sub.Where == whereShuffle {
			return a, invalid("a group cannot shuffle cards into their decks")
		}
		if sub.Kind == ActToDeck && sub.From != "" {
			return a, invalid("a group cannot take the top card of a deck")
		}
		// The group's line names one place for all its cards.
		if sub.Where != a.Actions[0].Where {
			return a, invalid("a group mixes %q and %q places", a.Actions[0].Where, sub.Where)
		}
		// Its line would not tell what the stage shows next.
		if t.victoryStage(sub) != nil {
			return a, invalid("card %q, shown by a stage, goes to the victory display alone", sub.Card)
		}
		if sub.Card == "" || cards[sub.Card] {
			return a, invalid("each action of a group needs a card of its own")
		}
		cards[sub.Card] = true
	}
	for _, sub := range a.Actions {
		c, ok := t.Cards[sub.Card]
		if !ok {
			// Resolving the sub-action below refuses the unknown card.
			continue
		}
		for _, child := range t.carried(c) {
			if cards[child.ID] {
				return a, invalid("card %q is tucked under %q, which comes along", child.ID, sub.Card)
			}
		}
	}

	staged := *g
	staged.Table = t.clone()
	resolved := make([]Action, 0, len(a.Actions))
	for _, sub := range a.Actions {
		r, err := resolve(&staged, who, sub, rng)
		if err != nil {
			return a, err
		}
		// A sub-action apply refuses leaves the staged table as it was (apply
		// is all-or-nothing): applying the group refuses it then, after every
		// sub-action passed the checks of resolve.
		_ = apply(staged.Table, r)
		resolved = append(resolved, r)
	}
	a.Actions = resolved
	return a, nil
}

// seatedArea reports whether area names a seat at this table.
func (g *Game) seatedArea(area Area) bool {
	seat, ok := areaSeat(area)
	return ok && seat < g.seatCount()
}

// checkLimits rejects numbers outside the ranges a client may send.
func checkLimits(a Action) error {
	if a.X < 0 || a.X > maxCoordinate || a.Y < 0 || a.Y > maxCoordinate {
		return invalid("position (%d,%d) is outside the table", a.X, a.Y)
	}
	isCounter := a.Kind == ActToken || a.Kind == ActStatus || a.Kind == ActModifier
	if isCounter && (a.Delta < -maxCount || a.Delta > maxCount) {
		return invalid("delta %d is out of range", a.Delta)
	}
	if a.Kind == ActDiscardTop || a.Kind == ActAsideTop {
		return checkCount(a.N)
	}
	return nil
}

// checkCount verifies a number of cards.
func checkCount(n int) error {
	if n < 1 || n > maxCount {
		return invalid("count %d must be between 1 and %d", n, maxCount)
	}
	return nil
}

// checkPile verifies that who may use pile. Decks, side decks and set-aside
// piles are private to their owner's player; so are discard piles when
// privateDiscard is set (piles operations), while cards lying in a discard
// pile stay shared.
func checkPile(pile *Pile, who actor, privateDiscard bool) error {
	isDiscard := pile.Kind == KindDiscard || pile.Kind == KindSideDiscard
	private := pile.Kind == KindDeck || pile.Kind == KindSideDeck || pile.Kind == KindAside ||
		(isDiscard && privateDiscard)
	if private && pile.Owner != NoOwner && !who.owns(pile.Owner) {
		return forbidden("pile %q belongs to another player", pile.ID)
	}
	return nil
}

// ownPile returns the pile with the given id when who may operate on it.
func ownPile(t *Table, who actor, id string) (*Pile, error) {
	pile, err := t.pile(id)
	if err != nil {
		return nil, err
	}
	return pile, checkPile(pile, who, true)
}

// checkCards verifies that who may touch each card: nobody else's hand,
// deck or set-aside pile. Empty ids are skipped.
func checkCards(t *Table, who actor, ids ...string) error {
	for _, id := range ids {
		if id == "" {
			continue
		}
		c, err := t.card(id)
		if err != nil {
			return err
		}
		if err := checkCard(t, who, c); err != nil {
			return err
		}
	}
	return nil
}

// usableCard returns the card with the given id when who may touch it.
func usableCard(t *Table, who actor, id string) (*Card, error) {
	c, err := t.card(id)
	if err != nil {
		return nil, err
	}
	return c, checkCard(t, who, c)
}

func checkCard(t *Table, who actor, c *Card) error {
	switch c.Zone {
	case ZoneHand:
		if owner := handOf(t, c.ID); owner != "" && !who.ownsArea(owner) {
			return forbidden("card %q is in another player's hand", c.ID)
		}
	case ZonePile:
		if pile, ok := t.Piles[c.Pile]; ok {
			return checkPile(pile, who, false)
		}
	}
	return nil
}

// resolveExhaust records whether the card ends exhausted (see
// Action.Exhausted). A locked card is exhausted, but never readied.
func resolveExhaust(t *Table, who actor, a Action) (Action, error) {
	c, err := usableTableCard(t, who, a.Card)
	if err != nil {
		return a, err
	}
	if c.Exhausted && locked(c) {
		return a, invalid("card %q is locked: it does not ready", c.ID)
	}
	a.Exhausted = new(!c.Exhausted)
	return a, nil
}

// resolveReadyAll records the cards to ready: every exhausted table card,
// whoever owns it, but the locked ones, in id order. A rebuild readies exactly
// those cards, and drops the event when one of them is not in play then (see
// applyReadyAll).
func resolveReadyAll(t *Table, a Action) (Action, error) {
	for _, id := range slices.Sorted(maps.Keys(t.Cards)) {
		c := t.Cards[id]
		if c.Zone == ZoneTable && c.Exhausted && !locked(c) {
			a.Cards = append(a.Cards, id)
		}
	}
	if len(a.Cards) == 0 {
		return a, invalid("no card on the table to ready")
	}
	return a, nil
}

// locked reports whether c carries the locked status, which keeps it from
// readying.
func locked(c *Card) bool {
	return c.Status[statusLocked] > 0
}

// resolveFlip records the side the card ends on: a face-down card turns face
// up on its current face, a single-faced card turns face down (see
// turnsFaceDown), any other goes to the face nextFace gives.
func resolveFlip(t *Table, who actor, a Action) (Action, error) {
	c, err := usableTableCard(t, who, a.Card)
	if err != nil {
		return a, err
	}
	a.Face = c.Face
	switch {
	case c.FaceDown:
		a.FaceDown = new(false)
	case turnsFaceDown(t, c):
		a.FaceDown = new(true)
	default:
		a.Face = nextFace(c)
		a.FaceDown = new(false)
	}
	return a, nil
}

// nextFace returns the face a flip turns c to, face up: an identity card steps
// back one face, any other card steps forward, both around the ends. Hero and
// alter-ego, faces 0 and 1, are the two sides of a folded identity card, and a
// second hero form, face 2, is inside: the alter-ego turns to the hero first.
func nextFace(c *Card) int {
	faces := faceCount(c)
	if c.Identity {
		return (c.Face + faces - 1) % faces
	}
	return (c.Face + 1) % faces
}

// turnsFaceDown reports whether flipping c, face up, turns it face down: a
// card with a single face has no other face to show. An identity card and the
// card a stage shows stay face up, so that everyone can read them.
func turnsFaceDown(t *Table, c *Card) bool {
	return faceCount(c) == 1 && !c.Identity && t.stageShowing(c.ID) == nil
}

// usableTableCard returns the table card with the given id when who may
// touch it.
func usableTableCard(t *Table, who actor, id string) (*Card, error) {
	c, err := usableCard(t, who, id)
	if err != nil {
		return nil, err
	}
	if c.Zone != ZoneTable {
		return nil, invalid("card %q is not on the table", id)
	}
	return c, nil
}

// resolveToHand checks that who may take the card into the hand handFor
// picks: one of their own.
func resolveToHand(t *Table, who actor, a Action) (Action, error) {
	c, err := usableCard(t, who, a.Card)
	if err != nil {
		return a, err
	}
	area, ok := handFor(t, c)
	if !ok {
		return a, forbidden("encounter card %q cannot go to a hand", c.ID)
	}
	if !who.ownsArea(area) {
		return a, forbidden("card %q belongs to another player", c.ID)
	}
	return a, nil
}

// resolveToPile checks that who may send the card to the target pile. Only
// its owner adds a card to a player's discard pile (see applyToPile).
func resolveToPile(t *Table, who actor, a Action) (Action, error) {
	if _, err := usableCard(t, who, a.Card); err != nil {
		return a, err
	}
	target, err := t.pile(a.Target)
	if err != nil {
		return a, err
	}
	return a, checkPile(target, who, target.Kind == KindDiscard)
}

// resolveToDeck checks that who may use the deck the card goes to (see
// toDeckID) and that this deck takes it (see checkTakes). Only its owner puts
// a player's card into a deck: the encounter deck is anyone's to use, a
// player's card in it is not (see takesForeignCard). A shuffle into it is
// resolved here. A toDeck that takes the top card of a deck (Action.From)
// already names that card (see resolveOnTable): it goes as any card of that
// deck would, Elektra's Ninja card onto the encounter deck as an encounter
// card.
func resolveToDeck(t *Table, who actor, a Action, rng *rand.Rand) (Action, error) {
	c, err := usableCard(t, who, a.Card)
	if err != nil {
		return a, err
	}
	deck, err := t.pile(toDeckID(c, a))
	if err != nil {
		return a, err
	}
	if err := checkPile(deck, who, false); err != nil {
		return a, err
	}
	if c.Owner != NoOwner && !who.owns(c.Owner) {
		return a, forbidden("card %q belongs to another player", c.ID)
	}
	if err := checkTakes(deck, c); err != nil {
		return a, err
	}
	switch a.Where {
	case whereTop, whereBottom:
	case whereShuffle:
		a.Renames, a.Cards = reidentify(t, t.shuffledIntoDeck(c, deck), rng)
	default:
		return a, invalid("unknown position %q", a.Where)
	}
	return a, nil
}

// fromDeckTop returns the card a toDeck naming the deck it takes the top card
// of (Action.From) moves: that deck's top card (see deckTop). The card goes on
// top of another deck, which a names: a shuffle would be resolved again by a
// rebuild (see replayEvent), which could pick another card, and the card's own
// deck, or its home when a names no deck, could leave it where it was.
func fromDeckTop(t *Table, who actor, a Action) (string, error) {
	if a.Where != whereTop {
		return "", invalid("the top card of pile %q goes on top of a deck, not %q", a.From, a.Where)
	}
	if a.Pile == "" || a.Pile == a.From {
		return "", invalid("the top card of pile %q goes on top of another deck", a.From)
	}
	return deckTop(t, who, a.From)
}

// deckTop returns the top card of the deck id names, one of who's (see
// ownPile), for an action that takes it by naming the deck: the client does
// not know the card. A card revealed on the deck is its top card (see
// deckCards).
func deckTop(t *Table, who actor, id string) (string, error) {
	deck, err := ownPile(t, who, id)
	if err != nil {
		return "", err
	}
	if deck.Kind.public() {
		return "", invalid("pile %q is not a deck", deck.ID)
	}
	cards := t.deckCards(deck)
	if len(cards) == 0 {
		return "", invalid("pile %q is empty", deck.ID)
	}
	return topOf(cards, 1)[0], nil
}

// resolveDraw records whose hand the cards go to and which cards they are. A
// draw takes from the deck of the credited seat, or from the deck or side deck
// a.Pile names, which must be one of the actor's: the cards go to that deck's
// owner's hand. The client-provided area is ignored.
func resolveDraw(t *Table, who actor, a Action) (Action, error) {
	if err := checkCount(a.N); err != nil {
		return a, err
	}
	deck, err := ownPile(t, who, drawDeckID(a, PlayerArea(who.seat)))
	if err != nil {
		return a, err
	}
	if deck.Kind != KindDeck && deck.Kind != KindSideDeck {
		return a, invalid("cards are drawn from a player's deck, not from %q", deck.ID)
	}
	a.Area = PlayerArea(deck.Owner)
	if a.N > len(deck.Cards) {
		return a, invalid("cannot draw %d cards from pile %q", a.N, deck.ID)
	}
	a.Cards = topCards(deck, a.N)
	return a, nil
}

// resolveReveal records the card to reveal: a rebuild after an undo reveals
// that card, wherever it is in the deck, never the card then on top. The deck
// is the one a.Pile names, which must be one of the actor's, or the shared
// encounter deck when it names none. Only one card at a time lies revealed on
// a deck.
func resolveReveal(t *Table, who actor, a Action) (Action, error) {
	deck, err := ownPile(t, who, cmp.Or(a.Pile, PileEncounter))
	if err != nil {
		return a, err
	}
	if !revealable(deck) {
		return a, invalid("the top card of pile %q cannot be revealed", deck.ID)
	}
	if t.revealedOn(deck.ID) != nil {
		return a, invalid("a card is already revealed on pile %q", deck.ID)
	}
	if len(deck.Cards) == 0 {
		return a, invalid("pile %q is empty", deck.ID)
	}
	a.Cards = topCards(deck, 1)
	return a, nil
}

// resolvePlay checks a play, which may tuck the card under a target card. A
// play from the top of the player's own deck or side deck, or of a scenario
// deck that is not an encounter deck (anyone's to use), names the deck rather
// than a card, as the client does not know its cards: resolve records the top
// card, whatever card the client names, so that a rebuild plays that card. A
// card revealed on the deck is its top card (see applyPlay). An encounter
// deck is dealt from instead (see resolveDeal).
func resolvePlay(t *Table, who actor, a Action) (Action, error) {
	if a.Pile != "" {
		top, err := deckTop(t, who, a.Pile)
		if err != nil {
			return a, err
		}
		if t.Piles[a.Pile].Kind == KindEncounter {
			return a, invalid("only a deck's top card is played from its pile, not %q's", a.Pile)
		}
		a.Card = top
	}
	return a, checkCards(t, who, a.Card, a.Target)
}

// resolveDeal records the card to deal, the top card of the encounter deck
// a.Pile names (the classic one by default), so that a rebuild deals that
// card (see resolveReveal). A card revealed on the deck is its top card: it
// lies back on top here (see coveredFor). A deal may tuck the card under a
// target card, checked as a play's (see resolvePlay).
func resolveDeal(t *Table, who actor, a Action) (Action, error) {
	if a.Area == "" {
		return a, invalid("a deal needs a recipient")
	}
	enc, err := t.pile(cmp.Or(a.Pile, PileEncounter))
	if err != nil {
		return a, err
	}
	if enc.Kind != KindEncounter {
		return a, invalid("cards are dealt from an encounter deck, not from %q", enc.ID)
	}
	if len(enc.Cards) == 0 {
		return a, invalid("pile %q is empty", enc.ID)
	}
	a.Cards = topCards(enc, 1)
	return a, checkCards(t, who, a.Target)
}

// resolveReorderTop checks a reorder of the top of one of the actor's piles.
// A reorder of a deck with a card revealed on it takes that card, its top one,
// back into the deck face down (see coveredFor). The reordered cards then get
// new ids, as a shuffle gives them (see reidentify): nobody can follow the
// card everybody saw into the deck. a.Cards keeps the new order in the ids
// the cards had. Whether a takes a revealed card shows on original, the table
// before covering; the new ids are picked on t, the table as apply will see
// it, so that they differ from those of the cards covering hides.
func resolveReorderTop(original, t *Table, who actor, a Action, rng *rand.Rand) (Action, error) {
	if _, err := ownPile(t, who, a.Pile); err != nil {
		return a, err
	}
	if original.revealedOn(a.Pile) != nil {
		a.Renames, _ = reidentify(t, a.Cards, rng)
	}
	return a, nil
}

// resolveDiscardTop records the cards to discard, top first. Only a deck
// whose cards are discarded somewhere can be discarded from (see discardOf):
// a side deck or a scenario deck may never discard its cards. A deck whose
// cards are discarded to its bottom takes them under it out of sight unless
// they are all of its cards, which then end in the same order: they get new
// ids (see cycledOutOfSight), so that nobody can tie the card that comes up
// later to the top card they saw go under.
func resolveDiscardTop(t *Table, who actor, a Action, rng *rand.Rand) (Action, error) {
	pile, err := ownPile(t, who, a.Pile)
	if err != nil {
		return a, err
	}
	if _, ok := t.Piles[discardOf(pile)]; !ok {
		return a, invalid("pile %q has no discard pile", pile.ID)
	}
	if a.N > len(pile.Cards) {
		return a, invalid("cannot discard %d cards from pile %q", a.N, pile.ID)
	}
	a.Cards = topCards(pile, a.N)
	if cycledOutOfSight(pile, len(a.Cards)) {
		a.Renames = map[string]string{}
		addFreshIDs(t, a.Renames, a.Cards, rng)
	}
	return a, nil
}

// resolveAsideTop records the cards to set aside, top first. Only a deck with
// a set-aside pile to take them can be set aside from (see asideOf): a
// player's deck or the encounter deck. The cards stay in sight on their way,
// a set-aside pile showing them to everyone, so they keep their ids.
func resolveAsideTop(t *Table, who actor, a Action) (Action, error) {
	pile, err := ownPile(t, who, a.Pile)
	if err != nil {
		return a, err
	}
	if _, ok := t.Piles[asideOf(pile)]; !ok {
		return a, invalid("pile %q has no set-aside pile", pile.ID)
	}
	if a.N > len(pile.Cards) {
		return a, invalid("cannot set aside %d cards from pile %q", a.N, pile.ID)
	}
	a.Cards = topCards(pile, a.N)
	return a, nil
}

// cycledOutOfSight reports whether discarding the n top cards of pile takes
// them under it out of sight: pile discards its cards to its bottom (see
// discardsToBottom), and n is not all of its cards.
func cycledOutOfSight(pile *Pile, n int) bool {
	return pile.discardsToBottom() && n < len(pile.Cards)
}

func resolveHandOrder(who actor, a Action) (Action, error) {
	if !validArea(a.Area) {
		return a, invalid("area %q has no hand", a.Area)
	}
	if !who.ownsArea(a.Area) {
		return a, forbidden("hand %q belongs to another player", a.Area)
	}
	return a, nil
}

func resolveShuffle(t *Table, who actor, a Action, rng *rand.Rand) (Action, error) {
	pile, err := ownPile(t, who, a.Pile)
	if err != nil {
		return a, err
	}
	// Only a face-down pile, a deck, is shuffled.
	if pile.Kind.public() {
		return a, invalid("pile %q cannot be shuffled", pile.ID)
	}
	a.Renames, a.Cards = reidentify(t, pile.Cards, rng)
	return a, nil
}

func resolveShuffleBack(t *Table, who actor, a Action, rng *rand.Rand) (Action, error) {
	source, err := ownPile(t, who, a.Pile)
	if err != nil {
		return a, err
	}
	deckID, ok := deckOfDiscard(source.ID)
	if !ok {
		return a, invalid("pile %q is not a discard pile", source.ID)
	}
	deck, err := t.pile(deckID)
	if err != nil {
		return a, err
	}
	a.Renames, a.Cards = reidentify(t, slices.Concat(deck.Cards, source.Cards), rng)
	return a, nil
}

// resolveShuffleIn picks the new ids and the order of the cards a shuffles:
// the whole deck with the set-aside cards at home in it or, for a shuffle on
// top of the deck, those set-aside cards only.
func resolveShuffleIn(t *Table, who actor, a Action, rng *rand.Rand) (Action, error) {
	if a.Where != "" && a.Where != whereTop {
		return a, invalid("unknown position %q", a.Where)
	}
	source, err := ownPile(t, who, a.Pile)
	if err != nil {
		return a, err
	}
	if source.Kind != KindAside {
		return a, invalid("pile %q is not a set-aside pile", source.ID)
	}
	enc, err := t.pile(cmp.Or(a.Target, PileEncounter))
	if err != nil {
		return a, err
	}
	if enc.Kind != KindEncounter && enc.Kind != KindScenarioDeck {
		return a, invalid("pile %q is not an encounter or scenario deck", enc.ID)
	}
	shuffled := t.cardsAtHomeIn(source, enc)
	if a.Where != whereTop {
		shuffled = slices.Concat(enc.Cards, shuffled)
	}
	a.Renames, a.Cards = reidentify(t, shuffled, rng)
	return a, nil
}
