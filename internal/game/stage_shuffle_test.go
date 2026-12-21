package game

import (
	"slices"
	"strings"
	"testing"

	"github.com/alexandreroman/intothefray/internal/pack"
	"github.com/alexandreroman/intothefray/packs/packstest"
)

// shuffleSchemes are the main schemes of shuffleCatalog's stage, 1A first, as
// Mansion Attack lists its 1A and its four 2A rooms.
var shuffleSchemes = []string{"50001", "50002", "50003", "50004", "50005"}

// shuffleCatalog returns a catalog of two classic scenarios that share a
// villain set and a main scheme stage of shuffleSchemes: "shuffled", whose
// stage shuffles its cards after the first (see pack.Pile.Shuffle), and
// "listed", whose stage keeps the listed order.
func shuffleCatalog(t *testing.T) *pack.Catalog {
	t.Helper()
	card := func(code, kind string, size pack.Size) pack.Card {
		face := pack.Face{Name: code, Type: kind, Size: size, Images: []string{code}}
		return pack.Card{Code: code, Back: pack.BackEncounter, Quantity: 1, Faces: []pack.Face{face}}
	}
	cards := []pack.Card{card("50006", "villain", pack.SizeStd)}
	for _, code := range shuffleSchemes {
		cards = append(cards, card(code, "main_scheme", pack.SizeLand))
	}
	scenario := func(id string, shuffle bool) pack.Scenario {
		return pack.Scenario{
			ID: id, VillainSet: "vs_s",
			Piles: []pack.Pile{
				{Key: "villain", Label: "Villain", Cards: []string{"50006"}},
				{Key: "scheme", Label: "Main scheme", Cards: shuffleSchemes, Shuffle: shuffle},
			},
			Start: map[pack.Difficulty]pack.Start{pack.Standard: {Top: map[string]pack.FaceRef{
				"villain": {Card: "50006"}, "scheme": {Card: "50001"},
			}}},
		}
	}
	file := pack.PackFile{
		Code:  "t",
		Name:  "Test",
		Cards: cards,
		Sets: []pack.Set{{
			Code: "vs_s", Name: "Shuffle", Kind: "villain",
			Cards: append([]string{"50006"}, shuffleSchemes...),
		}},
		Scenarios: []pack.Scenario{scenario("shuffled", true), scenario("listed", false)},
	}
	return oneFileCatalog(t, file)
}

// schemeStageCodes runs the setup of the scenario with the given id of
// shuffleCatalog, its random numbers drawn from seed, and returns the codes of
// its main scheme stage's cards in the stage's order, with the code of the
// card on the table.
func schemeStageCodes(t *testing.T, id string, seed uint64) (codes []string, current string) {
	t.Helper()
	b := &tableBuilder{cat: shuffleCatalog(t), rng: setupRNG(seed), table: newEmptyTable(1)}
	if _, err := b.setupScenario(LobbyConfig{Scenario: id, Difficulty: pack.Standard}); err != nil {
		t.Fatal(err)
	}
	stage := b.table.stage(pileKeyScheme)
	if stage == nil {
		t.Fatal("no main scheme stage")
	}
	for _, id := range stage.Cards {
		codes = append(codes, b.table.Cards[id].Code)
	}
	return codes, b.table.Cards[stage.Current].Code
}

// TestStageShuffleKeepsTheFirstCardFirst checks that a shuffled stage keeps
// its first listed card first, and on the table, and holds every listed card.
func TestStageShuffleKeepsTheFirstCardFirst(t *testing.T) {
	for seed := range uint64(10) {
		codes, current := schemeStageCodes(t, "shuffled", seed)
		if codes[0] != "50001" || current != "50001" {
			t.Errorf("seed %d: stage %v shows %s, want 50001 first and on the table", seed, codes, current)
		}
		if !slices.Equal(slices.Sorted(slices.Values(codes)), shuffleSchemes) {
			t.Errorf("seed %d: stage %v, want %v in any order", seed, codes, shuffleSchemes)
		}
	}
}

// TestStageShuffleFollowsTheSeed checks that the order of a shuffled stage's
// cards after the first is random, the same for a seed.
func TestStageShuffleFollowsTheSeed(t *testing.T) {
	orders := map[string]bool{}
	for seed := range uint64(10) {
		codes, _ := schemeStageCodes(t, "shuffled", seed)
		again, _ := schemeStageCodes(t, "shuffled", seed)
		if !slices.Equal(codes, again) {
			t.Errorf("seed %d: order %v, then %v", seed, codes, again)
		}
		orders[strings.Join(codes, " ")] = true
	}
	if len(orders) < 2 {
		t.Errorf("10 seeds give the orders %v, want several", orders)
	}
}

// TestStageWithoutShuffleKeepsTheListedOrder checks that a stage without the
// shuffle flag keeps its listed order, whatever the seed.
func TestStageWithoutShuffleKeepsTheListedOrder(t *testing.T) {
	for seed := range uint64(10) {
		if codes, _ := schemeStageCodes(t, "listed", seed); !slices.Equal(codes, shuffleSchemes) {
			t.Errorf("seed %d: stage %v, want %v", seed, codes, shuffleSchemes)
		}
	}
}

// TestStageShuffleMarksTheStage checks that setup marks a stage that shuffles,
// and only it, as shuffled, and that every viewer sees the mark.
func TestStageShuffleMarksTheStage(t *testing.T) {
	for _, tc := range []struct {
		id   string
		want bool
	}{{"shuffled", true}, {"listed", false}} {
		b := &tableBuilder{cat: shuffleCatalog(t), rng: setupRNG(1), table: newEmptyTable(1)}
		if _, err := b.setupScenario(LobbyConfig{Scenario: tc.id, Difficulty: pack.Standard}); err != nil {
			t.Fatal(err)
		}
		if got := b.table.stage(pileKeyScheme).Shuffled; got != tc.want {
			t.Errorf("%s: stage shuffled = %v, want %v", tc.id, got, tc.want)
		}
		for _, stage := range b.table.viewFor(nil, -1).Stages {
			if stage.Key == pileKeyScheme && stage.Shuffled != tc.want {
				t.Errorf("%s: viewed stage shuffled = %v, want %v", tc.id, stage.Shuffled, tc.want)
			}
		}
	}
}

// TestShuffledStageKeepsItsOrder checks that changing Mansion Attack's main
// scheme, undoing the change and replaying the game leave the order its rooms
// were shuffled in as it is: the order players advance in.
func TestShuffledStageKeepsItsOrder(t *testing.T) {
	cat := packstest.Catalog(t)
	f := &doFixture{g: startedGame(t, DefaultConfig(cat, "mansion_attack")), cat: cat}
	stage := f.g.Table.stage(pileKeyScheme)
	if !stage.Shuffled {
		t.Fatal("Mansion Attack's main scheme stage is not shuffled")
	}
	order := slices.Clone(stage.Cards)
	checkOrder := func(when string) {
		t.Helper()
		if got := f.g.Table.stage(pileKeyScheme).Cards; !slices.Equal(got, order) {
			t.Errorf("stage cards %s = %v, want %v", when, got, order)
		}
	}

	f.mustDo(t, "h", Action{Kind: ActChooseStage, Stage: stage.Key, Card: order[2]}, at(1))
	checkOrder("after a change")
	f.mustDo(t, "h", Action{Kind: ActChooseStage, Stage: stage.Key, Card: order[1], Face: 1}, at(2))
	checkOrder("after a second change")
	f.mustDo(t, "h", Action{Kind: ActUndo}, at(3))
	checkOrder("after an undo")
	checkIntegrity(t, f.g.Table)
	checkReplay(t, f)
}
