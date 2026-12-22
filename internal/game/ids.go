package game

import (
	"math/rand/v2"
	"slices"
)

// Card ids are opaque on purpose: an id that followed setup order, or that
// survived a shuffle or a trip through a hand or a deck (see
// renamedOnTheWay), would let a player recognise a face-down card.
const (
	// IDAlphabet holds the characters of card ids and of game ids: lowercase
	// letters and digits, without i, l, o, 0 and 1, which are easily mistaken
	// for one another.
	IDAlphabet = "abcdefghjkmnpqrstuvwxyz23456789"
	idLength   = 8
)

// newCardID returns a card id drawn from rng that is neither used in t nor in
// batch, the ids already chosen for the same action.
func newCardID(t *Table, rng *rand.Rand, batch map[string]bool) string {
	for {
		id := randomCardID(rng)
		if _, taken := t.Cards[id]; !taken && !batch[id] {
			return id
		}
	}
}

func randomCardID(rng *rand.Rand) string {
	id := make([]byte, 0, idLength+1)
	id = append(id, 'c')
	for range idLength {
		id = append(id, IDAlphabet[rng.IntN(len(IDAlphabet))])
	}
	return string(id)
}

// reidentify prepares a shuffle of the cards ids: it picks a fresh id for
// each of them and returns the old → new ids with the new ids in a random
// order. It does not change t.
func reidentify(t *Table, ids []string, rng *rand.Rand) (renames map[string]string, order []string) {
	renames = make(map[string]string, len(ids))
	addFreshIDs(t, renames, ids, rng)
	order = make([]string, 0, len(ids))
	for _, old := range ids {
		order = append(order, renames[old])
	}
	rng.Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })
	return renames, order
}

// addFreshIDs adds to renames a new id for each of ids, in order: one used
// neither in t nor by renames already, so that the new ids of one action are
// all distinct. It does not change t.
func addFreshIDs(t *Table, renames map[string]string, ids []string, rng *rand.Rand) {
	taken := make(map[string]bool, len(renames)+len(ids))
	for _, id := range renames {
		taken[id] = true
	}
	for _, old := range ids {
		id := newCardID(t, rng, taken)
		taken[id] = true
		renames[old] = id
	}
}

// renamedOnTheWay returns the cards a gives new ids as it takes a.Card out
// of its place, so that nobody can tie the card that comes out later to the
// one they saw go: every card a sends onto a deck, but one that lands in
// everybody's sight on a side deck that shows its top card (see
// landsInSight), a card taken into a hand out of a hand or face down off
// the table, and an encounter card played face down out of a hand, which may
// have come there from a public pile (see playedFaceDown). That covers a card
// discarded to the bottom of its deck (see discardTo) and the cards a card
// leaving the table carries (see carried) that go to the bottom of a deck
// (see tuckedDestination). The cards a shuffle into a deck gathers are left
// out: the shuffle renames them (see reidentify).
func (t *Table) renamedOnTheWay(a Action) []string {
	c, ok := t.Cards[a.Card]
	if !ok {
		return nil
	}
	var ids []string
	switch a.Kind {
	case ActToDeck:
		deck, ok := t.Piles[toDeckID(c, a)]
		inSight := ok && t.landsInSight(c, deck, a.Where)
		if a.Where != whereShuffle && !inSight {
			ids = append(ids, c.ID)
		}
	case ActDiscard:
		deck, ok := t.Piles[t.discardPileID(c)]
		if ok && deck.discardsToBottom() && !t.landsInSight(c, deck, whereBottom) {
			ids = append(ids, c.ID)
		}
	case ActToHand:
		if c.Zone == ZoneHand || c.Zone == ZoneTable && c.FaceDown {
			ids = append(ids, c.ID)
		}
	case ActFlip:
		// A revealed card turned face down goes back on top of its deck (see
		// applyFlip); any other flip leaves the card where it is.
		if a.FaceDown == nil || !*a.FaceDown || c.OnPile == "" {
			return nil
		}
		ids = append(ids, c.ID)
	case ActPlay:
		// A play takes no card under a deck: it moves a revealed card with
		// its stack, and a card out of a hand or a pile comes alone.
		if c.Zone == ZoneHand && !a.FaceUp && t.playedFaceDown(c) {
			return []string{c.ID}
		}
		return nil
	case ActToPile:
		// The cards a stage card carries follow the card shown next.
		if t.victoryStage(a) != nil {
			return nil
		}
	default:
		return nil
	}
	return append(ids, t.sentUnderDecks(c, a)...)
}

// landsInSight reports whether c, put into deck at where, its top or its
// bottom, lies in everybody's sight: on a side deck that shows its top card,
// on top of it, or under no card. The cards c carries that drop into the deck
// as it leaves the table (see tuckedDestination) go in first: c then lies
// under them.
func (t *Table) landsInSight(c *Card, deck *Pile, where string) bool {
	if !deck.TopFaceUp {
		return false
	}
	if where == whereTop {
		return true
	}
	return len(deck.Cards) == 0 && !t.dropsCarriedInto(c, deck)
}

// dropsCarriedInto reports whether one of the cards c carries (see carried)
// goes into deck when c leaves the table (see tuckedDestination).
func (t *Table) dropsCarriedInto(c *Card, deck *Pile) bool {
	if c.Zone != ZoneTable {
		return false
	}
	for _, child := range t.carried(c) {
		if pile, _, ok := t.tuckedDestination(child); ok && pile == deck {
			return true
		}
	}
	return false
}

// sentUnderDecks returns the cards c carries (see carried) that go to the
// bottom of a deck when a takes c off the table (see tuckedUnderDecks), but
// those a shuffle of c into a deck gathers.
func (t *Table) sentUnderDecks(c *Card, a Action) []string {
	if c.Zone != ZoneTable {
		return nil
	}
	ids := t.tuckedUnderDecks(c)
	if a.Kind != ActToDeck || a.Where != whereShuffle {
		return ids
	}
	if deck, ok := t.Piles[toDeckID(c, a)]; ok {
		shuffled := t.shuffledIntoDeck(c, deck)
		ids = slices.DeleteFunc(ids, func(id string) bool { return slices.Contains(shuffled, id) })
	}
	return ids
}

// tuckedUnderDecks returns the cards c, a table card, carries (see carried)
// that go to the bottom of a deck when c leaves the table (see
// tuckedDestination).
func (t *Table) tuckedUnderDecks(c *Card) []string {
	var ids []string
	for _, child := range t.carried(c) {
		if _, bottom, ok := t.tuckedDestination(child); ok && bottom {
			ids = append(ids, child.ID)
		}
	}
	return ids
}

// checkRenamedOnTheWay checks that a gives a new id to exactly the cards it
// takes out of sight (see renamedOnTheWay), and returns the renames for apply
// to give once a is performed. It returns none for an action that renames no
// card on its way, nor for a shuffle into a deck, which checks its renames
// itself (see applyToDeck).
func (t *Table) checkRenamedOnTheWay(a Action) (map[string]string, error) {
	if !takesAway[a.Kind] || producesShuffle(a) {
		return nil, nil
	}
	if _, err := checkFreshIDs(t, a.Renames, t.renamedOnTheWay(a)); err != nil {
		return nil, err
	}
	return a.Renames, nil
}

// renamedAgain returns a, recorded on another table, with the new ids of the
// cards it takes out of sight on t: those covering hides (see coveredFor) and
// those it takes on its way (see renamedOnTheWay). A card still among them
// keeps the new id it was given, so that later events still name it, and a
// card now among them gets one from rng. The sub-actions of a group are each
// renamed on the table the previous ones leave, as applyGroup performs them.
// A rebuild uses it for an event whose cards carried by the card it moves, or
// by the card revealed on its deck, changed (see replayEvent).
func renamedAgain(t *Table, a Action, rng *rand.Rand) (Action, error) {
	if a.Kind == ActGroup {
		staged := t.clone()
		subs := make([]Action, 0, len(a.Actions))
		for _, sub := range a.Actions {
			renamed, err := renamedAgain(staged, sub, rng)
			if err != nil {
				return a, err
			}
			if err := apply(staged, renamed); err != nil {
				return a, err
			}
			subs = append(subs, renamed)
		}
		a.Actions = subs
		return a, nil
	}
	covered, hidden, err := t.coveredFor(a, a.Area)
	if err != nil {
		return a, err
	}
	renames := map[string]string{}
	keepOrAddIDs(covered, renames, a.Renames, hidden, rng)
	if len(hidden) > 0 {
		// covered is a copy of t whenever covering hides a card.
		renameCards(covered, renames)
	}
	switch {
	case takesAway[a.Kind]:
		keepOrAddIDs(covered, renames, a.Renames, covered.renamedOnTheWay(a), rng)
	case a.Kind == ActReorderTop || a.Kind == ActDiscardTop:
		// A reorder renames the cards it reorders, or none (see
		// resolveReorderTop), and so does a discard of a deck's top cards to
		// its bottom (see resolveDiscardTop): apply checks them.
		for _, id := range a.Cards {
			if renamed, ok := a.Renames[id]; ok {
				renames[id] = renamed
			}
		}
	case a.Kind == ActShuffleIn && a.Where == whereTop:
		// The cards moved on top keep their recorded ids, which a.Cards orders:
		// apply refuses them when the cards to move changed.
		source, err := covered.pile(a.Pile)
		if err != nil {
			return a, err
		}
		for _, id := range source.Cards {
			if renamed, ok := a.Renames[id]; ok {
				renames[id] = renamed
			}
		}
	}
	a.Renames = nil
	if len(renames) > 0 {
		a.Renames = renames
	}
	return a, nil
}

// keepOrAddIDs adds to renames a new id for each of ids: the one recorded
// gave it, if any, or else a fresh one from rng (see addFreshIDs).
func keepOrAddIDs(t *Table, renames, recorded map[string]string, ids []string, rng *rand.Rand) {
	var added []string
	for _, id := range ids {
		if renamed, ok := recorded[id]; ok {
			renames[id] = renamed
		} else {
			added = append(added, id)
		}
	}
	addFreshIDs(t, renames, added, rng)
}

// renamesCards reports whether a is of a kind that may give cards new ids
// itself: one that takes a card away, a shuffle, a reorder of a deck's top
// (see resolveReorderTop), or a discard of a deck's top cards to its bottom
// (see resolveDiscardTop).
func renamesCards(a Action) bool {
	return takesAway[a.Kind] || producesShuffle(a) || a.Kind == ActReorderTop || a.Kind == ActDiscardTop
}

// takesAway are the kinds that may take a card out of sight on its way, and
// the cards it carries with it (see carried and renamedOnTheWay). A play
// does so only for an encounter card it lays face down out of a hand; it
// carries no card under a deck.
var takesAway = map[Kind]bool{
	ActToDeck:  true,
	ActToHand:  true,
	ActFlip:    true,
	ActDiscard: true,
	ActToPile:  true,
	ActPlay:    true,
}

// checkRenames checks the renames of a shuffle: they must cover exactly the
// cards of expected, give each an unused and distinct id (see
// checkFreshIDs), and a.Cards must be an ordering of those new ids.
func checkRenames(t *Table, a Action, expected []string) error {
	newIDs, err := checkFreshIDs(t, a.Renames, expected)
	if err != nil {
		return err
	}
	if !samePermutation(newIDs, a.Cards) {
		return invalid("shuffle order is not a permutation of the renamed cards")
	}
	return nil
}

// checkFreshIDs checks that renames cover exactly the cards of expected and
// give each an unused and distinct id. It returns the new ids, in the order
// of expected.
func checkFreshIDs(t *Table, renames map[string]string, expected []string) ([]string, error) {
	if len(renames) != len(expected) {
		return nil, invalid("renames cover %d cards, want %d", len(renames), len(expected))
	}
	newIDs := make([]string, 0, len(expected))
	seen := make(map[string]bool, len(expected))
	for _, old := range expected {
		id, ok := renames[old]
		if !ok {
			return nil, invalid("card %q is not renamed", old)
		}
		if _, taken := t.Cards[id]; taken {
			return nil, invalid("new id %q is already used", id)
		}
		if seen[id] {
			return nil, invalid("new id %q is given twice", id)
		}
		seen[id] = true
		newIDs = append(newIDs, id)
	}
	return newIDs, nil
}

// renameCards gives cards new ids and rewrites every reference to them. The
// renames were checked beforehand (see checkRenames and checkFreshIDs). Open
// views drop the renamed cards: their ids are gone.
func renameCards(t *Table, renames map[string]string) {
	for old, id := range renames {
		c := t.Cards[old]
		delete(t.Cards, old)
		c.ID = id
		t.Cards[id] = c
	}
	rename := func(id string) string {
		if renamed, ok := renames[id]; ok {
			return renamed
		}
		return id
	}
	for _, c := range t.Cards {
		c.Parent = rename(c.Parent)
	}
	for _, pile := range t.Piles {
		for i, id := range pile.Cards {
			pile.Cards[i] = rename(id)
		}
	}
	for _, hand := range t.Hands {
		for i, id := range hand {
			hand[i] = rename(id)
		}
	}
	// Stage cards are never renamed; rewriting them anyway keeps the stages
	// right should that ever change.
	for _, stage := range t.Stages {
		stage.Current = rename(stage.Current)
		for i, id := range stage.Cards {
			stage.Cards[i] = rename(id)
		}
	}
	for i := range t.Arrows {
		t.Arrows[i].From = rename(t.Arrows[i].From)
		t.Arrows[i].To = rename(t.Arrows[i].To)
	}
	for _, view := range t.Views {
		view.Cards = slices.DeleteFunc(view.Cards, func(id string) bool {
			_, renamed := renames[id]
			return renamed
		})
	}
}
