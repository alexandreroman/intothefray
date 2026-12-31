package game

import (
	"errors"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/alexandreroman/intothefray/internal/pack"
)

// The scenario decks of evidenceCatalog.
const (
	aimDeck    = "sdeck:aim"
	shieldDeck = "sdeck:shield"
)

// evidenceCatalog returns a catalog of one classic scenario, "zemo", whose
// decks are those given and whose cards 60005 to 60009 are pieces of evidence,
// 60007 in two copies.
func evidenceCatalog(t *testing.T, decks ...pack.ScenarioDeck) *pack.Catalog {
	t.Helper()
	card := func(code, set, kind string, qty int) pack.Card {
		face := pack.Face{Name: "Card " + code, Type: kind, Size: pack.SizeStd, Images: []string{code}}
		return pack.Card{Code: code, Set: set, Back: pack.BackEncounter, Quantity: qty, Faces: []pack.Face{face}}
	}
	return oneFileCatalog(t, pack.PackFile{
		Code: "t",
		Name: "Test",
		Cards: []pack.Card{
			card("01001", "hset", "hero", 1),
			card("60001", "vs", "villain", 1), card("60002", "vs", "main_scheme", 1),
			card("60003", "vs", "minion", 2),
			card("60005", "evidence", "evidence", 1), card("60006", "evidence", "evidence", 1),
			card("60007", "evidence", "evidence", 2), card("60008", "evidence", "evidence", 1),
			card("60009", "evidence", "evidence", 1),
		},
		Sets: []pack.Set{
			{Code: "hset", Name: "Hero", Kind: pack.SetKindHero, Cards: []string{"01001"}},
			{Code: "vs", Name: "Zemo", Kind: pack.SetKindVillain, Cards: []string{"60001", "60002", "60003"}},
			{
				Code: "evidence", Name: "Evidence", Kind: "evidence",
				Cards: []string{"60005", "60006", "60007", "60008", "60009"},
			},
		},
		Heroes: []pack.Hero{{Identity: "01001", Set: "hset"}},
		Scenarios: []pack.Scenario{{
			ID: "zemo", Name: "Zemo", VillainSet: "vs",
			Piles: []pack.Pile{
				{Key: "villain", Label: "Villain", Cards: []string{"60001"}},
				{Key: "scheme", Label: "Main scheme", Cards: []string{"60002"}},
			},
			Decks: decks,
			Start: map[pack.Difficulty]pack.Start{pack.Standard: {Top: map[string]pack.FaceRef{
				"villain": {Card: "60001"}, "scheme": {Card: "60002"},
			}}},
		}},
	})
}

// evidenceDecks returns the decks of the scenario of evidenceCatalog: "aim",
// listed first, draws one card of 60005 and 60006 and one of 60007 and 60008
// from "shield", which lists the five pieces of evidence.
func evidenceDecks() []pack.ScenarioDeck {
	return []pack.ScenarioDeck{
		{
			Key: "aim", Label: "A.I.M.", Discard: pack.DiscardNone,
			Drawn: &pack.DrawnCards{From: "shield", OneOf: [][]string{{"60005", "60006"}, {"60007", "60008"}}},
		},
		{
			Key: "shield", Label: "S.H.I.E.L.D.", Discard: pack.DiscardNone,
			Cards: []string{"60005", "60006", "60007", "60008", "60009"},
		},
	}
}

// evidenceTable runs the setup of the scenario of cat and of its decks on a
// table of one seat.
func evidenceTable(t *testing.T, cat *pack.Catalog, seed uint64) (*Table, error) {
	t.Helper()
	b := &tableBuilder{cat: cat, rng: setupRNG(seed), table: newEmptyTable(1), seats: 1}
	scenario, err := b.setupScenario(LobbyConfig{Scenario: "zemo", Difficulty: pack.Standard})
	if err != nil {
		t.Fatal(err)
	}
	return b.table, b.setupScenarioDecks(scenario)
}

// TestScenarioDeckDrawsCards checks that a scenario deck takes one card of each
// of its groups, a single copy, from the other deck, where the rest stays, and
// that the seeds draw every combination.
func TestScenarioDeckDrawsCards(t *testing.T) {
	cat := evidenceCatalog(t, evidenceDecks()...)
	all := []string{"60005", "60006", "60007", "60007", "60008", "60009"}
	combinations := map[string]bool{}
	for seed := range uint64(100) {
		table, err := evidenceTable(t, cat, seed)
		if err != nil {
			t.Fatal(err)
		}
		drawn := codesOf(table, table.Piles[aimDeck].Cards)
		combinations[strings.Join(drawn, " ")] = true

		rest := codesOf(table, table.Piles[shieldDeck].Cards)
		if got := slices.Sorted(slices.Values(slices.Concat(drawn, rest))); !slices.Equal(got, all) {
			t.Errorf("seed %d: the decks hold %v and %v, want %v between them", seed, drawn, rest, all)
		}
		for _, deckID := range []string{aimDeck, shieldDeck} {
			for _, id := range table.Piles[deckID].Cards {
				if c := table.Cards[id]; c.Home != deckID || c.Pile != deckID || c.Owner != NoOwner {
					t.Errorf("seed %d: card %+v, want in %s, at home there and owned by nobody", seed, c, deckID)
				}
			}
		}
		checkIntegrity(t, table)
	}
	want := []string{"60005 60007", "60005 60008", "60006 60007", "60006 60008"}
	if got := slices.Sorted(maps.Keys(combinations)); !slices.Equal(got, want) {
		t.Errorf("the seeds draw %v, want %v", got, want)
	}
}

// TestDrawnCardsStaySecret checks that a started game tells nobody which cards
// were drawn: the views and the log name none of the cards of the two decks,
// only how many cards each holds.
func TestDrawnCardsStaySecret(t *testing.T) {
	cfg := LobbyConfig{Scenario: "zemo", Difficulty: pack.Standard}
	deck := DeckChoice{Name: "Deck", Hero: "01001", HeroName: "Hero"}
	f := startedIn(t, evidenceCatalog(t, evidenceDecks()...), cfg, deck)
	table := f.g.Table
	hidden := slices.Concat(table.Piles[aimDeck].Cards, table.Piles[shieldDeck].Cards)

	for _, token := range []string{"h", "stranger"} {
		view := f.g.ViewFor(token)
		data := mustJSON(t, view)
		for _, id := range hidden {
			if code := table.Cards[id].Code; strings.Contains(data, code) || strings.Contains(data, id) {
				t.Errorf("the view of %q tells of card %s (%s)", token, code, id)
			}
		}
		counts := map[string]int{}
		for _, pile := range view.Table.Piles {
			counts[pile.ID] = pile.Count
		}
		if counts[aimDeck] != 2 || counts[shieldDeck] != 4 {
			t.Errorf("the view of %q counts %d and %d cards, want 2 and 4", token, counts[aimDeck], counts[shieldDeck])
		}
	}
	checkReplay(t, f)
}

func TestSetupRejectsBadDrawnCards(t *testing.T) {
	tests := []struct {
		name   string
		change func(drawn *pack.DrawnCards)
	}{
		{"unknown deck", func(drawn *pack.DrawnCards) { drawn.From = "nowhere" }},
		{"unknown card", func(drawn *pack.DrawnCards) { drawn.OneOf[1][0] = "69999" }},
		{"no card left to draw", func(drawn *pack.DrawnCards) { drawn.OneOf[1] = []string{"60001", "60002"} }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			decks := evidenceDecks()
			tt.change(decks[0].Drawn)
			if _, err := evidenceTable(t, evidenceCatalog(t, decks...), 1); !errors.Is(err, ErrInvalid) {
				t.Errorf("error = %v, want ErrInvalid", err)
			}
		})
	}
}
