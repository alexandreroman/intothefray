package game

import (
	"errors"
	"maps"
	"slices"
	"testing"

	"github.com/alexandreroman/intothefray/internal/pack"
)

// villainsDeck is the id of the scenario deck of deckStartCatalog's scenarios.
const villainsDeck = "sdeck:villains"

// deckStartCatalog returns a catalog of five scenarios. Four share a villain set
// whose two-faced villains make a scenario deck with its own discard pile:
// "mansion", whose Expert setup starts the deck on face 1 with its top card in
// play, "mansion_linked", the same with the main scheme stage laid out with the
// deck, "mansion_staged", the same with a deck that also lists the single-faced
// main scheme, which its stage takes, and "mansion_short", whose Expert setup
// puts more cards in play than the deck holds. The fifth, "required_in_play", is
// a classic scenario whose start puts in play a card of the encounter set it
// requires.
func deckStartCatalog(t *testing.T) *pack.Catalog {
	t.Helper()
	card := func(code, kind string, size pack.Size, qty int) pack.Card {
		return pack.Card{
			Code:     code,
			Faces:    []pack.Face{{Name: code, Type: kind, Size: size, Images: []string{code}}},
			Back:     pack.BackEncounter,
			Quantity: qty,
		}
	}
	villain := func(code string) pack.Card {
		c := card(code, "villain", pack.SizeStd, 1)
		back := pack.Face{Name: code + "B", Type: "villain", Size: pack.SizeStd, Images: []string{code + "b"}}
		c.Faces = append(c.Faces, back)
		return c
	}
	villainCodes := []string{"40002", "40003", "40004"}
	deck := pack.ScenarioDeck{Key: "villains", Label: "Villains", Cards: villainCodes, Discard: pack.DiscardOwn}
	schemeTop := map[string]pack.FaceRef{"scheme": {Card: "40001"}}
	mansion := func(id, stageDeck string, expertDecks map[string]pack.DeckStart) pack.Scenario {
		return pack.Scenario{
			ID: id, VillainSet: "vs_m",
			Piles: []pack.Pile{{Key: "scheme", Label: "Scheme", Cards: []string{"40001"}, Deck: stageDeck}},
			Decks: []pack.ScenarioDeck{deck},
			Start: map[pack.Difficulty]pack.Start{
				pack.Standard: {Top: schemeTop},
				pack.Expert:   {Top: schemeTop, Decks: expertDecks},
			},
		}
	}

	staged := mansion("mansion_staged", "", map[string]pack.DeckStart{"villains": {Face: 1, InPlay: 1}})
	stagedDeck := deck
	stagedDeck.Cards = append([]string{"40001"}, villainCodes...)
	staged.Decks = []pack.ScenarioDeck{stagedDeck}

	file := pack.PackFile{
		Code: "t",
		Name: "Test",
		Cards: []pack.Card{
			card("40001", "main_scheme", pack.SizeLand, 1),
			villain("40002"), villain("40003"), villain("40004"),
			card("40005", "minion", pack.SizeStd, 2),
			card("41001", "villain", pack.SizeStd, 1), card("41002", "main_scheme", pack.SizeLand, 1),
			card("41003", "minion", pack.SizeStd, 2),
			// A required set: a side scheme the scenario starts in play, and a treachery.
			card("42001", "side_scheme", pack.SizeLand, 1), card("42002", "treachery", pack.SizeStd, 2),
		},
		Sets: []pack.Set{
			{
				Code: "vs_m", Name: "Mansion", Kind: "villain",
				Cards: []string{"40001", "40002", "40003", "40004", "40005"},
			},
			{Code: "vs_r", Name: "Required", Kind: "villain", Cards: []string{"41001", "41002", "41003"}},
			{Code: "req_r", Name: "Zero", Kind: "modular", Cards: []string{"42001", "42002"}},
		},
		Scenarios: []pack.Scenario{
			mansion("mansion", "", map[string]pack.DeckStart{"villains": {Face: 1, InPlay: 1}}),
			mansion("mansion_linked", "villains", map[string]pack.DeckStart{"villains": {Face: 1, InPlay: 1}}),
			staged,
			mansion("mansion_short", "", map[string]pack.DeckStart{"villains": {Face: 1, InPlay: 4}}),
			{
				ID: "required_in_play", VillainSet: "vs_r", Sets: []string{"req_r"},
				Piles: []pack.Pile{
					{Key: "villain", Label: "Villain", Cards: []string{"41001"}},
					{Key: "scheme", Label: "Scheme", Cards: []string{"41002"}},
				},
				Start: map[pack.Difficulty]pack.Start{pack.Standard: {
					Top:    map[string]pack.FaceRef{"villain": {Card: "41001"}, "scheme": {Card: "41002"}},
					InPlay: []pack.FaceRef{{Card: "42001"}},
				}},
			},
		},
	}
	return oneFileCatalog(t, file)
}

// deckStartTable runs the setup of a deckStartCatalog scenario at the given
// difficulty on a table of one seat.
func deckStartTable(t *testing.T, id string, difficulty pack.Difficulty) *Table {
	t.Helper()
	b := &tableBuilder{cat: deckStartCatalog(t), rng: newTestRNG(), table: newEmptyTable(1)}
	scenario, err := b.setupScenario(LobbyConfig{Scenario: id, Difficulty: difficulty})
	if err != nil {
		t.Fatal(err)
	}
	if err := b.setupScenarioDecks(scenario); err != nil {
		t.Fatal(err)
	}
	return b.table
}

// villainsInPlay returns the table cards of the villains deck of the mansion
// scenarios.
func villainsInPlay(table *Table) []*Card {
	var cards []*Card
	for _, c := range table.Cards {
		if c.Zone == ZoneTable && slices.Contains([]string{"40002", "40003", "40004"}, c.Code) {
			cards = append(cards, c)
		}
	}
	return cards
}

// TestDeckStartPutsTopCardInPlay checks an Expert setup that starts the
// villains deck on face 1 with one card in play: the deck's top card lies on
// face 1 right after the deck and its discard pile, before the main scheme,
// whether the scheme's stage is laid out with the deck or not, and whether the
// deck lists the main scheme, which lacks face 1, or not; the deck holds the
// other two cards and records its face.
func TestDeckStartPutsTopCardInPlay(t *testing.T) {
	for _, id := range []string{"mansion", "mansion_linked", "mansion_staged"} {
		t.Run(id, func(t *testing.T) {
			standard := deckStartTable(t, id, pack.Standard)
			expert := deckStartTable(t, id, pack.Expert)

			deck := expert.Piles[villainsDeck]
			if deck.Face != 1 || len(deck.Cards) != 2 {
				t.Errorf("%s = %+v, want face 1 and 2 cards", villainsDeck, deck)
			}
			inPlay := villainsInPlay(expert)
			if len(inPlay) != 1 {
				t.Fatalf("%d cards of %s on the table, want 1", len(inPlay), villainsDeck)
			}
			// The classic discard pile ends at 242; the deck 292 to 300, its discard pile at 430, ending at 542; the
			// card in play 592 to 600, ending at 712; the main scheme inPlayGap past it, 752 to 760.
			c := inPlay[0]
			if c.Face != 1 || c.FaceDown || c.X != 600 || c.Y != 30 {
				t.Errorf("card in play = %+v, want face 1, face up at (600,30)", c)
			}
			if got := stageX(t, expert, "scheme"); got != 760 {
				t.Errorf("main scheme x = %d, want 760", got)
			}
			// The same seed shuffles the deck the same way at both difficulties: the card in play is the top card
			// of the Standard deck.
			if top := topCards(standard.Piles[villainsDeck], 1)[0]; c.ID != top {
				t.Errorf("card in play = %s, want the deck's top card %s", c.ID, top)
			}
			checkIntegrity(t, expert)
		})
	}
}

// TestDeckWithoutStartEntry checks the Standard setup, which gives the deck no
// start: face 0, every card in the deck, the main scheme right after the
// deck's discard pile.
func TestDeckWithoutStartEntry(t *testing.T) {
	table := deckStartTable(t, "mansion", pack.Standard)

	deck := table.Piles[villainsDeck]
	if deck.Face != 0 || len(deck.Cards) != 3 {
		t.Errorf("%s = %+v, want face 0 and 3 cards", villainsDeck, deck)
	}
	if got := villainsInPlay(table); len(got) != 0 {
		t.Errorf("%d cards of %s on the table, want none", len(got), villainsDeck)
	}
	if got := stageX(t, table, "scheme"); got != 600 {
		t.Errorf("main scheme x = %d, want 600", got)
	}
}

// TestDeckStartKeepsCardIDs checks that the cards a deck start puts in play
// come from the deck: both difficulties make the same cards, under the same
// ids.
func TestDeckStartKeepsCardIDs(t *testing.T) {
	standard := deckStartTable(t, "mansion", pack.Standard)
	expert := deckStartTable(t, "mansion", pack.Expert)

	want := slices.Sorted(maps.Keys(standard.Cards))
	if got := slices.Sorted(maps.Keys(expert.Cards)); !slices.Equal(got, want) {
		t.Errorf("expert card ids = %v, want the standard ones %v", got, want)
	}
}

func TestDeckStartBeyondTheDeckFails(t *testing.T) {
	b := &tableBuilder{cat: deckStartCatalog(t), rng: newTestRNG(), table: newEmptyTable(1)}
	scenario, err := b.setupScenario(LobbyConfig{Scenario: "mansion_short", Difficulty: pack.Expert})
	if err != nil {
		t.Fatal(err)
	}
	err = b.setupScenarioDecks(scenario)
	if !errors.Is(err, ErrInvalid) {
		t.Errorf("got error %v, want an invalid setup: the deck holds 3 cards", err)
	}
}

// TestScenarioCardOfRequiredSetStaysOutOfEncounterDeck checks that a card the
// scenario puts in play stays out of the encounter deck when it belongs to a
// set the scenario requires, as it does when it belongs to the villain set.
func TestScenarioCardOfRequiredSetStaysOutOfEncounterDeck(t *testing.T) {
	table := deckStartTable(t, "required_in_play", pack.Standard)

	if c := cardWithCode(t, table, "42001"); c.Zone != ZoneTable {
		t.Errorf("side scheme 42001 lies in %s %q, want it on the table", c.Zone, c.Pile)
	}
	want := []string{"41003", "41003", "42002", "42002"}
	if got := codesOf(table, table.Piles[PileEncounter].Cards); !slices.Equal(got, want) {
		t.Errorf("encounter deck = %v, want %v", got, want)
	}
}

// deckStartFixture is a started game whose table gains the scenario deck
// "sdeck:v", cards entering the table on face (see Pile.Face): v1..v3, the
// Rhino main scheme, two-faced, the last one on top. The game starts from that
// table, so that Undo rebuilds it.
func deckStartFixture(t *testing.T, face int) *doFixture {
	t.Helper()
	f := newDoFixture(t)
	tb := f.g.Table
	def, _, err := f.cat.Card("01097")
	if err != nil {
		t.Fatal(err)
	}
	if len(def.Faces) != 2 {
		t.Fatalf("card 01097 has %d faces, want 2", len(def.Faces))
	}
	tb.Piles["sdeck:v"] = &Pile{
		ID: "sdeck:v", Kind: KindScenarioDeck, Owner: NoOwner,
		Label: "Villains", X: 300, Y: 30, Discard: PileEncounterDiscard, Face: face,
	}
	for _, id := range []string{"v1", "v2", "v3"} {
		tb.Cards[id] = &Card{
			ID: id, Code: def.Code, Shapes: faceShapes(def.Faces), Back: def.Back,
			Owner: NoOwner, Home: "sdeck:v", Zone: ZonePile, Pile: "sdeck:v",
		}
		tb.Piles["sdeck:v"].Cards = append(tb.Piles["sdeck:v"].Cards, id)
	}
	f.g.History = newHistory(testSeed, tb, testNow)
	return f
}

func TestPlayFromDeckLandsOnItsFace(t *testing.T) {
	for _, face := range []int{0, 1} {
		f := deckStartFixture(t, face)

		f.mustDo(t, "h", Action{Kind: ActPlay, Pile: "sdeck:v", X: 600, Y: 300}, at(1))

		c := f.g.Table.Cards[f.renamedID(t, "v3")]
		if c.Zone != ZoneTable || c.Face != face || c.FaceDown {
			t.Errorf("deck of face %d: played card = %+v, want it face up on the table on face %d", face, c, face)
		}
		checkIntegrity(t, f.g.Table)
		checkHistory(t, f.g)
	}
}

func TestPlayFromDeckUnderACardLandsOnItsFace(t *testing.T) {
	f := deckStartFixture(t, 1)
	villain := f.villain()

	f.mustDo(t, "h", Action{Kind: ActPlay, Pile: "sdeck:v", Target: villain}, at(1))

	c := f.g.Table.Cards[f.renamedID(t, "v3")]
	if c.Zone != ZoneTable || c.Parent == "" || c.Face != 1 {
		t.Errorf("played card = %+v, want it tucked in the villain's stack on face 1", c)
	}
	checkIntegrity(t, f.g.Table)
	checkHistory(t, f.g)
}

func TestUndoPlayFromDeckRestoresIt(t *testing.T) {
	f := deckStartFixture(t, 1)
	f.mustDo(t, "h", Action{Kind: ActPlay, Pile: "sdeck:v", X: 600, Y: 300}, at(1))

	f.mustDo(t, "h", Action{Kind: ActUndo}, at(2))

	if got := f.g.Table.Piles["sdeck:v"].Cards; !slices.Equal(got, []string{"v1", "v2", "v3"}) {
		t.Errorf("sdeck:v = %v after the undo, want [v1 v2 v3]", got)
	}
	if c := f.g.Table.Cards["v3"]; c.Zone != ZonePile || c.Face != 0 {
		t.Errorf("v3 = %+v after the undo, want it back in the deck on face 0", c)
	}
	checkIntegrity(t, f.g.Table)
	checkHistory(t, f.g)
}

// TestRevealFromDeckLandsOnItsFace reveals the top card of the deck, on its
// face; turned to face 0, it keeps that face when it is played: it never
// leaves the table.
func TestRevealFromDeckLandsOnItsFace(t *testing.T) {
	f := deckStartFixture(t, 1)

	id := f.revealTop(t, "h", "sdeck:v", 1)

	checkRevealedOn(t, f.g.Table, id, "sdeck:v")
	if c := f.g.Table.Cards[id]; c.Face != 1 {
		t.Errorf("revealed card on face %d, want 1", c.Face)
	}

	f.mustDo(t, "h", Action{Kind: ActFlip, Card: id}, at(2))
	f.mustDo(t, "h", Action{Kind: ActPlay, Card: id, X: 600, Y: 300}, at(3))

	if c := f.g.Table.Cards[id]; c.Zone != ZoneTable || c.Face != 0 {
		t.Errorf("played card = %+v, want it on the table on face 0, as flipped", c)
	}
	checkIntegrity(t, f.g.Table)
	checkHistory(t, f.g)
}

// TestCardWithoutTheDeckFaceEntersOnFaceZero plays a single-faced card put on
// top of the deck: it lacks the deck's face, and enters the table on face 0.
func TestCardWithoutTheDeckFaceEntersOnFaceZero(t *testing.T) {
	f := deckStartFixture(t, 1)
	tb := f.g.Table
	tb.Cards["v3"].Shapes = tb.Cards["v3"].Shapes[:1]
	f.g.History = newHistory(testSeed, tb, testNow)

	f.mustDo(t, "h", Action{Kind: ActPlay, Pile: "sdeck:v", X: 600, Y: 300}, at(1))

	if c := f.g.Table.Cards[f.renamedID(t, "v3")]; c.Zone != ZoneTable || c.Face != 0 {
		t.Errorf("played card = %+v, want it on the table on face 0", c)
	}
}
