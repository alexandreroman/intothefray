package game

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/alexandreroman/intothefray/internal/pack"
)

// The tests in this file cover a toDeck that names the deck whose top card
// goes (Action.From) rather than the card: Elektra's player drags the top
// card of her Ninja deck onto the encounter deck. They play elektraFixture:
// Host ("h", p0) plays Elektra, Bob ("b", p1) Spider-Man.

// ninjaTopOnEncounter is the action that puts the top card of the Ninja deck
// on top of the encounter deck.
var ninjaTopOnEncounter = Action{Kind: ActToDeck, From: ninjaDeck, Pile: PileEncounter, Where: whereTop}

func TestDeckTopOnTopOfEncounterDeck(t *testing.T) {
	f := elektraFixture(t)
	tb := f.g.Table
	ninjaCount := len(tb.Piles[ninjaDeck].Cards)
	encounterCount := len(tb.Piles[PileEncounter].Cards)
	top := topCards(tb.Piles[ninjaDeck], 1)[0]

	f.mustDo(t, "h", ninjaTopOnEncounter, at(1))

	recorded := f.lastEvent(t).Action
	if recorded.Card != top || recorded.From != ninjaDeck {
		t.Errorf("recorded card %q from %q, want the Ninja deck's top card %s from %s",
			recorded.Card, recorded.From, top, ninjaDeck)
	}
	// Out of sight in the face-down encounter deck, it goes by a new id.
	moved := f.renamedID(t, top)
	if moved == top {
		t.Fatalf("card %s kept its id in the encounter deck", top)
	}
	checkNinjaCard(t, tb, moved, PileEncounter, PileEncounter)
	if got := topCards(tb.Piles[PileEncounter], 1)[0]; got != moved {
		t.Errorf("top of the encounter deck = %s, want %s", got, moved)
	}
	if got := len(tb.Piles[ninjaDeck].Cards); got != ninjaCount-1 {
		t.Errorf("Ninja deck holds %d cards, want %d", got, ninjaCount-1)
	}
	if got := len(tb.Piles[PileEncounter].Cards); got != encounterCount+1 {
		t.Errorf("encounter deck holds %d cards, want %d", got, encounterCount+1)
	}
	want := "put the top card of their Ninja deck on top of the encounter deck"
	if got := f.lastLog().Text; got != want {
		t.Errorf("line = %q, want %q", got, want)
	}
	checkIntegrity(t, tb)
	checkHistory(t, f.g)
	checkReplay(t, f)
}

// TestDeckTopOnEncounterDeckShowsNothing keeps the card hidden from
// everyone: no view lists it under either id, nor its code, and the
// encounter deck shows its encounter back only.
func TestDeckTopOnEncounterDeckShowsNothing(t *testing.T) {
	f := elektraFixture(t)
	top := topCards(f.g.Table.Piles[ninjaDeck], 1)[0]
	code := `"` + f.g.Table.Cards[top].Code + `"`

	f.mustDo(t, "h", ninjaTopOnEncounter, at(1))
	moved := f.renamedID(t, top)

	for _, token := range []string{"h", "b", "nobody"} {
		seen := viewJSON(t, f.g, token)
		for _, id := range []string{top, moved} {
			if strings.Contains(seen, `"`+id+`"`) {
				t.Errorf("%s sees the card %s", token, id)
			}
		}
		if strings.Contains(seen, code) {
			t.Errorf("%s sees the code %s", token, code)
		}
		pv := pileSeenBy(t, f.g, token, PileEncounter)
		if len(pv.Cards) != 0 || pv.TopBack != pack.BackEncounter {
			t.Errorf("%s sees the encounter deck as %+v, want no card and an encounter back", token, pv)
		}
	}
}

func TestDeckTopOnEncounterDeckUndone(t *testing.T) {
	f := elektraFixture(t)
	tb := f.g.Table
	ninja := slices.Clone(tb.Piles[ninjaDeck].Cards)
	encounter := slices.Clone(tb.Piles[PileEncounter].Cards)

	f.mustDo(t, "h", ninjaTopOnEncounter, at(1))
	f.mustDo(t, "h", Action{Kind: ActUndo}, at(2))

	tb = f.g.Table
	if got := tb.Piles[ninjaDeck].Cards; !slices.Equal(got, ninja) {
		t.Errorf("Ninja deck = %v, want %v back", got, ninja)
	}
	if got := tb.Piles[PileEncounter].Cards; !slices.Equal(got, encounter) {
		t.Errorf("encounter deck = %v, want %v back", got, encounter)
	}
	checkNinjaCard(t, tb, ninja[len(ninja)-1], ninjaDeck, ninjaDeck)
	checkIntegrity(t, tb)
	checkHistory(t, f.g)
	checkReplay(t, f)
}

// TestDeckTopOnEncounterDeckTakesTheRevealedCard puts the card revealed on
// the Ninja deck, its top card, on top of the encounter deck.
func TestDeckTopOnEncounterDeckTakesTheRevealedCard(t *testing.T) {
	f := elektraFixture(t)
	revealed := f.revealTop(t, "h", ninjaDeck, 1)

	f.mustDo(t, "h", ninjaTopOnEncounter, at(2))

	if got := f.lastEvent(t).Action.Card; got != revealed {
		t.Errorf("recorded card %s, want the revealed %s", got, revealed)
	}
	moved := f.renamedID(t, revealed)
	checkNinjaCard(t, f.g.Table, moved, PileEncounter, PileEncounter)
	if got := f.g.Table.revealedOn(ninjaDeck); len(got) != 0 {
		t.Errorf("%d cards still revealed on the Ninja deck", len(got))
	}
	checkIntegrity(t, f.g.Table)
	checkHistory(t, f.g)
	checkReplay(t, f)
}

// TestDeckTopOnEncounterDeckIsGeneric puts the top card of Elektra's own
// deck on top of the encounter deck, which takes a player's card from its
// owner: the card keeps its owner and home.
func TestDeckTopOnEncounterDeckIsGeneric(t *testing.T) {
	f := elektraFixture(t)
	top := topCards(f.g.Table.Piles[hostDeck], 1)[0]

	f.mustDo(t, "h", Action{Kind: ActToDeck, From: hostDeck, Pile: PileEncounter, Where: whereTop}, at(1))

	c := f.g.Table.Cards[f.renamedID(t, top)]
	if c.Pile != PileEncounter || c.Owner != 0 || c.Home != hostDeck {
		t.Errorf("card = %+v, want in %s, owned by p0, at home in %s", c, PileEncounter, hostDeck)
	}
	want := "put the top card of their deck on top of the encounter deck"
	if got := f.lastLog().Text; got != want {
		t.Errorf("line = %q, want %q", got, want)
	}
	checkIntegrity(t, f.g.Table)
	checkHistory(t, f.g)
	checkReplay(t, f)
}

func TestDeckTopToDeckRefusals(t *testing.T) {
	tests := []struct {
		name  string
		token string
		a     Action
		want  error
	}{
		{"another player's deck", "b", ninjaTopOnEncounter, ErrForbidden},
		{
			"into another player's deck", "h",
			Action{Kind: ActToDeck, From: ninjaDeck, Pile: "deck:p1", Where: whereTop},
			ErrForbidden,
		},
		{
			"from a pile that is no deck", "h",
			Action{Kind: ActToDeck, From: hostDiscard, Pile: PileEncounter, Where: whereTop},
			ErrInvalid,
		},
		{
			"from an unknown pile", "h",
			Action{Kind: ActToDeck, From: "side:p0:9", Pile: PileEncounter, Where: whereTop},
			ErrInvalid,
		},
		{
			"into a pile that is no deck", "h",
			Action{Kind: ActToDeck, From: ninjaDeck, Pile: PileEncounterDiscard, Where: whereTop},
			ErrInvalid,
		},
		{
			"into a deck that does not take the card", "h",
			Action{Kind: ActToDeck, From: hostDeck, Pile: ninjaDeck, Where: whereTop},
			ErrInvalid,
		},
		{
			"at the bottom of a deck", "h",
			Action{Kind: ActToDeck, From: ninjaDeck, Pile: PileEncounter, Where: whereBottom},
			ErrInvalid,
		},
		{
			"shuffled into a deck", "h",
			Action{Kind: ActToDeck, From: ninjaDeck, Pile: PileEncounter, Where: whereShuffle},
			ErrInvalid,
		},
		{
			"on top of its own deck", "h",
			Action{Kind: ActToDeck, From: ninjaDeck, Pile: ninjaDeck, Where: whereTop},
			ErrInvalid,
		},
		{
			"into its home, naming no deck", "h",
			Action{Kind: ActToDeck, From: ninjaDeck, Where: whereTop},
			ErrInvalid,
		},
		{
			"in a group", "h",
			Action{Kind: ActGroup, Actions: []Action{
				{Kind: ActToDeck, Card: "x", From: ninjaDeck, Pile: PileEncounter, Where: whereTop},
				{Kind: ActToDeck, Card: "y", From: ninjaDeck, Pile: PileEncounter, Where: whereTop},
			}},
			ErrInvalid,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := elektraFixture(t)
			before := len(f.g.History.Events)
			if err := f.do(tt.token, tt.a, at(1)); !errors.Is(err, tt.want) {
				t.Errorf("err = %v, want %v", err, tt.want)
			}
			if len(f.g.History.Events) != before {
				t.Error("a refused action was recorded")
			}
		})
	}
}

func TestDeckTopToDeckFromAnEmptyDeck(t *testing.T) {
	f := elektraFixture(t)
	for i := range len(f.g.Table.Piles[ninjaDeck].Cards) {
		f.mustDo(t, "h", ninjaTopOnEncounter, at(1+i))
	}

	if err := f.do("h", ninjaTopOnEncounter, at(20)); !errors.Is(err, ErrInvalid) {
		t.Errorf("err = %v, want ErrInvalid", err)
	}
}

// TestApplyDeckTopToDeckNeedsTheCardInItsDeck refuses to apply a toDeck
// whose card no longer lies in the deck it names: a rebuild drops it.
func TestApplyDeckTopToDeckNeedsTheCardInItsDeck(t *testing.T) {
	f := elektraFixture(t)
	elsewhere := topCards(f.g.Table.Piles[hostDeck], 1)[0]
	a := ninjaTopOnEncounter
	a.Card = elsewhere
	a.Renames = map[string]string{elsewhere: "cfresh234"}

	if err := apply(f.g.Table.clone(), a); !errors.Is(err, ErrInvalid) {
		t.Errorf("err = %v, want ErrInvalid", err)
	}
}

// TestRebuildDropsDeckTopToDeckWhoseCardLeftItsDeck replays the recorded
// toDeck on the table before it, where its card has left the Ninja deck for
// Elektra's hand: the rebuild drops the event rather than move the card from
// there, or take another one.
func TestRebuildDropsDeckTopToDeckWhoseCardLeftItsDeck(t *testing.T) {
	f := elektraFixture(t)
	before := f.g.Table.clone()
	f.mustDo(t, "h", ninjaTopOnEncounter, at(1))
	e := f.lastEvent(t)

	c := before.Cards[e.Action.Card]
	before.leave(c)
	before.addToHand("p0", c)
	replayEvent(before, &e, f.g.actorOf, newTestRNG())

	if !e.Dropped {
		t.Errorf("the event replayed as %+v, want it dropped", e.Action)
	}
	if !slices.Contains(before.Hands["p0"], c.ID) {
		t.Errorf("card %s left Elektra's hand", c.ID)
	}
}

func TestEncounterSideDeckView(t *testing.T) {
	f := elektraFixture(t)
	for _, token := range []string{"h", "b", "nobody"} {
		if !pileSeenBy(t, f.g, token, ninjaDeck).Encounter {
			t.Errorf("%s does not see the Ninja deck as a side deck of encounter cards", token)
		}
		if pileSeenBy(t, f.g, token, "deck:p1").Encounter {
			t.Errorf("%s sees Bob's deck as a side deck of encounter cards", token)
		}
	}
}
