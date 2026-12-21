package build

import (
	"reflect"
	"slices"
	"testing"

	"github.com/alexandreroman/intothefray/internal/pack"
	"github.com/alexandreroman/intothefray/internal/packgen/curated"
	"github.com/alexandreroman/intothefray/internal/packgen/marvelcdb"
	"github.com/alexandreroman/intothefray/internal/packgen/mc4db"
)

// fallbackInputs returns marvelcdb records that list Fear No Evil with one
// face of its hero only, and the mc4db records of testdata/fallback_mc4db.json.
func fallbackInputs(t *testing.T) Inputs {
	t.Helper()
	return Inputs{
		MC: []marvelcdb.Card{{
			Code: "60001a", Name: "Daredevil", TypeCode: "hero", FactionCode: "hero", PackCode: "fne",
			SetCode: "daredevil", SetName: "Daredevil", SetType: "hero",
			ImageSrc: "/bundles/cards/60001a.png", Quantity: 1, HandSize: 5,
		}},
		// The name differs from mc4db's in case only.
		MCPacks: []marvelcdb.Pack{
			{Code: "thor", Name: "Thor", Position: 6},
			{Code: "fne", Name: "Fear no Evil", Position: 60},
		},
		MC4DB: readJSON[mc4db.Card](t, "testdata/fallback_mc4db.json"),
		MC4DBPacks: []marvelcdb.Pack{
			{Code: "thor", Name: "Thor", Position: 6},
			{Code: "thor_by_ffg", Name: "Thor Hero Pack", Position: 6},
			{Code: "fear_no_evil_by_ffg", Name: "Fear No Evil", Position: 60},
			{Code: "next_box_by_ffg", Name: "Next Box", Position: 61},
			{Code: "mighty_thor_by_rainy", Name: "Mighty Thor", Position: 2021},
		},
	}
}

func TestWithFallbackAddsMissingRecords(t *testing.T) {
	in := fallbackInputs(t)
	cards, _, _, _ := withFallback(in.MC, in.MCPacks, in.MC4DB, in.MC4DBPacks)
	added := make(map[string]marvelcdb.Card)
	for _, card := range cards[len(in.MC):] {
		added[card.Code] = card
	}

	tests := []struct {
		name     string
		code     string
		wantPack string // empty when the record is not added
		wantSet  string
	}{
		{"missing card, pack mapped by name", "60159a", "fne", "kingpin"},
		{"other face of a missing card", "60159b", "fne", "kingpin"},
		{"nemesis set", "60030", "fne", "daredevil_nemesis"},
		{"pack mapped by code", "06099", "thor", "thor_modular"},
		{"pack mapped by code without the official tag", "06098", "thor", "thor_modular"},
		{"pack missing from marvelcdb", "61001", "next_box", "next_villain"},
		{"both faces under one code", "63001", "", ""},
		{"other face of a base code marvelcdb has", "60001b", "", ""},
		{"fan-made card in an official pack", "06035a", "", ""},
		{"fan-made pack", "99001", "", ""},
		{"pack listed by neither source", "62001", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			card, found := added[tt.code]
			if tt.wantPack == "" {
				if found {
					t.Fatalf("added %+v, want it left out", card)
				}
				return
			}
			if !found {
				t.Fatalf("%s not added", tt.code)
			}
			if card.PackCode != tt.wantPack || card.SetCode != tt.wantSet {
				t.Errorf("got pack %q, set %q, want %q, %q", card.PackCode, card.SetCode, tt.wantPack, tt.wantSet)
			}
			if card.ImageHost != mc4db.BaseURL {
				t.Errorf("got image host %q, want %q", card.ImageHost, mc4db.BaseURL)
			}
		})
	}
}

func TestWithFallbackPacksAndReport(t *testing.T) {
	in := fallbackInputs(t)
	mcPacks := slices.Clone(in.MCPacks)

	_, packs, added, unsupported := withFallback(in.MC, in.MCPacks, in.MC4DB, in.MC4DBPacks)

	wantPacks := append(slices.Clone(mcPacks), marvelcdb.Pack{Code: "next_box", Name: "Next Box", Position: 61})
	if !reflect.DeepEqual(packs, wantPacks) {
		t.Errorf("got packs %+v, want %+v", packs, wantPacks)
	}
	if !reflect.DeepEqual(in.MCPacks, mcPacks) {
		t.Errorf("marvelcdb packs changed to %+v", in.MCPacks)
	}

	wantAdded := []Fallback{
		{Pack: "fne", Code: "60030"},
		{Pack: "fne", Code: "60159a"},
		{Pack: "fne", Code: "60159b"},
		{Pack: "fne", Code: "60161a"},
		{Pack: "fne", Code: "60161b"},
		{Pack: "fne", Code: "60163a"},
		{Pack: "fne", Code: "60163b"},
		{Pack: "fne", Code: "60164"},
		{Pack: "next_box", Code: "61001"},
		{Pack: "thor", Code: "06098"},
		{Pack: "thor", Code: "06099"},
	}
	if !reflect.DeepEqual(added, wantAdded) {
		t.Errorf("got report %+v, want %+v", added, wantAdded)
	}

	wantUnsupported := []Unsupported{{
		Code: "63001", Name: "Two-Faced Card", Pack: "fne", Reason: "mc4db record holds both faces under one code",
	}}
	if !reflect.DeepEqual(unsupported, wantUnsupported) {
		t.Errorf("got unsupported %+v, want %+v", unsupported, wantUnsupported)
	}
}

func TestWithFallbackNumbersAddedPacksAfterMarvelcdb(t *testing.T) {
	mcPacks := []marvelcdb.Pack{
		{Code: "core", Name: "Core Set", Position: 1},
		{Code: "iron_fist", Name: "Iron Fist", Position: 65},
		{Code: "elektra", Name: "Elektra", Position: 64},
	}
	// mc4db numbers its packs its own way: Shadowland takes marvelcdb's
	// position of Iron Fist.
	mc4dbPacks := []marvelcdb.Pack{
		{Code: "iron_fist_by_ffg", Name: "Iron Fist", Position: 64},
		{Code: "zeta_by_ffg", Name: "Zeta", Position: 70},
		{Code: "shadowland_by_ffg", Name: "Shadowland", Position: 65},
	}
	mc4dbCard := func(code, packCode string) mc4db.Card {
		return mc4db.Card{
			Card:        marvelcdb.Card{Code: code, TypeCode: "minion", PackCode: packCode, SetCode: packCode},
			PackCreator: mc4db.OfficialCreator,
		}
	}
	// The first card met is of the pack mc4db puts last.
	mc4dbCards := []mc4db.Card{
		mc4dbCard("70001", "zeta_by_ffg"),
		mc4dbCard("65001", "shadowland_by_ffg"),
		mc4dbCard("64040", "iron_fist_by_ffg"),
		mc4dbCard("70002", "zeta_by_ffg"),
	}

	_, packs, _, _ := withFallback(nil, mcPacks, mc4dbCards, mc4dbPacks)

	want := append(slices.Clone(mcPacks),
		marvelcdb.Pack{Code: "shadowland", Name: "Shadowland", Position: 66},
		marvelcdb.Pack{Code: "zeta", Name: "Zeta", Position: 67},
	)
	if !reflect.DeepEqual(packs, want) {
		t.Errorf("got packs %+v, want %+v", packs, want)
	}
}

func TestWithFallbackOrdersAddedPacksOfOnePositionByCode(t *testing.T) {
	mcPacks := []marvelcdb.Pack{{Code: "core", Name: "Core Set", Position: 1}}
	mc4dbPacks := []marvelcdb.Pack{
		{Code: "beta_by_ffg", Name: "Beta", Position: 70},
		{Code: "alpha_by_ffg", Name: "Alpha", Position: 70},
	}
	mc4dbCard := func(code, packCode string) mc4db.Card {
		return mc4db.Card{
			Card:        marvelcdb.Card{Code: code, TypeCode: "minion", PackCode: packCode, SetCode: packCode},
			PackCreator: mc4db.OfficialCreator,
		}
	}
	// The packs are met in reverse code order.
	mc4dbCards := []mc4db.Card{
		mc4dbCard("71001", "beta_by_ffg"),
		mc4dbCard("70001", "alpha_by_ffg"),
	}

	_, packs, _, _ := withFallback(nil, mcPacks, mc4dbCards, mc4dbPacks)

	want := append(slices.Clone(mcPacks),
		marvelcdb.Pack{Code: "alpha", Name: "Alpha", Position: 2},
		marvelcdb.Pack{Code: "beta", Name: "Beta", Position: 3},
	)
	if !reflect.DeepEqual(packs, want) {
		t.Errorf("got packs %+v, want %+v", packs, want)
	}
}

func TestWithFallbackBorrowsImages(t *testing.T) {
	mcCard := func(code, imageSrc string) marvelcdb.Card {
		return marvelcdb.Card{
			Code: code, Name: "Card " + code, TypeCode: "event", FactionCode: "hero", PackCode: "elektra",
			SetCode: "elektra", ImageSrc: imageSrc, Quantity: 1,
		}
	}
	mc4dbCard := func(code, creator, imageSrc string) mc4db.Card {
		return mc4db.Card{
			Card: marvelcdb.Card{
				Code: code, Name: "mc4db " + code, TypeCode: "ally", PackCode: "elektra_by_ffg",
				SetCode: "elektra_by_ffg", ImageSrc: imageSrc, Quantity: 2,
			},
			PackCreator: creator,
		}
	}
	mc := []marvelcdb.Card{
		mcCard("63002", ""),
		mcCard("63003", "/bundles/cards/63003.png"),
		mcCard("63004", ""),
		mcCard("63005", ""),
		mcCard("63006a", ""),
		mcCard("63007", ""),
	}
	mc4dbCards := []mc4db.Card{
		mc4dbCard("63002", mc4db.OfficialCreator, "/bundles/cards/EN/elektra_by_ffg/63002.webp"),
		mc4dbCard("63003", mc4db.OfficialCreator, "/bundles/cards/EN/elektra_by_ffg/63003.webp"),
		mc4dbCard("63004", "Merlin", "/bundles/cards/EN/elektra_by_merlin/63004.webp"),
		mc4dbCard("63005", mc4db.OfficialCreator, ""),
		mc4dbCard("63006", mc4db.OfficialCreator, "/bundles/cards/EN/elektra_by_ffg/63006.webp"),
	}
	wantMC := slices.Clone(mc)
	wantMC4DB := slices.Clone(mc4dbCards)

	cards, _, added, _ := withFallback(mc, nil, mc4dbCards, nil)

	if len(added) != 0 || len(cards) != len(mc) {
		t.Fatalf("got %d records and added %+v, want the %d marvelcdb records only", len(cards), added, len(mc))
	}
	if !reflect.DeepEqual(mc, wantMC) {
		t.Errorf("marvelcdb records changed to %+v", mc)
	}
	if !reflect.DeepEqual(mc4dbCards, wantMC4DB) {
		t.Errorf("mc4db records changed to %+v", mc4dbCards)
	}

	tests := []struct {
		name     string
		code     string
		wantSrc  string
		wantHost string
		wantURL  string // the record image of the face
	}{
		{
			"imageless record borrows the official image", "63002",
			"/bundles/cards/EN/elektra_by_ffg/63002.webp", mc4db.BaseURL,
			"https://mc4db.merlindumesnil.net/bundles/cards/EN/elektra_by_ffg/63002.webp",
		},
		{
			"record keeps its own image", "63003",
			"/bundles/cards/63003.png", "", "https://marvelcdb.com/bundles/cards/63003.png",
		},
		{"fan-made record lends no image", "63004", "", "", ""},
		{"imageless official record lends nothing", "63005", "", "", ""},
		{"only the exact code lends its image", "63006a", "", "", ""},
		{"no mc4db record", "63007", "", "", ""},
	}
	for i, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := cards[i]
			if got.Code != tt.code {
				t.Fatalf("got record %s, want %s", got.Code, tt.code)
			}
			// Only the image changes: the record keeps its marvelcdb data.
			want := mc[i]
			want.ImageSrc = tt.wantSrc
			want.ImageHost = tt.wantHost
			if !reflect.DeepEqual(got, want) {
				t.Errorf("got %+v, want %+v", got, want)
			}
			if url := recordImage(got); url != tt.wantURL {
				t.Errorf("got record image %q, want %q", url, tt.wantURL)
			}
		})
	}
}

func TestBuildSupportsScenarioOverFallbackSet(t *testing.T) {
	villain := pack.FaceRef{Card: "60159", Face: 0}
	scheme := pack.FaceRef{Card: "60161", Face: 0}
	start := pack.Start{
		Top:    map[string]pack.FaceRef{"villain": villain, "scheme": scheme},
		InPlay: []pack.FaceRef{{Card: "60163", Face: 0}},
	}
	in := fallbackInputs(t)
	in.Curated.Scenarios = []curated.ScenarioDef{{
		ID:         "kingpin",
		VillainSet: "kingpin",
		Piles: []pack.Pile{
			{Key: "villain", Label: "Villain", Cards: []string{"60159"}},
			{Key: "scheme", Label: "Main scheme", Cards: []string{"60161"}},
		},
		Start: map[pack.Difficulty]pack.Start{pack.Standard: start, pack.Expert: start},
	}}

	result, err := Build(withManifest(t, in))
	if err != nil {
		t.Fatal(err)
	}

	var fne pack.PackFile
	for _, packFile := range result.Packs {
		if packFile.Code == "fne" {
			fne = packFile
		}
	}
	if len(fne.Scenarios) != 1 || fne.Scenarios[0].ID != "kingpin" {
		t.Fatalf("got scenarios %+v, want kingpin", fne.Scenarios)
	}
	setIndex := slices.IndexFunc(fne.Sets, func(set pack.Set) bool { return set.Code == "kingpin" })
	if setIndex < 0 {
		t.Fatalf("got sets %+v, want kingpin", fne.Sets)
	}
	if want := []string{"60159", "60161", "60163", "60164"}; !slices.Equal(fne.Sets[setIndex].Cards, want) {
		t.Errorf("got kingpin cards %v, want %v", fne.Sets[setIndex].Cards, want)
	}
	// The fallback nemesis set loses its official tag, so it joins its hero.
	wantHeroes := []pack.Hero{{Identity: "60001", Set: "daredevil", Nemesis: "daredevil_nemesis"}}
	if !reflect.DeepEqual(fne.Heroes, wantHeroes) {
		t.Errorf("got heroes %+v, want %+v", fne.Heroes, wantHeroes)
	}
	for _, ref := range result.Index.Scenarios {
		if ref.ID == "kingpin" && !ref.Supported {
			t.Errorf("kingpin scenario is unsupported: %+v", result.Report)
		}
	}
	if len(result.Fallback) == 0 {
		t.Error("got no fallback entry")
	}
	if !slices.ContainsFunc(result.Report, func(entry Unsupported) bool { return entry.Code == "63001" }) {
		t.Errorf("report %+v lacks the two-faced mc4db record 63001", result.Report)
	}
}
