package build

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/alexandreroman/intothefray/internal/pack"
	"github.com/alexandreroman/intothefray/internal/packgen/cdn"
	"github.com/alexandreroman/intothefray/internal/packgen/cerebro"
	"github.com/alexandreroman/intothefray/internal/packgen/curated"
	"github.com/alexandreroman/intothefray/internal/packgen/marvelcdb"
)

const cdnBase = "https://img.intothefray.xyz/"

// imageKey is the manifest key the tests give the image of a face.
func imageKey(code, lang string) string {
	return "cards/" + lang + "/" + code + ".0123456789ab.avif"
}

// imageURL is the CDN URL of imageKey.
func imageURL(code, lang string) string {
	return cdnBase + imageKey(code, lang)
}

// addImage gives a face of the manifest an image in a language.
func addImage(manifest cdn.Manifest, code, lang string) {
	if manifest.Faces[code] == nil {
		manifest.Faces[code] = make(map[string]cdn.ManifestImage)
	}
	manifest.Faces[code][lang] = cdn.ManifestImage{Key: imageKey(code, lang)}
}

// manifestFor gives every record an English image.
func manifestFor(records []marvelcdb.Card) cdn.Manifest {
	manifest := cdn.Manifest{Version: 1, Base: cdnBase, Faces: make(map[string]map[string]cdn.ManifestImage)}
	for _, record := range records {
		addImage(manifest, record.Code, "en")
	}
	return manifest
}

// withManifest gives every face of the inputs an English image.
func withManifest(t *testing.T, in Inputs) Inputs {
	t.Helper()
	in.Manifest = cdn.Manifest{Version: 1, Base: cdnBase, Faces: make(map[string]map[string]cdn.ManifestImage)}
	for _, face := range sourcesOf(t, in) {
		addImage(in.Manifest, face.Code, "en")
	}
	return in
}

func villainCard(code, packCode, setCode string) marvelcdb.Card {
	return marvelcdb.Card{
		Code: code, Name: "Villain " + code, TypeCode: "villain", PackCode: packCode,
		SetCode: setCode, SetName: "Set " + setCode, SetType: "villain",
		ImageSrc: "/bundles/cards/" + code + ".png", Quantity: 1,
	}
}

func TestBuildIndexOrder(t *testing.T) {
	// The pack with the lowest card code comes last in the release order.
	in := withManifest(t, Inputs{
		MC: []marvelcdb.Card{
			villainCard("01001", "late", "v_late"),
			villainCard("02001", "early", "v_early"),
		},
		MCPacks: []marvelcdb.Pack{
			{Code: "late", Name: "Late", Position: 2},
			{Code: "early", Name: "Early", Position: 1},
		},
	})

	result, err := Build(in)
	if err != nil {
		t.Fatal(err)
	}

	if result.Index.Version != 1 {
		t.Errorf("got version %d, want 1", result.Index.Version)
	}
	var packCodes []string
	for _, ref := range result.Index.Packs {
		packCodes = append(packCodes, ref.Code)
		if ref.File != ref.Code+".json" {
			t.Errorf("got file %q for pack %q", ref.File, ref.Code)
		}
	}
	if want := []string{"early", "late"}; !slices.Equal(packCodes, want) {
		t.Errorf("got packs %v, want %v", packCodes, want)
	}
	var scenarioPacks []string
	for _, ref := range result.Index.Scenarios {
		scenarioPacks = append(scenarioPacks, ref.Pack)
	}
	if want := []string{"early", "late"}; !slices.Equal(scenarioPacks, want) {
		t.Errorf("got scenario packs %v, want %v", scenarioPacks, want)
	}
}

func TestBuildSetsInIndex(t *testing.T) {
	mc := setsFixture(t)
	for kind, code := range map[string]string{"standard": "09001", "expert": "09002"} {
		mc = append(mc, marvelcdb.Card{
			Code: code, Name: kind, TypeCode: "encounter", PackCode: "core",
			SetCode: kind, SetName: kind, SetType: kind, ImageSrc: "/" + code + ".png",
		})
	}

	result, err := Build(withManifest(t, Inputs{MC: mc, MCPacks: corePacks}))
	if err != nil {
		t.Fatal(err)
	}

	var kinds []string
	for _, ref := range result.Index.Sets {
		kinds = append(kinds, ref.Kind)
		if ref.Pack != "core" {
			t.Errorf("got pack %q for set %q", ref.Pack, ref.Code)
		}
	}
	slices.Sort(kinds)
	if want := []string{"expert", "modular", "standard"}; !slices.Equal(kinds, want) {
		t.Errorf("got kinds %v, want %v", kinds, want)
	}
}

func TestBuildManifestImages(t *testing.T) {
	in := withManifest(t, Inputs{MC: setsFixture(t), MCPacks: corePacks})
	addImage(in.Manifest, "01001a", "fr")

	result, err := Build(in)
	if err != nil {
		t.Fatal(err)
	}

	front := faceOf(t, result.Packs, "01001", 0)
	if want := []string{imageURL("01001a", "en")}; !slices.Equal(front.Images, want) {
		t.Errorf("front images = %v, want %v", front.Images, want)
	}
	if want := []string{imageURL("01001a", "fr")}; !slices.Equal(front.Localized["fr"].Images, want) {
		t.Errorf("front French images = %v, want %v", front.Localized["fr"].Images, want)
	}
	back := faceOf(t, result.Packs, "01001", 1)
	if want := []string{imageURL("01001b", "en")}; !slices.Equal(back.Images, want) {
		t.Errorf("back images = %v, want %v", back.Images, want)
	}
	// Without a French scan, the face falls back to English.
	if back.Localized != nil {
		t.Errorf("back localized = %+v, want none", back.Localized)
	}
}

func TestBuildMissingEnglishDrops(t *testing.T) {
	in := withManifest(t, Inputs{MC: setsFixture(t), MCPacks: corePacks})
	// The identity card of the hero and the Rhino scheme have no English
	// image. A French one never saves a card without an English image.
	delete(in.Manifest.Faces, "01001a")
	delete(in.Manifest.Faces, "01097")
	addImage(in.Manifest, "01097", "fr")

	result, err := Build(in)
	if err != nil {
		t.Fatal(err)
	}

	core := result.Packs[0]
	if len(core.Heroes) != 0 {
		t.Errorf("got heroes %+v, want none", core.Heroes)
	}
	for _, set := range core.Sets {
		if slices.Contains(set.Cards, "01097") {
			t.Errorf("set %s still lists the dropped card", set.Code)
		}
	}
	var reasons []string
	for _, entry := range result.Report {
		if entry.Pack != "core" {
			t.Errorf("entry %+v has no pack", entry)
		}
		reasons = append(reasons, entry.Code+": "+entry.Reason)
	}
	for _, want := range []string{"01097: no image", "01001: hero identity card is missing"} {
		if !slices.Contains(reasons, want) {
			t.Errorf("report %v lacks %q", reasons, want)
		}
	}
}

func TestBuildClearsMissingObligation(t *testing.T) {
	in := withManifest(t, Inputs{MC: setsFixture(t), MCPacks: corePacks})
	delete(in.Manifest.Faces, "01165")

	result, err := Build(in)
	if err != nil {
		t.Fatal(err)
	}

	heroes := result.Packs[0].Heroes
	if len(heroes) != 1 || heroes[0].Obligation != "" {
		t.Errorf("got heroes %+v, want one hero without obligation", heroes)
	}
	if !slices.ContainsFunc(result.Report, func(e Unsupported) bool {
		return e.Code == "01165" && strings.Contains(e.Reason, "obligation")
	}) {
		t.Errorf("report %+v does not mention the obligation", result.Report)
	}
}

func TestBuildRejectsScenarioWithInvalidFace(t *testing.T) {
	def := rhinoDef()
	start := def.Start[pack.Standard]
	start.Top = map[string]pack.FaceRef{"villain": {Card: "01094", Face: 3}}
	def.Start = map[pack.Difficulty]pack.Start{pack.Standard: start}
	in := withManifest(t, Inputs{
		MC:      setsFixture(t),
		MCPacks: corePacks,
		Curated: curated.Curated{Scenarios: []curated.ScenarioDef{def}},
	})

	result, err := Build(in)
	if err != nil {
		t.Fatal(err)
	}

	if len(result.Packs[0].Scenarios) != 0 {
		t.Errorf("got scenarios %+v, want none", result.Packs[0].Scenarios)
	}
	for _, ref := range result.Index.Scenarios {
		if ref.ID == "rhino" && ref.Supported {
			t.Error("rhino is still marked supported")
		}
	}
	if !slices.ContainsFunc(result.Report, func(e Unsupported) bool {
		return e.Code == "01094" && strings.Contains(e.Reason, "face 3")
	}) {
		t.Errorf("report %+v does not name the card and face", result.Report)
	}
}

func TestBuildReportsInvalidFacesInOrder(t *testing.T) {
	def := rhinoDef()
	def.Start = map[pack.Difficulty]pack.Start{
		pack.Standard: {
			Top: map[string]pack.FaceRef{
				"villain":   {Card: "01094", Face: 3},
				"encounter": {Card: "01098", Face: 4},
			},
			InPlay: []pack.FaceRef{{Card: "01107", Face: 5}},
		},
		pack.Expert: {
			Top: map[string]pack.FaceRef{
				"villain":   {Card: "01095", Face: 6},
				"encounter": {Card: "01104", Face: 7},
			},
		},
	}
	in := withManifest(t, Inputs{
		MC:      setsFixture(t),
		MCPacks: corePacks,
		Curated: curated.Curated{Scenarios: []curated.ScenarioDef{def}},
	})
	// Difficulties, then stage keys, sorted; the in-play cards come last.
	want := []string{
		"scenario rhino uses face 7, which card 01104 does not have",
		"scenario rhino uses face 6, which card 01095 does not have",
		"scenario rhino uses face 4, which card 01098 does not have",
		"scenario rhino uses face 3, which card 01094 does not have",
		"scenario rhino uses face 5, which card 01107 does not have",
	}

	for range 20 { // map iteration order is random
		result, err := Build(in)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, problem := range result.Report {
			if strings.Contains(problem.Reason, "uses face") {
				got = append(got, problem.Reason)
			}
		}
		if !slices.Equal(got, want) {
			t.Fatalf("got problems %q, want %q", got, want)
		}
	}
}

func TestBuildKeepsValidScenario(t *testing.T) {
	in := withManifest(t, Inputs{
		MC:      setsFixture(t),
		MCPacks: corePacks,
		Curated: curated.Curated{Scenarios: []curated.ScenarioDef{rhinoDef()}},
	})

	result, err := Build(in)
	if err != nil {
		t.Fatal(err)
	}

	if got := result.Packs[0].Scenarios; len(got) != 1 || got[0].ID != "rhino" {
		t.Errorf("got scenarios %+v, want rhino", got)
	}
}

func TestBuildFailsWithoutAnyPack(t *testing.T) {
	if _, err := Build(Inputs{}); err == nil {
		t.Error("expected an error for empty inputs")
	}
}

func TestBuildFailsWithEmptyManifest(t *testing.T) {
	in := Inputs{MC: setsFixture(t), MCPacks: corePacks}

	if _, err := Build(in); err == nil || !strings.Contains(err.Error(), "no card") {
		t.Errorf("got error %v, want one telling no card was built", err)
	}
}

// standardSetsInputs returns the core fixture plus a standard set whose
// two-sided card 09003 starts in play, and a PvP standard set.
func standardSetsInputs(t *testing.T, defs map[string]curated.SetDef) Inputs {
	t.Helper()
	standardCard := func(code, setCode, linkedTo string) marvelcdb.Card {
		return marvelcdb.Card{
			Code: code, Name: "Card " + code, TypeCode: "environment", PackCode: "core",
			SetCode: setCode, SetName: setCode, SetType: "standard",
			LinkedTo: linkedTo, ImageSrc: "/" + code + ".png", Quantity: 1,
		}
	}
	mc := append(setsFixture(t),
		standardCard("09003a", "standard_ii", "09003b"),
		standardCard("09003b", "standard_ii", ""),
		standardCard("09004", "standard_ii", ""),
		standardCard("09005", "standard_pvp", ""),
	)
	return withManifest(t, Inputs{MC: mc, MCPacks: corePacks, Curated: curated.Curated{Sets: defs}})
}

func TestBuildMergesCuratedSets(t *testing.T) {
	inPlay := map[pack.Difficulty][]pack.FaceRef{
		pack.Standard: {{Card: "09003", Face: 0}},
		pack.Expert:   {{Card: "09003", Face: 1}},
	}
	in := standardSetsInputs(t, map[string]curated.SetDef{
		"standard_ii":  {InPlay: inPlay},
		"standard_pvp": {Unlisted: true},
	})

	result, err := Build(in)
	if err != nil {
		t.Fatal(err)
	}

	sets := make(map[string]pack.Set)
	for _, set := range result.Packs[0].Sets {
		sets[set.Code] = set
	}
	if got := sets["standard_ii"]; !reflect.DeepEqual(got.InPlay, inPlay) || got.Unlisted {
		t.Errorf("got standard_ii %+v, want in-play %v and listed", got, inPlay)
	}
	if got := sets["standard_pvp"]; !got.Unlisted || got.InPlay != nil {
		t.Errorf("got standard_pvp %+v, want unlisted without in-play cards", got)
	}
	if got := sets["rhino"]; got.Unlisted || got.InPlay != nil {
		t.Errorf("got rhino %+v, want it untouched", got)
	}

	var indexed []string
	for _, ref := range result.Index.Sets {
		indexed = append(indexed, ref.Code)
	}
	if !slices.Contains(indexed, "standard_ii") || slices.Contains(indexed, "standard_pvp") {
		t.Errorf("got index sets %v, want standard_ii without standard_pvp", indexed)
	}
}

func TestBuildExcludesCuratedSetCards(t *testing.T) {
	in := standardSetsInputs(t, map[string]curated.SetDef{
		"standard_ii": {Exclude: []string{"09006"}},
	})
	// A player ally the sources list in an encounter set, as marvelcdb lists
	// a player-side Shang-Chi in Taskmaster's set.
	in.MC = append(in.MC, marvelcdb.Card{
		Code: "09006", Name: "Ally 09006", TypeCode: "ally", FactionCode: "hero", PackCode: "core",
		SetCode: "standard_ii", SetName: "standard_ii", SetType: "standard",
		ImageSrc: "/09006.png", Quantity: 1,
	})
	addImage(in.Manifest, "09006", "en")

	result, err := Build(in)
	if err != nil {
		t.Fatal(err)
	}

	packFile := result.Packs[0]
	i := slices.IndexFunc(packFile.Sets, func(set pack.Set) bool { return set.Code == "standard_ii" })
	if i < 0 {
		t.Fatal("set standard_ii not found")
	}
	if got, want := packFile.Sets[i].Cards, []string{"09003", "09004"}; !slices.Equal(got, want) {
		t.Errorf("got standard_ii cards %v, want %v", got, want)
	}
	j := slices.IndexFunc(packFile.Cards, func(card pack.Card) bool { return card.Code == "09006" })
	if j < 0 {
		t.Fatal("excluded card 09006 left the pack, want it kept for the decks")
	}
	if card := packFile.Cards[j]; card.Set != "" || card.Back != pack.BackPlayer {
		t.Errorf("got excluded card in set %q with back %q, want no set and a player back", card.Set, card.Back)
	}
}

func TestBuildRejectsInvalidCuratedSets(t *testing.T) {
	inPlay := func(card string, face int) curated.SetDef {
		return curated.SetDef{InPlay: map[pack.Difficulty][]pack.FaceRef{
			pack.Standard: {{Card: card, Face: face}},
		}}
	}
	tests := []struct {
		name string
		defs map[string]curated.SetDef
		want string
	}{
		{"unknown set", map[string]curated.SetDef{"standard_iv": {Unlisted: true}}, "standard_iv is not in the catalog"},
		{"card of another set", map[string]curated.SetDef{"standard_ii": inPlay("09005", 0)}, "09005 is not in the set"},
		{"unknown card", map[string]curated.SetDef{"standard_ii": inPlay("09999", 0)}, "09999 is not in the set"},
		{"face out of range", map[string]curated.SetDef{"standard_ii": inPlay("09003", 2)}, "09003 has no face 2"},
		{"negative face", map[string]curated.SetDef{"standard_ii": inPlay("09004", -1)}, "09004 has no face -1"},
		{
			"main scheme set without main scheme",
			map[string]curated.SetDef{"standard_ii": {MainScheme: true}},
			"standard_ii: main scheme set has no main scheme card",
		},
		{
			"excluded card of another set",
			map[string]curated.SetDef{"standard_ii": {Exclude: []string{"09005"}}},
			"curated set standard_ii: excluded card 09005 is not in the set",
		},
		{
			"excluded card in play",
			map[string]curated.SetDef{"standard_ii": {
				Exclude: []string{"09003"},
				InPlay:  inPlay("09003", 0).InPlay,
			}},
			"09003 is not in the set",
		},
		{
			"villain sets on a standard set",
			map[string]curated.SetDef{"standard_ii": {Villains: []string{"rhino"}}},
			"curated set standard_ii: villain sets need a villain, leader or underling set, not a standard set",
		},
		{
			"villain sets on a main scheme set",
			map[string]curated.SetDef{"rhino": {MainScheme: true, Villains: []string{"klaw"}}},
			"curated set rhino: villain sets need a villain, leader or underling set, not a main_scheme set",
		},
		{
			"unknown villain set",
			map[string]curated.SetDef{"rhino": {Villains: []string{"doom"}}},
			"curated set rhino: villain set doom is not in the catalog",
		},
		{
			"villain set of another kind",
			map[string]curated.SetDef{"rhino": {Villains: []string{"bomb_scare"}}},
			"curated set rhino: villain set bomb_scare is a modular set",
		},
		{
			"villain set naming itself",
			map[string]curated.SetDef{"rhino": {Villains: []string{"rhino"}}},
			"curated set rhino: villain sets name the set itself",
		},
		{
			"image card on a standard set",
			map[string]curated.SetDef{"standard_ii": {ImageCard: "01094"}},
			"curated set standard_ii: image card needs a villain, leader or underling set, not a standard set",
		},
		{
			"unknown image card",
			map[string]curated.SetDef{"rhino": {ImageCard: "09999"}},
			"curated set rhino: image card 09999 is not in the catalog",
		},
		{
			"image card that is a main scheme",
			map[string]curated.SetDef{"rhino": {ImageCard: "01097"}},
			"curated set rhino: image card 01097 is not a villain or leader card",
		},
		{
			"image card that is a treachery",
			map[string]curated.SetDef{"rhino": {ImageCard: "01104"}},
			"curated set rhino: image card 01104 is not a villain or leader card",
		},
		{
			"image card of an unrelated villain set",
			map[string]curated.SetDef{"rhino": {ImageCard: "01113"}},
			"curated set rhino: image card 01113 is not in the set or its villain sets",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Build(standardSetsInputs(t, tt.defs))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("got error %v, want one containing %q", err, tt.want)
			}
		})
	}
}

func TestBuildMakesCuratedMainSchemeSets(t *testing.T) {
	in := withManifest(t, Inputs{
		MC:      setsFixture(t),
		MCPacks: corePacks,
		CBSets:  readJSON[cerebro.Set](t, "testdata/sets_cerebro.json"),
		// The sources list a main scheme set as a villain set: it may still
		// set its own cards aside.
		Curated: curated.Curated{Sets: map[string]curated.SetDef{
			"rhino": {MainScheme: true, SetAside: []string{"01098"}},
		}},
	})

	result, err := Build(in)
	if err != nil {
		t.Fatal(err)
	}

	index := slices.IndexFunc(result.Packs[0].Sets, func(set pack.Set) bool { return set.Code == "rhino" })
	if got := result.Packs[0].Sets[index].Kind; got != "main_scheme" {
		t.Errorf("got rhino kind %q, want main_scheme", got)
	}
	if got, want := result.Packs[0].Sets[index].SetAside, []string{"01098"}; !slices.Equal(got, want) {
		t.Errorf("got rhino set-aside cards %v, want %v", got, want)
	}
	// A main scheme set is offered in the lobby with the modular sets Cerebro
	// recommends for it, rather than listed as a scenario.
	want := pack.SetRef{
		Code: "rhino", Name: "Rhino", Pack: "core", Kind: "main_scheme", Recommended: []string{"bomb_scare"},
	}
	if !slices.ContainsFunc(result.Index.Sets, func(ref pack.SetRef) bool { return reflect.DeepEqual(ref, want) }) {
		t.Errorf("got index sets %+v, want %+v among them", result.Index.Sets, want)
	}
	if slices.ContainsFunc(result.Index.Scenarios, func(ref pack.ScenarioRef) bool { return ref.ID == "rhino" }) {
		t.Errorf("got scenario refs %+v, want no rhino", result.Index.Scenarios)
	}
	// A modular set carries no recommendation.
	for _, ref := range result.Index.Sets {
		if ref.Kind == "modular" && ref.Recommended != nil {
			t.Errorf("got modular set %+v, want no recommended sets", ref)
		}
	}
}

func TestBuildAppliesCuratedSetKinds(t *testing.T) {
	in := standardSetsInputs(t, map[string]curated.SetDef{
		// The sources type a set as a villain set the curated data makes an
		// underling set, as marvelcdb does for the Fear No Evil Underlings.
		"klaw": {Kind: pack.SetKindUnderling},
		// The set-aside cards are checked against the curated kind: a villain
		// set could not set cards aside, a modular set can.
		"rhino": {Kind: pack.SetKindModular, SetAside: []string{"01098"}},
	})

	result, err := Build(in)
	if err != nil {
		t.Fatal(err)
	}

	sets := make(map[string]pack.Set)
	for _, set := range result.Packs[0].Sets {
		sets[set.Code] = set
	}
	if got := sets["klaw"].Kind; got != pack.SetKindUnderling {
		t.Errorf("got klaw kind %q, want %q", got, pack.SetKindUnderling)
	}
	rhino := sets["rhino"]
	if rhino.Kind != pack.SetKindModular {
		t.Errorf("got rhino kind %q, want %q", rhino.Kind, pack.SetKindModular)
	}
	if got, want := rhino.SetAside, []string{"01098"}; !slices.Equal(got, want) {
		t.Errorf("got rhino set-aside cards %v, want %v", got, want)
	}
}

// TestBuildRenamesCuratedSets checks that a curated name replaces the one the
// source misspells, in the set and in its scenario, and brings back the modular
// sets Cerebro recommends, which are matched by name.
func TestBuildRenamesCuratedSets(t *testing.T) {
	tests := []struct {
		name            string
		defs            map[string]curated.SetDef
		wantName        string
		wantRecommended []string
	}{
		{"source name", nil, "Rhinno", []string{}},
		{"curated name", map[string]curated.SetDef{"rhino": {Name: "Rhino"}}, "Rhino", []string{"bomb_scare"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := standardSetsInputs(t, tt.defs)
			in.CBSets = readJSON[cerebro.Set](t, "testdata/sets_cerebro.json")
			for i := range in.MC {
				if in.MC[i].SetCode == "rhino" {
					in.MC[i].SetName = "Rhinno"
				}
			}

			result, err := Build(in)
			if err != nil {
				t.Fatal(err)
			}

			sets := result.Packs[0].Sets
			i := slices.IndexFunc(sets, func(set pack.Set) bool { return set.Code == "rhino" })
			if sets[i].Name != tt.wantName {
				t.Errorf("got set name %q, want %q", sets[i].Name, tt.wantName)
			}
			ref := findRef(t, result.Index.Scenarios, "rhino")
			if ref.Name != tt.wantName || !slices.Equal(ref.Recommended, tt.wantRecommended) {
				t.Errorf("got scenario %q with %v recommended, want %q with %v",
					ref.Name, ref.Recommended, tt.wantName, tt.wantRecommended)
			}
		})
	}
}

// heroSetsInputs returns the core fixture plus two hero_special sets of
// Spider-Man and a card of his hero set, for the side-deck and set-aside data.
func heroSetsInputs(t *testing.T, defs map[string]curated.SetDef) Inputs {
	t.Helper()
	heroCard := func(code, setCode, setType string) marvelcdb.Card {
		return marvelcdb.Card{
			Code: code, Name: "Card " + code, TypeCode: "upgrade", PackCode: "core",
			SetCode: setCode, SetName: setCode, SetType: setType,
			ImageSrc: "/" + code + ".png", Quantity: 1,
		}
	}
	mc := append(setsFixture(t),
		heroCard("09010", "spider_man_web_deck", "hero_special"),
		heroCard("09011", "spider_man_web_deck", "hero_special"),
		heroCard("09012", "spider_man_tech_deck", "hero_special"),
		heroCard("09013", "spider_man", "hero"),
	)
	return withManifest(t, Inputs{MC: mc, MCPacks: corePacks, Curated: curated.Curated{Sets: defs}})
}

func TestBuildMergesSideDecksAndSetAsideCards(t *testing.T) {
	web := &pack.SideDeck{Label: "Web", TopFaceUp: true, Discard: pack.DiscardOwn}
	tech := &pack.SideDeck{Label: "Tech"}
	in := heroSetsInputs(t, map[string]curated.SetDef{
		"spider_man_web_deck":  {Side: web},
		"spider_man_tech_deck": {Side: tech},
		// A set-aside card may come from another set, as Iceman's Frostbite.
		"spider_man": {SetAside: []string{"09013", "09012"}},
		// A modular set sets its own cards aside, as Dreadpool does.
		"bomb_scare": {SetAside: []string{"01110", "01112"}},
	})

	result, err := Build(in)
	if err != nil {
		t.Fatal(err)
	}

	core := result.Packs[0]
	sets := make(map[string]pack.Set)
	for _, set := range core.Sets {
		sets[set.Code] = set
	}
	if got := sets["spider_man_web_deck"].Side; !reflect.DeepEqual(got, web) {
		t.Errorf("got web deck side %+v, want %+v", got, web)
	}
	if got := sets["spider_man_tech_deck"].Side; !reflect.DeepEqual(got, tech) {
		t.Errorf("got tech deck side %+v, want %+v", got, tech)
	}
	if got, want := sets["spider_man"].SetAside, []string{"09013", "09012"}; !slices.Equal(got, want) {
		t.Errorf("got set-aside cards %v, want %v", got, want)
	}
	if got, want := sets["bomb_scare"].SetAside, []string{"01110", "01112"}; !slices.Equal(got, want) {
		t.Errorf("got bomb_scare set-aside cards %v, want %v", got, want)
	}
	if got := sets["rhino"]; got.Side != nil || got.SetAside != nil {
		t.Errorf("got rhino %+v, want it untouched", got)
	}

	if len(core.Heroes) != 1 {
		t.Fatalf("got heroes %+v, want Spider-Man", core.Heroes)
	}
	// Side decks follow the printed order of their cards (09010, then 09012),
	// not the set code order.
	wantSideDecks := []string{"spider_man_web_deck", "spider_man_tech_deck"}
	if got := core.Heroes[0].SideDecks; !slices.Equal(got, wantSideDecks) {
		t.Errorf("got side decks %v, want %v", got, wantSideDecks)
	}
}

func TestBuildMergesHeroSetupCards(t *testing.T) {
	setup := []pack.FaceRef{{Card: "09013", Face: 0}}
	in := heroSetsInputs(t, map[string]curated.SetDef{"spider_man": {Setup: setup}})

	result, err := Build(in)
	if err != nil {
		t.Fatal(err)
	}

	sets := make(map[string]pack.Set)
	for _, set := range result.Packs[0].Sets {
		sets[set.Code] = set
	}
	if got := sets["spider_man"]; !slices.Equal(got.Setup, setup) || got.InPlay != nil {
		t.Errorf("got spider_man %+v, want setup cards %v and no in-play cards", got, setup)
	}
	if got := sets["rhino"]; got.Setup != nil {
		t.Errorf("got rhino %+v, want it untouched", got)
	}
}

func TestBuildGivesSideDeckCardsTheirSharedBack(t *testing.T) {
	in := heroSetsInputs(t, map[string]curated.SetDef{
		"spider_man_web_deck":  {Side: &pack.SideDeck{Label: "Web", Back: pack.BackPlayer}},
		"spider_man_tech_deck": {Side: &pack.SideDeck{Label: "Tech", Back: pack.BackEncounter}},
	})
	// One card of the deck comes with another back, as Hercules' Protect
	// Humanity does: the deck's shared back wins.
	for i := range in.MC {
		if in.MC[i].Code == "09011" {
			in.MC[i].TypeCode, in.MC[i].SetType = "obligation", "hero_special"
		}
	}

	result, err := Build(in)
	if err != nil {
		t.Fatal(err)
	}

	backs := make(map[string]pack.Back)
	for _, card := range result.Packs[0].Cards {
		backs[card.Code] = card.Back
	}
	want := map[string]pack.Back{
		"09010": pack.BackPlayer,
		"09011": pack.BackPlayer,
		"09012": pack.BackEncounter,
		"09013": pack.BackPlayer,
	}
	for code, back := range want {
		if backs[code] != back {
			t.Errorf("card %s has back %q, want %q", code, backs[code], back)
		}
	}
}

func TestBuildRejectsInvalidHeroSetDefs(t *testing.T) {
	side := &pack.SideDeck{Label: "Web"}
	tests := []struct {
		name string
		defs map[string]curated.SetDef
		want string
	}{
		{
			"side deck of another kind",
			map[string]curated.SetDef{"spider_man_nemesis": {Side: side}},
			"curated set spider_man_nemesis: side deck needs a hero_special set, not a nemesis set",
		},
		{
			"unknown set-aside card",
			map[string]curated.SetDef{"spider_man": {SetAside: []string{"09999"}}},
			"curated set spider_man: set-aside card 09999 is not in the catalog",
		},
		{
			"set-aside cards on another kind",
			map[string]curated.SetDef{"spider_man_web_deck": {SetAside: []string{"09010"}}},
			"curated set spider_man_web_deck: set-aside cards need a hero or an encounter set, not a hero_special set",
		},
		{
			"set-aside cards on a villain set",
			map[string]curated.SetDef{"rhino": {SetAside: []string{"01098"}}},
			"curated set rhino: set-aside cards need a hero or an encounter set, not a villain set",
		},
		{
			"modular set-aside card of another set",
			map[string]curated.SetDef{"bomb_scare": {SetAside: []string{"01110", "01098"}}},
			"curated set bomb_scare: set-aside card 01098 is not in the set",
		},
		{
			"set-aside card listed twice",
			map[string]curated.SetDef{"bomb_scare": {SetAside: []string{"01110", "01110"}}},
			"curated set bomb_scare: set-aside card 01110 is listed twice",
		},
		{
			"setup cards on a hero_special set",
			map[string]curated.SetDef{"spider_man_web_deck": {Setup: []pack.FaceRef{{Card: "09010"}}}},
			"curated set spider_man_web_deck: setup cards need a hero set, not a hero_special set",
		},
		{
			"setup cards on a modular set",
			map[string]curated.SetDef{"bomb_scare": {Setup: []pack.FaceRef{{Card: "01110"}}}},
			"curated set bomb_scare: setup cards need a hero set, not a modular set",
		},
		{
			"setup card of another set",
			map[string]curated.SetDef{"spider_man": {Setup: []pack.FaceRef{{Card: "09012"}}}},
			"curated set spider_man: setup card 09012 is not in the set",
		},
		{
			"unknown setup card",
			map[string]curated.SetDef{"spider_man": {Setup: []pack.FaceRef{{Card: "09999"}}}},
			"curated set spider_man: setup card 09999 is not in the set",
		},
		{
			"setup card face out of range",
			map[string]curated.SetDef{"spider_man": {Setup: []pack.FaceRef{{Card: "09013", Face: 1}}}},
			"curated set spider_man: setup card 09013 has no face 1",
		},
		{
			// A hero's Setup does not depend on the difficulty: it has one
			// list, setup.
			"in-play cards on a hero set",
			map[string]curated.SetDef{"spider_man": {InPlay: map[pack.Difficulty][]pack.FaceRef{
				pack.Standard: {{Card: "09013"}},
			}}},
			"curated set spider_man: in-play cards need an encounter set",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Build(heroSetsInputs(t, tt.defs))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("got error %v, want one containing %q", err, tt.want)
			}
		})
	}
}

func TestBuildRejectsSideDeckWithoutHero(t *testing.T) {
	in := heroSetsInputs(t, map[string]curated.SetDef{"spider_man_web_deck": {Side: &pack.SideDeck{Label: "Web"}}})
	// Without its identity card the hero is not derived at all.
	in.MC = slices.DeleteFunc(in.MC, func(card marvelcdb.Card) bool { return card.TypeCode == "hero" })

	_, err := Build(in)
	if err == nil || !strings.Contains(err.Error(), "side deck spider_man_web_deck matches no hero of pack core") {
		t.Fatalf("got error %v, want one naming the unmatched side deck", err)
	}
}

func TestBuildRejectsUnknownCerebroOverride(t *testing.T) {
	in := withManifest(t, Inputs{
		MC:      setsFixture(t),
		MCPacks: corePacks,
		CB:      []cerebro.Card{{ID: "01001A"}, {ID: "01001B"}},
	})
	// Set after withManifest, whose Sources call refuses the unknown image too.
	in.Curated = curated.Curated{Cards: map[string]curated.CardOverride{
		"01001a": {Cerebro: "01001B"},
		"01001b": {Cerebro: "01001C"},
	}}

	_, err := Build(in)
	if err == nil || !strings.Contains(err.Error(), "curated card 01001b: Cerebro image 01001C is not a Cerebro card") {
		t.Fatalf("got error %v, want one naming the unknown Cerebro image", err)
	}
}

// mislinkedInputs holds a two-sided card, 45104, whose first face the source
// links to a face of the next card, 45105, with the given card overrides.
func mislinkedInputs(overrides map[string]curated.CardOverride) Inputs {
	mc := []marvelcdb.Card{
		{Code: "45104a", Name: "Heart of the Empire", TypeCode: "side_scheme", PackCode: "core", LinkedTo: "45105b"},
		{Code: "45104b", Name: "The Towering Citadel", TypeCode: "side_scheme", PackCode: "core"},
		{Code: "45105a", Name: "The Tyrant's Throne", TypeCode: "side_scheme", PackCode: "core", LinkedTo: "45105b"},
		{Code: "45105b", Name: "No Longer Worthy", TypeCode: "attachment", PackCode: "core"},
	}
	return Inputs{
		MC: mc, MCPacks: corePacks, Manifest: manifestFor(mc), Curated: curated.Curated{Cards: overrides},
	}
}

// TestBuildRelinksFaces checks that a linked override makes one card of the
// faces a wrong source link splits, without changing the caller's records.
func TestBuildRelinksFaces(t *testing.T) {
	tests := []struct {
		name      string
		overrides map[string]curated.CardOverride
		want      map[string]int // faces by card code
	}{
		{"source link", nil, map[string]int{"45104a": 1, "45104b": 1, "45105": 2}},
		{
			"linked override",
			map[string]curated.CardOverride{"45104a": {Linked: "45104b"}},
			map[string]int{"45104": 2, "45105": 2},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := mislinkedInputs(tt.overrides)

			result, err := Build(in)
			if err != nil {
				t.Fatal(err)
			}

			got := map[string]int{}
			for _, card := range result.Packs[0].Cards {
				got[card.Code] = len(card.Faces)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got faces by card %v, want %v", got, tt.want)
			}
			if in.MC[0].LinkedTo != "45105b" {
				t.Errorf("the caller's record links to %s, want 45105b as before", in.MC[0].LinkedTo)
			}
		})
	}
}

func TestRejectsBadLinkedOverride(t *testing.T) {
	const notAnotherFace = "is not another face of the same card"
	tests := []struct{ name, code, linked, want string }{
		{"unknown face", "45104c", "45104b", "curated card 45104c: a linked override needs the code of a face"},
		{
			"code of a multi-face card", "45105", "45105b",
			"curated card 45105: a linked override needs the code of a face",
		},
		{"unknown target", "45104a", "45104c", "curated card 45104a: linked 45104c " + notAnotherFace},
		{"target of another card", "45104a", "45105b", "curated card 45104a: linked 45105b " + notAnotherFace},
		{"face linked to itself", "45104a", "45104a", "curated card 45104a: linked 45104a " + notAnotherFace},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := mislinkedInputs(map[string]curated.CardOverride{tt.code: {Linked: tt.linked}})

			_, buildErr := Build(in)
			_, sourcesErr := Sources(in)

			for step, err := range map[string]error{"Build": buildErr, "Sources": sourcesErr} {
				if err == nil || !strings.Contains(err.Error(), tt.want) {
					t.Errorf("%s error = %v, want one containing %q", step, err, tt.want)
				}
			}
		})
	}
}

func TestBuildRejectsOverrideOfNoFace(t *testing.T) {
	tests := []struct {
		name     string
		code     string
		override curated.CardOverride
	}{
		{"unknown face code", "01001c", curated.CardOverride{Cerebro: "01001A"}},
		{"card code of a multi-face card", "01001", curated.CardOverride{Size: pack.SizeLand}},
		{"image on the card code", "01001", curated.CardOverride{Image: "https://example.test/01001.png"}},
		{
			"localized size on the card code", "01001",
			curated.CardOverride{LocalizedSize: map[string]pack.Size{"fr": pack.SizeStd}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := withManifest(t, Inputs{
				MC:      setsFixture(t),
				MCPacks: corePacks,
				CB:      []cerebro.Card{{ID: "01001A"}, {ID: "01001B"}},
			})
			// Set after withManifest, whose Sources call refuses the override too.
			in.Curated = curated.Curated{Cards: map[string]curated.CardOverride{tt.code: tt.override}}

			_, err := Build(in)

			want := "curated card " + tt.code +
				": size, localized size, Cerebro, OCTGN and image overrides need the code of a face"
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Fatalf("got error %v, want one containing %q", err, want)
			}
		})
	}
}

func TestRejectsInvalidLocalizedSize(t *testing.T) {
	tests := []struct {
		name  string
		sizes map[string]pack.Size
		want  string
	}{
		{
			"unknown language",
			map[string]pack.Size{"de": pack.SizeStd},
			`curated card 01001a: localized size: language "de" is not localized`,
		},
		{
			"unknown size",
			map[string]pack.Size{"fr": "portrait"},
			`curated card 01001a: localized size: unknown fr size "portrait"`,
		},
		{
			"empty size",
			map[string]pack.Size{"fr": ""},
			`curated card 01001a: localized size: unknown fr size ""`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := withManifest(t, Inputs{MC: setsFixture(t), MCPacks: corePacks})
			// Set after withManifest, whose Sources call refuses the override too.
			in.Curated.Cards = map[string]curated.CardOverride{"01001a": {LocalizedSize: tt.sizes}}

			_, buildErr := Build(in)
			_, sourcesErr := Sources(in)

			for step, err := range map[string]error{"Build": buildErr, "Sources": sourcesErr} {
				if err == nil || !strings.Contains(err.Error(), tt.want) {
					t.Errorf("%s error = %v, want one containing %q", step, err, tt.want)
				}
			}
		})
	}
}

func TestBuildCarriesCardSetAside(t *testing.T) {
	in := heroSetsInputs(t, nil)
	in.Curated.Cards = map[string]curated.CardOverride{
		"09013": {SetAside: []string{"09011", "09010"}},
	}

	result, err := Build(in)
	if err != nil {
		t.Fatal(err)
	}

	cards := make(map[string]pack.Card)
	for _, card := range result.Packs[0].Cards {
		cards[card.Code] = card
	}
	if got, want := cards["09013"].SetAside, []string{"09011", "09010"}; !slices.Equal(got, want) {
		t.Errorf("got set-aside cards %v, want %v", got, want)
	}
	if got := cards["09012"].SetAside; got != nil {
		t.Errorf("got set-aside cards %v on 09012, want none", got)
	}
}

func TestBuildRejectsInvalidCardSetAside(t *testing.T) {
	tests := []struct {
		name      string
		overrides map[string]curated.CardOverride
		want      string
	}{
		{
			"unknown set-aside card",
			map[string]curated.CardOverride{"09013": {SetAside: []string{"09999"}}},
			"curated card 09013: set-aside card 09999 is not in the catalog",
		},
		{
			"set-aside cards on a face code",
			map[string]curated.CardOverride{"01001a": {SetAside: []string{"09010"}}},
			"curated card 01001a: set-aside cards need the code of a card, not of one of its faces",
		},
		{
			"card setting itself aside",
			map[string]curated.CardOverride{"09013": {SetAside: []string{"09010", "09013"}}},
			"curated card 09013: sets itself aside",
		},
		{
			"unknown curated card",
			map[string]curated.CardOverride{"09999": {SetAside: []string{"09010"}}},
			"curated card 09999 is not in the catalog",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := heroSetsInputs(t, nil)
			in.Curated.Cards = tt.overrides

			_, err := Build(in)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("got error %v, want one containing %q", err, tt.want)
			}
		})
	}
}
