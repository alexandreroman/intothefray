package game

import (
	"errors"
	"slices"
	"testing"

	"github.com/alexandreroman/intothefray/packs/packstest"
)

// revealTop reveals the top card of pile for token and returns its id.
func (f *doFixture) revealTop(t *testing.T, token, pile string, seconds int) string {
	t.Helper()
	deckID := pile
	if deckID == "" {
		deckID = PileEncounter
	}
	id := topCards(f.g.Table.Piles[deckID], 1)[0]
	f.mustDo(t, token, Action{Kind: ActReveal, Pile: pile}, at(seconds))
	return id
}

// checkRevealedOn fails unless card id lies face up on the table, revealed on
// pile at the pile's position, and is the only card revealed there.
func checkRevealedOn(t *testing.T, table *Table, id, pile string) {
	t.Helper()
	c, deck := table.Cards[id], table.Piles[pile]
	if c.Zone != ZoneTable || c.OnPile != pile || c.FaceDown || c.X != deck.X || c.Y != deck.Y {
		t.Errorf("%s = %+v, want it face up on the table, revealed on %s at (%d,%d)", id, c, pile, deck.X, deck.Y)
	}
	if slices.Contains(deck.Cards, id) {
		t.Errorf("%s is still in %s", id, pile)
	}
	for otherID, other := range table.Cards {
		if otherID != id && other.OnPile == pile {
			t.Errorf("%s is revealed on %s too, want %s alone", otherID, pile, id)
		}
	}
}

func TestRevealOwnDeck(t *testing.T) {
	f := newDoFixture(t)
	count := len(f.g.Table.Piles["deck:p0"].Cards)

	id := f.revealTop(t, "h", "deck:p0", 1)

	checkRevealedOn(t, f.g.Table, id, "deck:p0")
	if got := len(f.g.Table.Piles["deck:p0"].Cards); got != count-1 {
		t.Errorf("deck holds %d cards, want %d", got, count-1)
	}
	if got, want := f.lastLog().Text, "revealed "+f.nameOf(t, id)+" from their deck"; got != want {
		t.Errorf("line = %q, want %q", got, want)
	}
	// Everybody sees the revealed card.
	for _, token := range []string{"h", "b", "nobody"} {
		i := slices.IndexFunc(f.g.ViewFor(token).Table.Cards, func(c CardView) bool { return c.ID == id })
		if i < 0 || f.g.ViewFor(token).Table.Cards[i].Code == "" {
			t.Errorf("%s does not see the revealed card", token)
		}
	}
	checkIntegrity(t, f.g.Table)
	checkHistory(t, f.g)
	checkReplay(t, f)
}

func TestRevealFaceDownSideDeck(t *testing.T) {
	f := heroGame(t, heroDeck(t, packstest.Catalog(t), herculesIdentity, "Hercules"))
	labor := f.sideDeckLabeled(t, "Labor")

	id := f.revealTop(t, "h", labor, 1)

	checkRevealedOn(t, f.g.Table, id, labor)
	want := "revealed " + f.nameOf(t, id) + " from " + f.g.pileName(f.g.actorOf(0), labor)
	if got := f.lastLog().Text; got != want {
		t.Errorf("line = %q, want %q", got, want)
	}
	checkIntegrity(t, f.g.Table)
	checkHistory(t, f.g)
}

func TestRevealOfTheEncounterDeckNamesNoPile(t *testing.T) {
	f := newDoFixture(t)

	id := f.revealTop(t, "b", "", 1)

	checkRevealedOn(t, f.g.Table, id, PileEncounter)
	if got, want := f.lastLog().Text, "revealed "+f.nameOf(t, id); got != want {
		t.Errorf("line = %q, want %q", got, want)
	}
	if got := f.g.History.Events[len(f.g.History.Events)-1].Action.Pile; got != "" {
		t.Errorf("recorded pile = %q, want none, as stored reveals have", got)
	}
}

func TestRevealRefused(t *testing.T) {
	tests := []struct {
		name    string
		fixture func(t *testing.T) *doFixture
		// prepare acts before the refused reveal, and returns its pile.
		prepare func(t *testing.T, f *doFixture) string
		want    error
	}{
		{"another player's deck", newDoFixture, func(*testing.T, *doFixture) string {
			return "deck:p1"
		}, ErrForbidden},
		{"a side deck showing its top card", sideDeckFixture, func(*testing.T, *doFixture) string {
			return invocationDeck
		}, ErrInvalid},
		{"a discard pile", newDoFixture, func(t *testing.T, f *doFixture) string {
			f.mustDo(t, "h", Action{Kind: ActDiscardTop, Pile: "deck:p0", N: 1}, at(1))
			return "disc:p0"
		}, ErrInvalid},
		{"a deck with a card revealed on it", newDoFixture, func(t *testing.T, f *doFixture) string {
			f.revealTop(t, "h", "deck:p0", 1)
			return "deck:p0"
		}, ErrInvalid},
		{"an empty deck", newDoFixture, func(t *testing.T, f *doFixture) string {
			f.mustDo(t, "h", Action{Kind: ActDiscardTop, Pile: "deck:p0", N: len(f.g.Table.Piles["deck:p0"].Cards)}, at(1))
			return "deck:p0"
		}, ErrInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := tt.fixture(t)
			pile := tt.prepare(t, f)
			before := mustJSON(t, f.g)

			err := f.do("h", Action{Kind: ActReveal, Pile: pile}, at(5))

			if !errors.Is(err, tt.want) {
				t.Errorf("err = %v, want %v", err, tt.want)
			}
			if mustJSON(t, f.g) != before {
				t.Error("the refused reveal changed the game")
			}
		})
	}
}

func TestRevealTakesTheRecordedCardAnywhereInTheDeck(t *testing.T) {
	table := newTestTable()

	mustApply(t, table, Action{Kind: ActReveal, Pile: "deck:p0", Cards: []string{"c4"}})

	checkRevealedOn(t, table, "c4", "deck:p0")
	if got := table.Piles["deck:p0"].Cards; !slices.Equal(got, []string{"c5", "c6"}) {
		t.Errorf("deck = %v, want [c5 c6]", got)
	}
	checkIntegrity(t, table)
}

// TestRebuildKeepsTheRevealedDeckCard undoes Bob's older action: the rebuild
// replays Host's reveal, which reveals the same card again.
func TestRebuildKeepsTheRevealedDeckCard(t *testing.T) {
	f := newDoFixture(t)
	f.mustDo(t, "b", Action{Kind: ActExhaust, Card: f.villain()}, at(1))
	id := f.revealTop(t, "h", "deck:p0", 2)

	f.mustDo(t, "b", Action{Kind: ActUndo}, at(3))

	checkRevealedOn(t, f.g.Table, id, "deck:p0")
	checkIntegrity(t, f.g.Table)
	checkHistory(t, f.g)
	checkReplay(t, f)
}

// revealedDecks are the decks every deck action is checked on with a card
// revealed on it: a player's own deck, and the shared encounter deck.
var revealedDecks = []struct{ name, pile, reveal string }{
	{"deck", "deck:p0", "deck:p0"},
	{"encounter deck", PileEncounter, ""},
}

func TestDrawTakesTheRevealedCardFirst(t *testing.T) {
	for _, n := range []int{1, 3} {
		f := newDoFixture(t)
		id := f.revealTop(t, "h", "deck:p0", 1)
		top := topCards(f.g.Table.Piles["deck:p0"], n-1)
		hand := slices.Clone(f.g.Table.Hands["p0"])

		f.mustDo(t, "h", Action{Kind: ActDraw, N: n}, at(2))

		want := slices.Concat(hand, []string{id}, top)
		if got := f.g.Table.Hands["p0"]; !slices.Equal(got, want) {
			t.Errorf("draw %d: hand = %v, want %v", n, got, want)
		}
		if c := f.g.Table.Cards[id]; c.Zone != ZoneHand || c.OnPile != "" {
			t.Errorf("draw %d: revealed card = %+v, want it in the hand", n, c)
		}
		checkIntegrity(t, f.g.Table)
		checkHistory(t, f.g)
		checkReplay(t, f)
	}
}

func TestDrawFromASideDeckTakesTheRevealedCardFirst(t *testing.T) {
	f := heroGame(t, heroDeck(t, packstest.Catalog(t), herculesIdentity, "Hercules"))
	labor := f.sideDeckLabeled(t, "Labor")
	id := f.revealTop(t, "h", labor, 1)

	f.mustDo(t, "h", Action{Kind: ActDraw, N: 1, Pile: labor}, at(2))

	if got := f.g.Table.Hands["p0"]; len(got) == 0 || got[len(got)-1] != id {
		t.Errorf("hand = %v, want the revealed card %s last", got, id)
	}
	checkIntegrity(t, f.g.Table)
	checkHistory(t, f.g)
}

func TestTopCountsTakeTheRevealedCard(t *testing.T) {
	for _, kind := range []Kind{ActDraw, ActDiscardTop, ActAsideTop} {
		f := newDoFixture(t)
		f.revealTop(t, "h", "deck:p0", 1)
		all := len(f.g.Table.Piles["deck:p0"].Cards) + 1

		if err := f.do("h", Action{Kind: kind, Pile: "deck:p0", N: all + 1}, at(2)); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s of %d cards: err = %v, want ErrInvalid", kind, all+1, err)
		}
		f.mustDo(t, "h", Action{Kind: kind, Pile: "deck:p0", N: all}, at(3))

		if got := f.g.Table.Piles["deck:p0"].Cards; len(got) != 0 {
			t.Errorf("%s of %d cards: deck = %v, want it empty", kind, all, got)
		}
		if got := f.g.Table.revealedOn("deck:p0"); got != nil {
			t.Errorf("%s of %d cards: revealed = %v, want none", kind, all, got)
		}
	}
}

func TestDiscardTopTakesTheRevealedCardFirst(t *testing.T) {
	for _, deck := range revealedDecks {
		t.Run(deck.name, func(t *testing.T) {
			f := newDoFixture(t)
			id := f.revealTop(t, "h", deck.reveal, 1)
			top := topCards(f.g.Table.Piles[deck.pile], 1)[0]
			discardID := discardOf(f.g.Table.Piles[deck.pile])

			f.mustDo(t, "h", Action{Kind: ActDiscardTop, Pile: deck.pile, N: 2}, at(2))

			if got := f.g.Table.Piles[discardID].Cards; !slices.Equal(got, []string{id, top}) {
				t.Errorf("discard = %v, want [%s %s]", got, id, top)
			}
			checkIntegrity(t, f.g.Table)
			checkHistory(t, f.g)
			checkReplay(t, f)
		})
	}
}

func TestLookAndSearchShowTheRevealedCardOnTop(t *testing.T) {
	for _, deck := range revealedDecks {
		for _, kind := range []Kind{ActLook, ActSearch} {
			t.Run(deck.name+" "+string(kind), func(t *testing.T) {
				f := newDoFixture(t)
				id := f.revealTop(t, "h", deck.reveal, 1)
				below := topCards(f.g.Table.Piles[deck.pile], 2)

				f.mustDo(t, "h", Action{Kind: kind, Pile: deck.pile, N: 3}, at(2))

				private := f.g.ViewFor("h").Table.Private
				if private == nil || len(private.Cards) < 3 || !slices.Equal(private.Cards[:3], append([]string{id}, below...)) {
					t.Errorf("view = %+v, want %s on top of %v", private, id, below)
				}
				if kind == ActSearch && len(private.Cards) != len(f.g.Table.Piles[deck.pile].Cards)+1 {
					t.Errorf("search shows %d cards, want the whole deck and the revealed card", len(private.Cards))
				}
			})
		}
	}
}

// TestReorderOfTheTopPutsTheRevealedCardBack moves the revealed card second
// in a Top X: it goes back into its deck there, face down, and the reordered
// cards get new ids. The reorder is a tracked action: a line tells it, and an
// undo reveals the card again.
func TestReorderOfTheTopPutsTheRevealedCardBack(t *testing.T) {
	for _, deck := range revealedDecks {
		t.Run(deck.name, func(t *testing.T) {
			f := newDoFixture(t)
			id := f.revealTop(t, "h", deck.reveal, 1)
			next := topCards(f.g.Table.Piles[deck.pile], 1)[0]
			codes := []string{f.g.Table.Cards[next].Code, f.g.Table.Cards[id].Code}
			name := f.nameOf(t, id)
			f.mustDo(t, "h", Action{Kind: ActLook, Pile: deck.pile, N: 2}, at(2))

			f.mustDo(t, "h", Action{Kind: ActReorderTop, Pile: deck.pile, Cards: []string{next, id}}, at(3))

			top := topCards(f.g.Table.Piles[deck.pile], 2)
			for i, newID := range top {
				if newID == id || newID == next {
					t.Errorf("reordered card %s keeps its id", newID)
				}
				if got := f.g.Table.Cards[newID].Code; got != codes[i] {
					t.Errorf("card %d of the top = %s, want %s", i, got, codes[i])
				}
			}
			if got := f.g.Table.revealedOn(deck.pile); got != nil {
				t.Errorf("revealed = %v, want none", got)
			}
			// The viewer keeps looking at the reordered cards.
			if got := f.g.ViewFor("h").Table.Private.Cards; !slices.Equal(got, top) {
				t.Errorf("view = %v, want %v", got, top)
			}
			want := "put " + name + " back into " + f.g.pileName(f.g.actorOf(0), deck.pile)
			if got := f.lastLog().Text; got != want {
				t.Errorf("line = %q, want %q", got, want)
			}
			if got := f.lastLog().Cards; len(got) != 0 {
				t.Errorf("line follows cards %v into the deck, want none", got)
			}
			checkIntegrity(t, f.g.Table)
			checkHistory(t, f.g)
			checkReplay(t, f)

			f.mustDo(t, "h", Action{Kind: ActUndo}, at(4))

			checkRevealedOn(t, f.g.Table, id, deck.pile)
			if got := topCards(f.g.Table.Piles[deck.pile], 1)[0]; got != next {
				t.Errorf("top after undo = %s, want %s", got, next)
			}
			checkIntegrity(t, f.g.Table)
			checkHistory(t, f.g)
		})
	}
}

func TestReorderWithNoRevealedCardOnlyArranges(t *testing.T) {
	f := newDoFixture(t)
	top := topCards(f.g.Table.Piles["deck:p0"], 2)
	slices.Reverse(top)
	lines := len(f.g.Log)

	f.mustDo(t, "h", Action{Kind: ActReorderTop, Pile: "deck:p0", Cards: top}, at(1))

	if got := topCards(f.g.Table.Piles["deck:p0"], 2); !slices.Equal(got, top) {
		t.Errorf("top = %v, want %v, under the same ids", got, top)
	}
	if len(f.g.Log) != lines {
		t.Errorf("history lines = %d, want %d", len(f.g.Log), lines)
	}
	if e := f.g.History.Events[len(f.g.History.Events)-1]; e.Tracked || e.Action.Renames != nil {
		t.Errorf("reorder event = %+v, want an untracked one with no renames", e)
	}
}

func TestShuffleGathersTheRevealedCard(t *testing.T) {
	for _, deck := range revealedDecks {
		t.Run(deck.name, func(t *testing.T) {
			f := newDoFixture(t)
			id := f.revealTop(t, "h", deck.reveal, 1)
			count := len(f.g.Table.Piles[deck.pile].Cards) + 1

			f.mustDo(t, "h", Action{Kind: ActShuffle, Pile: deck.pile}, at(2))

			if got := len(f.g.Table.Piles[deck.pile].Cards); got != count {
				t.Errorf("deck holds %d cards, want %d", got, count)
			}
			if _, ok := f.g.Table.Cards[id]; ok {
				t.Errorf("revealed card %s keeps its id through the shuffle", id)
			}
			if got := f.g.Table.revealedOn(deck.pile); got != nil {
				t.Errorf("revealed = %v, want none", got)
			}
			checkIntegrity(t, f.g.Table)
			checkHistory(t, f.g)
			checkReplay(t, f)
		})
	}
}

func TestShuffleOnClosingASearchGathersTheRevealedCard(t *testing.T) {
	f := newDoFixture(t)
	f.revealTop(t, "h", "deck:p0", 1)
	count := len(f.g.Table.Piles["deck:p0"].Cards) + 1
	f.mustDo(t, "h", Action{Kind: ActSearch, Pile: "deck:p0"}, at(2))

	f.mustDo(t, "h", Action{Kind: ActCloseView, Where: whereShuffle}, at(3))

	if got := len(f.g.Table.Piles["deck:p0"].Cards); got != count {
		t.Errorf("deck holds %d cards, want %d", got, count)
	}
	checkIntegrity(t, f.g.Table)
	checkHistory(t, f.g)
}

// TestPlayOfTheDeckTopPlaysTheRevealedCard plays the top of a deck with a
// card revealed on it: that card, face up, as everybody saw it.
func TestPlayOfTheDeckTopPlaysTheRevealedCard(t *testing.T) {
	f := newDoFixture(t)
	id := f.revealTop(t, "h", "deck:p0", 1)
	count := len(f.g.Table.Piles["deck:p0"].Cards)

	f.mustDo(t, "h", Action{Kind: ActPlay, Pile: "deck:p0", X: 400, Y: 200}, at(2))

	if c := f.g.Table.Cards[id]; c.Zone != ZoneTable || c.OnPile != "" || c.FaceDown || c.X != 400 {
		t.Errorf("revealed card = %+v, want it played face up at (400,200)", c)
	}
	if got := len(f.g.Table.Piles["deck:p0"].Cards); got != count {
		t.Errorf("deck holds %d cards, want %d", got, count)
	}
	if got, want := f.lastLog().Text, "played "+f.nameOf(t, id); got != want {
		t.Errorf("line = %q, want %q", got, want)
	}
	checkIntegrity(t, f.g.Table)
	checkHistory(t, f.g)
	checkReplay(t, f)

	// The next play of the deck's top, hidden, lands face down.
	next := topCards(f.g.Table.Piles["deck:p0"], 1)[0]
	f.mustDo(t, "h", Action{Kind: ActPlay, Pile: "deck:p0", X: 600, Y: 200}, at(3))
	if c := f.g.Table.Cards[next]; !c.FaceDown {
		t.Errorf("next card = %+v, want it played face down", c)
	}
}

func TestPlayOutOfASearchTakesTheRevealedCard(t *testing.T) {
	for _, deck := range revealedDecks {
		t.Run(deck.name, func(t *testing.T) {
			f := newDoFixture(t)
			id := f.revealTop(t, "h", deck.reveal, 1)
			f.mustDo(t, "h", Action{Kind: ActSearch, Pile: deck.pile}, at(2))

			f.mustDo(t, "h", Action{Kind: ActPlay, Card: id, X: 400, Y: 200}, at(3))

			c := f.g.Table.Cards[id]
			if c.Zone != ZoneTable || c.OnPile != "" || c.FaceDown || c.X != 400 || c.Y != 200 {
				t.Errorf("revealed card = %+v, want it played face up at (400,200)", c)
			}
			if got, want := f.lastLog().Text, "played "+f.nameOf(t, id); got != want {
				t.Errorf("line = %q, want %q", got, want)
			}
			checkIntegrity(t, f.g.Table)
			checkHistory(t, f.g)
		})
	}
}

func TestPutOnTopOfTheDeckCoversTheRevealedCard(t *testing.T) {
	f := newDoFixture(t)
	f.mustDo(t, "h", Action{Kind: ActDraw, N: 1}, at(1))
	drawn := f.g.Table.Hands["p0"][len(f.g.Table.Hands["p0"])-1]
	id := f.revealTop(t, "h", "deck:p0", 2)

	f.mustDo(t, "h", Action{Kind: ActToDeck, Card: drawn, Where: whereTop}, at(3))

	// Back in the deck, face down, the revealed card goes by a new id: nobody
	// can follow it there.
	drawn, covered := f.renamedID(t, drawn), f.renamedID(t, id)
	if covered == id {
		t.Errorf("the covered card keeps its id %s", id)
	}
	if got := topCards(f.g.Table.Piles["deck:p0"], 2); !slices.Equal(got, []string{drawn, covered}) {
		t.Errorf("top = %v, want [%s %s]", got, drawn, covered)
	}
	for _, token := range []string{"h", "b"} {
		checkNeverSeenAgain(t, f.g, token, id)
	}
	checkIntegrity(t, f.g.Table)
	checkHistory(t, f.g)
	checkReplay(t, f)
}

// TestLookFollowsTheCoveredRevealedCard puts a card on top of a deck whose
// revealed card its owner is looking at: the look keeps the covered card,
// under its new id, and nobody sees its old id again.
func TestLookFollowsTheCoveredRevealedCard(t *testing.T) {
	f := newDoFixture(t)
	f.mustDo(t, "h", Action{Kind: ActDraw, N: 1}, at(1))
	drawn := f.lastInHand("p0")
	id := f.revealTop(t, "h", "deck:p0", 2)
	f.mustDo(t, "h", Action{Kind: ActLook, Pile: "deck:p0", N: 3}, at(3))
	looked := slices.Clone(f.g.ViewFor("h").Table.Private.Cards)

	f.mustDo(t, "h", Action{Kind: ActToDeck, Card: drawn, Where: whereTop}, at(4))

	covered := f.renamedID(t, id)
	want := append([]string{covered}, looked[1:]...)
	if got := f.g.ViewFor("h").Table.Private.Cards; !slices.Equal(got, want) {
		t.Errorf("look = %v, want %v", got, want)
	}
	for _, view := range f.g.Table.Views {
		if slices.Contains(view.Cards, id) {
			t.Errorf("view %+v still holds the old id %s", view, id)
		}
	}
	for _, token := range []string{"h", "b"} {
		checkNeverSeenAgain(t, f.g, token, id)
	}
	// Only the viewer learns the covered card's new id.
	checkNeverSeenAgain(t, f.g, "b", covered)
	checkIntegrity(t, f.g.Table)
	checkHistory(t, f.g)
	checkReplay(t, f)
}

// TestCoveringRenamesTheCardsTuckedUnderTheRevealedCard covers a revealed
// card with every deck action that puts it back into its deck: the Labor card
// tucked under it, never discarded, drops to the bottom of its own deck, out
// of sight, under a new id.
func TestCoveringRenamesTheCardsTuckedUnderTheRevealedCard(t *testing.T) {
	tests := []struct {
		name   string
		reveal string // the deck revealed on; "" for the encounter deck
		// action returns the deck action; drawn is a card of p0's deck in hand.
		action func(f *doFixture, drawn string) Action
	}{
		{"draw", "deck:p0", func(*doFixture, string) Action { return Action{Kind: ActDraw, N: 1} }},
		{"discard the top", "deck:p0", func(*doFixture, string) Action {
			return Action{Kind: ActDiscardTop, Pile: "deck:p0", N: 1}
		}},
		{"set the top aside", "deck:p0", func(*doFixture, string) Action {
			return Action{Kind: ActAsideTop, Pile: "deck:p0", N: 1}
		}},
		{"put on top", "deck:p0", func(_ *doFixture, drawn string) Action {
			return Action{Kind: ActToDeck, Card: drawn, Where: whereTop}
		}},
		{"shuffle into the deck", "deck:p0", func(_ *doFixture, drawn string) Action {
			return Action{Kind: ActToDeck, Card: drawn, Where: whereShuffle}
		}},
		{"reorder the top", "deck:p0", func(f *doFixture, _ string) Action {
			top := topOf(f.g.Table.deckCards(f.g.Table.Piles["deck:p0"]), 2)
			return Action{Kind: ActReorderTop, Pile: "deck:p0", Cards: []string{top[1], top[0]}}
		}},
		{"shuffle", "deck:p0", func(*doFixture, string) Action { return Action{Kind: ActShuffle, Pile: "deck:p0"} }},
		{"shuffle the discard back", "deck:p0", func(*doFixture, string) Action {
			return Action{Kind: ActShuffleBack, Pile: "disc:p0"}
		}},
		{"deal", "", func(*doFixture, string) Action { return Action{Kind: ActDeal, Area: "p0", X: 600, Y: 400} }},
		{"discard the encounter top", "", func(*doFixture, string) Action {
			return Action{Kind: ActDiscardTop, Pile: PileEncounter, N: 1}
		}},
		{"set the encounter top aside", "", func(*doFixture, string) Action {
			return Action{Kind: ActAsideTop, Pile: PileEncounter, N: 1}
		}},
		{"shuffle the encounter deck", "", func(*doFixture, string) Action {
			return Action{Kind: ActShuffle, Pile: PileEncounter}
		}},
		{"shuffle set-aside cards in", "", func(*doFixture, string) Action {
			return Action{Kind: ActShuffleIn, Pile: playerAsideID("p0")}
		}},
		{"shuffle set-aside cards on top", "", func(*doFixture, string) Action {
			return shuffleOnTop(playerAsideID("p0"))
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := heroGame(t, heroDeck(t, packstest.Catalog(t), herculesIdentity, "Hercules"))
			labor := f.sideDeckLabeled(t, "Labor")
			f.mustDo(t, "h", Action{Kind: ActDraw, N: 1}, at(1))
			drawn := f.lastInHand("p0")
			revealed := f.revealTop(t, "h", tt.reveal, 2)
			tucked := drawSide(t, f, "h", labor, 3)
			f.mustDo(t, "h", Action{Kind: ActPlay, Card: tucked, Target: revealed}, at(4))

			f.mustDo(t, "h", tt.action(f, drawn), at(5))

			renamed := f.renamedID(t, tucked)
			if renamed == tucked {
				t.Errorf("the tucked Labor card keeps its id %s", tucked)
			}
			if got := f.g.Table.Piles[labor].Cards[0]; got != renamed {
				t.Errorf("bottom of the Labor deck = %s, want the tucked card %s", got, renamed)
			}
			checkNeverSeenAgain(t, f.g, "h", tucked)
			checkIntegrity(t, f.g.Table)
			checkHistory(t, f.g)
			checkReplay(t, f)
		})
	}
}

func TestRevealedCardPutOnTopOfItsDeckGoesBackThere(t *testing.T) {
	f := newDoFixture(t)
	id := f.revealTop(t, "h", "deck:p0", 1)

	f.mustDo(t, "h", Action{Kind: ActToDeck, Card: id, Where: whereTop}, at(2))

	id = f.renamedID(t, id)
	if got := topCards(f.g.Table.Piles["deck:p0"], 1); !slices.Equal(got, []string{id}) {
		t.Errorf("top = %v, want [%s]", got, id)
	}
	checkIntegrity(t, f.g.Table)
	checkHistory(t, f.g)
}

func TestShuffleBackGathersTheRevealedCard(t *testing.T) {
	f := newDoFixture(t)
	f.mustDo(t, "h", Action{Kind: ActDiscardTop, Pile: "deck:p0", N: 2}, at(1))
	f.revealTop(t, "h", "deck:p0", 2)
	count := len(f.g.Table.Piles["deck:p0"].Cards) + 1 + 2

	f.mustDo(t, "h", Action{Kind: ActShuffleBack, Pile: "disc:p0"}, at(3))

	if got := len(f.g.Table.Piles["deck:p0"].Cards); got != count {
		t.Errorf("deck holds %d cards, want %d", got, count)
	}
	if got := f.g.Table.revealedOn("deck:p0"); got != nil {
		t.Errorf("revealed = %v, want none", got)
	}
	checkIntegrity(t, f.g.Table)
	checkHistory(t, f.g)
}

// singleFacedOnTop reorders the top of pile so that its top card has a single
// face, which a flip turns face down.
func (f *doFixture) singleFacedOnTop(t *testing.T, token, pile string, seconds int) {
	t.Helper()
	deck := f.g.Table.Piles[pile]
	top := topCards(deck, len(deck.Cards))
	for k, id := range top {
		if faceCount(f.g.Table.Cards[id]) != 1 {
			continue
		}
		if k > 0 {
			order := append([]string{id}, top[:k]...)
			f.mustDo(t, token, Action{Kind: ActReorderTop, Pile: pile, Cards: order}, at(seconds))
		}
		return
	}
	t.Fatalf("%s holds no single-faced card", pile)
}

// TestFlipFaceDownPutsTheRevealedCardBack flips a single-faced revealed card:
// it goes back on top of its deck, and an undo reveals it again.
func TestFlipFaceDownPutsTheRevealedCardBack(t *testing.T) {
	for _, deck := range revealedDecks {
		t.Run(deck.name, func(t *testing.T) {
			f := newDoFixture(t)
			f.singleFacedOnTop(t, "h", deck.pile, 1)
			id := f.revealTop(t, "h", deck.reveal, 2)
			count := len(f.g.Table.Piles[deck.pile].Cards)

			f.mustDo(t, "h", Action{Kind: ActFlip, Card: id}, at(30))

			// Back in its deck, the card goes by a new id.
			back := f.renamedID(t, id)
			c := f.g.Table.Cards[back]
			if back == id || c.Zone != ZonePile || c.Pile != deck.pile || c.OnPile != "" || c.FaceDown {
				t.Errorf("flipped card %s = %+v, want it back in %s under a new id", back, c, deck.pile)
			}
			pile := f.g.Table.Piles[deck.pile]
			if got := topCards(pile, 1)[0]; got != back || len(pile.Cards) != count+1 {
				t.Errorf("top of %s = %s, want %s on top of %d cards", deck.pile, got, back, count)
			}
			name := f.g.pileName(f.g.actorOf(0), deck.pile)
			if got, want := f.lastLog().Text, "put "+f.nameOf(t, back)+" back on top of "+name; got != want {
				t.Errorf("line = %q, want %q", got, want)
			}
			if got := f.lastLog().Cards; len(got) != 0 {
				t.Errorf("line follows cards %v into the deck, want none", got)
			}
			checkIntegrity(t, f.g.Table)
			checkHistory(t, f.g)
			checkReplay(t, f)

			f.mustDo(t, "h", Action{Kind: ActUndo}, at(31))

			checkRevealedOn(t, f.g.Table, id, deck.pile)
			checkIntegrity(t, f.g.Table)
			checkHistory(t, f.g)
		})
	}
}

func TestFlipToAnotherFaceKeepsTheCardRevealed(t *testing.T) {
	table := newTestTable()
	c7 := table.Cards["c7"]
	c7.OnPile, c7.Shapes = PileEncounter, []FaceShape{portraitShape, portraitShape}

	mustApply(t, table, Action{Kind: ActFlip, Card: "c7", Face: 1, FaceDown: new(false)})

	if c := table.Cards["c7"]; c.Zone != ZoneTable || c.OnPile != PileEncounter || c.Face != 1 || c.FaceDown {
		t.Errorf("c7 = %+v, want it revealed on its other face", c)
	}
	if got := table.Piles[PileEncounter].Cards; !slices.Equal(got, []string{"c8"}) {
		t.Errorf("enc = %v, want [c8]", got)
	}
}

func TestPlayOfARevealedCardKeepsItsFace(t *testing.T) {
	table := newTestTable()
	c7 := table.Cards["c7"]
	c7.OnPile, c7.Shapes = PileEncounter, []FaceShape{portraitShape, portraitShape}
	mustApply(t, table, Action{Kind: ActFlip, Card: "c7", Face: 1, FaceDown: new(false)})

	mustApply(t, table, Action{Kind: ActPlay, Card: "c7", X: 400, Y: 200})

	if c := table.Cards["c7"]; c.Zone != ZoneTable || c.OnPile != "" || c.Face != 1 || c.X != 400 || c.Y != 200 {
		t.Errorf("c7 = %+v, want it played at (400,200) on its other face", c)
	}
}

// TestPlayOfARevealedCardKeepsItsStack plays a card revealed on p0's deck,
// with a card tucked under it: like a moved card, it takes that card along.
func TestPlayOfARevealedCardKeepsItsStack(t *testing.T) {
	for _, tc := range []struct {
		name string
		// play plays the card id, revealed on p0's deck.
		play func(f *doFixture, id string) Action
		// main returns the main card of the stack the revealed card ends in.
		main func(f *doFixture, id string) string
	}{
		{"play", func(_ *doFixture, id string) Action {
			return Action{Kind: ActPlay, Card: id, X: 400, Y: 200}
		}, func(_ *doFixture, id string) string { return id }},
		{"play of the deck top", func(*doFixture, string) Action {
			return Action{Kind: ActPlay, Pile: "deck:p0", X: 400, Y: 200}
		}, func(_ *doFixture, id string) string { return id }},
		{"play under a card", func(f *doFixture, id string) Action {
			return Action{Kind: ActPlay, Card: id, Target: f.villain()}
		}, func(f *doFixture, _ string) string { return f.villain() }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newDoFixture(t)
			f.mustDo(t, "h", Action{Kind: ActDraw, N: 1}, at(1))
			tucked := f.lastInHand("p0")
			id := f.revealTop(t, "h", "deck:p0", 2)
			f.mustDo(t, "h", Action{Kind: ActPlay, Card: tucked, Target: id}, at(3))

			f.mustDo(t, "h", tc.play(f, id), at(4))

			table := f.g.Table
			if c := table.Cards[id]; c.Zone != ZoneTable || c.OnPile != "" {
				t.Errorf("revealed card = %+v, want it on the table, off its deck", c)
			}
			main := table.Cards[tc.main(f, id)]
			if !slices.Contains(table.carried(main), table.Cards[tucked]) {
				t.Errorf("tucked card = %+v, want it still in the stack of %s", table.Cards[tucked], main.ID)
			}
			checkIntegrity(t, table)
			checkHistory(t, f.g)
			checkReplay(t, f)
		})
	}
}

func TestFlipFaceDownOfACardOffItsDeckLeavesItOnTheTable(t *testing.T) {
	table := newTestTable()

	mustApply(t, table, Action{Kind: ActFlip, Card: "c7", FaceDown: new(true)})

	if c := table.Cards["c7"]; c.Zone != ZoneTable || !c.FaceDown {
		t.Errorf("c7 = %+v, want it face down on the table", c)
	}
}

// TestRevealedCardIsNotInPlay refuses to exhaust a card revealed on a deck,
// or to give it statuses or modifiers: it lies on its deck. Tokens are
// allowed (see TestRevealedCardTakesTokens).
func TestRevealedCardIsNotInPlay(t *testing.T) {
	for _, deck := range revealedDecks {
		for name, a := range map[string]Action{
			"exhaust":  {Kind: ActExhaust},
			"status":   {Kind: ActStatus, Name: "stunned", Delta: 1},
			"modifier": {Kind: ActModifier, Name: "atk", Delta: 1},
		} {
			t.Run(deck.name+" "+name, func(t *testing.T) {
				f := newDoFixture(t)
				a.Card = f.revealTop(t, "h", deck.reveal, 1)
				before := mustJSON(t, f.g)

				if err := f.do("h", a, at(2)); !errors.Is(err, ErrInvalid) {
					t.Errorf("err = %v, want ErrInvalid", err)
				}
				if mustJSON(t, f.g) != before {
					t.Error("the refused action changed the game")
				}
			})
		}
	}
}

// TestReadyAllLeavesTheRevealedCardOut readies the cards in play only: a
// card revealed on a deck is never exhausted.
func TestReadyAllLeavesTheRevealedCardOut(t *testing.T) {
	f := newDoFixture(t)
	f.mustDo(t, "h", Action{Kind: ActExhaust, Card: f.villain()}, at(1))
	id := f.revealTop(t, "h", "deck:p0", 2)

	f.mustDo(t, "h", Action{Kind: ActReadyAll}, at(3))

	if got := f.g.History.Events[len(f.g.History.Events)-1].Action.Cards; slices.Contains(got, id) {
		t.Errorf("readied %v, want the revealed card %s left out", got, id)
	}
	checkRevealedOn(t, f.g.Table, id, "deck:p0")
}

func TestApplyRefusesToMarkARevealedCard(t *testing.T) {
	table := newTestTable()
	table.Cards["c7"].OnPile = PileEncounter
	for _, a := range []Action{
		{Kind: ActExhaust, Card: "c7", Exhausted: new(true)},
		{Kind: ActStatus, Card: "c7", Name: "tough", Delta: 1},
		{Kind: ActModifier, Card: "c7", Name: "atk", Delta: 1},
		{Kind: ActReadyAll, Cards: []string{"c7"}},
	} {
		if err := apply(table, a); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: err = %v, want ErrInvalid", a.Kind, err)
		}
	}
}

func TestApplyGivesTokensToARevealedCard(t *testing.T) {
	table := newTestTable()
	table.Cards["c7"].OnPile = PileEncounter

	mustApply(t, table, Action{Kind: ActToken, Card: "c7", Name: "thr", Delta: 2})

	if c := table.Cards["c7"]; c.Tokens["thr"] != 2 || c.OnPile != PileEncounter {
		t.Errorf("c7 = %+v, want 2 threat on it, still revealed on %s", c, PileEncounter)
	}
}

// TestRevealedCardTakesTokens counts on a card revealed on a deck: it takes
// tokens where it lies, and everybody sees them.
func TestRevealedCardTakesTokens(t *testing.T) {
	for _, deck := range revealedDecks {
		t.Run(deck.name, func(t *testing.T) {
			f := newDoFixture(t)
			id := f.revealTop(t, "h", deck.reveal, 1)

			f.mustDo(t, "h", Action{Kind: ActToken, Card: id, Name: "gen", Delta: 2}, at(2))

			checkRevealedOn(t, f.g.Table, id, deck.pile)
			if got := f.g.Table.Cards[id].Tokens["gen"]; got != 2 {
				t.Errorf("counters = %d, want 2", got)
			}
			for _, token := range []string{"h", "b", "nobody"} {
				cards := f.g.ViewFor(token).Table.Cards
				i := slices.IndexFunc(cards, func(c CardView) bool { return c.ID == id })
				if i < 0 || cards[i].Tokens["gen"] != 2 {
					t.Errorf("%s does not see the counters on the revealed card", token)
				}
			}
			checkIntegrity(t, f.g.Table)
			checkHistory(t, f.g)
			checkReplay(t, f)
		})
	}
}

// revealWithCounters reveals the top card of p0's deck, a single-faced one
// that a flip turns face down, and gives it two generic counters. It returns
// its id.
func (f *doFixture) revealWithCounters(t *testing.T) string {
	t.Helper()
	f.singleFacedOnTop(t, "h", "deck:p0", 1)
	id := f.revealTop(t, "h", "deck:p0", 2)
	f.mustDo(t, "h", Action{Kind: ActToken, Card: id, Name: "gen", Delta: 2}, at(3))
	return id
}

// TestRevealedCardLosesItsTokensOffTheTable takes a card revealed on its deck,
// with tokens on it, back into the deck, into a hand or onto the discard
// pile: like any card leaving the table, it loses its tokens.
func TestRevealedCardLosesItsTokensOffTheTable(t *testing.T) {
	for _, tc := range []struct {
		name string
		// leave takes the card id, revealed on p0's deck, off the table.
		leave func(t *testing.T, f *doFixture, id string)
	}{
		{"shuffle", func(t *testing.T, f *doFixture, _ string) {
			f.mustDo(t, "h", Action{Kind: ActShuffle, Pile: "deck:p0"}, at(4))
		}},
		{"reorder of the top", func(t *testing.T, f *doFixture, id string) {
			next := topCards(f.g.Table.Piles["deck:p0"], 1)[0]
			f.mustDo(t, "h", Action{Kind: ActLook, Pile: "deck:p0", N: 2}, at(4))
			f.mustDo(t, "h", Action{Kind: ActReorderTop, Pile: "deck:p0", Cards: []string{next, id}}, at(5))
		}},
		{"flip face down", func(t *testing.T, f *doFixture, id string) {
			f.mustDo(t, "h", Action{Kind: ActFlip, Card: id}, at(4))
		}},
		{"put on top of its deck", func(t *testing.T, f *doFixture, id string) {
			f.mustDo(t, "h", Action{Kind: ActToDeck, Card: id, Where: whereTop}, at(4))
		}},
		{"draw", func(t *testing.T, f *doFixture, _ string) {
			f.mustDo(t, "h", Action{Kind: ActDraw, N: 1}, at(4))
		}},
		{"to hand", func(t *testing.T, f *doFixture, id string) {
			f.mustDo(t, "h", Action{Kind: ActToHand, Card: id}, at(4))
		}},
		{"discard of the top", func(t *testing.T, f *doFixture, _ string) {
			f.mustDo(t, "h", Action{Kind: ActDiscardTop, Pile: "deck:p0", N: 1}, at(4))
		}},
		{"discard", func(t *testing.T, f *doFixture, id string) {
			f.mustDo(t, "h", Action{Kind: ActDiscard, Card: id}, at(4))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newDoFixture(t)
			id := f.revealWithCounters(t)

			tc.leave(t, f, id)

			c := f.g.Table.Cards[f.renamedID(t, id)]
			if c.Zone == ZoneTable || c.Tokens != nil {
				t.Errorf("revealed card = %+v, want it off the table with no tokens", c)
			}
			checkIntegrity(t, f.g.Table)
			checkHistory(t, f.g)
			checkReplay(t, f)
		})
	}
}

// TestRevealedCardKeepsItsTokensOnTheTable moves or plays a card revealed on
// its deck, with tokens on it: it stays on the table, and keeps them.
func TestRevealedCardKeepsItsTokensOnTheTable(t *testing.T) {
	for _, tc := range []struct {
		name string
		// action takes the card id, revealed on p0's deck, off it.
		action func(f *doFixture, id string) Action
	}{
		{"move", func(_ *doFixture, id string) Action {
			return Action{Kind: ActMove, Card: id, X: 400, Y: 200}
		}},
		{"play", func(_ *doFixture, id string) Action {
			return Action{Kind: ActPlay, Card: id, X: 400, Y: 200}
		}},
		{"play of the deck top", func(*doFixture, string) Action {
			return Action{Kind: ActPlay, Pile: "deck:p0", X: 400, Y: 200}
		}},
		{"attach", func(f *doFixture, id string) Action {
			return Action{Kind: ActAttach, Card: id, Target: f.villain()}
		}},
		{"play under a card", func(f *doFixture, id string) Action {
			return Action{Kind: ActPlay, Card: id, Target: f.villain()}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newDoFixture(t)
			id := f.revealWithCounters(t)

			f.mustDo(t, "h", tc.action(f, id), at(4))

			c := f.g.Table.Cards[id]
			if c.Zone != ZoneTable || c.OnPile != "" || c.Tokens["gen"] != 2 {
				t.Errorf("revealed card = %+v, want it on the table, off its deck, with 2 counters", c)
			}
			checkIntegrity(t, f.g.Table)
			checkHistory(t, f.g)
			checkReplay(t, f)
		})
	}
}

// TestLaborSideDeckCountsOnItsRevealedCard counts the labors of Hercules on
// the card revealed on his Labor side deck, which keeps them once played.
func TestLaborSideDeckCountsOnItsRevealedCard(t *testing.T) {
	f := heroGame(t, heroDeck(t, packstest.Catalog(t), herculesIdentity, "Hercules"))
	labor := f.sideDeckLabeled(t, "Labor")
	id := f.revealTop(t, "h", labor, 1)

	f.mustDo(t, "h", Action{Kind: ActToken, Card: id, Name: "gen", Delta: 1}, at(2))
	f.mustDo(t, "h", Action{Kind: ActToken, Card: id, Name: "gen", Delta: 1}, at(3))

	checkRevealedOn(t, f.g.Table, id, labor)
	if got := f.g.Table.Cards[id].Tokens["gen"]; got != 2 {
		t.Errorf("counters on the revealed labor = %d, want 2", got)
	}

	f.mustDo(t, "h", Action{Kind: ActPlay, Card: id, X: 400, Y: 200}, at(4))

	if c := f.g.Table.Cards[id]; c.OnPile != "" || c.Tokens["gen"] != 2 {
		t.Errorf("played labor = %+v, want it in play with 2 counters", c)
	}
	checkIntegrity(t, f.g.Table)
	checkHistory(t, f.g)
}
