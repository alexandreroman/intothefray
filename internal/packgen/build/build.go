package build

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/alexandreroman/intothefray/internal/pack"
	"github.com/alexandreroman/intothefray/internal/packgen/cdn"
	"github.com/alexandreroman/intothefray/internal/packgen/cerebro"
	"github.com/alexandreroman/intothefray/internal/packgen/cgbuilder"
	"github.com/alexandreroman/intothefray/internal/packgen/curated"
	"github.com/alexandreroman/intothefray/internal/packgen/marvelcdb"
	"github.com/alexandreroman/intothefray/internal/packgen/mc4db"
)

const indexVersion = 1

// Inputs gathers everything Build needs. No field is fetched by Build itself.
type Inputs struct {
	MC      []marvelcdb.Card
	MCPacks []marvelcdb.Pack
	CB      []cerebro.Card
	CBSets  []cerebro.Set
	Curated curated.Curated
	// FrenchMC and FrenchMCPacks are the French marvelcdb records, for the
	// French names.
	FrenchMC      []marvelcdb.Card
	FrenchMCPacks []marvelcdb.Pack
	// FrenchMC4DB, FrenchMC4DBPacks and FrenchMC4DBSets are the mc4db records
	// in French, for the French names. They win over fr.marvelcdb.
	FrenchMC4DB      []mc4db.Card
	FrenchMC4DBPacks []marvelcdb.Pack
	FrenchMC4DBSets  []mc4db.Set
	// CGBuilder holds the French pack and set names of cgbuilder, used where
	// no other source translates them.
	CGBuilder cgbuilder.Site
	// MC4DB and MC4DBPacks complete MC and MCPacks with the official cards
	// marvelcdb lacks, and with the images of the marvelcdb records that have
	// none (see withFallback).
	MC4DB      []mc4db.Card
	MC4DBPacks []marvelcdb.Pack
	// Manifest holds the image of each face on the image CDN, per language. A
	// card with a face lacking an English image is left out.
	Manifest cdn.Manifest
}

// Result is the generated content: the packs, their index and the build reports.
type Result struct {
	Packs  []pack.PackFile
	Index  pack.Index
	Report []Unsupported
	// Fallback lists the records taken from mc4db, sorted by pack and code.
	Fallback []Fallback
	// Curated lists the records taken from the hand-written record files,
	// sorted by pack and code.
	Curated []Fallback
	// Superseded lists the codes of the hand-written cards a source holds and
	// whose images no source record borrows, so their records can be deleted,
	// sorted.
	Superseded []string
	// ImageOnly lists the codes of the hand-written cards a source holds but
	// whose image a source record without one borrows, sorted: their records
	// stay until the source has the image.
	ImageOnly []string
	// Coverage counts the localized faces, one entry per language.
	Coverage []Coverage
}

// Build derives the packs and the index from the sources. The marvelcdb
// records are completed with the mc4db ones (see withFallback), then with the
// hand-written ones (see withCurated). Content that cannot be displayed is left
// out and listed in the report.
func Build(in Inputs) (Result, error) {
	// Every step below sees the merged records, as Sources does.
	var fallback []Fallback
	var fallbackProblems []Unsupported
	var merge curatedMerge
	in.MC, in.MCPacks, fallback, fallbackProblems = withFallback(in.MC, in.MCPacks, in.MC4DB, in.MC4DBPacks)
	in.MC, in.MCPacks, merge = withCurated(in.MC, in.MCPacks, in.Curated.Records)
	var err error
	if in.MC, err = relinkFaces(in.MC, in.Curated.Cards); err != nil {
		return Result{}, err
	}
	if in.MC, err = excludeSetCards(in.MC, in.Curated.Sets); err != nil {
		return Result{}, err
	}
	if err := checkCardOverrides(in.Curated.Cards, in.MC, in.CB); err != nil {
		return Result{}, err
	}
	fr := frenchSourcesOf(in)
	cards, problems := buildCards(in.MC, in.Curated.Cards, in.Manifest)
	faceCodes := faceCodesOf(in.MC)
	localizeCards(cards, faceCodes, fr)
	problems = append(problems, fallbackProblems...)

	cardCodes := cardCodesOf(cards)
	// Without any card, the packs would still be written with their sets
	// emptied: an empty manifest must fail the build rather than ship them.
	if len(cardCodes) == 0 {
		return Result{}, errors.New("build produced no card: the image manifest has no English image for any face")
	}
	if err := checkCardSetAside(in.Curated.Cards, canonicalCodes(in.MC), cardCodes); err != nil {
		return Result{}, err
	}
	faceCounts := faceCountsOf(cards)
	sets := pruneSets(buildSets(in.MC, in.MCPacks), cardCodes)
	mainSchemeCards := cardsWithFirstFace(cards, pack.FaceTypeMainScheme)
	villainCards := cardsWithFirstFace(cards, pack.FaceTypeVillain, pack.FaceTypeLeader)
	if err := applySetDefs(sets, in.Curated.Sets, cardCodes, faceCounts, mainSchemeCards, villainCards); err != nil {
		return Result{}, err
	}
	applySideBacks(cards, sets)
	// Side decks are linked before the heroes are checked, so that a hero
	// dropped for a missing image is reported rather than failing the build.
	allHeroes := buildHeroes(in.MC)
	if err := linkSideDecks(allHeroes, sets); err != nil {
		return Result{}, err
	}
	heroes, heroProblems := checkHeroes(allHeroes, cardCodes)
	problems = append(problems, heroProblems...)

	scenarios, refs, scenarioProblems := buildScenarios(in.Curated.Scenarios, in.Curated.Sets, cards, sets, in.CBSets)
	problems = append(problems, scenarioProblems...)
	scenarios, refs, faceProblems := dropInvalidFaceRefs(scenarios, refs, faceCounts)
	problems = append(problems, faceProblems...)

	packs := assemblePacks(in.MCPacks, cards, sets, heroes, scenarios)
	if len(packs) == 0 {
		return Result{}, errors.New("build produced no pack")
	}
	if err := checkCuratedNames(in.Curated.Names, packs, sets, faceCodes); err != nil {
		return Result{}, err
	}

	index := buildIndex(packs, refs, mainSchemeRecommendations(sets, in.CBSets))
	localizeIndex(&index, in.Curated.Scenarios, fr)
	return Result{
		Packs:      packs,
		Index:      index,
		Report:     problems,
		Fallback:   fallback,
		Curated:    merge.added,
		Superseded: merge.superseded,
		ImageOnly:  merge.imageOnly,
		Coverage:   []Coverage{frenchCoverage(packs)},
	}, nil
}

// excludeSetCards takes the cards the curated sets exclude out of their set
// in the source records: they become set-less cards, which no set lists and
// which get the back of a card without a set. Each excluded card must be in
// its set in the sources, or the exclusion would silently do nothing.
func excludeSetCards(mc []marvelcdb.Card, defs map[string]curated.SetDef) ([]marvelcdb.Card, error) {
	canonical := canonicalCodes(mc)
	records := slices.Clone(mc)
	for _, setCode := range slices.Sorted(maps.Keys(defs)) {
		for _, code := range defs[setCode].Exclude {
			found := false
			for i := range records {
				if canonical[records[i].Code] == code && records[i].SetCode == setCode {
					records[i].SetCode, records[i].SetName, records[i].SetType = "", "", ""
					found = true
				}
			}
			if !found {
				return nil, fmt.Errorf("curated set %s: excluded card %s is not in the set", setCode, code)
			}
		}
	}
	return records, nil
}

func cardCodesOf(cards map[string][]pack.Card) map[string]bool {
	codes := make(map[string]bool)
	for _, packCards := range cards {
		for _, card := range packCards {
			codes[card.Code] = true
		}
	}
	return codes
}

// cardsWithFirstFace returns the codes of the cards whose first face is of one
// of the face types.
func cardsWithFirstFace(cards map[string][]pack.Card, faceTypes ...string) map[string]bool {
	codes := make(map[string]bool)
	for _, packCards := range cards {
		for _, card := range packCards {
			if len(card.Faces) > 0 && slices.Contains(faceTypes, card.Faces[0].Type) {
				codes[card.Code] = true
			}
		}
	}
	return codes
}

// faceCountsOf maps each card code to the number of faces of the card.
func faceCountsOf(cards map[string][]pack.Card) map[string]int {
	counts := make(map[string]int)
	for _, packCards := range cards {
		for _, card := range packCards {
			counts[card.Code] = len(card.Faces)
		}
	}
	return counts
}

// pruneSets removes the cards that were left out from the sets.
func pruneSets(sets map[string][]pack.Set, cardCodes map[string]bool) map[string][]pack.Set {
	for _, packSets := range sets {
		for i := range packSets {
			packSets[i].Cards = slices.DeleteFunc(packSets[i].Cards, func(code string) bool {
				return !cardCodes[code]
			})
		}
	}
	return sets
}

// applySetDefs merges the curated set data into the generated sets. Unlike a
// broken scenario, which is only reported as unsupported, a definition that
// does not match the catalog fails the build: the set it completes would
// otherwise be set up wrongly. mainSchemeCards holds the codes of the cards
// whose first face is a main scheme, villainCards those whose first face is a
// villain or leader.
func applySetDefs(
	sets map[string][]pack.Set,
	defs map[string]curated.SetDef,
	cardCodes map[string]bool,
	faceCounts map[string]int,
	mainSchemeCards map[string]bool,
	villainCards map[string]bool,
) error {
	setsByCode := make(map[string]*pack.Set)
	for _, packSets := range sets {
		for i := range packSets {
			setsByCode[packSets[i].Code] = &packSets[i]
		}
	}

	for _, code := range slices.Sorted(maps.Keys(defs)) {
		set, found := setsByCode[code]
		if !found {
			return fmt.Errorf("curated set %s is not in the catalog", code)
		}
		def := defs[code]
		// The sources mistype some sets, e.g. list a main scheme set or an
		// underling set as a villain set: the curated kind is set first, for
		// the checks below that depend on it.
		if def.MainScheme {
			set.Kind = pack.SetKindMainScheme
		}
		if def.Kind != "" {
			set.Kind = def.Kind
		}
		if err := checkInPlay(*set, def.InPlay, faceCounts); err != nil {
			return fmt.Errorf("curated set %s: %w", code, err)
		}
		if err := checkHeroSetup(*set, def.Setup, faceCounts); err != nil {
			return fmt.Errorf("curated set %s: %w", code, err)
		}
		if err := checkSide(*set, def.Side); err != nil {
			return fmt.Errorf("curated set %s: %w", code, err)
		}
		if err := checkMainScheme(*set, def.MainScheme, mainSchemeCards); err != nil {
			return fmt.Errorf("curated set %s: %w", code, err)
		}
		if err := checkSetAside(*set, def.SetAside, cardCodes); err != nil {
			return fmt.Errorf("curated set %s: %w", code, err)
		}
		set.InPlay = def.InPlay
		set.Setup = def.Setup
		set.Unlisted = def.Unlisted
		set.Side = def.Side
		set.SetAside = def.SetAside
	}

	// The villain sets and image cards are checked once every main scheme set
	// has its kind: a set a definition makes a main scheme set has no villain.
	for _, code := range slices.Sorted(maps.Keys(defs)) {
		set := *setsByCode[code]
		def := defs[code]
		if err := checkVillains(set, def.Villains, setsByCode); err != nil {
			return fmt.Errorf("curated set %s: %w", code, err)
		}
		if err := checkImageCard(set, def, setsByCode, cardCodes, villainCards); err != nil {
			return fmt.Errorf("curated set %s: %w", code, err)
		}
	}
	return nil
}

// applySideBacks gives every card of a side deck the deck's shared back,
// whatever back its source tells: one card with another back would show which
// card lies on top of the face-down deck.
func applySideBacks(cards map[string][]pack.Card, sets map[string][]pack.Set) {
	backs := make(map[string]pack.Back)
	for _, packSets := range sets {
		for _, set := range packSets {
			if set.Side == nil {
				continue
			}
			for _, code := range set.Cards {
				backs[code] = set.Side.Back
			}
		}
	}
	for _, packCards := range cards {
		for i := range packCards {
			if back, ok := backs[packCards[i].Code]; ok {
				packCards[i].Back = back
			}
		}
	}
}

// checkSide makes sure only a hero_special set becomes a side deck: other
// kinds already have a place at setup.
func checkSide(set pack.Set, side *pack.SideDeck) error {
	if side != nil && set.Kind != pack.SetKindHeroSpecial {
		return fmt.Errorf("side deck needs a %s set, not a %s set", pack.SetKindHeroSpecial, set.Kind)
	}
	return nil
}

// checkVillains makes sure the villain sets a set names are scenario
// candidates of the catalog other than the set, and that the set naming them
// is one too: only a scenario candidate lists a scenario in the lobby.
func checkVillains(set pack.Set, villains []string, setsByCode map[string]*pack.Set) error {
	if len(villains) == 0 {
		return nil
	}
	if !isScenarioSetKind(set.Kind) {
		return fmt.Errorf("villain sets need a villain, leader or underling set, not a %s set", set.Kind)
	}
	for _, code := range villains {
		named, found := setsByCode[code]
		switch {
		case code == set.Code:
			return errors.New("villain sets name the set itself")
		case !found:
			return fmt.Errorf("villain set %s is not in the catalog", code)
		case !isScenarioSetKind(named.Kind):
			return fmt.Errorf("villain set %s is a %s set, not a villain, leader or underling set", code, named.Kind)
		}
	}
	return nil
}

// checkImageCard makes sure the image card of a set is a villain or leader
// card of the set or of one of its villain sets, on a scenario candidate:
// only a scenario candidate has a lobby image. The villain sets are checked
// first, by checkVillains.
func checkImageCard(
	set pack.Set,
	def curated.SetDef,
	setsByCode map[string]*pack.Set,
	cardCodes map[string]bool,
	villainCards map[string]bool,
) error {
	code := def.ImageCard
	if code == "" {
		return nil
	}
	if !isScenarioSetKind(set.Kind) {
		return fmt.Errorf("image card needs a villain, leader or underling set, not a %s set", set.Kind)
	}
	if !cardCodes[code] {
		return fmt.Errorf("image card %s is not in the catalog", code)
	}
	if !villainCards[code] {
		return fmt.Errorf("image card %s is not a villain or leader card", code)
	}
	if slices.Contains(set.Cards, code) {
		return nil
	}
	for _, villainSet := range def.Villains {
		if slices.Contains(setsByCode[villainSet].Cards, code) {
			return nil
		}
	}
	return fmt.Errorf("image card %s is not in the set or its villain sets", code)
}

// checkMainScheme makes sure a main scheme set has a card whose first face is
// a main scheme: setup takes the main scheme of the game from it.
func checkMainScheme(set pack.Set, mainScheme bool, mainSchemeCards map[string]bool) error {
	if !mainScheme {
		return nil
	}
	if !slices.ContainsFunc(set.Cards, func(code string) bool { return mainSchemeCards[code] }) {
		return errors.New("main scheme set has no main scheme card")
	}
	return nil
}

// checkSetAside makes sure set-aside cards are listed once each, on a set
// setup reads them from. A hero set puts them on its player's set-aside pile:
// they may belong to another set, as Iceman's Frostbite cards do, but must
// exist in the catalog. An encounter set that setup adds to the encounter deck
// (modular, standard, expert or main scheme) puts them on the scenario's
// set-aside pile instead, as Dreadpool does for Crisis of Infinite Deadpools:
// they must belong to the set, whose other cards join the encounter deck.
func checkSetAside(set pack.Set, setAside []string, cardCodes map[string]bool) error {
	if len(setAside) == 0 {
		return nil
	}
	encounter := isEncounterSetKind(set.Kind)
	if set.Kind != pack.SetKindHero && !encounter {
		return fmt.Errorf("set-aside cards need a %s or an encounter set, not a %s set", pack.SetKindHero, set.Kind)
	}
	listed := make(map[string]bool)
	for _, code := range setAside {
		if listed[code] {
			return fmt.Errorf("set-aside card %s is listed twice", code)
		}
		listed[code] = true
		if encounter {
			if !slices.Contains(set.Cards, code) {
				return fmt.Errorf("set-aside card %s is not in the set", code)
			}
			continue
		}
		if !cardCodes[code] {
			return fmt.Errorf("set-aside card %s is not in the catalog", code)
		}
	}
	return nil
}

// isEncounterSetKind reports whether a set of this kind is one setup adds to
// the encounter deck on top of the villain set. The lobby offers exactly these
// sets, unlisted ones aside.
func isEncounterSetKind(kind string) bool {
	switch kind {
	case pack.SetKindModular, pack.SetKindStandard, pack.SetKindExpert, pack.SetKindMainScheme:
		return true
	}
	return false
}

// checkCardSetAside makes sure the cards a curated card sets aside exist in
// the catalog and do not include the card itself, which belongs in the deck,
// and that they are listed on the code of a card, the only one buildCards
// reads them from: on a face code they would be silently ignored.
func checkCardSetAside(
	overrides map[string]curated.CardOverride,
	canonicalCodes map[string]string,
	cardCodes map[string]bool,
) error {
	for _, code := range slices.Sorted(maps.Keys(overrides)) {
		setAside := overrides[code].SetAside
		if len(setAside) == 0 {
			continue
		}
		canonical, found := canonicalCodes[code]
		if !found {
			return fmt.Errorf("curated card %s is not in the catalog", code)
		}
		if canonical != code {
			return fmt.Errorf("curated card %s: set-aside cards need the code of a card, not of one of its faces", code)
		}
		for _, aside := range setAside {
			if aside == code {
				return fmt.Errorf("curated card %s: sets itself aside", code)
			}
			if !cardCodes[aside] {
				return fmt.Errorf("curated card %s: set-aside card %s is not in the catalog", code, aside)
			}
		}
	}
	return nil
}

// checkInPlay makes sure every in-play card belongs to the set and has the
// face it starts on. A hero set lists the cards its Setup puts in play under
// setup instead, which does not depend on the difficulty (see checkHeroSetup).
func checkInPlay(set pack.Set, inPlay map[pack.Difficulty][]pack.FaceRef, faceCounts map[string]int) error {
	if len(inPlay) > 0 && set.Kind == pack.SetKindHero {
		return errors.New("in-play cards need an encounter set: a hero set lists its Setup cards under setup")
	}
	for _, difficulty := range slices.Sorted(maps.Keys(inPlay)) {
		if err := checkStartingCards(set, string(difficulty)+" in-play", inPlay[difficulty], faceCounts); err != nil {
			return err
		}
	}
	return nil
}

// checkHeroSetup makes sure the cards a set's Setup puts in play are on a hero
// set, the only one whose identity setup reads them from, and that each one
// belongs to the set and has the face it starts on.
func checkHeroSetup(set pack.Set, setup []pack.FaceRef, faceCounts map[string]int) error {
	if len(setup) == 0 {
		return nil
	}
	if set.Kind != pack.SetKindHero {
		return fmt.Errorf("setup cards need a %s set, not a %s set", pack.SetKindHero, set.Kind)
	}
	return checkStartingCards(set, "setup", setup, faceCounts)
}

// checkStartingCards makes sure every card of refs belongs to the set and has
// the face it starts on; what names the list in the errors.
func checkStartingCards(set pack.Set, what string, refs []pack.FaceRef, faceCounts map[string]int) error {
	for _, ref := range refs {
		if !slices.Contains(set.Cards, ref.Card) {
			return fmt.Errorf("%s card %s is not in the set", what, ref.Card)
		}
		if !hasFace(ref, faceCounts) {
			return fmt.Errorf("%s card %s has no face %d", what, ref.Card, ref.Face)
		}
	}
	return nil
}

// checkHeroes drops the heroes whose identity card is missing and clears the
// obligation of those whose obligation card is missing.
func checkHeroes(
	heroes map[string][]pack.Hero,
	cardCodes map[string]bool,
) (checked map[string][]pack.Hero, problems []Unsupported) {
	checked = make(map[string][]pack.Hero, len(heroes))
	for packCode, packHeroes := range heroes {
		for _, hero := range packHeroes {
			if !cardCodes[hero.Identity] {
				problems = append(problems, Unsupported{
					Code:   hero.Identity,
					Name:   hero.Set,
					Pack:   packCode,
					Reason: "hero identity card is missing",
				})
				continue
			}
			if hero.Obligation != "" && !cardCodes[hero.Obligation] {
				problems = append(problems, Unsupported{
					Code:   hero.Obligation,
					Name:   hero.Set,
					Pack:   packCode,
					Reason: "hero obligation card is missing",
				})
				hero.Obligation = ""
			}
			checked[packCode] = append(checked[packCode], hero)
		}
	}
	slices.SortFunc(problems, func(a, b Unsupported) int { return cmp.Compare(a.Code, b.Code) })
	return checked, problems
}

// dropInvalidFaceRefs makes a scenario unsupported when one of its start
// references points at a face the card does not have. The problems are ordered
// by pack code, then as invalidFaceRefs lists them.
func dropInvalidFaceRefs(
	scenarios map[string][]pack.Scenario,
	refs []pack.ScenarioRef,
	faceCounts map[string]int,
) (valid map[string][]pack.Scenario, updatedRefs []pack.ScenarioRef, problems []Unsupported) {
	valid = make(map[string][]pack.Scenario, len(scenarios))
	for _, packCode := range slices.Sorted(maps.Keys(scenarios)) {
		for _, scenario := range scenarios[packCode] {
			bad := invalidFaceRefs(scenario, faceCounts)
			if len(bad) == 0 {
				valid[packCode] = append(valid[packCode], scenario)
				continue
			}
			for _, ref := range bad {
				problems = append(problems, Unsupported{
					Code:   ref.Card,
					Name:   scenario.Name,
					Pack:   packCode,
					Reason: fmt.Sprintf("scenario %s uses face %d, which card %s does not have", scenario.ID, ref.Face, ref.Card),
				})
			}
			for i := range refs {
				if refs[i].ID == scenario.ID {
					refs[i].Supported = false
				}
			}
		}
	}
	return valid, refs, problems
}

// invalidFaceRefs returns the start references of the scenario that point at a
// face the card does not have, ordered by difficulty: the top cards, by stage
// key, then the in-play cards.
func invalidFaceRefs(scenario pack.Scenario, faceCounts map[string]int) []pack.FaceRef {
	var bad []pack.FaceRef
	check := func(ref pack.FaceRef) {
		if !hasFace(ref, faceCounts) {
			bad = append(bad, ref)
		}
	}
	for _, difficulty := range slices.Sorted(maps.Keys(scenario.Start)) {
		start := scenario.Start[difficulty]
		for _, stage := range slices.Sorted(maps.Keys(start.Top)) {
			check(start.Top[stage])
		}
		for _, ref := range start.InPlay {
			check(ref)
		}
	}
	return bad
}

// hasFace reports whether the card of ref has the face ref points at.
func hasFace(ref pack.FaceRef, faceCounts map[string]int) bool {
	return ref.Face >= 0 && ref.Face < faceCounts[ref.Card]
}

// assemblePacks returns one file per marvelcdb pack that has some content,
// ordered by pack position.
func assemblePacks(
	mcPacks []marvelcdb.Pack,
	cards map[string][]pack.Card,
	sets map[string][]pack.Set,
	heroes map[string][]pack.Hero,
	scenarios map[string][]pack.Scenario,
) []pack.PackFile {
	ordered := slices.Clone(mcPacks)
	slices.SortStableFunc(ordered, func(a, b marvelcdb.Pack) int { return cmp.Compare(a.Position, b.Position) })

	var packs []pack.PackFile
	for _, mcPack := range ordered {
		code := mcPack.Code
		if len(cards[code])+len(sets[code])+len(heroes[code])+len(scenarios[code]) == 0 {
			continue
		}
		packs = append(packs, pack.PackFile{
			Code:      code,
			Name:      mcPack.Name,
			Position:  mcPack.Position,
			Cards:     nonNil(cards[code]),
			Sets:      nonNil(sets[code]),
			Heroes:    heroes[code],
			Scenarios: scenarios[code],
		})
	}
	return packs
}

// nonNil makes empty lists encode as [] rather than null.
func nonNil[T any](items []T) []T {
	if items == nil {
		return []T{}
	}
	return items
}

// buildIndex lists the packs, the scenarios and the sets the lobby can offer.
// recommendations maps a main scheme set code to the modular sets recommended
// with it.
func buildIndex(
	packs []pack.PackFile,
	refs []pack.ScenarioRef,
	recommendations map[string][]string,
) pack.Index {
	positions := make(map[string]int, len(packs))
	index := pack.Index{
		Version:   indexVersion,
		Packs:     []pack.PackRef{},
		Scenarios: slices.Clone(refs),
		Sets:      []pack.SetRef{},
	}
	for _, packFile := range packs {
		positions[packFile.Code] = packFile.Position
		index.Packs = append(index.Packs, pack.PackRef{
			Code:     packFile.Code,
			Name:     packFile.Name,
			File:     packFile.Code + ".json",
			Position: packFile.Position,
		})
		for _, set := range packFile.Sets {
			if isEncounterSetKind(set.Kind) && !set.Unlisted {
				index.Sets = append(index.Sets, pack.SetRef{
					Code: set.Code, Name: set.Name, Pack: packFile.Code, Kind: set.Kind,
					Recommended: recommendations[set.Code],
				})
			}
		}
	}
	slices.SortStableFunc(index.Scenarios, func(a, b pack.ScenarioRef) int {
		return cmp.Compare(positions[a.Pack], positions[b.Pack])
	})
	return index
}
