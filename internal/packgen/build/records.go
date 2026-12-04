package build

import (
	"cmp"
	"slices"
	"strings"

	"github.com/alexandreroman/intothefray/internal/packgen/curated"
	"github.com/alexandreroman/intothefray/internal/packgen/marvelcdb"
	"github.com/alexandreroman/intothefray/internal/packgen/report"
)

// defaultRecordFaction is the faction of a hand-written card that names none.
const defaultRecordFaction = "encounter"

// withCurated completes the source records and packs, merged by withFallback,
// with the hand-written records of the curated record files. It lists the
// records it adds, sorted by pack and code, and the codes of the hand-written
// cards it skips because a source holds them, sorted. Its arguments are left
// unchanged.
//
// A card's faces never mix sources: a hand-written card is added, with all its
// faces, only when no source record has its base code. Otherwise it is
// superseded, and the report asks the maintainer to delete it. Its records go
// to the source pack of the file's pack code, else of its name, case ignored,
// else to the file's pack, added to the packs.
//
// A source record without an image borrows the image of the hand-written face
// of exactly its code, so a source arriving without images loses no card. A
// record with an image keeps it.
func withCurated(
	cards []marvelcdb.Card,
	packs []marvelcdb.Pack,
	records []curated.RecordPack,
) (merged []marvelcdb.Card, mergedPacks []marvelcdb.Pack, added []report.Fallback, superseded []string) {
	knownBases := make(map[string]bool, len(cards))
	for _, card := range cards {
		knownBases[baseCode(card.Code)] = true
	}
	merged = slices.Clone(cards)
	mergedPacks = slices.Clone(packs)

	handWritten := make(map[string]marvelcdb.Card) // every hand-written face, by face code
	for _, file := range records {
		packCode, found := sourcePackCode(mergedPacks, file.Pack)
		if !found {
			packCode = file.Pack.Code
			mergedPacks = append(mergedPacks, marvelcdb.Pack{
				Code:     file.Pack.Code,
				Name:     file.Pack.Name,
				Position: file.Pack.Position,
			})
		}
		for _, card := range file.Cards {
			faces := expandRecordCard(file, card, packCode)
			for _, face := range faces {
				handWritten[face.Code] = face
			}
			if knownBases[card.Code] {
				superseded = append(superseded, card.Code)
				continue
			}
			merged = append(merged, faces...)
			for _, face := range faces {
				added = append(added, report.Fallback{Pack: packCode, Code: face.Code})
			}
		}
	}
	// Only the source records, at the start of merged, may lack an image.
	borrowRecordImages(merged[:len(cards)], handWritten)

	slices.SortFunc(added, func(a, b report.Fallback) int {
		return cmp.Or(cmp.Compare(a.Pack, b.Pack), cmp.Compare(a.Code, b.Code))
	})
	slices.Sort(superseded)
	return merged, mergedPacks, added, superseded
}

// sourcePackCode returns the code of the pack a record file belongs to among
// packs: the pack of the same code, else of the same name, case ignored. It
// returns false when no pack matches.
func sourcePackCode(packs []marvelcdb.Pack, info curated.RecordPackInfo) (string, bool) {
	for _, mcPack := range packs {
		if mcPack.Code == info.Code {
			return mcPack.Code, true
		}
	}
	for _, mcPack := range packs {
		if strings.EqualFold(mcPack.Name, info.Name) {
			return mcPack.Code, true
		}
	}
	return "", false
}

// expandRecordCard turns a hand-written card into one marvelcdb record per
// face, in pack packCode. A single face keeps the card code; the faces of a
// multi-face card add a, b, and so on, in file order, and each links to the
// next one, as marvelcdb records do.
func expandRecordCard(file curated.RecordPack, card curated.RecordCard, packCode string) []marvelcdb.Card {
	codes := make([]string, len(card.Faces))
	for i := range card.Faces {
		codes[i] = card.Code
		if len(card.Faces) > 1 {
			codes[i] += string(rune('a' + i))
		}
	}

	set := file.Sets[card.Set]
	quantity := card.Quantity
	if quantity == 0 {
		quantity = 1
	}
	records := make([]marvelcdb.Card, len(card.Faces))
	for i, face := range card.Faces {
		imageHost, imageSrc := splitImageURL(strings.ReplaceAll(file.Image, curated.FacePlaceholder, codes[i]))
		records[i] = marvelcdb.Card{
			Code:        codes[i],
			Name:        face.Name,
			Subname:     face.Subname,
			TypeCode:    cmp.Or(face.Type, card.Type),
			FactionCode: cmp.Or(card.Faction, defaultRecordFaction),
			PackCode:    packCode,
			SetCode:     card.Set,
			SetName:     set.Name,
			SetType:     set.Type,
			Stage:       face.Stage,
			ImageSrc:    imageSrc,
			ImageHost:   imageHost,
			Quantity:    quantity,
		}
		if i+1 < len(codes) {
			records[i].LinkedTo = codes[i+1]
		}
	}
	return records
}

// splitImageURL splits an absolute image URL into its scheme and host, e.g.
// "https://example.test", and the rest, its path, query and fragment, so that
// recordImage gives the URL back unchanged. The curated loader only accepts
// absolute URLs.
func splitImageURL(imageURL string) (host, src string) {
	scheme, rest, _ := strings.Cut(imageURL, "://")
	hostEnd := strings.IndexAny(rest, "/?#")
	if hostEnd < 0 {
		return imageURL, ""
	}
	return scheme + "://" + rest[:hostEnd], rest[hostEnd:]
}

// borrowRecordImages gives each record without an image the image of the
// hand-written face of the same code, when there is one.
func borrowRecordImages(cards []marvelcdb.Card, handWritten map[string]marvelcdb.Card) {
	for i := range cards {
		face, found := handWritten[cards[i].Code]
		if cards[i].ImageSrc != "" || !found {
			continue
		}
		cards[i].ImageSrc = face.ImageSrc
		cards[i].ImageHost = face.ImageHost
	}
}
