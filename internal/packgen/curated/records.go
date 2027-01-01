package curated

import (
	"errors"
	"fmt"
	"maps"
	"net/url"
	"path/filepath"
	"slices"
	"strings"

	"github.com/alexandreroman/intothefray/internal/pack"
)

// FacePlaceholder is the part of a record image URL template that the
// build replaces with the face code.
const FacePlaceholder = "{face}"

// recordTypeRules is the type of a rules card. No source gives it: only
// hand-written records hold such cards.
const recordTypeRules = "rules"

// RecordPack is a hand-written file of card records, for the cards of a pack
// the sources do not hold yet. The build expands each card into marvelcdb
// records, and drops it once a source holds its code.
type RecordPack struct {
	// Source credits where the records were transcribed from.
	Source string         `json:"source"`
	Pack   RecordPackInfo `json:"pack"`
	// Image is the absolute https URL template of the face images, where
	// {face} stands for the face code, e.g.
	// "https://example.test/scans.zip#{face}.png". Without it, the faces
	// have no record image, and take theirs from the overrides of cards.json,
	// such as CardOverride.Octgn.
	Image string `json:"image,omitempty"`
	// Sets is keyed by set code.
	Sets  map[string]RecordSet `json:"sets"`
	Cards []RecordCard         `json:"cards"`
}

// RecordPackInfo is the pack the records belong to, unless the sources hold a
// pack of the same code or name.
type RecordPackInfo struct {
	Code     string `json:"code"`
	Name     string `json:"name"`
	Position int    `json:"position"`
}

// RecordSet is an encounter set of a record file.
type RecordSet struct {
	Name string `json:"name"`
	// Type is the marvelcdb card_set_type_name_code: villain, modular,
	// nemesis, standard or expert.
	Type string `json:"type"`
}

// RecordCard is a hand-written card. The loader applies no default: the build
// reads a zero Quantity as 1 and an empty Faction as "encounter".
type RecordCard struct {
	// Code is the 5-digit card code. A single face keeps it; the faces of a
	// multi-face card add a, b, and so on.
	Code string `json:"code"`
	// Set is a key of the file's sets.
	Set string `json:"set"`
	// Type is the marvelcdb type_code of the card's faces, or "rules".
	Type     string       `json:"type"`
	Quantity int          `json:"quantity,omitempty"`
	Faction  string       `json:"faction,omitempty"` // marvelcdb faction_code
	Faces    []RecordFace `json:"faces"`
}

// RecordFace is one printed face of a hand-written card.
type RecordFace struct {
	Name    string `json:"name"`
	Subname string `json:"subname,omitempty"`
	Stage   string `json:"stage,omitempty"`
	// Type is the marvelcdb type_code of the face, or "rules", when it differs
	// from the card's.
	Type string `json:"type,omitempty"`
}

// loadRecords reads the optional dir/records/*.json, in file name order, and
// rejects the records the build could not expand and the pack and card codes
// defined twice.
func loadRecords(dir string) ([]RecordPack, error) {
	paths, err := filepath.Glob(filepath.Join(dir, "records", "*.json"))
	if err != nil {
		return nil, fmt.Errorf("list curated records: %w", err)
	}
	var records []RecordPack
	packFiles := make(map[string]string)
	cardFiles := make(map[string]string)
	for _, path := range paths { // Glob returns the paths sorted
		var record RecordPack
		if err := readStrict(path, &record); err != nil {
			return nil, err
		}
		if err := checkRecordPack(record); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		if other, taken := packFiles[record.Pack.Code]; taken {
			return nil, fmt.Errorf("pack %q is defined in %s and %s", record.Pack.Code, other, path)
		}
		packFiles[record.Pack.Code] = path
		// checkRecordPack already rejects a card defined twice in one file.
		for _, card := range record.Cards {
			if other, taken := cardFiles[card.Code]; taken {
				return nil, fmt.Errorf("card %q is defined in %s and %s", card.Code, other, path)
			}
			cardFiles[card.Code] = path
		}
		records = append(records, record)
	}
	return records, nil
}

// checkRecordPack rejects a record file with an incomplete pack, an unusable
// image template, an incomplete set, or a card that checkRecordCard rejects or
// that the file defines twice.
func checkRecordPack(record RecordPack) error {
	info := record.Pack
	switch {
	case info.Code == "":
		return errors.New("pack has no code")
	case info.Name == "":
		return fmt.Errorf("pack %q has no name", info.Code)
	case info.Position < 1:
		return fmt.Errorf("pack %q: position %d is below 1", info.Code, info.Position)
	}
	if record.Image != "" {
		if err := checkRecordImage(record.Image); err != nil {
			return err
		}
	}
	for _, code := range slices.Sorted(maps.Keys(record.Sets)) {
		set := record.Sets[code]
		if set.Name == "" {
			return fmt.Errorf("set %q has no name", code)
		}
		if !validRecordSetType(set.Type) {
			return fmt.Errorf("set %q: unknown type %q", code, set.Type)
		}
	}
	codes := make(map[string]bool, len(record.Cards))
	for _, card := range record.Cards {
		if codes[card.Code] {
			return fmt.Errorf("card %q is defined twice", card.Code)
		}
		codes[card.Code] = true
		if err := checkRecordCard(card, record.Sets); err != nil {
			return err
		}
	}
	return nil
}

// checkRecordImage rejects an image URL template that is not an absolute
// https URL or that has no placeholder for the face code.
func checkRecordImage(image string) error {
	if !IsHTTPSURL(image) {
		return fmt.Errorf("image %q is not an absolute https URL", image)
	}
	if !strings.Contains(image, FacePlaceholder) {
		return fmt.Errorf("image %q has no %s for the face code", image, FacePlaceholder)
	}
	return nil
}

// IsHTTPSURL reports whether s is an absolute https URL, the only kind the
// image pipeline fetches.
func IsHTTPSURL(s string) bool {
	u, err := url.Parse(s)
	return err == nil && u.Scheme == "https" && u.Host != ""
}

// checkRecordCard rejects a card whose code is not 5 digits, without a type
// or a face, of an unknown type or faction, with a negative quantity, of a set
// the file does not define, or with a face without name or of an unknown type.
func checkRecordCard(card RecordCard, sets map[string]RecordSet) error {
	switch {
	case !pack.IsCardCode(card.Code):
		return fmt.Errorf("card %q: the code is not 5 digits", card.Code)
	case card.Type == "":
		return fmt.Errorf("card %q has no type", card.Code)
	case !validRecordType(card.Type):
		return fmt.Errorf("card %q: unknown type %q", card.Code, card.Type)
	case card.Faction != "" && !validRecordFaction(card.Faction):
		return fmt.Errorf("card %q: unknown faction %q", card.Code, card.Faction)
	case card.Quantity < 0:
		return fmt.Errorf("card %q: negative quantity %d", card.Code, card.Quantity)
	case len(card.Faces) == 0:
		return fmt.Errorf("card %q has no face", card.Code)
	}
	if _, found := sets[card.Set]; !found {
		return fmt.Errorf("card %q: unknown set %q", card.Code, card.Set)
	}
	for i, face := range card.Faces {
		if face.Name == "" {
			return fmt.Errorf("card %q: face %d has no name", card.Code, i+1)
		}
		if face.Type != "" && !validRecordType(face.Type) {
			return fmt.Errorf("card %q: face %d: unknown type %q", card.Code, i+1, face.Type)
		}
	}
	return nil
}

// validRecordSetType reports whether setType is one of the encounter set
// types a record file may define.
func validRecordSetType(setType string) bool {
	switch setType {
	case pack.SetKindVillain, pack.SetKindModular, pack.SetKindNemesis, pack.SetKindStandard, pack.SetKindExpert:
		return true
	default:
		return false
	}
}

// validRecordType reports whether typeCode is a marvelcdb type_code the
// build knows, the face types it reads, the player card types and the other
// encounter card types, or the type of a rules card.
func validRecordType(typeCode string) bool {
	if pack.IsSchemeFace(typeCode) || pack.IsPlayerCardType(typeCode) {
		return true
	}
	switch typeCode {
	case pack.FaceTypeHero, pack.FaceTypeAlterEgo, pack.FaceTypeVillain, pack.FaceTypeLeader, pack.FaceTypeObligation,
		"attachment", "environment", "minion", "treachery",
		"evidence_means", "evidence_motive", "evidence_opportunity",
		recordTypeRules:
		return true
	default:
		return false
	}
}

// validRecordFaction reports whether faction is a marvelcdb faction_code:
// the encounter and campaign factions the build reads, and the player ones.
func validRecordFaction(faction string) bool {
	switch faction {
	case "encounter", "campaign", "hero", "basic", "aggression", "justice", "leadership", "protection", "pool":
		return true
	default:
		return false
	}
}
