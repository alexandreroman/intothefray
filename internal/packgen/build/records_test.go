package build

import (
	"reflect"
	"slices"
	"testing"

	"github.com/alexandreroman/intothefray/internal/packgen/cdn"
	"github.com/alexandreroman/intothefray/internal/packgen/curated"
	"github.com/alexandreroman/intothefray/internal/packgen/marvelcdb"
)

// shadowlandRecords returns a record file with a two-face main scheme, 65001,
// and a single-face minion, 65005.
func shadowlandRecords() []curated.RecordPack {
	return []curated.RecordPack{{
		Source: "Transcribed for the tests",
		Pack:   curated.RecordPackInfo{Code: "shadowland", Name: "Shadowland", Position: 66},
		Image:  "https://github.com/q/r/x.zip#{face}.png",
		Sets: map[string]curated.RecordSet{
			"shadows_in_the_night": {Name: "Shadows in the Night", Type: "villain"},
		},
		Cards: []curated.RecordCard{
			{
				Code: "65001", Set: "shadows_in_the_night", Type: "main_scheme",
				Faces: []curated.RecordFace{
					{Name: "A Barricade of Blades", Stage: "1A"},
					{Name: "A Barricade of Blades", Stage: "1B"},
				},
			},
			{
				Code: "65005", Set: "shadows_in_the_night", Type: "minion",
				Faces: []curated.RecordFace{{Name: "Black Tarantula"}},
			},
		},
	}}
}

// recordsByCode indexes records by code.
func recordsByCode(records []marvelcdb.Card) map[string]marvelcdb.Card {
	byCode := make(map[string]marvelcdb.Card, len(records))
	for _, record := range records {
		byCode[record.Code] = record
	}
	return byCode
}

func TestWithCuratedExpandsFaces(t *testing.T) {
	cards, _, merge := withCurated(nil, nil, shadowlandRecords())
	byCode := recordsByCode(cards)

	want := []marvelcdb.Card{
		{
			Code: "65001a", Name: "A Barricade of Blades", TypeCode: "main_scheme", FactionCode: "encounter",
			PackCode: "shadowland", SetCode: "shadows_in_the_night", SetName: "Shadows in the Night",
			SetType: "villain", Stage: "1A", ImageSrc: "/q/r/x.zip#65001a.png", LinkedTo: "65001b",
			Quantity: 1, ImageHost: "https://github.com",
		},
		{
			Code: "65001b", Name: "A Barricade of Blades", TypeCode: "main_scheme", FactionCode: "encounter",
			PackCode: "shadowland", SetCode: "shadows_in_the_night", SetName: "Shadows in the Night",
			SetType: "villain", Stage: "1B", ImageSrc: "/q/r/x.zip#65001b.png",
			Quantity: 1, ImageHost: "https://github.com",
		},
	}
	for _, wantCard := range want {
		if got := byCode[wantCard.Code]; !reflect.DeepEqual(got, wantCard) {
			t.Errorf("record %s:\n got %+v\nwant %+v", wantCard.Code, got, wantCard)
		}
	}
	if url := recordImage(byCode["65001a"]); url != "https://github.com/q/r/x.zip#65001a.png" {
		t.Errorf("recordImage = %q, want the file's URL", url)
	}

	wantAdded := []Fallback{
		{Pack: "shadowland", Code: "65001a"},
		{Pack: "shadowland", Code: "65001b"},
		{Pack: "shadowland", Code: "65005"},
	}
	if !reflect.DeepEqual(merge.added, wantAdded) {
		t.Errorf("added = %+v, want %+v", merge.added, wantAdded)
	}
	if len(merge.superseded) != 0 || len(merge.imageOnly) != 0 {
		t.Errorf("superseded = %v, image only = %v, want none", merge.superseded, merge.imageOnly)
	}
}

func TestWithCuratedFaceTypeAndDefaults(t *testing.T) {
	records := shadowlandRecords()
	records[0].Cards = []curated.RecordCard{{
		Code: "65010", Set: "shadows_in_the_night", Type: "villain", Quantity: 2, Faction: "campaign",
		Faces: []curated.RecordFace{
			{Name: "Elektra", Subname: "Hand Leader", Stage: "I"},
			{Name: "Elektra", Type: "environment"},
		},
	}}

	cards, _, _ := withCurated(nil, nil, records)
	byCode := recordsByCode(cards)

	first, second := byCode["65010a"], byCode["65010b"]
	if first.TypeCode != "villain" || second.TypeCode != "environment" {
		t.Errorf("types = %q, %q, want villain, environment", first.TypeCode, second.TypeCode)
	}
	if first.Subname != "Hand Leader" || first.Stage != "I" {
		t.Errorf("first face = %+v, want subname Hand Leader, stage I", first)
	}
	if first.Quantity != 2 || first.FactionCode != "campaign" {
		t.Errorf("first face = %+v, want quantity 2, faction campaign", first)
	}
}

func TestWithCuratedSingleFaceKeepsCode(t *testing.T) {
	cards, _, _ := withCurated(nil, nil, shadowlandRecords())

	var codes []string
	for _, card := range cards {
		if baseCode(card.Code) == "65005" {
			codes = append(codes, card.Code)
		}
	}
	if !slices.Equal(codes, []string{"65005"}) {
		t.Errorf("records of 65005 = %v, want [65005]", codes)
	}
	if linked := recordsByCode(cards)["65005"].LinkedTo; linked != "" {
		t.Errorf("65005 links to %q, want no link", linked)
	}
}

func TestWithCuratedSkipsKnownBase(t *testing.T) {
	// A record taken from mc4db by withFallback.
	mc := []marvelcdb.Card{{
		Code: "65001a", Name: "Barricade of Blades", TypeCode: "main_scheme", PackCode: "shadowland",
		ImageSrc: "/bundles/cards/65001a.png",
	}}
	packs := []marvelcdb.Pack{{Code: "shadowland", Name: "Shadowland", Position: 66}}

	cards, _, merge := withCurated(mc, packs, shadowlandRecords())

	var codes []string
	for _, card := range cards {
		codes = append(codes, card.Code)
	}
	if !slices.Equal(codes, []string{"65001a", "65005"}) {
		t.Errorf("records = %v, want [65001a 65005]", codes)
	}
	if got := cards[0]; !reflect.DeepEqual(got, mc[0]) {
		t.Errorf("source record = %+v, want it unchanged %+v", got, mc[0])
	}
	if !reflect.DeepEqual(merge.added, []Fallback{{Pack: "shadowland", Code: "65005"}}) {
		t.Errorf("added = %+v, want 65005 only", merge.added)
	}
	if !slices.Equal(merge.superseded, []string{"65001"}) {
		t.Errorf("superseded = %v, want [65001]", merge.superseded)
	}
	if len(merge.imageOnly) != 0 {
		t.Errorf("image only = %v, want none: the source record has an image", merge.imageOnly)
	}
}

func TestWithCuratedPackByName(t *testing.T) {
	packs := []marvelcdb.Pack{{Code: "sl", Name: "shadowland", Position: 66}}

	cards, gotPacks, merge := withCurated(nil, packs, shadowlandRecords())

	for _, card := range cards {
		if card.PackCode != "sl" {
			t.Errorf("record %s in pack %q, want sl", card.Code, card.PackCode)
		}
	}
	if !reflect.DeepEqual(gotPacks, packs) {
		t.Errorf("packs = %+v, want %+v with no pack added", gotPacks, packs)
	}
	if merge.added[0].Pack != "sl" {
		t.Errorf("added = %+v, want pack sl", merge.added)
	}
}

func TestWithCuratedPackByCode(t *testing.T) {
	packs := []marvelcdb.Pack{{Code: "shadowland", Name: "Shadowland Scenario Pack", Position: 66}}

	cards, gotPacks, _ := withCurated(nil, packs, shadowlandRecords())

	if cards[0].PackCode != "shadowland" {
		t.Errorf("record in pack %q, want shadowland", cards[0].PackCode)
	}
	if !reflect.DeepEqual(gotPacks, packs) {
		t.Errorf("packs = %+v, want %+v with no pack added", gotPacks, packs)
	}
}

func TestWithCuratedAddsPack(t *testing.T) {
	packs := []marvelcdb.Pack{{Code: "core", Name: "Core Set", Position: 1}}

	_, gotPacks, _ := withCurated(nil, packs, shadowlandRecords())

	want := []marvelcdb.Pack{
		{Code: "core", Name: "Core Set", Position: 1},
		{Code: "shadowland", Name: "Shadowland", Position: 66},
	}
	if !reflect.DeepEqual(gotPacks, want) {
		t.Errorf("packs = %+v, want %+v", gotPacks, want)
	}
	if len(packs) != 1 {
		t.Errorf("the source packs were changed: %+v", packs)
	}
}

func TestWithCuratedBorrowsImage(t *testing.T) {
	mc := []marvelcdb.Card{
		{Code: "65005", Name: "Black Tarantula", TypeCode: "minion", PackCode: "shadowland"},
		{Code: "65006", Name: "Other", TypeCode: "minion", PackCode: "shadowland"},
	}

	cards, _, merge := withCurated(mc, nil, shadowlandRecords())
	byCode := recordsByCode(cards)

	if url := recordImage(byCode["65005"]); url != "https://github.com/q/r/x.zip#65005.png" {
		t.Errorf("image of 65005 = %q, want the file's URL", url)
	}
	if url := recordImage(byCode["65006"]); url != "" {
		t.Errorf("image of 65006 = %q, want none: no file defines it", url)
	}
	if mc[0].ImageSrc != "" {
		t.Errorf("the source records were changed: %+v", mc[0])
	}
	// Deleting 65005's file would leave its source record without an image.
	if len(merge.superseded) != 0 {
		t.Errorf("superseded = %v, want none", merge.superseded)
	}
	if !slices.Equal(merge.imageOnly, []string{"65005"}) {
		t.Errorf("image only = %v, want [65005]", merge.imageOnly)
	}
}

func TestWithCuratedImageOnlyForOneBorrowedFace(t *testing.T) {
	// The source holds both faces of 65001; only the second lacks an image.
	mc := []marvelcdb.Card{
		{Code: "65001a", TypeCode: "main_scheme", PackCode: "shadowland", ImageSrc: "/bundles/cards/65001a.png"},
		{Code: "65001b", TypeCode: "main_scheme", PackCode: "shadowland"},
		{Code: "65005", TypeCode: "minion", PackCode: "shadowland", ImageSrc: "/bundles/cards/65005.png"},
	}

	cards, _, merge := withCurated(mc, nil, shadowlandRecords())

	if url := recordImage(recordsByCode(cards)["65001b"]); url != "https://github.com/q/r/x.zip#65001b.png" {
		t.Errorf("image of 65001b = %q, want the file's URL", url)
	}
	if !slices.Equal(merge.superseded, []string{"65005"}) {
		t.Errorf("superseded = %v, want [65005]", merge.superseded)
	}
	if !slices.Equal(merge.imageOnly, []string{"65001"}) {
		t.Errorf("image only = %v, want [65001]", merge.imageOnly)
	}
}

func TestWithCuratedKeepsSourceImage(t *testing.T) {
	mc := []marvelcdb.Card{{
		Code: "65005", Name: "Black Tarantula", TypeCode: "minion", PackCode: "shadowland",
		ImageSrc: "/bundles/cards/65005.png",
	}}

	cards, _, _ := withCurated(mc, nil, shadowlandRecords())

	if url := recordImage(recordsByCode(cards)["65005"]); url != "https://marvelcdb.com/bundles/cards/65005.png" {
		t.Errorf("image of 65005 = %q, want the marvelcdb one", url)
	}
}

func TestSplitImageURL(t *testing.T) {
	tests := []struct {
		url      string
		wantHost string
		wantSrc  string
	}{
		{"https://github.com/q/r/x.zip#65001a.png", "https://github.com", "/q/r/x.zip#65001a.png"},
		{"https://img.test/65001a.png?size=large", "https://img.test", "/65001a.png?size=large"},
		{"https://img.test#65001a.png", "https://img.test", "#65001a.png"},
		{"https://img.test?face=65001a", "https://img.test", "?face=65001a"},
	}
	for _, tt := range tests {
		t.Run(tt.url, func(t *testing.T) {
			t.Parallel()
			host, src := splitImageURL(tt.url)
			if host != tt.wantHost || src != tt.wantSrc {
				t.Errorf("splitImageURL(%q) = %q, %q, want %q, %q", tt.url, host, src, tt.wantHost, tt.wantSrc)
			}
		})
	}
}

func TestSourcesListsCuratedFaces(t *testing.T) {
	in := Inputs{Curated: curated.Curated{Records: shadowlandRecords()}}

	faces := sourcesOf(t, in)

	face := sourceOf(t, faces, "65001a")
	if face.Record != "https://github.com/q/r/x.zip#65001a.png" {
		t.Errorf("record image = %q, want the file's URL", face.Record)
	}
	if !face.Landscape {
		t.Error("main scheme face 65001a is not landscape")
	}
	sourceOf(t, faces, "65001b")
	sourceOf(t, faces, "65005")
}

// rulesRecords returns a record file without an image template: a two-face
// rules card, 55067.
func rulesRecords() []curated.RecordPack {
	return []curated.RecordPack{{
		Source: "Test scans",
		Pack:   curated.RecordPackInfo{Code: "tt", Name: "Trickster Takeover", Position: 56},
		Sets:   map[string]curated.RecordSet{"god_of_lies": {Name: "God of Lies", Type: "villain"}},
		Cards: []curated.RecordCard{{
			Code: "55067", Set: "god_of_lies", Type: "rules",
			Faces: []curated.RecordFace{
				{Name: "Shatter the Illusion"},
				{Name: "Epic Multiplayer Reminder"},
			},
		}},
	}}
}

func TestSourcesAppliesOctgnOverrideToCuratedFaces(t *testing.T) {
	in := Inputs{Curated: curated.Curated{
		Records: rulesRecords(),
		Cards:   map[string]curated.CardOverride{"55067a": {Octgn: "stem-67"}, "55067b": {Octgn: "stem-68"}},
	}}

	got := sourcesOf(t, in)

	want := []cdn.SourceFace{{Code: "55067a", Octgn: "stem-67"}, {Code: "55067b", Octgn: "stem-68"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Sources = %+v, want %+v", got, want)
	}
}

func TestBuildCuratedCardWithoutRecordImage(t *testing.T) {
	in := withManifest(t, Inputs{Curated: curated.Curated{Records: rulesRecords()}})

	result, err := Build(in)
	if err != nil {
		t.Fatal(err)
	}

	cards := result.Packs[0].Cards
	if len(cards) != 1 || cards[0].Code != "55067" || len(cards[0].Faces) != 2 {
		t.Fatalf("cards = %+v, want the two-face card 55067", cards)
	}
	if got := cards[0].Faces[0].Type; got != "rules" {
		t.Errorf("type = %q, want rules", got)
	}
}

func TestWithCuratedLendsNoMissingImage(t *testing.T) {
	mc := []marvelcdb.Card{{Code: "55067a", TypeCode: "rules", PackCode: "tt"}}

	cards, _, merge := withCurated(mc, nil, rulesRecords())

	if !reflect.DeepEqual(cards, mc) {
		t.Errorf("records = %+v, want them unchanged %+v", cards, mc)
	}
	if !slices.Equal(merge.superseded, []string{"55067"}) || len(merge.imageOnly) != 0 {
		t.Errorf("superseded = %v, image only = %v, want [55067] and none", merge.superseded, merge.imageOnly)
	}
}

func TestBuildReportsCuratedRecords(t *testing.T) {
	in := Inputs{
		MC: []marvelcdb.Card{{
			Code: "65005", Name: "Black Tarantula", TypeCode: "minion", FactionCode: "encounter",
			PackCode: "shadowland", SetCode: "shadows_in_the_night", SetName: "Shadows in the Night",
			SetType: "villain", ImageSrc: "/bundles/cards/65005.png", Quantity: 1,
		}},
		MCPacks: []marvelcdb.Pack{{Code: "shadowland", Name: "Shadowland", Position: 66}},
		Curated: curated.Curated{Records: shadowlandRecords()},
	}
	in = withManifest(t, in)

	result, err := Build(in)
	if err != nil {
		t.Fatal(err)
	}

	wantCurated := []Fallback{
		{Pack: "shadowland", Code: "65001a"},
		{Pack: "shadowland", Code: "65001b"},
	}
	if !reflect.DeepEqual(result.Curated, wantCurated) {
		t.Errorf("Curated = %+v, want %+v", result.Curated, wantCurated)
	}
	if !slices.Equal(result.Superseded, []string{"65005"}) {
		t.Errorf("Superseded = %v, want [65005]", result.Superseded)
	}
	if len(result.ImageOnly) != 0 {
		t.Errorf("ImageOnly = %v, want none", result.ImageOnly)
	}
	faceCounts := make(map[string]int)
	for _, card := range result.Packs[0].Cards {
		faceCounts[card.Code] = len(card.Faces)
	}
	if want := map[string]int{"65001": 2, "65005": 1}; !reflect.DeepEqual(faceCounts, want) {
		t.Errorf("face counts = %v, want %v", faceCounts, want)
	}
}
