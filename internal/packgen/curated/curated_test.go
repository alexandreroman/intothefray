package curated

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/alexandreroman/intothefray/internal/pack"
)

func TestLoad(t *testing.T) {
	loaded, err := Load("testdata")
	if err != nil {
		t.Fatal(err)
	}

	if len(loaded.Scenarios) != 1 {
		t.Fatalf("got %d scenarios, want 1", len(loaded.Scenarios))
	}
	def := loaded.Scenarios[0]
	if def.ID != "rhino" || def.VillainSet != "rhino" {
		t.Errorf("got def %q on set %q, want rhino on rhino", def.ID, def.VillainSet)
	}
	if got := def.Start[pack.Expert].InPlay; len(got) != 1 || got[0].Card != "01108" {
		t.Errorf("got expert in-play %v, want 01108", got)
	}
	if got := def.SetAside; len(got) != 1 || got[0] != "01097" {
		t.Errorf("got set-aside %v, want [01097]", got)
	}
	if got := loaded.Cards["01097a"].Size; got != pack.SizeLand {
		t.Errorf("got override size %q, want %q", got, pack.SizeLand)
	}
	if got := loaded.Cards["01001a"].Cerebro; got != "01001B" {
		t.Errorf("got override Cerebro image %q, want 01001B", got)
	}
	if got := loaded.Cards["01043b"].Octgn; got != "9129d847" {
		t.Errorf("got override OCTGN stem %q, want 9129d847", got)
	}
	if got := loaded.Cards["01002"].Image; got != "https://example.test/01002.png" {
		t.Errorf("got override image %q, want https://example.test/01002.png", got)
	}

	wantSets := map[string]SetDef{
		"standard_ii": {InPlay: map[pack.Difficulty][]pack.FaceRef{
			pack.Standard: {{Card: "24049", Face: 0}},
			pack.Expert:   {{Card: "24049", Face: 1}},
		}},
		"standard_pvp": {Unlisted: true},
		"doctor_strange_invocation_deck": {
			Side: &pack.SideDeck{Label: "Invocation", TopFaceUp: true, Discard: pack.DiscardOwn, Back: pack.BackPlayer},
		},
		"storm_weather_deck": {Side: &pack.SideDeck{Label: "Weather", Back: pack.BackPlayer}},
		"valk":               {SetAside: []string{"25002"}},
		"taskmaster":         {Exclude: []string{"10098"}},
		"morlock_siege":      {Villains: []string{"marauders"}},
		"on_the_run":         {Villains: []string{"marauders"}, ImageCard: "40074"},
		"bullseye":           {Kind: pack.SetKindUnderling},
		"m.o.d.o.k.":         {Name: "M.O.D.O.K."},
	}
	if !reflect.DeepEqual(loaded.Sets, wantSets) {
		t.Errorf("got sets %+v, want %+v", loaded.Sets, wantSets)
	}

	wantNames := map[string]Names{"fr": {
		Packs: map[string]string{"core": "Boîte de base"},
		Sets:  map[string]string{"rhino": "Rhino (FR)"},
		Cards: map[string]string{"01001a": "Spider-Man (FR)"},
	}}
	if !reflect.DeepEqual(loaded.Names, wantNames) {
		t.Errorf("got names %+v, want %+v", loaded.Names, wantNames)
	}
}

func TestLoadWithoutOptionalFiles(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "scenarios"), 0o750); err != nil {
		t.Fatal(err)
	}

	loaded, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Scenarios) != 0 || len(loaded.Cards) != 0 || len(loaded.Sets) != 0 || len(loaded.Names) != 0 {
		t.Errorf("got %+v, want nothing", loaded)
	}
}

func TestLoadRejectsUnknownField(t *testing.T) {
	dir := t.TempDir()
	scenarios := filepath.Join(dir, "scenarios")
	if err := os.Mkdir(scenarios, 0o750); err != nil {
		t.Fatal(err)
	}
	content := []byte(`{"id":"x","villianSet":"x"}`)
	if err := os.WriteFile(filepath.Join(scenarios, "bad.json"), content, 0o600); err != nil {
		t.Fatal(err)
	}

	_, err := Load(dir)
	if err == nil || !strings.Contains(err.Error(), "bad.json") {
		t.Fatalf("got error %v, want one naming bad.json", err)
	}
}

func TestLoadRejectsDuplicateDefs(t *testing.T) {
	tests := []struct {
		name   string
		second string
		want   string
	}{
		{"same id", `{"id":"one","villainSet":"other",` + emptyStart + `}`, `scenario id "one"`},
		{"same villain set", `{"id":"other","villainSet":"one_set",` + emptyStart + `}`, `villain set "one_set"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			scenarios := filepath.Join(dir, "scenarios")
			if err := os.Mkdir(scenarios, 0o750); err != nil {
				t.Fatal(err)
			}
			files := map[string]string{
				"a.json": `{"id":"one","villainSet":"one_set",` + emptyStart + `}`,
				"b.json": tt.second,
			}
			for name, content := range files {
				if err := os.WriteFile(filepath.Join(scenarios, name), []byte(content), 0o600); err != nil {
					t.Fatal(err)
				}
			}

			_, err := Load(dir)
			if err == nil || !strings.Contains(err.Error(), tt.want) ||
				!strings.Contains(err.Error(), "a.json") || !strings.Contains(err.Error(), "b.json") {
				t.Fatalf("got error %v, want one naming a.json, b.json and %s", err, tt.want)
			}
		})
	}
}

func TestLoadRejectsInvalidSets(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    string
	}{
		{
			"unknown difficulty",
			`{"standard_ii":{"inPlay":{"heroic":[{"card":"24049","face":0}]}}}`,
			`unknown difficulty "heroic"`,
		},
		{"unknown field", `{"standard_pvp":{"hidden":true}}`, `unknown field "hidden"`},
		{
			"side deck without label",
			`{"storm_weather_deck":{"side":{"discard":"own"}}}`,
			`set "storm_weather_deck": side deck has no label`,
		},
		{"unknown side field", `{"storm_weather_deck":{"side":{"label":"Weather","faceUp":true}}}`, `unknown field "faceUp"`},
		{
			"side deck without back",
			`{"hercules_labor_deck":{"side":{"label":"Labor"}}}`,
			`set "hercules_labor_deck": side deck has no back`,
		},
		{
			"side deck with an unknown back",
			`{"hercules_labor_deck":{"side":{"label":"Labor","back":"side"}}}`,
			`set "hercules_labor_deck": side deck has an unknown back "side"`,
		},
		{
			"encounter side deck with the player back",
			`{"elektra_ninja_deck":{"side":{"label":"Ninja","back":"player","encounter":true}}}`,
			`set "elektra_ninja_deck": encounter side deck has the "player" back, want "encounter"`,
		},
		{
			"side deck with an unknown discard rule",
			`{"hercules_labor_deck":{"side":{"label":"Labor","back":"player","discard":"victory"}}}`,
			`set "hercules_labor_deck": side deck has an unknown discard rule "victory"`,
		},
		{"unknown kind", `{"bullseye":{"kind":"boss"}}`, `set "bullseye": unknown kind "boss"`},
		{
			"main scheme kind",
			`{"art_museum_heist":{"kind":"main_scheme"}}`,
			`set "art_museum_heist": use mainScheme for a main scheme set`,
		},
		{
			"kind of a main scheme set",
			`{"art_museum_heist":{"mainScheme":true,"kind":"modular"}}`,
			`set "art_museum_heist": kind and mainScheme both decide the set kind`,
		},
		{"side deck with a boolean discard", `{"hercules_labor_deck":{"side":{"label":"Labor","discard":true}}}`, "discard"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.Mkdir(filepath.Join(dir, "scenarios"), 0o750); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "sets.json"), []byte(tt.content), 0o600); err != nil {
				t.Fatal(err)
			}

			_, err := Load(dir)
			if err == nil || !strings.Contains(err.Error(), "sets.json") || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("got error %v, want one naming sets.json and %s", err, tt.want)
			}
		})
	}
}

func TestLoadRejectsInvalidNames(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    string
	}{
		{"empty pack name", `{"fr":{"packs":{"core":""}}}`, `fr pack "core": empty name`},
		{"empty set name", `{"fr":{"sets":{"rhino":""}}}`, `fr set "rhino": empty name`},
		{"empty card name", `{"fr":{"cards":{"01001a":""}}}`, `fr card "01001a": empty name`},
		{"unknown field", `{"fr":{"scenarios":{"rhino":"Rhino"}}}`, `unknown field "scenarios"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.Mkdir(filepath.Join(dir, "scenarios"), 0o750); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "names.json"), []byte(tt.content), 0o600); err != nil {
				t.Fatal(err)
			}

			_, err := Load(dir)
			if err == nil || !strings.Contains(err.Error(), "names.json") || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("got error %v, want one naming names.json and %s", err, tt.want)
			}
		})
	}
}

// loadScenario loads a directory holding one scenario file, named scenario.json.
func loadScenario(t *testing.T, content string) error {
	t.Helper()
	dir := t.TempDir()
	scenarios := filepath.Join(dir, "scenarios")
	if err := os.Mkdir(scenarios, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(scenarios, "scenario.json"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := Load(dir)
	return err
}

func wantScenarioError(t *testing.T, content, want string) {
	t.Helper()
	err := loadScenario(t, content)
	if err == nil || !strings.Contains(err.Error(), "scenario.json") || !strings.Contains(err.Error(), want) {
		t.Fatalf("got error %v, want one naming scenario.json and %q", err, want)
	}
}

const (
	deckA = `{"key":"a","label":"A","sets":["s"]}`
	// emptyStart is the setup of a scenario without stages.
	emptyStart = `"start":{"standard":{"top":{}},"expert":{"top":{}}}`
	// stageV is a stage whose top card is 1 in Standard and 2 in Expert, as startV sets it up.
	stageV = `{"key":"v","label":"V","cards":["1","2"]}`
	startV = `"start":{"standard":{"top":{"v":{"card":"1","face":0}}},"expert":{"top":{"v":{"card":"2","face":0}}}}`
)

func TestLoadRejectsEncounterDeckNotSelfContained(t *testing.T) {
	wantScenarioError(t, `{"id":"x","villainSet":"x","decks":[{"key":"a","label":"A","sets":["s"],"encounter":true}]}`,
		"selfContained")
	if err := loadScenario(t, `{"id":"x","villainSet":"x","selfContained":true,`+
		`"decks":[{"key":"a","label":"A","sets":["s"],"encounter":true,"discard":"own"}],`+emptyStart+`}`); err != nil {
		t.Fatalf("got error %v, want none for a self-contained scenario", err)
	}
}

func TestLoadAcceptsBottomDiscardRule(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "scenarios"), 0o750); err != nil {
		t.Fatal(err)
	}
	sets := `{"daredevil_sense_deck":{"side":{"label":"Sense","topFaceUp":true,"discard":"bottom","back":"player"}}}`
	if err := os.WriteFile(filepath.Join(dir, "sets.json"), []byte(sets), 0o600); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(dir)
	if err != nil {
		t.Fatalf("got error %v, want none for a side deck discarding to its bottom", err)
	}
	if got := loaded.Sets["daredevil_sense_deck"].Side.Discard; got != pack.DiscardBottom {
		t.Errorf("got discard rule %q, want %q", got, pack.DiscardBottom)
	}
}

func TestLoadRejectsUnknownWith(t *testing.T) {
	wantScenarioError(t, `{"id":"x","villainSet":"x","piles":[`+stageV+`],"start":{`+
		`"standard":{"top":{"v":{"card":"1","face":0}}},`+
		`"expert":{"top":{"v":{"card":"2","face":0}},"inPlay":[{"card":"3","face":0,"with":"nobody"}]}}}`, `"nobody"`)
}

func TestLoadRejectsBadDecks(t *testing.T) {
	tests := []struct{ name, content, want string }{
		{"duplicate key", `{"id":"x","villainSet":"x","decks":[` + deckA + `,` + deckA + `]}`, "duplicate deck key"},
		{"empty key", `{"id":"x","villainSet":"x","decks":[{"label":"A","sets":["s"]}]}`, "no key"},
		{"empty label", `{"id":"x","villainSet":"x","decks":[{"key":"a","sets":["s"]}]}`, "no label"},
		{
			"empty deck",
			`{"id":"x","villainSet":"x","decks":[{"key":"a","label":"A"}]}`,
			"no sets, cards, modularCards or drawn",
		},
		{
			"unknown discard rule",
			`{"id":"x","villainSet":"x","decks":[{"key":"a","label":"A","sets":["s"],"discard":"victory"}]}`,
			`deck "a" has an unknown discard rule "victory"`,
		},
		{
			"discard to the bottom of an encounter deck",
			`{"id":"x","villainSet":"x","selfContained":true,"decks":[` +
				`{"key":"a","label":"A","sets":["s"],"encounter":true,"discard":"bottom"}]}`,
			`deck "a": an encounter deck cannot have the discard rule "bottom"`,
		},
		{
			"modular cards of a self-contained scenario",
			`{"id":"x","villainSet":"x","selfContained":true,"decks":[` +
				`{"key":"a","label":"A","modularCards":["1"],"discard":"none"}]}`,
			`deck "a": modularCards need a scenario that is not selfContained`,
		},
		{
			"duplicate modular card",
			`{"id":"x","villainSet":"x","decks":[{"key":"a","label":"A","modularCards":["1","2","1"]}]}`,
			`deck "a": duplicate modular card "1"`,
		},
		{
			"card listed twice",
			`{"id":"x","villainSet":"x","decks":[{"key":"a","label":"A","cards":["1","2"],"modularCards":["3","2"]}]}`,
			`deck "a" lists card "2" in both cards and modularCards`,
		},
		{
			// Without a classic encounter deck, there is no encounter discard pile to default to.
			"owner's discard without an encounter discard pile",
			`{"id":"x","villainSet":"x","selfContained":true,"decks":[` +
				`{"key":"e","label":"E","sets":["s"],"encounter":true,"discard":"none"},` + deckA + `]}`,
			`deck "a" needs a discard rule ("own", "bottom" or "none"): the scenario has no encounter discard pile`,
		},
		{
			"encounter deck without a discard rule",
			`{"id":"x","villainSet":"x","selfContained":true,"decks":[` +
				`{"key":"e","label":"E","sets":["s"],"encounter":true}]}`,
			`deck "e" needs a discard rule ("own" or "none"): the scenario has no encounter discard pile`,
		},
		{
			"stage naming no deck",
			`{"id":"x","villainSet":"x","piles":[{"key":"v","label":"V","cards":[],"deck":"b"}],"decks":[` + deckA + `]}`,
			`unknown deck "b"`,
		},
		{
			"deck named twice",
			`{"id":"x","villainSet":"x","piles":[{"key":"v","label":"V","cards":[],"deck":"a"},` +
				`{"key":"w","label":"W","cards":[],"deck":"a"}],"decks":[` + deckA + `]}`,
			`deck "a" is named by`,
		},
		{"active naming no stage", `{"id":"x","villainSet":"x","active":"nobody"}`, `unknown stage "nobody"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { wantScenarioError(t, tt.content, tt.want) })
	}
}

func TestLoadRejectsBadStarts(t *testing.T) {
	topV := `{"top":{"v":{"card":"1","face":0}}}`
	tests := []struct{ name, content, want string }{
		{
			"duplicate stage key",
			`{"id":"x","villainSet":"x","piles":[` + stageV + `,` + stageV + `],` + startV + `}`,
			`duplicate stage key "v"`,
		},
		{
			"no standard setup",
			`{"id":"x","villainSet":"x","piles":[` + stageV + `],"start":{"expert":` + topV + `}}`,
			"no standard setup",
		},
		{
			"no expert setup",
			`{"id":"x","villainSet":"x","piles":[` + stageV + `],"start":{"standard":` + topV + `}}`,
			"no expert setup",
		},
		{
			"unknown difficulty",
			`{"id":"x","villainSet":"x","piles":[` + stageV + `],` +
				`"start":{"standard":` + topV + `,"expert":` + topV + `,"heroic":` + topV + `}}`,
			`unknown difficulty "heroic"`,
		},
		{
			"stage without top card",
			`{"id":"x","villainSet":"x","piles":[` + stageV + `,{"key":"w","label":"W","cards":["3"]}],` + startV + `}`,
			`standard setup has no top card for stage "w"`,
		},
		{
			"top card of no stage",
			`{"id":"x","villainSet":"x","piles":[` + stageV + `],"start":{"standard":` + topV + `,` +
				`"expert":{"top":{"v":{"card":"2","face":0},"z":{"card":"2","face":0}}}}}`,
			`expert top card 2 names unknown stage "z"`,
		},
		{
			"top card out of its stage",
			`{"id":"x","villainSet":"x","piles":[` + stageV + `],"start":{"standard":` + topV + `,` +
				`"expert":{"top":{"v":{"card":"9","face":0}}}}}`,
			`expert top card 9 is not in stage "v"`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { wantScenarioError(t, tt.content, tt.want) })
	}
}

func TestLoadRejectsBadDeckStarts(t *testing.T) {
	// decksStart is a scenario with deck a whose Expert setup starts its decks as given.
	decksStart := func(decks string) string {
		return `{"id":"x","villainSet":"x","decks":[` + deckA + `],` +
			`"start":{"standard":{"top":{}},"expert":{"top":{},"decks":` + decks + `}}}`
	}
	tests := []struct{ name, content, want string }{
		{"unknown deck", decksStart(`{"b":{"face":1}}`), `expert setup starts unknown deck "b"`},
		{"negative face", decksStart(`{"a":{"face":-1}}`), `expert setup starts deck "a" on face -1`},
		{
			"encounter deck on another face",
			`{"id":"x","villainSet":"x","selfContained":true,` +
				`"decks":[{"key":"a","label":"A","sets":["s"],"encounter":true,"discard":"own"}],` +
				`"start":{"standard":{"top":{}},"expert":{"top":{},"decks":{"a":{"face":1}}}}}`,
			`expert setup starts encounter deck "a" on face 1`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { wantScenarioError(t, tt.content, tt.want) })
	}
}

func TestLoadRejectsShuffleOfTooFewCards(t *testing.T) {
	// Stage v of startV holds cards 1 and 2: shuffling after the first card
	// would leave card 2 in place.
	content := `{"id":"x","villainSet":"x","piles":[{"key":"v","label":"V","cards":["1","2"],"shuffle":true}],` +
		startV + `}`
	wantScenarioError(t, content, `stage "v" shuffles 2 cards, want at least 3`)
}

func TestLoadReadsShuffle(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "scenarios"), 0o750); err != nil {
		t.Fatal(err)
	}
	content := `{"id":"x","villainSet":"x","piles":[{"key":"v","label":"V","cards":["1","2","3"],"shuffle":true}],` +
		startV + `}`
	if err := os.WriteFile(filepath.Join(dir, "scenarios", "x.json"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	loaded, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}

	if !loaded.Scenarios[0].Piles[0].Shuffle {
		t.Error("stage v does not shuffle, want it shuffled")
	}
}

func TestLoadReadsShuffleStages(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "scenarios"), 0o750); err != nil {
		t.Fatal(err)
	}
	content := shuffleStages(`["w","v"]`)
	if err := os.WriteFile(filepath.Join(dir, "scenarios", "x.json"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	loaded, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}

	if got, want := loaded.Scenarios[0].ShuffleStages, []string{"w", "v"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got shuffled stages %v, want %v", got, want)
	}
}

func TestLoadRejectsBadShuffleStages(t *testing.T) {
	tests := []struct{ name, keys, want string }{
		{"no stage", `[]`, "shuffleStages lists 0 stages, want at least 2"},
		{"one stage", `["v"]`, "shuffleStages lists 1 stages, want at least 2"},
		{"unknown stage", `["v","z"]`, `shuffleStages names unknown stage "z"`},
		{"stage listed twice", `["v","w","v"]`, `shuffleStages lists stage "v" twice`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { wantScenarioError(t, shuffleStages(tt.keys), tt.want) })
	}
}

// shuffleStages is a scenario with stages v and w that shuffles the stages of
// the JSON list keys.
func shuffleStages(keys string) string {
	start := `{"top":{"v":{"card":"1","face":0},"w":{"card":"3","face":0}}}`
	return `{"id":"x","villainSet":"x","shuffleStages":` + keys + `,` +
		`"piles":[` + stageV + `,{"key":"w","label":"W","cards":["3"]}],` +
		`"start":{"standard":` + start + `,"expert":` + start + `}}`
}

func TestLoadReadsDeckStarts(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "scenarios"), 0o750); err != nil {
		t.Fatal(err)
	}
	content := `{"id":"x","villainSet":"x","decks":[` + deckA + `],` +
		`"start":{"standard":{"top":{}},"expert":{"top":{},"decks":{"a":{"face":1}}}}}`
	if err := os.WriteFile(filepath.Join(dir, "scenarios", "x.json"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	loaded, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}

	start := loaded.Scenarios[0].Start
	if got, want := start[pack.Expert].Decks["a"], (pack.DeckStart{Face: 1}); got != want {
		t.Errorf("expert start of deck a = %+v, want %+v", got, want)
	}
	if start[pack.Standard].Decks != nil {
		t.Errorf("standard deck starts = %v, want none", start[pack.Standard].Decks)
	}
}

func TestLoadReadsMainSchemes(t *testing.T) {
	dir := t.TempDir()
	scenarios := filepath.Join(dir, "scenarios")
	if err := os.Mkdir(scenarios, 0o750); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		filepath.Join(scenarios, "x.json"): `{"id":"x","villainSet":"x","mainSchemes":["a","b"],` + emptyStart + `}`,
		filepath.Join(dir, "sets.json"):    `{"a":{"mainScheme":true}}`,
	}
	for path, content := range files {
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	loaded, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := loaded.Scenarios[0].MainSchemes; !reflect.DeepEqual(got, []string{"a", "b"}) {
		t.Errorf("got main schemes %v, want [a b]", got)
	}
	if !loaded.Sets["a"].MainScheme {
		t.Errorf("got set a %+v, want a main scheme set", loaded.Sets["a"])
	}
}

func TestLoadReadsNoObligationsAndDifficultySetAside(t *testing.T) {
	dir := t.TempDir()
	scenarios := filepath.Join(dir, "scenarios")
	if err := os.Mkdir(scenarios, 0o750); err != nil {
		t.Fatal(err)
	}
	content := `{"id":"x","villainSet":"x","noObligations":true,"piles":[` + stageV + `],` +
		`"start":{"standard":{"top":{"v":{"card":"1","face":0}},"setAside":["3"]},` +
		`"expert":{"top":{"v":{"card":"2","face":0}},"setAside":["4","5"]}}}`
	if err := os.WriteFile(filepath.Join(scenarios, "x.json"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	loaded, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	def := loaded.Scenarios[0]
	if !def.NoObligations {
		t.Error("got noObligations false, want true")
	}
	if got := def.Start[pack.Standard].SetAside; !reflect.DeepEqual(got, []string{"3"}) {
		t.Errorf("got standard set-aside %v, want [3]", got)
	}
	if got := def.Start[pack.Expert].SetAside; !reflect.DeepEqual(got, []string{"4", "5"}) {
		t.Errorf("got expert set-aside %v, want [4 5]", got)
	}
}

// TestLoadAcceptsModularCards checks a deck of modular cards alone, which
// discards to its bottom.
func TestLoadAcceptsModularCards(t *testing.T) {
	if err := loadScenario(t, `{"id":"x","villainSet":"x","decks":[`+
		`{"key":"a","label":"A","modularCards":["1","2"],"discard":"bottom"}],`+emptyStart+`}`); err != nil {
		t.Errorf("got error %v, want none", err)
	}
}

func TestLoadReadsDrawnCards(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "scenarios"), 0o750); err != nil {
		t.Fatal(err)
	}
	content := drawnCards(`{"from":"s","oneOf":[["1","2"],["3","4"]]}`)
	if err := os.WriteFile(filepath.Join(dir, "scenarios", "x.json"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	loaded, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}

	want := &pack.DrawnCards{From: "s", OneOf: [][]string{{"1", "2"}, {"3", "4"}}}
	if got := loaded.Scenarios[0].Decks[0].Drawn; !reflect.DeepEqual(got, want) {
		t.Errorf("got drawn cards %+v, want %+v", got, want)
	}
}

func TestLoadRejectsBadDrawnCards(t *testing.T) {
	const encounterDecks = `{"id":"x","villainSet":"x","selfContained":true,` + emptyStart + `,"decks":[`
	tests := []struct{ name, content, want string }{
		{
			"unknown deck", drawnCards(`{"from":"z","oneOf":[["1","2"]]}`),
			`deck "a" draws cards from unknown deck "z"`,
		},
		{
			"the deck itself", drawnCards(`{"from":"a","oneOf":[["1","2"]]}`),
			`deck "a" draws cards from deck "a", which draws cards too`,
		},
		{"no group", drawnCards(`{"from":"s","oneOf":[]}`), `deck "a" draws cards from no group`},
		{
			"group of one card", drawnCards(`{"from":"s","oneOf":[["1","2"],["3"]]}`),
			`deck "a" draws from a group of 1 cards, want at least 2`,
		},
		{
			"card the other deck does not list", drawnCards(`{"from":"s","oneOf":[["1","9"]]}`),
			`deck "a" draws card "9", which deck "s" does not list`,
		},
		{"card twice in a group", drawnCards(`{"from":"s","oneOf":[["1","1"]]}`), `card "1" is drawn twice`},
		{"card in two groups", drawnCards(`{"from":"s","oneOf":[["1","2"],["3","2"]]}`), `card "2" is drawn twice`},
		{
			"to an encounter deck",
			encounterDecks + `{"key":"s","label":"S","cards":["1","2"],"discard":"none"},` +
				`{"key":"a","label":"A","encounter":true,"discard":"own","drawn":{"from":"s","oneOf":[["1","2"]]}}]}`,
			`deck "a": an encounter deck cannot draw cards`,
		},
		{
			"to an ordered deck",
			`{"id":"x","villainSet":"x",` + emptyStart + `,"decks":[{"key":"s","label":"S","cards":["1","2"]},` +
				`{"key":"a","label":"A","ordered":true,"drawn":{"from":"s","oneOf":[["1","2"]]}}]}`,
			`deck "a": an ordered deck cannot draw cards`,
		},
		{
			"from an encounter deck",
			encounterDecks + `{"key":"s","label":"S","cards":["1","2"],"encounter":true,"discard":"own"},` +
				`{"key":"a","label":"A","discard":"none","drawn":{"from":"s","oneOf":[["1","2"]]}}]}`,
			`deck "a" draws cards from encounter deck "s"`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { wantScenarioError(t, tt.content, tt.want) })
	}
}

// drawnCards is a scenario with deck s of cards 1 to 4 and, listed before it,
// deck a, which only holds the cards the JSON object drawn describes.
func drawnCards(drawn string) string {
	return `{"id":"x","villainSet":"x",` + emptyStart + `,"decks":[` +
		`{"key":"a","label":"A","drawn":` + drawn + `},{"key":"s","label":"S","cards":["1","2","3","4"]}]}`
}

func TestLoadReadsModularsAside(t *testing.T) {
	dir := t.TempDir()
	scenarios := filepath.Join(dir, "scenarios")
	if err := os.Mkdir(scenarios, 0o750); err != nil {
		t.Fatal(err)
	}
	content := `{"id":"x","villainSet":"x","modularsAside":true,"piles":[` + stageV + `],` + startV + `}`
	if err := os.WriteFile(filepath.Join(scenarios, "x.json"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	loaded, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if def := loaded.Scenarios[0]; !def.ModularsAside || def.NoObligations || def.SelfContained {
		t.Errorf("got scenario %+v, want modularsAside alone set", def)
	}
}

func TestLoadRejectsModularsAsideSelfContained(t *testing.T) {
	wantScenarioError(t, `{"id":"x","villainSet":"x","selfContained":true,"modularsAside":true,`+
		`"piles":[`+stageV+`],`+startV+`}`, "modularsAside needs a scenario that is not selfContained")
}

func TestLoadRejectsBadMainSchemes(t *testing.T) {
	tests := []struct{ name, content, want string }{
		{
			"duplicate main scheme set",
			`{"id":"x","villainSet":"x","mainSchemes":["a","b","a"],` + emptyStart + `}`,
			`duplicate main scheme set "a"`,
		},
		{
			"self-contained scenario",
			`{"id":"x","villainSet":"x","selfContained":true,"mainSchemes":["a"],` + emptyStart + `}`,
			"main scheme sets need a scenario that is not selfContained",
		},
		{
			"stage under the main scheme stage key",
			`{"id":"x","villainSet":"x","mainSchemes":["a"],` +
				`"piles":[{"key":"scheme","label":"S","cards":["1","2"]}],` +
				`"start":{"standard":{"top":{"scheme":{"card":"1","face":0}}},` +
				`"expert":{"top":{"scheme":{"card":"2","face":0}}}}}`,
			`main scheme sets need a scenario without a stage "scheme"`,
		},
		{
			"recommended sets",
			`{"id":"x","villainSet":"x","mainSchemes":["a"],"recommended":["b"],` + emptyStart + `}`,
			"recommended sets need a scenario without main scheme sets",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { wantScenarioError(t, tt.content, tt.want) })
	}
}

func TestLoadRejectsBadAreas(t *testing.T) {
	collection := `{"key":"collection","label":"The Collection"}`
	tests := []struct{ name, content, want string }{
		{"empty key", `{"id":"x","villainSet":"x","areas":[{"label":"A"}],` + emptyStart + `}`, "area has no key"},
		{"empty label", `{"id":"x","villainSet":"x","areas":[{"key":"a"}],` + emptyStart + `}`, `area "a" has no label`},
		{
			"duplicate key",
			`{"id":"x","villainSet":"x","areas":[` + collection + `,{"key":"collection","label":"B"}],` +
				emptyStart + `}`,
			`duplicate area key "collection"`,
		},
		{
			"duplicate label",
			`{"id":"x","villainSet":"x","areas":[` + collection + `,{"key":"b","label":"The Collection"}],` +
				emptyStart + `}`,
			`duplicate area label "The Collection"`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { wantScenarioError(t, tt.content, tt.want) })
	}
	if err := loadScenario(t, `{"id":"x","villainSet":"x","areas":[`+collection+`],`+emptyStart+`}`); err != nil {
		t.Fatalf("got error %v, want none for a scenario with an area", err)
	}
}

func TestLoadRejectsBadSets(t *testing.T) {
	tests := []struct{ name, content, want string }{
		{
			"duplicate encounter set",
			`{"id":"x","villainSet":"x","sets":["a","b","a"],` + emptyStart + `}`,
			`duplicate encounter set "a"`,
		},
		{
			"villain set",
			`{"id":"x","villainSet":"x","sets":["x"],` + emptyStart + `}`,
			`encounter set "x" is the villain set`,
		},
		{
			"scenario with an encounter deck",
			`{"id":"x","villainSet":"x","selfContained":true,"sets":["a"],` +
				`"decks":[{"key":"a","label":"A","sets":["s"],"encounter":true,"discard":"own"}],` + emptyStart + `}`,
			"encounter sets need a scenario without an encounter deck",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { wantScenarioError(t, tt.content, tt.want) })
	}
	if err := loadScenario(t, `{"id":"x","villainSet":"x","sets":["a"],`+emptyStart+`}`); err != nil {
		t.Fatalf("got error %v, want none for a scenario with an encounter set", err)
	}
}

func TestLoadReadsSetsAside(t *testing.T) {
	dir := t.TempDir()
	scenarios := filepath.Join(dir, "scenarios")
	if err := os.Mkdir(scenarios, 0o750); err != nil {
		t.Fatal(err)
	}
	content := `{"id":"x","villainSet":"x","sets":["a"],"setsAside":["b","c"],` + emptyStart + `}`
	if err := os.WriteFile(filepath.Join(scenarios, "x.json"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	loaded, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	def := loaded.Scenarios[0]
	if !reflect.DeepEqual(def.Sets, []string{"a"}) || !reflect.DeepEqual(def.SetsAside, []string{"b", "c"}) {
		t.Errorf("got sets %v, sets aside %v; want [a] and [b c]", def.Sets, def.SetsAside)
	}
}

func TestLoadRejectsBadSetsAside(t *testing.T) {
	tests := []struct{ name, content, want string }{
		{
			"duplicate set",
			`{"id":"x","villainSet":"x","setsAside":["a","b","a"],` + emptyStart + `}`,
			`duplicate set-aside set "a"`,
		},
		{
			"villain set",
			`{"id":"x","villainSet":"x","setsAside":["x"],` + emptyStart + `}`,
			`set-aside set "x" is the villain set`,
		},
		{
			"required set",
			`{"id":"x","villainSet":"x","sets":["a","b"],"setsAside":["b"],` + emptyStart + `}`,
			`set "b" is in both sets and setsAside`,
		},
		{
			"set of a scenario deck",
			`{"id":"x","villainSet":"x","setsAside":["a","b"],` +
				`"decks":[{"key":"d","label":"D","sets":["b"],"discard":"own"}],` + emptyStart + `}`,
			`set "b" is in both deck "d" and setsAside`,
		},
		{
			"self-contained scenario",
			`{"id":"x","villainSet":"x","selfContained":true,"setsAside":["a"],` + emptyStart + `}`,
			"setsAside needs a scenario that is not selfContained",
		},
		{
			"scenario with an encounter deck",
			`{"id":"x","villainSet":"x","selfContained":true,"setsAside":["a"],` +
				`"decks":[{"key":"a","label":"A","sets":["s"],"encounter":true,"discard":"own"}],` + emptyStart + `}`,
			"setsAside needs a scenario that is not selfContained",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { wantScenarioError(t, tt.content, tt.want) })
	}
}

func TestLoadReadsRecommended(t *testing.T) {
	dir := t.TempDir()
	scenarios := filepath.Join(dir, "scenarios")
	if err := os.Mkdir(scenarios, 0o750); err != nil {
		t.Fatal(err)
	}
	content := `{"id":"x","villainSet":"x","recommended":["ninja_swarm"],` + emptyStart + `}`
	if err := os.WriteFile(filepath.Join(scenarios, "x.json"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	loaded, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := loaded.Scenarios[0].Recommended; !reflect.DeepEqual(got, []string{"ninja_swarm"}) {
		t.Errorf("got recommended sets %v, want [ninja_swarm]", got)
	}
}

func TestLoadRejectsDuplicateRecommended(t *testing.T) {
	wantScenarioError(t, `{"id":"x","villainSet":"x","recommended":["a","b","a"],`+emptyStart+`}`,
		`duplicate recommended set "a"`)
}

// TestLoadRepositoryData loads the repository's own curated files, so that a
// mistake in them fails the tests and not only make packs.
func TestLoadRepositoryData(t *testing.T) {
	if _, err := Load(filepath.Join("..", "..", "..", "packs", "curated")); err != nil {
		t.Fatal(err)
	}
}
