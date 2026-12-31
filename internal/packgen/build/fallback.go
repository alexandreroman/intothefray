package build

import (
	"cmp"
	"slices"
	"strings"

	"github.com/alexandreroman/intothefray/internal/packgen/marvelcdb"
	"github.com/alexandreroman/intothefray/internal/packgen/mc4db"
)

// officialTag marks the mc4db codes of the official packs and sets, which
// marvelcdb spells without it: fear_no_evil_by_ffg is fne,
// daredevil_by_ffg_nemesis is daredevil_nemesis.
const officialTag = "_by_ffg"

// marvelcdbCode returns the marvelcdb spelling of an mc4db pack or set code.
func marvelcdbCode(mc4dbCode string) string {
	return strings.ReplaceAll(mc4dbCode, officialTag, "")
}

// withFallback completes the marvelcdb records and packs with the official
// mc4db records of the cards marvelcdb lacks, and the marvelcdb records
// without an image with the image of the official mc4db record of the same
// code. It lists the records it adds, sorted by pack and code, and the
// candidates it cannot add, sorted by code. Its arguments are left unchanged.
// withCurated then adds the hand-written records of the cards both lack.
//
// A card's faces never mix sources: the mc4db records of a base code are all
// added, and only when marvelcdb has no record of that base code. An added
// record goes to the marvelcdb pack of the same code, else of the same name,
// else of the same code without the official tag; any other pack is added from
// the mc4db pack list, its code without the official tag. A record whose pack
// is in neither source is left out. Set codes lose the official tag too, and
// image paths stay relative to the mc4db host.
//
// A record that holds both faces of a card under one code (it has a back
// image) is left out and reported: the marvelcdb schema has one image per
// record, so its back would be lost.
//
// A pack added from mc4db takes a position after every marvelcdb pack, the
// added packs keeping their mc4db order: mc4db numbers its packs its own way,
// e.g. Shadowland at 65, marvelcdb's position of Iron Fist.
//
// A marvelcdb record that has no image, e.g. those of the Elektra pack, keeps
// its data and borrows only the image path, relative to the mc4db host, of the
// official mc4db record of exactly its code. A record with an image keeps it.
func withFallback(
	mc []marvelcdb.Card,
	mcPacks []marvelcdb.Pack,
	mc4dbCards []mc4db.Card,
	mc4dbPacks []marvelcdb.Pack,
) (cards []marvelcdb.Card, packs []marvelcdb.Pack, added []Fallback, unsupported []Unsupported) {
	knownBases := knownBasesOf(mc)
	mapper := newPackMapper(mcPacks, mc4dbPacks)

	cards = slices.Clone(mc)
	borrowImages(cards, mc4dbCards)
	for _, card := range mc4dbCards {
		if card.PackCreator != mc4db.OfficialCreator || knownBases[baseCode(card.Code)] {
			continue
		}
		packCode, found := mapper.packCodeOf(card.PackCode)
		if !found {
			continue
		}
		if card.BackImageSrc != "" {
			unsupported = append(unsupported, Unsupported{
				Code:   card.Code,
				Name:   card.Name,
				Pack:   packCode,
				Reason: "mc4db record holds both faces under one code",
			})
			continue
		}

		record := card.Card
		record.PackCode = packCode
		record.SetCode = marvelcdbCode(record.SetCode)
		record.ImageHost = mc4db.BaseURL
		cards = append(cards, record)
		added = append(added, Fallback{Pack: packCode, Code: record.Code})
	}

	sortFallbacks(added)
	slices.SortFunc(unsupported, func(a, b Unsupported) int { return cmp.Compare(a.Code, b.Code) })
	return cards, mapper.allPacks(), added, unsupported
}

// knownBasesOf returns the base codes of the records.
func knownBasesOf(cards []marvelcdb.Card) map[string]bool {
	bases := make(map[string]bool, len(cards))
	for _, card := range cards {
		bases[baseCode(card.Code)] = true
	}
	return bases
}

// sortFallbacks sorts the added records by pack and code.
func sortFallbacks(added []Fallback) {
	slices.SortFunc(added, func(a, b Fallback) int {
		return cmp.Or(cmp.Compare(a.Pack, b.Pack), cmp.Compare(a.Code, b.Code))
	})
}

// officialImages maps the code of each official mc4db record that has an
// image to its image path, relative to the mc4db host.
func officialImages(mc4dbCards []mc4db.Card) map[string]string {
	images := make(map[string]string)
	for _, card := range mc4dbCards {
		if card.PackCreator == mc4db.OfficialCreator && card.ImageSrc != "" {
			images[card.Code] = card.ImageSrc
		}
	}
	return images
}

// borrowImages gives each record without an image the image of the official
// mc4db record of the same code, when that record has one.
func borrowImages(cards []marvelcdb.Card, mc4dbCards []mc4db.Card) {
	images := officialImages(mc4dbCards)
	for i := range cards {
		image, found := images[cards[i].Code]
		if cards[i].ImageSrc != "" || !found {
			continue
		}
		cards[i].ImageSrc = image
		cards[i].ImageHost = mc4db.BaseURL
	}
}

// packMapper maps mc4db pack codes to marvelcdb pack codes, adding the packs
// marvelcdb lacks as they are needed.
type packMapper struct {
	mcPacks    []marvelcdb.Pack
	added      []marvelcdb.Pack          // the packs marvelcdb lacks, with their mc4db positions
	codes      map[string]bool           // marvelcdb pack codes, added ones included
	byName     map[string]string         // marvelcdb pack code by lower-case name
	mc4dbPacks map[string]marvelcdb.Pack // by mc4db code
}

func newPackMapper(mcPacks, mc4dbPacks []marvelcdb.Pack) *packMapper {
	mapper := &packMapper{
		codes:      make(map[string]bool, len(mcPacks)),
		byName:     make(map[string]string, len(mcPacks)),
		mc4dbPacks: make(map[string]marvelcdb.Pack, len(mc4dbPacks)),
	}
	for _, mcPack := range mcPacks {
		mapper.register(mcPack)
	}
	mapper.mcPacks = slices.Clone(mcPacks)
	for _, mc4dbPack := range mc4dbPacks {
		mapper.mc4dbPacks[mc4dbPack.Code] = mc4dbPack
	}
	return mapper
}

// register makes a pack found by its code and name.
func (m *packMapper) register(mcPack marvelcdb.Pack) {
	m.codes[mcPack.Code] = true
	m.byName[strings.ToLower(mcPack.Name)] = mcPack.Code
}

// packCodeOf returns the marvelcdb pack code of an mc4db pack, false when
// neither source lists the pack. A pack is looked up by code, then by name,
// then by code without the official tag, and added only when all three fail.
func (m *packMapper) packCodeOf(mc4dbCode string) (string, bool) {
	if m.codes[mc4dbCode] {
		return mc4dbCode, true
	}
	source, found := m.mc4dbPacks[mc4dbCode]
	if !found {
		return "", false
	}
	// The pack added for the first record of a pack is found here by name for
	// the next ones.
	if code, found := m.byName[strings.ToLower(source.Name)]; found {
		return code, true
	}
	// The same pack under another name, e.g. thor_by_ffg named "Thor Hero
	// Pack" for marvelcdb's thor: adding it would make two packs of one code.
	code := marvelcdbCode(mc4dbCode)
	if m.codes[code] {
		return code, true
	}
	added := marvelcdb.Pack{Code: code, Name: source.Name, Position: source.Position}
	m.register(added)
	m.added = append(m.added, added)
	return added.Code, true
}

// allPacks returns the marvelcdb packs, then the added ones, sorted by mc4db
// position, then code, and numbered from the position after the last
// marvelcdb pack.
func (m *packMapper) allPacks() []marvelcdb.Pack {
	last := 0
	for _, mcPack := range m.mcPacks {
		last = max(last, mcPack.Position)
	}
	added := slices.Clone(m.added)
	slices.SortFunc(added, func(a, b marvelcdb.Pack) int {
		return cmp.Or(cmp.Compare(a.Position, b.Position), cmp.Compare(a.Code, b.Code))
	})
	for i := range added {
		added[i].Position = last + 1 + i
	}
	return append(slices.Clone(m.mcPacks), added...)
}
