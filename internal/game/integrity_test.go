package game

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// checkIntegrity verifies that every card of the table is in exactly one
// place (table, hand, pile or stage zone), that every card id referenced by
// stages, piles, hands, parents, arrows and views exists, that a pile has at
// most one card revealed on it, and that the table cards form laid out stacks
// (see checkStacks).
func checkIntegrity(t *testing.T, table *Table) {
	t.Helper()
	checkStacks(t, table)

	// Where each id is listed: "pile:<id>", "hand:<area>" or "stage:<key>".
	listed := map[string][]string{}
	for id, pile := range table.Piles {
		for _, card := range pile.Cards {
			listed[card] = append(listed[card], "pile:"+id)
		}
	}
	for area, hand := range table.Hands {
		for _, card := range hand {
			listed[card] = append(listed[card], "hand:"+string(area))
		}
	}
	for _, stage := range table.Stages {
		for _, card := range stage.Cards {
			if card != stage.Current {
				listed[card] = append(listed[card], "stage:"+stage.Key)
			}
		}
	}

	revealed := map[string]string{} // card id by the id of the pile it lies revealed on
	for id, c := range table.Cards {
		if c.OnPile == "" {
			continue
		}
		if other, ok := revealed[c.OnPile]; ok {
			t.Errorf("cards %s and %s are both revealed on pile %s", id, other, c.OnPile)
		}
		revealed[c.OnPile] = id
	}
	for id := range listed {
		if _, ok := table.Cards[id]; !ok {
			t.Errorf("card %s is listed in %v but does not exist", id, listed[id])
		}
	}
	for id, c := range table.Cards {
		if c.ID != id {
			t.Errorf("card stored under %s has id %s", id, c.ID)
		}
		places := listed[id]
		var want []string
		switch c.Zone {
		case ZoneTable:
		case ZoneHand:
			// Only the owner's hand may hold a card, any one hand an
			// encounter card.
			want = []string{"hand:" + string(PlayerArea(c.Owner))}
			if c.Owner == NoOwner && len(places) == 1 && strings.HasPrefix(places[0], "hand:") {
				want = places
			}
		case ZonePile:
			want = []string{"pile:" + c.Pile}
		case ZoneStage:
			want = []string{"stage:" + stageKeyOf(table, id)}
		default:
			t.Errorf("card %s is in unknown zone %q", id, c.Zone)
		}
		if !slices.Equal(places, want) {
			t.Errorf("card %s in zone %q is listed in %v, want %v", id, c.Zone, places, want)
		}
		if c.Parent != "" {
			parent, ok := table.Cards[c.Parent]
			if !ok || parent.Zone != ZoneTable || c.Zone != ZoneTable {
				t.Errorf("card %s is tucked under %s, which is not a table card beside it", id, c.Parent)
			}
		}
	}

	for _, stage := range table.Stages {
		current, ok := table.Cards[stage.Current]
		if !ok || current.Zone != ZoneTable || !slices.Contains(stage.Cards, stage.Current) {
			t.Errorf("stage %s shows %s, which is not one of its cards on the table", stage.Key, stage.Current)
		}
	}
	for _, arrow := range table.Arrows {
		for _, id := range []string{arrow.From, arrow.To} {
			if c, ok := table.Cards[id]; !ok || c.Zone != ZoneTable {
				t.Errorf("arrow %+v points at %s, which is not on the table", arrow, id)
			}
		}
	}
	for area, view := range table.Views {
		for _, id := range view.Cards {
			if _, ok := table.Cards[id]; !ok {
				t.Errorf("view of %s lists unknown card %s", area, id)
			}
		}
	}
}

// checkStacks verifies that the table cards form stacks laid out as
// layOutStack does: every card has at most one card tucked directly under it,
// following the cards it is tucked under leads to a main card without a
// cycle, and each tucked card lies beneath the card it is tucked under,
// attachOffsetX to the right of and attachOffsetY below it, except the first
// one under a main card showing a scheme that it reaches past (see
// centresOnScheme), which lies centred on it but not past the top or left
// edge of the table. Every table card has a Z of its own, above 0.
func checkStacks(t *testing.T, table *Table) {
	t.Helper()
	tuckedUnder := map[string]string{}
	zs := map[int]string{}
	for id, c := range table.Cards {
		if c.Zone != ZoneTable {
			continue
		}
		if c.Z < 1 {
			t.Errorf("card %s has Z %d, want positive", id, c.Z)
		}
		if other, ok := zs[c.Z]; ok {
			t.Errorf("cards %s and %s share Z %d", id, other, c.Z)
		}
		zs[c.Z] = id
		if c.Parent == "" {
			continue
		}
		if other, ok := tuckedUnder[c.Parent]; ok {
			t.Errorf("cards %s and %s are both tucked under %s", id, other, c.Parent)
		}
		tuckedUnder[c.Parent] = id
	}
	for id, c := range table.Cards {
		if c.Zone != ZoneTable || c.Parent == "" {
			continue
		}
		depth := 0
		main := c
		for main.Parent != "" && depth <= len(table.Cards) {
			main = table.Cards[main.Parent]
			depth++
		}
		if main.Parent != "" {
			t.Errorf("card %s is in a cycle of tucked cards", id)
			continue
		}
		above := table.Cards[c.Parent]
		wantX, wantY := above.X+attachOffsetX, above.Y+attachOffsetY
		if above == main && centresOnScheme(main, c) {
			mainWidth, mainHeight := tableBox(main)
			width, height := tableBox(c)
			wantX = max(0, main.X+(mainWidth-width)/2)
			wantY = max(0, main.Y+(mainHeight-height)/2)
		}
		if c.X != wantX || c.Y != wantY || c.Z >= above.Z {
			t.Errorf("card %s lies at (%d,%d,%d), want (%d,%d) in the stack of %s, beneath %s (Z %d)",
				id, c.X, c.Y, c.Z, wantX, wantY, main.ID, above.ID, above.Z)
		}
	}
}

// checkHistory verifies the history of g against its events, applied one by
// one to the initial table: the live table (open views aside) and every
// snapshot must equal what their events give.
func checkHistory(t *testing.T, g *Game) {
	t.Helper()
	h := g.History
	snapshots := map[int]*Table{}
	for _, s := range h.Snapshots {
		snapshots[s.Event] = s.Table
	}

	table := h.Initial.clone()
	for i, e := range h.Events {
		if e.live() && !notReplayedKinds[e.Action.Kind] {
			if err := apply(table, e.Action); err != nil {
				t.Errorf("event %d (%s) does not apply to its predecessors: %v", i, e.Action.Kind, err)
				return
			}
		}
		if s, ok := snapshots[i+1]; ok && !reflect.DeepEqual(s, table) {
			t.Errorf("snapshot after %d events differs from its events", i+1)
		}
	}
	if !reflect.DeepEqual(withoutViews(g.Table), table) {
		t.Error("the live table differs from its events")
	}
}

// stageKeyOf returns the key of the stage listing card id, or "".
func stageKeyOf(table *Table, id string) string {
	for _, stage := range table.Stages {
		if slices.Contains(stage.Cards, id) {
			return stage.Key
		}
	}
	return ""
}

func TestIntegrityAfterSetup(t *testing.T) {
	checkIntegrity(t, startedGame(t, rhinoConfig()).Table)
}

func TestIntegrityAfterActions(t *testing.T) {
	f := newDoFixture(t)
	scheme := f.g.Table.stage(pileKeyScheme)
	villain := f.g.Table.stage(pileKeyVillain)
	identity := identityOf(t, f.g, 0)

	f.mustDo(t, "h", Action{Kind: ActDraw, N: 3}, at(1))
	f.mustDo(t, "b", Action{Kind: ActDraw, N: 2}, at(2))
	played := f.g.Table.Hands["p0"][0]
	f.mustDo(t, "h", Action{Kind: ActPlay, Card: played, X: 400, Y: 200}, at(3))
	f.mustDo(t, "h", Action{Kind: ActAttach, Card: played, Target: identity}, at(4))
	f.mustDo(t, "b", Action{Kind: ActReveal}, at(5))
	revealed := f.g.Table.revealedOn(PileEncounter).ID
	f.mustDo(t, "b", Action{Kind: ActArrowAdd, Card: revealed, Target: played}, at(6))
	f.mustDo(t, "h", Action{Kind: ActChooseStage, Stage: villain.Key, Card: villain.Cards[1]}, at(7))
	f.mustDo(t, "h", Action{Kind: ActFlip, Card: scheme.Current}, at(8))
	f.mustDo(t, "b", Action{Kind: ActDeal, Area: "p1", X: 400, Y: 200}, at(9))
	// The identity stays on the table: the card tucked under it goes, with its arrow.
	f.mustDo(t, "h", Action{Kind: ActDiscard, Card: played}, at(10))
	f.mustDo(t, "b", Action{Kind: ActDiscardTop, Pile: PileEncounter, N: 2}, at(11))
	f.mustDo(t, "b", Action{Kind: ActShuffleBack, Pile: PileEncounterDiscard}, at(12))
	f.mustDo(t, "h", Action{Kind: ActSearch, Pile: "deck:p0"}, at(13))
	f.mustDo(t, "h", Action{Kind: ActCloseView, Where: whereShuffle}, at(14))
	checkIntegrity(t, f.g.Table)

	checkHistory(t, f.g)

	for range 3 {
		f.mustDo(t, "h", Action{Kind: ActUndo}, at(20))
		checkIntegrity(t, f.g.Table)
		checkHistory(t, f.g)
	}
	f.mustDo(t, "b", Action{Kind: ActUndo}, at(21))
	checkIntegrity(t, f.g.Table)
	checkHistory(t, f.g)
}

func TestGameJSONRoundTrip(t *testing.T) {
	f := newDoFixture(t)
	f.mustDo(t, "h", Action{Kind: ActExhaust, Card: f.villain()}, at(1))
	f.mustDo(t, "b", Action{Kind: ActDraw, N: 2}, at(2))
	f.mustDo(t, "b", Action{Kind: ActSearch, Pile: PileEncounter}, at(3))
	f.mustDo(t, "h", Action{Kind: ActArrowAdd, Card: f.villain(), Target: identityOf(t, f.g, 0)}, at(4))

	data := mustJSON(t, f.g)
	decoded := &Game{}
	if err := json.Unmarshal([]byte(data), decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if again := mustJSON(t, decoded); again != data {
		t.Errorf("marshal after a round trip differs:\nfirst  %s\nsecond %s", data, again)
	}

	f.g = decoded
	f.mustDo(t, "h", Action{Kind: ActDraw, N: 1}, at(5))
	f.mustDo(t, "h", Action{Kind: ActUndo}, at(6))
	f.mustDo(t, "h", Action{Kind: ActUndo}, at(7))
	if f.g.Table.Cards[f.villain()].Exhausted {
		t.Error("the decoded game did not undo the exhaust")
	}
	if got := len(f.g.Table.Hands["p0"]); got != 0 {
		t.Errorf("p0 holds %d cards after undoing the draw, want 0", got)
	}
	checkIntegrity(t, f.g.Table)
}

// TestEveryResolvableKindIsDescribedOrArranging reads the Kind constants and
// the cases of narrator.describe from the source, so that a new action kind
// cannot silently fall into the untracked default.
func TestEveryResolvableKindIsDescribedOrArranging(t *testing.T) {
	kinds := kindConstants(t, "action.go", "history.go")
	described := describedKinds(t, "narrate.go")
	if len(kinds) == 0 || len(described) == 0 {
		t.Fatalf("found %d kinds and %d described kinds", len(kinds), len(described))
	}

	for name, kind := range kinds {
		// Do handles these itself: they never reach resolve.
		if notReplayedKinds[kind] {
			continue
		}
		isDescribed, isArranging := described[name], arrangingKinds[kind]
		switch {
		case isDescribed && isArranging:
			t.Errorf("%s is both described and arranging", name)
		case !isDescribed && !isArranging:
			t.Errorf("%s is neither described nor arranging", name)
		}
	}
}

// kindConstants returns the constants of type Kind declared in files, by name.
func kindConstants(t *testing.T, files ...string) map[string]Kind {
	t.Helper()
	kinds := map[string]Kind{}
	for _, file := range files {
		parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(parsed, func(n ast.Node) bool {
			spec, ok := n.(*ast.ValueSpec)
			if !ok {
				return true
			}
			if ident, ok := spec.Type.(*ast.Ident); !ok || ident.Name != "Kind" {
				return true
			}
			for i, name := range spec.Names {
				value, err := strconv.Unquote(spec.Values[i].(*ast.BasicLit).Value)
				if err != nil {
					t.Fatal(err)
				}
				kinds[name.Name] = Kind(value)
			}
			return true
		})
	}
	return kinds
}

// describedKinds returns the names of the kinds listed in the cases of
// narrator.describe.
func describedKinds(t *testing.T, file string) map[string]bool {
	t.Helper()
	parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, decl := range parsed.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Name.Name != "describe" {
			continue
		}
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			clause, ok := n.(*ast.CaseClause)
			if !ok {
				return true
			}
			for _, expr := range clause.List {
				if ident, ok := expr.(*ast.Ident); ok {
					names[ident.Name] = true
				}
			}
			return true
		})
	}
	return names
}
