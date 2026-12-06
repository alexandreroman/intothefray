package game

import (
	"errors"
	"slices"
	"testing"

	"github.com/alexandreroman/intothefray/internal/pack"
	"github.com/alexandreroman/intothefray/packs/packstest"
)

// The tests in this file cover a player's cards in the encounter deck, as
// Double-Cross shuffles its Linked treacheries into it: the classic encounter
// deck takes a seat's card, which keeps its owner and its home. They play
// doubleCrossFixture unless they say otherwise.

const (
	doubleCross = "63034"
	backstab    = "63035"
)

// doubleCrossFixture is a started Rhino game where Host (p0) and Bob (p1)
// play Spider-Man, Host's deck holding Double-Cross, which sets its Linked
// treacheries aside.
func doubleCrossFixture(t *testing.T) *doFixture {
	t.Helper()
	cat := packstest.Catalog(t)
	deck := spiderManDeck(t, cat)
	deck.Cards = append(deck.Cards, DeckEntry{Code: doubleCross, Qty: 1})
	return heroGame(t, deck, spiderManDeck(t, cat))
}

// setAsideCard returns the id of the card with code on the set-aside pile of
// seat.
func (f *doFixture) setAsideCard(t *testing.T, seat int, code string) string {
	t.Helper()
	for _, id := range f.g.Table.Piles[playerAsideID(PlayerArea(seat))].Cards {
		if f.g.Table.Cards[id].Code == code {
			return id
		}
	}
	t.Fatalf("no %s on the set-aside pile of p%d", code, seat)
	return ""
}

// checkPlayerCardIn fails unless card id, owned by p0 and still at home in
// p0's deck, lies in pile.
func checkPlayerCardIn(t *testing.T, tb *Table, id, pile string) {
	t.Helper()
	c, ok := tb.Cards[id]
	if !ok {
		t.Fatalf("no card %s", id)
	}
	if c.Zone != ZonePile || c.Pile != pile || !slices.Contains(tb.Piles[pile].Cards, id) {
		t.Errorf("card %s lies in zone %q, pile %q, want in pile %s", id, c.Zone, c.Pile, pile)
	}
	if c.Owner != 0 || c.Home != hostDeck {
		t.Errorf("card %s has owner %d and home %q, want owner 0 and home %s", id, c.Owner, c.Home, hostDeck)
	}
}

func TestPlayerCardIntoEncounterDeck(t *testing.T) {
	tests := []struct {
		where string
		index func(cards []string) int // where the card must lie, bottom first; -1: anywhere
	}{
		{whereTop, func(cards []string) int { return len(cards) - 1 }},
		{whereBottom, func([]string) int { return 0 }},
		{whereShuffle, func([]string) int { return -1 }},
	}
	for _, tt := range tests {
		t.Run(tt.where, func(t *testing.T) {
			f := doubleCrossFixture(t)
			tb := f.g.Table
			aside := f.setAsideCard(t, 0, backstab)
			deckSize := len(tb.Piles[PileEncounter].Cards)

			f.mustDo(t, "h", Action{Kind: ActToDeck, Card: aside, Pile: PileEncounter, Where: tt.where}, at(1))

			id := f.renamedID(t, aside)
			if id == aside {
				t.Errorf("card %s keeps its id in a face-down deck", aside)
			}
			checkPlayerCardIn(t, tb, id, PileEncounter)
			cards := tb.Piles[PileEncounter].Cards
			if len(cards) != deckSize+1 {
				t.Errorf("the encounter deck holds %d cards, want %d", len(cards), deckSize+1)
			}
			if i := tt.index(cards); i >= 0 && cards[i] != id {
				t.Errorf("the encounter deck holds %s at %d, want %s", cards[i], i, id)
			}

			// A shuffle is not undone.
			if tt.where != whereShuffle {
				f.mustDo(t, "h", Action{Kind: ActUndo}, at(2))
				if c := f.g.Table.Cards[aside]; c == nil || c.Pile != playerAsideID("p0") {
					t.Errorf("card %s after undo = %+v, want back on aside:p0", aside, c)
				}
			}
			checkIntegrity(t, f.g.Table)
			checkHistory(t, f.g)
			checkReplay(t, f)
		})
	}
}

// TestPlayerCardInEncounterDeckIsDiscardedToItsOwner reveals a player's card
// put on top of the encounter deck, which shows its player back there, then
// discards it: it goes to its owner's discard pile.
func TestPlayerCardInEncounterDeckIsDiscardedToItsOwner(t *testing.T) {
	f := doubleCrossFixture(t)
	tb := f.g.Table
	aside := f.setAsideCard(t, 0, backstab)
	f.mustDo(t, "h", Action{Kind: ActToDeck, Card: aside, Pile: PileEncounter, Where: whereTop}, at(1))
	id := f.renamedID(t, aside)

	for _, token := range []string{"h", "b", "nobody"} {
		checkNeverSeenAgain(t, f.g, token, id)
		if back := pileSeenBy(t, f.g, token, PileEncounter).TopBack; back != pack.BackPlayer {
			t.Errorf("%s sees the top of the encounter deck with back %q, want %q", token, back, pack.BackPlayer)
		}
	}

	f.revealTop(t, "b", "", 2)
	if back := pileSeenBy(t, f.g, "b", PileEncounter).TopBack; back == pack.BackPlayer {
		t.Errorf("top back of the encounter deck under a revealed card = %q, want another", back)
	}
	f.mustDo(t, "b", Action{Kind: ActDiscard, Card: id}, at(3))

	checkPlayerCardIn(t, tb, id, hostDiscard)
	checkIntegrity(t, tb)
	checkHistory(t, f.g)
	checkReplay(t, f)
}

// TestPlayerCardDiscardedFromEncounterDeckTop discards the top of the
// encounter deck: the player's card lying there goes to the encounter
// discard pile, as an encounter card discarded from a player's deck goes to
// that player's.
func TestPlayerCardDiscardedFromEncounterDeckTop(t *testing.T) {
	f := doubleCrossFixture(t)
	tb := f.g.Table
	aside := f.setAsideCard(t, 0, backstab)
	f.mustDo(t, "h", Action{Kind: ActToDeck, Card: aside, Pile: PileEncounter, Where: whereTop}, at(1))
	id := f.renamedID(t, aside)

	f.mustDo(t, "b", Action{Kind: ActDiscardTop, Pile: PileEncounter, N: 1}, at(2))

	checkPlayerCardIn(t, tb, f.renamedID(t, id), PileEncounterDiscard)
	checkIntegrity(t, tb)
}

func TestOnlyItsOwnerPutsPlayerCardIntoEncounterDeck(t *testing.T) {
	f := doubleCrossFixture(t)
	own := topCards(f.g.Table.Piles[hostDeck], 1)[0]
	f.mustDo(t, "h", Action{Kind: ActPlay, Pile: hostDeck, X: 700, Y: 400, FaceUp: true}, at(1))
	before := len(f.g.History.Events)

	for _, where := range []string{whereTop, whereBottom, whereShuffle} {
		err := f.do("b", Action{Kind: ActToDeck, Card: own, Pile: PileEncounter, Where: where}, at(2))
		if !errors.Is(err, ErrForbidden) {
			t.Errorf("Bob puts Host's card into the encounter deck (%s): err = %v, want ErrForbidden", where, err)
		}
	}
	if c := f.g.Table.Cards[own]; c.Zone != ZoneTable || len(f.g.History.Events) != before {
		t.Errorf("a refused action changed the game: card %+v", c)
	}
}

func TestScenarioDecksRefusePlayerCard(t *testing.T) {
	f := scenarioFixture(t)
	own := topCards(f.g.Table.Piles[hostDeck], 1)[0]
	f.mustDo(t, "h", Action{Kind: ActDraw, N: 1}, at(1))

	for _, deck := range []string{"enc:w", "sdeck:x"} {
		err := f.do("h", Action{Kind: ActToDeck, Card: own, Pile: deck, Where: whereTop}, at(2))
		if !errors.Is(err, ErrInvalid) {
			t.Errorf("Host's card into %s: err = %v, want ErrInvalid", deck, err)
		}
	}
	if c := f.g.Table.Cards[own]; c.Zone != ZoneHand {
		t.Errorf("card = %+v, want still in hand", c)
	}
}

// TestIdentityNotIntoEncounterDeck keeps the identity card on the table.
func TestIdentityNotIntoEncounterDeck(t *testing.T) {
	f := doubleCrossFixture(t)
	err := f.do("h", Action{Kind: ActToDeck, Card: identityOf(t, f.g, 0), Pile: PileEncounter, Where: whereTop}, at(1))
	if err == nil {
		t.Error("the identity card went into the encounter deck")
	}
}
