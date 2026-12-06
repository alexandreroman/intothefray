package game

import (
	"errors"
	"slices"
	"testing"

	"github.com/alexandreroman/intothefray/internal/pack"
)

// The tests in this file cover encounter cards in a player's cards, as
// Mysterio's scenario adds them: a player's deck, hand and discard pile take
// cards owned by nobody, in every scenario. They play newDoFixture: Host
// ("h", p0) and Bob ("b", p1), unless they say otherwise.

const (
	hostDeck    = "deck:p0"
	hostDiscard = "disc:p0"
)

// dealtEncounterCard deals the top card of the encounter deck face down to
// p0 at (500, 400) and returns its id: a card owned by nobody, at home in the
// encounter deck.
func (f *doFixture) dealtEncounterCard(t *testing.T, seconds int) string {
	t.Helper()
	f.mustDo(t, "h", Action{Kind: ActDeal, Area: "p0", X: 500, Y: 400}, at(seconds))
	return f.lastEvent(t).Action.Cards[0]
}

// encounterCardInHand deals an encounter card, puts it on top of p0's deck
// and draws it into p0's hand, from seconds on, and returns its id there.
func (f *doFixture) encounterCardInHand(t *testing.T, seconds int) string {
	t.Helper()
	dealt := f.dealtEncounterCard(t, seconds)
	f.mustDo(t, "h", Action{Kind: ActToDeck, Card: dealt, Pile: hostDeck, Where: whereTop}, at(seconds+1))
	id := f.renamedID(t, dealt)
	f.mustDo(t, "h", Action{Kind: ActDraw, N: 1}, at(seconds+2))
	return id
}

// checkEncounterCardIn fails unless card id, owned by nobody and still at
// home in the encounter deck, lies in pile.
func checkEncounterCardIn(t *testing.T, tb *Table, id, pile string) {
	t.Helper()
	c, ok := tb.Cards[id]
	if !ok {
		t.Fatalf("no card %s", id)
	}
	if c.Zone != ZonePile || c.Pile != pile || !slices.Contains(tb.Piles[pile].Cards, id) {
		t.Errorf("card %s lies in zone %q, pile %q, want in pile %s", id, c.Zone, c.Pile, pile)
	}
	if c.Owner != NoOwner || c.Home != PileEncounter {
		t.Errorf("card %s has owner %d and home %q, want owner %d and home %s",
			id, c.Owner, c.Home, NoOwner, PileEncounter)
	}
	if c.FaceDown {
		t.Errorf("card %s keeps its face-down state in pile %s", id, pile)
	}
}

// checkInHand fails unless card id, owned by nobody, lies in the hand of area.
func checkInHand(t *testing.T, tb *Table, id string, area Area) {
	t.Helper()
	c, ok := tb.Cards[id]
	if !ok {
		t.Fatalf("no card %s", id)
	}
	if c.Zone != ZoneHand || !slices.Contains(tb.Hands[area], id) || c.Owner != NoOwner {
		t.Errorf("card = %+v, want in hand %s, owned by nobody", c, area)
	}
}

// pileSeenBy returns pile id as the player holding token sees it.
func pileSeenBy(t *testing.T, g *Game, token, id string) PileView {
	t.Helper()
	for _, pv := range g.ViewFor(token).Table.Piles {
		if pv.ID == id {
			return pv
		}
	}
	t.Fatalf("%s sees no pile %s", token, id)
	return PileView{}
}

func TestEncounterCardIntoPlayerDeck(t *testing.T) {
	tests := []struct {
		where string
		index func(cards []string) int // where the card must lie, bottom first
	}{
		{whereTop, func(cards []string) int { return len(cards) - 1 }},
		{whereBottom, func([]string) int { return 0 }},
	}
	for _, tt := range tests {
		t.Run(tt.where, func(t *testing.T) {
			f := newDoFixture(t)
			tb := f.g.Table
			dealt := f.dealtEncounterCard(t, 1)
			deckSize := len(tb.Piles[hostDeck].Cards)

			f.mustDo(t, "h", Action{Kind: ActToDeck, Card: dealt, Pile: hostDeck, Where: tt.where}, at(2))

			id := f.renamedID(t, dealt)
			if id == dealt {
				t.Errorf("card %s keeps its id in a face-down deck", dealt)
			}
			checkEncounterCardIn(t, tb, id, hostDeck)
			cards := tb.Piles[hostDeck].Cards
			if len(cards) != deckSize+1 || cards[tt.index(cards)] != id {
				t.Errorf("%s = %v, want %d cards with %s at %d", hostDeck, cards, deckSize+1, id, tt.index(cards))
			}

			// The whole deck down to its bottom card when it lies there.
			n := len(cards) - tt.index(cards)
			f.mustDo(t, "h", Action{Kind: ActDraw, N: n}, at(3))
			checkInHand(t, tb, id, "p0")

			// An undo rebuilds the table.
			f.mustDo(t, "h", Action{Kind: ActUndo}, at(4))
			checkEncounterCardIn(t, f.g.Table, id, hostDeck)
			checkIntegrity(t, f.g.Table)
			checkHistory(t, f.g)
			checkReplay(t, f)
		})
	}
}

func TestEncounterCardShuffledIntoPlayerDeck(t *testing.T) {
	f := newDoFixture(t)
	tb := f.g.Table
	dealt := f.dealtEncounterCard(t, 1)
	deckSize := len(tb.Piles[hostDeck].Cards)

	f.mustDo(t, "h", Action{Kind: ActToDeck, Card: dealt, Pile: hostDeck, Where: whereShuffle}, at(2))

	if _, ok := tb.Cards[dealt]; ok {
		t.Errorf("card %s keeps its id in a shuffled deck", dealt)
	}
	id := f.renamedID(t, dealt)
	checkEncounterCardIn(t, tb, id, hostDeck)
	if got := len(tb.Piles[hostDeck].Cards); got != deckSize+1 {
		t.Errorf("%s holds %d cards, want %d", hostDeck, got, deckSize+1)
	}

	// A shuffle is never undone: the undo takes the deal back, and the
	// rebuild shuffles the card into the deck from the encounter deck, where
	// it lies again.
	f.mustDo(t, "h", Action{Kind: ActUndo}, at(3))
	tb = f.g.Table
	var encounterCards int
	for _, id := range tb.Piles[hostDeck].Cards {
		if tb.Cards[id].Owner == NoOwner {
			encounterCards++
		}
	}
	if got := len(tb.Piles[hostDeck].Cards); got != deckSize+1 || encounterCards != 1 {
		t.Errorf("after the undo, %s holds %d cards, %d owned by nobody, want %d, 1",
			hostDeck, got, encounterCards, deckSize+1)
	}
	checkIntegrity(t, tb)
	checkHistory(t, f.g)
	checkReplay(t, f)
}

func TestEncounterCardToPlayerDiscard(t *testing.T) {
	f := newDoFixture(t)
	tb := f.g.Table
	dealt := f.dealtEncounterCard(t, 1)

	f.mustDo(t, "h", Action{Kind: ActToPile, Card: dealt, Target: hostDiscard}, at(2))

	checkEncounterCardIn(t, tb, dealt, hostDiscard)
	if got, want := f.lastLog().Text, "moved "+f.nameOf(t, dealt)+" to their discard pile"; got != want {
		t.Errorf("line = %q, want %q", got, want)
	}
	if cv, ok := seenBy(f.g, "b", dealt); !ok || cv.Code == "" {
		t.Errorf("Bob sees the card in Host's discard pile as %+v, want it face up", cv)
	}

	deckSize := len(tb.Piles[hostDeck].Cards)
	f.mustDo(t, "h", Action{Kind: ActShuffleBack, Pile: hostDiscard}, at(3))

	if n := len(tb.Piles[hostDiscard].Cards); n != 0 {
		t.Errorf("%s keeps %d cards", hostDiscard, n)
	}
	cards := tb.Piles[hostDeck].Cards
	if len(cards) != deckSize+1 {
		t.Errorf("%s holds %d cards, want %d", hostDeck, len(cards), deckSize+1)
	}
	checkEncounterCardIn(t, tb, f.renamedID(t, dealt), hostDeck)

	// A shuffle is never undone: the undo takes the toPile back.
	f.mustDo(t, "h", Action{Kind: ActUndo}, at(4))
	tb = f.g.Table
	if c := tb.Cards[dealt]; c == nil || c.Zone != ZoneTable || !c.FaceDown {
		t.Errorf("after the undo, card %s = %+v, want face down on the table", dealt, c)
	}
	checkIntegrity(t, tb)
	checkHistory(t, f.g)
	checkReplay(t, f)
}

func TestEncounterCardDiscardedFromHand(t *testing.T) {
	t.Run("encounter deck", func(t *testing.T) {
		f := newDoFixture(t)
		id := f.encounterCardInHand(t, 1)

		f.mustDo(t, "h", Action{Kind: ActDiscard, Card: id}, at(4))

		checkEncounterCardIn(t, f.g.Table, id, PileEncounterDiscard)
		if got, want := f.lastLog().Text, "discarded "+f.nameOf(t, id)+" from hand"; got != want {
			t.Errorf("line = %q, want %q", got, want)
		}
		f.mustDo(t, "h", Action{Kind: ActUndo}, at(5))
		checkInHand(t, f.g.Table, id, "p0")
		checkIntegrity(t, f.g.Table)
		checkHistory(t, f.g)
		checkReplay(t, f)
	})

	t.Run("scenario deck with its own discard pile", func(t *testing.T) {
		f := sideSchemeFixture(t)
		tb := f.g.Table
		played := topCards(tb.Piles[sideSchemeDeck], 1)[0]
		f.mustDo(t, "h", Action{Kind: ActPlay, Pile: sideSchemeDeck, X: 500, Y: 400}, at(1))
		f.mustDo(t, "h", Action{Kind: ActToDeck, Card: played, Pile: hostDeck, Where: whereTop}, at(2))
		id := f.renamedID(t, played)
		if c := tb.Cards[id]; c.Home != sideSchemeDeck {
			t.Errorf("home in a player's deck = %q, want %s", c.Home, sideSchemeDeck)
		}
		f.mustDo(t, "h", Action{Kind: ActDraw, N: 1}, at(3))

		f.mustDo(t, "h", Action{Kind: ActDiscard, Card: id}, at(4))

		if got := tb.Piles[sideSchemeDiscard].Cards; !slices.Equal(got, []string{id}) {
			t.Errorf("%s = %v, want [%s]", sideSchemeDiscard, got, id)
		}
		checkIntegrity(t, tb)
		checkHistory(t, f.g)
	})
}

func TestEncounterCardDiscardedFromPlayerDeckTop(t *testing.T) {
	f := newDoFixture(t)
	dealt := f.dealtEncounterCard(t, 1)
	f.mustDo(t, "h", Action{Kind: ActToDeck, Card: dealt, Pile: hostDeck, Where: whereTop}, at(2))
	id := f.renamedID(t, dealt)
	under := topCards(f.g.Table.Piles[hostDeck], 2)[1]

	f.mustDo(t, "h", Action{Kind: ActDiscardTop, Pile: hostDeck, N: 2}, at(3))

	checkEncounterCardIn(t, f.g.Table, id, hostDiscard)
	if got := f.g.Table.Piles[hostDiscard].Cards; !slices.Equal(got, []string{id, under}) {
		t.Errorf("%s = %v, want [%s %s]", hostDiscard, got, id, under)
	}
	checkIntegrity(t, f.g.Table)
	checkHistory(t, f.g)
	checkReplay(t, f)
}

func TestEncounterCardFromHandFaceDownToTable(t *testing.T) {
	t.Run("drag", func(t *testing.T) {
		f := newDoFixture(t)
		id := f.encounterCardInHand(t, 1)

		f.mustDo(t, "h", Action{Kind: ActPlay, Card: id, X: 600, Y: 400}, at(4))

		// Face down, it lands under a new id.
		played := f.renamedID(t, id)
		c := f.g.Table.Cards[played]
		if played == id || c == nil || c.Zone != ZoneTable || !c.FaceDown || c.X != 600 || c.Y != 400 {
			t.Fatalf("card %s = %+v, want face down on the table at (600,400) under a new id", played, c)
		}
		if got, want := f.lastLog().Text, "played a card face down from their hand"; got != want {
			t.Errorf("line = %q, want %q", got, want)
		}
		for _, token := range []string{"h", "b"} {
			if cv, ok := seenBy(f.g, token, played); !ok || cv.Code != "" || cv.Back != pack.BackEncounter {
				t.Errorf("%s sees the card as %+v, want its encounter back only", token, cv)
			}
		}

		f.mustDo(t, "h", Action{Kind: ActUndo}, at(5))
		checkInHand(t, f.g.Table, id, "p0")
		checkIntegrity(t, f.g.Table)
		checkHistory(t, f.g)
		checkReplay(t, f)
	})

	t.Run("explicit play", func(t *testing.T) {
		f := newDoFixture(t)
		id := f.encounterCardInHand(t, 1)

		f.mustDo(t, "h", Action{Kind: ActPlay, Card: id, X: 600, Y: 400, FaceUp: true}, at(4))

		if c := f.g.Table.Cards[id]; c.Zone != ZoneTable || c.FaceDown {
			t.Errorf("card = %+v, want face up on the table", c)
		}
		checkHistory(t, f.g)
	})
}

func TestEncounterCardBackIntoPlayerDeckFromHand(t *testing.T) {
	f := newDoFixture(t)
	id := f.encounterCardInHand(t, 1)

	f.mustDo(t, "h", Action{Kind: ActToDeck, Card: id, Pile: hostDeck, Where: whereBottom}, at(4))

	renamed := f.renamedID(t, id)
	if renamed == id {
		t.Errorf("card %s keeps its id out of the hand into the deck", id)
	}
	checkEncounterCardIn(t, f.g.Table, renamed, hostDeck)
	if bottom := f.g.Table.Piles[hostDeck].Cards[0]; bottom != renamed {
		t.Errorf("bottom of %s = %s, want %s", hostDeck, bottom, renamed)
	}
	checkIntegrity(t, f.g.Table)
	checkHistory(t, f.g)
	checkReplay(t, f)
}

func TestSideDeckRefusesEncounterCard(t *testing.T) {
	for _, where := range []string{whereTop, whereBottom, whereShuffle} {
		t.Run(where, func(t *testing.T) {
			f := sideDeckFixture(t)
			dealt := f.dealtEncounterCard(t, 1)
			before := len(f.g.History.Events)

			err := f.do("h", Action{Kind: ActToDeck, Card: dealt, Pile: invocationDeck, Where: where}, at(2))

			if !errors.Is(err, ErrInvalid) {
				t.Errorf("err = %v, want ErrInvalid", err)
			}
			if c := f.g.Table.Cards[dealt]; c.Zone != ZoneTable || len(f.g.History.Events) != before {
				t.Errorf("the refused action changed the game: card %+v", c)
			}
		})
	}
}

func TestOtherDeckRefusesPlayerCard(t *testing.T) {
	t.Run("another deck of the same player", func(t *testing.T) {
		f := multiDeckFixture(t)
		card := topCards(f.g.Table.Piles["deck:p0"], 1)[0]
		f.mustDoAs(t, "a", 0, Action{Kind: ActDraw, N: 1}, at(1))

		err := f.doAs("a", 0, Action{Kind: ActToDeck, Card: card, Pile: "deck:p1", Where: whereTop}, at(2))

		if !errors.Is(err, ErrInvalid) {
			t.Errorf("err = %v, want ErrInvalid", err)
		}
		if c := f.g.Table.Cards[card]; c.Zone != ZoneHand {
			t.Errorf("card = %+v, want still in hand", c)
		}
	})

	t.Run("another player's deck", func(t *testing.T) {
		f := newDoFixture(t)
		card := topCards(f.g.Table.Piles["deck:p1"], 1)[0]
		f.mustDo(t, "b", Action{Kind: ActDraw, N: 1}, at(1))

		err := f.do("b", Action{Kind: ActToDeck, Card: card, Pile: hostDeck, Where: whereTop}, at(2))

		if !errors.Is(err, ErrForbidden) {
			t.Errorf("err = %v, want ErrForbidden", err)
		}
	})
}

func TestStageCardNotIntoPlayerDeck(t *testing.T) {
	f := newDoFixture(t)
	stage := f.g.Table.stage(pileKeyVillain)
	waiting := ""
	for _, id := range stage.Cards {
		if id != stage.Current {
			waiting = id
		}
	}

	for _, id := range []string{stage.Current, waiting} {
		err := f.do("h", Action{Kind: ActToDeck, Card: id, Pile: hostDeck, Where: whereTop}, at(1))
		if !errors.Is(err, ErrInvalid) {
			t.Errorf("toDeck of stage card %s: err = %v, want ErrInvalid", id, err)
		}
	}
	if len(f.g.History.Events) != 0 {
		t.Errorf("a refused action was recorded: %d events", len(f.g.History.Events))
	}
}

func TestPlayerDiscardRefusesOtherPlayersCard(t *testing.T) {
	f := newDoFixture(t)
	bobCard := topCards(f.g.Table.Piles["deck:p1"], 1)[0]
	f.mustDo(t, "b", Action{Kind: ActDraw, N: 1}, at(1))
	hostCard := topCards(f.g.Table.Piles[hostDeck], 1)[0]
	f.mustDo(t, "h", Action{Kind: ActDraw, N: 1}, at(2))

	// Only Host adds cards to his discard pile by hand.
	bobCardToHostDiscard := Action{Kind: ActToPile, Card: bobCard, Target: hostDiscard}
	if err := f.do("b", bobCardToHostDiscard, at(3)); !errors.Is(err, ErrForbidden) {
		t.Errorf("Bob's card to Host's discard pile: err = %v, want ErrForbidden", err)
	}
	// A player's own card goes to their discard pile by a Discard.
	if err := f.do("h", Action{Kind: ActToPile, Card: hostCard, Target: hostDiscard}, at(4)); !errors.Is(err, ErrInvalid) {
		t.Errorf("Host's card to Host's discard pile: err = %v, want ErrInvalid", err)
	}
	if n := len(f.g.Table.Piles[hostDiscard].Cards); n != 0 {
		t.Errorf("%s holds %d cards, want none", hostDiscard, n)
	}
}

func TestEncounterCardInPlayerDeckHidesItsFace(t *testing.T) {
	f := newDoFixture(t)
	dealt := f.dealtEncounterCard(t, 1)
	f.mustDo(t, "h", Action{Kind: ActToDeck, Card: dealt, Pile: hostDeck, Where: whereTop}, at(2))
	id := f.renamedID(t, dealt)

	for _, token := range []string{"h", "b", "nobody"} {
		checkNeverSeenAgain(t, f.g, token, id)
		if back := pileSeenBy(t, f.g, token, hostDeck).TopBack; back != pack.BackEncounter {
			t.Errorf("%s sees the top of %s with back %q, want %q", token, hostDeck, back, pack.BackEncounter)
		}
	}

	f.mustDo(t, "h", Action{Kind: ActDraw, N: 1}, at(3))

	for _, token := range []string{"b", "nobody"} {
		checkNeverSeenAgain(t, f.g, token, id)
	}
	if cv, ok := seenBy(f.g, "h", id); !ok || cv.Code == "" || cv.Zone != ZoneHand {
		t.Errorf("Host sees the card in his hand as %+v, want its face", cv)
	}
	if back := pileSeenBy(t, f.g, "b", hostDeck).TopBack; back != pack.BackPlayer {
		t.Errorf("Bob sees the top of %s with back %q, want %q", hostDeck, back, pack.BackPlayer)
	}
}

func TestOtherPlayerCannotAddEncounterCardToHostsCards(t *testing.T) {
	tests := []struct {
		name   string
		action func(card string) Action
	}{
		{"toDeck into Host's deck", func(card string) Action {
			return Action{Kind: ActToDeck, Card: card, Pile: hostDeck, Where: whereTop}
		}},
		{"toPile onto Host's discard pile", func(card string) Action {
			return Action{Kind: ActToPile, Card: card, Target: hostDiscard}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newDoFixture(t)
			dealt := f.dealtEncounterCard(t, 1)

			err := f.do("b", tt.action(dealt), at(2))

			if !errors.Is(err, ErrForbidden) {
				t.Errorf("err = %v, want ErrForbidden", err)
			}
			if c := f.g.Table.Cards[dealt]; c.Zone != ZoneTable {
				t.Errorf("card = %+v, want still on the table", c)
			}
		})
	}
}

func TestGroupMixingEncounterAndPlayerCards(t *testing.T) {
	t.Run("toDeck from the table", func(t *testing.T) {
		f := newDoFixture(t)
		played := f.playCards(t, "h", "p0", 1)[0]
		dealt := f.dealtEncounterCard(t, 2)
		deckSize := len(f.g.Table.Piles[hostDeck].Cards)

		f.mustDo(t, "h", group(
			Action{Kind: ActToDeck, Card: played, Pile: hostDeck, Where: whereTop},
			Action{Kind: ActToDeck, Card: dealt, Pile: hostDeck, Where: whereTop},
		), at(3))

		tb := f.g.Table
		if got := len(tb.Piles[hostDeck].Cards); got != deckSize+2 {
			t.Errorf("%s holds %d cards, want %d", hostDeck, got, deckSize+2)
		}
		checkEncounterCardIn(t, tb, f.renamedID(t, dealt), hostDeck)
		if c := tb.Cards[f.renamedID(t, played)]; c.Pile != hostDeck || c.Owner != 0 {
			t.Errorf("player card = %+v, want in %s", c, hostDeck)
		}
		checkIntegrity(t, tb)
		checkHistory(t, f.g)
		checkReplay(t, f)
	})

	t.Run("discard from hand", func(t *testing.T) {
		f := newDoFixture(t)
		encounter := f.encounterCardInHand(t, 1)
		player := topCards(f.g.Table.Piles[hostDeck], 1)[0]
		f.mustDo(t, "h", Action{Kind: ActDraw, N: 1}, at(4))

		f.mustDo(t, "h", group(
			Action{Kind: ActDiscard, Card: encounter},
			Action{Kind: ActDiscard, Card: player},
		), at(5))

		tb := f.g.Table
		checkEncounterCardIn(t, tb, encounter, PileEncounterDiscard)
		if got := tb.Piles[hostDiscard].Cards; !slices.Equal(got, []string{player}) {
			t.Errorf("%s = %v, want [%s]", hostDiscard, got, player)
		}
		checkIntegrity(t, tb)
		checkHistory(t, f.g)
		checkReplay(t, f)
	})
}

// TestEncounterCardFromHandIntoAnotherDeckOfThePlayer moves an encounter
// card from the hand of seat 0 into the deck of seat 1, both held by Alex.
func TestEncounterCardFromHandIntoAnotherDeckOfThePlayer(t *testing.T) {
	f := multiDeckFixture(t)
	f.mustDoAs(t, "a", 0, Action{Kind: ActDeal, Area: "p0", X: 500, Y: 400}, at(1))
	dealt := f.lastEvent(t).Action.Cards[0]
	f.mustDoAs(t, "a", 0, Action{Kind: ActToDeck, Card: dealt, Pile: "deck:p0", Where: whereTop}, at(2))
	id := f.renamedID(t, dealt)
	f.mustDoAs(t, "a", 0, Action{Kind: ActDraw, N: 1}, at(3))
	checkInHand(t, f.g.Table, id, "p0")

	f.mustDoAs(t, "a", 0, Action{Kind: ActToDeck, Card: id, Pile: "deck:p1", Where: whereTop}, at(4))

	checkEncounterCardIn(t, f.g.Table, f.renamedID(t, id), "deck:p1")
	checkIntegrity(t, f.g.Table)
	checkHistory(t, f.g)
}

func TestEncounterCardToHandFromPlayerPiles(t *testing.T) {
	tests := []struct {
		name  string
		place func(t *testing.T, f *doFixture) string // puts an encounter card in p0's piles
	}{
		{"own discard pile", func(t *testing.T, f *doFixture) string {
			dealt := f.dealtEncounterCard(t, 1)
			f.mustDo(t, "h", Action{Kind: ActToPile, Card: dealt, Target: hostDiscard}, at(2))
			return dealt
		}},
		{"own deck, searched", func(t *testing.T, f *doFixture) string {
			dealt := f.dealtEncounterCard(t, 1)
			f.mustDo(t, "h", Action{Kind: ActToDeck, Card: dealt, Pile: hostDeck, Where: whereBottom}, at(2))
			id := f.renamedID(t, dealt)
			f.mustDo(t, "h", Action{Kind: ActSearch, Pile: hostDeck}, at(2))
			return id
		}},
		{"revealed on own deck", func(t *testing.T, f *doFixture) string {
			dealt := f.dealtEncounterCard(t, 1)
			f.mustDo(t, "h", Action{Kind: ActToDeck, Card: dealt, Pile: hostDeck, Where: whereTop}, at(2))
			return f.revealTop(t, "h", hostDeck, 2)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newDoFixture(t)
			id := tt.place(t, f)

			if err := f.do("b", Action{Kind: ActToHand, Card: id}, at(3)); err == nil {
				t.Error("Bob took the encounter card in Host's pile into a hand")
			}
			f.mustDo(t, "h", Action{Kind: ActToHand, Card: id}, at(4))

			checkInHand(t, f.g.Table, id, "p0")
			checkIntegrity(t, f.g.Table)
			checkHistory(t, f.g)
			checkReplay(t, f)
		})
	}
}

func TestEncounterCardGoesToNoHandFromTheTable(t *testing.T) {
	f := newDoFixture(t)
	dealt := f.dealtEncounterCard(t, 1)

	if err := f.do("h", Action{Kind: ActToHand, Card: dealt}, at(2)); !errors.Is(err, ErrForbidden) {
		t.Errorf("err = %v, want ErrForbidden", err)
	}
}

func TestTopBackOnlyForADeckWithNothingRevealed(t *testing.T) {
	f := newDoFixture(t)
	dealt := f.dealtEncounterCard(t, 1)
	f.mustDo(t, "h", Action{Kind: ActToDeck, Card: dealt, Pile: hostDeck, Where: whereTop}, at(2))
	if back := pileSeenBy(t, f.g, "b", hostDeck).TopBack; back != pack.BackEncounter {
		t.Fatalf("top back of %s = %q, want %q", hostDeck, back, pack.BackEncounter)
	}

	wantBacks := map[string]pack.Back{
		PileEncounter:        pack.BackEncounter,
		"deck:p1":            pack.BackPlayer,
		PileEncounterDiscard: "",
		hostDiscard:          "",
	}
	for id, want := range wantBacks {
		if back := pileSeenBy(t, f.g, "b", id).TopBack; back != want {
			t.Errorf("top back of %s = %q, want %q", id, back, want)
		}
	}

	// The card under a revealed card shows no back.
	f.revealTop(t, "h", hostDeck, 3)
	for _, token := range []string{"h", "b"} {
		if back := pileSeenBy(t, f.g, token, hostDeck).TopBack; back != "" {
			t.Errorf("%s sees the top back of %s under a revealed card as %q, want none", token, hostDeck, back)
		}
	}
}

// TestEncounterCardFromPublicPlaceToHandThenFaceDownGetsNewID takes an
// encounter card everybody saw in Host's discard pile into his hand, then
// plays it face down: it lands under a new id, so that nobody can tell which
// card it is.
func TestEncounterCardFromPublicPlaceToHandThenFaceDownGetsNewID(t *testing.T) {
	tests := []struct {
		name   string
		target bool // tucked under the villain
	}{
		{"onto the table", false},
		{"under a card", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newDoFixture(t)
			dealt := f.dealtEncounterCard(t, 1)
			f.mustDo(t, "h", Action{Kind: ActToPile, Card: dealt, Target: hostDiscard}, at(2))
			f.mustDo(t, "h", Action{Kind: ActToHand, Card: dealt}, at(3))
			if f.renamedID(t, dealt) != dealt {
				t.Fatalf("card %s got a new id on its way to the hand", dealt)
			}
			play := Action{Kind: ActPlay, Card: dealt, X: 600, Y: 400}
			if tt.target {
				play.Target = f.villain()
			}

			f.mustDo(t, "h", play, at(4))

			tb := f.g.Table
			id := f.renamedID(t, dealt)
			if _, ok := tb.Cards[dealt]; ok || id == dealt {
				t.Fatalf("card %s keeps its id face down on the table", dealt)
			}
			c := tb.Cards[id]
			if c == nil || c.Zone != ZoneTable || !c.FaceDown {
				t.Fatalf("card = %+v, want face down on the table", c)
			}
			if tt.target && tb.mainCard(c).ID != f.villain() {
				t.Errorf("card %s is tucked into the stack of %s, want %s", id, tb.mainCard(c).ID, f.villain())
			}
			for _, token := range []string{"h", "b"} {
				checkNeverSeenAgain(t, f.g, token, dealt)
			}

			f.mustDo(t, "h", Action{Kind: ActUndo}, at(5))
			checkInHand(t, f.g.Table, dealt, "p0")
			checkIntegrity(t, f.g.Table)
			checkHistory(t, f.g)
			checkReplay(t, f)
		})
	}
}

// TestTopBackOfScenarioDeck shows the real back of a scenario deck's top
// card, such as the villains of the Sinister Six's "Set-aside villains" deck.
func TestTopBackOfScenarioDeck(t *testing.T) {
	f := scenarioFixture(t)
	tb := f.g.Table
	for _, id := range tb.Piles["sdeck:x"].Cards {
		tb.Cards[id].Back = pack.BackVillain
	}
	tb.Piles["sdeck:e"] = &Pile{ID: "sdeck:e", Kind: KindScenarioDeck, Owner: NoOwner, Cards: []string{}}
	f.g.History = newHistory(testSeed, tb, testNow)

	if back := pileSeenBy(t, f.g, "b", "sdeck:x").TopBack; back != pack.BackVillain {
		t.Errorf("top back of sdeck:x = %q, want %q", back, pack.BackVillain)
	}
	if back := pileSeenBy(t, f.g, "b", "sdeck:e").TopBack; back != "" {
		t.Errorf("top back of an empty scenario deck = %q, want none", back)
	}

	f.revealTop(t, "h", "sdeck:x", 1)

	if back := pileSeenBy(t, f.g, "b", "sdeck:x").TopBack; back != "" {
		t.Errorf("top back of sdeck:x under a revealed card = %q, want none", back)
	}
}
