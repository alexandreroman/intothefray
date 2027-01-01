// Package build derives the packs and their index from the marvelcdb, mc4db
// and Cerebro records, the French names of mc4db, fr.marvelcdb and cgbuilder,
// the curated data (French names included) and the image manifest, and lists
// the image sources of every face for the image pipeline that writes that
// manifest.
package build

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode"

	"github.com/alexandreroman/intothefray/internal/pack"
	"github.com/alexandreroman/intothefray/internal/packgen/cdn"
	"github.com/alexandreroman/intothefray/internal/packgen/cerebro"
	"github.com/alexandreroman/intothefray/internal/packgen/curated"
	"github.com/alexandreroman/intothefray/internal/packgen/marvelcdb"
)

const baseCodeLength = 5 // digits of a code, without its face letter

// buildCards groups the marvelcdb entries into cards and returns them by pack
// code, sorted by code. A card is one base code with its faces, except for
// lettered codes that are distinct cards (see splitGroup). A face shows its
// English image of the manifest; a card with a face the manifest has no
// English image for cannot be displayed, and is returned as unsupported
// instead.
func buildCards(
	mc []marvelcdb.Card,
	overrides map[string]curated.CardOverride,
	manifest cdn.Manifest,
) (cards map[string][]pack.Card, unsupported []Unsupported) {
	entriesByCard, _, reprints := groupEntries(mc)
	reprintsByCard, unresolved := resolveReprints(reprints, entriesByCard)
	unsupported = append(unsupported, unresolved...)

	cards = make(map[string][]pack.Card)
	for code, entries := range entriesByCard {
		first := entries[0]
		faces, ok := buildFaces(entries, overrides, manifest)
		if !ok {
			unsupported = append(unsupported, Unsupported{
				Code:   code,
				Name:   first.Name,
				Pack:   first.PackCode,
				Reason: "no image",
			})
			for _, reprint := range reprintsByCard[code] {
				unsupported = append(unsupported, reportReprint(reprint, "original has no image"))
			}
			continue
		}
		cards[first.PackCode] = append(cards[first.PackCode], pack.Card{
			Code:     code,
			Faces:    faces,
			Set:      first.SetCode,
			Back:     backOf(first),
			Quantity: max(first.Quantity, 1),
			Aliases:  aliasesOf(code, entries, reprintsByCard[code]),
			SetAside: overrides[code].SetAside,
			Starting: isStarting(entries),
		})
	}

	for _, packCards := range cards {
		slices.SortFunc(packCards, func(a, b pack.Card) int { return cmp.Compare(a.Code, b.Code) })
	}
	slices.SortFunc(unsupported, func(a, b Unsupported) int { return cmp.Compare(a.Code, b.Code) })
	return cards, unsupported
}

// startingKeyword opens the text of a card with the Starting keyword: "You may
// add this card to your hand before drawing your starting hand."
const startingKeyword = "Starting."

// isStarting reports whether the card has the Starting keyword: the English
// text of one of its faces opens with it, past any leading HTML tags and
// white space. The word elsewhere in the text, as in "starting hand", does not
// count.
func isStarting(entries []marvelcdb.Card) bool {
	return slices.ContainsFunc(entries, func(entry marvelcdb.Card) bool {
		return strings.HasPrefix(trimLeadingTags(entry.EnglishText()), startingKeyword)
	})
}

// trimLeadingTags returns text without the HTML tags and the white space it
// opens with.
func trimLeadingTags(text string) string {
	for {
		text = strings.TrimLeftFunc(text, unicode.IsSpace)
		if !strings.HasPrefix(text, "<") {
			return text
		}
		end := strings.Index(text, ">")
		if end < 0 {
			return text
		}
		text = text[end+1:]
	}
}

// cerebroIDsOf maps the upper-case id of each Cerebro card to its id as
// Cerebro spells it, so that ids match whatever their case.
func cerebroIDsOf(cb []cerebro.Card) map[string]string {
	ids := make(map[string]string, len(cb))
	for _, card := range cb {
		ids[strings.ToUpper(card.ID)] = card.ID
	}
	return ids
}

// checkCardOverrides fails when a curated card override would silently do
// nothing or give an unusable value: its size, localized size, Cerebro, OCTGN
// or image override is keyed by a code that is not the code of a face of the
// records (a misspelt code, or the card code of a multi-face card), it names a
// Cerebro image that Cerebro does not have, its image is not an absolute https
// URL, or its localized size is unknown or in a language the build does not
// localize.
func checkCardOverrides(
	overrides map[string]curated.CardOverride,
	mc []marvelcdb.Card,
	cb []cerebro.Card,
) error {
	faceCodes := faceCodeSet(faceCodesOf(mc))
	cerebroIDs := cerebroIDsOf(cb)

	for _, code := range slices.Sorted(maps.Keys(overrides)) {
		override := overrides[code]
		if override.Size == "" && len(override.LocalizedSize) == 0 && override.Cerebro == "" &&
			override.Octgn == "" && override.Image == "" {
			continue
		}
		if !faceCodes[code] {
			return fmt.Errorf(
				"curated card %s: size, localized size, Cerebro, OCTGN and image overrides need the code of a face", code)
		}
		if err := checkLocalizedSize(override.LocalizedSize); err != nil {
			return fmt.Errorf("curated card %s: %w", code, err)
		}
		if override.Image != "" && !curated.IsHTTPSURL(override.Image) {
			return fmt.Errorf("curated card %s: image %q is not an absolute https URL", code, override.Image)
		}
		if override.Cerebro == "" {
			continue
		}
		if _, found := cerebroIDs[strings.ToUpper(override.Cerebro)]; !found {
			return fmt.Errorf("curated card %s: Cerebro image %s is not a Cerebro card", code, override.Cerebro)
		}
	}
	return nil
}

// checkLocalizedSize fails when a curated size is in a language the build does
// not localize, or is not a supported size.
func checkLocalizedSize(sizes map[string]pack.Size) error {
	for _, lang := range slices.Sorted(maps.Keys(sizes)) {
		if lang != french {
			return fmt.Errorf("localized size: language %q is not localized", lang)
		}
		if size := sizes[lang]; !size.Valid() {
			return fmt.Errorf("localized size: unknown %s size %q", lang, size)
		}
	}
	return nil
}

// relinkFaces returns the records with the links the curated overrides replace,
// leaving mc as it is. It comes before anything groups the records into cards,
// so that all agree on the cards (see groupEntries). It fails when an override
// is keyed by a code that is not the code of a face of the records, or links
// the face to anything but another face of the same base code.
func relinkFaces(mc []marvelcdb.Card, overrides map[string]curated.CardOverride) ([]marvelcdb.Card, error) {
	faceCodes := faceCodeSet(faceCodesOf(mc))
	for _, code := range slices.Sorted(maps.Keys(overrides)) {
		linked := overrides[code].Linked
		if linked == "" {
			continue
		}
		if !faceCodes[code] {
			return nil, fmt.Errorf("curated card %s: a linked override needs the code of a face", code)
		}
		if !faceCodes[linked] || linked == code || baseCode(linked) != baseCode(code) {
			return nil, fmt.Errorf("curated card %s: linked %s is not another face of the same card", code, linked)
		}
	}

	records := slices.Clone(mc)
	for i := range records {
		if linked := overrides[records[i].Code].Linked; linked != "" {
			records[i].LinkedTo = linked
		}
	}
	return records, nil
}

// canonicalCodes maps the code of each marvelcdb record that is a card or a
// face of a card to the canonical code of that card. Reprints and summary
// records of distinct lettered cards are not mapped.
func canonicalCodes(mc []marvelcdb.Card) map[string]string {
	_, codes, _ := groupEntries(mc)
	return codes
}

// groupEntries splits the records into the entries of each card, keyed by the
// card code and ordered by face letter, the canonical code of each entry, and
// the reprints, which are not cards. It is the single place that decides what
// the canonical code of a record is.
func groupEntries(mc []marvelcdb.Card) (
	entries map[string][]marvelcdb.Card,
	canonical map[string]string,
	reprints []marvelcdb.Card,
) {
	byBase := make(map[string][]marvelcdb.Card)
	for _, card := range mc {
		if card.DuplicateOf != "" {
			reprints = append(reprints, card)
			continue
		}
		base := baseCode(card.Code)
		byBase[base] = append(byBase[base], card)
	}

	entries = make(map[string][]marvelcdb.Card)
	canonical = make(map[string]string)
	for base, group := range byBase {
		for code, cardEntries := range splitGroup(base, group) {
			entries[code] = cardEntries
			for _, entry := range cardEntries {
				canonical[entry.Code] = code
			}
		}
	}
	return entries, canonical, reprints
}

// splitGroup turns the entries sharing a base code into cards. marvelcdb uses
// letter suffixes for the faces of one card, and also for distinct cards that
// share a number.
//   - A group with a linked chain (an entry links to another entry of the
//     group) is one card; unlinked entries are extra forms of that card.
//   - A group without any link and with several lettered entries is made of
//     distinct single-face cards, each keyed by its full lettered code.
//
// A bare entry is only a summary of the lettered ones, so it is dropped when
// the group has several entries.
func splitGroup(base string, group []marvelcdb.Card) map[string][]marvelcdb.Card {
	if len(group) > 1 {
		group = slices.DeleteFunc(group, func(card marvelcdb.Card) bool { return card.Code == base })
	}
	slices.SortFunc(group, func(a, b marvelcdb.Card) int { return cmp.Compare(a.Code, b.Code) })

	if len(group) < 2 || hasLinkedChain(group) {
		return map[string][]marvelcdb.Card{base: group}
	}
	cards := make(map[string][]marvelcdb.Card, len(group))
	for _, entry := range group {
		cards[entry.Code] = []marvelcdb.Card{entry}
	}
	return cards
}

func hasLinkedChain(group []marvelcdb.Card) bool {
	for _, entry := range group {
		if entry.LinkedTo == "" {
			continue
		}
		if slices.ContainsFunc(group, func(other marvelcdb.Card) bool { return other.Code == entry.LinkedTo }) {
			return true
		}
	}
	return false
}

// resolveReprints attaches each reprint to the card at the end of its
// duplicate_of_code chain. Reprints that cannot be attached are reported.
func resolveReprints(
	reprints []marvelcdb.Card,
	entries map[string][]marvelcdb.Card,
) (attached map[string][]marvelcdb.Card, unsupported []Unsupported) {
	originalOf := make(map[string]string, len(reprints))
	for _, reprint := range reprints {
		originalOf[reprint.Code] = reprint.DuplicateOf
	}

	attached = make(map[string][]marvelcdb.Card)
	for _, reprint := range reprints {
		root, reason := rootOf(reprint, originalOf, entries)
		if reason != "" {
			unsupported = append(unsupported, reportReprint(reprint, reason))
			continue
		}
		attached[root] = append(attached[root], reprint)
	}
	return attached, unsupported
}

// rootOf follows the reprint chain and returns the code of the original card,
// or the reason why the reprint cannot be attached to one.
func rootOf(
	reprint marvelcdb.Card,
	originalOf map[string]string,
	entries map[string][]marvelcdb.Card,
) (root, reason string) {
	visited := map[string]bool{reprint.Code: true}
	current := reprint.DuplicateOf
	for originalOf[current] != "" {
		if visited[current] {
			return "", "reprint cycle"
		}
		visited[current] = true
		current = originalOf[current]
	}

	// The original is either a distinct lettered card or a face of a base card.
	root = current
	faces, found := entries[root]
	if !found {
		root = baseCode(current)
		faces, found = entries[root]
	}
	if !found {
		return "", "original not found"
	}
	// The reprint code becomes an alias of the original card, which the
	// catalog could not load if it named a face the card does not have.
	if _, err := pack.AliasFace(strings.ToLower(reprint.Code), len(faces)); err != nil {
		return "", "reprint face missing from original"
	}
	return root, ""
}

func reportReprint(reprint marvelcdb.Card, reason string) Unsupported {
	return Unsupported{Code: reprint.Code, Name: reprint.Name, Pack: reprint.PackCode, Reason: reason}
}

func baseCode(code string) string {
	if len(code) > baseCodeLength {
		return code[:baseCodeLength]
	}
	return code
}

// buildFaces returns false when the manifest has no English image for a face.
func buildFaces(
	entries []marvelcdb.Card,
	overrides map[string]curated.CardOverride,
	manifest cdn.Manifest,
) ([]pack.Face, bool) {
	faces := make([]pack.Face, 0, len(entries))
	for _, entry := range entries {
		image, found := manifest.Image(entry.Code, english)
		if !found {
			return nil, false
		}

		face := pack.Face{
			Name:     entry.Name,
			Subname:  entry.Subname,
			Type:     entry.TypeCode,
			Stage:    entry.Stage,
			Size:     faceSize(entry, overrides[entry.Code]),
			Images:   []string{image},
			HandSize: entry.HandSize,
		}
		if entry.BaseThreat != nil {
			face.StartingThreat = &pack.Threat{Value: *entry.BaseThreat, PerPlayer: !entry.BaseThreatFixed}
		}
		faces = append(faces, face)
	}
	return faces, true
}

// cerebroImage returns the Cerebro image of a face: the one matching its code,
// or cerebroID when set. It is empty when Cerebro has no such image.
func cerebroImage(entry marvelcdb.Card, cerebroID string, cerebroIDs map[string]string) string {
	if cerebroID == "" {
		cerebroID = entry.Code
	}
	id, found := cerebroIDs[strings.ToUpper(cerebroID)]
	if !found {
		return ""
	}
	return cerebro.ImageURL(id)
}

// recordImage returns the image of the source record of a face, empty when the
// record has none.
func recordImage(entry marvelcdb.Card) string {
	if entry.ImageSrc == "" {
		return ""
	}
	return cmp.Or(entry.ImageHost, marvelcdb.BaseURL) + entry.ImageSrc
}

// faceSize returns the size of a face: the curated one when set, else the one
// of its card type.
func faceSize(entry marvelcdb.Card, override curated.CardOverride) pack.Size {
	if override.Size != "" {
		return override.Size
	}
	return sizeOf(entry.TypeCode)
}

// sizeOf returns the size of a card type: landscape for a scheme, standard
// for the others.
func sizeOf(typeCode string) pack.Size {
	if pack.IsSchemeFace(typeCode) {
		return pack.SizeLand
	}
	return pack.SizeStd
}

// backOf picks the back from the card type, then from the set type, then from
// the faction. The faction alone is not enough: campaign sets mix encounter
// and player cards, but an encounter faction always has an encounter back.
// A player card of the campaign faction has a player back even in a set the
// sources call modular, as The Market's events and upgrades do.
func backOf(entry marvelcdb.Card) pack.Back {
	switch entry.TypeCode {
	case pack.FaceTypeVillain, pack.FaceTypeMainScheme, pack.FaceTypeLeader:
		return pack.BackVillain
	case pack.FaceTypeObligation:
		return pack.BackEncounter
	}
	if entry.FactionCode == "campaign" && pack.IsPlayerCardType(entry.TypeCode) {
		return pack.BackPlayer
	}
	switch entry.SetType {
	case pack.SetKindVillain, pack.SetKindModular, pack.SetKindStandard, pack.SetKindExpert, pack.SetKindNemesis:
		return pack.BackEncounter
	}
	if entry.FactionCode == "encounter" {
		return pack.BackEncounter
	}
	return pack.BackPlayer
}

// aliasesOf lists the codes that resolve to the card: its face codes and its
// reprint codes. The canonical code is excluded, the catalog rejects it.
func aliasesOf(code string, entries []marvelcdb.Card, reprints []marvelcdb.Card) []string {
	var aliases []string
	for _, entry := range entries {
		aliases = append(aliases, entry.Code)
	}
	for _, reprint := range reprints {
		aliases = append(aliases, reprint.Code)
	}

	slices.Sort(aliases)
	aliases = slices.Compact(aliases)
	return slices.DeleteFunc(aliases, func(alias string) bool { return alias == code })
}
