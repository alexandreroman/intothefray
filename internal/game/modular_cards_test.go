package game

import (
	"slices"
	"testing"

	"github.com/alexandreroman/intothefray/internal/pack"
)

// showDeck is the scenario deck of the scenarios of showCatalog.
const showDeck = "sdeck:show"

// showCatalog returns a catalog of two classic scenarios with a Show deck, as
// Spiral has: "show", whose modular sets join the encounter deck, and
// "show_aside", which sets them aside. The deck takes 60003 from the villain
// set, 61001 (two copies) from the modular set "crime" and 62001 from the
// modular set "horror", and discards to its bottom.
func showCatalog(t *testing.T) *pack.Catalog {
	t.Helper()
	card := func(code, set, kind string, qty int) pack.Card {
		face := pack.Face{Name: code, Type: kind, Size: pack.SizeStd, Images: []string{code}}
		return pack.Card{Code: code, Set: set, Back: pack.BackEncounter, Quantity: qty, Faces: []pack.Face{face}}
	}
	scenario := func(id string, modularsAside bool) pack.Scenario {
		return pack.Scenario{
			ID: id, Name: id, VillainSet: "vs", ModularsAside: modularsAside,
			Piles: []pack.Pile{
				{Key: "villain", Label: "Villain", Cards: []string{"60001"}},
				{Key: "scheme", Label: "Main scheme", Cards: []string{"60002"}},
			},
			Decks: []pack.ScenarioDeck{{
				Key: "show", Label: "Show", Cards: []string{"60003"},
				ModularCards: []string{"61001", "62001"}, Discard: pack.DiscardBottom,
			}},
			Start: map[pack.Difficulty]pack.Start{pack.Standard: {Top: map[string]pack.FaceRef{
				"villain": {Card: "60001"}, "scheme": {Card: "60002"},
			}}},
		}
	}
	return oneFileCatalog(t, pack.PackFile{
		Code: "t",
		Name: "Test",
		Cards: []pack.Card{
			card("01001", "hset", "hero", 1),
			card("60001", "vs", "villain", 1), card("60002", "vs", "main_scheme", 1),
			card("60003", "vs", "treachery", 1), card("60004", "vs", "minion", 2),
			card("61001", "crime", "environment", 2), card("61002", "crime", "minion", 2),
			card("62001", "horror", "environment", 1), card("62002", "horror", "minion", 1),
		},
		Sets: []pack.Set{
			{Code: "hset", Name: "Hero", Kind: pack.SetKindHero, Cards: []string{"01001"}},
			{Code: "vs", Name: "Spiral", Kind: pack.SetKindVillain, Cards: []string{"60001", "60002", "60003", "60004"}},
			{Code: "crime", Name: "Crime", Kind: pack.SetKindModular, Cards: []string{"61001", "61002"}},
			{Code: "horror", Name: "Horror", Kind: pack.SetKindModular, Cards: []string{"62001", "62002"}},
		},
		Heroes:    []pack.Hero{{Identity: "01001", Set: "hset"}},
		Scenarios: []pack.Scenario{scenario("show", false), scenario("show_aside", true)},
	})
}

// showGame returns a started game of a scenario of showCatalog for one player,
// "h", with the given modular sets.
func showGame(t *testing.T, scenario string, modulars ...string) *doFixture {
	t.Helper()
	cfg := LobbyConfig{Scenario: scenario, Difficulty: pack.Standard, Modulars: modulars}
	return startedIn(t, showCatalog(t), cfg, DeckChoice{Name: "Deck", Hero: "01001", HeroName: "Hero"})
}

// TestModularCardsJoinTheScenarioDeck checks that a scenario deck takes every
// copy of its modular cards whose set the host picked, out of the encounter
// deck and of the set's set-aside pile, and that the others are not in the game.
func TestModularCardsJoinTheScenarioDeck(t *testing.T) {
	crimeAside, horrorAside := modularAsideID("crime"), modularAsideID("horror")
	tests := []struct {
		name     string
		scenario string
		modulars []string
		// want lists the sorted codes of the cards of each pile.
		want map[string][]string
	}{
		{
			name: "no set picked", scenario: "show",
			want: map[string][]string{showDeck: {"60003"}, PileEncounter: {"60004", "60004"}},
		},
		{
			name: "one set picked", scenario: "show", modulars: []string{"crime"},
			want: map[string][]string{
				showDeck:      {"60003", "61001", "61001"},
				PileEncounter: {"60004", "60004", "61002", "61002"},
			},
		},
		{
			name: "both sets picked", scenario: "show", modulars: []string{"crime", "horror"},
			want: map[string][]string{
				showDeck:      {"60003", "61001", "61001", "62001"},
				PileEncounter: {"60004", "60004", "61002", "61002", "62002"},
			},
		},
		{
			name: "sets set aside", scenario: "show_aside", modulars: []string{"crime", "horror"},
			want: map[string][]string{
				showDeck:      {"60003", "61001", "61001", "62001"},
				PileEncounter: {"60004", "60004"},
				crimeAside:    {"61002", "61002"},
				horrorAside:   {"62002"},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := showGame(t, tt.scenario, tt.modulars...)
			table := f.g.Table

			// The identity, the villain and the main scheme lie on the table.
			total := 3
			for id, want := range tt.want {
				if got := codesOf(table, table.Piles[id].Cards); !slices.Equal(got, want) {
					t.Errorf("%s holds %v, want %v", id, got, want)
				}
				total += len(want)
			}
			if len(table.Cards) != total {
				t.Errorf("the game has %d cards, want %d", len(table.Cards), total)
			}
			for _, id := range table.Piles[showDeck].Cards {
				if c := table.Cards[id]; c.Home != showDeck || c.Owner != NoOwner {
					t.Errorf("card %+v, want at home in %s and owned by nobody", c, showDeck)
				}
			}
			checkIntegrity(t, table)
			checkReplay(t, f)
		})
	}
}

// TestScenarioDeckDiscardsToItsBottom checks the pile a scenario deck records
// under the rule "bottom", in the table and in the views: the deck itself.
func TestScenarioDeckDiscardsToItsBottom(t *testing.T) {
	f := showGame(t, "show", "crime", "horror")
	if deck := f.g.Table.Piles[showDeck]; deck.Discard != showDeck || !deck.discardsToBottom() {
		t.Errorf("discard = %q, want %s", deck.Discard, showDeck)
	}
	if f.g.Table.Piles["sdisc:show"] != nil {
		t.Error("the Show deck has a discard pile of its own")
	}
	piles := f.g.ViewFor("h").Table.Piles
	i := slices.IndexFunc(piles, func(p PileView) bool { return p.ID == showDeck })
	if i < 0 {
		t.Fatalf("no pile %s in the view", showDeck)
	}
	if got := piles[i]; got.Discard != showDeck || len(got.Cards) != 0 {
		t.Errorf("view = %+v, want a hidden deck that discards to itself", got)
	}
}

// TestScenarioCardDiscardGoesUnderItsDeck discards a revealed Show card: it
// goes to the bottom of its deck under a new id, and Undo brings it back.
func TestScenarioCardDiscardGoesUnderItsDeck(t *testing.T) {
	f := showGame(t, "show", "crime", "horror")
	f.mustDo(t, "h", Action{Kind: ActReveal, Pile: showDeck}, at(1))
	card := f.g.Table.revealedOn(showDeck)[0].ID
	f.mustDo(t, "h", Action{Kind: ActPlay, Card: card, X: 900, Y: 300}, at(2))
	name := f.nameOf(t, card)

	f.mustDo(t, "h", Action{Kind: ActDiscard, Card: card}, at(3))

	id := f.renamedID(t, card)
	if id == card {
		t.Errorf("card %s keeps its id under the deck", card)
	}
	if got := f.g.Table.Piles[showDeck].Cards; len(got) != 4 || got[0] != id {
		t.Errorf("%s = %v, want 4 cards, %s at the bottom", showDeck, got, id)
	}
	if got := f.g.Table.Piles[PileEncounterDiscard].Cards; len(got) != 0 {
		t.Errorf("the encounter discard pile holds %v, want no card", got)
	}
	if got, want := f.lastLog().Text, "put "+name+" at the bottom of the Show deck"; got != want {
		t.Errorf("line = %q, want %q", got, want)
	}
	checkIntegrity(t, f.g.Table)
	checkHistory(t, f.g)
	checkReplay(t, f)

	f.mustDo(t, "h", Action{Kind: ActUndo}, at(4))
	if c := f.g.Table.Cards[card]; c == nil || c.Zone != ZoneTable || c.X != 900 || c.Y != 300 {
		t.Errorf("card after undo = %+v, want back on the table at (900, 300)", c)
	}
	checkIntegrity(t, f.g.Table)
	checkReplay(t, f)
}

// TestTuckedScenarioCardGoesUnderItsDeck discards an enemy a Show card is
// tucked under: the Show card goes to the bottom of its deck.
func TestTuckedScenarioCardGoesUnderItsDeck(t *testing.T) {
	f := showGame(t, "show", "crime", "horror")
	f.mustDo(t, "h", Action{Kind: ActReveal}, at(1))
	enemy := f.g.Table.revealedOn(PileEncounter)[0].ID
	f.mustDo(t, "h", Action{Kind: ActPlay, Card: enemy, X: 900, Y: 300}, at(2))
	show := topCards(f.g.Table.Piles[showDeck], 1)[0]
	f.mustDo(t, "h", Action{Kind: ActPlay, Pile: showDeck, Target: enemy}, at(3))

	f.mustDo(t, "h", Action{Kind: ActDiscard, Card: enemy}, at(4))

	if c := f.g.Table.Cards[enemy]; c.Pile != PileEncounterDiscard {
		t.Errorf("enemy in %q, want %s", c.Pile, PileEncounterDiscard)
	}
	show = f.renamedID(t, show)
	if got := f.g.Table.Piles[showDeck].Cards; len(got) != 4 || got[0] != show {
		t.Errorf("%s = %v, want 4 cards, %s at the bottom", showDeck, got, show)
	}
	checkIntegrity(t, f.g.Table)
	checkHistory(t, f.g)
	checkReplay(t, f)
}

// TestScenarioDeckDiscardTopCyclesToItsBottom discards the two top cards of
// the Show deck: they go under it one after the other, under new ids.
func TestScenarioDeckDiscardTopCyclesToItsBottom(t *testing.T) {
	f := showGame(t, "show", "crime", "horror")
	before := slices.Clone(f.g.Table.Piles[showDeck].Cards)
	top := topCards(f.g.Table.Piles[showDeck], 2)

	f.mustDo(t, "h", Action{Kind: ActDiscardTop, Pile: showDeck, N: 2}, at(1))

	want := append([]string{f.renamedID(t, top[1]), f.renamedID(t, top[0])}, before[:2]...)
	if got := f.g.Table.Piles[showDeck].Cards; !slices.Equal(got, want) {
		t.Errorf("%s = %v, want %v", showDeck, got, want)
	}
	if want[0] == top[1] || want[1] == top[0] {
		t.Errorf("cards %v keep their ids under the deck", top)
	}
	if got, want := f.lastLog().Text, "put 2 cards at the bottom of the Show deck (a card, a card)"; got != want {
		t.Errorf("line = %q, want %q", got, want)
	}
	checkIntegrity(t, f.g.Table)
	checkHistory(t, f.g)
	checkReplay(t, f)
}
