package game

import (
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
	"strings"
	"time"

	"github.com/alexandreroman/intothefray/internal/pack"
)

// Default positions on the table, in table units.
//
// The table is laid out in rows: the villain's row on top, villainRowHeight
// high, then one row of rowHeight per seat (one deck, see seats.go), in seat
// order. Every row starts with its deck and its discard pile, then the
// villain or the identity.
//
// The villain's row is one cursor walking left to right, every position taken
// up to the grid: the classic encounter deck at deckX with its discard pile
// (if the scenario has one), then the scenario decks no stage names, each with
// its discard pile if it has one, then each stage in order, the places of those
// pack.Scenario.ShuffleStages lists shuffled among themselves: its own deck
// group first, then the stage card, then the cards in play laid out "with" it,
// and finally the other cards in play. A scenario deck is as large as the classic
// encounter deck, its discard pile as far right of it as the encounter discard
// pile is; a compact one (see pack.ScenarioDeck.Compact) is 80 by 112, its
// discard pile compactDiscardStepX right of it. A deck group lies pileZoneGap
// after what precedes it; a stage card pileZoneGap after piles and inPlayGap
// after a card; cards in play inPlayGap apart. The classic scenarios have no
// deck group: the villain lies at 300, the main scheme at 460 and the first
// card in play at 660. The active counter lies under its stage card,
// activeGap below it.
//
// In a player's row, the villain's place is the identity's. A
// hero with side decks lays them out after its discard pile, each followed by
// its own discard pile if it has one, sidePileStepX apart as the deck and the
// discard pile are. The identity then lies pileZoneGap after the end of the
// last pile, taken up to the grid: without side piles, it sits at 300. The
// cards the hero's set starts in play (Spectrum's energy forms) follow the
// identity, inPlayGap apart as cards in play are.
// In a game of two seats or more, the first player token lies right of the
// first player's identity, or of the last card in play after it, inPlayGap
// past it, centred on the identity's height (firstPlayerSpot); a single seat
// has no token.
// Things sit rowContentY below the top of their row, leaving room for the
// client's owner label above the piles. Out-of-play piles (victory display, scenario areas,
// set-aside cards) keep a position for the model, on the first pile of their row (outOfPlayX), but
// the client never draws them.
//
// The villain's row is taller so that it reads apart from the players' rows
// and holds a row of cards laid under the villain's: about 1.6 portrait card
// heights (253 units, keeping the rows on the 10-unit grid) lie empty between
// its cards and the owner label of the first player's row, the active counter
// in that band. A player's row is tight: under its portrait cards, 33 units
// hold an exhausted card, turned 15° and so about 12 units lower, and the
// owner frame, 10 units past the piles, on the 10-unit grid. The client
// draws its rows from the same bands, in both of its views
// (web/src/table/rows.ts).
const (
	villainRowHeight = 440
	rowHeight        = 220
	rowContentY      = 30

	// portraitWidth and portraitHeight are the size of a portrait card, and
	// so of a pile; landscapeWidth is the width of a landscape card, such as
	// a main scheme.
	portraitWidth  = 112
	portraitHeight = 157
	landscapeWidth = 157
	// pileZoneGap is the room between the last pile of a row and the
	// cards in play after it.
	pileZoneGap = 50
	// inPlayGap is the room between two cards in play, the same for the
	// cards the setup puts in play and the cards played from the hand or a
	// pile box (SLOT_GAP and freeSlot, web/src/table/layout.ts). Turned 15°
	// when exhausted, a portrait card reaches about 18 further on each side:
	// 40 lets two neighbours both be exhausted without overlapping.
	inPlayGap = 40
	// The first player token is 84 by 70 (FIRST_PLAYER_BOX,
	// web/src/table/layout.ts): firstPlayerTokenHeight is its height.
	firstPlayerTokenHeight = 70
	// activeGap is the room between the bottom of a stage card and the
	// active counter under it, 70 by 70 (web/src/table/layout.ts). It puts
	// the counter's top on the grid, at 210, 13 units clear of the owner
	// frame of the encounter piles, which reaches 10 units past them, and
	// leaves the counter in the empty band of the villain's row.
	activeGap = 23
	// activeOffsetX takes the active counter under its stage card to the grid: 20 on a 112 wide card puts the 70
	// wide counter's centre at 55, not 56.
	activeOffsetX = 20

	deckX      = 0
	discardX   = 130
	outOfPlayX = 0

	// A compact scenario deck is compactWidth wide, and its discard pile lies compactDiscardStepX right of it.
	compactWidth        = 80
	compactDiscardStepX = 100

	sidePileStepX = 130
)

// villainRow is the row of the villain; a seat's row is playerRow.
const villainRow = 0

// playerRow returns the row of seat.
func playerRow(seat int) int {
	return seat + 1
}

// rowY returns the y of the things lying in a row.
func rowY(row int) int {
	return rowTop(row) + rowContentY
}

// rowTop returns the y of the top of a row.
func rowTop(row int) int {
	if row == villainRow {
		return 0
	}
	return villainRowHeight + rowHeight*(row-1)
}

// mainSchemeStageLabel labels the stage of the chosen main scheme set, keyed
// pack.MainSchemeStage.
const mainSchemeStageLabel = "Main scheme"

// Start builds the table with the standard setup and begins the game. No
// opening hand is drawn: players draw their own, since some heroes and cards
// change it. The Starting cards of each deck (see pack.Card.Starting) are the
// only cards setup puts in a hand: the player may add them to it before
// drawing, and discards them by hand if they would rather not. All the
// randomness of the game, setup and actions alike, derives
// from seed, so that the game can be replayed (see Replay).
func (g *Game) Start(hostToken string, cat *pack.Catalog, seed uint64, now time.Time) error {
	if err := g.requireHost(hostToken); err != nil {
		return err
	}
	if err := g.requireLobby(); err != nil {
		return err
	}
	if g.Config.Scenario == "" {
		return invalid("no scenario is configured")
	}
	for _, p := range g.Players {
		if !p.ready() {
			return invalid("%s is missing a deck", p.Name)
		}
	}

	// The table is built apart so that a failed setup leaves the lobby intact.
	seats := g.seatCount()
	b := &tableBuilder{cat: cat, rng: setupRNG(seed), table: newEmptyTable(seats), seats: seats}
	scenario, err := b.setupScenario(g.Config)
	if err != nil {
		return err
	}
	for i, p := range g.Players {
		for slot, seat := range g.seatsOf(i) {
			if err := b.setupPlayer(seat, p.Decks[slot]); err != nil {
				return fmt.Errorf("%s: %w", p.Name, err)
			}
		}
	}
	if b.table.Piles[PileEncounter] != nil {
		b.shuffle(PileEncounter)
	}
	// Side decks and set-aside cards draw their random numbers after the
	// main decks and the encounter deck, so that they leave the order and
	// the card ids of everything else the same for a seed.
	for i, p := range g.Players {
		for slot, seat := range g.seatsOf(i) {
			if err := b.setupSideCards(seat, p.Decks[slot]); err != nil {
				return fmt.Errorf("%s: %w", p.Name, err)
			}
		}
	}

	// The scenario decks draw theirs last, for the same reason.
	if err := b.setupScenarioDecks(scenario); err != nil {
		return err
	}

	host := g.player(hostToken)
	modulars, err := setNames(cat, g.Config.Modulars)
	if err != nil {
		return err
	}
	description := strings.Join(append([]string{scenario.Name}, modulars...), ", ")

	g.Table = b.table
	g.History = newHistory(seed, b.table, now)
	g.Phase = PhasePlaying
	g.Log = append(g.Log, LogEntry{
		Who:   host.Name,
		Color: host.Color,
		Text:  fmt.Sprintf("started the game (%s)", description),
		At:    now,
	})
	return nil
}

func setNames(cat *pack.Catalog, codes []string) ([]string, error) {
	names := make([]string, 0, len(codes))
	for _, code := range codes {
		set, ok := cat.Set(code)
		if !ok {
			return nil, invalid("unknown set %q", code)
		}
		names = append(names, set.Name)
	}
	return names, nil
}

// newEmptyTable returns a table with every pile of the villain and of every
// seat, all empty. It has no first player token: setupPlayer places one beside
// the identity of seat 0, past the cards its hero's set starts in play, when
// the game has several seats. Table cards take Zs from 1 up: the web app
// renders a card's Z as its z-index.
func newEmptyTable(seatCount int) *Table {
	t := &Table{
		Cards: map[string]*Card{},
		Piles: map[string]*Pile{},
		Hands: map[Area][]string{},
		NextZ: 1,
	}
	villainY := rowY(villainRow)
	t.addPile(PileEncounter, KindEncounter, NoOwner, deckX, villainY)
	t.addPile(PileEncounterDiscard, KindEncounterDiscard, NoOwner, discardX, villainY)
	t.addPile(PileVictory, KindVictory, NoOwner, outOfPlayX, villainY)
	t.addPile(PileScenarioAside, KindAside, NoOwner, outOfPlayX, villainY)

	for seat := range seatCount {
		area := PlayerArea(seat)
		y := rowY(playerRow(seat))
		t.addPile(playerDeckID(area), KindDeck, seat, deckX, y)
		t.addPile(playerDiscardID(area), KindDiscard, seat, discardX, y)
		t.addPile(playerAsideID(area), KindAside, seat, outOfPlayX, y)
		t.Hands[area] = []string{}
	}
	return t
}

func (t *Table) addPile(id string, kind PileKind, owner int, x, y int) *Pile {
	pile := &Pile{ID: id, Kind: kind, Owner: owner, X: x, Y: y, Cards: []string{}}
	t.Piles[id] = pile
	return pile
}

// tableBuilder creates the cards of a new table.
type tableBuilder struct {
	cat   *pack.Catalog
	rng   *rand.Rand
	table *Table
	// seats is the number of seats at the table.
	seats int
	// inPlayRight is the right edge of the last thing put in the villain's
	// row (a pile, a stage card or a card in play), 0 before the first one.
	inPlayRight int
	// lastPile tells that the last thing put in the villain's row is a pile.
	lastPile bool
	// apart holds the codes of the cards the scenario places apart: its
	// stage cards, its cards in play and its set-aside cards. The scenario
	// decks and the piles of the encounter sets leave them out.
	apart map[string]bool
	// modulars holds the codes of the modular sets the host picked, which
	// bring the scenario decks their modular cards (see
	// pack.ScenarioDeck.ModularCards).
	modulars []string
	// selfContained tells that the scenario uses only its own cards: heroes
	// bring no obligation and no nemesis set.
	selfContained bool
	// noObligations tells that heroes bring no obligation, while their nemesis
	// sets are set aside as usual (see pack.Scenario.NoObligations).
	noObligations bool
}

// newCard creates one card instance. The code may be any alias; the card
// gets the canonical code. It is not placed anywhere yet.
func (b *tableBuilder) newCard(code string, owner int, home string) (*Card, pack.Card, error) {
	def, err := b.def(code)
	if err != nil {
		return nil, pack.Card{}, err
	}
	c := &Card{
		ID:     newCardID(b.table, b.rng, nil),
		Code:   def.Code,
		Shapes: faceShapes(def.Faces),
		Back:   def.Back,
		Owner:  owner,
		Home:   home,
	}
	b.table.Cards[c.ID] = c
	return c, def, nil
}

// faceShapes returns the shape of each of faces (see Card.Shapes).
func faceShapes(faces []pack.Face) []FaceShape {
	shapes := make([]FaceShape, len(faces))
	for i, face := range faces {
		shapes[i] = FaceShape{Size: face.Size, Scheme: pack.IsSchemeFace(face.Type)}
	}
	return shapes
}

// newEncounterCard creates a card of the encounter deck's owner: nobody.
func (b *tableBuilder) newEncounterCard(code string) (*Card, pack.Card, error) {
	return b.newCard(code, NoOwner, PileEncounter)
}

// pushToPile puts a new card on top of a pile.
func (b *tableBuilder) pushToPile(pileID string, c *Card) {
	b.table.pushOnPile(b.table.Piles[pileID], c)
}

// placeOnTable puts a new card on the table, face up on the given face, with
// no tokens: players place the starting threat by hand.
func (b *tableBuilder) placeOnTable(c *Card, face int, x, y int) {
	c.Face = face
	b.table.placeOnTable(c, x, y)
}

// addSetToPile creates every copy of every card of a set, owned by nobody,
// and puts them on pileID. Cards whose canonical code is in skip are left out.
func (b *tableBuilder) addSetToPile(setCode, pileID string, skip map[string]bool) error {
	return b.addSetCards(setCode, NoOwner, PileEncounter, pileID, skip)
}

// addSetCards creates every copy of every card of a set, with the given owner
// and home, and puts them on pileID. Cards whose canonical code is in skip are
// left out.
func (b *tableBuilder) addSetCards(setCode string, owner int, home, pileID string, skip map[string]bool) error {
	set, ok := b.cat.Set(setCode)
	if !ok {
		return invalid("unknown set %q", setCode)
	}
	return b.addCards(set.Cards, owner, home, pileID, skip)
}

// addCards creates every copy of the cards codes lists, with the given owner
// and home, and puts them on pileID in that order. Cards whose canonical code
// is in skip are left out.
func (b *tableBuilder) addCards(codes []string, owner int, home, pileID string, skip map[string]bool) error {
	for _, code := range codes {
		def, err := b.def(code)
		if err != nil {
			return err
		}
		if skip[def.Code] {
			continue
		}
		for range def.Quantity {
			c, _, err := b.newCard(def.Code, owner, home)
			if err != nil {
				return err
			}
			b.pushToPile(pileID, c)
		}
	}
	return nil
}

// def returns the catalog card of any card alias, or an ErrInvalid error.
func (b *tableBuilder) def(code string) (pack.Card, error) {
	def, _, err := b.cat.Card(code)
	if err != nil {
		return pack.Card{}, fmt.Errorf("%w: %w", ErrInvalid, err)
	}
	return def, nil
}

// canonical returns the canonical code of any card alias.
func (b *tableBuilder) canonical(code string) (string, error) {
	def, err := b.def(code)
	if err != nil {
		return "", err
	}
	return def.Code, nil
}

// setupScenario creates the villain's row: scenario decks, stages, starting
// cards, set-aside cards and the classic encounter deck, if the scenario has
// one. The classic deck stays unshuffled until the obligations of the heroes
// have joined it; the scenario decks are filled later (see setupScenarioDecks).
func (b *tableBuilder) setupScenario(cfg LobbyConfig) (pack.Scenario, error) {
	scenario, ok := b.cat.Scenario(cfg.Scenario)
	if !ok {
		return pack.Scenario{}, invalid("unsupported scenario %q", cfg.Scenario)
	}
	start, ok := scenario.Start[cfg.Difficulty]
	if !ok {
		return pack.Scenario{}, invalid("scenario %q has no %s setup", scenario.ID, cfg.Difficulty)
	}
	// A scenario played with main schemes takes its main scheme from the
	// chosen main scheme set.
	schemeSet := mainSchemeSet(b.cat, cfg)
	if len(scenario.MainSchemes) > 0 && schemeSet == "" {
		return pack.Scenario{}, invalid("no main scheme set is chosen")
	}

	// Cards the scenario places itself and so stay out of the encounter deck
	// and the scenario decks.
	apart, err := b.placedApart(scenario, start)
	if err != nil {
		return pack.Scenario{}, err
	}
	b.apart = apart
	b.modulars = cfg.Modulars
	b.selfContained = scenario.SelfContained
	b.noObligations = scenario.NoObligations

	// The scenario's own out-of-play areas lie with the victory display.
	for _, area := range scenario.Areas {
		pile := b.table.addPile(scenarioAreaID(area.Key), KindScenarioArea, NoOwner, outOfPlayX, rowY(villainRow))
		pile.Label = area.Label
	}

	classic := !slices.ContainsFunc(scenario.Decks, func(d pack.ScenarioDeck) bool { return d.Encounter })
	// The encounter sets the scenario requires join the classic encounter
	// deck only.
	if !classic && len(scenario.Sets) > 0 {
		return pack.Scenario{}, invalid("scenario %q has encounter sets but no classic encounter deck", scenario.ID)
	}
	// The sets it sets aside whole are shuffled into that deck only.
	if !classic && len(scenario.SetsAside) > 0 {
		return pack.Scenario{}, invalid("scenario %q sets sets aside but has no classic encounter deck", scenario.ID)
	}
	if classic {
		b.inPlayRight = discardX + portraitWidth
		b.lastPile = true
	} else {
		delete(b.table.Piles, PileEncounter)
		delete(b.table.Piles, PileEncounterDiscard)
	}

	// Decks no stage names come first, then each stage with its own deck.
	for _, deck := range scenario.Decks {
		if !slices.ContainsFunc(scenario.Piles, func(p pack.Pile) bool { return p.Deck == deck.Key }) {
			b.addDeckGroup(deck, start.Decks[deck.Key].Face)
		}
	}
	// The active counter starts at a place of the listed row, whichever stage
	// the shuffle puts there.
	activePlace := slices.IndexFunc(scenario.Piles, func(p pack.Pile) bool { return p.Key == scenario.Active })
	inPlay := make([]bool, len(start.InPlay))
	for place, pile := range b.shuffleStages(scenario.Piles, scenario.ShuffleStages) {
		// The cards of a stage are at home in its scenario deck, if it has
		// one, else in the classic encounter deck.
		home := PileEncounter
		if pile.Deck != "" {
			i := slices.IndexFunc(scenario.Decks, func(d pack.ScenarioDeck) bool { return d.Key == pile.Deck })
			if i < 0 {
				return pack.Scenario{}, invalid("stage %q has no deck %q", pile.Key, pile.Deck)
			}
			deck := scenario.Decks[i]
			b.addDeckGroup(deck, start.Decks[deck.Key].Face)
			home, _ = scenarioDeckIDs(deck.Key, deck.Encounter)
		}
		stageCard, err := b.setupStage(pile, home, start.Top[pile.Key])
		if err != nil {
			return pack.Scenario{}, err
		}
		if place == activePlace {
			b.table.Active = &Point{
				X: stageCard.X + activeOffsetX,
				Y: rowY(villainRow) + portraitHeight + activeGap,
			}
		}
		for i, ref := range start.InPlay {
			if ref.With != pile.Key {
				continue
			}
			if _, err := b.putInPlay(ref, home); err != nil {
				return pack.Scenario{}, err
			}
			inPlay[i] = true
		}
	}
	if scenario.Active != "" && b.table.Active == nil {
		return pack.Scenario{}, invalid("no stage %q for the active counter", scenario.Active)
	}
	// The chosen main scheme set, if any, sets the main scheme, after the
	// curated stages. Only such scenarios draw the ids of its cards here, so
	// the others keep the same card ids for a seed.
	var schemes map[string]bool
	if schemeSet != "" {
		var err error
		schemes, err = b.setupMainScheme(schemeSet)
		if err != nil {
			return pack.Scenario{}, err
		}
	}
	for i, ref := range start.InPlay {
		if inPlay[i] {
			continue
		}
		if ref.With != "" {
			return pack.Scenario{}, invalid("card %s is with no stage %q", ref.Card, ref.With)
		}
		if _, err := b.putInPlay(ref, PileEncounter); err != nil {
			return pack.Scenario{}, err
		}
	}
	// The cards set aside at this difficulty only come after the scenario's
	// own, so a scenario without any draws the same card ids for a seed.
	setAside := slices.Concat(scenario.SetAside, start.SetAside)
	for _, code := range setAside {
		c, _, err := b.newEncounterCard(code)
		if err != nil {
			return pack.Scenario{}, err
		}
		b.pushToPile(PileScenarioAside, c)
	}

	// The sets the scenario requires, then those it sets aside whole, come
	// right after the villain set, so a scenario without any draws the same
	// card ids for a seed.
	encounterSets := []string{scenario.VillainSet}
	encounterSets = append(encounterSets, scenario.Sets...)
	encounterSets = append(encounterSets, scenario.SetsAside...)
	encounterSets = append(encounterSets, cfg.Modulars...)
	if cfg.Standard != "" {
		encounterSets = append(encounterSets, cfg.Standard)
	}
	if cfg.Expert != "" {
		encounterSets = append(encounterSets, cfg.Expert)
	}

	// Each set the scenario sets aside whole, as Mister Sinister's Flight,
	// gets a set-aside pile of its own. So does each modular set the host
	// picks, but a main scheme set, in a scenario that sets its modular sets
	// aside, as The Hood's does.
	asideSets := map[string]bool{}
	for _, setCode := range scenario.SetsAside {
		asideSets[setCode] = true
	}
	if scenario.ModularsAside {
		for _, setCode := range cfg.Modulars {
			if setCode != schemeSet {
				asideSets[setCode] = true
			}
		}
	}

	// Cards each set leaves out of its pile, the encounter deck or its own
	// set-aside pile, by set code, besides the cards the scenario places
	// apart, which every set leaves out (Operation Zero Tolerance, in play,
	// stays out of the deck with the rest of its required set): the main
	// schemes setup takes from the main scheme set, and the cards each set
	// starts in play or sets aside itself.
	skips := map[string]map[string]bool{}
	for _, setCode := range encounterSets[1:] {
		set, ok := b.cat.Set(setCode)
		if !ok {
			return pack.Scenario{}, invalid("unknown set %q", setCode)
		}
		// A set aside whole keeps its Setup cards too.
		var inPlay []pack.FaceRef
		if !asideSets[setCode] {
			inPlay = set.InPlay[cfg.Difficulty]
		}
		placed, err := b.placeSetCards(set, inPlay)
		if err != nil {
			return pack.Scenario{}, err
		}
		if setCode == schemeSet {
			maps.Copy(placed, schemes)
		}
		skips[setCode] = placed
	}

	if !classic {
		return scenario, b.requireNoVillainLeftover(scenario.VillainSet)
	}
	// The cards the scenario decks take stay out of the classic encounter
	// deck too. They are not added to apart, which the scenario decks
	// themselves leave out.
	taken, err := b.scenarioDeckCodes(scenario)
	if err != nil {
		return pack.Scenario{}, err
	}
	for _, setCode := range encounterSets {
		skip := map[string]bool{}
		maps.Copy(skip, apart)
		maps.Copy(skip, skips[setCode])
		maps.Copy(skip, taken)
		pileID := PileEncounter
		if asideSets[setCode] {
			pileID, err = b.addModularAsidePile(setCode)
			if err != nil {
				return pack.Scenario{}, err
			}
		}
		if err := b.addSetToPile(setCode, pileID, skip); err != nil {
			return pack.Scenario{}, err
		}
	}
	return scenario, nil
}

// shuffleStages returns stages with those keys lists shuffled among their own
// places, the others left where they are. Without keys, it draws no random
// number, so the scenarios that shuffle no stage keep the same card ids for a
// seed. The stages belong to the shared catalog, so a copy is shuffled.
func (b *tableBuilder) shuffleStages(stages []pack.Pile, keys []string) []pack.Pile {
	if len(keys) == 0 {
		return stages
	}
	var places []int
	for place, stage := range stages {
		if slices.Contains(keys, stage.Key) {
			places = append(places, place)
		}
	}
	shuffled := slices.Clone(stages)
	b.rng.Shuffle(len(places), func(i, j int) {
		first, second := places[i], places[j]
		shuffled[first], shuffled[second] = shuffled[second], shuffled[first]
	})
	return shuffled
}

// placedApart returns the canonical codes of the cards the scenario places
// itself at the difficulty of start, which stay out of the pile of every set
// and of every scenario deck: the cards of its stages, those start puts in
// play, and those it sets aside at every difficulty. A card another difficulty
// sets aside, and this one does not, is out of the game: Standard Kang's later
// versions in an Expert game. Packgen checks the deck starts against the same
// cards.
func (b *tableBuilder) placedApart(scenario pack.Scenario, start pack.Start) (map[string]bool, error) {
	var codes []string
	for _, pile := range scenario.Piles {
		codes = append(codes, pile.Cards...)
	}
	for _, ref := range start.InPlay {
		codes = append(codes, ref.Card)
	}
	codes = append(codes, scenario.AllSetAside()...)

	apart := map[string]bool{}
	for _, code := range codes {
		canonical, err := b.canonical(code)
		if err != nil {
			return nil, err
		}
		apart[canonical] = true
	}
	return apart, nil
}

// addModularAsidePile lays out the pile of the set with code setCode, set aside
// whole: a modular set the host picks or a set of the scenario's own. The pile
// is labelled with the set's name and lies where the scenario's set-aside pile
// lies. It returns the id of the pile (see modularAsideID). Its cards stay at
// home in the encounter deck, which a shuffle-in of the pile takes them back
// to.
func (b *tableBuilder) addModularAsidePile(setCode string) (string, error) {
	set, ok := b.cat.Set(setCode)
	if !ok {
		return "", invalid("unknown set %q", setCode)
	}
	id := modularAsideID(setCode)
	pile := b.table.addPile(id, KindAside, NoOwner, outOfPlayX, rowY(villainRow))
	pile.Label = set.Name
	return id, nil
}

// scenarioDeckCodes returns the canonical codes of the cards the scenario
// decks take: the cards of their sets and the cards they list (see
// listedDeckCards).
func (b *tableBuilder) scenarioDeckCodes(scenario pack.Scenario) (map[string]bool, error) {
	codes := map[string]bool{}
	for _, deck := range scenario.Decks {
		listed, err := b.listedDeckCards(deck)
		if err != nil {
			return nil, err
		}
		for _, setCode := range deck.Sets {
			set, ok := b.cat.Set(setCode)
			if !ok {
				return nil, invalid("unknown set %q", setCode)
			}
			listed = append(listed, set.Cards...)
		}
		for _, code := range listed {
			canonical, err := b.canonical(code)
			if err != nil {
				return nil, err
			}
			codes[canonical] = true
		}
	}
	return codes, nil
}

// listedDeckCards returns the codes of the cards deck lists: its cards, then its
// modular cards whose set the host picked.
func (b *tableBuilder) listedDeckCards(deck pack.ScenarioDeck) ([]string, error) {
	listed := slices.Clone(deck.Cards)
	for _, code := range deck.ModularCards {
		def, err := b.def(code)
		if err != nil {
			return nil, err
		}
		if slices.Contains(b.modulars, def.Set) {
			listed = append(listed, def.Code)
		}
	}
	return listed, nil
}

// setupMainScheme sets up the main scheme cards of a main scheme set, in set
// order. A single main scheme makes a stage, on its face 0 on the table.
// Several main schemes, which the players place in their play areas (one
// each, for Protection Racket), go on their face 0 to the scenario's set-aside
// pile instead: a stage card that is not current cannot leave its stage. It
// returns the canonical codes of the main schemes, which stay out of the
// encounter deck.
func (b *tableBuilder) setupMainScheme(setCode string) (map[string]bool, error) {
	set, ok := b.cat.Set(setCode)
	if !ok {
		return nil, invalid("unknown set %q", setCode)
	}
	var codes []string
	schemes := map[string]bool{}
	for _, code := range set.Cards {
		def, err := b.def(code)
		if err != nil {
			return nil, err
		}
		if len(def.Faces) > 0 && def.Faces[0].Type == pack.FaceTypeMainScheme {
			codes = append(codes, def.Code)
			schemes[def.Code] = true
		}
	}
	if len(codes) == 0 {
		return nil, invalid("set %q has no main scheme", setCode)
	}

	if len(codes) > 1 {
		for _, code := range codes {
			c, _, err := b.newEncounterCard(code)
			if err != nil {
				return nil, err
			}
			b.pushToPile(PileScenarioAside, c)
		}
		return schemes, nil
	}

	pile := pack.Pile{Key: pack.MainSchemeStage, Label: mainSchemeStageLabel, Cards: codes}
	top := pack.FaceRef{Card: codes[0], Face: 0}
	if _, err := b.setupStage(pile, PileEncounter, top); err != nil {
		return nil, err
	}
	return schemes, nil
}

// requireNoVillainLeftover fails if the villain set has a card the scenario
// did not place apart: without a classic encounter deck, it would go nowhere.
func (b *tableBuilder) requireNoVillainLeftover(setCode string) error {
	set, ok := b.cat.Set(setCode)
	if !ok {
		return invalid("unknown set %q", setCode)
	}
	for _, code := range set.Cards {
		canonical, err := b.canonical(code)
		if err != nil {
			return err
		}
		if !b.apart[canonical] {
			return invalid("card %s of set %q has no place, the scenario has no encounter deck", canonical, setCode)
		}
	}
	return nil
}

// addDeckGroup lays out the piles of a scenario deck at the cursor of the
// villain's row: the deck, then its own discard pile, if it has one, right of
// it. They take the size and spacing of the classic encounter piles, or are
// compact when the deck is (see pack.ScenarioDeck.Compact). The deck records
// where its cards are discarded (see Pile.Discard): to its own discard pile,
// to the encounter discard pile, its owner's, by default, to its own bottom
// for the rule "bottom", or nowhere for the rule "none" or when the scenario
// has no classic encounter deck (setupScenario then removes that pile before
// laying out the decks). The deck also records face, the face its cards enter
// the table on at this difficulty (see Pile.Face).
func (b *tableBuilder) addDeckGroup(deck pack.ScenarioDeck, face int) {
	deckID, discardID := scenarioDeckIDs(deck.Key, deck.Encounter)
	deckKind, discardKind := KindScenarioDeck, KindScenarioDiscard
	if deck.Encounter {
		deckKind, discardKind = KindEncounter, KindEncounterDiscard
	}
	width, discardStepX := portraitWidth, discardX-deckX
	if deck.Compact {
		width, discardStepX = compactWidth, compactDiscardStepX
	}
	y := rowY(villainRow)
	x := b.slot(width, pileZoneGap)
	pile := b.table.addPile(deckID, deckKind, NoOwner, x, y)
	pile.Label, pile.Compact = deck.Label, deck.Compact
	switch deck.Discard {
	case pack.DiscardOwn:
		discard := b.table.addPile(discardID, discardKind, NoOwner, x+discardStepX, y)
		discard.Label, discard.Compact = deck.Label, deck.Compact
		b.inPlayRight = discard.X + width
		pile.Discard = discardID
	case pack.DiscardOwner:
		if _, ok := b.table.Piles[PileEncounterDiscard]; ok {
			pile.Discard = PileEncounterDiscard
		}
	case pack.DiscardBottom:
		pile.Discard = deckID
	}
	b.lastPile = true
	pile.Face = face
}

// slot returns the x of the next thing of width w in the villain's row: gap
// past the last one, taken up to the grid, or the row's left edge when it is
// the first.
func (b *tableBuilder) slot(w, gap int) int {
	x := 0
	if b.inPlayRight > 0 {
		x = ceilToGrid(b.inPlayRight + gap)
	}
	b.inPlayRight = x + w
	b.lastPile = false
	return x
}

// setupScenarioDecks fills the scenario decks (see fillScenarioDeck). Once they
// all hold their cards, those that draw cards from another one do so (see
// drawCards) and are shuffled with them.
func (b *tableBuilder) setupScenarioDecks(scenario pack.Scenario) error {
	for _, deck := range scenario.Decks {
		if err := b.fillScenarioDeck(deck); err != nil {
			return err
		}
	}
	for _, deck := range scenario.Decks {
		if deck.Drawn == nil {
			continue
		}
		deckID, _ := scenarioDeckIDs(deck.Key, deck.Encounter)
		if err := b.drawCards(*deck.Drawn, deckID); err != nil {
			return err
		}
		b.shuffle(deckID)
	}
	return nil
}

// fillScenarioDeck creates the cards of a scenario deck: every copy of the
// cards of its sets, then of the cards it lists (see listedDeckCards), but
// those the scenario placed apart. The deck is shuffled unless it is ordered,
// in which case its first listed card ends on top.
func (b *tableBuilder) fillScenarioDeck(deck pack.ScenarioDeck) error {
	deckID, _ := scenarioDeckIDs(deck.Key, deck.Encounter)
	for _, setCode := range deck.Sets {
		if err := b.addSetCards(setCode, NoOwner, deckID, deckID, b.apart); err != nil {
			return err
		}
	}
	listed, err := b.listedDeckCards(deck)
	if err != nil {
		return err
	}
	if err := b.addCards(listed, NoOwner, deckID, deckID, b.apart); err != nil {
		return err
	}
	if deck.Ordered {
		slices.Reverse(b.table.Piles[deckID].Cards)
	} else {
		b.shuffle(deckID)
	}
	return nil
}

// drawCards moves the cards drawn describes to the scenario deck with pile id
// deckID, where they are at home from then on: one card of each group, picked
// at random among those the deck they come from holds. Nothing tells the
// players which cards were drawn. Only a deck that draws cards calls it, so the
// scenarios without any draw no random number for it and keep the same card ids
// for a seed.
func (b *tableBuilder) drawCards(drawn pack.DrawnCards, deckID string) error {
	// Packgen lets no encounter deck draw cards or have cards drawn from it.
	fromID, _ := scenarioDeckIDs(drawn.From, false)
	from, ok := b.table.Piles[fromID]
	if !ok {
		return invalid("no scenario deck %q to draw cards from", drawn.From)
	}
	for _, group := range drawn.OneOf {
		var codes []string
		for _, code := range group {
			canonical, err := b.canonical(code)
			if err != nil {
				return err
			}
			codes = append(codes, canonical)
		}
		var candidates []string
		for _, id := range from.Cards {
			if slices.Contains(codes, b.table.Cards[id].Code) {
				candidates = append(candidates, id)
			}
		}
		if len(candidates) == 0 {
			return invalid("scenario deck %q holds none of the cards %v to draw", drawn.From, group)
		}

		card := b.table.Cards[candidates[b.rng.IntN(len(candidates))]]
		from.Cards = slices.DeleteFunc(from.Cards, func(id string) bool { return id == card.ID })
		card.Home = deckID
		b.pushToPile(deckID, card)
	}
	return nil
}

// placeSetCards puts the given cards of set in play (its "Setup." cards at
// this difficulty, none for a set the scenario sets aside whole) in the
// villain's row, after the cards already in play, then every copy of the
// cards the set sets aside (Dreadpool's, for Crisis of Infinite Deadpools) on
// the scenario's set-aside pile. Only a set that lists set-aside cards draws
// ids for them, so the others keep the same card ids for a seed. It returns
// the canonical codes it placed, which stay out of the set's pile.
func (b *tableBuilder) placeSetCards(set pack.Set, inPlay []pack.FaceRef) (map[string]bool, error) {
	placed := map[string]bool{}
	for _, ref := range inPlay {
		c, err := b.putInPlay(ref, PileEncounter)
		if err != nil {
			return nil, err
		}
		placed[c.Code] = true
	}
	for _, code := range set.SetAside {
		def, err := b.def(code)
		if err != nil {
			return nil, err
		}
		// Every copy goes aside, as both copies of 'Pool-ized do: placed
		// keeps all of them out of the set's pile.
		for range def.Quantity {
			c, _, err := b.newEncounterCard(def.Code)
			if err != nil {
				return nil, err
			}
			b.pushToPile(PileScenarioAside, c)
			placed[c.Code] = true
		}
	}
	return placed, nil
}

// setupStage creates the cards of one stage pile. The card named by top goes
// to the table on its start face; the others wait in the stage zone. A stage
// that shuffles (see pack.Pile.Shuffle) is marked Shuffled and has its cards
// after the first in an order the builder's rng draws; one that does not draws
// no random number for it, so the card ids of the other scenarios stay the
// same for a seed. Its cards have home as their home. It returns the card on
// the table.
func (b *tableBuilder) setupStage(pile pack.Pile, home string, top pack.FaceRef) (*Card, error) {
	topCode, err := b.canonical(top.Card)
	if err != nil {
		return nil, err
	}

	stage := &Stage{Key: pile.Key, Label: pile.Label}
	var current *Card
	for _, code := range pile.Cards {
		c, def, err := b.newCard(code, NoOwner, home)
		if err != nil {
			return nil, err
		}
		stage.Cards = append(stage.Cards, c.ID)

		if c.Code != topCode {
			c.Zone = ZoneStage
			continue
		}
		gap := inPlayGap
		if b.lastPile {
			gap = pileZoneGap
		}
		x, err := b.slotFor(def, top.Face, gap)
		if err != nil {
			return nil, err
		}
		b.placeOnTable(c, top.Face, x, rowY(villainRow))
		stage.Current = c.ID
		stage.Villain = def.IsVillain()
		current = c
	}
	if current == nil {
		return nil, invalid("stage %q has no card %s", pile.Key, top.Card)
	}
	if pile.Shuffle {
		stage.Shuffled = true
		rest := stage.Cards[1:]
		b.rng.Shuffle(len(rest), func(i, j int) { rest[i], rest[j] = rest[j], rest[i] })
	}
	b.table.Stages = append(b.table.Stages, stage)
	return current, nil
}

// slotFor is slot for the given face of a card.
func (b *tableBuilder) slotFor(def pack.Card, face, gap int) (int, error) {
	if face < 0 || face >= len(def.Faces) {
		return 0, invalid("card %s has no face %d", def.Code, face)
	}
	return b.slot(cardWidth(def.Faces[face].Size), gap), nil
}

// putInPlay creates a starting card and puts it in the villain's row, inPlayGap
// past the right edge of the previous thing, taken up to the grid. The card has
// home as its home.
func (b *tableBuilder) putInPlay(ref pack.FaceRef, home string) (*Card, error) {
	c, def, err := b.newCard(ref.Card, NoOwner, home)
	if err != nil {
		return nil, err
	}
	x, err := b.slotFor(def, ref.Face, inPlayGap)
	if err != nil {
		return nil, err
	}
	b.placeOnTable(c, ref.Face, x, rowY(villainRow))
	return c, nil
}

// cardWidth returns the width of a card face on the table, as the client
// draws it (web/src/table/layout.ts).
func cardWidth(size pack.Size) int {
	switch size {
	case pack.SizeLand, pack.SizeDoubleStd:
		// A double-size portrait card is as wide as a landscape one.
		return landscapeWidth
	case pack.SizeDoubleLand:
		return 224
	default:
		return portraitWidth
	}
}

// cardHeight returns the height of a card face on the table, as the client
// draws it (web/src/table/layout.ts).
func cardHeight(size pack.Size) int {
	switch size {
	case pack.SizeLand:
		// A landscape card is a portrait one turned a quarter.
		return portraitWidth
	case pack.SizeDoubleStd:
		return 224
	default:
		// A double-size landscape card is as tall as a portrait one.
		return portraitHeight
	}
}

// firstPlayerSpot returns where the first player token of a game of several
// seats starts, beside the first player's cards: the identity, lying at y on
// a face of the given size, and the cards in play after it, the last one
// ending at right. The token lies inPlayGap past right, as a card in play
// would lie, so that it stays clear of that card even when it is exhausted,
// and is centred on the identity's height. x is taken up to the grid as a card
// in play's is, y to the nearest grid line: on a portrait identity, 40 below
// its top.
func firstPlayerSpot(identitySize pack.Size, y, right int) Point {
	return Point{
		X: ceilToGrid(right + inPlayGap),
		Y: snap(y + (cardHeight(identitySize)-firstPlayerTokenHeight)/2),
	}
}

// ceilToGrid rounds a positive table coordinate up to the grid.
func ceilToGrid(v int) int {
	return (v + gridSize - 1) / gridSize * gridSize
}

// setupPlayer creates the identity, the cards its hero's set starts in play,
// the nemesis cards, the obligation, the empty side piles, the Starting cards
// in the seat's hand and the shuffled deck of one seat. The cards of the side
// piles and the set-aside cards come later (see setupSideCards).
func (b *tableBuilder) setupPlayer(seat int, deck *DeckChoice) error {
	if deck.Hero == "" {
		return invalid("the deck has no hero")
	}
	area := PlayerArea(seat)
	deckID := playerDeckID(area)

	identity, identityDef, err := b.newCard(deck.Hero, seat, deckID)
	if err != nil {
		return err
	}
	identity.Identity = true
	hero, ok := b.cat.HeroByIdentity(deck.Hero)
	if !ok {
		return invalid("%s is not a hero identity", deck.Hero)
	}
	sidePiles, err := b.addSidePiles(seat, hero)
	if err != nil {
		return err
	}
	// An identity lies on its alter-ego face, or on its first one without any.
	face, _ := identityDef.FaceOfType(pack.FaceTypeAlterEgo)
	if face >= len(identityDef.Faces) {
		return invalid("card %s has no face", identityDef.Code)
	}
	// The identity follows the last pile: the discard pile (index 1) or the
	// last side pile, taken up to the grid.
	x := ceilToGrid(pileX(1+sidePiles) + portraitWidth + pileZoneGap)
	y := rowY(playerRow(seat))
	b.placeOnTable(identity, face, x, y)
	inPlay := b.heroInPlay(hero)
	right, err := b.putHeroInPlay(seat, inPlay, x+cardWidth(identityDef.Faces[face].Size))
	if err != nil {
		return err
	}
	// The first player token passes from hero to hero: a single seat has none.
	if seat == 0 && b.seats > 1 {
		spot := firstPlayerSpot(identityDef.Faces[face].Size, y, right)
		b.table.FirstPlayer = &spot
	}

	if hero.Obligation != "" && !b.selfContained && !b.noObligations {
		c, _, err := b.newEncounterCard(hero.Obligation)
		if err != nil {
			return err
		}
		b.pushToPile(PileEncounter, c)
	}
	if hero.Nemesis != "" && !b.selfContained {
		if err := b.addSetToPile(hero.Nemesis, playerAsideID(area), nil); err != nil {
			return err
		}
	}

	// Set-aside and side deck cards are created apart (see setupSideCards)
	// and the hero's in-play cards lie on the table: none of them goes in the
	// deck, however many copies the deck list names.
	apart, err := b.setAsideCodes(hero, deck)
	if err != nil {
		return err
	}
	sideCodes, err := b.sideDeckCodes(hero)
	if err != nil {
		return err
	}
	apart = append(apart, sideCodes...)
	for _, ref := range inPlay {
		code, err := b.canonical(ref.Card)
		if err != nil {
			return err
		}
		apart = append(apart, code)
	}
	for _, entry := range deck.Cards {
		code, err := b.canonical(entry.Code)
		if err != nil {
			return err
		}
		if code == identity.Code || slices.Contains(apart, code) {
			continue
		}
		for range entry.Qty {
			c, def, err := b.newCard(code, seat, deckID)
			if err != nil {
				return err
			}
			// A Starting card begins in the hand, still at home in the deck.
			if def.Starting {
				b.table.addToHand(area, c)
			} else {
				b.pushToPile(deckID, c)
			}
		}
	}
	b.shuffle(deckID)
	return nil
}

// heroInPlay returns the cards hero's set starts in play: its identity's
// "Setup:" permanents, as Spectrum's energy forms, whatever the difficulty.
func (b *tableBuilder) heroInPlay(hero pack.Hero) []pack.FaceRef {
	set, ok := b.cat.Set(hero.Set)
	if !ok {
		return nil
	}
	return set.Setup
}

// putHeroInPlay creates one copy of each card of refs, owned by seat and at
// home in its deck, and puts it face up on its given face in seat's row, from
// left to right, inPlayGap past the right edge of the card before it, taken up
// to the grid; right is the right edge of the identity. Monica Rambeau reads
// "Setup: Put all 3 energy form upgrades into play, facedown.", but the forms
// start face up, since a face-down table card hides its code from everyone, its
// owner included, and the three would look alike; the players turn them over
// by hand. Only a hero with such cards draws ids for them, so the others keep
// the same card ids for a seed. It returns the right edge of the last card in
// the row.
func (b *tableBuilder) putHeroInPlay(seat int, refs []pack.FaceRef, right int) (int, error) {
	deckID := playerDeckID(PlayerArea(seat))
	y := rowY(playerRow(seat))
	for _, ref := range refs {
		c, def, err := b.newCard(ref.Card, seat, deckID)
		if err != nil {
			return 0, err
		}
		if ref.Face < 0 || ref.Face >= len(def.Faces) {
			return 0, invalid("card %s has no face %d", def.Code, ref.Face)
		}
		x := ceilToGrid(right + inPlayGap)
		b.placeOnTable(c, ref.Face, x, y)
		right = x + cardWidth(def.Faces[ref.Face].Size)
	}
	return right, nil
}

// pileX returns the x of the pile at index i of a player's row: 0 for the
// deck, 1 for the discard pile, then the side piles.
func pileX(i int) int {
	return deckX + sidePileStepX*i
}

// addSidePiles creates the empty side decks of seat's hero, each followed by
// its own discard pile when it has one, from left to right after the discard
// pile. Each side deck records where its cards are discarded (see
// Pile.Discard): to its own discard pile, to the owner's discard pile of its
// cards by default (see ownerDiscardOf), to its own bottom for the rule
// "bottom", or nowhere for the rule "none". It returns the number of piles it
// created.
func (b *tableBuilder) addSidePiles(seat int, hero pack.Hero) (int, error) {
	y := rowY(playerRow(seat))
	count := 0
	for i, setCode := range hero.SideDecks {
		set, ok := b.cat.Set(setCode)
		if !ok || set.Side == nil {
			return 0, invalid("%q is not a side deck", setCode)
		}
		// Side piles come after the deck and the discard pile.
		deck := b.table.addPile(sideDeckID(seat, i), KindSideDeck, seat, pileX(2+count), y)
		deck.Label = set.Side.Label
		deck.TopFaceUp = set.Side.TopFaceUp
		deck.Encounter = set.Side.Encounter
		deck.Back = set.Side.Back
		count++
		switch set.Side.Discard {
		case pack.DiscardOwn:
			discard := b.table.addPile(sideDiscardID(seat, i), KindSideDiscard, seat, pileX(2+count), y)
			discard.Label = set.Side.Label
			deck.Discard = discard.ID
			count++
		case pack.DiscardOwner:
			deck.Discard = b.ownerDiscardOf(deck, *set.Side)
		case pack.DiscardBottom:
			deck.Discard = deck.ID
		}
	}
	return count, nil
}

// ownerDiscardOf returns the id of the pile the cards of side deck are
// discarded to under the default rule, their owner's discard pile: the seat's
// for a player's side deck, the encounter discard pile for an encounter side
// deck (Elektra's Ninja deck). A table without that pile, whose scenario has
// encounter decks of its own, discards an encounter side deck's cards to the
// bottom of the deck instead: they stay in the game, and nothing tells which
// of the scenario's encounter discard piles would take them.
func (b *tableBuilder) ownerDiscardOf(deck *Pile, side pack.SideDeck) string {
	if !side.Encounter {
		return playerDiscardID(PlayerArea(deck.Owner))
	}
	if _, ok := b.table.Piles[PileEncounterDiscard]; ok {
		return PileEncounterDiscard
	}
	return deck.ID
}

// setAsideCodes returns the canonical codes of the cards put aside at setup,
// each once: those listed by hero's set, then those listed by deck's cards
// (as Specialized Training lists the Specialist upgrades), in their listed
// order.
func (b *tableBuilder) setAsideCodes(hero pack.Hero, deck *DeckChoice) ([]string, error) {
	var listed []string
	if set, ok := b.cat.Set(hero.Set); ok {
		listed = append(listed, set.SetAside...)
	}
	for _, entry := range deck.Cards {
		def, err := b.def(entry.Code)
		if err != nil {
			return nil, err
		}
		listed = append(listed, def.SetAside...)
	}

	var codes []string
	for _, code := range listed {
		canonical, err := b.canonical(code)
		if err != nil {
			return nil, err
		}
		if !slices.Contains(codes, canonical) {
			codes = append(codes, canonical)
		}
	}
	return codes, nil
}

// sideDeckCodes returns the canonical codes of the cards of hero's side decks.
func (b *tableBuilder) sideDeckCodes(hero pack.Hero) ([]string, error) {
	var codes []string
	for _, setCode := range hero.SideDecks {
		set, ok := b.cat.Set(setCode)
		if !ok {
			return nil, invalid("unknown set %q", setCode)
		}
		for _, code := range set.Cards {
			canonical, err := b.canonical(code)
			if err != nil {
				return nil, err
			}
			codes = append(codes, canonical)
		}
	}
	return codes, nil
}

// setupSideCards creates the cards of seat's side decks, owned by the seat,
// or by nobody for an encounter side deck (see pack.SideDeck.Encounter), at
// home in their side deck and belonging to it for good (see Card.SideDeck),
// and shuffles each deck. It then puts the cards the hero's set and the deck's
// cards set aside on seat's set-aside pile, every catalog copy of them, at
// home in seat's deck. The identity cards among them are other versions of
// the identity (see Card.IdentityVersion).
func (b *tableBuilder) setupSideCards(seat int, deck *DeckChoice) error {
	hero, ok := b.cat.HeroByIdentity(deck.Hero)
	if !ok {
		return invalid("%s is not a hero identity", deck.Hero)
	}
	for i, setCode := range hero.SideDecks {
		set, ok := b.cat.Set(setCode)
		if !ok || set.Side == nil {
			return invalid("%q is not a side deck", setCode)
		}
		owner := seat
		if set.Side.Encounter {
			owner = NoOwner
		}
		pileID := sideDeckID(seat, i)
		if err := b.addSetCards(setCode, owner, pileID, pileID, nil); err != nil {
			return err
		}
		for _, id := range b.table.Piles[pileID].Cards {
			b.table.Cards[id].SideDeck = pileID
		}
		b.shuffle(pileID)
	}

	area := PlayerArea(seat)
	setAside, err := b.setAsideCodes(hero, deck)
	if err != nil {
		return err
	}
	for _, code := range setAside {
		def, err := b.def(code)
		if err != nil {
			return err
		}
		for range def.Quantity {
			c, _, err := b.newCard(code, seat, playerDeckID(area))
			if err != nil {
				return err
			}
			c.IdentityVersion = isIdentityCard(def)
			b.pushToPile(playerAsideID(area), c)
		}
	}
	return nil
}

// isIdentityCard reports whether def is an identity: one of its faces is a
// hero or an alter ego.
func isIdentityCard(def pack.Card) bool {
	_, hero := def.FaceOfType(pack.FaceTypeHero)
	_, alterEgo := def.FaceOfType(pack.FaceTypeAlterEgo)
	return hero || alterEgo
}

func (b *tableBuilder) shuffle(pileID string) {
	cards := b.table.Piles[pileID].Cards
	b.rng.Shuffle(len(cards), func(i, j int) { cards[i], cards[j] = cards[j], cards[i] })
}
