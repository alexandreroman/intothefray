package game

import (
	"errors"
	"maps"
	"reflect"
	"slices"
	"testing"

	"github.com/alexandreroman/intothefray/internal/pack"
	"github.com/alexandreroman/intothefray/packs/packstest"
)

// newSchemeStageTable turns the stage of newStageTable into a main scheme
// stage of three cards: c20 shows, with 5 threat and 2 acceleration, and
// carries c21; c22, left on its face 1 by an earlier change, then c23 wait in
// the stage zone.
func newSchemeStageTable() *Table {
	table := newStageTable()
	table.Cards["c20"].Tokens = map[string]int{"thr": 5, "acc": 2}
	table.Cards["c22"].Face = 1
	table.Cards["c23"] = &Card{ID: "c23", Owner: NoOwner, Zone: ZoneStage, Shapes: []FaceShape{portraitShape}}
	stage := table.Stages[0]
	stage.Key, stage.Label, stage.Villain = "scheme", "Main scheme", false
	stage.Cards = []string{"c20", "c22", "c23"}
	return table
}

func TestStageCardToVictoryShowsTheNextCard(t *testing.T) {
	table := newSchemeStageTable()

	mustApply(t, table, Action{Kind: ActToPile, Card: "c20", Target: PileVictory})

	stage := table.Stages[0]
	if stage.Current != "c22" || !slices.Equal(stage.Cards, []string{"c22", "c23"}) {
		t.Errorf("stage shows %s of %v, want c22 of [c22 c23]", stage.Current, stage.Cards)
	}
	next := table.Cards["c22"]
	if next.Zone != ZoneTable || next.X != 280 || next.Y != 0 || next.Z != 7 || next.Face != 0 {
		t.Errorf("c22 = %+v, want on the table at the place of c20, on face 0", next)
	}
	if want := map[string]int{"acc": 2}; !maps.Equal(next.Tokens, want) {
		t.Errorf("c22 tokens = %v, want %v", next.Tokens, want)
	}
	checkStack(t, table, "c22", "c21")
	gone := table.Cards["c20"]
	if gone.Zone != ZonePile || gone.Pile != PileVictory || gone.Parent != "" || gone.Exhausted {
		t.Errorf("c20 = %+v, want in the victory display, ready", gone)
	}
	if gone.Tokens != nil || gone.Status != nil || gone.Mods != nil || gone.X != 0 || gone.Y != 0 || gone.Z != 0 {
		t.Errorf("c20 = %+v, want without counters nor position", gone)
	}
	if got := table.Piles[PileVictory].Cards; !slices.Equal(got, []string{"c20"}) {
		t.Errorf("victory display = %v, want [c20]", got)
	}
}

func TestStageCardToVictoryCarriesVillainCounters(t *testing.T) {
	table := newStageTable() // c20 has 3 damage and tough
	prev := table.Cards["c20"]
	prev.Tokens["thr"] = 2
	prev.Mods = map[string]int{"atk": 1}

	mustApply(t, table, Action{Kind: ActToPile, Card: "c20", Target: PileVictory})

	next := table.Cards["c22"]
	if want := map[string]int{"thr": 2}; !maps.Equal(next.Tokens, want) {
		t.Errorf("c22 tokens = %v, want %v (no damage)", next.Tokens, want)
	}
	if want := map[string]int{"tough": 1}; !maps.Equal(next.Status, want) {
		t.Errorf("c22 status = %v, want %v", next.Status, want)
	}
	if want := map[string]int{"atk": 1}; !maps.Equal(next.Mods, want) {
		t.Errorf("c22 mods = %v, want %v", next.Mods, want)
	}
	if prev.Tokens != nil || prev.Status != nil || prev.Mods != nil {
		t.Errorf("c20 = %+v, want without counters", prev)
	}
}

func TestStageCardToVictoryKeepsTheStack(t *testing.T) {
	tests := []struct {
		name  string
		setUp func(t *testing.T, table *Table)
		want  []string // the stack after the change, its main card first
	}{
		{"main card", func(t *testing.T, table *Table) {
			mustApply(t, table, Action{Kind: ActAttach, Card: "c7", Target: "c20"})
		}, []string{"c22", "c21", "c7"}},
		{"tucked card", func(t *testing.T, table *Table) {
			mustApply(t, table, Action{Kind: ActAttach, Card: "c20", Target: "c1"})
		}, []string{"c1", "c2", "c22", "c21"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			table := newStageTable()
			tt.setUp(t, table)

			mustApply(t, table, Action{Kind: ActToPile, Card: "c20", Target: PileVictory})

			checkStack(t, table, tt.want...)
			checkUniqueZ(t, table)
			if c20 := table.Cards["c20"]; c20.Pile != PileVictory || c20.Parent != "" {
				t.Errorf("c20 = %+v, want in the victory display, tucked under nothing", c20)
			}
		})
	}
}

func TestStageCardToVictoryWrapsAround(t *testing.T) {
	table := newSchemeStageTable()
	stage := table.Stages[0]
	stage.Cards = []string{"c22", "c23", "c20"}

	mustApply(t, table, Action{Kind: ActToPile, Card: "c20", Target: PileVictory})

	if stage.Current != "c22" || !slices.Equal(stage.Cards, []string{"c22", "c23"}) {
		t.Errorf("stage shows %s of %v, want its first card c22 of [c22 c23]", stage.Current, stage.Cards)
	}
}

func TestStageCardToVictoryRemovesItsArrows(t *testing.T) {
	table := newStageTable()
	mustApply(t, table, Action{Kind: ActArrowAdd, Card: "c20", Target: "c7", Seat: 0})

	mustApply(t, table, Action{Kind: ActToPile, Card: "c20", Target: PileVictory})

	if len(table.Arrows) != 0 {
		t.Errorf("arrows = %v, want none", table.Arrows)
	}
}

func TestStageLastCardStaysOutOfTheVictoryDisplay(t *testing.T) {
	table := newStageTable()
	delete(table.Cards, "c22")
	table.Stages[0].Cards = []string{"c20"}
	before := table.clone()

	err := apply(table, Action{Kind: ActToPile, Card: "c20", Target: PileVictory})

	if !errors.Is(err, ErrInvalid) {
		t.Errorf("err = %v, want ErrInvalid", err)
	}
	if !reflect.DeepEqual(before, table) {
		t.Error("the refused action changed the table")
	}
}

// TestStageCardToVictoryRenamesNoCard checks that the cards a stage card
// carries, which follow the next card, get no new id, even those a leaving
// card would drop under their deck.
func TestStageCardToVictoryRenamesNoCard(t *testing.T) {
	table := newStageTable()
	table.Piles["side:p0:sense"] = &Pile{ID: "side:p0:sense", Kind: KindSideDeck, Owner: 0, Discard: "side:p0:sense"}
	table.Cards["c21"].Home = "side:p0:sense"

	if got := table.renamedOnTheWay(Action{Kind: ActToPile, Card: "c20", Target: PileVictory}); len(got) != 0 {
		t.Errorf("renamed on the way = %v, want none", got)
	}
}

func TestGroupRefusesAStageCardToVictory(t *testing.T) {
	f := newDoFixture(t)
	other := f.g.Table.stage(pileKeyScheme).Current
	group := groupOf(ActToPile, "", PileVictory, f.villain(), other)

	if err := f.do("h", group, at(1)); !errors.Is(err, ErrInvalid) {
		t.Errorf("err = %v, want ErrInvalid", err)
	}
	if len(f.g.History.Events) != 0 {
		t.Errorf("a refused group was recorded: %d events", len(f.g.History.Events))
	}
}

func TestStageCardToVictoryHistoryLine(t *testing.T) {
	f := newDoFixture(t)

	f.mustDo(t, "h", Action{Kind: ActToPile, Card: f.villain(), Target: PileVictory}, at(1))

	want := "moved Rhino (stage I) to the victory display and advanced the villain to Rhino (stage II)"
	if got := f.lastLog().Text; got != want {
		t.Errorf("line = %q, want %q", got, want)
	}
	if got, want := cardRefs(f.lastLog()), []pack.FaceRef{rhinoI, rhinoII}; !slices.Equal(got, want) {
		t.Errorf("line refers to %+v, want %+v", got, want)
	}
	checkPartRefs(t, f.cat, f.g.Log)
}

// TestShuffledStageCardToVictoryFollowsItsOrder checks that Mansion Attack's
// rooms come in the order the stage was shuffled in, that the main scheme
// keeps its acceleration on the way, and that an undo and a replay restore
// every step exactly.
func TestShuffledStageCardToVictoryFollowsItsOrder(t *testing.T) {
	cat := packstest.Catalog(t)
	f := &doFixture{g: startedGame(t, DefaultConfig(cat, "mansion_attack")), cat: cat}
	stage := f.g.Table.stage(pileKeyScheme)
	order := slices.Clone(stage.Cards)
	f.mustDo(t, "h", Action{Kind: ActToken, Card: order[0], Name: "thr", Delta: 3}, at(1))
	f.mustDo(t, "h", Action{Kind: ActToken, Card: order[0], Name: "acc", Delta: 1}, at(2))

	f.mustDo(t, "h", Action{Kind: ActToPile, Card: order[0], Target: PileVictory}, at(3))
	before := f.g.Table.clone()
	f.mustDo(t, "h", Action{Kind: ActToPile, Card: order[1], Target: PileVictory}, at(4))

	stage = f.g.Table.stage(pileKeyScheme)
	if stage.Current != order[2] || !slices.Equal(stage.Cards, order[2:]) {
		t.Errorf("stage shows %s of %v, want %s of %v", stage.Current, stage.Cards, order[2], order[2:])
	}
	if want := map[string]int{"acc": 1}; !maps.Equal(f.g.Table.Cards[order[2]].Tokens, want) {
		t.Errorf("third card tokens = %v, want %v", f.g.Table.Cards[order[2]].Tokens, want)
	}
	if got := f.g.Table.Piles[PileVictory].Cards; !slices.Equal(got, order[:2]) {
		t.Errorf("victory display = %v, want %v", got, order[:2])
	}
	checkIntegrity(t, f.g.Table)

	f.mustDo(t, "h", Action{Kind: ActUndo}, at(5))

	if !reflect.DeepEqual(before, f.g.Table) {
		t.Error("the table after the undo differs from the table before the last move")
	}
	checkIntegrity(t, f.g.Table)
	checkReplay(t, f)
}
