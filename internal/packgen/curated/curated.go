// Package curated holds the hand-written data that completes the card sources:
// scenario setups, card and set overrides, translated names, and card records
// for the cards the sources do not hold yet.
package curated

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"github.com/alexandreroman/intothefray/internal/pack"
)

// CardOverride replaces values derived from the sources for one card or face
// code.
type CardOverride struct {
	// Size is the size to give the face instead of the one of its card type.
	// It is only valid on the code of a face.
	Size pack.Size `json:"size,omitempty"`
	// Cerebro is the Cerebro image id to use for the face instead of the one
	// matching its code, for cards whose Cerebro images are swapped or that
	// Cerebro files under another id, as one id for several printings
	// (Elektra's Sai). It is only valid on the code of a face.
	Cerebro string `json:"cerebro,omitempty"`
	// Octgn is the OCTGN image file stem to use for the face instead of the
	// one derived from its octgn_id, for cards whose records carry a wrong
	// OCTGN id, or none as the hand-written ones. It is only valid on the code
	// of a face.
	Octgn string `json:"octgn,omitempty"`
	// Image is the absolute https URL of an image of the face, listed as its
	// source record image instead of the record's own, for faces whose
	// sources have no image or a low-resolution one. It is only valid on the
	// code of a face.
	Image string `json:"image,omitempty"`
	// LocalizedSize maps a language code to the size of the face's scan in that
	// language, for scans whose layout differs from the official card's
	// (Archangel's French scan is a standard portrait card, the face a
	// landscape double-size one). It is only valid on the code of a face.
	LocalizedSize map[string]pack.Size `json:"localizedSize,omitempty"`
	// Linked is the code of the face this face links to, instead of the one its
	// source record gives, for records whose wrong link splits one card into
	// several (Heart of the Empire). It is only valid on the code of a face, and
	// names another face of the same base code.
	Linked string `json:"linked,omitempty"`
	// SetAside lists the cards that a deck containing this card puts aside,
	// out of play, at setup. It is only valid on the code of a card, not on
	// the code of one of its faces.
	SetAside []string `json:"setAside,omitempty"`
}

// ScenarioDef is a hand-written scenario setup, completed at build time with
// the data derived from the sources.
type ScenarioDef struct {
	ID         string `json:"id"`
	VillainSet string `json:"villainSet"`
	// Sets lists the encounter sets the scenario's rules add to the villain
	// set, e.g. Taskmaster's Hydra Patrol.
	Sets []string `json:"sets,omitempty"`
	// SetsAside lists the encounter sets the scenario's rules bring besides the
	// villain set and set aside whole, each in a pile of its own to shuffle in
	// later, as Mister Sinister's Flight, Super Strength and Telepathy. They
	// come with the scenario, unlike the sets of ModularsAside, which the host
	// picks. A self-contained scenario cannot have any.
	SetsAside []string `json:"setsAside,omitempty"`
	// Covers lists other candidate sets whose scenario entries are merged
	// into this one, for scenarios made of several villain or leader sets.
	Covers   []string                       `json:"covers,omitempty"`
	Piles    []pack.Pile                    `json:"piles"`
	Start    map[pack.Difficulty]pack.Start `json:"start"`
	SetAside []string                       `json:"setAside,omitempty"`
	// Decks are the scenario's own decks; a stage pile that names one is laid
	// out with it.
	Decks []pack.ScenarioDeck `json:"decks,omitempty"`
	// SelfContained scenarios use only their own cards: no modular set is picked.
	SelfContained bool `json:"selfContained,omitempty"`
	// NoObligations keeps the heroes' obligations out of the encounter deck,
	// for a scenario whose setup removes them from the game, as Kang's does.
	// The nemesis sets are still set aside.
	NoObligations bool `json:"noObligations,omitempty"`
	// ModularsAside sets each modular set the host picks aside in a pile of
	// its own instead of the encounter deck, for a scenario whose setup sets
	// them aside to shuffle in one at a time, as The Hood's does. A
	// self-contained scenario cannot have it.
	ModularsAside bool `json:"modularsAside,omitempty"`
	// ShuffleStages lists the keys of the stages whose places in the villain's
	// row setup shuffles among themselves, for villains laid out in a random
	// order, as the Four Horsemen. The other stages keep their places.
	ShuffleStages []string `json:"shuffleStages,omitempty"`
	// Active is the key of the stage the active counter starts under. When
	// ShuffleStages lists that stage, the counter starts under the stage that
	// took its place in Piles.
	Active string `json:"active,omitempty"`
	// MainSchemes lists the main scheme sets the scenario is played with, for
	// a scenario whose villain set has no main scheme of its own.
	MainSchemes []string `json:"mainSchemes,omitempty"`
	// Areas lists the out-of-play game areas the scenario's rules add, each
	// with a key, unique in the scenario, and the label the table shows:
	// [{"key": "collection", "label": "The Collection"}]. Setup lays out one
	// shared, public pile per area, next to the victory display; players move
	// cards in and out of it by hand.
	Areas []pack.ScenarioArea `json:"areas,omitempty"`
	// Recommended lists the modular sets the scenario recommends. When
	// present, even empty, it replaces Cerebro's list, for scenarios Cerebro
	// recommends nothing for (The Hood).
	Recommended []string `json:"recommended,omitempty"`
}

// SetDef completes a generated set with hand-written setup data.
type SetDef struct {
	// Name is the English name to use instead of the one the sources give, for
	// the sets they misspell (marvelcdb's "M.O.D.O.K"). Cerebro's
	// recommendations are matched by this name.
	Name string `json:"name,omitempty"`
	// InPlay lists, per difficulty, the cards of the set that start in play
	// instead of in the encounter deck (the "Setup." keyword, or the cards a
	// main scheme set's 1A Setup puts in play: Daily Bugle, Out Front, Master
	// Key).
	InPlay map[pack.Difficulty][]pack.FaceRef `json:"inPlay,omitempty"`
	// Setup lists the cards a hero set's identity Setup puts in play, which
	// start in their player's row right of the identity instead of in the
	// deck (Spectrum's energy forms). Unlike InPlay, it does not depend on the
	// difficulty.
	Setup []pack.FaceRef `json:"setup,omitempty"`
	// Unlisted keeps the set out of the lobby, e.g. the PvP standard set.
	Unlisted bool `json:"unlisted,omitempty"`
	// Side makes a hero_special set one of its hero's side decks.
	Side *pack.SideDeck `json:"side,omitempty"`
	// SetAside lists the cards the set puts aside, out of play, at setup. A
	// hero set puts them on its player's set-aside pile; they may belong to
	// another set. An encounter set (modular, standard, expert or main scheme)
	// puts its own cards on the scenario's set-aside pile, out of the
	// encounter deck, as Dreadpool does for Crisis of Infinite Deadpools.
	SetAside []string `json:"setAside,omitempty"`
	// MainScheme makes the set a main scheme set, which the sources list as a
	// villain set although it has no villain card.
	MainScheme bool `json:"mainScheme,omitempty"`
	// Kind is the set kind to use instead of the one the sources give, for
	// the sets they mistype, e.g. the Fear No Evil Underlings, which marvelcdb
	// types as villain sets. A main scheme set uses MainScheme instead.
	Kind string `json:"kind,omitempty"`
	// Exclude lists the cards the sources wrongly put in the set, e.g. a
	// player-side reprint of an encounter card. They become cards without a
	// set, with the back such a card has, and stay in their pack, where a
	// deck may still use them.
	Exclude []string `json:"exclude,omitempty"`
	// Villains lists the villain sets whose villains the scenario of a villain
	// set without villain card of its own uses, e.g. the Marauders of Morlock
	// Siege. They get no scenario entry of their own, and the scenario takes
	// its image from their lowest-code villain card. It does not make the
	// scenario playable.
	Villains []string `json:"villains,omitempty"`
	// ImageCard is the code of the villain or leader card whose first face is
	// the lobby image of the set's scenario, instead of the lowest-code villain
	// card of the set or of the sets it absorbs.
	ImageCard string `json:"imageCard,omitempty"`
}

// Names are the hand-written names of one language, for the packs, sets and
// card faces the sources leave untranslated or misname. They win over the
// sources.
type Names struct {
	Packs map[string]string `json:"packs,omitempty"` // by pack code
	Sets  map[string]string `json:"sets,omitempty"`  // by set code
	// Cards is keyed by marvelcdb face code: the card code of a single-faced
	// card, the card code and a letter for each face of the others.
	Cards map[string]string `json:"cards,omitempty"`
}

// Curated is the content of a curated data directory.
type Curated struct {
	Scenarios []ScenarioDef
	Cards     map[string]CardOverride
	// Sets is keyed by set code. Whether each set and card exists is checked
	// at build time, against the generated catalog.
	Sets map[string]SetDef
	// Names is keyed by language code, e.g. "fr". Whether each pack, set and
	// face exists is checked at build time too.
	Names map[string]Names
	// Records are the hand-written card records, one per file, in file name
	// order. The build maps each file's pack to a source pack, and adds a card
	// only while no source holds its base code.
	Records []RecordPack
}

// Load reads dir/scenarios/*.json and the optional dir/records/*.json,
// dir/cards.json, dir/sets.json and dir/names.json.
// Unknown fields are rejected so that typos in hand-written files surface.
func Load(dir string) (Curated, error) {
	var curated Curated

	paths, err := filepath.Glob(filepath.Join(dir, "scenarios", "*.json"))
	if err != nil {
		return Curated{}, fmt.Errorf("list curated scenarios: %w", err)
	}
	idFiles := make(map[string]string)
	villainSetFiles := make(map[string]string)
	for _, path := range paths { // Glob returns the paths sorted
		var def ScenarioDef
		if err := readStrict(path, &def); err != nil {
			return Curated{}, err
		}
		if err := checkScenarioDef(def); err != nil {
			return Curated{}, fmt.Errorf("%s: %w", path, err)
		}
		if other, taken := idFiles[def.ID]; taken {
			return Curated{}, fmt.Errorf("scenario id %q is defined in %s and %s", def.ID, other, path)
		}
		if other, taken := villainSetFiles[def.VillainSet]; taken {
			return Curated{}, fmt.Errorf("villain set %q is defined in %s and %s", def.VillainSet, other, path)
		}
		idFiles[def.ID] = path
		villainSetFiles[def.VillainSet] = path
		curated.Scenarios = append(curated.Scenarios, def)
	}

	curated.Records, err = loadRecords(dir)
	if err != nil {
		return Curated{}, err
	}

	err = readStrict(filepath.Join(dir, "cards.json"), &curated.Cards)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Curated{}, err
	}

	setsPath := filepath.Join(dir, "sets.json")
	err = readStrict(setsPath, &curated.Sets)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Curated{}, err
	}
	if err := checkSetDefs(curated.Sets); err != nil {
		return Curated{}, fmt.Errorf("%s: %w", setsPath, err)
	}

	namesPath := filepath.Join(dir, "names.json")
	err = readStrict(namesPath, &curated.Names)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Curated{}, err
	}
	if err := checkNames(curated.Names); err != nil {
		return Curated{}, fmt.Errorf("%s: %w", namesPath, err)
	}
	return curated, nil
}

// checkScenarioDef rejects the decks, stages and starting layouts that setup
// could not lay out.
func checkScenarioDef(def ScenarioDef) error {
	decks := make(map[string]bool, len(def.Decks)) // by key: is it an encounter deck
	encounter := false
	for _, deck := range def.Decks {
		_, taken := decks[deck.Key]
		switch {
		case deck.Key == "":
			return errors.New("deck has no key")
		case taken:
			return fmt.Errorf("duplicate deck key %q", deck.Key)
		case deck.Label == "":
			return fmt.Errorf("deck %q has no label", deck.Key)
		case len(deck.Sets) == 0 && len(deck.Cards) == 0 && len(deck.ModularCards) == 0 && deck.Drawn == nil:
			return fmt.Errorf("deck %q has no sets, cards, modularCards or drawn", deck.Key)
		case !deck.Discard.Valid():
			return fmt.Errorf("deck %q has an unknown discard rule %q", deck.Key, deck.Discard)
		case deck.Encounter && deck.Discard == pack.DiscardBottom:
			return fmt.Errorf("deck %q: an encounter deck cannot have the discard rule %q", deck.Key, deck.Discard)
		}
		if err := checkModularCards(deck, def.SelfContained); err != nil {
			return err
		}
		decks[deck.Key] = deck.Encounter
		encounter = encounter || deck.Encounter
	}
	if err := checkDrawnCards(def.Decks); err != nil {
		return err
	}
	if encounter && !def.SelfContained {
		return errors.New("an encounter deck needs a selfContained scenario")
	}
	// A self-contained scenario is played without any modular set to set aside.
	if def.ModularsAside && def.SelfContained {
		return errors.New("modularsAside needs a scenario that is not selfContained")
	}
	// An encounter deck of the scenario replaces the classic one and its
	// discard pile: the owner's discard pile a deck defaults to is missing.
	if encounter {
		for _, deck := range def.Decks {
			if deck.Discard != pack.DiscardOwner {
				continue
			}
			rules := fmt.Sprintf("%q, %q or %q", pack.DiscardOwn, pack.DiscardBottom, pack.DiscardNone)
			if deck.Encounter {
				rules = fmt.Sprintf("%q or %q", pack.DiscardOwn, pack.DiscardNone)
			}
			return fmt.Errorf("deck %q needs a discard rule (%s): the scenario has no encounter discard pile",
				deck.Key, rules)
		}
	}
	if err := checkSets(def, encounter); err != nil {
		return err
	}
	if err := checkSetsAside(def); err != nil {
		return err
	}
	if err := checkMainSchemes(def); err != nil {
		return err
	}
	if err := checkAreas(def.Areas); err != nil {
		return err
	}
	if code, found := firstDuplicate(def.Recommended); found {
		return fmt.Errorf("duplicate recommended set %q", code)
	}

	stages := make(map[string]pack.Pile, len(def.Piles))
	for _, pile := range def.Piles {
		if _, taken := stages[pile.Key]; taken {
			return fmt.Errorf("duplicate stage key %q", pile.Key)
		}
		// The first card stays first: two cards leave nothing to shuffle.
		if pile.Shuffle && len(pile.Cards) < 3 {
			return fmt.Errorf("stage %q shuffles %d cards, want at least 3", pile.Key, len(pile.Cards))
		}
		stages[pile.Key] = pile
	}
	linked := make(map[string]string)
	for _, pile := range def.Piles {
		if pile.Deck == "" {
			continue
		}
		if _, found := decks[pile.Deck]; !found {
			return fmt.Errorf("stage %q names unknown deck %q", pile.Key, pile.Deck)
		}
		if other, taken := linked[pile.Deck]; taken {
			return fmt.Errorf("deck %q is named by stages %q and %q", pile.Deck, other, pile.Key)
		}
		linked[pile.Deck] = pile.Key
	}
	if _, found := stages[def.Active]; def.Active != "" && !found {
		return fmt.Errorf("active names unknown stage %q", def.Active)
	}
	if err := checkShuffleStages(def.ShuffleStages, stages); err != nil {
		return err
	}
	return checkStarts(def.Start, def.Piles, stages, decks)
}

// checkShuffleStages rejects a list of stages to shuffle that has fewer than
// two of them, which leaves nothing to shuffle, that names an unknown stage or
// that lists one twice. stages holds the stages of the scenario by key.
func checkShuffleStages(keys []string, stages map[string]pack.Pile) error {
	if keys == nil {
		return nil
	}
	if len(keys) < 2 {
		return fmt.Errorf("shuffleStages lists %d stages, want at least 2", len(keys))
	}
	for _, key := range keys {
		if _, found := stages[key]; !found {
			return fmt.Errorf("shuffleStages names unknown stage %q", key)
		}
	}
	if key, found := firstDuplicate(keys); found {
		return fmt.Errorf("shuffleStages lists stage %q twice", key)
	}
	return nil
}

// checkModularCards rejects the modular cards of a deck of a self-contained
// scenario, which is played without any modular set, and those listed twice or
// among the deck's cards too, which setup would put in the deck twice.
func checkModularCards(deck pack.ScenarioDeck, selfContained bool) error {
	if len(deck.ModularCards) == 0 {
		return nil
	}
	if selfContained {
		return fmt.Errorf("deck %q: modularCards need a scenario that is not selfContained", deck.Key)
	}
	if code, found := firstDuplicate(deck.ModularCards); found {
		return fmt.Errorf("deck %q: duplicate modular card %q", deck.Key, code)
	}
	for _, code := range deck.ModularCards {
		if slices.Contains(deck.Cards, code) {
			return fmt.Errorf("deck %q lists card %q in both cards and modularCards", deck.Key, code)
		}
	}
	return nil
}

// checkDrawnCards rejects the cards drawn from a deck the scenario does not
// have, from a deck that draws cards itself, to or from an encounter deck, or to
// an ordered deck, where a random card has no place in the listed order, and
// the groups to draw from that setup could not follow: a deck with none, a
// group with fewer than two cards, which leaves nothing to chance, a card the
// other deck does not list, and a card listed twice, in one group or in two,
// which could leave a group without any card to draw.
func checkDrawnCards(decks []pack.ScenarioDeck) error {
	decksByKey := make(map[string]pack.ScenarioDeck, len(decks))
	for _, deck := range decks {
		decksByKey[deck.Key] = deck
	}

	var drawnCodes []string
	for _, deck := range decks {
		if deck.Drawn == nil {
			continue
		}
		from, found := decksByKey[deck.Drawn.From]
		switch {
		case deck.Encounter:
			return fmt.Errorf("deck %q: an encounter deck cannot draw cards", deck.Key)
		case deck.Ordered:
			return fmt.Errorf("deck %q: an ordered deck cannot draw cards", deck.Key)
		case !found:
			return fmt.Errorf("deck %q draws cards from unknown deck %q", deck.Key, deck.Drawn.From)
		case from.Encounter:
			return fmt.Errorf("deck %q draws cards from encounter deck %q", deck.Key, from.Key)
		case from.Drawn != nil:
			return fmt.Errorf("deck %q draws cards from deck %q, which draws cards too", deck.Key, from.Key)
		case len(deck.Drawn.OneOf) == 0:
			return fmt.Errorf("deck %q draws cards from no group", deck.Key)
		}
		for _, group := range deck.Drawn.OneOf {
			if len(group) < 2 {
				return fmt.Errorf("deck %q draws from a group of %d cards, want at least 2", deck.Key, len(group))
			}
			for _, code := range group {
				if !slices.Contains(from.Cards, code) {
					return fmt.Errorf("deck %q draws card %q, which deck %q does not list", deck.Key, code, from.Key)
				}
			}
			drawnCodes = append(drawnCodes, group...)
		}
	}
	if code, found := firstDuplicate(drawnCodes); found {
		return fmt.Errorf("card %q is drawn twice", code)
	}
	return nil
}

// checkSets rejects the encounter sets listed twice or naming the villain set,
// and those of a scenario with its own encounter deck: they join the classic
// encounter deck only.
func checkSets(def ScenarioDef, encounter bool) error {
	if len(def.Sets) == 0 {
		return nil
	}
	if encounter {
		return errors.New("encounter sets need a scenario without an encounter deck")
	}
	if slices.Contains(def.Sets, def.VillainSet) {
		return fmt.Errorf("encounter set %q is the villain set", def.VillainSet)
	}
	if code, found := firstDuplicate(def.Sets); found {
		return fmt.Errorf("duplicate encounter set %q", code)
	}
	return nil
}

// checkSetsAside rejects the sets set aside whole that are listed twice, that
// name the villain set, that join the encounter deck too or that a scenario
// deck lists, since setup would give their cards to that deck and leave their
// set-aside pile empty. It also rejects those of a self-contained scenario, the
// only kind with its own encounter deck: they are shuffled into the classic
// encounter deck only.
func checkSetsAside(def ScenarioDef) error {
	if len(def.SetsAside) == 0 {
		return nil
	}
	if def.SelfContained {
		return errors.New("setsAside needs a scenario that is not selfContained")
	}
	if slices.Contains(def.SetsAside, def.VillainSet) {
		return fmt.Errorf("set-aside set %q is the villain set", def.VillainSet)
	}
	if code, found := firstDuplicate(def.SetsAside); found {
		return fmt.Errorf("duplicate set-aside set %q", code)
	}
	for _, code := range def.SetsAside {
		if slices.Contains(def.Sets, code) {
			return fmt.Errorf("set %q is in both sets and setsAside", code)
		}
		for _, deck := range def.Decks {
			if slices.Contains(deck.Sets, code) {
				return fmt.Errorf("set %q is in both deck %q and setsAside", code, deck.Key)
			}
		}
	}
	return nil
}

// checkMainSchemes rejects the main scheme sets listed twice, those of a
// self-contained scenario, which is played without any set picked in the lobby,
// those of a scenario with a stage under the key setup gives the stage of the
// chosen main scheme, and those of a scenario with recommended sets, which the
// build would drop: the modular sets come with the main scheme set.
func checkMainSchemes(def ScenarioDef) error {
	if len(def.MainSchemes) == 0 {
		return nil
	}
	if def.SelfContained {
		return errors.New("main scheme sets need a scenario that is not selfContained")
	}
	if slices.ContainsFunc(def.Piles, func(pile pack.Pile) bool { return pile.Key == pack.MainSchemeStage }) {
		return fmt.Errorf("main scheme sets need a scenario without a stage %q", pack.MainSchemeStage)
	}
	if len(def.Recommended) > 0 {
		return errors.New("recommended sets need a scenario without main scheme sets: they come with the main scheme set")
	}
	if code, found := firstDuplicate(def.MainSchemes); found {
		return fmt.Errorf("duplicate main scheme set %q", code)
	}
	return nil
}

// checkAreas rejects the out-of-play areas without a key or a label, and the
// keys or labels listed twice: the table tells the areas apart by both.
func checkAreas(areas []pack.ScenarioArea) error {
	keys := make(map[string]bool, len(areas))
	labels := make(map[string]bool, len(areas))
	for _, area := range areas {
		switch {
		case area.Key == "":
			return errors.New("area has no key")
		case area.Label == "":
			return fmt.Errorf("area %q has no label", area.Key)
		case keys[area.Key]:
			return fmt.Errorf("duplicate area key %q", area.Key)
		case labels[area.Label]:
			return fmt.Errorf("duplicate area label %q", area.Label)
		}
		keys[area.Key] = true
		labels[area.Label] = true
	}
	return nil
}

// firstDuplicate returns the first code of codes listed a second time, and
// whether there is one.
func firstDuplicate(codes []string) (string, bool) {
	listed := make(map[string]bool, len(codes))
	for _, code := range codes {
		if listed[code] {
			return code, true
		}
		listed[code] = true
	}
	return "", false
}

// checkDifficulties rejects the keys of byDifficulty other than Standard and
// Expert, the only difficulties the lobby offers.
func checkDifficulties[V any](byDifficulty map[pack.Difficulty]V) error {
	for _, difficulty := range slices.Sorted(maps.Keys(byDifficulty)) {
		if difficulty != pack.Standard && difficulty != pack.Expert {
			return fmt.Errorf("unknown difficulty %q", difficulty)
		}
	}
	return nil
}

// checkStarts makes sure the scenario has a Standard and an Expert setup and
// nothing else, the only difficulties the lobby offers, and that each setup
// starts every stage on one of its own cards, puts in-play cards with
// existing stages, and starts existing decks on a face that is not negative,
// an encounter deck on face 0 only: a card dealt face down from it that
// lacked the start face would enter the table on face 0, and stand out among
// the others in the views. decks tells, by key, whether each scenario deck is
// an encounter deck. Whether every card of a deck has its start face is checked
// at build time, against the generated catalog.
func checkStarts(
	starts map[pack.Difficulty]pack.Start,
	piles []pack.Pile,
	stages map[string]pack.Pile,
	decks map[string]bool,
) error {
	if err := checkDifficulties(starts); err != nil {
		return err
	}
	for _, difficulty := range []pack.Difficulty{pack.Standard, pack.Expert} {
		start, found := starts[difficulty]
		if !found {
			return fmt.Errorf("no %s setup", difficulty)
		}
		for _, pile := range piles {
			if _, found := start.Top[pile.Key]; !found {
				return fmt.Errorf("%s setup has no top card for stage %q", difficulty, pile.Key)
			}
		}
		for _, key := range slices.Sorted(maps.Keys(start.Top)) {
			top := start.Top[key]
			stage, found := stages[key]
			if !found {
				return fmt.Errorf("%s top card %s names unknown stage %q", difficulty, top.Card, key)
			}
			if !slices.Contains(stage.Cards, top.Card) {
				return fmt.Errorf("%s top card %s is not in stage %q", difficulty, top.Card, key)
			}
		}
		for _, ref := range start.InPlay {
			if _, found := stages[ref.With]; ref.With != "" && !found {
				return fmt.Errorf("in-play card %q (%s) is with unknown stage %q", ref.Card, difficulty, ref.With)
			}
		}
		for _, key := range slices.Sorted(maps.Keys(start.Decks)) {
			deck := start.Decks[key]
			encounter, found := decks[key]
			switch {
			case !found:
				return fmt.Errorf("%s setup starts unknown deck %q", difficulty, key)
			case deck.Face < 0:
				return fmt.Errorf("%s setup starts deck %q on face %d", difficulty, key, deck.Face)
			case deck.Face != 0 && encounter:
				return fmt.Errorf("%s setup starts encounter deck %q on face %d, not 0", difficulty, key, deck.Face)
			}
		}
	}
	return nil
}

// checkSetDefs rejects the in-play cards listed under an unknown difficulty,
// which setup would silently ignore, the unknown set kinds, the main scheme
// kind, which only MainScheme gives along with its checks, the kinds given
// to a main scheme set, which MainScheme already decides, the side decks
// without a label, which the table could not name, the side decks without a
// back, whose cards would keep backs of their own that give away the face-down
// top card, the side decks with an unknown back or discard rule, and the
// encounter side decks without the encounter back, whose encounter cards
// would show another back in the encounter deck.
func checkSetDefs(defs map[string]SetDef) error {
	for _, code := range slices.Sorted(maps.Keys(defs)) {
		def := defs[code]
		if def.Kind != "" {
			switch {
			case def.Kind == pack.SetKindMainScheme:
				return fmt.Errorf("set %q: use mainScheme for a main scheme set", code)
			case !validSetKind(def.Kind):
				return fmt.Errorf("set %q: unknown kind %q", code, def.Kind)
			case def.MainScheme:
				return fmt.Errorf("set %q: kind and mainScheme both decide the set kind", code)
			}
		}
		if err := checkDifficulties(def.InPlay); err != nil {
			return fmt.Errorf("set %q: %w", code, err)
		}
		if side := def.Side; side != nil {
			switch {
			case side.Label == "":
				return fmt.Errorf("set %q: side deck has no label", code)
			case side.Back == "":
				return fmt.Errorf("set %q: side deck has no back", code)
			case !validSideBack(side.Back):
				return fmt.Errorf("set %q: side deck has an unknown back %q", code, side.Back)
			case side.Encounter && side.Back != pack.BackEncounter:
				return fmt.Errorf("set %q: encounter side deck has the %q back, want %q", code, side.Back,
					pack.BackEncounter)
			case !side.Discard.Valid():
				return fmt.Errorf("set %q: side deck has an unknown discard rule %q", code, side.Discard)
			}
		}
	}
	return nil
}

// checkNames rejects the empty names, which would leave the English name in
// place without a word.
func checkNames(names map[string]Names) error {
	for _, lang := range slices.Sorted(maps.Keys(names)) {
		for _, code := range slices.Sorted(maps.Keys(names[lang].Packs)) {
			if names[lang].Packs[code] == "" {
				return fmt.Errorf("%s pack %q: empty name", lang, code)
			}
		}
		for _, code := range slices.Sorted(maps.Keys(names[lang].Sets)) {
			if names[lang].Sets[code] == "" {
				return fmt.Errorf("%s set %q: empty name", lang, code)
			}
		}
		for _, code := range slices.Sorted(maps.Keys(names[lang].Cards)) {
			if names[lang].Cards[code] == "" {
				return fmt.Errorf("%s card %q: empty name", lang, code)
			}
		}
	}
	return nil
}

// validSetKind reports whether kind is one of the set kinds a curated set may
// give: all the kinds the code reads but the main scheme kind, which MainScheme
// gives.
func validSetKind(kind string) bool {
	switch kind {
	case pack.SetKindHero, pack.SetKindHeroSpecial, pack.SetKindVillain, pack.SetKindLeader,
		pack.SetKindUnderling, pack.SetKindModular, pack.SetKindStandard, pack.SetKindExpert,
		pack.SetKindNemesis:
		return true
	default:
		return false
	}
}

// validSideBack reports whether back is one of the printed backs a side deck
// may share.
func validSideBack(back pack.Back) bool {
	switch back {
	case pack.BackPlayer, pack.BackEncounter, pack.BackVillain:
		return true
	default:
		return false
	}
}

func readStrict(path string, v any) error {
	data, err := os.ReadFile(path) //nolint:gosec // path built from the curated directory
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(v); err != nil {
		return fmt.Errorf("decode %s: %w", path, err)
	}
	return nil
}
