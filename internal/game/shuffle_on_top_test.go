package game

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/alexandreroman/intothefray/internal/pack"
	"github.com/alexandreroman/intothefray/packs/packstest"
)

// shuffleOnTop returns the action that shuffles the cards of a set-aside pile
// and puts them on top of the encounter deck.
func shuffleOnTop(pile string) Action {
	return Action{Kind: ActShuffleIn, Pile: pile, Where: whereTop}
}

// TestShuffleModularSetOnTop shuffles one set-aside modular set on top of the
// encounter deck: the cards below keep their order and their ids, the other
// sets stay aside, and nobody can follow the set's cards into the deck.
func TestShuffleModularSetOnTop(t *testing.T) {
	f := hoodGame(t, pack.Standard, hoodModulars, "standard", "")
	table := f.g.Table
	beastyBoys := modularAsideID("beasty_boys")
	below := slices.Clone(table.Piles[PileEncounter].Cards)
	seen := slices.Clone(table.Piles[beastyBoys].Cards)

	f.mustDo(t, "h", shuffleOnTop(beastyBoys), at(1))

	deck := table.Piles[PileEncounter].Cards
	if len(deck) != len(below)+len(seen) {
		t.Fatalf("the encounter deck holds %d cards, want %d", len(deck), len(below)+len(seen))
	}
	if got := deck[:len(below)]; !slices.Equal(got, below) {
		t.Errorf("cards below = %v, want them unchanged %v", got, below)
	}
	onTop := deck[len(below):]
	if got, want := codesOf(table, onTop), setCodes(t, f.cat, nil, "beasty_boys"); !slices.Equal(got, want) {
		t.Errorf("cards on top = %v, want the whole set %v", got, want)
	}
	if got := table.Piles[beastyBoys].Cards; len(got) != 0 {
		t.Errorf("pile %s = %v, want it empty", beastyBoys, got)
	}
	if got := encounterCodesOf(t, f.cat, table, hoodModulars[1:]...); len(got) != 0 {
		t.Errorf("the encounter deck holds the other modular cards %v, want none", got)
	}

	want := "shuffled the set-aside Beasty Boys cards on top of the encounter deck"
	if got := f.lastLog().Text; got != want {
		t.Errorf("log = %q, want %q", got, want)
	}
	view := viewJSON(t, f.g, "h")
	for _, id := range slices.Concat(seen, onTop) {
		if strings.Contains(view, id) {
			t.Errorf("the view shows the id %s of a card shuffled on top", id)
		}
	}
	for _, id := range seen {
		if _, ok := table.Cards[id]; ok {
			t.Errorf("card %s keeps the id everybody saw", id)
		}
	}
	checkIntegrity(t, table)
	checkHistory(t, f.g)
	checkReplay(t, f)
}

// TestUndoSkipsShuffleOnTop checks that a shuffle on top of the deck is never
// undone, like any other shuffle.
func TestUndoSkipsShuffleOnTop(t *testing.T) {
	f := hoodGame(t, pack.Standard, hoodModulars, "standard", "")
	f.mustDo(t, "h", shuffleOnTop(modularAsideID("beasty_boys")), at(1))
	after := mustJSON(t, f.g.Table)

	if err := f.do("h", Action{Kind: ActUndo}, at(2)); !errors.Is(err, ErrInvalid) {
		t.Errorf("undo = %v, want nothing to undo", err)
	}
	if got := mustJSON(t, f.g.Table); got != after {
		t.Error("the refused undo changed the table")
	}
}

// TestOlderUndoKeepsShuffleOnTop undoes a discard from the encounter deck made
// before a shuffle on top of it: the discarded card goes back under the cards
// shuffled on top, which keep their order.
func TestOlderUndoKeepsShuffleOnTop(t *testing.T) {
	f := hoodGame(t, pack.Standard, hoodModulars, "standard", "")
	table := f.g.Table
	below := slices.Clone(table.Piles[PileEncounter].Cards)
	f.mustDo(t, "h", Action{Kind: ActDiscardTop, Pile: PileEncounter, N: 1}, at(1))
	f.mustDo(t, "h", shuffleOnTop(modularAsideID("beasty_boys")), at(2))
	onTop := slices.Clone(table.Piles[PileEncounter].Cards[len(below)-1:])

	f.mustDo(t, "h", Action{Kind: ActUndo}, at(3))

	if got, want := f.g.Table.Piles[PileEncounter].Cards, slices.Concat(below, onTop); !slices.Equal(got, want) {
		t.Errorf("the encounter deck = %v, want %v", got, want)
	}
	checkIntegrity(t, f.g.Table)
	checkHistory(t, f.g)
	checkReplay(t, f)
}

// TestShuffleOnTopCoversTheRevealedCard shuffles a set on top of the encounter
// deck while its top card is revealed: that card goes back under the set, face
// down, under a new id.
func TestShuffleOnTopCoversTheRevealedCard(t *testing.T) {
	f := hoodGame(t, pack.Standard, hoodModulars, "standard", "")
	revealed := f.revealTop(t, "h", "", 1)
	want := slices.Clone(f.g.Table.Piles[PileEncounter].Cards)

	f.mustDo(t, "h", shuffleOnTop(modularAsideID("beasty_boys")), at(2))

	renamed := f.renamedID(t, revealed)
	if renamed == revealed {
		t.Errorf("the revealed card keeps its id %s", revealed)
	}
	want = append(want, renamed)
	if got := f.g.Table.Piles[PileEncounter].Cards[:len(want)]; !slices.Equal(got, want) {
		t.Errorf("cards below = %v, want %v", got, want)
	}
	checkNeverSeenAgain(t, f.g, "h", revealed)
	checkIntegrity(t, f.g.Table)
	checkHistory(t, f.g)
	checkReplay(t, f)
}

// hoodForTwo returns a started game of The Hood for two Spider-Man players,
// "h" (Host) and "b" (Bob).
func hoodForTwo(t *testing.T) *doFixture {
	t.Helper()
	cfg := LobbyConfig{
		Scenario:   "the_hood",
		Difficulty: pack.Standard,
		Standard:   "standard",
		Modulars:   slices.Clone(hoodModulars),
	}
	deck := spiderManDeck(t, packstest.Catalog(t))
	return startedWith(t, cfg, deck, deck)
}

// TestUndoUnderAShuffleOnTopKeepsItsOrder has Host undo an action on the top
// encounter card made before Bob shuffled a set on top of it, revealed the new
// top card and played it. The undo changes whether a card lies revealed on the
// deck as Bob shuffles, so whether the shuffle covers it: the set keeps its
// order and its ids all the same, and Bob's later actions stay.
func TestUndoUnderAShuffleOnTopKeepsItsOrder(t *testing.T) {
	tests := []struct {
		name string
		// after are Host's actions on the card they revealed; the last action, or
		// the reveal without any, is undone.
		after   func(revealed string) []Action
		covered bool // whether the shuffle covers the revealed card once the undo is done
	}{
		{"reveal undone", func(string) []Action { return nil }, false},
		{"discard of the revealed card undone", func(revealed string) []Action {
			return []Action{{Kind: ActDiscard, Card: revealed}}
		}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := hoodForTwo(t)
			beastyBoys := modularAsideID("beasty_boys")
			setSize := len(f.g.Table.Piles[beastyBoys].Cards)
			below := slices.Clone(f.g.Table.Piles[PileEncounter].Cards)
			revealed := f.revealTop(t, "h", "", 1)
			for _, a := range tt.after(revealed) {
				f.mustDo(t, "h", a, at(2))
			}
			f.mustDo(t, "b", shuffleOnTop(beastyBoys), at(3))
			onTop := topOf(f.g.Table.Piles[PileEncounter].Cards, setSize)
			played := f.revealTop(t, "b", "", 4)
			f.mustDo(t, "b", Action{Kind: ActPlay, Card: played, X: 600, Y: 400}, at(5))

			f.mustDo(t, "h", Action{Kind: ActUndo}, at(6))

			checkNoneDropped(t, f.g)
			if c, ok := f.g.Table.Cards[played]; !ok || c.Zone != ZoneTable || c.OnPile != "" {
				t.Errorf("card %s = %+v, want it still played by Bob", played, c)
			}
			deck := f.g.Table.Piles[PileEncounter].Cards
			if got, want := topOf(deck, setSize-1), onTop[1:]; !slices.Equal(got, want) {
				t.Errorf("cards on top = %v, want them unchanged %v", got, want)
			}
			if got, want := len(deck), len(below)+setSize-1; got != want {
				t.Fatalf("the encounter deck holds %d cards, want %d", got, want)
			}
			if got, last := deck[:len(below)-1], len(below)-1; !slices.Equal(got, below[:last]) {
				t.Errorf("cards below = %v, want %v", got, below[:last])
			}
			if got := deck[len(below)-1]; (got != revealed) != tt.covered {
				t.Errorf("card under the set = %s, was %s; want a new id: %t", got, revealed, tt.covered)
			}
			for _, token := range []string{"h", "b"} {
				view := viewJSON(t, f.g, token)
				for _, id := range onTop[1:] {
					if strings.Contains(view, id) {
						t.Errorf("%s sees the id %s of a card hidden in the deck", token, id)
					}
				}
			}
			checkIntegrity(t, f.g.Table)
			checkHistory(t, f.g)
			checkReplay(t, f)
		})
	}
}

// TestUndoThatChangesTheSetShufflesItOnTopAgain has Host undo taking a card out
// of the set Bob shuffled on top since: the whole set is shuffled again.
func TestUndoThatChangesTheSetShufflesItOnTopAgain(t *testing.T) {
	f := hoodForTwo(t)
	beastyBoys := modularAsideID("beasty_boys")
	set := slices.Clone(f.g.Table.Piles[beastyBoys].Cards)
	below := slices.Clone(f.g.Table.Piles[PileEncounter].Cards)
	f.mustDo(t, "h", Action{Kind: ActToPile, Card: set[0], Target: PileVictory}, at(1))
	f.mustDo(t, "b", shuffleOnTop(beastyBoys), at(2))

	f.mustDo(t, "h", Action{Kind: ActUndo}, at(3))

	checkNoneDropped(t, f.g)
	deck := f.g.Table.Piles[PileEncounter].Cards
	if got, want := len(deck), len(below)+len(set); got != want {
		t.Fatalf("the encounter deck holds %d cards, want %d", got, want)
	}
	if got := deck[:len(below)]; !slices.Equal(got, below) {
		t.Errorf("cards below = %v, want them unchanged %v", got, below)
	}
	if slices.Contains(deck, set[0]) {
		t.Errorf("card %s keeps the id everybody saw", set[0])
	}
	checkIntegrity(t, f.g.Table)
	checkHistory(t, f.g)
	checkReplay(t, f)
}

// TestShuffleOnTopRenamesTheCardTuckedUnderTheRevealedCard shuffles a card on
// top of a scenario deck whose revealed card holds another card of that deck:
// the tucked card drops to the bottom of the deck under a new id.
func TestShuffleOnTopRenamesTheCardTuckedUnderTheRevealedCard(t *testing.T) {
	f := scenarioFixture(t)
	table := f.g.Table
	table.Piles["sdeck:x"].Discard = "" // its tucked cards go to its bottom
	aside := table.Piles[PileScenarioAside]
	table.Cards["a1"] = &Card{
		ID: "a1", Code: table.Cards["x1"].Code, Owner: NoOwner, Home: "sdeck:x", Zone: ZonePile, Pile: aside.ID,
	}
	aside.Cards = append(aside.Cards, "a1")
	f.mustDo(t, "h", Action{Kind: ActPlay, Pile: "sdeck:x", X: 600, Y: 400}, at(1))
	f.mustDo(t, "h", Action{Kind: ActReveal, Pile: "sdeck:x"}, at(2))
	f.mustDo(t, "h", Action{Kind: ActAttach, Card: "x2", Target: "x1"}, at(3))

	a := shuffleOnTop(PileScenarioAside)
	a.Target = "sdeck:x"
	f.mustDo(t, "h", a, at(4))

	want := []string{f.renamedID(t, "x2"), f.renamedID(t, "x1"), f.renamedID(t, "a1")}
	if got := table.Piles["sdeck:x"].Cards; !slices.Equal(got, want) {
		t.Errorf("sdeck:x = %v, want %v", got, want)
	}
	for _, id := range []string{"x1", "x2", "a1"} {
		if f.renamedID(t, id) == id {
			t.Errorf("card %s keeps the id everybody saw", id)
		}
	}
	checkIntegrity(t, table)
}

// TestApplyShuffleOnTop puts on top only the set-aside cards at home in the
// encounter deck, in the recorded order, and refuses any other order.
func TestApplyShuffleOnTop(t *testing.T) {
	table := newTestTable()
	// c7 is an encounter card, c4 a player card, which stays aside.
	mustApply(t, table, Action{Kind: ActToPile, Card: "c7", Target: PileScenarioAside})
	mustApply(t, table, Action{Kind: ActToPile, Card: "c4", Target: PileScenarioAside})

	bad := shuffleTo(shuffleOnTop(PileScenarioAside), "c7", "c4")
	if err := apply(table, bad); !errors.Is(err, ErrInvalid) {
		t.Errorf("player card on top: err = %v, want ErrInvalid", err)
	}
	unknown := shuffleTo(Action{Kind: ActShuffleIn, Pile: PileScenarioAside, Where: whereBottom}, "c7")
	if err := apply(table, unknown); !errors.Is(err, ErrInvalid) {
		t.Errorf("shuffled at the bottom: err = %v, want ErrInvalid", err)
	}

	mustApply(t, table, shuffleTo(shuffleOnTop(PileScenarioAside), "c7"))
	if got := table.Piles[PileEncounter].Cards; !slices.Equal(got, []string{"c8", "nc7"}) {
		t.Errorf("enc = %v, want [c8 nc7]", got)
	}
	if got := table.Piles[PileScenarioAside].Cards; !slices.Equal(got, []string{"c4"}) {
		t.Errorf("saside = %v, want [c4]", got)
	}
}
