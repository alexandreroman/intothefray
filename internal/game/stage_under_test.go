package game

import (
	"slices"
	"strings"
	"testing"

	"github.com/alexandreroman/intothefray/internal/pack"
	"github.com/alexandreroman/intothefray/packs/packstest"
)

// underRooms are the cards the "under" scenario of underCatalog stacks under
// its main scheme, 50004 listed twice for two copies.
var underRooms = []string{"50002", "50003", "50004", "50004"}

// underCatalog returns a catalog of one classic scenario, "under", whose main
// scheme 50001 stacks underRooms under it, landscape main schemes of two faces
// as Mansion Attack's rooms are, and whose villain set also holds two copies of
// minion 50005 for the encounter deck.
func underCatalog(t *testing.T) *pack.Catalog {
	t.Helper()
	card := func(code, kind string, size pack.Size, faces int) pack.Card {
		c := pack.Card{Code: code, Back: pack.BackEncounter, Quantity: 1}
		for i := range faces {
			face := pack.Face{Name: code + string(rune('A'+i)), Type: kind, Size: size, Images: []string{code}}
			c.Faces = append(c.Faces, face)
		}
		return c
	}
	minion := card("50005", "minion", pack.SizeStd, 1)
	minion.Quantity = 2
	file := pack.PackFile{
		Code: "t",
		Name: "Test",
		Cards: []pack.Card{
			card("50001", "main_scheme", pack.SizeLand, 2),
			card("50002", "main_scheme", pack.SizeLand, 2),
			card("50003", "main_scheme", pack.SizeLand, 2),
			card("50004", "main_scheme", pack.SizeLand, 2),
			minion,
			card("50006", "villain", pack.SizeStd, 1),
		},
		Sets: []pack.Set{{
			Code: "vs_u", Name: "Under", Kind: "villain",
			Cards: []string{"50001", "50002", "50003", "50004", "50005", "50006"},
		}},
		Scenarios: []pack.Scenario{{
			ID: "under", VillainSet: "vs_u",
			Piles: []pack.Pile{
				{Key: "villain", Label: "Villain", Cards: []string{"50006"}},
				{Key: "scheme", Label: "Main scheme", Cards: []string{"50001"}, Under: underRooms},
			},
			Start: map[pack.Difficulty]pack.Start{pack.Standard: {Top: map[string]pack.FaceRef{
				"villain": {Card: "50006"}, "scheme": {Card: "50001"},
			}}},
		}},
	}
	return oneFileCatalog(t, file)
}

// underTable runs the setup of underCatalog's scenario on a table of one seat,
// its random numbers drawn from the given seed.
func underTable(t *testing.T, seed uint64) *Table {
	t.Helper()
	b := &tableBuilder{cat: underCatalog(t), rng: setupRNG(seed), table: newEmptyTable(1)}
	scenario, err := b.setupScenario(LobbyConfig{Scenario: "under", Difficulty: pack.Standard})
	if err != nil {
		t.Fatal(err)
	}
	if err := b.setupScenarioDecks(scenario); err != nil {
		t.Fatal(err)
	}
	return b.table
}

// underScheme returns the main scheme the "under" scenario stacks its rooms
// under, and the cards of its stack, the one tucked directly under it first.
func underScheme(t *testing.T, table *Table) (*Card, []*Card) {
	t.Helper()
	stage := table.stage(pileKeyScheme)
	if stage == nil {
		t.Fatal("no main scheme stage")
	}
	scheme := table.Cards[stage.Current]
	return scheme, table.chain(scheme)
}

// TestStageUnderTucksFaceDownCards checks that setup stacks the cards a stage
// lists under its start card face down, owned by nobody and at home with the
// stage's cards, out of the encounter deck: the first one centred on the
// landscape scheme, which a face-down card, portrait, reaches past, the others
// each down and right of the one before.
func TestStageUnderTucksFaceDownCards(t *testing.T) {
	table := underTable(t, testSeed)

	scheme, stack := underScheme(t, table)
	if len(stack) != len(underRooms) {
		t.Fatalf("%d cards under the main scheme, want %d", len(stack), len(underRooms))
	}
	var codes []string
	for _, c := range stack {
		codes = append(codes, c.Code)
		if c.Zone != ZoneTable || !c.FaceDown || c.Face != 0 || c.Owner != NoOwner || c.Home != PileEncounter {
			t.Errorf("card %s = %+v, want it face down on the table on face 0, owned by nobody, at home in %s",
				c.ID, c, PileEncounter)
		}
	}
	if want := slices.Sorted(slices.Values(underRooms)); !slices.Equal(slices.Sorted(slices.Values(codes)), want) {
		t.Errorf("cards under the main scheme = %v, want %v in any order", codes, want)
	}
	// The scheme is 157 by 112, a face-down card 112 by 157: centred, but not
	// past the top of the table.
	if first := stack[0]; first.X != scheme.X+22 || first.Y != 8 {
		t.Errorf("first card at (%d,%d), want (%d,8)", first.X, first.Y, scheme.X+22)
	}
	encounter := codesOf(table, table.Piles[PileEncounter].Cards)
	if want := []string{"50005", "50005"}; !slices.Equal(encounter, want) {
		t.Errorf("encounter deck = %v, want %v", encounter, want)
	}
	checkIntegrity(t, table)
}

// TestStageUnderOrderFollowsTheSeed checks that the order of the cards under
// the main scheme is random, the same for a seed.
func TestStageUnderOrderFollowsTheSeed(t *testing.T) {
	order := func(seed uint64) string {
		_, stack := underScheme(t, underTable(t, seed))
		var codes []string
		for _, c := range stack {
			codes = append(codes, c.Code)
		}
		return strings.Join(codes, " ")
	}

	orders := map[string]bool{}
	for seed := range uint64(10) {
		got := order(seed)
		if again := order(seed); again != got {
			t.Errorf("seed %d: order %s, then %s", seed, got, again)
		}
		orders[got] = true
	}
	if len(orders) < 2 {
		t.Errorf("10 seeds give the orders %v, want several", orders)
	}
}

// TestStageUnderCardsHideTheirCode checks that no viewer, player or
// spectator, sees the code of a card stacked face down under the scheme.
func TestStageUnderCardsHideTheirCode(t *testing.T) {
	table := underTable(t, testSeed)
	_, stack := underScheme(t, table)

	for _, view := range []*TableView{table.viewFor([]int{0}, 0), table.viewFor(nil, -1)} {
		seen := 0
		for _, cv := range view.Cards {
			if !slices.ContainsFunc(stack, func(c *Card) bool { return c.ID == cv.ID }) {
				continue
			}
			seen++
			if cv.Code != "" || !cv.FaceDown {
				t.Errorf("view of card %s = %+v, want it face down without a code", cv.ID, cv)
			}
		}
		if seen != len(stack) {
			t.Errorf("view lists %d of the %d cards under the main scheme", seen, len(stack))
		}
	}
}

// mansionFixture is a started Mansion Attack game of two Spider-Man players,
// whose rooms lie face down under the main scheme.
func mansionFixture(t *testing.T) *doFixture {
	t.Helper()
	cat := packstest.Catalog(t)
	return startedWith(t, DefaultConfig(cat, "mansion_attack"), spiderManDeck(t, cat), spiderManDeck(t, cat))
}

// TestStageUnderCardComesOffAndTurnsFaceUp takes the first room off the main
// scheme, turns it face up on its side A, then flips it to its side B; undoing
// the detach and the flips, one burst, puts it back, face down, first under
// the scheme.
func TestStageUnderCardComesOffAndTurnsFaceUp(t *testing.T) {
	f := mansionFixture(t)
	_, stack := underScheme(t, f.g.Table)
	if len(stack) != 4 {
		t.Fatalf("%d cards under the main scheme, want 4", len(stack))
	}
	before := make([]string, 0, len(stack))
	for _, c := range stack {
		before = append(before, c.ID)
	}
	room := before[0]

	f.mustDo(t, "h", Action{Kind: ActDetach, Card: room, X: 900, Y: 30}, at(1))
	f.mustDo(t, "h", Action{Kind: ActFlip, Card: room}, at(2))

	c := f.g.Table.Cards[room]
	if c.Parent != "" || c.FaceDown || c.Face != 0 || c.X != 900 {
		t.Errorf("room = %+v, want it alone at x 900, face up on face 0", c)
	}
	if _, stack := underScheme(t, f.g.Table); len(stack) != 3 {
		t.Errorf("%d cards under the main scheme, want 3", len(stack))
	}
	if cv := viewedCard(t, f.g.ViewFor("b"), room); cv.Code != c.Code {
		t.Errorf("view of the room = %+v, want its code %s", cv, c.Code)
	}

	f.mustDo(t, "h", Action{Kind: ActFlip, Card: room}, at(3))
	if c := f.g.Table.Cards[room]; c.FaceDown || c.Face != 1 {
		t.Errorf("room = %+v, want it face up on face 1", c)
	}
	checkIntegrity(t, f.g.Table)
	checkHistory(t, f.g)

	for i := range 2 {
		f.mustDo(t, "h", Action{Kind: ActUndo}, at(4+i))
	}
	_, stack = underScheme(t, f.g.Table)
	var after []string
	for _, c := range stack {
		after = append(after, c.ID)
		if !c.FaceDown || c.Face != 0 {
			t.Errorf("card %s = %+v after the undos, want it face down on face 0", c.ID, c)
		}
	}
	if !slices.Equal(after, before) {
		t.Errorf("cards under the main scheme after the undos = %v, want %v", after, before)
	}
	checkIntegrity(t, f.g.Table)
	checkHistory(t, f.g)
}

// viewedCard returns the card with the given id in view, failing the test
// when the view does not list it.
func viewedCard(t *testing.T, view View, id string) CardView {
	t.Helper()
	i := slices.IndexFunc(view.Table.Cards, func(cv CardView) bool { return cv.ID == id })
	if i < 0 {
		t.Fatalf("view lists no card %s", id)
	}
	return view.Table.Cards[i]
}
