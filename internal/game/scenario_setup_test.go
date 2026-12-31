package game

import (
	"cmp"
	"encoding/json"
	"errors"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/alexandreroman/intothefray/internal/pack"
	"github.com/alexandreroman/intothefray/packs/packstest"
)

// setupCatalog returns a small catalog: a classic scenario, a self-contained one with two villains whose compact decks
// and side schemes lie in the row, the same one with decks of the standard size, one whose encounter deck leaves a
// villain-set card over, one with an ordered deck, and
// a classic one whose scenario decks take villain-set cards, by set and by card, and a modular set's cards, and two
// that require an encounter set: a classic one and a self-contained one with its own encounter deck, a classic one
// that sets cards aside at one difficulty only, one of them from an Expert set, and whose heroes bring no obligation,
// two that set an encounter set aside whole: a classic one and a self-contained one with its own encounter deck, and
// one that shuffles its three villains, two with a deck and a card in play, around a main scheme that keeps its place.
func setupCatalog(t *testing.T) *pack.Catalog {
	t.Helper()
	card := func(code, kind string, size pack.Size, qty int) pack.Card {
		return pack.Card{
			Code:     code,
			Faces:    []pack.Face{{Name: code, Type: kind, Size: size, Images: []string{code}}},
			Back:     pack.BackEncounter,
			Quantity: qty,
		}
	}
	hero := card("01001", "hero", pack.SizeStd, 1)
	hero.Aliases = []string{"01001a"}
	hero.Faces = append(hero.Faces, pack.Face{Name: "Alter", Type: "alter_ego", Size: pack.SizeStd, Images: []string{"x"}})
	// The lobby tells the set of a set-aside card from the card.
	expertFirst := card("30011", "villain", pack.SizeStd, 1)
	expertFirst.Set = "vs_k_exp"
	expertLater := card("30012", "villain", pack.SizeStd, 1)
	expertLater.Set = "vs_k_exp"

	file := pack.PackFile{
		Code: "t",
		Name: "Test",
		Cards: []pack.Card{
			hero,
			card("01090", "obligation", pack.SizeStd, 1),
			card("02001", "minion", pack.SizeStd, 1),
			// Villains and their side schemes.
			card("10001", "villain", pack.SizeStd, 1), card("10002", "villain", pack.SizeStd, 1),
			card("10003", "side_scheme", pack.SizeLand, 1),
			card("10004", "villain", pack.SizeStd, 1), card("10005", "villain", pack.SizeStd, 1),
			card("10006", "side_scheme", pack.SizeLand, 1),
			card("10010", "main_scheme", pack.SizeLand, 1),
			card("11001", "minion", pack.SizeStd, 2), card("11002", "minion", pack.SizeStd, 3),
			card("12001", "minion", pack.SizeStd, 1), card("12002", "minion", pack.SizeStd, 4),
			card("13001", "minion", pack.SizeStd, 1),
			// A classic scenario.
			card("20001", "villain", pack.SizeStd, 1), card("20002", "main_scheme", pack.SizeLand, 1),
			card("20003", "minion", pack.SizeStd, 2), card("20004", "environment", pack.SizeStd, 1),
			// A classic scenario with scenario decks.
			card("21001", "side_scheme", pack.SizeLand, 1), card("21002", "side_scheme", pack.SizeLand, 1),
			card("21003", "attachment", pack.SizeStd, 2),
			// An encounter set a scenario requires.
			card("22001", "minion", pack.SizeStd, 2),
			// An encounter set a scenario sets aside whole, its first card a Setup card.
			card("23001", "attachment", pack.SizeStd, 1), card("23002", "treachery", pack.SizeStd, 2),
			// A scenario with later villains set aside, Standard and Expert.
			card("30001", "villain", pack.SizeStd, 1), card("30002", "villain", pack.SizeStd, 1),
			card("30003", "main_scheme", pack.SizeLand, 1), card("30004", "side_scheme", pack.SizeLand, 2),
			card("30005", "minion", pack.SizeStd, 2),
			expertFirst, expertLater,
		},
		Sets: []pack.Set{
			{Code: "hset", Name: "Hero", Kind: "hero", Cards: []string{"01001"}},
			{Code: "nem", Name: "Nemesis", Kind: "nemesis", Cards: []string{"02001"}},
			{Code: "sa", Name: "A", Kind: "villain", Cards: []string{"11001", "11002"}},
			{Code: "vs_c", Name: "Classic", Kind: "villain", Cards: []string{"20001", "20002", "20003", "20004"}},
			{
				Code: "vs_t", Name: "Twice", Kind: "villain",
				Cards: []string{"10001", "10002", "10003", "10004", "10005", "10006", "10010"},
			},
			{Code: "vs_l", Name: "Leftover", Kind: "villain", Cards: []string{"10001", "10002", "13001"}},
			{Code: "vs_o", Name: "Ordered", Kind: "villain", Cards: []string{"10001", "10002"}},
			{
				Code: "vs_d", Name: "Decks", Kind: "villain",
				Cards: []string{"20001", "20002", "20003", "21001", "21002", "21003"},
			},
			{Code: "vs_d_side", Name: "Decks side schemes", Kind: "modular", Cards: []string{"21001", "21002"}},
			{Code: "req", Name: "Required", Kind: "modular", Cards: []string{"22001"}},
			{
				Code: "whole", Name: "Whole", Kind: "modular", Cards: []string{"23001", "23002"},
				InPlay: map[pack.Difficulty][]pack.FaceRef{pack.Standard: {{Card: "23001"}}},
			},
			{Code: "vs_k", Name: "Later", Kind: "villain", Cards: []string{"30001", "30002", "30003", "30004", "30005"}},
			// The sources type Expert Kang as a modular set.
			{Code: "vs_k_exp", Name: "Expert Later", Kind: "modular", Cards: []string{"30011", "30012"}},
			// Side decks, one per discard rule.
			{Code: "side_owner", Name: "Web", Kind: "hero_special", Cards: []string{}, Side: &pack.SideDeck{Label: "Web"}},
			{
				Code: "side_own", Name: "Tech", Kind: "hero_special", Cards: []string{},
				Side: &pack.SideDeck{Label: "Tech", Discard: pack.DiscardOwn},
			},
			{
				Code: "side_none", Name: "Gift", Kind: "hero_special", Cards: []string{},
				Side: &pack.SideDeck{Label: "Gift", Discard: pack.DiscardNone},
			},
		},
		Heroes: []pack.Hero{{Identity: "01001", Set: "hset", Obligation: "01090", Nemesis: "nem"}},
		Scenarios: []pack.Scenario{
			{
				ID: "classic", VillainSet: "vs_c",
				Piles: []pack.Pile{
					{Key: "villain", Label: "Villain", Cards: []string{"20001"}},
					{Key: "scheme", Label: "Scheme", Cards: []string{"20002"}},
				},
				Start: map[pack.Difficulty]pack.Start{pack.Standard: {
					Top:    map[string]pack.FaceRef{"villain": {Card: "20001"}, "scheme": {Card: "20002"}},
					InPlay: []pack.FaceRef{{Card: "20004"}},
				}},
			},
			{
				ID: "twice", VillainSet: "vs_t", SelfContained: true, Active: "v1",
				Piles: []pack.Pile{
					{Key: "v1", Label: "One", Cards: []string{"10001", "10002"}, Deck: "da"},
					{Key: "v2", Label: "Two", Cards: []string{"10004", "10005"}, Deck: "db"},
					{Key: "scheme", Label: "Scheme", Cards: []string{"10010"}},
				},
				Decks: []pack.ScenarioDeck{
					{
						Key: "da", Label: "Deck A", Sets: []string{"sa"}, Encounter: true, Discard: pack.DiscardOwn,
						Compact: true,
					},
					{Key: "db", Label: "Deck B", Cards: []string{"12001", "12002"}, Compact: true},
				},
				Start: map[pack.Difficulty]pack.Start{pack.Standard: {
					Top: map[string]pack.FaceRef{
						"v1": {Card: "10001"}, "v2": {Card: "10004"}, "scheme": {Card: "10010"},
					},
					InPlay: []pack.FaceRef{{Card: "10003", With: "v1"}, {Card: "10006", With: "v2"}},
				}},
			},
			{
				ID: "twice_standard", VillainSet: "vs_t", SelfContained: true, Active: "v1",
				Piles: []pack.Pile{
					{Key: "v1", Label: "One", Cards: []string{"10001", "10002"}, Deck: "da"},
					{Key: "v2", Label: "Two", Cards: []string{"10004", "10005"}, Deck: "db"},
					{Key: "scheme", Label: "Scheme", Cards: []string{"10010"}},
				},
				Decks: []pack.ScenarioDeck{
					{Key: "da", Label: "Deck A", Sets: []string{"sa"}, Encounter: true, Discard: pack.DiscardOwn},
					{Key: "db", Label: "Deck B", Cards: []string{"12001", "12002"}},
				},
				Start: map[pack.Difficulty]pack.Start{pack.Standard: {
					Top: map[string]pack.FaceRef{
						"v1": {Card: "10001"}, "v2": {Card: "10004"}, "scheme": {Card: "10010"},
					},
					InPlay: []pack.FaceRef{{Card: "10003", With: "v1"}, {Card: "10006", With: "v2"}},
				}},
			},
			{
				ID: "shuffled", VillainSet: "vs_t", SelfContained: true, Active: "v1",
				ShuffleStages: []string{"v1", "v2", "v3"},
				Piles: []pack.Pile{
					{Key: "v1", Label: "One", Cards: []string{"10001", "10002"}, Deck: "da"},
					{Key: "scheme", Label: "Scheme", Cards: []string{"10010"}},
					{Key: "v2", Label: "Two", Cards: []string{"10004"}, Deck: "db"},
					{Key: "v3", Label: "Three", Cards: []string{"10005"}},
				},
				Decks: []pack.ScenarioDeck{
					{Key: "da", Label: "Deck A", Sets: []string{"sa"}, Encounter: true, Discard: pack.DiscardNone},
					{Key: "db", Label: "Deck B", Cards: []string{"12001", "12002"}},
				},
				Start: map[pack.Difficulty]pack.Start{pack.Standard: {
					Top: map[string]pack.FaceRef{
						"v1": {Card: "10001"}, "scheme": {Card: "10010"}, "v2": {Card: "10004"}, "v3": {Card: "10005"},
					},
					InPlay: []pack.FaceRef{{Card: "10003", With: "v1"}, {Card: "10006", With: "v2"}},
				}},
			},
			{
				ID: "leftover", VillainSet: "vs_l", SelfContained: true,
				Piles: []pack.Pile{{Key: "v1", Label: "One", Cards: []string{"10001", "10002"}}},
				Decks: []pack.ScenarioDeck{{Key: "da", Label: "Deck A", Sets: []string{"sa"}, Encounter: true}},
				Start: map[pack.Difficulty]pack.Start{pack.Standard: {Top: map[string]pack.FaceRef{"v1": {Card: "10001"}}}},
			},
			{
				ID: "ordered", VillainSet: "vs_o", SelfContained: true,
				Piles: []pack.Pile{{Key: "v1", Label: "One", Cards: []string{"10001", "10002"}}},
				Decks: []pack.ScenarioDeck{
					{Key: "ob", Label: "Ordered", Cards: []string{"12001", "12002", "11001"}, Ordered: true},
				},
				Start: map[pack.Difficulty]pack.Start{pack.Standard: {Top: map[string]pack.FaceRef{"v1": {Card: "10001"}}}},
			},
			{
				ID: "decks", VillainSet: "vs_d",
				Piles: []pack.Pile{
					{Key: "villain", Label: "Villain", Cards: []string{"20001"}},
					{Key: "scheme", Label: "Scheme", Cards: []string{"20002"}},
				},
				Decks: []pack.ScenarioDeck{
					{Key: "ss", Label: "Side schemes", Sets: []string{"vs_d_side"}, Discard: pack.DiscardOwn},
					{Key: "wx", Label: "Weapons", Cards: []string{"21003"}},
					{Key: "mx", Label: "Modular", Sets: []string{"sa"}, Discard: pack.DiscardNone},
				},
				Start: map[pack.Difficulty]pack.Start{pack.Standard: {
					Top: map[string]pack.FaceRef{"villain": {Card: "20001"}, "scheme": {Card: "20002"}},
				}},
			},
			{
				ID: "required", VillainSet: "vs_c", Sets: []string{"req"},
				Piles: []pack.Pile{
					{Key: "villain", Label: "Villain", Cards: []string{"20001"}},
					{Key: "scheme", Label: "Scheme", Cards: []string{"20002"}},
				},
				Start: map[pack.Difficulty]pack.Start{pack.Standard: {
					Top:    map[string]pack.FaceRef{"villain": {Card: "20001"}, "scheme": {Card: "20002"}},
					InPlay: []pack.FaceRef{{Card: "20004"}},
				}},
			},
			{
				ID: "later", VillainSet: "vs_k", NoObligations: true,
				Piles: []pack.Pile{
					{Key: "villain", Label: "Villain", Cards: []string{"30001", "30011"}},
					{Key: "scheme", Label: "Scheme", Cards: []string{"30003"}},
				},
				SetAside: []string{"30004", "30004"},
				Start: map[pack.Difficulty]pack.Start{
					pack.Standard: {
						Top:      map[string]pack.FaceRef{"villain": {Card: "30001"}, "scheme": {Card: "30003"}},
						SetAside: []string{"30002"},
					},
					pack.Expert: {
						Top:      map[string]pack.FaceRef{"villain": {Card: "30011"}, "scheme": {Card: "30003"}},
						SetAside: []string{"30012"},
					},
				},
			},
			{
				ID: "sets_aside", VillainSet: "vs_c", Sets: []string{"req"}, SetsAside: []string{"whole"},
				Piles: []pack.Pile{
					{Key: "villain", Label: "Villain", Cards: []string{"20001"}},
					{Key: "scheme", Label: "Scheme", Cards: []string{"20002"}},
				},
				Start: map[pack.Difficulty]pack.Start{pack.Standard: {
					Top:    map[string]pack.FaceRef{"villain": {Card: "20001"}, "scheme": {Card: "20002"}},
					InPlay: []pack.FaceRef{{Card: "20004"}},
				}},
			},
			{
				ID: "sets_aside_own_deck", VillainSet: "vs_o", SelfContained: true, SetsAside: []string{"whole"},
				Piles: []pack.Pile{{Key: "v1", Label: "One", Cards: []string{"10001", "10002"}}},
				Decks: []pack.ScenarioDeck{{Key: "da", Label: "Deck A", Sets: []string{"sa"}, Encounter: true}},
				Start: map[pack.Difficulty]pack.Start{pack.Standard: {
					Top: map[string]pack.FaceRef{"v1": {Card: "10001"}},
				}},
			},
			{
				ID: "required_own_deck", VillainSet: "vs_o", SelfContained: true, Sets: []string{"req"},
				Piles: []pack.Pile{{Key: "v1", Label: "One", Cards: []string{"10001", "10002"}}},
				Decks: []pack.ScenarioDeck{{Key: "da", Label: "Deck A", Sets: []string{"sa"}, Encounter: true}},
				Start: map[pack.Difficulty]pack.Start{pack.Standard: {
					Top: map[string]pack.FaceRef{"v1": {Card: "10001"}},
				}},
			},
		},
	}
	return oneFileCatalog(t, file)
}

// oneFileCatalog returns a catalog of the one pack file.
func oneFileCatalog(t *testing.T, file pack.PackFile) *pack.Catalog {
	t.Helper()
	data, err := json.Marshal(file)
	if err != nil {
		t.Fatal(err)
	}
	index, err := json.Marshal(pack.Index{
		Version: 1, Packs: []pack.PackRef{{Code: "t", Name: "Test", File: "t.json"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	cat, err := pack.Load(fstest.MapFS{"index.json": {Data: index}, "t.json": {Data: data}})
	if err != nil {
		t.Fatal(err)
	}
	return cat
}

// scenarioTable runs the Standard scenario setup of the in-test catalog on a table of one seat.
func scenarioTable(t *testing.T, id string) (*tableBuilder, error) {
	t.Helper()
	return scenarioTableAt(t, id, pack.Standard)
}

// scenarioTableAt runs the scenario setup of the in-test catalog at the given difficulty on a table of one seat.
func scenarioTableAt(t *testing.T, id string, difficulty pack.Difficulty) (*tableBuilder, error) {
	t.Helper()
	return buildScenario(setupCatalog(t), id, difficulty)
}

// buildScenario runs the setup of the scenario of cat with the given id, its decks included, on a table of one seat.
func buildScenario(cat *pack.Catalog, id string, difficulty pack.Difficulty) (*tableBuilder, error) {
	b := &tableBuilder{cat: cat, rng: newTestRNG(), table: newEmptyTable(1)}
	scenario, err := b.setupScenario(LobbyConfig{Scenario: id, Difficulty: difficulty})
	if err != nil {
		return b, err
	}
	return b, b.setupScenarioDecks(scenario)
}

func mustScenarioTable(t *testing.T, id string) *Table {
	t.Helper()
	b, err := scenarioTable(t, id)
	if err != nil {
		t.Fatal(err)
	}
	return b.table
}

// stageX returns the x of the card on the table of the stage with the given key.
func stageX(t *testing.T, table *Table, key string) int {
	t.Helper()
	return table.Cards[mustStage(t, table, key).Current].X
}

func TestClassicLayoutUnchanged(t *testing.T) {
	table := mustScenarioTable(t, "classic")
	if got := stageX(t, table, "villain"); got != 300 {
		t.Errorf("villain x = %d, want 300", got)
	}
	if got := stageX(t, table, "scheme"); got != 460 {
		t.Errorf("scheme x = %d, want 460", got)
	}
	if got := table.Cards[cardWithCode(t, table, "20004").ID].X; got != 660 {
		t.Errorf("first in-play x = %d, want 660", got)
	}
	if table.Piles[PileEncounter] == nil || table.Piles[PileEncounterDiscard].X != 130 {
		t.Errorf("classic encounter piles = %+v", table.Piles)
	}
	if table.Active != nil {
		t.Errorf("Active = %+v, want none", table.Active)
	}
	if n := len(table.Piles[PileEncounter].Cards); n != 2 {
		t.Errorf("encounter deck has %d cards, want the 2 copies of 20003", n)
	}
}

func TestScenarioDeckGroups(t *testing.T) {
	table := mustScenarioTable(t, "twice")

	for _, want := range []struct {
		id    string
		kind  PileKind
		x     int
		label string
		cards int
	}{
		{"enc:da", KindEncounter, 0, "Deck A", 5},
		{"encd:da", KindEncounterDiscard, 100, "Deck A", 0},
		{"sdeck:db", KindScenarioDeck, 600, "Deck B", 5},
	} {
		p := table.Piles[want.id]
		if p == nil {
			t.Fatalf("no pile %s", want.id)
		}
		if p.Kind != want.kind || p.X != want.x || p.Y != 30 || p.Label != want.label || !p.Compact ||
			p.Owner != NoOwner || len(p.Cards) != want.cards {
			t.Errorf("%s = %+v, want kind %s at x %d, label %q, %d cards", want.id, p, want.kind, want.x, want.label, want.cards)
		}
		for _, id := range p.Cards {
			if table.Cards[id].Home != want.id {
				t.Errorf("card %s home = %q, want %s", id, table.Cards[id].Home, want.id)
			}
		}
	}
	if table.Piles["sdisc:db"] != nil {
		t.Error("deck without discard has a discard pile")
	}
	// v1 230, its side scheme 390 (landscape, ends 547), the deck of v2 600, v2 after it, then its side scheme and the
	// main scheme, each inPlayGap past the previous card.
	for key, want := range map[string]int{"v1": 230, "v2": 730, "scheme": 1090} {
		if got := stageX(t, table, key); got != want {
			t.Errorf("stage %s x = %d, want %d", key, got, want)
		}
	}
	if got := table.Cards[cardWithCode(t, table, "10003").ID].X; got != 390 {
		t.Errorf("side scheme of v1 x = %d, want 390", got)
	}
	if got := table.Cards[cardWithCode(t, table, "10006").ID].X; got != 890 {
		t.Errorf("side scheme of v2 x = %d, want 890", got)
	}
}

func TestStandardScenarioDeckGroups(t *testing.T) {
	table := mustScenarioTable(t, "twice_standard")

	// The deck of v1 at 0, its discard pile 130 right of it, as the classic encounter piles; the deck of v2
	// pileZoneGap past the side scheme of v1, taken up to the grid: 667 to 670.
	for id, want := range map[string]int{"enc:da": 0, "encd:da": 130, "sdeck:db": 670} {
		p := table.Piles[id]
		if p == nil {
			t.Fatalf("no pile %s", id)
		}
		if p.X != want || p.Y != 30 || p.Compact {
			t.Errorf("%s = %+v, want x %d, y 30, not compact", id, p, want)
		}
	}
	// v1 pileZoneGap past the discard pile (ends 242): 292 to 300; its side scheme inPlayGap past it: 452 to 460
	// (landscape, ends 617). v2 pileZoneGap past its deck (ends 782): 832 to 840; its side scheme 992 to 1000
	// (ends 1157); the main scheme 1197 to 1200.
	for key, want := range map[string]int{"v1": 300, "v2": 840, "scheme": 1200} {
		if got := stageX(t, table, key); got != want {
			t.Errorf("stage %s x = %d, want %d", key, got, want)
		}
	}
	if got := table.Cards[cardWithCode(t, table, "10003").ID].X; got != 460 {
		t.Errorf("side scheme of v1 x = %d, want 460", got)
	}
	if got := table.Cards[cardWithCode(t, table, "10006").ID].X; got != 1000 {
		t.Errorf("side scheme of v2 x = %d, want 1000", got)
	}
	if want := (Point{X: 300 + 20, Y: 30 + 157 + 23}); table.Active == nil || *table.Active != want {
		t.Errorf("Active = %+v, want %+v", table.Active, want)
	}
}

func TestStandardScenarioDecksAfterClassicEncounterPiles(t *testing.T) {
	table := mustScenarioTable(t, "decks")

	// The classic encounter discard pile ends at 242. ss pileZoneGap past it: 292 to 300, its discard pile 130 right
	// of it, at 430 (ends 542); wx 592 to 600 (ends 712); mx 762 to 770 (ends 882).
	for id, want := range map[string]int{
		PileEncounter: 0, PileEncounterDiscard: 130, "sdeck:ss": 300, "sdisc:ss": 430, "sdeck:wx": 600, "sdeck:mx": 770,
	} {
		p := table.Piles[id]
		if p == nil {
			t.Fatalf("no pile %s", id)
		}
		if p.X != want || p.Y != 30 || p.Compact {
			t.Errorf("%s = %+v, want x %d, y 30, not compact", id, p, want)
		}
	}
	// The villain pileZoneGap past the last deck: 932 to 940; the main scheme inPlayGap past it: 1092 to 1100.
	for key, want := range map[string]int{"villain": 940, "scheme": 1100} {
		if got := stageX(t, table, key); got != want {
			t.Errorf("stage %s x = %d, want %d", key, got, want)
		}
	}
}

// TestShuffleStages checks the villain's row of a scenario that shuffles three
// of its four stages: over the seeds they take one another's places in every
// order, each with its deck before it and its card in play after it, while the
// main scheme stays second and the active counter under the first stage.
func TestShuffleStages(t *testing.T) {
	cat := setupCatalog(t)
	listed, _ := cat.Scenario("shuffled")
	wantPiles := slices.Clone(listed.Piles)
	// groups lists what each stage brings to the row, left to right.
	groups := map[string][]string{
		"v1":     {"enc:da", "10001", "10003"},
		"scheme": {"10010"},
		"v2":     {"sdeck:db", "10004", "10006"},
		"v3":     {"10005"},
	}
	tableOf := func(seed uint64) *Table {
		b := &tableBuilder{cat: cat, rng: setupRNG(seed), table: newEmptyTable(1), seats: 1}
		if _, err := b.setupScenario(LobbyConfig{Scenario: "shuffled", Difficulty: pack.Standard}); err != nil {
			t.Fatal(err)
		}
		return b.table
	}

	orders := map[string]bool{}
	for seed := range uint64(100) {
		table := tableOf(seed)
		var keys, wantRow []string
		for _, stage := range table.Stages {
			keys = append(keys, stage.Key)
			wantRow = append(wantRow, groups[stage.Key]...)
		}
		orders[strings.Join(keys, " ")] = true

		if len(keys) != 4 || keys[1] != "scheme" {
			t.Fatalf("seed %d: stages %v, want the main scheme second of four", seed, keys)
		}
		if row := villainRowOf(table, "enc:da", "sdeck:db"); !slices.Equal(row, wantRow) {
			t.Errorf("seed %d: the row holds %v, want %v", seed, row, wantRow)
		}
		wantActive := Point{X: stageX(t, table, keys[0]) + activeOffsetX, Y: 30 + 157 + 23}
		if table.Active == nil || *table.Active != wantActive {
			t.Errorf("seed %d: Active = %+v, want %+v, under stage %s", seed, table.Active, wantActive, keys[0])
		}
		if again := tableOf(seed); !reflect.DeepEqual(again, table) {
			t.Errorf("seed %d gives two different tables", seed)
		}
	}
	if len(orders) != 6 {
		t.Errorf("the stages lie in the orders %v, want all 6", slices.Sorted(maps.Keys(orders)))
	}
	if after, _ := cat.Scenario("shuffled"); !reflect.DeepEqual(after.Piles, wantPiles) {
		t.Errorf("setup changed the catalog's stages to %+v, want %+v", after.Piles, wantPiles)
	}
}

// villainRowOf returns the codes of the table cards and the given pile ids,
// from left to right.
func villainRowOf(table *Table, pileIDs ...string) []string {
	x := map[string]int{}
	for _, id := range pileIDs {
		x[id] = table.Piles[id].X
	}
	for _, c := range table.Cards {
		if c.Zone == ZoneTable {
			x[c.Code] = c.X
		}
	}
	return slices.SortedFunc(maps.Keys(x), func(a, b string) int { return cmp.Compare(x[a], x[b]) })
}

func TestActiveStartsUnderVillain(t *testing.T) {
	table := mustScenarioTable(t, "twice")
	want := Point{X: 230 + 20, Y: 30 + 157 + 23}
	if table.Active == nil || *table.Active != want {
		t.Errorf("Active = %+v, want %+v", table.Active, want)
	}
}

func TestNoClassicEncounterDeck(t *testing.T) {
	table := mustScenarioTable(t, "twice")
	if table.Piles[PileEncounter] != nil || table.Piles[PileEncounterDiscard] != nil {
		t.Error("an encounter scenario deck leaves the classic encounter deck on the table")
	}
	if table.Piles[PileVictory] == nil || table.Piles[PileScenarioAside] == nil {
		t.Error("out-of-play piles are missing")
	}

	_, err := scenarioTable(t, "leftover")
	if !errors.Is(err, ErrInvalid) || !strings.Contains(err.Error(), "13001") {
		t.Errorf("leftover villain-set card error = %v, want ErrInvalid naming 13001", err)
	}
}

func TestSelfContainedNoObligation(t *testing.T) {
	for _, id := range []string{"twice", "classic"} {
		b, err := scenarioTable(t, id)
		if err != nil {
			t.Fatal(err)
		}
		if err := b.setupPlayer(0, &DeckChoice{Hero: "01001a"}); err != nil {
			t.Fatal(err)
		}
		selfContained := id == "twice"
		hasObligation := slices.ContainsFunc(slices.Collect(maps.Values(b.table.Cards)), func(c *Card) bool {
			return c.Code == "01090"
		})
		hasNemesis := len(b.table.Piles["aside:"+string(PlayerArea(0))].Cards) > 0
		if hasObligation == selfContained || hasNemesis == selfContained {
			t.Errorf("%s: obligation %v, nemesis aside %v, self-contained %v", id, hasObligation, hasNemesis, selfContained)
		}
	}
}

func TestSelfContainedConfigCleared(t *testing.T) {
	cat := setupCatalog(t)
	cfg := DefaultConfig(cat, "twice")
	if cfg.Standard != "" || cfg.Expert != "" || len(cfg.Modulars) != 0 || cfg.Modulars == nil {
		t.Errorf("DefaultConfig = %+v, want no sets and a non-nil Modulars", cfg)
	}

	g := mustNewGame(t, "g1", "h", "Host", testNow)
	chosen := LobbyConfig{Scenario: "twice", Difficulty: pack.Standard, Standard: "standard", Modulars: []string{"m"}}
	if err := g.Configure("h", chosen, cat); err != nil {
		t.Fatalf("Configure() error = %v", err)
	}
	if g.Config.Standard != "" || g.Config.Expert != "" || len(g.Config.Modulars) != 0 || g.Config.Modulars == nil {
		t.Errorf("Config = %+v, want the sets cleared", g.Config)
	}

	if err := validateConfig(LobbyConfig{Scenario: "twice", Difficulty: pack.Standard}, cat); err != nil {
		t.Errorf("validateConfig(no sets) = %v", err)
	}
}

func TestOrderedDeckTopFirst(t *testing.T) {
	table := mustScenarioTable(t, "ordered")
	pile := table.Piles["sdeck:ob"]
	if pile == nil {
		t.Fatal("no ordered deck pile")
	}
	// The top is the last card of the pile: it lists the first listed card last.
	var top []string
	for i := len(pile.Cards) - 1; i >= 0; i-- {
		top = append(top, table.Cards[pile.Cards[i]].Code)
	}
	want := []string{"12001", "12002", "12002", "12002", "12002", "11001", "11001"}
	if !slices.Equal(top, want) {
		t.Errorf("ordered deck from the top = %v, want %v", top, want)
	}
}

func TestStageCardsHaveTheirDeckAsHome(t *testing.T) {
	table := mustScenarioTable(t, "twice")
	scheme, sideScheme := table.Cards[cardWithCode(t, table, "10003").ID], table.Cards[cardWithCode(t, table, "10006").ID]
	if scheme.Home != "enc:da" || sideScheme.Home != "sdeck:db" {
		t.Errorf("homes of the side schemes = %q, %q, want enc:da, sdeck:db", scheme.Home, sideScheme.Home)
	}
	if v := table.Cards[cardWithCode(t, table, "10001").ID]; v.Home != "enc:da" {
		t.Errorf("stage card home = %q, want enc:da", v.Home)
	}
	if m := table.Cards[cardWithCode(t, table, "10010").ID]; m.Home != PileEncounter {
		t.Errorf("stage card without a deck has home %q, want %q", m.Home, PileEncounter)
	}

	// A card tucked under the side scheme leaves with it.
	tucked := table.Cards[cardWithCode(t, table, "10006").ID]
	tucked.Parent, tucked.X, tucked.Y = scheme.ID, scheme.X, scheme.Y
	mustApply(t, table, renamedTo(Action{Kind: ActDiscard, Card: scheme.ID}, tucked.ID))
	if got := table.Piles["encd:da"].Cards; !slices.Equal(got, []string{scheme.ID}) {
		t.Errorf("encd:da = %v, want [%s]", got, scheme.ID)
	}
	if tucked.Parent != "" || tucked.Zone != ZonePile || tucked.Pile != "sdeck:db" {
		t.Errorf("tucked card = %+v, want back in sdeck:db", tucked)
	}
}

func TestScenarioDeckCardsStayOutOfClassicDeck(t *testing.T) {
	table := mustScenarioTable(t, "decks")

	piles := map[string][]string{}
	for _, c := range table.Cards {
		if c.Zone == ZonePile {
			piles[c.Code] = append(piles[c.Code], c.Pile)
		}
	}
	for code, want := range map[string][]string{
		"20003": {PileEncounter, PileEncounter},
		"21001": {"sdeck:ss"},
		"21002": {"sdeck:ss"},
		"21003": {"sdeck:wx", "sdeck:wx"},
	} {
		if got := piles[code]; !slices.Equal(got, want) {
			t.Errorf("copies of %s lie in %v, want %v", code, got, want)
		}
	}
	if n := len(table.Piles[PileEncounter].Cards); n != 2 {
		t.Errorf("encounter deck has %d cards, want the 2 copies of 20003", n)
	}
}

// TestScenarioDeckDiscardRules checks the pile each scenario deck records for
// its discarded cards: its own discard pile, the encounter discard pile, its
// owner's, when the scenario keeps the classic one, or none.
func TestScenarioDeckDiscardRules(t *testing.T) {
	for _, tt := range []struct {
		scenario, deck, discard string
	}{
		{"decks", "sdeck:ss", "sdisc:ss"},
		{"decks", "sdeck:wx", PileEncounterDiscard},
		{"decks", "sdeck:mx", ""},
		{"twice", "enc:da", "encd:da"},
		// Its own encounter deck leaves the scenario no encounter discard pile.
		{"twice", "sdeck:db", ""},
	} {
		t.Run(tt.scenario+"/"+tt.deck, func(t *testing.T) {
			table := mustScenarioTable(t, tt.scenario)
			deck := table.Piles[tt.deck]
			if deck == nil {
				t.Fatalf("no pile %s", tt.deck)
			}
			if deck.Discard != tt.discard {
				t.Errorf("%s discard = %q, want %q", tt.deck, deck.Discard, tt.discard)
			}
			if tt.discard != "" && table.Piles[tt.discard] == nil {
				t.Errorf("no pile %s", tt.discard)
			}
		})
	}
	table := mustScenarioTable(t, "decks")
	for _, id := range []string{"sdisc:wx", "sdisc:mx"} {
		if table.Piles[id] != nil {
			t.Errorf("deck without a discard pile of its own has %s", id)
		}
	}
}

// TestSidePilesDiscardRules checks the pile each side deck records for its
// discarded cards: its owner's discard pile, its own, or none.
func TestSidePilesDiscardRules(t *testing.T) {
	b := &tableBuilder{cat: setupCatalog(t), rng: newTestRNG(), table: newEmptyTable(2)}
	hero := pack.Hero{Identity: "01001", Set: "hset", SideDecks: []string{"side_owner", "side_own", "side_none"}}
	if _, err := b.addSidePiles(1, hero); err != nil {
		t.Fatal(err)
	}
	for id, want := range map[string]string{
		"side:p1:0": "disc:p1",
		"side:p1:1": "sided:p1:1",
		"side:p1:2": "",
	} {
		if got := b.table.Piles[id].Discard; got != want {
			t.Errorf("%s discard = %q, want %q", id, got, want)
		}
	}
	for _, id := range []string{"sided:p1:0", "sided:p1:2"} {
		if b.table.Piles[id] != nil {
			t.Errorf("side deck without a discard pile of its own has %s", id)
		}
	}
}

func TestScenarioDeckSetsStayOutOfClassicDeck(t *testing.T) {
	cat := setupCatalog(t)
	b := &tableBuilder{cat: cat, rng: newTestRNG(), table: newEmptyTable(1)}
	// The deck "mx" takes the cards of "sa", also chosen as a modular set.
	cfg := LobbyConfig{Scenario: "decks", Difficulty: pack.Standard, Modulars: []string{"sa"}}
	scenario, err := b.setupScenario(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := b.setupScenarioDecks(scenario); err != nil {
		t.Fatal(err)
	}

	packstest.CheckSetCopies(t, cat, tableCodes(b.table), []string{"vs_d", "sa"})
	for _, c := range b.table.Cards {
		var want string
		switch c.Code {
		case "11001", "11002":
			want = "sdeck:mx"
		case "21001", "21002":
			want = "sdeck:ss"
		default:
			continue
		}
		if c.Pile != want {
			t.Errorf("a copy of %s lies in %q, want %s", c.Code, c.Pile, want)
		}
	}
}

func TestRequiredSetJoinsClassicEncounterDeck(t *testing.T) {
	table := mustScenarioTable(t, "required")

	var copies int
	for _, c := range table.Cards {
		if c.Code != "22001" {
			continue
		}
		copies++
		if c.Zone != ZonePile || c.Pile != PileEncounter || c.Home != PileEncounter {
			t.Errorf("a copy of 22001 lies in %q (home %q), want the encounter deck", c.Pile, c.Home)
		}
	}
	if copies != 2 {
		t.Errorf("got %d copies of 22001, want 2", copies)
	}
	if n := len(table.Piles[PileEncounter].Cards); n != 4 {
		t.Errorf("encounter deck has %d cards, want the 2 copies of 20003 and of 22001", n)
	}
}

func TestRequiredSetNeedsClassicEncounterDeck(t *testing.T) {
	_, err := scenarioTable(t, "required_own_deck")
	if !errors.Is(err, ErrInvalid) || !strings.Contains(err.Error(), "no classic encounter deck") {
		t.Errorf("got error %v, want an invalid scenario without a classic encounter deck", err)
	}
}

func TestConfigRejectsRequiredSetAsModular(t *testing.T) {
	cfg := LobbyConfig{Scenario: "required", Difficulty: pack.Standard, Modulars: []string{"req"}}

	err := validateConfig(cfg, setupCatalog(t))

	if !errors.Is(err, ErrInvalid) || !strings.Contains(err.Error(), `"req" is already part of scenario "required"`) {
		t.Errorf("got error %v, want the required set rejected as a modular set", err)
	}
}

// TestSetsAsideWaitInTheirOwnPile checks a set the scenario sets aside whole:
// every copy of its cards, its Setup card included, waits in a set-aside pile
// of the set's own, at home in the encounter deck, which keeps the villain set
// and the required set only.
func TestSetsAsideWaitInTheirOwnPile(t *testing.T) {
	table := mustScenarioTable(t, "sets_aside")

	pile := table.Piles[modularAsideID("whole")]
	if pile == nil {
		t.Fatal("no set-aside pile for the set")
	}
	if pile.Kind != KindAside || pile.Owner != NoOwner || pile.Label != "Whole" ||
		pile.X != outOfPlayX || pile.Y != rowY(villainRow) {
		t.Errorf("pile = %+v, want a set-aside pile of nobody labelled Whole with the scenario's", pile)
	}
	if got, want := codesOf(table, pile.Cards), []string{"23001", "23002", "23002"}; !slices.Equal(got, want) {
		t.Errorf("the pile holds %v, want %v", got, want)
	}
	for _, id := range pile.Cards {
		if c := table.Cards[id]; c.Zone != ZonePile || c.Home != PileEncounter {
			t.Errorf("a copy of %s = zone %s, home %q, want in the pile, at home in the encounter deck",
				c.Code, c.Zone, c.Home)
		}
	}
	got, want := codesOf(table, table.Piles[PileEncounter].Cards), []string{"20003", "20003", "22001", "22001"}
	if !slices.Equal(got, want) {
		t.Errorf("the encounter deck holds %v, want %v", got, want)
	}
	if got := table.Piles[PileScenarioAside].Cards; len(got) != 0 {
		t.Errorf("the scenario's set-aside pile holds %v, want none", got)
	}
}

func TestSetsAsideNeedClassicEncounterDeck(t *testing.T) {
	_, err := scenarioTable(t, "sets_aside_own_deck")
	if !errors.Is(err, ErrInvalid) || !strings.Contains(err.Error(), "no classic encounter deck") {
		t.Errorf("got error %v, want an invalid scenario without a classic encounter deck", err)
	}
}

func TestConfigRejectsSetSetAsideWholeAsModular(t *testing.T) {
	cfg := LobbyConfig{Scenario: "sets_aside", Difficulty: pack.Standard, Modulars: []string{"whole"}}

	err := validateConfig(cfg, setupCatalog(t))

	if !errors.Is(err, ErrInvalid) || !strings.Contains(err.Error(), `"whole" is already part of scenario "sets_aside"`) {
		t.Errorf("got error %v, want the set-aside set rejected as a modular set", err)
	}
}

// TestConfigRejectsSetAsideSetAsModular checks that a set with a card the
// scenario sets aside is no modular set to pick, as Escape the Museum sets the
// Ship Command set aside whole, while the scenarios setting aside cards of their
// own villain set keep their usual modular sets.
func TestConfigRejectsSetAsideSetAsModular(t *testing.T) {
	cat := packstest.Catalog(t)

	cfg := DefaultConfig(cat, "escape_the_museum")
	cfg.Modulars = append(cfg.Modulars, "ship_command")
	err := validateConfig(cfg, cat)
	if !errors.Is(err, ErrInvalid) ||
		!strings.Contains(err.Error(), `"ship_command" is already part of scenario "escape_the_museum"`) {
		t.Errorf("got error %v, want Ship Command rejected as a modular set", err)
	}

	for _, id := range []string{"escape_the_museum", "taskmaster", "red_skull"} {
		if err := validateConfig(DefaultConfig(cat, id), cat); err != nil {
			t.Errorf("%s: got error %v, want its default config valid", id, err)
		}
	}
	// Ship Command is a modular set like any other in a scenario that leaves it alone.
	cfg = rhinoConfig()
	cfg.Modulars = []string{"ship_command"}
	if err := validateConfig(cfg, cat); err != nil {
		t.Errorf("Rhino with Ship Command: got error %v, want none", err)
	}
}

// leaderCatalog returns a catalog of one scenario built from the embedded Iron Man leader cards: a leader stage of
// Iron Man I and II, and a main scheme stage.
func leaderCatalog(t *testing.T) *pack.Catalog {
	t.Helper()
	embedded := packstest.Catalog(t)
	codes := []string{"56059", "56060", "56063"}
	var cards []pack.Card
	for _, code := range codes {
		card, _, err := embedded.Card(code)
		if err != nil {
			t.Fatal(err)
		}
		cards = append(cards, card)
	}
	if got := cards[0].Faces[0].Type; got != pack.FaceTypeLeader {
		t.Fatalf("card 56059 is a %q, want a leader", got)
	}

	file := pack.PackFile{
		Code:  "t",
		Name:  "Test",
		Cards: cards,
		Sets:  []pack.Set{{Code: "iron_man_leader", Name: "Iron Man", Kind: pack.SetKindLeader, Cards: codes}},
		Scenarios: []pack.Scenario{{
			ID: "leader", VillainSet: "iron_man_leader",
			Piles: []pack.Pile{
				{Key: "leader", Label: "Iron Man", Cards: []string{"56059", "56060"}},
				{Key: "scheme", Label: "Main scheme", Cards: []string{"56063"}},
			},
			Start: map[pack.Difficulty]pack.Start{pack.Standard: {
				Top: map[string]pack.FaceRef{"leader": {Card: "56059"}, "scheme": {Card: "56063"}},
			}},
		}},
	}
	return oneFileCatalog(t, file)
}

func TestSetupMarksLeaderStageAsVillain(t *testing.T) {
	b := &tableBuilder{cat: leaderCatalog(t), rng: newTestRNG(), table: newEmptyTable(1)}
	if _, err := b.setupScenario(LobbyConfig{Scenario: "leader", Difficulty: pack.Standard}); err != nil {
		t.Fatal(err)
	}
	table := b.table

	got := map[string]bool{}
	for _, stage := range table.Stages {
		got[stage.Key] = stage.Villain
	}
	if want := map[string]bool{"leader": true, "scheme": false}; !maps.Equal(got, want) {
		t.Errorf("villain flags by stage = %v, want %v", got, want)
	}

	// A leader keeps all but its damage on a stage change, as a villain does.
	leader := cardWithCode(t, table, "56059")
	leader.Tokens = map[string]int{"dmg": 3, "thr": 1}
	next := cardWithCode(t, table, "56060")
	mustApply(t, table, Action{Kind: ActChooseStage, Stage: "leader", Card: next.ID, Face: 0})

	if want := map[string]int{"thr": 1}; !maps.Equal(next.Tokens, want) {
		t.Errorf("Iron Man II tokens = %v, want %v", next.Tokens, want)
	}
}

// TestSetAsideAtOneDifficulty checks the cards a scenario sets aside at one
// difficulty only: they follow its own set-aside cards on the set-aside pile,
// one per code listed, and the cards another difficulty sets aside are out of
// the game, neither created nor in the encounter deck.
func TestSetAsideAtOneDifficulty(t *testing.T) {
	tests := []struct {
		difficulty pack.Difficulty
		aside      []string // in pile order, bottom first
		outOfGame  string
	}{
		{pack.Standard, []string{"30004", "30004", "30002"}, "30012"},
		{pack.Expert, []string{"30004", "30004", "30012"}, "30002"},
	}
	for _, tt := range tests {
		t.Run(string(tt.difficulty), func(t *testing.T) {
			b, err := scenarioTableAt(t, "later", tt.difficulty)
			if err != nil {
				t.Fatal(err)
			}
			table := b.table

			var aside []string
			for _, id := range table.Piles[PileScenarioAside].Cards {
				aside = append(aside, table.Cards[id].Code)
			}
			if !slices.Equal(aside, tt.aside) {
				t.Errorf("set-aside pile = %v, want %v", aside, tt.aside)
			}
			for _, c := range table.Cards {
				if c.Code == tt.outOfGame {
					t.Errorf("card %s is in pile %q, want it out of the game", c.Code, c.Pile)
				}
			}
			// Only the minions of the villain set are left for the encounter deck.
			if got := codesOf(table, table.Piles[PileEncounter].Cards); !slices.Equal(got, []string{"30005", "30005"}) {
				t.Errorf("encounter deck = %v, want the two copies of 30005", got)
			}
		})
	}
}

// TestNoObligationsKeepsNemesis checks that a scenario whose heroes bring no
// obligation still sets their nemesis set aside.
func TestNoObligationsKeepsNemesis(t *testing.T) {
	b, err := scenarioTable(t, "later")
	if err != nil {
		t.Fatal(err)
	}
	if err := b.setupPlayer(0, &DeckChoice{Hero: "01001a"}); err != nil {
		t.Fatal(err)
	}

	for _, c := range b.table.Cards {
		if c.Code == "01090" {
			t.Errorf("obligation 01090 is in pile %q, want it out of the game", c.Pile)
		}
	}
	nemesis := b.table.Piles["aside:"+string(PlayerArea(0))].Cards
	if got := codesOf(b.table, nemesis); !slices.Equal(got, []string{"02001"}) {
		t.Errorf("player set-aside pile = %v, want the nemesis set [02001]", got)
	}
}

// TestConfigRejectsDifficultySetAsideSetAsModular checks that a set with a card
// the scenario sets aside at one difficulty only, as Expert Kang's, is no
// modular set to pick, whatever the difficulty.
func TestConfigRejectsDifficultySetAsideSetAsModular(t *testing.T) {
	cat := setupCatalog(t)
	for _, difficulty := range []pack.Difficulty{pack.Standard, pack.Expert} {
		cfg := LobbyConfig{Scenario: "later", Difficulty: difficulty, Modulars: []string{"vs_k_exp"}}

		err := validateConfig(cfg, cat)

		if !errors.Is(err, ErrInvalid) || !strings.Contains(err.Error(), `"vs_k_exp" is already part of scenario "later"`) {
			t.Errorf("%s: got error %v, want the Expert set rejected as a modular set", difficulty, err)
		}
	}
}

// hoodModulars are seven modular sets of The Hood's pack, as a lobby lists
// them for its 1A: "Choose 7 modular encounter sets and set them aside".
var hoodModulars = []string{
	"beasty_boys", "brothers_grimm", "crossfire_crew", "mister_hyde",
	"ransacked_armory", "sinister_syndicate", "state_of_emergency",
}

// hoodGame returns a started game of The Hood, from the embedded packs, for
// one Spider-Man player, "h", with the given modular, Standard and Expert sets.
func hoodGame(t *testing.T, difficulty pack.Difficulty, modulars []string, standard, expert string) *doFixture {
	t.Helper()
	cfg := LobbyConfig{
		Scenario:   "the_hood",
		Difficulty: difficulty,
		Standard:   standard,
		Expert:     expert,
		Modulars:   slices.Clone(modulars),
	}
	return startedWith(t, cfg, spiderManDeck(t, packstest.Catalog(t)))
}

// encounterCodesOf returns the sorted codes of the encounter deck's cards
// that belong to one of the given sets.
func encounterCodesOf(t *testing.T, cat *pack.Catalog, table *Table, sets ...string) []string {
	t.Helper()
	inSets := map[string]bool{}
	for _, code := range setCodes(t, cat, nil, sets...) {
		inSets[code] = true
	}
	var codes []string
	for _, code := range codesOf(table, table.Piles[PileEncounter].Cards) {
		if inSets[code] {
			codes = append(codes, code)
		}
	}
	return codes
}

// TestHoodSetsEachModularSetAside checks The Hood's Standard setup: The Hood
// (I) and Making Connections 1A on their stages, each of the seven modular
// sets whole on a set-aside pile of its own, labelled with its name, and none
// of their cards in the encounter deck, which holds the other villain-set
// cards and those of Standard II, whose Formidable Foe starts in play.
func TestHoodSetsEachModularSetAside(t *testing.T) {
	f := hoodGame(t, pack.Standard, hoodModulars, "standard_ii", "")
	table := f.g.Table
	stages := []string{"24001", "24002", "24003", "24004", "24005", "24006"}

	for key, want := range map[string]string{pileKeyVillain: "24001", pileKeyScheme: "24004"} {
		if c := table.Cards[table.stage(key).Current]; c.Code != want || c.Face != 0 {
			t.Errorf("stage %s shows %s face %d, want %s face 0", key, c.Code, c.Face, want)
		}
	}

	for _, setCode := range hoodModulars {
		set, _ := f.cat.Set(setCode)
		pile := table.Piles[modularAsideID(setCode)]
		if pile == nil {
			t.Errorf("no set-aside pile for %s", setCode)
			continue
		}
		if pile.Kind != KindAside || pile.Owner != NoOwner || pile.Label != set.Name ||
			pile.X != outOfPlayX || pile.Y != rowY(villainRow) {
			t.Errorf("pile %s = %+v, want a set-aside pile of nobody labelled %q with the scenario's",
				pile.ID, pile, set.Name)
		}
		if got, want := codesOf(table, pile.Cards), setCodes(t, f.cat, nil, setCode); !slices.Equal(got, want) {
			t.Errorf("pile %s holds %v, want every copy of the set %v", pile.ID, got, want)
		}
		for _, id := range pile.Cards {
			if home := table.Cards[id].Home; home != PileEncounter {
				t.Errorf("card %s of %s is at home in %q, want the encounter deck", id, setCode, home)
			}
		}
	}

	if got := encounterCodesOf(t, f.cat, table, hoodModulars...); len(got) != 0 {
		t.Errorf("the encounter deck holds modular cards %v, want none", got)
	}
	villainSet := setCodes(t, f.cat, stages, "the_hood")
	if got := encounterCodesOf(t, f.cat, table, "the_hood"); !slices.Equal(got, villainSet) {
		t.Errorf("the encounter deck holds villain-set cards %v, want %v", got, villainSet)
	}
	const formidableFoe = "24049"
	standardII := setCodes(t, f.cat, []string{formidableFoe}, "standard_ii")
	if got := encounterCodesOf(t, f.cat, table, "standard_ii"); !slices.Equal(got, standardII) {
		t.Errorf("the encounter deck holds Standard II cards %v, want %v", got, standardII)
	}
	if c := cardWithCode(t, table, formidableFoe); c.Zone != ZoneTable || c.Face != 0 {
		t.Errorf("Formidable Foe = %+v, want it in play on its face 0", c)
	}
	checkIntegrity(t, table)
}

// TestHoodExpertStartsOnTheHoodII checks that The Hood's Expert setup puts
// The Hood (II) on the villain stage, its modular sets still set aside.
func TestHoodExpertStartsOnTheHoodII(t *testing.T) {
	f := hoodGame(t, pack.Expert, hoodModulars, "standard", "expert")
	table := f.g.Table

	if c := table.Cards[table.stage(pileKeyVillain).Current]; c.Code != "24002" || c.Face != 0 {
		t.Errorf("villain stage shows %s face %d, want 24002 face 0", c.Code, c.Face)
	}
	for _, setCode := range hoodModulars {
		if pile := table.Piles[modularAsideID(setCode)]; pile == nil || len(pile.Cards) == 0 {
			t.Errorf("set-aside pile of %s = %+v, want the set's cards", setCode, pile)
		}
	}
	checkIntegrity(t, table)
}

// TestShuffleInModularSetAside shuffles one set-aside modular set into the
// encounter deck, leaving the others aside. A card is not put back on its
// set's pile by hand: that pile is no target.
func TestShuffleInModularSetAside(t *testing.T) {
	f := hoodGame(t, pack.Standard, hoodModulars, "standard", "")
	table := f.g.Table
	beastyBoys := modularAsideID("beasty_boys")
	encounterCount := len(table.Piles[PileEncounter].Cards)
	moving := len(table.Piles[beastyBoys].Cards)

	f.mustDo(t, "h", Action{Kind: ActShuffleIn, Pile: beastyBoys}, at(1))

	if got := table.Piles[beastyBoys].Cards; len(got) != 0 {
		t.Errorf("pile %s = %v, want it empty", beastyBoys, got)
	}
	if got := len(table.Piles[PileEncounter].Cards); got != encounterCount+moving {
		t.Errorf("the encounter deck holds %d cards, want %d", got, encounterCount+moving)
	}
	beastyBoysCodes := setCodes(t, f.cat, nil, "beasty_boys")
	if got := encounterCodesOf(t, f.cat, table, "beasty_boys"); !slices.Equal(got, beastyBoysCodes) {
		t.Errorf("the encounter deck holds Beasty Boys cards %v, want %v", got, beastyBoysCodes)
	}
	if got := encounterCodesOf(t, f.cat, table, hoodModulars[1:]...); len(got) != 0 {
		t.Errorf("the encounter deck holds the other modular cards %v, want none", got)
	}
	if got, want := f.lastLog().Text, "shuffled the set-aside Beasty Boys cards into the encounter deck"; got != want {
		t.Errorf("log = %q, want %q", got, want)
	}

	f.mustDo(t, "h", Action{Kind: ActReveal}, at(2))
	revealed := table.revealedOn(PileEncounter).ID
	err := f.do("h", Action{Kind: ActToPile, Card: revealed, Target: beastyBoys}, at(3))
	if !errors.Is(err, ErrInvalid) {
		t.Errorf("card put on %s: err = %v, want ErrInvalid", beastyBoys, err)
	}
	if got := table.Piles[beastyBoys].Cards; len(got) != 0 {
		t.Errorf("pile %s = %v, want empty", beastyBoys, got)
	}
	checkIntegrity(t, table)
}

// TestUndoSkipsShuffleInModularSetAside checks that the shuffle-in of a
// set-aside modular set is a shuffle like any other: never undone, since
// undoing it would bring back an order a player may have seen (see perform).
func TestUndoSkipsShuffleInModularSetAside(t *testing.T) {
	f := hoodGame(t, pack.Standard, hoodModulars, "standard", "")
	beastyBoys := modularAsideID("beasty_boys")
	f.mustDo(t, "h", Action{Kind: ActShuffleIn, Pile: beastyBoys}, at(1))
	after := mustJSON(t, f.g.Table)

	err := f.do("h", Action{Kind: ActUndo}, at(2))

	if !errors.Is(err, ErrInvalid) {
		t.Errorf("undo = %v, want nothing to undo", err)
	}
	if got := mustJSON(t, f.g.Table); got != after {
		t.Error("the refused undo changed the table")
	}
	if got := f.g.Table.Piles[beastyBoys].Cards; len(got) != 0 {
		t.Errorf("pile %s = %v, want it still empty", beastyBoys, got)
	}
}

// TestModularsAsideKeepSetupCardsAside checks a modular set set aside whole
// with its Setup card, the Power Stone, which does not start in play, and one
// with cards it sets aside itself, Dreadpool's, which go to the scenario's
// set-aside pile as in any other scenario.
func TestModularsAsideKeepSetupCardsAside(t *testing.T) {
	f := hoodGame(t, pack.Standard, []string{"power_stone", "dreadpool"}, "standard", "")
	table := f.g.Table
	set, _ := f.cat.Set("dreadpool")
	dreadpoolAside := set.SetAside

	if got, want := codesOf(table, table.Piles[modularAsideID("power_stone")].Cards),
		setCodes(t, f.cat, nil, "power_stone"); !slices.Equal(got, want) {
		t.Errorf("Power Stone pile holds %v, want every copy of the set %v", got, want)
	}
	if got, want := codesOf(table, table.Piles[modularAsideID("dreadpool")].Cards),
		setCodes(t, f.cat, dreadpoolAside, "dreadpool"); !slices.Equal(got, want) {
		t.Errorf("Dreadpool pile holds %v, want the set but its set-aside cards %v", got, want)
	}
	aside := codesOf(table, table.Piles[PileScenarioAside].Cards)
	for _, code := range dreadpoolAside {
		if !slices.Contains(aside, code) {
			t.Errorf("Dreadpool's set-aside card %s is not on the scenario's set-aside pile %v", code, aside)
		}
	}
	checkIntegrity(t, table)
}

// TestModularSetsJoinTheDeckWithoutModularsAside checks that a scenario
// without modularsAside shuffles its modular sets into the encounter deck,
// with no set-aside pile of their own.
func TestModularSetsJoinTheDeckWithoutModularsAside(t *testing.T) {
	f := newDoFixture(t)
	table := f.g.Table

	for id := range table.Piles {
		if strings.HasPrefix(id, modularAsidePrefix) {
			t.Errorf("Rhino has the modular set-aside pile %s", id)
		}
	}
	bombScare := setCodes(t, f.cat, nil, "bomb_scare")
	if got := encounterCodesOf(t, f.cat, table, "bomb_scare"); !slices.Equal(got, bombScare) {
		t.Errorf("the encounter deck holds Bomb Scare cards %v, want %v", got, bombScare)
	}
}
