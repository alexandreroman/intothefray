package build

import (
	"cmp"
	"strings"

	"github.com/alexandreroman/intothefray/internal/pack"
	"github.com/alexandreroman/intothefray/internal/packgen/cdn"
	"github.com/alexandreroman/intothefray/internal/packgen/marvelcdb"
	"github.com/alexandreroman/intothefray/internal/packgen/mc4db"
)

// The image paths of the mc4db English and French scans of a card differ by
// their language folder only.
const (
	englishScanDir = "/bundles/cards/EN/"
	frenchScanDir  = "/bundles/cards/FR/"
)

// Sources lists the image sources of every face Build builds, in no particular
// order, for the image pipeline's sources.json. It sees the records Build
// sees, the mc4db and hand-written ones included. Faces are listed before any
// card is dropped: the pipeline is what finds them an image. The curated
// Cerebro overrides apply, so swapped Cerebro images stay fixed, and so do the
// curated OCTGN overrides, for faces whose records carry a wrong OCTGN id,
// and the curated image overrides, which replace the record image of faces
// whose sources have none or a low-resolution one. A face of the code of an
// official mc4db record also lists that record's French scan, whatever source
// its own record comes from. Like Build, it fails when
// an override is not keyed by the code of a face, links it to anything but
// another face of its card, names an image Cerebro does not have, or gives an
// image that is not an absolute https URL.
func Sources(in Inputs) ([]cdn.SourceFace, error) {
	// The same merged records as Build, so every face it builds is listed.
	mc, mcPacks, _, _ := withFallback(in.MC, in.MCPacks, in.MC4DB, in.MC4DBPacks)
	mc, _, _ = withCurated(mc, mcPacks, in.Curated.Records)
	mc, err := relinkFaces(mc, in.Curated.Cards)
	if err != nil {
		return nil, err
	}
	if err := checkCardOverrides(in.Curated.Cards, mc, in.CB); err != nil {
		return nil, err
	}
	cerebroIDs := cerebroIDsOf(in.CB)
	entriesByCard, _, _ := groupEntries(mc)
	octgnFaces := octgnFaceCounts(entriesByCard)
	frenchScans := frenchScanURLs(in.MC4DB)

	var faces []cdn.SourceFace
	for _, entries := range entriesByCard {
		for _, entry := range entries {
			override := in.Curated.Cards[entry.Code]
			size := faceSize(entry, override)
			sharedID := octgnFaces[octgnGroupOf(entry)] > 1
			faces = append(faces, cdn.SourceFace{
				Code:      entry.Code,
				Landscape: size == pack.SizeLand || size == pack.SizeDoubleLand,
				Cerebro:   cerebroImage(entry, override.Cerebro, cerebroIDs),
				Record:    cmp.Or(override.Image, recordImage(entry)),
				Octgn:     octgnStem(entry, override.Octgn, sharedID),
				RecordFr:  frenchScans[entry.Code],
			})
		}
	}
	return faces, nil
}

// frenchScanURLs maps the code of each official mc4db record to the absolute
// URL of its French scan on the mc4db host: the path of its English scan in
// the French folder. The mc4db card list gives the English paths whatever the
// locale, while the single-card API in French gives these. A record whose
// image is not in the English folder has none.
func frenchScanURLs(mc4dbCards []mc4db.Card) map[string]string {
	scans := make(map[string]string)
	for code, imageSrc := range officialImages(mc4dbCards) {
		if rest, found := strings.CutPrefix(imageSrc, englishScanDir); found {
			scans[code] = mc4db.BaseURL + frenchScanDir + rest
		}
	}
	return scans
}

// octgnStem returns the OCTGN image file stem of a face: the curated one when
// set, else the one derived from the face's OCTGN id, "" when it has none. The
// OCTGN packs name the image of a face after its OCTGN id. When several faces
// of a card share one id (sharedID), the first face keeps the bare id and the
// others add ".<letter>" (suffix b, c, ...). A face with an id of its own
// always has the bare id, whatever its letter.
func octgnStem(entry marvelcdb.Card, override string, sharedID bool) string {
	if override != "" {
		return override
	}
	if entry.OctgnID == "" || !sharedID {
		return entry.OctgnID
	}
	// Faces sharing an id are records of one base code kept by splitGroup,
	// which drops the bare code of a group of several: the code is never empty.
	suffix := entry.Code[len(entry.Code)-1]
	if suffix >= 'b' && suffix <= 'z' {
		return entry.OctgnID + "." + string(suffix)
	}
	return entry.OctgnID
}

// octgnGroup gathers the faces of one base code that have the same OCTGN id.
type octgnGroup struct {
	base    string
	octgnID string
}

func octgnGroupOf(entry marvelcdb.Card) octgnGroup {
	return octgnGroup{base: baseCode(entry.Code), octgnID: entry.OctgnID}
}

// octgnFaceCounts counts the faces of each octgnGroup. The faces of one card
// share an OCTGN id, while distinct cards sharing a number (01043a to 01043d)
// each have their own: a count above one tells the faces of one card apart.
// The faces are counted across cards, since distinct cards sharing a number
// are separate entries of entriesByCard.
func octgnFaceCounts(entriesByCard map[string][]marvelcdb.Card) map[octgnGroup]int {
	counts := make(map[octgnGroup]int)
	for _, entries := range entriesByCard {
		for _, entry := range entries {
			if entry.OctgnID == "" {
				continue
			}
			counts[octgnGroupOf(entry)]++
		}
	}
	return counts
}
