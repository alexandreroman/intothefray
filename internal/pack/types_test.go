package pack

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestIsCardCode(t *testing.T) {
	tests := []struct {
		code string
		want bool
	}{
		{"01001", true},
		{"60163", true},
		{"0100", false},
		{"010011", false},
		{"01001a", false},
		{"0100a", false},
		{"", false},
	}
	for _, tt := range tests {
		if got := IsCardCode(tt.code); got != tt.want {
			t.Errorf("IsCardCode(%q) = %v, want %v", tt.code, got, tt.want)
		}
	}
}

func TestIsSchemeFaceAndIsPlayerCardType(t *testing.T) {
	tests := []struct {
		typeCode   string
		scheme     bool
		playerCard bool
	}{
		{FaceTypeMainScheme, true, false},
		{FaceTypeSideScheme, true, false},
		{FaceTypePlayerSideScheme, true, false},
		{FaceTypeVillain, false, false},
		{FaceTypeHero, false, false},
		{"ally", false, true},
		{"event", false, true},
		{"resource", false, true},
		{"support", false, true},
		{"upgrade", false, true},
		{"treachery", false, false},
		{"", false, false},
	}
	for _, tt := range tests {
		if got := IsSchemeFace(tt.typeCode); got != tt.scheme {
			t.Errorf("IsSchemeFace(%q) = %v, want %v", tt.typeCode, got, tt.scheme)
		}
		if got := IsPlayerCardType(tt.typeCode); got != tt.playerCard {
			t.Errorf("IsPlayerCardType(%q) = %v, want %v", tt.typeCode, got, tt.playerCard)
		}
	}
}

func TestCardFaceOfTypeAndHeroFace(t *testing.T) {
	identity := Card{Faces: []Face{
		{Name: "Peter Parker", Type: FaceTypeAlterEgo},
		{Name: "Spider-Man", Type: FaceTypeHero},
	}}
	if got := identity.HeroFace().Name; got != "Spider-Man" {
		t.Errorf("HeroFace = %q, want Spider-Man", got)
	}
	if got, ok := identity.FaceOfType(FaceTypeHero); !ok || got != 1 {
		t.Errorf("FaceOfType(hero) = %d, %v; want 1", got, ok)
	}
	if got, ok := identity.FaceOfType(FaceTypeAlterEgo); !ok || got != 0 {
		t.Errorf("FaceOfType(alter_ego) = %d, %v; want 0", got, ok)
	}

	plain := Card{Faces: []Face{{Name: "Plain Side", Type: "upgrade"}}}
	if got := plain.HeroFace().Name; got != "Plain Side" {
		t.Errorf("HeroFace without a hero face = %q, want the first face", got)
	}
	if got, ok := plain.FaceOfType(FaceTypeAlterEgo); ok || got != 0 {
		t.Errorf("FaceOfType without an alter-ego face = %d, %v; want 0, false", got, ok)
	}
}

func TestCardIsVillain(t *testing.T) {
	tests := []struct {
		name  string
		faces []Face
		want  bool
	}{
		{"villain", []Face{{Type: FaceTypeVillain}}, true},
		{"leader", []Face{{Type: FaceTypeLeader}}, true},
		{"main scheme", []Face{{Type: FaceTypeMainScheme}}, false},
		{"villain on the second face only", []Face{{Type: "minion"}, {Type: FaceTypeVillain}}, false},
		{"no face", nil, false},
	}
	for _, tt := range tests {
		if got := (Card{Faces: tt.faces}).IsVillain(); got != tt.want {
			t.Errorf("%s: IsVillain = %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestPackFileRoundTrip(t *testing.T) {
	want := PackFile{
		Code:     "core",
		Name:     "Core Set",
		Position: 1,
		Cards: []Card{{
			Code: "01097",
			Faces: []Face{
				{
					Name:           "Rhino",
					Type:           "main_scheme",
					Stage:          "1A",
					Size:           SizeLand,
					Images:         []string{"https://img.intothefray.xyz/cards/en/01097a.0123456789ab.avif"},
					StartingThreat: &Threat{Value: 0, PerPlayer: false},
					Localized: map[string]Localized{
						"fr": {
							Name:   "Le Rhino",
							Images: []string{"https://img.intothefray.xyz/cards/fr/01097a.0123456789ab.avif"},
						},
					},
				},
				{
					Name:   "Rhino",
					Type:   "main_scheme",
					Stage:  "1B",
					Size:   SizeLand,
					Images: []string{"https://img.intothefray.xyz/cards/en/01097b.0123456789ab.avif"},
				},
			},
			Set:      "rhino",
			Back:     BackEncounter,
			Quantity: 1,
			Aliases:  []string{"01097a", "01097b"},
		}},
		Sets: []Set{
			{Code: "rhino", Name: "Rhino", Kind: "villain", Cards: []string{"01097"}},
			{
				Code: "standard_ii", Name: "Standard II", Kind: "standard", Cards: []string{"24049"},
				InPlay: map[Difficulty][]FaceRef{Standard: {{Card: "24049", Face: 0}}, Expert: {{Card: "24049", Face: 1}}},
			},
			{Code: "standard_pvp", Name: "Standard PVP", Kind: "standard", Cards: []string{}, Unlisted: true},
			{Code: "valk", Name: "Valkyrie", Kind: "hero", Cards: []string{"25001", "25002"}, SetAside: []string{"25002"}},
			{
				Code: "doctor_strange_invocation_deck", Name: "Invocation", Kind: "hero_special", Cards: []string{"09032"},
				Side: &SideDeck{Label: "Invocation", TopFaceUp: true, Discard: DiscardOwn},
			},
			{
				Code: "storm_weather_deck", Name: "Weather", Kind: "hero_special", Cards: []string{"36002"},
				Side: &SideDeck{Label: "Weather"},
			},
		},
		Heroes: []Hero{
			{Identity: "09001", Set: "doctor_strange", SideDecks: []string{"doctor_strange_invocation_deck"}},
			{Identity: "25001", Set: "valk"},
		},
	}

	data, err := json.Marshal(want)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	fragments := []string{
		`"startingThreat":{"value":0,"perPlayer":false}`,
		`"size":"land"`,
		// A set without curated setup data keeps its original shape.
		`{"code":"rhino","name":"Rhino","kind":"villain","cards":["01097"]}`,
		// Empty overrides, such as the subname here, are left out.
		`"localized":{"fr":{"name":"Le Rhino",` +
			`"images":["https://img.intothefray.xyz/cards/fr/01097a.0123456789ab.avif"]}}`,
		`"side":{"label":"Weather"}`,
		`"setAside":["25002"]`,
		`"sideDecks":["doctor_strange_invocation_deck"]`,
		// A hero without side decks keeps its original shape.
		`{"identity":"25001","set":"valk"}`,
	}
	for _, fragment := range fragments {
		if !strings.Contains(string(data), fragment) {
			t.Errorf("JSON %s does not contain %s", data, fragment)
		}
	}
	// Only the first face carries overrides: the second one emits no localized key.
	if count := strings.Count(string(data), `"localized"`); count != 1 {
		t.Errorf("JSON %s has %d localized keys, want 1", data, count)
	}

	var got PackFile
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if !reflect.DeepEqual(want, got) {
		t.Errorf("round trip mismatch:\nwant %+v\ngot  %+v", want, got)
	}
}

func TestStartDecksRoundTrip(t *testing.T) {
	want := Start{
		Top: map[string]FaceRef{"villain": {Card: "01094"}},
		Decks: map[string]DeckStart{
			"villains": {Face: 1},
			"threats":  {},
		},
	}

	data, err := json.Marshal(want)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	// A deck starting as the zero value has an empty entry.
	if fragment := `"decks":{"threats":{},"villains":{"face":1}}`; !strings.Contains(string(data), fragment) {
		t.Errorf("JSON %s does not contain %s", data, fragment)
	}

	var got Start
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if !reflect.DeepEqual(want, got) {
		t.Errorf("round trip mismatch:\nwant %+v\ngot  %+v", want, got)
	}

	// A start without deck entries keeps its original shape.
	data, err = json.Marshal(Start{Top: map[string]FaceRef{}})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if strings.Contains(string(data), "decks") {
		t.Errorf("JSON %s has decks, want none", data)
	}
}

func TestIndexRoundTrip(t *testing.T) {
	french := map[string]Localized{"fr": {Name: "Boîte de base"}}
	want := Index{
		Version: 1,
		Packs: []PackRef{
			{Code: "core", Name: "Core Set", File: "core.json", Position: 1, Localized: french},
			{Code: "gob", Name: "Green Goblin", File: "gob.json", Position: 2},
		},
		Scenarios: []ScenarioRef{
			{
				ID: "rhino", Name: "Rhino", Pack: "core", Image: "https://example.com/rhino.png",
				Supported: true, Recommended: []string{"bomb_scare"},
				Localized: map[string]Localized{"fr": {Name: "Le Rhino"}},
			},
			{
				ID: "bullseye", Name: "Bullseye", Pack: "fne", Image: "https://example.com/bullseye.png",
				Supported: true, Recommended: []string{}, MainSchemes: []string{"art_museum_heist"},
			},
		},
		Sets: []SetRef{
			{
				Code: "bomb_scare", Name: "Bomb Scare", Pack: "core", Kind: "modular",
				Localized: map[string]Localized{"fr": {Name: "Alerte à la bombe"}},
			},
			{
				Code: "art_museum_heist", Name: "Art Museum Heist", Pack: "fne", Kind: "main_scheme",
				Recommended: []string{"cops", "the_owl"},
			},
		},
	}

	data, err := json.Marshal(want)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	fragments := []string{
		`"position":1,"localized":{"fr":{"name":"Boîte de base"}}`,
		`"localized":{"fr":{"name":"Le Rhino"}}`,
		`"localized":{"fr":{"name":"Alerte à la bombe"}}`,
		// An entry without overrides emits no localized key.
		`"position":2}`,
		`"recommended":[],"mainSchemes":["art_museum_heist"]}`,
		`"kind":"main_scheme","recommended":["cops","the_owl"]}`,
		// A scenario without main scheme sets and a set without
		// recommendations keep their original shape.
		`"recommended":["bomb_scare"],"localized"`,
		`"kind":"modular","localized"`,
	}
	for _, fragment := range fragments {
		if !strings.Contains(string(data), fragment) {
			t.Errorf("JSON %s does not contain %s", data, fragment)
		}
	}

	var got Index
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if !reflect.DeepEqual(want, got) {
		t.Errorf("round trip mismatch:\nwant %+v\ngot  %+v", want, got)
	}
}

func TestLocalizedIsZero(t *testing.T) {
	tests := []struct {
		name      string
		localized Localized
		want      bool
	}{
		{"empty", Localized{}, true},
		{"empty images", Localized{Images: []string{}}, true},
		{"name", Localized{Name: "Le Rhino"}, false},
		{"subname", Localized{Subname: "Bruce Banner"}, false},
		{"images", Localized{Images: []string{"https://example.com/01097.webp"}}, false},
		{"size", Localized{Size: SizeStd}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := tt.localized.IsZero(); got != tt.want {
				t.Errorf("IsZero() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPileShuffleRoundTrip(t *testing.T) {
	want := Pile{Key: "scheme", Label: "Main scheme", Cards: []string{"1", "2", "3"}, Shuffle: true}

	data, err := json.Marshal(want)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if fragment := `"shuffle":true`; !strings.Contains(string(data), fragment) {
		t.Errorf("JSON %s does not contain %s", data, fragment)
	}

	var got Pile
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if !reflect.DeepEqual(want, got) {
		t.Errorf("round trip mismatch:\nwant %+v\ngot  %+v", want, got)
	}

	// A pile kept in its listed order keeps its original shape.
	data, err = json.Marshal(Pile{Key: "scheme", Label: "Main scheme", Cards: []string{"1"}})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if strings.Contains(string(data), "shuffle") {
		t.Errorf("JSON %s has shuffle, want none", data)
	}
}
