package game

import (
	"errors"
	"slices"
	"testing"

	"github.com/alexandreroman/intothefray/internal/pack"
	"github.com/alexandreroman/intothefray/packs/packstest"
)

// The tests in this file cover an encounter side deck, Elektra's Ninja deck:
// its cards are encounter cards owned by nobody, and only that side deck, its
// owner's, takes them back. They play elektraFixture unless they say
// otherwise.

const (
	elektraIdentity = "63001"
	// ninjaDeck is Elektra's Ninja deck, her only side deck, at p0.
	ninjaDeck = "side:p0:0"
)

// ninjaCodes are the codes of the Ninja deck's cards, two copies each.
var ninjaCodes = []string{"63002", "63002", "63003", "63003", "63004", "63004"}

// elektraFixture is a started Rhino game where Host plays Elektra (p0, with
// the Ninja deck) and Bob Spider-Man (p1).
func elektraFixture(t *testing.T) *doFixture {
	t.Helper()
	cat := packstest.Catalog(t)
	return heroGame(t, heroDeck(t, cat, elektraIdentity, "Elektra"), spiderManDeck(t, cat))
}

// playedNinjaCard plays the top card of the Ninja deck onto the table at
// (700, 400), face up when faceUp is set, and returns its id.
func (f *doFixture) playedNinjaCard(t *testing.T, faceUp bool, seconds int) string {
	t.Helper()
	id := topCards(f.g.Table.Piles[ninjaDeck], 1)[0]
	f.mustDo(t, "h", Action{Kind: ActPlay, Pile: ninjaDeck, X: 700, Y: 400, FaceUp: faceUp}, at(seconds))
	return id
}

// checkNinjaCard fails unless card id is a Ninja card owned by nobody,
// belonging to the Ninja deck, at home in home and lying in pile.
func checkNinjaCard(t *testing.T, tb *Table, id, home, pile string) {
	t.Helper()
	c, ok := tb.Cards[id]
	if !ok {
		t.Fatalf("no card %s", id)
	}
	if c.Owner != NoOwner || c.SideDeck != ninjaDeck || c.Home != home {
		t.Errorf("card %s has owner %d, side deck %q and home %q, want owner %d, side deck %s and home %s",
			id, c.Owner, c.SideDeck, c.Home, NoOwner, ninjaDeck, home)
	}
	if c.Zone != ZonePile || c.Pile != pile || !slices.Contains(tb.Piles[pile].Cards, id) {
		t.Errorf("card %s lies in zone %q, pile %q, want in pile %s", id, c.Zone, c.Pile, pile)
	}
}

func TestSetupEncounterSideDeck(t *testing.T) {
	f := elektraFixture(t)
	tb := f.g.Table

	ninja := tb.Piles[ninjaDeck]
	if ninja == nil || ninja.Kind != KindSideDeck || ninja.Owner != 0 || ninja.Label != "Ninja" ||
		ninja.TopFaceUp || ninja.Back != pack.BackEncounter || ninja.Discard != PileEncounterDiscard {
		t.Fatalf("Ninja deck = %+v, want p0's face-down side deck with an encounter back, discarding to %s",
			ninja, PileEncounterDiscard)
	}
	if got := codesOf(tb, ninja.Cards); !slices.Equal(got, ninjaCodes) {
		t.Errorf("Ninja deck = %v, want %v", got, ninjaCodes)
	}
	for _, id := range ninja.Cards {
		checkNinjaCard(t, tb, id, ninjaDeck, ninjaDeck)
		if c := tb.Cards[id]; c.Back != pack.BackEncounter {
			t.Errorf("Ninja card %s has back %q, want %q", c.Code, c.Back, pack.BackEncounter)
		}
	}
	if _, ok := tb.Piles["sided:p0:0"]; ok {
		t.Error("the Ninja deck has a discard pile of its own")
	}
	deck := heroDeck(t, f.cat, elektraIdentity, "Elektra")
	if got, want := codesOf(tb, tb.Piles["deck:p0"].Cards), expectedDeckCodes(t, f.cat, deck); !slices.Equal(got, want) {
		t.Errorf("p0 deck = %v, want %v", got, want)
	}
	checkIntegrity(t, tb)
}

// TestEncounterSideDeckWithoutEncounterDiscard sets Elektra up in a scenario
// with its own encounter decks, which has no encounter discard pile: a Ninja
// card at home in the Ninja deck is discarded to the bottom of that deck.
func TestEncounterSideDeckWithoutEncounterDiscard(t *testing.T) {
	cat := packstest.Catalog(t)
	f := startedWith(t, DefaultConfig(cat, "wrecking_crew"), heroDeck(t, cat, elektraIdentity, "Elektra"))
	tb := f.g.Table
	if _, ok := tb.Piles[PileEncounterDiscard]; ok {
		t.Fatalf("the Wrecking Crew table has a %s pile", PileEncounterDiscard)
	}
	if got := tb.Piles[ninjaDeck].Discard; got != ninjaDeck {
		t.Fatalf("Ninja deck discards to %q, want its own bottom %s", got, ninjaDeck)
	}

	played := f.playedNinjaCard(t, true, 1)
	f.mustDo(t, "h", Action{Kind: ActDiscard, Card: played}, at(2))

	// Out of sight in the face-down deck, it goes by a new id.
	discarded := f.renamedID(t, played)
	checkNinjaCard(t, tb, discarded, ninjaDeck, ninjaDeck)
	if bottom := tb.Piles[ninjaDeck].Cards[0]; bottom != discarded {
		t.Errorf("bottom of the Ninja deck = %s, want the discarded %s", bottom, discarded)
	}
	checkIntegrity(t, tb)
	checkHistory(t, f.g)
}

// TestNinjaCardIntoEncounterDeckAndBack follows a Ninja card from the Ninja
// deck into the encounter deck, which becomes its home, and back into the
// Ninja deck, which only Elektra's player may use.
func TestNinjaCardIntoEncounterDeckAndBack(t *testing.T) {
	f := elektraFixture(t)
	tb := f.g.Table
	played := f.playedNinjaCard(t, false, 1)

	// Anyone may put an encounter card into the encounter deck.
	f.mustDo(t, "b", Action{Kind: ActToDeck, Card: played, Pile: PileEncounter, Where: whereTop}, at(2))
	inEncounter := f.renamedID(t, played)
	checkNinjaCard(t, tb, inEncounter, PileEncounter, PileEncounter)
	if back := pileSeenBy(t, f.g, "b", PileEncounter).TopBack; back != pack.BackEncounter {
		t.Errorf("top back of the encounter deck = %q, want %q", back, pack.BackEncounter)
	}

	// Revealed from the encounter deck, it is an encounter card: discarded,
	// it goes to the encounter discard pile.
	f.revealTop(t, "b", "", 3)
	f.mustDo(t, "b", Action{Kind: ActDiscard, Card: inEncounter}, at(4))
	checkNinjaCard(t, tb, inEncounter, PileEncounter, PileEncounterDiscard)

	// Only Elektra's player puts it back into her Ninja deck.
	for _, where := range []string{whereTop, whereBottom, whereShuffle} {
		toNinja := Action{Kind: ActToDeck, Card: inEncounter, Pile: ninjaDeck, Where: where}
		if err := f.do("b", toNinja, at(5)); !errors.Is(err, ErrForbidden) {
			t.Errorf("Bob's card into the Ninja deck (%s): err = %v, want ErrForbidden", where, err)
		}
	}
	f.mustDo(t, "h", Action{Kind: ActToDeck, Card: inEncounter, Pile: ninjaDeck, Where: whereTop}, at(6))
	back := f.renamedID(t, inEncounter)
	checkNinjaCard(t, tb, back, ninjaDeck, ninjaDeck)
	if n := len(tb.Piles[ninjaDeck].Cards); n != len(ninjaCodes) {
		t.Errorf("Ninja deck holds %d cards, want %d", n, len(ninjaCodes))
	}

	f.mustDo(t, "h", Action{Kind: ActUndo}, at(7))
	checkNinjaCard(t, f.g.Table, inEncounter, PileEncounter, PileEncounterDiscard)
	checkIntegrity(t, f.g.Table)
	checkHistory(t, f.g)
	checkReplay(t, f)
}

// TestNinjaCardDiscardedAtHomeGoesToEncounterDiscard discards Ninja cards
// at home in the Ninja deck: the encounter discard pile takes them, their
// owner's, as it takes the top cards discarded from the deck.
func TestNinjaCardDiscardedAtHomeGoesToEncounterDiscard(t *testing.T) {
	f := elektraFixture(t)
	tb := f.g.Table
	played := f.playedNinjaCard(t, true, 1)

	f.mustDo(t, "h", Action{Kind: ActDiscard, Card: played}, at(2))
	checkNinjaCard(t, tb, played, ninjaDeck, PileEncounterDiscard)

	top := topCards(tb.Piles[ninjaDeck], 1)[0]
	f.mustDo(t, "h", Action{Kind: ActDiscardTop, Pile: ninjaDeck, N: 1}, at(3))
	checkNinjaCard(t, tb, f.renamedID(t, top), ninjaDeck, PileEncounterDiscard)

	// Shuffled back, the encounter discard pile goes into the encounter deck,
	// which becomes the Ninja cards' home, as a shuffle into it by hand does.
	f.mustDo(t, "b", Action{Kind: ActShuffleBack, Pile: PileEncounterDiscard}, at(4))
	ninjaCards := 0
	for _, id := range tb.Piles[PileEncounter].Cards {
		if c := tb.Cards[id]; c.SideDeck == ninjaDeck {
			ninjaCards++
			checkNinjaCard(t, tb, id, PileEncounter, PileEncounter)
		}
	}
	if ninjaCards != 2 {
		t.Errorf("the encounter deck holds %d Ninja cards, want 2", ninjaCards)
	}
	checkIntegrity(t, tb)
	checkHistory(t, f.g)
	checkReplay(t, f)
}

// TestNinjaCardToElektrasHand takes a Ninja card revealed on the Ninja deck
// into Elektra's hand, as a draw from that deck puts it there.
func TestNinjaCardToElektrasHand(t *testing.T) {
	f := elektraFixture(t)
	revealed := f.revealTop(t, "h", ninjaDeck, 1)

	if err := f.do("b", Action{Kind: ActToHand, Card: revealed}, at(2)); !errors.Is(err, ErrForbidden) {
		t.Errorf("Bob takes the revealed Ninja card: err = %v, want ErrForbidden", err)
	}
	f.mustDo(t, "h", Action{Kind: ActToHand, Card: revealed}, at(3))

	checkInHand(t, f.g.Table, f.renamedID(t, revealed), "p0")
	checkIntegrity(t, f.g.Table)
}

func TestEncounterSideDeckRefusesOtherCards(t *testing.T) {
	f := elektraFixture(t)
	dealt := f.dealtEncounterCard(t, 1)
	own := topCards(f.g.Table.Piles["deck:p0"], 1)[0]
	f.mustDo(t, "h", Action{Kind: ActDraw, N: 1}, at(2))
	before := len(f.g.History.Events)

	for _, id := range []string{dealt, own} {
		err := f.do("h", Action{Kind: ActToDeck, Card: id, Pile: ninjaDeck, Where: whereTop}, at(3))
		if !errors.Is(err, ErrInvalid) {
			t.Errorf("card %s into the Ninja deck: err = %v, want ErrInvalid", id, err)
		}
	}
	if len(f.g.History.Events) != before {
		t.Errorf("a refused action was recorded")
	}
}

// TestNinjaCardViews keeps the Ninja deck's cards hidden: the deck shows its
// count and back only, and a Ninja card dealt face down from the encounter
// deck looks like any encounter card, with no home or side deck to tell it.
func TestNinjaCardViews(t *testing.T) {
	f := elektraFixture(t)
	for _, token := range []string{"h", "b", "nobody"} {
		pv := pileSeenBy(t, f.g, token, ninjaDeck)
		if pv.Count != len(ninjaCodes) || len(pv.Cards) != 0 || pv.Back != pack.BackEncounter || pv.Label != "Ninja" {
			t.Errorf("%s sees the Ninja deck as %+v, want its count, encounter back and label only", token, pv)
		}
	}

	played := f.playedNinjaCard(t, false, 1)
	f.mustDo(t, "h", Action{Kind: ActToDeck, Card: played, Pile: PileEncounter, Where: whereTop}, at(2))
	inEncounter := f.renamedID(t, played)
	f.mustDo(t, "h", Action{Kind: ActDeal, Area: "p0", X: 500, Y: 400}, at(3))
	dealt := f.lastEvent(t).Action.Cards[0]
	if dealt != inEncounter {
		t.Fatalf("dealt %s, want the Ninja card %s", dealt, inEncounter)
	}

	for _, token := range []string{"h", "b", "nobody"} {
		for _, cv := range f.g.ViewFor(token).Table.Cards {
			if cv.ID != dealt {
				continue
			}
			if cv.Code != "" || cv.Home != "" || cv.SideDeck != "" || cv.Back != pack.BackEncounter {
				t.Errorf("%s sees the dealt Ninja card as %+v, want a bare encounter back", token, cv)
			}
		}
	}
}

// TestNinjaCardShuffledBackHidesItsSideDeck discards a Ninja card at home in
// the Ninja deck, shuffles the encounter discard pile back into the encounter
// deck and deals the card face down: nobody sees its home or its side deck,
// which would tell a Ninja card from any encounter card.
func TestNinjaCardShuffledBackHidesItsSideDeck(t *testing.T) {
	f := elektraFixture(t)
	played := f.playedNinjaCard(t, true, 1)
	f.mustDo(t, "h", Action{Kind: ActDiscard, Card: played}, at(2))
	f.mustDo(t, "b", Action{Kind: ActShuffleBack, Pile: PileEncounterDiscard}, at(3))

	// Deal until the Ninja card comes up.
	dealt := ""
	for i := range len(f.g.Table.Piles[PileEncounter].Cards) {
		f.mustDo(t, "b", Action{Kind: ActDeal, Area: "p1", X: 500 + 10*i, Y: 400}, at(4+i))
		if id := f.lastEvent(t).Action.Cards[0]; f.g.Table.Cards[id].SideDeck == ninjaDeck {
			dealt = id
			break
		}
	}
	if dealt == "" {
		t.Fatal("no Ninja card was dealt")
	}

	for _, token := range []string{"h", "b", "nobody"} {
		for _, cv := range f.g.ViewFor(token).Table.Cards {
			if cv.ID == dealt && (cv.Code != "" || cv.Home != "" || cv.SideDeck != "") {
				t.Errorf("%s sees the dealt Ninja card as %+v, want a bare encounter back", token, cv)
			}
		}
	}
	checkIntegrity(t, f.g.Table)
}
