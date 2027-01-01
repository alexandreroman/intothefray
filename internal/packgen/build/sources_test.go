package build

import (
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/alexandreroman/intothefray/internal/pack"
	"github.com/alexandreroman/intothefray/internal/packgen/cdn"
	"github.com/alexandreroman/intothefray/internal/packgen/cerebro"
	"github.com/alexandreroman/intothefray/internal/packgen/curated"
	"github.com/alexandreroman/intothefray/internal/packgen/marvelcdb"
	"github.com/alexandreroman/intothefray/internal/packgen/mc4db"
)

const cerebroImages = "https://pub-d27e6715f4ba4529bc9d8fd13938a5a1.r2.dev/cerebro-cards/official/"

// sourcesOf returns the source faces of in, sorted by code.
func sourcesOf(t *testing.T, in Inputs) []cdn.SourceFace {
	t.Helper()
	faces, err := Sources(in)
	if err != nil {
		t.Fatal(err)
	}
	slices.SortFunc(faces, func(a, b cdn.SourceFace) int { return strings.Compare(a.Code, b.Code) })
	return faces
}

// sourceOf returns the source face of a code.
func sourceOf(t *testing.T, faces []cdn.SourceFace, code string) cdn.SourceFace {
	t.Helper()
	for _, face := range faces {
		if face.Code == code {
			return face
		}
	}
	t.Fatalf("face %s not found in %+v", code, faces)
	return cdn.SourceFace{}
}

func TestSourcesListsEveryFace(t *testing.T) {
	in := Inputs{
		MC: marvelcdbCards(t, "01097", "01097a", "01097b", "12001c", "12001b", "12001a"),
		CB: cerebroCards(t),
	}

	got := sourcesOf(t, in)

	// The summary record 01097 is no face of the card.
	want := []cdn.SourceFace{
		{
			Code: "01097a", Landscape: true, Cerebro: cerebroImages + "01097A.jpg",
			Octgn: "1687b8a9-9630-4800-b297-03c5001e8ee9",
		},
		{
			Code: "01097b", Landscape: true, Cerebro: cerebroImages + "01097B.jpg",
			Record: "https://marvelcdb.com/bundles/cards/01097b.png", Octgn: "1687b8a9-9630-4800-b297-03c5001e8ee9.b",
		},
		{
			Code: "12001a", Record: "https://marvelcdb.com/bundles/cards/12001a.png",
			Octgn: "b768a53b-cb8c-47c5-9b65-f20ed2d89837",
		},
		{
			Code: "12001b", Record: "https://marvelcdb.com/bundles/cards/12001b.png",
			Octgn: "b768a53b-cb8c-47c5-9b65-f20ed2d89837.b",
		},
		{
			Code: "12001c", Record: "https://marvelcdb.com/bundles/cards/12001c.png",
			Octgn: "b768a53b-cb8c-47c5-9b65-f20ed2d89837.c",
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Sources = %+v, want %+v", got, want)
	}
}

func TestOctgnStem(t *testing.T) {
	const id = "b768a53b-cb8c-47c5-9b65-f20ed2d89837"
	tests := []struct {
		name     string
		octgnID  string
		faceCode string
		override string
		sharedID bool
		want     string
	}{
		{"no suffix", id, "01004", "", false, id},
		{"shared id, suffix a", id, "12001a", "", true, id},
		{"shared id, suffix b", id, "12001b", "", true, id + ".b"},
		{"shared id, suffix c", id, "12001c", "", true, id + ".c"},
		// Distinct cards sharing a number, such as 01043a-d, each have an OCTGN id of their own.
		{"own id, suffix b", id, "01043b", "", false, id},
		{"own id, suffix d", id, "01043d", "", false, id},
		{"no octgn id", "", "01004", "", false, ""},
		{"no octgn id on a back face", "", "12001b", "", true, ""},
		{"curated stem", id, "12001b", "864612001b", true, "864612001b"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			entry := marvelcdb.Card{Code: tt.faceCode, OctgnID: tt.octgnID}
			if got := octgnStem(entry, tt.override, tt.sharedID); got != tt.want {
				t.Errorf("octgnStem(%s, %q, %v) = %q, want %q", tt.faceCode, tt.override, tt.sharedID, got, tt.want)
			}
		})
	}
}

func TestSourcesOctgnStem(t *testing.T) {
	in := Inputs{MC: []marvelcdb.Card{
		// Distinct cards sharing a number: each has an OCTGN id of its own,
		// which names its image without a suffix.
		{Code: "01043a", TypeCode: "attachment", PackCode: "core", OctgnID: "9e348b42"},
		{Code: "01043b", TypeCode: "attachment", PackCode: "core", OctgnID: "9129d847"},
		{Code: "01043c", TypeCode: "attachment", PackCode: "core", OctgnID: "4b88f8df"},
		// The two faces of one card share an OCTGN id: the back adds ".b".
		{Code: "05001a", TypeCode: "hero", PackCode: "core", OctgnID: "be1d47ec", LinkedTo: "05001b"},
		{Code: "05001b", TypeCode: "alter_ego", PackCode: "core", OctgnID: "be1d47ec"},
	}}

	faces := sourcesOf(t, in)

	want := map[string]string{
		"01043a": "9e348b42",
		"01043b": "9129d847",
		"01043c": "4b88f8df",
		"05001a": "be1d47ec",
		"05001b": "be1d47ec.b",
	}
	for code, stem := range want {
		if got := sourceOf(t, faces, code).Octgn; got != stem {
			t.Errorf("face %s OCTGN stem = %q, want %q", code, got, stem)
		}
	}
}

func TestSourcesBeforeDrop(t *testing.T) {
	in := withManifest(t, Inputs{MC: setsFixture(t), MCPacks: corePacks})
	// Build drops card 01097 for lack of an English image
	// (TestBuildMissingEnglishDrops), yet the pipeline needs its sources to
	// find it one.
	delete(in.Manifest.Faces, "01097")

	faces := sourcesOf(t, in)

	if got := sourceOf(t, faces, "01097"); got.Record != "https://marvelcdb.com/bundles/cards/01097.png" {
		t.Errorf("got record image %q for the dropped card", got.Record)
	}
}

func TestSourcesUnknownCerebroOverride(t *testing.T) {
	in := Inputs{
		MC: marvelcdbCards(t, "01097a", "01097b"),
		CB: []cerebro.Card{{ID: "01097A"}, {ID: "01097B"}},
		Curated: curated.Curated{Cards: map[string]curated.CardOverride{
			"01097a": {Cerebro: "99999Z"},
		}},
	}

	_, err := Sources(in)

	if err == nil || !strings.Contains(err.Error(), "99999Z") {
		t.Fatalf("Sources error = %v, want the unknown Cerebro image 99999Z refused", err)
	}
}

func TestSourcesRejectsOverrideOfNoFace(t *testing.T) {
	tests := []struct {
		name     string
		code     string
		override curated.CardOverride
	}{
		{"unknown face code", "01097c", curated.CardOverride{Octgn: "8646001097c"}},
		{"card code of a multi-face card", "01097", curated.CardOverride{Size: pack.SizeLand}},
		{"image on the card code", "01097", curated.CardOverride{Image: "https://example.test/01097.png"}},
		{
			"localized size on the card code", "01097",
			curated.CardOverride{LocalizedSize: map[string]pack.Size{"fr": pack.SizeStd}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := Inputs{
				MC:      marvelcdbCards(t, "01097", "01097a", "01097b"),
				Curated: curated.Curated{Cards: map[string]curated.CardOverride{tt.code: tt.override}},
			}

			_, err := Sources(in)

			want := "curated card " + tt.code +
				": size, localized size, Cerebro, OCTGN and image overrides need the code of a face"
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Fatalf("Sources error = %v, want one containing %q", err, want)
			}
		})
	}
}

func TestSourcesCerebroOverride(t *testing.T) {
	in := Inputs{
		MC: marvelcdbCards(t, "01097a", "01097b"),
		CB: []cerebro.Card{{ID: "01097A"}, {ID: "01097B"}},
		// Cerebro swaps the images of some identities: each face takes the
		// other's.
		Curated: curated.Curated{Cards: map[string]curated.CardOverride{
			"01097a": {Cerebro: "01097B"},
			"01097b": {Cerebro: "01097a"}, // matched whatever its case
		}},
	}

	faces := sourcesOf(t, in)

	if got := sourceOf(t, faces, "01097a").Cerebro; got != cerebroImages+"01097B.jpg" {
		t.Errorf("01097a Cerebro image = %q, want the one of 01097B", got)
	}
	if got := sourceOf(t, faces, "01097b").Cerebro; got != cerebroImages+"01097A.jpg" {
		t.Errorf("01097b Cerebro image = %q, want the one of 01097A", got)
	}
}

func TestSourcesOctgnOverride(t *testing.T) {
	in := Inputs{
		// Distinct cards whose records wrongly share one OCTGN id: the derived
		// stems of the later ones match no OCTGN image.
		MC: []marvelcdb.Card{
			{Code: "61033a", TypeCode: "event", PackCode: "jj", OctgnID: "8646061033"},
			{Code: "61033b", TypeCode: "event", PackCode: "jj", OctgnID: "8646061033"},
			{Code: "61033c", TypeCode: "event", PackCode: "jj", OctgnID: "8646061033"},
		},
		Curated: curated.Curated{Cards: map[string]curated.CardOverride{
			"61033b": {Octgn: "864661033b"},
			"61033c": {Octgn: "864661033c"},
		}},
	}

	faces := sourcesOf(t, in)

	want := map[string]string{
		"61033a": "8646061033",
		"61033b": "864661033b",
		"61033c": "864661033c",
	}
	for code, stem := range want {
		if got := sourceOf(t, faces, code).Octgn; got != stem {
			t.Errorf("face %s OCTGN stem = %q, want %q", code, got, stem)
		}
	}
}

func TestSourcesImageOverride(t *testing.T) {
	const image = "https://example.test/cards/01097a.png"
	in := Inputs{
		MC: marvelcdbCards(t, "01097a", "01097b"),
		Curated: curated.Curated{Cards: map[string]curated.CardOverride{
			"01097a": {Image: image},
		}},
	}

	faces := sourcesOf(t, in)

	if got := sourceOf(t, faces, "01097a").Record; got != image {
		t.Errorf("01097a record image = %q, want the curated %q", got, image)
	}
	if got := sourceOf(t, faces, "01097b").Record; got != "https://marvelcdb.com/bundles/cards/01097b.png" {
		t.Errorf("01097b record image = %q, want its own record's", got)
	}
}

func TestSourcesRejectsImageOverrideOfNoHTTPSURL(t *testing.T) {
	tests := []struct {
		name  string
		image string
	}{
		{"http URL", "http://example.test/01097a.png"},
		{"relative path", "/bundles/cards/01097a.png"},
		{"no host", "https:///01097a.png"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := Inputs{
				MC:      marvelcdbCards(t, "01097a", "01097b"),
				Curated: curated.Curated{Cards: map[string]curated.CardOverride{"01097a": {Image: tt.image}}},
			}

			_, err := Sources(in)

			want := "curated card 01097a: image \"" + tt.image + "\" is not an absolute https URL"
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Fatalf("Sources error = %v, want one containing %q", err, want)
			}
		})
	}
}

func TestSourcesLandscape(t *testing.T) {
	in := Inputs{
		MC: []marvelcdb.Card{
			{Code: "01001", TypeCode: "hero", PackCode: "core"},
			{Code: "01002", TypeCode: "side_scheme", PackCode: "core"},
			{Code: "01003", TypeCode: "ally", PackCode: "core"},
			{Code: "01004", TypeCode: "ally", PackCode: "core"},
		},
		Curated: curated.Curated{Cards: map[string]curated.CardOverride{
			"01003": {Size: pack.SizeDoubleLand},
			"01004": {Size: pack.SizeDoubleStd},
		}},
	}

	faces := sourcesOf(t, in)

	want := map[string]bool{"01001": false, "01002": true, "01003": true, "01004": false}
	for code, landscape := range want {
		if got := sourceOf(t, faces, code).Landscape; got != landscape {
			t.Errorf("face %s landscape = %v, want %v", code, got, landscape)
		}
	}
}

func TestSourcesLandscapeFr(t *testing.T) {
	landscape, portrait := true, false
	tests := []struct {
		name       string
		size       pack.Size
		frenchSize pack.Size // "" for none
		want       *bool
	}{
		{"no French size", pack.SizeDoubleLand, "", nil},
		{"portrait scan of a landscape face", pack.SizeDoubleLand, pack.SizeStd, &portrait},
		{"landscape scan of a portrait face", pack.SizeStd, pack.SizeLand, &landscape},
		{"landscape scan of another size", pack.SizeDoubleLand, pack.SizeLand, nil},
		{"portrait scan of another size", pack.SizeDoubleStd, pack.SizeStd, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			override := curated.CardOverride{Size: tt.size}
			if tt.frenchSize != "" {
				override.LocalizedSize = map[string]pack.Size{"fr": tt.frenchSize}
			}
			in := Inputs{
				MC:      []marvelcdb.Card{{Code: "01003", TypeCode: "ally", PackCode: "core"}},
				Curated: curated.Curated{Cards: map[string]curated.CardOverride{"01003": override}},
			}

			got := sourceOf(t, sourcesOf(t, in), "01003").LandscapeFr

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("LandscapeFr = %s, want %s", optionalBool(got), optionalBool(tt.want))
			}
		})
	}
}

// optionalBool spells an optional boolean for a test message.
func optionalBool(b *bool) string {
	if b == nil {
		return "none"
	}
	return strconv.FormatBool(*b)
}

func TestSourcesRecordImage(t *testing.T) {
	tests := []struct {
		name  string
		entry marvelcdb.Card
		want  string
	}{
		{
			"marvelcdb record",
			marvelcdb.Card{Code: "01097", ImageSrc: "/bundles/cards/01097.png"},
			"https://marvelcdb.com/bundles/cards/01097.png",
		},
		{
			"mc4db record",
			marvelcdb.Card{Code: "60164", ImageSrc: "/bundles/cards/EN/fne/60164.webp", ImageHost: mc4db.BaseURL},
			"https://mc4db.merlindumesnil.net/bundles/cards/EN/fne/60164.webp",
		},
		{"no image", marvelcdb.Card{Code: "01098", ImageHost: mc4db.BaseURL}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			faces := sourcesOf(t, Inputs{MC: []marvelcdb.Card{tt.entry}})
			if got := sourceOf(t, faces, tt.entry.Code).Record; got != tt.want {
				t.Errorf("record image = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSourcesFrenchScan(t *testing.T) {
	mc4dbCard := func(code, packCode, creator, imageSrc string) mc4db.Card {
		return mc4db.Card{
			Card: marvelcdb.Card{
				Code: code, TypeCode: "minion", PackCode: packCode, SetCode: packCode, ImageSrc: imageSrc,
			},
			PackCreator: creator,
		}
	}
	in := Inputs{
		MC: []marvelcdb.Card{
			{Code: "63002", TypeCode: "event", PackCode: "elektra", ImageSrc: "/bundles/cards/63002.png"},
			{Code: "63003", TypeCode: "event", PackCode: "elektra"},
			{Code: "63004", TypeCode: "event", PackCode: "elektra"},
			{Code: "63005", TypeCode: "event", PackCode: "elektra"},
			{Code: "63006a", TypeCode: "event", PackCode: "elektra", LinkedTo: "63006b"},
			{Code: "63006b", TypeCode: "event", PackCode: "elektra"},
		},
		MCPacks:    []marvelcdb.Pack{{Code: "elektra", Name: "Elektra", Position: 64}},
		MC4DBPacks: []marvelcdb.Pack{{Code: "shadowland_by_ffg", Name: "Shadowland", Position: 65}},
		MC4DB: []mc4db.Card{
			mc4dbCard("63002", "elektra_by_ffg", mc4db.OfficialCreator, "/bundles/cards/EN/elektra_by_ffg/63002.webp"),
			mc4dbCard("63003", "elektra_by_ffg", "Merlin", "/bundles/cards/EN/elektra_by_merlin/63003.webp"),
			mc4dbCard("63004", "elektra_by_ffg", mc4db.OfficialCreator, "/bundles/cards/63004.png"),
			mc4dbCard("63006", "elektra_by_ffg", mc4db.OfficialCreator, "/bundles/cards/EN/elektra_by_ffg/63006.webp"),
			mc4dbCard(
				"65030", "shadowland_by_ffg", mc4db.OfficialCreator, "/bundles/cards/EN/shadowland_by_ffg/65030.webp",
			),
		},
	}

	faces := sourcesOf(t, in)

	tests := []struct {
		name string
		code string
		want string
	}{
		{
			"marvelcdb record with an image", "63002",
			"https://mc4db.merlindumesnil.net/bundles/cards/FR/elektra_by_ffg/63002.webp",
		},
		{"fan-made mc4db record", "63003", ""},
		{"mc4db image outside the English folder", "63004", ""},
		{"no mc4db record", "63005", ""},
		{"only the exact code", "63006a", ""},
		{
			"mc4db fallback record", "65030",
			"https://mc4db.merlindumesnil.net/bundles/cards/FR/shadowland_by_ffg/65030.webp",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := sourceOf(t, faces, tt.code).RecordFr; got != tt.want {
				t.Errorf("face %s French scan = %q, want %q", tt.code, got, tt.want)
			}
		})
	}
	// The French scan leaves the record image alone.
	if got := sourceOf(t, faces, "63002").Record; got != "https://marvelcdb.com/bundles/cards/63002.png" {
		t.Errorf("63002 record image = %q, want its marvelcdb one", got)
	}
}

func TestSourcesIncludeFallbackRecords(t *testing.T) {
	faces := sourcesOf(t, fallbackInputs(t))

	got := sourceOf(t, faces, "60164")
	if want := "https://mc4db.merlindumesnil.net/bundles/cards/EN/fear_no_evil_by_ffg/60164.webp"; got.Record != want {
		t.Errorf("record image = %q, want %q", got.Record, want)
	}
}
