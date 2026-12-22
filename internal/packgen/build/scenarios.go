package build

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/alexandreroman/intothefray/internal/pack"
	"github.com/alexandreroman/intothefray/internal/packgen/cerebro"
	"github.com/alexandreroman/intothefray/internal/packgen/curated"
)

// cerebroVillainType is in the type of a Cerebro villain set, any case:
// "Villain Set".
const cerebroVillainType = "villain"

// villainSet is a scenario candidate, a villain, leader or underling set, with
// the pack it belongs to.
type villainSet struct {
	set       pack.Set
	pack      string
	firstCard *pack.Card // lowest-code card whose first face is a villain or leader, if any
	imageCard *pack.Card // card whose first face is the scenario's lobby image, if any (see lobbyImageCard)
}

// buildScenarios lists a scenario for every villain, leader or underling set
// and merges the curated definitions into the ones whose cards and sets all
// exist, and whose main scheme sets, if any, are main scheme sets. A definition
// absorbs the sets it covers, and a curated set the villain sets it names:
// they are not listed separately. A set without villain card takes its image
// from the lowest-code villain card of the sets it absorbs; naming villain
// sets alone does not make its scenario playable. The image card of a curated
// set wins over both images. A definition's recommended modular sets, when it
// has any, even an empty list, replace the ones Cerebro recommends; each must
// be a modular set, as must the set of each modular card its decks list.
// setDefs is keyed by set code, cards and sets by pack code. The scenario of a set belongs to the pack of that set. The
// references are ordered by the code of the first villain card of the set, or, for a set without one, of the card it
// takes its image from (see villainSet.sortKey).
func buildScenarios(
	defs []curated.ScenarioDef,
	setDefs map[string]curated.SetDef,
	cards map[string][]pack.Card,
	sets map[string][]pack.Set,
	cb []cerebro.Set,
) (scenarios map[string][]pack.Scenario, refs []pack.ScenarioRef, problems []Unsupported) {
	cardsByCode := make(map[string]pack.Card)
	for _, packCards := range cards {
		for _, card := range packCards {
			cardsByCode[card.Code] = card
		}
	}
	setKinds := make(map[string]string)
	setCards := make(map[string][]string)
	for _, packSets := range sets {
		for _, set := range packSets {
			setKinds[set.Code] = set.Kind
			setCards[set.Code] = set.Cards
		}
	}
	villains := villainSetsOf(sets, cardsByCode)
	modularCodes := modularCodesByName(sets)
	cerebroNames := cerebroNamesByID(cb)
	defsBySet := make(map[string]curated.ScenarioDef, len(defs))
	covered := make(map[string]bool)
	for _, def := range defs {
		defsBySet[def.VillainSet] = def
		for _, code := range def.Covers {
			covered[code] = true
		}
	}
	for _, setDef := range setDefs {
		for _, code := range setDef.Villains {
			covered[code] = true
		}
	}
	for i := range villains {
		villains[i].imageCard = lobbyImageCard(villains[i], villains, defsBySet, setDefs, cardsByCode)
	}
	sortVillainSets(villains)

	scenarios = make(map[string][]pack.Scenario)
	for _, villain := range villains {
		// A covered set keeps its entry when a definition has it as its own
		// villain set.
		if _, defined := defsBySet[villain.set.Code]; covered[villain.set.Code] && !defined {
			continue
		}
		ref := pack.ScenarioRef{
			ID:          villain.set.Code,
			Name:        villain.set.Name,
			Pack:        villain.pack,
			Image:       imageOf(villain.imageCard),
			Recommended: recommendedOf(villain.set.Name, cb, cerebroNames, modularCodes),
		}

		if def, found := defsBySet[villain.set.Code]; found {
			ref.ID = def.ID
			ref.SelfContained = def.SelfContained
			ref.MainSchemes = def.MainSchemes
			ref.Sets = scenarioSets(def, cardsByCode)
			// Cerebro does not recommend sets for every scenario. The clone
			// keeps the deletion below from writing into the definition.
			if def.Recommended != nil {
				ref.Recommended = slices.Clone(def.Recommended)
			}
			// A set that comes with the scenario is not a modular set to recommend.
			ref.Recommended = slices.DeleteFunc(ref.Recommended, func(code string) bool {
				return slices.Contains(ref.Sets, code)
			})
			// The modular sets come with the main scheme set the host picks.
			if len(def.MainSchemes) > 0 {
				ref.Recommended = []string{}
			}
			missing := missingCards(def, cardsByCode)
			for _, code := range missing {
				problems = append(problems, Unsupported{
					Code:   code,
					Name:   villain.set.Name,
					Pack:   villain.pack,
					Reason: fmt.Sprintf("scenario %s names unknown card %s", def.ID, code),
				})
			}
			missingSets := missingSetCodes(def, setKinds)
			for _, code := range missingSets {
				problems = append(problems, Unsupported{
					Code:   code,
					Name:   villain.set.Name,
					Pack:   villain.pack,
					Reason: fmt.Sprintf("scenario %s names unknown set %s", def.ID, code),
				})
			}
			badSchemes := badMainSchemes(def, setKinds)
			for _, code := range badSchemes {
				problems = append(problems, Unsupported{
					Code:   code,
					Name:   villain.set.Name,
					Pack:   villain.pack,
					Reason: fmt.Sprintf("scenario %s names %s, which is not a main scheme set", def.ID, code),
				})
			}
			badRecommended := badRecommendedSets(def, setKinds)
			for _, code := range badRecommended {
				problems = append(problems, Unsupported{
					Code:   code,
					Name:   villain.set.Name,
					Pack:   villain.pack,
					Reason: fmt.Sprintf("scenario %s recommends %s, which is not a modular set", def.ID, code),
				})
			}
			badModular := badModularCards(def, cardsByCode, setKinds)
			for _, code := range badModular {
				problems = append(problems, Unsupported{
					Code:   code,
					Name:   villain.set.Name,
					Pack:   villain.pack,
					Reason: fmt.Sprintf("scenario %s names modular card %s, which is not in a modular set", def.ID, code),
				})
			}
			badStarts := badDeckStarts(def, cardsByCode, setCards)
			for _, bad := range badStarts {
				problems = append(problems, Unsupported{
					Code:   bad.code,
					Name:   villain.set.Name,
					Pack:   villain.pack,
					Reason: bad.reason,
				})
			}
			if len(missing) == 0 && len(missingSets) == 0 && len(badSchemes) == 0 && len(badRecommended) == 0 &&
				len(badModular) == 0 && len(badStarts) == 0 {
				ref.Supported = true
				scenarios[villain.pack] = append(scenarios[villain.pack], pack.Scenario{
					ID:            def.ID,
					Name:          villain.set.Name,
					Pack:          villain.pack,
					VillainSet:    def.VillainSet,
					Sets:          def.Sets,
					SetsAside:     def.SetsAside,
					Piles:         def.Piles,
					Start:         def.Start,
					SetAside:      def.SetAside,
					Decks:         def.Decks,
					SelfContained: def.SelfContained,
					NoObligations: def.NoObligations,
					ModularsAside: def.ModularsAside,
					ShuffleStages: def.ShuffleStages,
					Active:        def.Active,
					Recommended:   ref.Recommended,
					MainSchemes:   def.MainSchemes,
					Areas:         def.Areas,
				})
			}
		}
		refs = append(refs, ref)
	}

	for _, def := range defs {
		for _, code := range append([]string{def.VillainSet}, def.Covers...) {
			if !slices.ContainsFunc(villains, func(v villainSet) bool { return v.set.Code == code }) {
				problems = append(problems, Unsupported{
					Code:   code,
					Name:   def.ID,
					Reason: fmt.Sprintf("scenario %s names unknown villain set %s", def.ID, code),
				})
			}
		}
	}
	return scenarios, refs, problems
}

// scenarioSets returns the encounter sets that come with the scenario besides
// its villain set, each once: the sets its rules require, then those they set
// aside whole, then the sets of the cards it sets aside at every difficulty,
// then of those it sets aside at one difficulty only, such as Expert Kang's,
// difficulties sorted by code (see pack.ScenarioRef.Sets). A set-aside card of
// the villain set, as Taskmaster's captives are, adds nothing.
func scenarioSets(def curated.ScenarioDef, cardsByCode map[string]pack.Card) []string {
	sets := slices.Concat(def.Sets, def.SetsAside)
	setAside := slices.Clone(def.SetAside)
	for _, difficulty := range slices.Sorted(maps.Keys(def.Start)) {
		setAside = append(setAside, def.Start[difficulty].SetAside...)
	}
	for _, code := range setAside {
		set := cardsByCode[code].Set
		if set != "" && set != def.VillainSet && !slices.Contains(sets, set) {
			sets = append(sets, set)
		}
	}
	return sets
}

// lobbyImageCard returns the card whose first face is the lobby image of the
// villain set's scenario: the image card of its curated set, else its first
// villain card, else the lowest-code villain card of the sets it absorbs, the
// sets its definition covers and the villain sets its curated set names. It
// returns nil when there is none.
func lobbyImageCard(
	villain villainSet,
	villains []villainSet,
	defsBySet map[string]curated.ScenarioDef,
	setDefs map[string]curated.SetDef,
	cardsByCode map[string]pack.Card,
) *pack.Card {
	code := villain.set.Code
	// applySetDefs has made sure the image card is a villain or leader card.
	if imageCard, found := cardsByCode[setDefs[code].ImageCard]; found {
		return &imageCard
	}
	if villain.firstCard != nil {
		return villain.firstCard
	}
	absorbed := slices.Concat(defsBySet[code].Covers, setDefs[code].Villains)
	return coveredVillainCard(absorbed, villains)
}

// coveredVillainCard returns the lowest-code villain or leader card among the
// sets of codes, for a scenario whose own villain set has none.
func coveredVillainCard(codes []string, villains []villainSet) *pack.Card {
	var lowest *pack.Card
	for _, villain := range villains {
		card := villain.firstCard
		if card != nil && slices.Contains(codes, villain.set.Code) && (lowest == nil || card.Code < lowest.Code) {
			lowest = card
		}
	}
	return lowest
}

// villainSetsOf returns the villain, leader and underling sets, in no order,
// each with its first villain card.
func villainSetsOf(sets map[string][]pack.Set, cardsByCode map[string]pack.Card) []villainSet {
	var villains []villainSet
	for packCode, packSets := range sets {
		for _, set := range packSets {
			if !isScenarioSetKind(set.Kind) {
				continue
			}
			villains = append(villains, villainSet{
				set:       set,
				pack:      packCode,
				firstCard: firstVillainCard(set, cardsByCode),
			})
		}
	}
	return villains
}

// sortVillainSets orders the villain sets by their sort key, then by set code,
// so that the order does not depend on the map iteration order of the sets.
func sortVillainSets(villains []villainSet) {
	slices.SortFunc(villains, func(a, b villainSet) int {
		return cmp.Or(cmp.Compare(a.sortKey(), b.sortKey()), cmp.Compare(a.set.Code, b.set.Code))
	})
}

// isScenarioSetKind reports whether a set of this kind is a scenario candidate.
func isScenarioSetKind(kind string) bool {
	return kind == pack.SetKindVillain || kind == pack.SetKindLeader || kind == pack.SetKindUnderling
}

// sortKey is the code of the set's first villain card. A set without villain
// card sorts by the card it takes its image from, next to the villains of its
// scenario, else by its set code.
func (v villainSet) sortKey() string {
	switch {
	case v.firstCard != nil:
		return v.firstCard.Code
	case v.imageCard != nil:
		return v.imageCard.Code
	default:
		return v.set.Code
	}
}

func firstVillainCard(set pack.Set, cardsByCode map[string]pack.Card) *pack.Card {
	for _, code := range slices.Sorted(slices.Values(set.Cards)) {
		card, found := cardsByCode[code]
		if found && card.IsVillain() {
			return &card
		}
	}
	return nil
}

func imageOf(card *pack.Card) string {
	if card == nil || len(card.Faces[0].Images) == 0 {
		return ""
	}
	return card.Faces[0].Images[0]
}

// missingCards returns the sorted codes the definition names that are not in
// the catalog.
func missingCards(def curated.ScenarioDef, cardsByCode map[string]pack.Card) []string {
	var named []string
	for _, pile := range def.Piles {
		named = append(named, pile.Cards...)
	}
	for _, start := range def.Start {
		for _, ref := range start.Top {
			named = append(named, ref.Card)
		}
		for _, ref := range start.InPlay {
			named = append(named, ref.Card)
		}
		named = append(named, start.SetAside...)
	}
	named = append(named, def.SetAside...)
	for _, deck := range def.Decks {
		named = append(named, deck.Cards...)
		named = append(named, deck.ModularCards...)
	}

	slices.Sort(named)
	named = slices.Compact(named)
	return slices.DeleteFunc(named, func(code string) bool {
		_, found := cardsByCode[code]
		return found
	})
}

// deckStartProblem is a start of a scenario deck that setup could not follow:
// the code of the card at fault, and why.
type deckStartProblem struct {
	code   string
	reason string
}

// badDeckStarts returns the deck starts of the definition, difficulties and
// deck keys sorted, that name a face a card of the deck lacks, the first such
// card reported. The deck holds the cards of its sets, then those it lists,
// then its modular cards, all of them here since the host may pick any set, but
// those the scenario places itself at that difficulty (see placedCodes), which
// setup leaves out of it; missingCards and missingSetCodes report the unknown
// cards, left out here. setCards maps a set code to the codes of its cards.
// Load has rejected the starts of unknown decks and the negative faces.
func badDeckStarts(
	def curated.ScenarioDef,
	cardsByCode map[string]pack.Card,
	setCards map[string][]string,
) []deckStartProblem {
	var bad []deckStartProblem
	for _, difficulty := range slices.Sorted(maps.Keys(def.Start)) {
		starts := def.Start[difficulty].Decks
		placed := placedCodes(def, difficulty)
		for _, deck := range def.Decks {
			start, found := starts[deck.Key]
			if !found {
				continue
			}
			var codes []string
			for _, setCode := range deck.Sets {
				codes = append(codes, setCards[setCode]...)
			}
			codes = append(codes, deck.Cards...)
			codes = append(codes, deck.ModularCards...)
			for _, code := range codes {
				card, found := cardsByCode[code]
				if !found || placed[code] || start.Face < len(card.Faces) {
					continue
				}
				bad = append(bad, deckStartProblem{
					code: code,
					reason: fmt.Sprintf("scenario %s deck %s starts on face %d in %s, which card %s does not have",
						def.ID, deck.Key, start.Face, difficulty, code),
				})
				break
			}
		}
	}
	return bad
}

// placedCodes returns the codes of the cards the scenario places itself at the
// given difficulty, which setup leaves out of every set and scenario deck: the
// cards of its stages, those it starts in play at that difficulty, and those it
// sets aside, at every difficulty, since a card another difficulty sets aside,
// and this one does not, is out of the game.
func placedCodes(def curated.ScenarioDef, difficulty pack.Difficulty) map[string]bool {
	placed := make(map[string]bool)
	for _, pile := range def.Piles {
		for _, code := range pile.Cards {
			placed[code] = true
		}
	}
	for _, ref := range def.Start[difficulty].InPlay {
		placed[ref.Card] = true
	}
	for _, code := range def.SetAside {
		placed[code] = true
	}
	for _, start := range def.Start {
		for _, code := range start.SetAside {
			placed[code] = true
		}
	}
	return placed
}

// missingSetCodes returns the sorted set codes the definition names, as its
// encounter sets, as the sets it sets aside whole, in its decks or as
// recommended modular sets, that are not in the catalog. setKinds maps a set
// code to its kind.
func missingSetCodes(def curated.ScenarioDef, setKinds map[string]string) []string {
	named := slices.Concat(def.Sets, def.SetsAside, def.Recommended)
	for _, deck := range def.Decks {
		named = append(named, deck.Sets...)
	}

	slices.Sort(named)
	named = slices.Compact(named)
	return slices.DeleteFunc(named, func(code string) bool {
		_, found := setKinds[code]
		return found
	})
}

// badMainSchemes returns the sorted main scheme set codes of the definition
// that name no main scheme set of the catalog. setKinds maps a set code to its
// kind.
func badMainSchemes(def curated.ScenarioDef, setKinds map[string]string) []string {
	return slices.DeleteFunc(slices.Sorted(slices.Values(def.MainSchemes)), func(code string) bool {
		return setKinds[code] == pack.SetKindMainScheme
	})
}

// badRecommendedSets returns the sorted recommended set codes of the definition
// that name a set of the catalog that is not modular. missingSetCodes reports
// the codes of no set. setKinds maps a set code to its kind.
func badRecommendedSets(def curated.ScenarioDef, setKinds map[string]string) []string {
	return slices.DeleteFunc(slices.Sorted(slices.Values(def.Recommended)), func(code string) bool {
		kind, found := setKinds[code]
		return !found || kind == pack.SetKindModular
	})
}

// badModularCards returns the sorted codes of the modular cards the decks of the
// definition list that belong to no modular set, which the host could not pick.
// missingCards reports the unknown codes. setKinds maps a set code to its kind.
func badModularCards(
	def curated.ScenarioDef,
	cardsByCode map[string]pack.Card,
	setKinds map[string]string,
) []string {
	var listed []string
	for _, deck := range def.Decks {
		listed = append(listed, deck.ModularCards...)
	}

	slices.Sort(listed)
	listed = slices.Compact(listed)
	return slices.DeleteFunc(listed, func(code string) bool {
		card, found := cardsByCode[code]
		return !found || setKinds[card.Set] == pack.SetKindModular
	})
}

// modularCodesByName maps a lower-cased set name to a modular set code. Names
// are not unique (two sets are called "Campaign"): the lowest code wins, so the
// result does not depend on the map iteration order.
func modularCodesByName(sets map[string][]pack.Set) map[string]string {
	codes := make(map[string]string)
	for _, packSets := range sets {
		for _, set := range packSets {
			if set.Kind != pack.SetKindModular {
				continue
			}
			name := strings.ToLower(set.Name)
			if existing, found := codes[name]; !found || set.Code < existing {
				codes[name] = set.Code
			}
		}
	}
	return codes
}

// mainSchemeRecommendations maps the code of every main scheme set to the
// modular sets Cerebro recommends with it. Cerebro lists main scheme sets as
// villain sets, so the lookup is the one of a villain.
func mainSchemeRecommendations(sets map[string][]pack.Set, cb []cerebro.Set) map[string][]string {
	modularCodes := modularCodesByName(sets)
	cerebroNames := cerebroNamesByID(cb)
	recommendations := make(map[string][]string)
	for _, packSets := range sets {
		for _, set := range packSets {
			if set.Kind == pack.SetKindMainScheme {
				recommendations[set.Code] = recommendedOf(set.Name, cb, cerebroNames, modularCodes)
			}
		}
	}
	return recommendations
}

func cerebroNamesByID(cb []cerebro.Set) map[string]string {
	names := make(map[string]string, len(cb))
	for _, set := range cb {
		names[set.ID] = set.Name
	}
	return names
}

// recommendedOf maps the sets Cerebro recommends for a villain to marvelcdb
// modular set codes. Both lookups go through the set name, the only key the
// two sources share. The result is never nil, so it encodes as [].
func recommendedOf(
	villainName string,
	cb []cerebro.Set,
	cerebroNames map[string]string,
	modularCodes map[string]string,
) []string {
	recommended := []string{}
	for _, set := range cb {
		if !strings.EqualFold(set.Name, villainName) || !strings.Contains(strings.ToLower(set.Type), cerebroVillainType) {
			continue
		}
		for _, id := range set.Recommends {
			code, found := modularCodes[strings.ToLower(cerebroNames[id])]
			if found && !slices.Contains(recommended, code) {
				recommended = append(recommended, code)
			}
		}
	}
	return recommended
}
