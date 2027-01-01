package packs_test

import (
	"cmp"
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode"

	"github.com/alexandreroman/intothefray/internal/game"
	"github.com/alexandreroman/intothefray/internal/pack"
	"github.com/alexandreroman/intothefray/internal/packgen/cdn"
	"github.com/alexandreroman/intothefray/packs"
	"github.com/alexandreroman/intothefray/packs/packstest"
)

func TestEmbeddedCoreSet(t *testing.T) {
	catalog := packstest.Catalog(t)

	t.Run("rhino scenario", func(t *testing.T) {
		rhino, ok := catalog.Scenario("rhino")
		if !ok {
			t.Fatal("scenario rhino not found")
		}
		want := pack.FaceRef{Card: "01095", Face: 0}
		if got := rhino.Start[pack.Expert].Top["villain"]; got != want {
			t.Errorf("expert villain = %+v, want %+v", got, want)
		}
		if !slices.Contains(rhino.Recommended, "bomb_scare") {
			t.Errorf("Recommended = %v, want bomb_scare", rhino.Recommended)
		}
	})

	t.Run("main scheme back face", func(t *testing.T) {
		card, face, err := catalog.Card("01097b")
		if err != nil {
			t.Fatalf("Card(01097b) error = %v", err)
		}
		if face != 1 {
			t.Errorf("face = %d, want 1", face)
		}
		threat := card.Faces[face].StartingThreat
		if threat == nil || *threat != (pack.Threat{}) {
			t.Errorf("StartingThreat = %v, want {0 false}", threat)
		}
	})

	t.Run("curated face sizes", func(t *testing.T) {
		tests := []struct {
			code string
			want pack.Size
		}{
			{"12001c", pack.SizeDoubleStd},
			{"13001c", pack.SizeDoubleStd},
			{"42001c", pack.SizeDoubleLand},
		}
		for _, tt := range tests {
			card, face, err := catalog.Card(tt.code)
			if err != nil {
				t.Fatalf("Card(%s) error = %v", tt.code, err)
			}
			if face != 2 {
				t.Errorf("Card(%s) face = %d, want 2", tt.code, face)
			}
			if got := card.Faces[2].Size; got != tt.want {
				t.Errorf("Card(%s) size = %q, want %q", tt.code, got, tt.want)
			}
		}
	})

	t.Run("swapped Cerebro images", func(t *testing.T) {
		// Cerebro labels Storm's faces the wrong way round, so sources.json takes the hero image from 36001B and the
		// alter ego image from 36001A; the packs then show the manifest image of each face.
		manifest, err := cdn.LoadManifest("images/manifest.json")
		if err != nil {
			t.Fatal(err)
		}
		sources := loadImageSources(t)
		card, _, err := catalog.Card("36001")
		if err != nil {
			t.Fatalf("Card(36001) error = %v", err)
		}
		tests := []struct {
			face     int
			faceType string
			code     string
			cerebro  string
		}{
			{0, "hero", "36001a", "/36001B.jpg"},
			{1, "alter_ego", "36001b", "/36001A.jpg"},
		}
		for _, tt := range tests {
			if got := sources[tt.code].Cerebro; !strings.HasSuffix(got, tt.cerebro) {
				t.Errorf("sources.json Cerebro image of %s = %q, want one ending in %s", tt.code, got, tt.cerebro)
			}
			want, ok := manifest.Image(tt.code, "en")
			if !ok {
				t.Fatalf("manifest has no en image of %s", tt.code)
			}
			face := card.Faces[tt.face]
			if face.Type != tt.faceType || len(face.Images) == 0 || face.Images[0] != want {
				t.Errorf("Storm face %d = %s with images %v, want %s with first image %s",
					tt.face, face.Type, face.Images, tt.faceType, want)
			}
		}
	})

	t.Run("lettered codes that are distinct cards", func(t *testing.T) {
		tests := []struct {
			code         string
			wantQuantity int
		}{
			{"01043a", 1},
			{"01043d", 2},
		}
		for _, tt := range tests {
			card, face, err := catalog.Card(tt.code)
			if err != nil {
				t.Fatalf("Card(%s) error = %v", tt.code, err)
			}
			if card.Code != tt.code || face != 0 || len(card.Faces) != 1 || card.Quantity != tt.wantQuantity {
				t.Errorf("Card(%s) = code %s, face %d, %d faces, quantity %d; want a single-face card of quantity %d",
					tt.code, card.Code, face, len(card.Faces), card.Quantity, tt.wantQuantity)
			}
		}
	})

	t.Run("hero obligation", func(t *testing.T) {
		hero, ok := catalog.HeroByIdentity("01001a")
		if !ok {
			t.Fatal("hero 01001a not found")
		}
		if hero.Obligation != "01165" {
			t.Errorf("Obligation = %q, want 01165", hero.Obligation)
		}
	})

	t.Run("index", func(t *testing.T) {
		scenarios := catalog.Index().Scenarios
		if len(scenarios) <= 40 {
			t.Errorf("scenario refs = %d, want more than 40", len(scenarios))
		}
		supported := 0
		for _, ref := range scenarios {
			if ref.Supported {
				supported++
			}
		}
		if supported != 62 {
			t.Errorf("supported scenarios = %d, want 62", supported)
		}
	})
}

// TestEmbeddedFearNoEvil checks the pack that marvelcdb lists only partly and
// mc4db completes.
func TestEmbeddedFearNoEvil(t *testing.T) {
	catalog := packstest.Catalog(t)

	t.Run("kingpin scenario", func(t *testing.T) {
		ref := scenarioRef(t, catalog, "kingpin")
		if !ref.Supported || ref.Pack != "fne" {
			t.Errorf("kingpin ref = supported %t in pack %q, want supported in pack fne", ref.Supported, ref.Pack)
		}
	})

	t.Run("villain and main scheme", func(t *testing.T) {
		tests := []struct {
			code      string
			wantFaces int
		}{
			{"60159", 2},
			{"60161", 2},
		}
		for _, tt := range tests {
			card, _, err := catalog.Card(tt.code)
			if err != nil {
				t.Fatalf("Card(%s) error = %v", tt.code, err)
			}
			if len(card.Faces) != tt.wantFaces {
				t.Errorf("Card(%s) faces = %d, want %d", tt.code, len(card.Faces), tt.wantFaces)
			}
		}
	})

	t.Run("underling set", func(t *testing.T) {
		set, ok := catalog.Set("bullseye")
		if !ok {
			t.Fatal("set bullseye not found")
		}
		if set.Kind != "underling" {
			t.Errorf("bullseye kind = %q, want underling", set.Kind)
		}
	})

	mainSchemes := []string{
		"art_museum_heist", "the_getaway", "protection_racket", "stop_the_presses", "the_raft_breakout",
	}

	t.Run("underling scenarios", func(t *testing.T) {
		tests := []struct {
			id       string
			villain  pack.FaceRef
			inPlay   []pack.FaceRef
			setAside []string
		}{
			// Adamantium-Laced Spine waits aside.
			{id: "bullseye", villain: pack.FaceRef{Card: "60065", Face: 0}, setAside: []string{"60068"}},
			{id: "electro", villain: pack.FaceRef{Card: "60076", Face: 0}},
			{id: "hammerhead", villain: pack.FaceRef{Card: "60086", Face: 0}},
			{id: "purple_man", villain: pack.FaceRef{Card: "60097", Face: 0}},
			{
				id:      "typhoid_mary",
				villain: pack.FaceRef{Card: "60110", Face: 0},
				inPlay:  []pack.FaceRef{{Card: "60112", Face: 0}, {Card: "60113", Face: 0}},
			},
		}
		for _, tt := range tests {
			ref := scenarioRef(t, catalog, tt.id)
			if !ref.Supported || ref.Pack != "fne" || len(ref.Recommended) != 0 ||
				!slices.Equal(ref.MainSchemes, mainSchemes) {
				t.Errorf("%s ref = %+v, want supported in pack fne, no recommended set, main schemes %v",
					tt.id, ref, mainSchemes)
			}
			scenario, ok := catalog.Scenario(tt.id)
			if !ok {
				t.Errorf("scenario %s not found", tt.id)
				continue
			}
			for _, difficulty := range []pack.Difficulty{pack.Standard, pack.Expert} {
				start := scenario.Start[difficulty]
				if got := start.Top["villain"]; got != tt.villain {
					t.Errorf("%s %s villain = %+v, want %+v", tt.id, difficulty, got, tt.villain)
				}
				if !slices.Equal(start.InPlay, tt.inPlay) {
					t.Errorf("%s %s in play = %v, want %v", tt.id, difficulty, start.InPlay, tt.inPlay)
				}
			}
			if !slices.Equal(scenario.SetAside, tt.setAside) {
				t.Errorf("%s set aside = %v, want %v", tt.id, scenario.SetAside, tt.setAside)
			}
		}
	})

	t.Run("main scheme sets", func(t *testing.T) {
		recommended := map[string][]string{
			"art_museum_heist":  {"cops", "the_owl"},
			"the_getaway":       {"cops", "drive"},
			"protection_racket": {"disasters", "tracksuit_mafia"},
			"stop_the_presses":  {"tombstone", "tracksuit_mafia"},
			"the_raft_breakout": {"the_owl", "tombstone"},
		}
		for _, code := range mainSchemes {
			if slices.ContainsFunc(catalog.Index().Scenarios, func(ref pack.ScenarioRef) bool { return ref.ID == code }) {
				t.Errorf("main scheme set %s is listed as a scenario", code)
			}
			index := slices.IndexFunc(catalog.Index().Sets, func(ref pack.SetRef) bool { return ref.Code == code })
			if index < 0 {
				t.Errorf("main scheme set %s is not in the index", code)
				continue
			}
			ref := catalog.Index().Sets[index]
			if ref.Kind != "main_scheme" || !slices.Equal(ref.Recommended, recommended[code]) {
				t.Errorf("set ref %s = %+v, want kind main_scheme, recommended %v", code, ref, recommended[code])
			}
		}

		// The cards a 1A Setup text names explicitly start in play: the Daily
		// Bugle environment, The Getaway's Out Front attachment (the face of
		// 60129 that is not Alongside) and The Raft Breakout's Master Key.
		// Art Museum Heist's Art attachment is picked at random, so players
		// take it by hand from the set-aside ones.
		inPlay := map[string][]pack.FaceRef{
			"art_museum_heist":  nil,
			"the_getaway":       {{Card: "60129", Face: 0}},
			"protection_racket": nil,
			"stop_the_presses":  {{Card: "60152", Face: 0}},
			"the_raft_breakout": {{Card: "60143", Face: 0}},
		}
		// The Art attachments and the Daily Bugle supports wait aside.
		setAside := map[string][]string{
			"art_museum_heist": {"60122", "60123", "60124", "60125"},
			"stop_the_presses": {"60153", "60154", "60155", "60156"},
		}
		for _, code := range mainSchemes {
			set, _ := catalog.Set(code)
			for _, difficulty := range []pack.Difficulty{pack.Standard, pack.Expert} {
				if got := set.InPlay[difficulty]; !slices.Equal(got, inPlay[code]) {
					t.Errorf("%s %s in play = %v, want %v", code, difficulty, got, inPlay[code])
				}
			}
			if !slices.Equal(set.SetAside, setAside[code]) {
				t.Errorf("%s set aside = %v, want %v", code, set.SetAside, setAside[code])
			}
		}
	})
}

// TestEmbeddedGreenGoblin checks the two scenarios of The Green Goblin.
func TestEmbeddedGreenGoblin(t *testing.T) {
	catalog := packstest.Catalog(t)

	t.Run("scenario refs", func(t *testing.T) {
		for _, id := range []string{"risky_business", "mutagen_formula"} {
			ref := scenarioRef(t, catalog, id)
			if !ref.Supported || ref.Pack != "gob" {
				t.Errorf("%s ref = supported %t in pack %q, want supported in pack gob", id, ref.Supported, ref.Pack)
			}
		}
	})

	t.Run("starts", func(t *testing.T) {
		tests := []struct {
			scenario    string
			difficulty  pack.Difficulty
			wantVillain pack.FaceRef
			wantScheme  pack.FaceRef
			wantInPlay  []pack.FaceRef
		}{
			{
				scenario:    "risky_business",
				difficulty:  pack.Standard,
				wantVillain: pack.FaceRef{Card: "02001", Face: 0},
				wantScheme:  pack.FaceRef{Card: "02004", Face: 0},
				wantInPlay:  []pack.FaceRef{{Card: "02006", Face: 0}},
			},
			{
				scenario:    "risky_business",
				difficulty:  pack.Expert,
				wantVillain: pack.FaceRef{Card: "02002", Face: 0},
				wantScheme:  pack.FaceRef{Card: "02004", Face: 0},
				wantInPlay:  []pack.FaceRef{{Card: "02006", Face: 0}},
			},
			{
				scenario:    "mutagen_formula",
				difficulty:  pack.Standard,
				wantVillain: pack.FaceRef{Card: "02014", Face: 0},
				wantScheme:  pack.FaceRef{Card: "02017", Face: 0},
			},
			{
				scenario:    "mutagen_formula",
				difficulty:  pack.Expert,
				wantVillain: pack.FaceRef{Card: "02015", Face: 0},
				wantScheme:  pack.FaceRef{Card: "02017", Face: 0},
			},
		}
		for _, tt := range tests {
			scenario, ok := catalog.Scenario(tt.scenario)
			if !ok {
				t.Errorf("scenario %s not found", tt.scenario)
				continue
			}
			start := scenario.Start[tt.difficulty]
			if got := start.Top["villain"]; got != tt.wantVillain {
				t.Errorf("%s %s villain = %+v, want %+v", tt.scenario, tt.difficulty, got, tt.wantVillain)
			}
			if got := start.Top["scheme"]; got != tt.wantScheme {
				t.Errorf("%s %s scheme = %+v, want %+v", tt.scenario, tt.difficulty, got, tt.wantScheme)
			}
			if !slices.Equal(start.InPlay, tt.wantInPlay) {
				t.Errorf("%s %s in play = %v, want %v", tt.scenario, tt.difficulty, start.InPlay, tt.wantInPlay)
			}
		}
	})
}

func TestEmbeddedWreckingCrew(t *testing.T) {
	cat := packstest.Catalog(t)

	t.Run("index", func(t *testing.T) {
		found := false
		for _, ref := range cat.Index().Scenarios {
			switch ref.ID {
			case "wrecker", "thunderball", "piledriver", "bulldozer":
				t.Errorf("scenario entry %s should be merged into wrecking_crew", ref.ID)
			case "wrecking_crew":
				found = true
				if !ref.Supported || !ref.SelfContained || !strings.Contains(ref.Image, "/cards/en/07002.") {
					t.Errorf("wrecking_crew ref = %+v, want supported, self-contained, image 07002", ref)
				}
			}
		}
		if !found {
			t.Error("scenario ref wrecking_crew not found")
		}
	})

	tests := []struct {
		difficulty pack.Difficulty
		villains   []string
	}{
		{pack.Standard, []string{"07002", "07017", "07032", "07046"}},
		{pack.Expert, []string{"07003", "07018", "07033", "07047"}},
	}
	keys := []string{"wrecker", "thunderball", "piledriver", "bulldozer"}
	sideSchemes := []string{"07004", "07019", "07034", "07048"}
	for _, tt := range tests {
		t.Run(string(tt.difficulty), func(t *testing.T) {
			cfg := game.LobbyConfig{Scenario: "wrecking_crew", Difficulty: tt.difficulty, Modulars: []string{}}
			g := startEmbeddedGame(t, cat, cfg, "01001a", "01010a")
			table := g.Table
			if _, ok := table.Piles["enc"]; ok {
				t.Error("classic enc pile exists")
			}
			for i, key := range keys {
				deck, disc := table.Piles["enc:"+key], table.Piles["encd:"+key]
				if deck == nil || disc == nil {
					t.Fatalf("missing piles enc:%s / encd:%s", key, key)
				}
				if len(deck.Cards) != 15 {
					t.Errorf("%s deck has %d cards, want 15", key, len(deck.Cards))
				}
				for _, id := range deck.Cards {
					if code := table.Cards[id].Code; code == "01165" || code == "01175" {
						t.Errorf("%s deck holds an obligation %s", key, code)
					}
				}
				// Players place the starting threat by hand.
				found := false
				for _, c := range table.Cards {
					if c.Code == sideSchemes[i] {
						found = true
						if c.Zone != game.ZoneTable {
							t.Errorf("%s not in play", c.Code)
						}
						if len(c.Tokens) != 0 {
							t.Errorf("%s tokens = %v, want none", c.Code, c.Tokens)
						}
					}
				}
				if !found {
					t.Errorf("side scheme %s not found", sideSchemes[i])
				}
			}
			for i, key := range keys {
				stage := slices.IndexFunc(table.Stages, func(s *game.Stage) bool { return s.Key == key })
				if stage < 0 {
					t.Fatalf("no stage %s", key)
				}
				if got := table.Cards[table.Stages[stage].Current].Code; got != tt.villains[i] {
					t.Errorf("stage %s shows %s, want %s", key, got, tt.villains[i])
				}
			}
			var scheme *game.Card
			for _, c := range table.Cards {
				if c.Code == "07001" {
					scheme = c
				}
			}
			if scheme == nil || scheme.Face != 0 {
				t.Errorf("Breakout = %+v, want face 0", scheme)
			}
			if table.Active == nil {
				t.Error("no active counter")
			}
			for _, c := range table.Cards {
				card, _, err := cat.Card(c.Code)
				if err != nil {
					continue
				}
				for _, face := range card.Faces {
					if face.Type == "obligation" {
						t.Errorf("obligation %s on the table", c.Code)
					}
				}
			}
			for seat := range 2 {
				if aside := table.Piles["aside:"+string(game.PlayerArea(seat))]; aside != nil && len(aside.Cards) > 0 {
					t.Errorf("seat %d set-aside pile holds %d cards, want none", seat, len(aside.Cards))
				}
			}

			// A side scheme returns to the deck of its villain.
			var side *game.Card
			for _, c := range table.Cards {
				if c.Code == "07004" {
					side = c
				}
			}
			if side == nil {
				t.Fatal("no side scheme 07004")
			}
			if err := g.Do("h", -1, game.Action{Kind: game.ActDiscard, Card: side.ID}, cat, time.Unix(1, 0)); err != nil {
				t.Fatalf("discard 07004 = %v", err)
			}
			if got := table.Piles["encd:wrecker"].Cards; !slices.Contains(got, side.ID) {
				t.Errorf("encd:wrecker = %v, want 07004 (%s)", got, side.ID)
			}
		})
	}
}

// TestEmbeddedRiseOfRedSkull checks the five scenarios of The Rise of Red
// Skull: their scenario decks, set-aside and in-play cards, and the sets the
// pack keeps out of the lobby or trims.
func TestEmbeddedRiseOfRedSkull(t *testing.T) {
	cat := packstest.Catalog(t)

	t.Run("index", func(t *testing.T) {
		for _, id := range []string{"crossbones", "absorbing_man", "taskmaster", "zola", "red_skull"} {
			if ref := scenarioRef(t, cat, id); !ref.Supported || ref.SelfContained || ref.Pack != "trors" {
				t.Errorf("%s ref = %+v, want supported, not self-contained, in pack trors", id, ref)
			}
		}
		for _, code := range []string{"hydra_camp", "expcamp", "exper_weapon"} {
			if set, ok := cat.Set(code); !ok || !set.Unlisted {
				t.Errorf("set %s = %+v, want unlisted", code, set)
			}
		}
		if set, _ := cat.Set("taskmaster"); slices.Contains(set.Cards, "10098") {
			t.Errorf("set taskmaster lists the player-side Shang-Chi 10098: %v", set.Cards)
		}
	})

	tests := []struct {
		scenario string
		// deck is the scenario deck and the cards it holds, out of the
		// encounter deck.
		deck      string
		deckCards []string
		// discard is the pile the deck's cards are discarded to.
		discard  string
		inPlay   []string
		setAside []string
		// encounterSets are the sets the scenario requires, every copy of
		// whose cards lies in the classic encounter deck.
		encounterSets []string
	}{
		{
			scenario:  "crossbones",
			deck:      "sdeck:weapons",
			deckCards: []string{"04072", "04073", "04074", "04075"},
			discard:   game.PileEncounterDiscard,
		},
		{
			scenario:  "red_skull",
			deck:      "sdeck:side_schemes",
			deckCards: []string{"04140", "04141", "04142", "04143", "04144"},
			discard:   "sdisc:side_schemes",
			inPlay:    []string{"04139"},
			setAside:  []string{"04130"},
		},
		{
			scenario:      "taskmaster",
			setAside:      []string{"04097", "04098", "04099", "04100"},
			encounterSets: []string{"hydra_patrol"},
		},
	}
	for _, tt := range tests {
		for _, difficulty := range []pack.Difficulty{pack.Standard, pack.Expert} {
			t.Run(tt.scenario+"/"+string(difficulty), func(t *testing.T) {
				cfg := game.LobbyConfig{Scenario: tt.scenario, Difficulty: difficulty, Modulars: []string{}}
				table := startEmbeddedGame(t, cat, cfg, "01001a").Table

				if tt.deck != "" {
					deck := table.Piles[tt.deck]
					if deck == nil {
						t.Fatalf("no pile %s", tt.deck)
					}
					codes := pileCodes(table, deck.Cards)
					if !slices.Equal(codes, tt.deckCards) {
						t.Errorf("%s holds %v, want %v", tt.deck, codes, tt.deckCards)
					}
					if deck.Discard != tt.discard || table.Piles[tt.discard] == nil {
						t.Errorf("%s discards to %q, want the existing pile %s", tt.deck, deck.Discard, tt.discard)
					}
				}
				// Each card lies in one place only: a deck card is out of
				// the encounter deck.
				want := map[string][]string{}
				for _, code := range tt.deckCards {
					want[code] = []string{tt.deck}
				}
				for _, code := range tt.inPlay {
					want[code] = []string{"table"}
				}
				for _, code := range tt.setAside {
					want[code] = []string{game.PileScenarioAside}
				}
				maps.Copy(want, encounterPlaces(t, cat, tt.encounterSets))
				for code, places := range want {
					if got := placesOf(table, code); !slices.Equal(got, places) {
						t.Errorf("copies of %s lie in %v, want %v", code, got, places)
					}
				}
				// Players place the starting threat by hand.
				for _, c := range table.Cards {
					if slices.Contains(tt.inPlay, c.Code) && len(c.Tokens) != 0 {
						t.Errorf("%s tokens = %v, want none", c.Code, c.Tokens)
					}
				}
			})
		}
	}

	// With the sets a lobby would bring, every card of the encounter sets and
	// of the scenario decks' sets exists exactly as many times as printed,
	// and the player-side Shang-Chi the Taskmaster set excludes nowhere.
	for _, id := range []string{"crossbones", "absorbing_man", "taskmaster", "zola", "red_skull"} {
		for _, difficulty := range []pack.Difficulty{pack.Standard, pack.Expert} {
			t.Run(id+"/"+string(difficulty)+"/copies", func(t *testing.T) {
				table := checkLobbyCopies(t, cat, id, difficulty)
				if got := placesOf(table, "10098"); len(got) != 0 {
					t.Errorf("10098 lies in %v, want nowhere", got)
				}
			})
		}
	}
}

// TestEmbeddedOnceAndFutureKang checks the Kang scenario of The Once and
// Future Kang: Kang I and the main schemes of stages 1, 2 and 4 on their
// stages, the four stage 3 schemes in a deck of their own laid out with the
// main scheme, the four Kang's Dominion and the Kang II and III versions of the
// difficulty set aside, those of the other difficulty out of the game, and no
// hero obligation, the nemesis sets still set aside.
func TestEmbeddedOnceAndFutureKang(t *testing.T) {
	cat := packstest.Catalog(t)

	const (
		stage3Deck    = "sdeck:stage3"
		kangsDominion = "11023"
	)
	stage3 := []string{"11009", "11010", "11011", "11012"}
	stages := []pack.Pile{
		{Key: "villain", Label: "Villain", Cards: []string{"11001", "11034"}},
		{Key: "scheme", Label: "Main scheme", Cards: []string{"11007", "11008", "11013"}, Deck: "stage3"},
	}
	standardLater := []string{"11002", "11003", "11004", "11005", "11006"}
	expertLater := []string{"11035", "11036", "11037", "11038", "11039"}
	allKangs := slices.Concat([]string{"11001", "11034"}, standardLater, expertLater)

	tests := []struct {
		difficulty pack.Difficulty
		// first is the Kang I the villain stage starts on.
		first string
		// later are the Kang II and III versions set aside, outOfGame those of
		// the other difficulty.
		later     []string
		outOfGame []string
	}{
		{pack.Standard, "11001", standardLater, expertLater},
		{pack.Expert, "11034", expertLater, standardLater},
	}

	t.Run("index", func(t *testing.T) {
		ref := scenarioRef(t, cat, "kang")
		if !ref.Supported || ref.SelfContained || ref.Pack != "toafk" || !slices.Equal(ref.Sets, []string{"exp_kang"}) ||
			!slices.Equal(ref.Recommended, []string{"temporal"}) {
			t.Errorf("kang ref = %+v, want supported, not self-contained, in pack toafk, with sets [exp_kang] "+
				"and Temporal recommended", ref)
		}
		// Expert Kang holds villains: the lobby does not offer it as a
		// modular set.
		if set, ok := cat.Set("exp_kang"); !ok || !set.Unlisted {
			t.Errorf("set exp_kang = %+v, want unlisted", set)
		}
		if slices.ContainsFunc(cat.Index().Sets, func(ref pack.SetRef) bool { return ref.Code == "exp_kang" }) {
			t.Error("the index offers exp_kang")
		}
	})

	t.Run("starts", func(t *testing.T) {
		scenario, ok := cat.Scenario("kang")
		if !ok {
			t.Fatal("scenario kang not found")
		}
		if !slices.EqualFunc(scenario.Piles, stages, samePile) {
			t.Errorf("stages = %+v, want %+v", scenario.Piles, stages)
		}
		if !scenario.NoObligations || scenario.SelfContained {
			t.Errorf("noObligations = %v, selfContained = %v, want no obligations and not self-contained",
				scenario.NoObligations, scenario.SelfContained)
		}
		wantDecks := []pack.ScenarioDeck{
			{Key: "stage3", Label: "Stage 3 schemes", Cards: stage3, Discard: pack.DiscardNone},
		}
		if !slices.EqualFunc(scenario.Decks, wantDecks, sameScenarioDeck) {
			t.Errorf("decks = %+v, want %+v", scenario.Decks, wantDecks)
		}
		if want := slices.Repeat([]string{kangsDominion}, 4); !slices.Equal(scenario.SetAside, want) {
			t.Errorf("set aside = %v, want %v", scenario.SetAside, want)
		}
		for _, tt := range tests {
			start := scenario.Start[tt.difficulty]
			wantTop := map[string]pack.FaceRef{"villain": {Card: tt.first}, "scheme": {Card: "11007"}}
			if !maps.Equal(start.Top, wantTop) {
				t.Errorf("%s tops = %v, want %v", tt.difficulty, start.Top, wantTop)
			}
			if len(start.InPlay) != 0 || !slices.Equal(start.SetAside, tt.later) {
				t.Errorf("%s in play = %v, set aside = %v, want none in play and %v set aside",
					tt.difficulty, start.InPlay, start.SetAside, tt.later)
			}
		}
	})

	hero, ok := cat.HeroByIdentity("01001a")
	if !ok || hero.Obligation == "" || hero.Nemesis == "" {
		t.Fatalf("hero 01001a = %+v, want one with an obligation and a nemesis set", hero)
	}
	nemesis, ok := cat.Set(hero.Nemesis)
	if !ok {
		t.Fatalf("no nemesis set %s", hero.Nemesis)
	}

	for _, tt := range tests {
		t.Run(string(tt.difficulty), func(t *testing.T) {
			cfg := game.LobbyConfig{Scenario: "kang", Difficulty: tt.difficulty, Modulars: []string{}}
			table := startEmbeddedGame(t, cat, cfg, "01001a").Table

			// Kang I and Kang's Arrival start on their first face, the other
			// main schemes waiting in the main scheme stage.
			tops := map[string]string{"villain": tt.first, "scheme": "11007"}
			if len(table.Stages) != len(stages) {
				t.Fatalf("%d stages, want %d", len(table.Stages), len(stages))
			}
			for i, stage := range table.Stages {
				if stage.Key != stages[i].Key {
					t.Errorf("stage %d = %s, want %s", i, stage.Key, stages[i].Key)
					continue
				}
				current := table.Cards[stage.Current]
				if current.Code != tops[stage.Key] || current.Face != 0 {
					t.Errorf("stage %s shows %s face %d, want %s face 0", stage.Key, current.Code, current.Face,
						tops[stage.Key])
				}
				if got := pileCodes(table, stage.Cards); !slices.Equal(got, stages[i].Cards) {
					t.Errorf("stage %s holds %v, want %v", stage.Key, got, stages[i].Cards)
				}
			}

			// The stage 3 schemes wait face down in their own deck, never
			// discarded, laid out right before the main scheme.
			deck := table.Piles[stage3Deck]
			if deck == nil {
				t.Fatalf("no pile %s", stage3Deck)
			}
			if got := pileCodes(table, deck.Cards); deck.Kind != game.KindScenarioDeck || deck.Discard != "" ||
				!slices.Equal(got, stage3) {
				t.Errorf("%s = kind %s, discard %q, cards %v, want a scenario deck of %v discarded nowhere",
					stage3Deck, deck.Kind, deck.Discard, got, stage3)
			}
			villainX := table.Cards[table.Stages[0].Current].X
			schemeX := table.Cards[table.Stages[1].Current].X
			if deck.X <= villainX || deck.X >= schemeX {
				t.Errorf("%s at x %d, want it between the villain (%d) and the main scheme (%d)",
					stage3Deck, deck.X, villainX, schemeX)
			}

			// The four Kang's Dominion and the later Kangs of this difficulty
			// are set aside; those of the other difficulty are out of the game.
			wantAside := slices.Concat(slices.Repeat([]string{kangsDominion}, 4), tt.later)
			slices.Sort(wantAside)
			if got := pileCodes(table, table.Piles[game.PileScenarioAside].Cards); !slices.Equal(got, wantAside) {
				t.Errorf("scenario set-aside pile = %v, want %v", got, wantAside)
			}
			for _, code := range tt.outOfGame {
				if places := placesOf(table, code); len(places) != 0 {
					t.Errorf("copies of %s lie in %v, want none", code, places)
				}
			}

			// No Kang, of either difficulty, joins the encounter deck; the
			// other cards of the villain set do.
			for _, code := range allKangs {
				if slices.Contains(placesOf(table, code), game.PileEncounter) {
					t.Errorf("Kang %s is in the encounter deck", code)
				}
			}
			want := encounterPlaces(t, cat, []string{"kang"})
			placed := slices.Concat(allKangs, stages[1].Cards, stage3, []string{kangsDominion})
			for _, code := range placed {
				delete(want, code)
			}
			for code, places := range want {
				if got := placesOf(table, code); !slices.Equal(got, places) {
					t.Errorf("copies of %s lie in %v, want %v", code, got, places)
				}
			}

			// The hero's obligation is out of the game; the nemesis set waits
			// aside for Kang's Wrath 4B.
			if places := placesOf(table, hero.Obligation); len(places) != 0 {
				t.Errorf("obligation %s lies in %v, want it out of the game", hero.Obligation, places)
			}
			aside := table.Piles["aside:"+string(game.PlayerArea(0))]
			if aside == nil {
				t.Fatal("no player set-aside pile")
			}
			for _, code := range nemesis.Cards {
				if places := placesOf(table, code); len(places) == 0 || slices.ContainsFunc(places, func(place string) bool {
					return place != aside.ID
				}) {
					t.Errorf("nemesis card %s lies in %v, want it on %s", code, places, aside.ID)
				}
			}
		})
	}

	// With the sets a lobby would bring, every card of the encounter sets
	// exists exactly as many times as printed. Only Standard has them all:
	// Expert takes the Standard Kang II and III versions out of the game.
	t.Run("standard/copies", func(t *testing.T) {
		checkLobbyCopies(t, cat, "kang", pack.Standard)
	})
}

// TestEmbeddedTheHood checks The Hood scenario: The Hood I (Standard) or II
// (Expert) and Making Connections on their stages, nothing in play or set
// aside, the seven easiest modular sets of the rules insert's difficulty
// ranking recommended, and the modular sets the host picks set aside, each in
// a pile of its own (see internal/game for the setup itself).
func TestEmbeddedTheHood(t *testing.T) {
	cat := packstest.Catalog(t)
	// The rules insert's ranks 1 to 7, for a lower-difficulty game.
	recommended := []string{
		"streets_of_mayhem", "brothers_grimm", "ransacked_armory", "state_of_emergency",
		"beasty_boys", "mister_hyde", "sinister_syndicate",
	}

	ref := scenarioRef(t, cat, "the_hood")
	if !ref.Supported || ref.SelfContained || ref.Pack != "hood" || len(ref.Sets) != 0 ||
		!slices.Equal(ref.Recommended, recommended) {
		t.Errorf("the_hood ref = %+v, want supported, not self-contained, in pack hood, with no sets and "+
			"%v recommended", ref, recommended)
	}

	scenario, ok := cat.Scenario("the_hood")
	if !ok {
		t.Fatal("scenario the_hood not found")
	}
	stages := []pack.Pile{
		{Key: "villain", Label: "Villain", Cards: []string{"24001", "24002", "24003"}},
		{Key: "scheme", Label: "Main scheme", Cards: []string{"24004", "24005", "24006"}},
	}
	if !slices.EqualFunc(scenario.Piles, stages, samePile) {
		t.Errorf("stages = %+v, want %+v", scenario.Piles, stages)
	}
	if !scenario.ModularsAside || scenario.SelfContained || scenario.NoObligations || len(scenario.SetAside) != 0 ||
		len(scenario.Decks) != 0 {
		t.Errorf("scenario = %+v, want modular sets aside, and no own set-aside cards or decks", scenario)
	}
	for difficulty, villain := range map[pack.Difficulty]string{pack.Standard: "24001", pack.Expert: "24002"} {
		start := scenario.Start[difficulty]
		wantTop := map[string]pack.FaceRef{"villain": {Card: villain}, "scheme": {Card: "24004"}}
		if !maps.Equal(start.Top, wantTop) || len(start.InPlay) != 0 || len(start.SetAside) != 0 {
			t.Errorf("%s start = %+v, want tops %v and nothing in play or set aside", difficulty, start, wantTop)
		}
	}

	// The lobby's default configuration picks the recommended sets, each set
	// aside whole on its own pile, none in the encounter deck.
	table := startEmbeddedGame(t, cat, game.DefaultConfig(cat, "the_hood"), "01001a").Table
	for _, setCode := range recommended {
		pile := table.Piles["saside:"+setCode]
		if pile == nil {
			t.Errorf("no set-aside pile for %s", setCode)
			continue
		}
		set, _ := cat.Set(setCode)
		if pile.Kind != game.KindAside || pile.Label != set.Name || len(pile.Cards) == 0 {
			t.Errorf("pile %s = %+v, want a set-aside pile of the set's cards labelled %q", pile.ID, pile, set.Name)
		}
		for _, code := range set.Cards {
			if slices.Contains(placesOf(table, code), game.PileEncounter) {
				t.Errorf("card %s of %s is in the encounter deck", code, setCode)
			}
		}
	}
	checkLobbyCopies(t, cat, "the_hood", pack.Standard)
}

// pileCodes returns the codes of the cards with the given ids, sorted.
func pileCodes(table *game.Table, ids []string) []string {
	codes := make([]string, 0, len(ids))
	for _, id := range ids {
		codes = append(codes, table.Cards[id].Code)
	}
	slices.Sort(codes)
	return codes
}

// TestEmbeddedGalaxysMostWanted checks the five scenarios of The Galaxy's
// Most Wanted: their stages, the cards they start in play or set aside, the
// encounter sets they require with those sets' Setup cards (the Milano, the
// Power Stone), and the campaign sets the pack keeps out of the lobby.
func TestEmbeddedGalaxysMostWanted(t *testing.T) {
	cat := packstest.Catalog(t)

	tests := []struct {
		scenario string
		// standard and expert are the villain cards each difficulty starts
		// on, scheme the main scheme both start on.
		standard pack.FaceRef
		expert   pack.FaceRef
		scheme   pack.FaceRef
		inPlay   []pack.FaceRef
		setAside []string
		sets     []string
		// table lists the cards setup lays on the table: the scenario's
		// in-play cards and the Setup cards of the sets it requires. The
		// other cards of those sets lie in the encounter deck.
		table []string
		// areas are the scenario's own out-of-play areas, empty at setup.
		areas []pack.ScenarioArea
		// lobbySets are the sets the index keeps out of the lobby, when they
		// are more than sets: a set the scenario sets aside comes with it too.
		lobbySets []string
	}{
		{
			scenario: "brotherhood_of_badoon",
			standard: pack.FaceRef{Card: "16058", Face: 0},
			expert:   pack.FaceRef{Card: "16059", Face: 0},
			scheme:   pack.FaceRef{Card: "16061", Face: 0},
			inPlay:   []pack.FaceRef{{Card: "16063", Face: 0}},
			sets:     []string{"ship_command"},
			table:    []string{"16063", "16142"},
		},
		{
			scenario: "infiltrate_the_museum",
			standard: pack.FaceRef{Card: "16070", Face: 0},
			expert:   pack.FaceRef{Card: "16071", Face: 0},
			scheme:   pack.FaceRef{Card: "16073", Face: 0},
			sets:     []string{"galactic_artifacts"},
			areas:    []pack.ScenarioArea{{Key: "collection", Label: "The Collection"}},
		},
		{
			// Ship Command waits aside, out of the encounter deck, and its
			// Milano does not start in play. The lobby does not offer it.
			scenario:  "escape_the_museum",
			standard:  pack.FaceRef{Card: "16080", Face: 0},
			expert:    pack.FaceRef{Card: "16081", Face: 0},
			scheme:    pack.FaceRef{Card: "16082", Face: 0},
			inPlay:    []pack.FaceRef{{Card: "16085", Face: 0}},
			setAside:  []string{"16142", "16143", "16144", "16145", "16146", "16147", "16148"},
			sets:      []string{"galactic_artifacts"},
			table:     []string{"16085"},
			lobbySets: []string{"galactic_artifacts", "ship_command"},
		},
		{
			scenario: "nebula",
			standard: pack.FaceRef{Card: "16088", Face: 0},
			expert:   pack.FaceRef{Card: "16089", Face: 0},
			scheme:   pack.FaceRef{Card: "16091", Face: 0},
			inPlay:   []pack.FaceRef{{Card: "16093", Face: 0}},
			sets:     []string{"power_stone", "ship_command"},
			table:    []string{"16093", "16142", "16149"},
		},
		{
			// The Universal Weapon lies by Ronan for the players to attach.
			scenario: "ronan",
			standard: pack.FaceRef{Card: "16103", Face: 0},
			expert:   pack.FaceRef{Card: "16104", Face: 0},
			scheme:   pack.FaceRef{Card: "16106", Face: 0},
			inPlay:   []pack.FaceRef{{Card: "16108", Face: 0}, {Card: "16109", Face: 0, With: "villain"}},
			sets:     []string{"power_stone", "ship_command"},
			table:    []string{"16108", "16109", "16142", "16149"},
		},
	}

	t.Run("index", func(t *testing.T) {
		for _, tt := range tests {
			ref := scenarioRef(t, cat, tt.scenario)
			lobbySets := tt.sets
			if tt.lobbySets != nil {
				lobbySets = tt.lobbySets
			}
			if !ref.Supported || ref.SelfContained || ref.Pack != "gmw" || !slices.Equal(ref.Sets, lobbySets) {
				t.Errorf("%s ref = %+v, want supported, not self-contained, in pack gmw, with sets %v",
					tt.scenario, ref, lobbySets)
			}
		}
		for _, code := range []string{"the_market", "challenge", "badoon_headhunter"} {
			if set, ok := cat.Set(code); !ok || !set.Unlisted {
				t.Errorf("set %s = %+v, want unlisted", code, set)
			}
		}
	})

	for _, tt := range tests {
		t.Run(tt.scenario+"/starts", func(t *testing.T) {
			scenario, ok := cat.Scenario(tt.scenario)
			if !ok {
				t.Fatalf("scenario %s not found", tt.scenario)
			}
			villains := map[pack.Difficulty]pack.FaceRef{pack.Standard: tt.standard, pack.Expert: tt.expert}
			for difficulty, villain := range villains {
				start := scenario.Start[difficulty]
				if got := start.Top["villain"]; got != villain {
					t.Errorf("%s villain = %+v, want %+v", difficulty, got, villain)
				}
				if got := start.Top["scheme"]; got != tt.scheme {
					t.Errorf("%s scheme = %+v, want %+v", difficulty, got, tt.scheme)
				}
				if !slices.Equal(start.InPlay, tt.inPlay) {
					t.Errorf("%s in play = %v, want %v", difficulty, start.InPlay, tt.inPlay)
				}
			}
			if !slices.Equal(scenario.SetAside, tt.setAside) {
				t.Errorf("set aside = %v, want %v", scenario.SetAside, tt.setAside)
			}
			if !slices.Equal(scenario.Sets, tt.sets) {
				t.Errorf("sets = %v, want %v", scenario.Sets, tt.sets)
			}
			if !slices.Equal(scenario.Areas, tt.areas) {
				t.Errorf("areas = %v, want %v", scenario.Areas, tt.areas)
			}
		})

		for _, difficulty := range []pack.Difficulty{pack.Standard, pack.Expert} {
			t.Run(tt.scenario+"/"+string(difficulty), func(t *testing.T) {
				cfg := game.LobbyConfig{Scenario: tt.scenario, Difficulty: difficulty, Modulars: []string{}}
				table := startEmbeddedGame(t, cat, cfg, "01001a").Table

				// Each card lies in one place only: a card on the table or
				// set aside is out of the encounter deck.
				want := encounterPlaces(t, cat, tt.sets)
				for _, code := range tt.table {
					want[code] = []string{"table"}
				}
				for _, code := range tt.setAside {
					want[code] = []string{game.PileScenarioAside}
				}
				for code, places := range want {
					if got := placesOf(table, code); !slices.Equal(got, places) {
						t.Errorf("copies of %s lie in %v, want %v", code, got, places)
					}
				}
				for _, area := range tt.areas {
					pile := table.Piles["area:"+area.Key]
					if pile == nil || pile.Label != area.Label || len(pile.Cards) != 0 {
						t.Errorf("area %s = %+v, want an empty pile labelled %q", area.Key, pile, area.Label)
					}
				}
			})
		}
	}

	// With the sets a lobby would bring, every card of the encounter sets
	// exists exactly as many times as printed.
	for _, tt := range tests {
		for _, difficulty := range []pack.Difficulty{pack.Standard, pack.Expert} {
			t.Run(tt.scenario+"/"+string(difficulty)+"/copies", func(t *testing.T) {
				checkLobbyCopies(t, cat, tt.scenario, difficulty)
			})
		}
	}
}

// TestEmbeddedMadTitansShadow checks the five scenarios of The Mad Titan's
// Shadow: their stages (two villains and two main schemes for Tower Defense),
// the cards they start in play or set aside, the Infinity Gauntlet set Thanos
// and Loki require, whose Gauntlet starts in play and whose stones make a deck
// of their own, and that set's absence from the lobby.
func TestEmbeddedMadTitansShadow(t *testing.T) {
	cat := packstest.Catalog(t)

	const stoneDeck, stoneDiscard = "sdeck:infinity_stones", "sdisc:infinity_stones"
	stones := []string{"21130", "21131", "21132", "21133", "21134", "21135"}

	tests := []struct {
		scenario string
		// standard and expert are the cards each stage starts on, by stage
		// key, at each difficulty.
		standard map[string]pack.FaceRef
		expert   map[string]pack.FaceRef
		inPlay   []pack.FaceRef
		setAside []string
		sets     []string
		// table lists the cards setup lays on the table: the scenario's
		// in-play cards and the Setup cards of the sets it requires. The
		// other cards of those sets lie in the encounter deck, but the
		// stones, which lie in the Infinity Stone deck.
		table []string
		// hasStones tells whether the scenario has the Infinity Stone deck.
		hasStones bool
	}{
		{
			scenario: "ebony_maw",
			standard: map[string]pack.FaceRef{"villain": {Card: "21071"}, "scheme": {Card: "21074"}},
			expert:   map[string]pack.FaceRef{"villain": {Card: "21072"}, "scheme": {Card: "21074"}},
		},
		{
			// Focused Defense lies by Corvus Glaive's scheme, marking the
			// active villain; Avengers Tower starts on its stronghold side.
			scenario: "tower_defense",
			standard: map[string]pack.FaceRef{
				"proxima":        {Card: "21092"},
				"proxima_scheme": {Card: "21098"},
				"corvus":         {Card: "21095"},
				"corvus_scheme":  {Card: "21099"},
			},
			expert: map[string]pack.FaceRef{
				"proxima":        {Card: "21093"},
				"proxima_scheme": {Card: "21098"},
				"corvus":         {Card: "21096"},
				"corvus_scheme":  {Card: "21099"},
			},
			inPlay: []pack.FaceRef{{Card: "21101", Face: 0, With: "corvus_scheme"}, {Card: "21100", Face: 0}},
			table:  []string{"21100", "21101"},
		},
		{
			scenario:  "thanos",
			standard:  map[string]pack.FaceRef{"villain": {Card: "21111"}, "scheme": {Card: "21114"}},
			expert:    map[string]pack.FaceRef{"villain": {Card: "21112"}, "scheme": {Card: "21114"}},
			sets:      []string{"infinity_gauntlet"},
			table:     []string{"21129"},
			hasStones: true,
		},
		{
			// Odin lies by the main scheme, captive side up, for the players
			// to attach; Gjallerbru, Skurge, Hall of Nastrond and Nidhogg wait
			// aside.
			scenario: "hela",
			standard: map[string]pack.FaceRef{"villain": {Card: "21136"}, "scheme": {Card: "21138"}},
			expert:   map[string]pack.FaceRef{"villain": {Card: "21137"}, "scheme": {Card: "21138"}},
			inPlay: []pack.FaceRef{
				{Card: "21139", Face: 0, With: "scheme"}, {Card: "21140", Face: 0}, {Card: "21143", Face: 0},
			},
			setAside: []string{"21142", "21144", "21141", "21145"},
			table:    []string{"21139", "21140", "21143"},
		},
		{
			// Both difficulties start on the same Loki; the players swap him
			// for a random one by hand.
			scenario:  "loki",
			standard:  map[string]pack.FaceRef{"villain": {Card: "21160"}, "scheme": {Card: "21165"}},
			expert:    map[string]pack.FaceRef{"villain": {Card: "21160"}, "scheme": {Card: "21165"}},
			inPlay:    []pack.FaceRef{{Card: "21167", Face: 0}},
			sets:      []string{"infinity_gauntlet"},
			table:     []string{"21129", "21167"},
			hasStones: true,
		},
	}

	t.Run("index", func(t *testing.T) {
		for _, tt := range tests {
			ref := scenarioRef(t, cat, tt.scenario)
			if !ref.Supported || ref.SelfContained || ref.Pack != "mts" || !slices.Equal(ref.Sets, tt.sets) {
				t.Errorf("%s ref = %+v, want supported, not self-contained, in pack mts, with sets %v",
					tt.scenario, ref, tt.sets)
			}
		}
		if set, ok := cat.Set("infinity_gauntlet"); !ok || !set.Unlisted {
			t.Errorf("set infinity_gauntlet = %+v, want unlisted", set)
		}
	})

	for _, tt := range tests {
		t.Run(tt.scenario+"/starts", func(t *testing.T) {
			scenario, ok := cat.Scenario(tt.scenario)
			if !ok {
				t.Fatalf("scenario %s not found", tt.scenario)
			}
			tops := map[pack.Difficulty]map[string]pack.FaceRef{pack.Standard: tt.standard, pack.Expert: tt.expert}
			for difficulty, top := range tops {
				start := scenario.Start[difficulty]
				if !maps.Equal(start.Top, top) {
					t.Errorf("%s tops = %v, want %v", difficulty, start.Top, top)
				}
				if !slices.Equal(start.InPlay, tt.inPlay) {
					t.Errorf("%s in play = %v, want %v", difficulty, start.InPlay, tt.inPlay)
				}
			}
			if !slices.Equal(scenario.SetAside, tt.setAside) {
				t.Errorf("set aside = %v, want %v", scenario.SetAside, tt.setAside)
			}
			if !slices.Equal(scenario.Sets, tt.sets) {
				t.Errorf("sets = %v, want %v", scenario.Sets, tt.sets)
			}
		})

		for _, difficulty := range []pack.Difficulty{pack.Standard, pack.Expert} {
			t.Run(tt.scenario+"/"+string(difficulty), func(t *testing.T) {
				cfg := game.LobbyConfig{Scenario: tt.scenario, Difficulty: difficulty, Modulars: []string{}}
				table := startEmbeddedGame(t, cat, cfg, "01001a").Table

				if tt.hasStones {
					deck := table.Piles[stoneDeck]
					if deck == nil {
						t.Fatalf("no pile %s", stoneDeck)
					}
					if deck.Discard != stoneDiscard || table.Piles[stoneDiscard] == nil {
						t.Errorf("%s discards to %q, want the existing pile %s", stoneDeck, deck.Discard, stoneDiscard)
					}
				}
				// Each card lies in one place only: a card on the table, set
				// aside or in the Infinity Stone deck is out of the encounter
				// deck.
				want := encounterPlaces(t, cat, tt.sets)
				for _, code := range tt.table {
					want[code] = []string{"table"}
				}
				for _, code := range tt.setAside {
					want[code] = []string{game.PileScenarioAside}
				}
				if tt.hasStones {
					for _, code := range stones {
						want[code] = []string{stoneDeck}
					}
				}
				for code, places := range want {
					if got := placesOf(table, code); !slices.Equal(got, places) {
						t.Errorf("copies of %s lie in %v, want %v", code, got, places)
					}
				}
			})
		}
	}

	// With the sets a lobby would bring, every card of the encounter sets,
	// the stones of the Infinity Stone deck among them, exists exactly as many
	// times as printed.
	for _, tt := range tests {
		for _, difficulty := range []pack.Difficulty{pack.Standard, pack.Expert} {
			t.Run(tt.scenario+"/"+string(difficulty)+"/copies", func(t *testing.T) {
				checkLobbyCopies(t, cat, tt.scenario, difficulty)
			})
		}
	}
}

// TestEmbeddedShadowland checks the three scenarios of Shadowland, played with
// their recommended Ninja Swarm: the Dark Protégé villains Shadows in the
// Night starts its villain stage with, the Dark Protégé cards it and Shadow
// Labyrinth set aside for the random pick, the Trap deck Shadow Labyrinth makes
// of Deadly Contraptions, and the Creeping Corruption copies Black Flower sets
// aside for Heart of Shadow.
func TestEmbeddedShadowland(t *testing.T) {
	cat := packstest.Catalog(t)

	const modular = "ninja_swarm"
	darkProtege, ok := cat.Set("dark_protege")
	if !ok {
		t.Fatal("set dark_protege not found")
	}

	tests := []struct {
		scenario string
		// standard and expert are the villain cards each difficulty starts
		// on, villains every card of the villain stage, scheme the main scheme
		// both difficulties start on.
		standard pack.FaceRef
		expert   pack.FaceRef
		villains []string
		scheme   pack.FaceRef
		// inPlay lists the cards setup lays on the table, on face 0.
		inPlay []string
		// deck is the scenario deck and the cards it holds, out of the
		// encounter deck; discard is the pile its cards are discarded to.
		deck      string
		deckCards []string
		discard   string
		// setAside lists the cards whose every copy waits on the scenario's
		// set-aside pile.
		setAside []string
		// sets are the sets the scenario requires. Every copy of their cards
		// and of the villain set's, but the ones placed above or on a stage,
		// lies in the encounter deck.
		sets []string
		// lobbySets are the sets the index keeps out of the lobby for the
		// scenario: the sets it requires, then those it sets cards aside from.
		lobbySets []string
	}{
		{
			// The players swap the starting Dark Protégé for a random one and
			// shuffle its cards into the encounter deck by hand.
			scenario: "shadows_in_the_night",
			standard: pack.FaceRef{Card: "65012", Face: 0},
			expert:   pack.FaceRef{Card: "65012", Face: 0},
			villains: []string{"65012", "65013", "65014", "65015", "65016", "65017"},
			scheme:   pack.FaceRef{Card: "65001", Face: 0},
			inPlay:   []string{"65003", "65004"},
			setAside: []string{
				"65018", "65019", "65020", "65021", "65022", "65023", "65024", "65025", "65026", "65027",
			},
			lobbySets: []string{"dark_protege"},
		},
		{
			scenario:  "shadow_labyrinth",
			standard:  pack.FaceRef{Card: "65037", Face: 0},
			expert:    pack.FaceRef{Card: "65037", Face: 0},
			villains:  []string{"65037"},
			scheme:    pack.FaceRef{Card: "65038", Face: 0},
			deck:      "sdeck:traps",
			deckCards: []string{"65040", "65050", "65051", "65052", "65053", "65054", "65055", "65056"},
			discard:   "sdisc:traps",
			setAside:  darkProtege.Cards,
			sets:      []string{"deadly_contraptions"},
			lobbySets: []string{"deadly_contraptions", "dark_protege"},
		},
		{
			scenario:  "heart_of_shadow",
			standard:  pack.FaceRef{Card: "65057", Face: 0},
			expert:    pack.FaceRef{Card: "65058", Face: 0},
			villains:  []string{"65057", "65058", "65059"},
			scheme:    pack.FaceRef{Card: "65060", Face: 0},
			setAside:  []string{"65072"},
			sets:      []string{"black_flower"},
			lobbySets: []string{"black_flower"},
		},
	}

	t.Run("index", func(t *testing.T) {
		var ids []string
		for _, ref := range cat.Index().Scenarios {
			if ref.Pack == "shadowland" {
				ids = append(ids, ref.ID)
			}
		}
		if want := []string{"shadows_in_the_night", "shadow_labyrinth", "heart_of_shadow"}; !slices.Equal(ids, want) {
			t.Errorf("shadowland scenario refs = %v, want %v", ids, want)
		}
		for _, tt := range tests {
			ref := scenarioRef(t, cat, tt.scenario)
			if !ref.Supported || ref.SelfContained || !slices.Equal(ref.Recommended, []string{modular}) ||
				!slices.Equal(ref.Sets, tt.lobbySets) {
				t.Errorf("%s ref = %+v, want supported, not self-contained, recommending %s, with sets %v",
					tt.scenario, ref, modular, tt.lobbySets)
			}
		}
		if slices.ContainsFunc(cat.Index().Scenarios, func(ref pack.ScenarioRef) bool { return ref.ID == "dark_protege" }) {
			t.Error("dark_protege is listed as a scenario")
		}
		// Outside the scenario requiring it, a lobby offers each as a modular.
		for _, code := range []string{"deadly_contraptions", "black_flower"} {
			i := slices.IndexFunc(cat.Index().Sets, func(ref pack.SetRef) bool { return ref.Code == code })
			if i < 0 || cat.Index().Sets[i].Kind != "modular" {
				t.Errorf("set %s is not offered as a modular set", code)
			}
		}
	})

	for _, tt := range tests {
		for _, difficulty := range []pack.Difficulty{pack.Standard, pack.Expert} {
			t.Run(tt.scenario+"/"+string(difficulty), func(t *testing.T) {
				cfg := game.LobbyConfig{Scenario: tt.scenario, Difficulty: difficulty, Modulars: []string{modular}}
				table := startEmbeddedGame(t, cat, cfg, "01001a").Table

				villain := tt.standard
				if difficulty == pack.Expert {
					villain = tt.expert
				}
				checkShadowlandStage(t, table, "villain", villain, tt.villains)
				checkShadowlandStage(t, table, "scheme", tt.scheme, nil)

				if tt.deck != "" {
					deck := table.Piles[tt.deck]
					if deck == nil {
						t.Fatalf("no pile %s", tt.deck)
					}
					codes := pileCodes(table, deck.Cards)
					if !slices.Equal(codes, tt.deckCards) {
						t.Errorf("%s holds %v, want %v", tt.deck, codes, tt.deckCards)
					}
					if deck.Discard != tt.discard || table.Piles[tt.discard] == nil {
						t.Errorf("%s discards to %q, want the existing pile %s", tt.deck, deck.Discard, tt.discard)
					}
				}
				for _, c := range table.Cards {
					if slices.Contains(tt.inPlay, c.Code) && c.Face != 0 {
						t.Errorf("%s on face %d, want face 0", c.Code, c.Face)
					}
				}

				// Each card lies in one place only: a card on the table, set
				// aside or in the scenario deck is out of the encounter deck.
				// The stages' cards are checked above.
				scenario, _ := cat.Scenario(tt.scenario)
				want := encounterPlaces(t, cat, slices.Concat([]string{scenario.VillainSet}, tt.sets, []string{modular}))
				for _, stage := range scenario.Piles {
					for _, code := range stage.Cards {
						delete(want, code)
					}
				}
				everyCopy := func(code, place string) []string {
					card, _, err := cat.Card(code)
					if err != nil {
						t.Fatal(err)
					}
					return slices.Repeat([]string{place}, card.Quantity)
				}
				for _, code := range tt.inPlay {
					want[code] = everyCopy(code, "table")
				}
				for _, code := range tt.deckCards {
					want[code] = everyCopy(code, tt.deck)
				}
				for _, code := range tt.setAside {
					want[code] = everyCopy(code, game.PileScenarioAside)
				}
				for code, places := range want {
					if got := placesOf(table, code); !slices.Equal(got, places) {
						t.Errorf("copies of %s lie in %v, want %v", code, got, places)
					}
				}
				for _, id := range table.Piles[game.PileEncounter].Cards {
					if code := table.Cards[id].Code; slices.Contains(darkProtege.Cards, code) {
						t.Errorf("Dark Protégé card %s lies in the encounter deck", code)
					}
				}
			})
		}
	}

	// With the sets a lobby would bring, every card of the encounter sets and
	// of the Trap deck's exists exactly as many times as printed.
	for _, tt := range tests {
		for _, difficulty := range []pack.Difficulty{pack.Standard, pack.Expert} {
			t.Run(tt.scenario+"/"+string(difficulty)+"/copies", func(t *testing.T) {
				checkLobbyCopies(t, cat, tt.scenario, difficulty)
			})
		}
	}
}

// checkShadowlandStage verifies that the stage key shows the card top on its
// face and, when cards is not nil, that it holds exactly cards.
func checkShadowlandStage(t *testing.T, table *game.Table, key string, top pack.FaceRef, cards []string) {
	t.Helper()
	i := slices.IndexFunc(table.Stages, func(s *game.Stage) bool { return s.Key == key })
	if i < 0 {
		t.Fatalf("no stage %s", key)
	}
	stage := table.Stages[i]
	current := table.Cards[stage.Current]
	if current.Code != top.Card || current.Face != top.Face {
		t.Errorf("stage %s shows %s on face %d, want %+v", key, current.Code, current.Face, top)
	}
	if cards == nil {
		return
	}
	codes := pileCodes(table, stage.Cards)
	if !slices.Equal(codes, cards) {
		t.Errorf("stage %s holds %v, want %v", key, codes, cards)
	}
}

// TestEmbeddedSinisterMotives checks the five scenarios of Sinister Motives:
// their stages (three main schemes for Venom Goblin, no villain stage for The
// Sinister Six), the cards they start in play or set aside, the encounter set
// each requires, and The Sinister Six's shuffled deck of set-aside villains
// with its active counter.
func TestEmbeddedSinisterMotives(t *testing.T) {
	cat := packstest.Catalog(t)

	const villainDeck = "sdeck:villains"
	sixVillains := []string{"27094", "27095", "27096", "27097", "27098", "27099"}

	tests := []struct {
		scenario string
		// stages are the scenario's stages, in layout order.
		stages []pack.Pile
		// standard and expert are the cards each stage starts on, by stage
		// key, at each difficulty.
		standard map[string]pack.FaceRef
		expert   map[string]pack.FaceRef
		inPlay   []pack.FaceRef
		setAside []string
		sets     []string
		// active is the key of the stage the active counter starts under,
		// empty when the scenario has none.
		active string
		// hasVillainDeck tells whether the scenario has The Sinister Six's
		// deck of set-aside villains.
		hasVillainDeck bool
	}{
		{
			// City Streets starts in play, without sand counters.
			scenario: "sandman",
			stages: []pack.Pile{
				{Key: "villain", Label: "Villain", Cards: []string{"27061", "27062", "27063"}},
				{Key: "scheme", Label: "Main scheme", Cards: []string{"27064"}},
			},
			standard: map[string]pack.FaceRef{"villain": {Card: "27061"}, "scheme": {Card: "27064"}},
			expert:   map[string]pack.FaceRef{"villain": {Card: "27062"}, "scheme": {Card: "27064"}},
			inPlay:   []pack.FaceRef{{Card: "27065", Face: 0}},
			sets:     []string{"city_in_chaos"},
		},
		{
			// The Bell Tower starts on its quiet side, the one that
			// accumulates chime counters.
			scenario: "venom",
			stages: []pack.Pile{
				{Key: "villain", Label: "Villain", Cards: []string{"27073", "27074", "27075"}},
				{Key: "scheme", Label: "Main scheme", Cards: []string{"27076"}},
			},
			standard: map[string]pack.FaceRef{"villain": {Card: "27073"}, "scheme": {Card: "27076"}},
			expert:   map[string]pack.FaceRef{"villain": {Card: "27074"}, "scheme": {Card: "27076"}},
			inPlay:   []pack.FaceRef{{Card: "27077", Face: 0}},
			sets:     []string{"symbiotic_strength"},
		},
		{
			// The Shifting Apparitions stay in the encounter deck: players
			// search it for them.
			scenario: "mysterio",
			stages: []pack.Pile{
				{Key: "villain", Label: "Villain", Cards: []string{"27084", "27085", "27086"}},
				{Key: "scheme", Label: "Main scheme", Cards: []string{"27087", "27088"}},
			},
			standard: map[string]pack.FaceRef{"villain": {Card: "27084"}, "scheme": {Card: "27087"}},
			expert:   map[string]pack.FaceRef{"villain": {Card: "27085"}, "scheme": {Card: "27087"}},
			sets:     []string{"personal_nightmare"},
		},
		{
			// No villain stage: the six villains wait face down in their
			// own deck, players draw them and move the active counter by
			// hand. Light at the End starts on its Trap! side.
			scenario: "sinister_six",
			stages: []pack.Pile{
				{Key: "scheme", Label: "Main scheme", Cards: []string{"27100", "27101"}},
			},
			standard:       map[string]pack.FaceRef{"scheme": {Card: "27100"}},
			expert:         map[string]pack.FaceRef{"scheme": {Card: "27100"}},
			inPlay:         []pack.FaceRef{{Card: "27102", Face: 0}},
			sets:           []string{"guerrilla_tactics"},
			active:         "scheme",
			hasVillainDeck: true,
		},
		{
			// One stage per main scheme; Skies Over New York waits aside,
			// as its own setup says. The active counter stands for the
			// glider counter, which starts on Midtown Manhattan.
			scenario: "venom_goblin",
			stages: []pack.Pile{
				{Key: "villain", Label: "Villain", Cards: []string{"27113", "27114", "27115"}},
				{Key: "lower", Label: "Lower Manhattan", Cards: []string{"27117"}},
				{Key: "midtown", Label: "Midtown Manhattan", Cards: []string{"27118"}},
				{Key: "upper", Label: "Upper Manhattan", Cards: []string{"27119"}},
			},
			standard: map[string]pack.FaceRef{
				"villain": {Card: "27113"}, "lower": {Card: "27117"}, "midtown": {Card: "27118"}, "upper": {Card: "27119"},
			},
			expert: map[string]pack.FaceRef{
				"villain": {Card: "27114"}, "lower": {Card: "27117"}, "midtown": {Card: "27118"}, "upper": {Card: "27119"},
			},
			setAside: []string{"27116"},
			sets:     []string{"symbiotic_strength"},
			active:   "midtown",
		},
	}

	t.Run("index", func(t *testing.T) {
		for _, tt := range tests {
			ref := scenarioRef(t, cat, tt.scenario)
			if !ref.Supported || ref.SelfContained || ref.Pack != "sm" || !slices.Equal(ref.Sets, tt.sets) {
				t.Errorf("%s ref = %+v, want supported, not self-contained, in pack sm, with sets %v",
					tt.scenario, ref, tt.sets)
			}
		}
	})

	for _, tt := range tests {
		t.Run(tt.scenario+"/starts", func(t *testing.T) {
			scenario, ok := cat.Scenario(tt.scenario)
			if !ok {
				t.Fatalf("scenario %s not found", tt.scenario)
			}
			if !slices.EqualFunc(scenario.Piles, tt.stages, samePile) {
				t.Errorf("stages = %+v, want %+v", scenario.Piles, tt.stages)
			}
			tops := map[pack.Difficulty]map[string]pack.FaceRef{pack.Standard: tt.standard, pack.Expert: tt.expert}
			for difficulty, top := range tops {
				start := scenario.Start[difficulty]
				if !maps.Equal(start.Top, top) {
					t.Errorf("%s tops = %v, want %v", difficulty, start.Top, top)
				}
				if !slices.Equal(start.InPlay, tt.inPlay) {
					t.Errorf("%s in play = %v, want %v", difficulty, start.InPlay, tt.inPlay)
				}
			}
			if !slices.Equal(scenario.SetAside, tt.setAside) {
				t.Errorf("set aside = %v, want %v", scenario.SetAside, tt.setAside)
			}
			if !slices.Equal(scenario.Sets, tt.sets) {
				t.Errorf("sets = %v, want %v", scenario.Sets, tt.sets)
			}
			if scenario.Active != tt.active {
				t.Errorf("active = %q, want %q", scenario.Active, tt.active)
			}

			if !tt.hasVillainDeck {
				if len(scenario.Decks) != 0 {
					t.Errorf("decks = %+v, want none", scenario.Decks)
				}
				return
			}
			if len(scenario.Decks) != 1 {
				t.Fatalf("decks = %+v, want the set-aside villains only", scenario.Decks)
			}
			deck := scenario.Decks[0]
			if deck.Key != "villains" || deck.Label != "Set-aside villains" || !slices.Equal(deck.Cards, sixVillains) ||
				deck.Discard != pack.DiscardNone || deck.Ordered || deck.Encounter {
				t.Errorf("deck = %+v, want the shuffled, never discarded, non-encounter deck "+
					"\"Set-aside villains\" of %v", deck, sixVillains)
			}
		})

		for _, difficulty := range []pack.Difficulty{pack.Standard, pack.Expert} {
			t.Run(tt.scenario+"/"+string(difficulty), func(t *testing.T) {
				cfg := game.LobbyConfig{Scenario: tt.scenario, Difficulty: difficulty, Modulars: []string{}}
				table := startEmbeddedGame(t, cat, cfg, "01001a").Table

				tops := tt.standard
				if difficulty == pack.Expert {
					tops = tt.expert
				}
				if len(table.Stages) != len(tops) {
					t.Errorf("%d stages, want %d", len(table.Stages), len(tops))
				}
				for key, top := range tops {
					i := slices.IndexFunc(table.Stages, func(s *game.Stage) bool { return s.Key == key })
					if i < 0 {
						t.Errorf("no stage %s", key)
						continue
					}
					current := table.Cards[table.Stages[i].Current]
					if current.Code != top.Card || current.Face != top.Face {
						t.Errorf("stage %s shows %s face %d, want %s face %d",
							key, current.Code, current.Face, top.Card, top.Face)
					}
				}
				if hasActive := table.Active != nil; hasActive != (tt.active != "") {
					t.Errorf("active counter = %v, want one: %v", table.Active, tt.active != "")
				}

				if tt.hasVillainDeck {
					checkSetAsideVillains(t, cat, table, villainDeck, sixVillains)
				}

				// Each card lies in one place only: a card on the table, set
				// aside or in the villain deck is out of the encounter deck.
				want := encounterPlaces(t, cat, tt.sets)
				for _, ref := range tt.inPlay {
					want[ref.Card] = []string{"table"}
				}
				for _, code := range tt.setAside {
					want[code] = []string{game.PileScenarioAside}
				}
				if tt.hasVillainDeck {
					for _, code := range sixVillains {
						want[code] = []string{villainDeck}
					}
				}
				for code, places := range want {
					if got := placesOf(table, code); !slices.Equal(got, places) {
						t.Errorf("copies of %s lie in %v, want %v", code, got, places)
					}
				}
				// Players place the starting threat and counters by hand.
				for _, c := range table.Cards {
					if slices.ContainsFunc(tt.inPlay, func(ref pack.FaceRef) bool { return ref.Card == c.Code }) {
						if c.Face != 0 || len(c.Tokens) != 0 {
							t.Errorf("%s = face %d, tokens %v, want face 0 and no tokens", c.Code, c.Face, c.Tokens)
						}
					}
				}
			})
		}
	}

	// With the sets a lobby would bring, every card of the encounter sets,
	// the villains of The Sinister Six's deck among them, exists exactly as
	// many times as printed.
	for _, tt := range tests {
		for _, difficulty := range []pack.Difficulty{pack.Standard, pack.Expert} {
			t.Run(tt.scenario+"/"+string(difficulty)+"/copies", func(t *testing.T) {
				checkLobbyCopies(t, cat, tt.scenario, difficulty)
			})
		}
	}
}

// checkSetAsideVillains verifies The Sinister Six's villain deck: a face-down
// scenario deck that holds exactly the given villains and never discards
// them. No villain starts on the table.
func checkSetAsideVillains(t *testing.T, cat *pack.Catalog, table *game.Table, deckID string, villains []string) {
	t.Helper()
	deck := table.Piles[deckID]
	if deck == nil {
		t.Fatalf("no pile %s", deckID)
	}
	// A scenario deck hides its cards, the top one too unless TopFaceUp.
	if deck.Kind != game.KindScenarioDeck || deck.TopFaceUp {
		t.Errorf("%s = kind %s, top face up %v, want a face-down scenario deck", deckID, deck.Kind, deck.TopFaceUp)
	}
	codes := pileCodes(table, deck.Cards)
	if !slices.Equal(codes, villains) {
		t.Errorf("%s holds %v, want %v", deckID, codes, villains)
	}
	if deck.Discard != "" {
		t.Errorf("%s discards to %q, want nowhere", deckID, deck.Discard)
	}
	for _, c := range table.Cards {
		if c.Zone != game.ZoneTable {
			continue
		}
		if card, _, err := cat.Card(c.Code); err == nil && card.IsVillain() {
			t.Errorf("villain %s starts on the table", c.Code)
		}
	}
}

// samePile tells whether two stages have the same key, label, cards, linked
// deck and shuffle flag.
func samePile(a, b pack.Pile) bool {
	return a.Key == b.Key && a.Label == b.Label && a.Deck == b.Deck && slices.Equal(a.Cards, b.Cards) &&
		a.Shuffle == b.Shuffle
}

// TestEmbeddedMutantGenesis checks the five scenarios of Mutant Genesis,
// played without modular sets: Robert Kelly laid out after Find the Senator
// for the players to attach, Operation Zero Tolerance in play rather than in
// the encounter deck with the Zero Tolerance set Project Wideawake requires,
// the Magneto ally of the campaign set in play on its side B, Mansion
// Attack's villain deck, entering its cards on side A in Standard and side B
// in Expert, and its rooms shuffled after 1A in the main scheme stage, and
// Magneto's Orbital Decay set aside.
func TestEmbeddedMutantGenesis(t *testing.T) {
	cat := packstest.Catalog(t)

	tests := []struct {
		scenario    string
		recommended []string
		// stages are the scenario's stages, in layout order.
		stages []pack.Pile
		// standard and expert are the cards each stage starts on, by stage
		// key, at each difficulty.
		standard map[string]pack.FaceRef
		expert   map[string]pack.FaceRef
		inPlay   []pack.FaceRef
		setAside []string
		sets     []string
		// decks are the scenario decks, standardDecks and expertDecks their
		// start at each difficulty.
		decks         []pack.ScenarioDeck
		standardDecks map[string]pack.DeckStart
		expertDecks   map[string]pack.DeckStart
	}{
		{
			// Robert Kelly lies right after Find the Senator, for the players
			// to attach; no card is set aside.
			scenario:    "sabretooth",
			recommended: []string{"brotherhood", "mystique"},
			stages: []pack.Pile{
				{Key: "villain", Label: "Villain", Cards: []string{"32060", "32061", "32062"}},
				{Key: "scheme", Label: "Main scheme", Cards: []string{"32063", "32064"}},
			},
			standard: map[string]pack.FaceRef{"villain": {Card: "32060"}, "scheme": {Card: "32063"}},
			expert:   map[string]pack.FaceRef{"villain": {Card: "32061"}, "scheme": {Card: "32063"}},
			inPlay:   []pack.FaceRef{{Card: "32065", Face: 0}, {Card: "32066", Face: 0}},
		},
		{
			// The Captive allies wait aside; the Abduction Protocols stay in
			// the encounter deck, for Sentinel's search.
			scenario:    "project_wideawake",
			recommended: []string{"sentinels"},
			stages: []pack.Pile{
				{Key: "villain", Label: "Villain", Cards: []string{"32084", "32085", "32086"}},
				{Key: "scheme", Label: "Main scheme", Cards: []string{"32087"}},
			},
			standard: map[string]pack.FaceRef{"villain": {Card: "32084"}, "scheme": {Card: "32087"}},
			expert:   map[string]pack.FaceRef{"villain": {Card: "32085"}, "scheme": {Card: "32087"}},
			inPlay:   []pack.FaceRef{{Card: "32104", Face: 0}, {Card: "32088", Face: 0}},
			setAside: []string{"32089", "32090", "32091", "32092"},
			sets:     []string{"zero_tolerance"},
		},
		{
			// The Magneto ally lies in the villain row; players hand it to
			// the first player.
			scenario:    "master_mold",
			recommended: []string{"zero_tolerance"},
			stages: []pack.Pile{
				{Key: "villain", Label: "Villain", Cards: []string{"32109", "32110", "32111"}},
				{Key: "scheme", Label: "Main scheme", Cards: []string{"32112", "32113"}},
			},
			standard: map[string]pack.FaceRef{"villain": {Card: "32109"}, "scheme": {Card: "32112"}},
			expert:   map[string]pack.FaceRef{"villain": {Card: "32110"}, "scheme": {Card: "32112"}},
			inPlay:   []pack.FaceRef{{Card: "32172", Face: 1}},
			sets:     []string{"sentinels"},
		},
		{
			// No villain stage: the villains wait in a shuffled deck, for the
			// players to reveal the first one, and the rooms wait in the main
			// scheme stage after 1A, in random order.
			scenario:    "mansion_attack",
			recommended: []string{"mystique"},
			stages: []pack.Pile{{
				Key: "scheme", Label: "Main scheme", Cards: []string{"32125", "32126", "32127", "32128", "32129"},
				Shuffle: true,
			}},
			standard: map[string]pack.FaceRef{"scheme": {Card: "32125"}},
			expert:   map[string]pack.FaceRef{"scheme": {Card: "32125"}},
			inPlay:   []pack.FaceRef{{Card: "32130", Face: 0}},
			sets:     []string{"brotherhood"},
			decks: []pack.ScenarioDeck{
				{
					Key: "villains", Label: "Villains", Cards: []string{"32121", "32122", "32123", "32124"},
					Discard: pack.DiscardNone,
				},
			},
			expertDecks: map[string]pack.DeckStart{"villains": {Face: 1}},
		},
		{
			scenario:    "magneto_villain",
			recommended: []string{"acolytes"},
			stages: []pack.Pile{
				{Key: "villain", Label: "Villain", Cards: []string{"32138", "32139", "32140"}},
				{Key: "scheme", Label: "Main scheme", Cards: []string{"32141", "32142", "32143"}},
			},
			standard: map[string]pack.FaceRef{"villain": {Card: "32138"}, "scheme": {Card: "32141"}},
			expert:   map[string]pack.FaceRef{"villain": {Card: "32139"}, "scheme": {Card: "32141"}},
			inPlay:   []pack.FaceRef{{Card: "32144", Face: 0}},
			setAside: []string{"32145"},
		},
	}

	t.Run("index", func(t *testing.T) {
		for _, tt := range tests {
			ref := scenarioRef(t, cat, tt.scenario)
			if !ref.Supported || ref.SelfContained || ref.Pack != "mut_gen" || !slices.Equal(ref.Sets, tt.sets) ||
				!slices.Equal(ref.Recommended, tt.recommended) {
				t.Errorf("%s ref = %+v, want supported, not self-contained, in pack mut_gen, with sets %v "+
					"and %v recommended", tt.scenario, ref, tt.sets, tt.recommended)
			}
		}
	})

	for _, tt := range tests {
		t.Run(tt.scenario+"/starts", func(t *testing.T) {
			scenario, ok := cat.Scenario(tt.scenario)
			if !ok {
				t.Fatalf("scenario %s not found", tt.scenario)
			}
			if !slices.EqualFunc(scenario.Piles, tt.stages, samePile) {
				t.Errorf("stages = %+v, want %+v", scenario.Piles, tt.stages)
			}
			if !slices.EqualFunc(scenario.Decks, tt.decks, sameScenarioDeck) {
				t.Errorf("decks = %+v, want %+v", scenario.Decks, tt.decks)
			}
			tops := map[pack.Difficulty]map[string]pack.FaceRef{pack.Standard: tt.standard, pack.Expert: tt.expert}
			deckStarts := map[pack.Difficulty]map[string]pack.DeckStart{
				pack.Standard: tt.standardDecks,
				pack.Expert:   tt.expertDecks,
			}
			for difficulty, top := range tops {
				start := scenario.Start[difficulty]
				if !maps.Equal(start.Top, top) {
					t.Errorf("%s tops = %v, want %v", difficulty, start.Top, top)
				}
				if !slices.Equal(start.InPlay, tt.inPlay) {
					t.Errorf("%s in play = %v, want %v", difficulty, start.InPlay, tt.inPlay)
				}
				if !maps.Equal(start.Decks, deckStarts[difficulty]) {
					t.Errorf("%s deck starts = %v, want %v", difficulty, start.Decks, deckStarts[difficulty])
				}
				if len(start.SetAside) != 0 {
					t.Errorf("%s sets aside %v, want nothing beyond the scenario's", difficulty, start.SetAside)
				}
			}
			if !slices.Equal(scenario.SetAside, tt.setAside) {
				t.Errorf("set aside = %v, want %v", scenario.SetAside, tt.setAside)
			}
			if !slices.Equal(scenario.Sets, tt.sets) {
				t.Errorf("sets = %v, want %v", scenario.Sets, tt.sets)
			}
		})

		for _, difficulty := range []pack.Difficulty{pack.Standard, pack.Expert} {
			t.Run(tt.scenario+"/"+string(difficulty), func(t *testing.T) {
				cfg := game.LobbyConfig{Scenario: tt.scenario, Difficulty: difficulty, Modulars: []string{}}
				table := startEmbeddedGame(t, cat, cfg, "01001a").Table

				tops, deckStarts := tt.standard, tt.standardDecks
				if difficulty == pack.Expert {
					tops, deckStarts = tt.expert, tt.expertDecks
				}
				if len(table.Stages) != len(tops) {
					t.Errorf("%d stages, want %d", len(table.Stages), len(tops))
				}
				for key, top := range tops {
					i := slices.IndexFunc(table.Stages, func(s *game.Stage) bool { return s.Key == key })
					if i < 0 {
						t.Errorf("no stage %s", key)
						continue
					}
					current := table.Cards[table.Stages[i].Current]
					if current.Code != top.Card || current.Face != top.Face {
						t.Errorf("stage %s shows %s face %d, want %s face %d",
							key, current.Code, current.Face, top.Card, top.Face)
					}
				}

				// The in-play cards lie on their printed face, without
				// tokens: players place the threat and counters by hand.
				for _, c := range table.Cards {
					i := slices.IndexFunc(tt.inPlay, func(ref pack.FaceRef) bool { return ref.Card == c.Code })
					if i < 0 {
						continue
					}
					if c.Face != tt.inPlay[i].Face || len(c.Tokens) != 0 {
						t.Errorf("%s = face %d, tokens %v, want face %d and no tokens",
							c.Code, c.Face, c.Tokens, tt.inPlay[i].Face)
					}
				}

				for _, stage := range tt.stages {
					checkStageCards(t, table, stage)
				}
				for _, deck := range tt.decks {
					checkFaceDownDeck(t, table, deck, deckStarts[deck.Key], deck.Cards)
				}

				// Each card lies in one place only: a card in play (the one
				// Operation Zero Tolerance among them) or set aside is out of
				// the encounter deck. The stage and deck cards are checked
				// above.
				scenario, _ := cat.Scenario(tt.scenario)
				want := encounterPlaces(t, cat, append([]string{scenario.VillainSet}, tt.sets...))
				for _, stage := range tt.stages {
					for _, code := range stage.Cards {
						delete(want, code)
					}
				}
				for _, deck := range tt.decks {
					for _, code := range deck.Cards {
						delete(want, code)
					}
				}
				for _, ref := range tt.inPlay {
					want[ref.Card] = []string{"table"}
				}
				for _, code := range tt.setAside {
					want[code] = []string{game.PileScenarioAside}
				}
				for code, places := range want {
					if got := placesOf(table, code); !slices.Equal(got, places) {
						t.Errorf("copies of %s lie in %v, want %v", code, got, places)
					}
				}
			})
		}
	}

	// With the sets a lobby would bring, every card of the encounter sets
	// exists exactly as many times as printed.
	for _, tt := range tests {
		for _, difficulty := range []pack.Difficulty{pack.Standard, pack.Expert} {
			t.Run(tt.scenario+"/"+string(difficulty)+"/copies", func(t *testing.T) {
				checkLobbyCopies(t, cat, tt.scenario, difficulty)
			})
		}
	}
}

// checkFaceDownDeck verifies a scenario deck that is not an encounter deck, as
// the villain deck of Mansion Attack or Apocalypse's Prelate deck: it is face
// down, follows its discard rule, enters its cards on the face of its start, and
// holds the cards with the given codes, one copy of each, none in play.
func checkFaceDownDeck(
	t *testing.T, table *game.Table, deck pack.ScenarioDeck, start pack.DeckStart, cards []string,
) {
	t.Helper()
	id := "sdeck:" + deck.Key
	discard := map[pack.DiscardRule]string{
		pack.DiscardNone:   "",
		pack.DiscardBottom: id,
		pack.DiscardOwner:  game.PileEncounterDiscard,
		pack.DiscardOwn:    "sdisc:" + deck.Key,
	}[deck.Discard]
	pile := table.Piles[id]
	if pile == nil {
		t.Fatalf("no pile %s", id)
	}
	if pile.Kind != game.KindScenarioDeck || pile.TopFaceUp || pile.Discard != discard || pile.Face != start.Face {
		t.Errorf("%s = kind %s, top face up %v, discard %q, face %d, want a face-down scenario deck "+
			"with discard %q, entering its cards on face %d",
			id, pile.Kind, pile.TopFaceUp, pile.Discard, pile.Face, discard, start.Face)
	}
	if len(pile.Cards) != len(cards) {
		t.Errorf("%s holds %d cards, want %d", id, len(pile.Cards), len(cards))
	}
	for _, code := range cards {
		if places := placesOf(table, code); !slices.Equal(places, []string{id}) {
			t.Errorf("copies of %s lie in %v, want one in %s", code, places, id)
		}
	}
}

// checkStageCards verifies the cards of stage on the table: the stage holds
// them in the listed order, or with the first one first and the others in any
// order when the stage shuffles them; every card but the one the stage shows
// waits in the stage zone, and no card lies under the one it shows.
func checkStageCards(t *testing.T, table *game.Table, stage pack.Pile) {
	t.Helper()
	i := slices.IndexFunc(table.Stages, func(s *game.Stage) bool { return s.Key == stage.Key })
	if i < 0 {
		t.Fatalf("no stage %s", stage.Key)
	}
	current := table.Stages[i].Current
	var codes []string
	for _, id := range table.Stages[i].Cards {
		c := table.Cards[id]
		codes = append(codes, c.Code)
		if id != current && c.Zone != game.ZoneStage {
			t.Errorf("%s of stage %s lies in zone %s, want the stage zone", c.Code, stage.Key, c.Zone)
		}
	}
	switch {
	case !stage.Shuffle && !slices.Equal(codes, stage.Cards):
		t.Errorf("stage %s holds %v, want %v", stage.Key, codes, stage.Cards)
	case stage.Shuffle && (len(codes) == 0 || codes[0] != stage.Cards[0] ||
		!slices.Equal(slices.Sorted(slices.Values(codes)), slices.Sorted(slices.Values(stage.Cards)))):
		t.Errorf("stage %s holds %v, want %s first, then the others of %v in any order",
			stage.Key, codes, stage.Cards[0], stage.Cards)
	}
	if under := tuckedUnder(table, current); under != nil {
		t.Errorf("%s lies under stage %s, want no card", under.Code, stage.Key)
	}
}

// tuckedUnder returns the table card tucked directly under the card with the
// given id, or nil.
func tuckedUnder(table *game.Table, id string) *game.Card {
	for _, c := range table.Cards {
		if c.Parent == id {
			return c
		}
	}
	return nil
}

// deckContents returns the codes of the cards each of decks must hold, by deck
// key, when the host picked the given modular sets: the cards the deck lists,
// its modular cards of the picked sets, and the cards it drew, which left the
// deck they come from. It checks on table that a deck drew one card of each
// group.
func deckContents(
	t *testing.T, cat *pack.Catalog, table *game.Table, decks []pack.ScenarioDeck, modulars []string,
) map[string][]string {
	t.Helper()
	contents := map[string][]string{}
	for _, deck := range decks {
		contents[deck.Key] = slices.Clone(deck.Cards)
		for _, code := range deck.ModularCards {
			card, _, err := cat.Card(code)
			if err != nil {
				t.Fatal(err)
			}
			if slices.Contains(modulars, card.Set) {
				contents[deck.Key] = append(contents[deck.Key], code)
			}
		}
	}
	for _, deck := range decks {
		if deck.Drawn == nil {
			continue
		}
		id, from := "sdeck:"+deck.Key, deck.Drawn.From
		for _, group := range deck.Drawn.OneOf {
			var drawn []string
			for _, code := range group {
				if slices.Contains(placesOf(table, code), id) {
					drawn = append(drawn, code)
				}
			}
			if len(drawn) != 1 {
				t.Errorf("%s drew %v, want one card of %v", id, drawn, group)
			}
			contents[deck.Key] = append(contents[deck.Key], drawn...)
			contents[from] = slices.DeleteFunc(contents[from], func(code string) bool {
				return slices.Contains(drawn, code)
			})
		}
	}
	return contents
}

// sameScenarioDeck tells whether two scenario decks have the same key, label,
// cards, modular cards, drawn cards, sets and rules.
func sameScenarioDeck(a, b pack.ScenarioDeck) bool {
	return a.Key == b.Key && a.Label == b.Label && slices.Equal(a.Cards, b.Cards) && slices.Equal(a.Sets, b.Sets) &&
		slices.Equal(a.ModularCards, b.ModularCards) && reflect.DeepEqual(a.Drawn, b.Drawn) && a.Discard == b.Discard &&
		a.Ordered == b.Ordered && a.Encounter == b.Encounter && a.Compact == b.Compact
}

// TestEmbeddedMojoMania checks the three scenarios of Mojo Mania: their stages,
// the cards they start in play, their recommended sets, Spiral's Show deck of
// Cornered! and the environments of the picked modular sets, and the modular
// sets Mojo sets aside.
func TestEmbeddedMojoMania(t *testing.T) {
	cat := packstest.Catalog(t)

	tests := []struct {
		scenario      string
		recommended   []string
		stages        []pack.Pile
		standard      pack.FaceRef // the villain at each difficulty
		expert        pack.FaceRef
		scheme        string
		inPlay        []pack.FaceRef
		decks         []pack.ScenarioDeck
		modularsAside bool
		// show lists the sorted codes of the Show deck with the recommended sets.
		show []string
	}{
		{
			// MaGog is one card, side A in Standard and side B in Expert.
			scenario:    "magog",
			recommended: []string{"crime"},
			stages: []pack.Pile{
				{Key: "villain", Label: "Villain", Cards: []string{"39001"}},
				{Key: "scheme", Label: "Main scheme", Cards: []string{"39002"}},
			},
			standard: pack.FaceRef{Card: "39001", Face: 0},
			expert:   pack.FaceRef{Card: "39001", Face: 1},
			scheme:   "39002",
			inPlay:   []pack.FaceRef{{Card: "39003", Face: 0}, {Card: "39004", Face: 0}},
		},
		{
			scenario:    "spiral",
			recommended: []string{"crime", "fantasy", "horror"},
			stages: []pack.Pile{
				{Key: "villain", Label: "Villain", Cards: []string{"39012", "39013", "39014"}},
				{Key: "scheme", Label: "Main scheme", Cards: []string{"39015"}},
			},
			standard: pack.FaceRef{Card: "39012", Face: 0},
			expert:   pack.FaceRef{Card: "39013", Face: 0},
			scheme:   "39015",
			inPlay:   []pack.FaceRef{{Card: "39016", Face: 0}},
			decks: []pack.ScenarioDeck{{
				Key: "show", Label: "Show", Cards: []string{"39017"},
				ModularCards: []string{"39035", "39041", "39047", "39053", "39060", "39066"},
				Discard:      pack.DiscardBottom,
			}},
			show: []string{"39017", "39035", "39041", "39047"},
		},
		{
			scenario:    "mojo",
			recommended: []string{"crime", "fantasy"},
			stages: []pack.Pile{
				{Key: "villain", Label: "Villain", Cards: []string{"39022", "39023", "39024"}},
				{Key: "scheme", Label: "Main scheme", Cards: []string{"39025"}},
			},
			standard:      pack.FaceRef{Card: "39022", Face: 0},
			expert:        pack.FaceRef{Card: "39023", Face: 0},
			scheme:        "39025",
			inPlay:        []pack.FaceRef{{Card: "39026", Face: 0}},
			modularsAside: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.scenario+"/starts", func(t *testing.T) {
			ref := scenarioRef(t, cat, tt.scenario)
			if !ref.Supported || ref.SelfContained || ref.Pack != "mojo" || len(ref.Sets) != 0 ||
				!slices.Equal(ref.Recommended, tt.recommended) {
				t.Errorf("ref = %+v, want supported, not self-contained, in pack mojo, with no sets and %v recommended",
					ref, tt.recommended)
			}
			scenario, ok := cat.Scenario(tt.scenario)
			if !ok {
				t.Fatalf("scenario %s not found", tt.scenario)
			}
			if !slices.EqualFunc(scenario.Piles, tt.stages, samePile) {
				t.Errorf("stages = %+v, want %+v", scenario.Piles, tt.stages)
			}
			if !slices.EqualFunc(scenario.Decks, tt.decks, sameScenarioDeck) {
				t.Errorf("decks = %+v, want %+v", scenario.Decks, tt.decks)
			}
			if scenario.ModularsAside != tt.modularsAside || len(scenario.SetAside) != 0 {
				t.Errorf("modulars aside %t, set aside %v, want %t and no card",
					scenario.ModularsAside, scenario.SetAside, tt.modularsAside)
			}
		})

		for difficulty, villain := range map[pack.Difficulty]pack.FaceRef{
			pack.Standard: tt.standard,
			pack.Expert:   tt.expert,
		} {
			t.Run(tt.scenario+"/"+string(difficulty), func(t *testing.T) {
				// With the sets a lobby would bring, every card of the
				// encounter sets exists exactly as many times as printed.
				table := checkLobbyCopies(t, cat, tt.scenario, difficulty)

				for _, stage := range tt.stages {
					checkStageCards(t, table, stage)
				}
				shown := map[string]pack.FaceRef{}
				for _, stage := range table.Stages {
					current := table.Cards[stage.Current]
					shown[stage.Key] = pack.FaceRef{Card: current.Code, Face: current.Face}
				}
				wantShown := map[string]pack.FaceRef{"villain": villain, "scheme": {Card: tt.scheme, Face: 0}}
				if !maps.Equal(shown, wantShown) {
					t.Errorf("stages show %v, want %v", shown, wantShown)
				}

				// Each card of the villain set and of the modular sets lies in
				// one place only; the stage cards are checked above.
				want := encounterPlaces(t, cat, append([]string{tt.scenario}, tt.recommended...))
				for _, stage := range tt.stages {
					for _, code := range stage.Cards {
						delete(want, code)
					}
				}
				for _, ref := range tt.inPlay {
					want[ref.Card] = []string{"table"}
				}
				for _, code := range tt.show {
					want[code] = []string{"sdeck:show"}
				}
				if tt.modularsAside {
					for _, setCode := range tt.recommended {
						set, _ := cat.Set(setCode)
						for _, code := range set.Cards {
							want[code] = slices.Repeat([]string{"saside:" + setCode}, len(want[code]))
						}
					}
				}
				for code, places := range want {
					if got := placesOf(table, code); !slices.Equal(got, places) {
						t.Errorf("copies of %s lie in %v, want %v", code, got, places)
					}
				}
				for _, c := range table.Cards {
					i := slices.IndexFunc(tt.inPlay, func(ref pack.FaceRef) bool { return ref.Card == c.Code })
					if i >= 0 && (c.Face != tt.inPlay[i].Face || len(c.Tokens) != 0) {
						t.Errorf("%s = face %d, tokens %v, want face %d and no tokens",
							c.Code, c.Face, c.Tokens, tt.inPlay[i].Face)
					}
				}

				show := table.Piles["sdeck:show"]
				if len(tt.show) == 0 {
					if show != nil {
						t.Errorf("Show deck = %+v, want none", show)
					}
					return
				}
				if show == nil {
					t.Fatal("no Show deck")
				}
				if show.Kind != game.KindScenarioDeck || show.Label != "Show" || show.Discard != show.ID {
					t.Errorf("Show deck = %+v, want a scenario deck that discards to its bottom", show)
				}
				if got := pileCodes(table, show.Cards); !slices.Equal(got, tt.show) {
					t.Errorf("Show deck holds %v, want %v", got, tt.show)
				}
			})
		}
	}
}

// TestEmbeddedNextEvolution checks the five scenarios of NeXt Evolution: their
// stages, the cards they start in play and set aside, the Marauders' villain
// deck, entering its cards on side A in Standard and side B in Expert, Hope
// Summers in play with the set that brings her, and the three sets Mister
// Sinister sets aside whole, their Setup card included.
func TestEmbeddedNextEvolution(t *testing.T) {
	const hopeSummers = "40130"
	cat := packstest.Catalog(t)
	villainDeck := []pack.ScenarioDeck{{
		Key: "villains", Label: "Villains",
		Cards:   []string{"40070", "40071", "40072", "40073", "40074", "40075", "40076"},
		Discard: pack.DiscardNone,
	}}
	expertVillains := map[string]pack.DeckStart{"villains": {Face: 1}}

	tests := []scenarioSetup{
		{
			// Routed has a Standard side and an Expert side.
			scenario:    "morlock_siege",
			recommended: []string{"military_grade", "mutant_slayers"},
			stages:      []pack.Pile{{Key: "scheme", Label: "Main scheme", Cards: []string{"40077", "40078"}}},
			levels: map[pack.Difficulty]setupLevel{
				pack.Standard: {
					tops:   map[string]pack.FaceRef{"scheme": {Card: "40077"}},
					inPlay: []pack.FaceRef{{Card: "40081", Face: 0}},
				},
				pack.Expert: {
					tops:   map[string]pack.FaceRef{"scheme": {Card: "40077"}},
					inPlay: []pack.FaceRef{{Card: "40081", Face: 1}},
					decks:  expertVillains,
				},
			},
			setAside: []string{"40080", "40079", "40079", "40079", "40079"},
			decks:    villainDeck,
		},
		{
			scenario:    "on_the_run",
			recommended: []string{"military_grade", "nasty_boys"},
			stages:      []pack.Pile{{Key: "scheme", Label: "Main scheme", Cards: []string{"40103", "40104"}}},
			levels: map[pack.Difficulty]setupLevel{
				pack.Standard: {
					tops:   map[string]pack.FaceRef{"scheme": {Card: "40103"}},
					inPlay: []pack.FaceRef{{Card: "40105", Face: 0, With: "scheme"}},
				},
				pack.Expert: {
					tops:   map[string]pack.FaceRef{"scheme": {Card: "40103"}},
					inPlay: []pack.FaceRef{{Card: "40105", Face: 0, With: "scheme"}},
					decks:  expertVillains,
				},
			},
			sets:  []string{"mutant_slayers"},
			decks: villainDeck,
		},
		{
			scenario:    "juggernaut",
			recommended: []string{"black_tom_cassidy"},
			stages: []pack.Pile{
				{Key: "villain", Label: "Villain", Cards: []string{"40118", "40119", "40120"}},
				{Key: "scheme", Label: "Main scheme", Cards: []string{"40121"}},
			},
			levels: map[pack.Difficulty]setupLevel{
				pack.Standard: {
					tops:   map[string]pack.FaceRef{"villain": {Card: "40118"}, "scheme": {Card: "40121"}},
					inPlay: []pack.FaceRef{{Card: "40122", Face: 0, With: "villain"}},
				},
				pack.Expert: {
					tops:   map[string]pack.FaceRef{"villain": {Card: "40119"}, "scheme": {Card: "40121"}},
					inPlay: []pack.FaceRef{{Card: "40122", Face: 0, With: "villain"}},
				},
			},
			sets:       []string{"hope_summers"},
			setsInPlay: []pack.FaceRef{{Card: hopeSummers}},
		},
		{
			// The main schemes stay in printed order: players pick the random
			// stage 2 cards by hand.
			scenario:    "mister_sinister",
			recommended: []string{"nasty_boys"},
			stages: []pack.Pile{
				{Key: "villain", Label: "Villain", Cards: []string{"40136", "40137", "40138"}},
				{
					Key: "scheme", Label: "Main scheme",
					Cards: []string{"40139", "40140", "40141", "40142", "40143"},
				},
			},
			levels: map[pack.Difficulty]setupLevel{
				pack.Standard: {
					tops: map[string]pack.FaceRef{"villain": {Card: "40136"}, "scheme": {Card: "40139"}},
				},
				pack.Expert: {
					tops: map[string]pack.FaceRef{"villain": {Card: "40137"}, "scheme": {Card: "40139"}},
				},
			},
			sets:       []string{"hope_summers"},
			setsInPlay: []pack.FaceRef{{Card: hopeSummers}},
			setsAside:  []string{"flight", "super_strength", "telepathy"},
		},
		{
			scenario:    "stryfe",
			recommended: []string{"extreme_measures", "mutant_insurrection"},
			stages: []pack.Pile{
				{Key: "villain", Label: "Villain", Cards: []string{"40163", "40164", "40165"}},
				{Key: "scheme", Label: "Main scheme", Cards: []string{"40166", "40167"}},
			},
			levels: map[pack.Difficulty]setupLevel{
				pack.Standard: {
					tops:   map[string]pack.FaceRef{"villain": {Card: "40163"}, "scheme": {Card: "40166"}},
					inPlay: []pack.FaceRef{{Card: "40168", Face: 0}},
				},
				pack.Expert: {
					tops:   map[string]pack.FaceRef{"villain": {Card: "40164"}, "scheme": {Card: "40166"}},
					inPlay: []pack.FaceRef{{Card: "40168", Face: 0}},
				},
			},
			sets:       []string{"hope_summers"},
			setsInPlay: []pack.FaceRef{{Card: hopeSummers}},
		},
	}

	checkScenarioSetups(t, cat, "next_evol", tests)
}

// TestEmbeddedAgeOfApocalypse checks the five scenarios of Age of Apocalypse:
// their stages, the Four Horsemen in a random order, the cards they start in
// play and set aside, Apocalypse's Prelate deck, the three sets Dark Beast sets
// aside whole, and the Setup cards of the pack's modular sets.
func TestEmbeddedAgeOfApocalypse(t *testing.T) {
	cat := packstest.Catalog(t)
	genePool := pack.FaceRef{Card: "45071"}
	horsemen := []string{"war", "famine", "pestilence", "death"}
	// horsemenTops is the start of the Four Horsemen with every villain on face.
	horsemenTops := func(face int) map[string]pack.FaceRef {
		return map[string]pack.FaceRef{
			"war": {Card: "45081", Face: face}, "famine": {Card: "45082", Face: face},
			"pestilence": {Card: "45083", Face: face}, "death": {Card: "45084", Face: face},
			"scheme": {Card: "45085"},
		}
	}
	prelatesOnFace1 := map[string]pack.DeckStart{"prelates": {Face: 1}}

	checkScenarioSetups(t, cat, "aoa", []scenarioSetup{
		{
			scenario:    "unus",
			recommended: []string{"dystopian_nightmare"},
			stages: []pack.Pile{
				{Key: "villain", Label: "Villain", Cards: []string{"45059", "45060", "45061"}},
				{Key: "scheme", Label: "Main scheme", Cards: []string{"45062"}},
			},
			levels: map[pack.Difficulty]setupLevel{
				pack.Standard: {tops: map[string]pack.FaceRef{"villain": {Card: "45059"}, "scheme": {Card: "45062"}}},
				pack.Expert:   {tops: map[string]pack.FaceRef{"villain": {Card: "45060"}, "scheme": {Card: "45062"}}},
			},
			sets:       []string{"infinites"},
			setsInPlay: []pack.FaceRef{genePool},
		},
		{
			// The four side schemes stay in the encounter deck: players find the
			// random ones by hand.
			scenario:    "four_horsemen",
			recommended: []string{"dystopian_nightmare", "hounds"},
			stages: []pack.Pile{
				{Key: "war", Label: "War", Cards: []string{"45081"}},
				{Key: "famine", Label: "Famine", Cards: []string{"45082"}},
				{Key: "pestilence", Label: "Pestilence", Cards: []string{"45083"}},
				{Key: "death", Label: "Death", Cards: []string{"45084"}},
				{Key: "scheme", Label: "Main scheme", Cards: []string{"45085"}},
			},
			shuffleStages: horsemen,
			active:        "war",
			levels: map[pack.Difficulty]setupLevel{
				pack.Standard: {tops: horsemenTops(0)},
				pack.Expert:   {tops: horsemenTops(1)},
			},
		},
		{
			// Card 45101 is Apocalypse I and II, card 45102 III and IV.
			scenario:    "apocalypse",
			recommended: []string{"dark_riders", "infinites"},
			stages: []pack.Pile{
				{Key: "villain", Label: "Villain", Cards: []string{"45101", "45102"}},
				{Key: "scheme", Label: "Main scheme", Cards: []string{"45103"}},
			},
			levels: map[pack.Difficulty]setupLevel{
				pack.Standard: {
					tops:   map[string]pack.FaceRef{"villain": {Card: "45101", Face: 1}, "scheme": {Card: "45103"}},
					inPlay: []pack.FaceRef{{Card: "45104"}},
					decks:  prelatesOnFace1,
				},
				pack.Expert: {
					tops:   map[string]pack.FaceRef{"villain": {Card: "45102"}, "scheme": {Card: "45103"}},
					inPlay: []pack.FaceRef{{Card: "45104"}},
					decks:  prelatesOnFace1,
				},
			},
			setAside:   []string{"45105"},
			setsInPlay: []pack.FaceRef{genePool},
			decks: []pack.ScenarioDeck{{
				Key: "prelates", Label: "Prelate",
				Cards:   []string{"45179", "45180", "45181", "45182", "45183"},
				Discard: pack.DiscardNone,
			}},
		},
		{
			// High-Tech Goggles stay in the encounter deck in Standard.
			scenario:    "dark_beast",
			recommended: []string{"dystopian_nightmare"},
			stages: []pack.Pile{
				{Key: "villain", Label: "Villain", Cards: []string{"45118", "45119", "45120"}},
				{Key: "scheme", Label: "Main scheme", Cards: []string{"45121"}},
			},
			levels: map[pack.Difficulty]setupLevel{
				pack.Standard: {tops: map[string]pack.FaceRef{"villain": {Card: "45118"}, "scheme": {Card: "45121"}}},
				pack.Expert: {
					tops:   map[string]pack.FaceRef{"villain": {Card: "45119"}, "scheme": {Card: "45121"}},
					inPlay: []pack.FaceRef{{Card: "45122", With: "villain"}},
				},
			},
			setsAside: []string{"blue_moon", "genosha", "savage_land"},
		},
		{
			scenario:    "en_sabah_nur",
			recommended: []string{"celestial_tech", "clan_akkaba"},
			stages: []pack.Pile{
				{Key: "villain", Label: "Villain", Cards: []string{"45184", "45185", "45186"}},
				{Key: "scheme", Label: "Main scheme", Cards: []string{"45147", "45148"}},
			},
			levels: map[pack.Difficulty]setupLevel{
				pack.Standard: {tops: map[string]pack.FaceRef{"villain": {Card: "45184"}, "scheme": {Card: "45147"}}},
				pack.Expert:   {tops: map[string]pack.FaceRef{"villain": {Card: "45185"}, "scheme": {Card: "45147"}}},
			},
			setsInPlay: []pack.FaceRef{{Card: "45163"}},
		},
	})

	for _, difficulty := range []pack.Difficulty{pack.Standard, pack.Expert} {
		t.Run("four_horsemen/"+string(difficulty)+"/order", func(t *testing.T) {
			cfg := game.DefaultConfig(cat, "four_horsemen")
			cfg.Difficulty = difficulty
			orders := map[string]bool{}
			for seed := range uint64(200) {
				table := startSeededDecks(t, cat, cfg, seed, game.DeckChoice{Name: "Deck", Hero: "01001a"}).Table
				orders[strings.Join(checkHorsemenRow(t, table, horsemen), " ")] = true
			}
			if len(orders) != 24 {
				t.Errorf("the villains lie in %d orders over the seeds, want all 24", len(orders))
			}
		})
	}

	t.Run("Heart of the Empire is one card", func(t *testing.T) {
		for i, code := range []string{"45104a", "45104b"} {
			card, face, err := cat.Card(code)
			if err != nil {
				t.Fatal(err)
			}
			if card.Code != "45104" || face != i || len(card.Faces) != 2 ||
				card.Faces[0].Name != "Heart of the Empire" || card.Faces[1].Name != "The Towering Citadel" {
				t.Errorf("%s = face %d of %+v, want face %d of Heart of the Empire / The Towering Citadel",
					code, face, card, i)
			}
		}
	})

	// The Prelates' cards have an Overseer on the other side, not a back: only
	// Apocalypse uses them.
	t.Run("prelates are not offered", func(t *testing.T) {
		if set, ok := cat.Set("prelates"); !ok || !set.Unlisted {
			t.Errorf("set prelates = %+v, want unlisted", set)
		}
		if slices.ContainsFunc(cat.Index().Sets, func(ref pack.SetRef) bool { return ref.Code == "prelates" }) {
			t.Error("set prelates is in the index")
		}
	})

	// Picked as a modular set, each set starts its Setup card in play.
	setupCards := map[string]string{
		"infinites": "45071", "clan_akkaba": "45163", "savage_land": "45127", "genosha": "45133", "blue_moon": "45139",
	}
	for setCode, setupCard := range setupCards {
		checkModularSetupCards(t, cat, setCode, setupCard)
	}
}

// checkModularSetupCards checks that the set setCode, picked as a modular set of
// Rhino, starts the cards setupCards in play at both difficulties and the
// others in the encounter deck.
func checkModularSetupCards(t *testing.T, cat *pack.Catalog, setCode string, setupCards ...string) {
	t.Helper()
	checkModularCardPlaces(t, cat, setCode, "table", setupCards...)
}

// checkModularCardPlaces checks that the set setCode, picked as a modular set of
// Rhino, starts the cards codes in the given place, as placesOf reports it, at
// both difficulties and the others in the encounter deck.
func checkModularCardPlaces(t *testing.T, cat *pack.Catalog, setCode, place string, codes ...string) {
	t.Helper()
	for _, difficulty := range []pack.Difficulty{pack.Standard, pack.Expert} {
		t.Run("modular "+setCode+"/"+string(difficulty), func(t *testing.T) {
			cfg := game.DefaultConfig(cat, "rhino")
			cfg.Difficulty = difficulty
			cfg.Modulars = []string{setCode}
			table := startEmbeddedGame(t, cat, cfg, "01001a").Table

			places := encounterPlaces(t, cat, []string{setCode})
			for _, code := range codes {
				places[code] = []string{place}
			}
			for code, want := range places {
				if got := placesOf(table, code); !slices.Equal(got, want) {
					t.Errorf("copies of %s lie in %v, want %v", code, got, want)
				}
			}
		})
	}
}

// TestEmbeddedAgentsOfShield checks the five scenarios of Agents of
// S.H.I.E.L.D.: their stages, the cards they start in play and set aside,
// M.O.D.O.K.'s two decks, the Thunderbolts deck of the picked modular sets,
// Baron Zemo's hidden evidence, and the S.H.I.E.L.D. Executive Board in play.
func TestEmbeddedAgentsOfShield(t *testing.T) {
	cat := packstest.Catalog(t)
	board := []string{"50181", "50182", "50183"}
	means := []string{"50185", "50186", "50187"}
	motives := []string{"50188", "50189", "50190"}
	opportunities := []string{"50191", "50192", "50193"}
	evidence := slices.Concat(means, motives, opportunities)
	// tops is a start with the given faces of the villain and of the first main scheme.
	tops := func(villain pack.FaceRef, scheme string) map[string]pack.FaceRef {
		return map[string]pack.FaceRef{"villain": villain, "scheme": {Card: scheme}}
	}

	checkScenarioSetups(t, cat, "aos", []scenarioSetup{
		{
			scenario:    "black_widow_villain",
			recommended: []string{"a.i.m._abduction", "a.i.m._science"},
			stages: []pack.Pile{
				{Key: "villain", Label: "Villain", Cards: []string{"50064", "50065", "50066"}},
				{Key: "scheme", Label: "Main scheme", Cards: []string{"50067"}},
			},
			levels: map[pack.Difficulty]setupLevel{
				pack.Standard: {tops: tops(pack.FaceRef{Card: "50064"}, "50067")},
				pack.Expert:   {tops: tops(pack.FaceRef{Card: "50065"}, "50067")},
			},
		},
		{
			scenario:    "batroc",
			recommended: []string{"a.i.m._science", "batrocs_brigade"},
			stages: []pack.Pile{
				{Key: "villain", Label: "Villain", Cards: []string{"50086"}},
				{Key: "scheme", Label: "Main scheme", Cards: []string{"50087", "50088", "50089"}},
			},
			levels: map[pack.Difficulty]setupLevel{
				pack.Standard: {
					tops:   tops(pack.FaceRef{Card: "50086", Face: 0}, "50087"),
					inPlay: []pack.FaceRef{{Card: "50090"}},
				},
				pack.Expert: {
					tops:   tops(pack.FaceRef{Card: "50086", Face: 1}, "50087"),
					inPlay: []pack.FaceRef{{Card: "50090"}},
				},
			},
			setAside: []string{"50091", "50091", "50091", "50091"},
		},
		{
			// Players reveal the first Holding Cell and Adaptoid environments.
			scenario:    "m.o.d.o.k.",
			recommended: []string{"scientist_supreme"},
			stages: []pack.Pile{
				{Key: "villain", Label: "Villain", Cards: []string{"50103"}},
				{Key: "scheme", Label: "Main scheme", Cards: []string{"50104"}},
			},
			levels: map[pack.Difficulty]setupLevel{
				pack.Standard: {tops: tops(pack.FaceRef{Card: "50103", Face: 0}, "50104")},
				pack.Expert:   {tops: tops(pack.FaceRef{Card: "50103", Face: 1}, "50104")},
			},
			decks: []pack.ScenarioDeck{
				{
					Key: "cells", Label: "Holding Cell",
					Cards: []string{"50105", "50106", "50107", "50108"}, Discard: pack.DiscardBottom,
				},
				{
					Key: "upgrades", Label: "Adaptoid environment",
					Cards: []string{"50109", "50110", "50111", "50112"}, Discard: pack.DiscardNone,
				},
			},
		},
		{
			// The modular cards are the Elite Thunderbolt minions of every
			// modular set, traits the packs do not hold. Jolt, of the villain
			// set, is not Elite: she stays in the encounter deck.
			scenario:    "thunderbolts",
			recommended: []string{"gravitational_pull", "hard_sound"},
			stages: []pack.Pile{
				{Key: "villain", Label: "Villain", Cards: []string{"50129"}},
				{Key: "scheme", Label: "Main scheme", Cards: []string{"50130"}},
			},
			levels: map[pack.Difficulty]setupLevel{
				pack.Standard: {
					tops:   tops(pack.FaceRef{Card: "50129", Face: 0}, "50130"),
					inPlay: []pack.FaceRef{{Card: "50131"}},
				},
				pack.Expert: {
					tops:   tops(pack.FaceRef{Card: "50129", Face: 1}, "50130"),
					inPlay: []pack.FaceRef{{Card: "50131"}},
				},
			},
			decks: []pack.ScenarioDeck{{
				Key: "thunderbolts", Label: "Thunderbolts",
				ModularCards: []string{
					"50139", "50143", "50148", "50152", "50156", "50161", "51039", "52035", "53038", "54034", "57022",
				},
			}},
		},
		{
			scenario:    "baron_zemo",
			recommended: []string{"s.h.i.e.l.d.", "scientist_supreme"},
			stages: []pack.Pile{
				{Key: "villain", Label: "Villain", Cards: []string{"50165", "50166"}},
				{Key: "scheme", Label: "Main scheme", Cards: []string{"50167", "50168", "50169"}},
			},
			levels: map[pack.Difficulty]setupLevel{
				pack.Standard: {tops: tops(pack.FaceRef{Card: "50165"}, "50167")},
				pack.Expert:   {tops: tops(pack.FaceRef{Card: "50166"}, "50167")},
			},
			sets:       []string{"s.h.i.e.l.d._executive_board"},
			setsInPlay: []pack.FaceRef{{Card: board[0]}, {Card: board[1]}, {Card: board[2]}},
			decks: []pack.ScenarioDeck{
				{Key: "shield", Label: "S.H.I.E.L.D. evidence", Cards: evidence, Discard: pack.DiscardNone},
				{
					Key: "aim", Label: "A.I.M. evidence", Discard: pack.DiscardNone,
					Drawn: &pack.DrawnCards{From: "shield", OneOf: [][]string{means, motives, opportunities}},
				},
			},
		},
	})

	for _, difficulty := range []pack.Difficulty{pack.Standard, pack.Expert} {
		t.Run("thunderbolts/"+string(difficulty)+"/decks", func(t *testing.T) {
			tests := []struct {
				modulars []string
				want     []string // the sorted codes of the Thunderbolts deck
			}{
				{[]string{"gravitational_pull", "hard_sound"}, []string{"50139", "50143"}},
				// Whiteout, of another pack, brings Blizzard.
				{[]string{"gravitational_pull", "hard_sound", "whiteout"}, []string{"50139", "50143", "54034"}},
			}
			for _, tt := range tests {
				cfg := game.DefaultConfig(cat, "thunderbolts")
				cfg.Difficulty = difficulty
				cfg.Modulars = tt.modulars
				table := startEmbeddedGame(t, cat, cfg, "01001a").Table

				if got := pileCodes(table, table.Piles["sdeck:thunderbolts"].Cards); !slices.Equal(got, tt.want) {
					t.Errorf("with %v, the Thunderbolts deck holds %v, want %v", tt.modulars, got, tt.want)
				}
				places := encounterPlaces(t, cat, append([]string{"thunderbolts"}, tt.modulars...))
				for _, code := range tt.want {
					places[code] = []string{"sdeck:thunderbolts"}
				}
				for _, code := range []string{"50129", "50130", "50131"} { // villain, main scheme and environment
					places[code] = []string{"table"}
				}
				for code, want := range places {
					if got := placesOf(table, code); !slices.Equal(got, want) {
						t.Errorf("with %v, copies of %s lie in %v, want %v", tt.modulars, code, got, want)
					}
				}
			}
		})

		t.Run("baron_zemo/"+string(difficulty)+"/evidence", func(t *testing.T) {
			cfg := game.DefaultConfig(cat, "baron_zemo")
			cfg.Difficulty = difficulty
			combinations := map[string]bool{}
			for seed := range uint64(300) {
				table := startSeededDecks(t, cat, cfg, seed, game.DeckChoice{Name: "Deck", Hero: "01001a"}).Table
				aim := pileCodes(table, table.Piles["sdeck:aim"].Cards)
				combinations[strings.Join(aim, " ")] = true

				// Sorted by code, the means come first, then the motive.
				if len(aim) != 3 || !slices.Contains(means, aim[0]) || !slices.Contains(motives, aim[1]) ||
					!slices.Contains(opportunities, aim[2]) {
					t.Fatalf("seed %d: the A.I.M. deck holds %v, want a means, a motive and an opportunity", seed, aim)
				}
				others := slices.DeleteFunc(slices.Clone(evidence), func(code string) bool {
					return slices.Contains(aim, code)
				})
				if got := pileCodes(table, table.Piles["sdeck:shield"].Cards); !slices.Equal(got, others) {
					t.Errorf("seed %d: the S.H.I.E.L.D. deck holds %v, want %v", seed, got, others)
				}
				for _, code := range board {
					if got := placesOf(table, code); !slices.Equal(got, []string{"table"}) {
						t.Errorf("seed %d: copies of %s lie in %v, want one in play", seed, code, got)
					}
				}
			}
			if len(combinations) != 27 {
				t.Errorf("the A.I.M. deck holds %d combinations over the seeds, want all 27", len(combinations))
			}
		})
	}

	t.Run("evidence types", func(t *testing.T) {
		for faceType, codes := range map[string][]string{
			"evidence_means": means, "evidence_motive": motives, "evidence_opportunity": opportunities,
		} {
			for _, code := range codes {
				card, _, err := cat.Card(code)
				if err != nil {
					t.Fatal(err)
				}
				if got := card.Faces[0].Type; got != faceType {
					t.Errorf("%s is of type %s, want %s", code, got, faceType)
				}
			}
		}
	})

	checkModularSetupCards(t, cat, "s.h.i.e.l.d._executive_board", board...)
}

// TestEmbeddedTricksterTakeover checks the two scenarios of Trickster Takeover:
// their stages, the cards they start in play and set aside, Enchantress's
// Hypnotic Gaze deck, God of Lies' Intense Focus, in play in Expert only, its
// rules card, Shatter the Illusion, set aside at both difficulties, and the
// Linked allies of Trickster Magic set aside wherever its set is used.
func TestEmbeddedTricksterTakeover(t *testing.T) {
	cat := packstest.Catalog(t)
	linkedAllies := []string{"55063", "55064", "55065", "55066"}
	enchantressTops := func(villain string) map[string]pack.FaceRef {
		return map[string]pack.FaceRef{"villain": {Card: villain}, "scheme": {Card: "55004"}}
	}
	// Players pick the random Avatar of Loki by hand.
	godOfLiesTops := map[string]pack.FaceRef{
		"avatar": {Card: "55029"}, "scheme": {Card: "55033"}, "loki": {Card: "55027"}, "worlds": {Card: "55028"},
	}
	synergies := []pack.FaceRef{{Card: "55052"}, {Card: "55053"}, {Card: "55054"}, {Card: "55055"}}
	intenseFocus := pack.FaceRef{Card: "55034", With: "avatar"}

	checkScenarioSetups(t, cat, "tt", []scenarioSetup{
		{
			// Each player takes a Hypnotic Gaze from the deck and attaches it.
			scenario:    "enchantress_villain",
			recommended: []string{"trickster_magic"},
			stages: []pack.Pile{
				{Key: "villain", Label: "Villain", Cards: []string{"55001", "55002", "55003"}},
				{Key: "scheme", Label: "Main scheme", Cards: []string{"55004", "55005"}},
			},
			levels: map[pack.Difficulty]setupLevel{
				pack.Standard: {tops: enchantressTops("55001")},
				pack.Expert:   {tops: enchantressTops("55002")},
			},
			setAside:     []string{"55006"},
			setsSetAside: linkedAllies,
			decks: []pack.ScenarioDeck{{
				Key: "hypnotic_gaze", Label: "Hypnotic Gaze",
				Cards: []string{"55007", "55008", "55009", "55010", "55011"}, Discard: pack.DiscardNone,
			}},
		},
		{
			// The Mangog and Door Between Worlds stay in the encounter deck: the
			// only group of the pod is the table's.
			scenario:    "god_of_lies",
			recommended: []string{"trickster_magic"},
			stages: []pack.Pile{
				{Key: "avatar", Label: "Avatar of Loki", Cards: []string{"55029", "55030", "55031", "55032"}},
				{Key: "scheme", Label: "Main scheme", Cards: []string{"55033"}},
				{Key: "loki", Label: "Loki, God of Lies", Cards: []string{"55027"}},
				{Key: "worlds", Label: "Worlds Collide", Cards: []string{"55028"}},
			},
			levels: map[pack.Difficulty]setupLevel{
				pack.Standard: {tops: godOfLiesTops, inPlay: synergies, setAside: []string{intenseFocus.Card}},
				pack.Expert:   {tops: godOfLiesTops, inPlay: slices.Concat([]pack.FaceRef{intenseFocus}, synergies)},
			},
			setAside:     []string{"55067"},
			setsSetAside: linkedAllies,
		},
	})

	checkModularCardPlaces(t, cat, "trickster_magic", game.PileScenarioAside, linkedAllies...)
}

// checkHorsemenRow verifies the villain's row of the Four Horsemen: the four
// villains, whose stage keys are horsemen, then the main scheme, the active
// counter under the leftmost villain. It returns the keys of the villains from
// left to right.
func checkHorsemenRow(t *testing.T, table *game.Table, horsemen []string) []string {
	t.Helper()
	stageX := func(stage *game.Stage) int { return table.Cards[stage.Current].X }
	row := slices.SortedFunc(slices.Values(table.Stages), func(a, b *game.Stage) int {
		return cmp.Compare(stageX(a), stageX(b))
	})
	keys := make([]string, 0, len(row))
	for _, stage := range row {
		keys = append(keys, stage.Key)
	}
	villains, last := keys[:len(keys)-1], keys[len(keys)-1]
	sameVillains := slices.Equal(slices.Sorted(slices.Values(villains)), slices.Sorted(slices.Values(horsemen)))
	if !sameVillains || last != "scheme" {
		t.Errorf("the row holds %v, want the four villains, then the main scheme", keys)
	}
	leftmost := table.Cards[row[0].Current]
	active := table.Active
	if active == nil || active.Y <= leftmost.Y || active.X < leftmost.X || active.X >= stageX(row[1]) {
		t.Errorf("active counter at %+v, want under %s at (%d, %d)", active, keys[0], leftmost.X, leftmost.Y)
	}
	return villains
}

// setupLevel is the setup of a scenario at one difficulty: the card each stage
// starts on, by stage key, the cards in play, the starts of the decks and the
// cards set aside at this difficulty only, one code per copy.
type setupLevel struct {
	tops     map[string]pack.FaceRef
	inPlay   []pack.FaceRef
	decks    map[string]pack.DeckStart
	setAside []string
}

// scenarioSetup is what checkScenarioSetups expects of a scenario, whose id is
// also the code of its villain set.
type scenarioSetup struct {
	scenario    string
	recommended []string
	stages      []pack.Pile
	// shuffleStages and active are the scenario's fields of the same names.
	shuffleStages []string
	active        string
	levels        map[pack.Difficulty]setupLevel
	// setAside lists one code per copy.
	setAside []string
	sets     []string
	// setsInPlay lists the Setup cards the required and recommended sets start
	// in play, at both difficulties.
	setsInPlay []pack.FaceRef
	// setsSetAside lists the cards the required and recommended sets set aside,
	// at both difficulties, one code per copy.
	setsSetAside []string
	// setsAside lists the sets set aside whole.
	setsAside []string
	decks     []pack.ScenarioDeck
}

// checkScenarioSetups checks the scenarios of the pack with code packCode, none
// of them self-contained: their definition and index entry, then the table each
// starts on at both difficulties, with the sets a lobby would bring.
func checkScenarioSetups(t *testing.T, cat *pack.Catalog, packCode string, tests []scenarioSetup) {
	t.Helper()
	for _, tt := range tests {
		t.Run(tt.scenario+"/starts", func(t *testing.T) {
			ref := scenarioRef(t, cat, tt.scenario)
			refSets := slices.Concat(tt.sets, tt.setsAside)
			if !ref.Supported || ref.SelfContained || ref.Pack != packCode || !slices.Equal(ref.Sets, refSets) ||
				!slices.Equal(ref.Recommended, tt.recommended) {
				t.Errorf("ref = %+v, want supported, not self-contained, in pack %s, with sets %v "+
					"and %v recommended", ref, packCode, refSets, tt.recommended)
			}
			scenario, ok := cat.Scenario(tt.scenario)
			if !ok {
				t.Fatalf("scenario %s not found", tt.scenario)
			}
			if !slices.EqualFunc(scenario.Piles, tt.stages, samePile) {
				t.Errorf("stages = %+v, want %+v", scenario.Piles, tt.stages)
			}
			if !slices.EqualFunc(scenario.Decks, tt.decks, sameScenarioDeck) {
				t.Errorf("decks = %+v, want %+v", scenario.Decks, tt.decks)
			}
			if !slices.Equal(scenario.Sets, tt.sets) || !slices.Equal(scenario.SetsAside, tt.setsAside) {
				t.Errorf("sets = %v, sets aside = %v, want %v and %v",
					scenario.Sets, scenario.SetsAside, tt.sets, tt.setsAside)
			}
			if !slices.Equal(scenario.SetAside, tt.setAside) {
				t.Errorf("set aside = %v, want %v", scenario.SetAside, tt.setAside)
			}
			if !slices.Equal(scenario.ShuffleStages, tt.shuffleStages) || scenario.Active != tt.active {
				t.Errorf("shuffled stages = %v, active = %q, want %v and %q",
					scenario.ShuffleStages, scenario.Active, tt.shuffleStages, tt.active)
			}
			for difficulty, want := range tt.levels {
				start := scenario.Start[difficulty]
				if !maps.Equal(start.Top, want.tops) || !slices.Equal(start.InPlay, want.inPlay) ||
					!maps.Equal(start.Decks, want.decks) || !slices.Equal(start.SetAside, want.setAside) {
					t.Errorf("%s start = %+v, want %+v", difficulty, start, want)
				}
			}
		})

		for difficulty, want := range tt.levels {
			t.Run(tt.scenario+"/"+string(difficulty), func(t *testing.T) {
				// With the sets a lobby would bring, every card of the
				// encounter sets exists exactly as many times as printed.
				table := checkLobbyCopies(t, cat, tt.scenario, difficulty)

				for _, stage := range tt.stages {
					checkStageCards(t, table, stage)
				}
				shown := map[string]pack.FaceRef{}
				for _, stage := range table.Stages {
					current := table.Cards[stage.Current]
					shown[stage.Key] = pack.FaceRef{Card: current.Code, Face: current.Face}
				}
				if !maps.Equal(shown, want.tops) {
					t.Errorf("stages show %v, want %v", shown, want.tops)
				}
				contents := deckContents(t, cat, table, tt.decks, tt.recommended)
				for _, deck := range tt.decks {
					checkFaceDownDeck(t, table, deck, want.decks[deck.Key], contents[deck.Key])
				}

				// Each card of the villain set, of the required and
				// recommended sets and of the sets set aside lies in one place
				// only; the stage cards and the decks are checked above.
				inPlay := slices.Concat(want.inPlay, tt.setsInPlay)
				places := encounterPlaces(t, cat, slices.Concat([]string{tt.scenario}, tt.sets, tt.recommended))
				for _, stage := range tt.stages {
					for _, code := range stage.Cards {
						delete(places, code)
					}
				}
				for _, codes := range contents {
					for _, code := range codes {
						delete(places, code)
					}
				}
				for _, ref := range inPlay {
					places[ref.Card] = []string{"table"}
				}
				setAside := slices.Concat(tt.setAside, want.setAside, tt.setsSetAside)
				for _, code := range setAside {
					delete(places, code)
				}
				for _, code := range setAside {
					places[code] = append(places[code], game.PileScenarioAside)
				}
				for _, setCode := range tt.setsAside {
					for code, copies := range encounterPlaces(t, cat, []string{setCode}) {
						places[code] = slices.Repeat([]string{"saside:" + setCode}, len(copies))
					}
				}
				for code, wantPlaces := range places {
					if got := placesOf(table, code); !slices.Equal(got, wantPlaces) {
						t.Errorf("copies of %s lie in %v, want %v", code, got, wantPlaces)
					}
				}
				for _, c := range table.Cards {
					i := slices.IndexFunc(inPlay, func(ref pack.FaceRef) bool { return ref.Card == c.Code })
					if i >= 0 && (c.Face != inPlay[i].Face || len(c.Tokens) != 0) {
						t.Errorf("%s = face %d, tokens %v, want face %d and no tokens",
							c.Code, c.Face, c.Tokens, inPlay[i].Face)
					}
				}
			})
		}
	}
}

// TestEmbeddedSpectrumEnergyForms checks Monica Rambeau's "Setup: Put all 3
// energy form upgrades into play, facedown.": Gamma, Photon and Pulsar lie in
// Spectrum's row, face up since a face-down table card hides its code even
// from its owner, the players turning them over by hand, and stay out of her
// deck although her deck list names them.
func TestEmbeddedSpectrumEnergyForms(t *testing.T) {
	cat := packstest.Catalog(t)
	forms := []string{"21002", "21003", "21004"}
	others := []string{"21005", "21006", "21007"}

	deck := game.DeckChoice{Name: "Spectrum", Hero: "21001a", HeroName: "Spectrum"}
	deck.Cards = append(deck.Cards, game.DeckEntry{Code: "21001a", Qty: 1})
	for _, code := range slices.Concat(forms, others) {
		deck.Cards = append(deck.Cards, game.DeckEntry{Code: code, Qty: 1})
	}
	table := startEmbeddedDecks(t, cat, game.DefaultConfig(cat, "rhino"), deck).Table

	var identity *game.Card
	for _, c := range table.Cards {
		if c.Identity {
			identity = c
		}
	}
	if identity == nil || identity.Code != "21001" {
		t.Fatalf("identity = %+v, want Spectrum", identity)
	}
	for _, code := range forms {
		if got := placesOf(table, code); !slices.Equal(got, []string{"table"}) {
			t.Errorf("copies of %s lie in %v, want one on the table", code, got)
		}
		for _, c := range table.Cards {
			if c.Code != code {
				continue
			}
			if c.Owner != 0 || c.Y != identity.Y || c.X <= identity.X {
				t.Errorf("%s at (%d, %d) owned by %d, want in Spectrum's row right of her identity at (%d, %d)",
					code, c.X, c.Y, c.Owner, identity.X, identity.Y)
			}
			if c.Face != 0 || c.FaceDown {
				t.Errorf("%s on face %d, face down %v, want face up on face 0", code, c.Face, c.FaceDown)
			}
		}
	}
	for _, code := range others {
		if got := placesOf(table, code); !slices.Equal(got, []string{"deck:p0"}) {
			t.Errorf("copies of %s lie in %v, want one in deck:p0", code, got)
		}
	}
}

// scenarioRef returns the index entry of the scenario id, and fails the test
// when the index has none.
func scenarioRef(t *testing.T, cat *pack.Catalog, id string) pack.ScenarioRef {
	t.Helper()
	i := slices.IndexFunc(cat.Index().Scenarios, func(ref pack.ScenarioRef) bool { return ref.ID == id })
	if i < 0 {
		t.Fatalf("scenario ref %s not found", id)
	}
	return cat.Index().Scenarios[i]
}

// checkLobbyCopies starts the scenario id at the given difficulty with the
// sets a lobby would bring, and verifies that every card of its encounter sets
// and of its decks' sets is on the table exactly as many times as printed. It
// returns the table for further checks.
func checkLobbyCopies(t *testing.T, cat *pack.Catalog, id string, difficulty pack.Difficulty) *game.Table {
	t.Helper()
	cfg := game.DefaultConfig(cat, id)
	cfg.Difficulty = difficulty
	if difficulty == pack.Expert {
		cfg.Expert = "expert"
	}
	table := startEmbeddedGame(t, cat, cfg, "01001a").Table

	scenario, _ := cat.Scenario(id)
	setCodes := append([]string{scenario.VillainSet, cfg.Standard, cfg.Expert}, scenario.Sets...)
	setCodes = append(setCodes, scenario.SetsAside...)
	setCodes = append(setCodes, cfg.Modulars...)
	for _, deck := range scenario.Decks {
		setCodes = append(setCodes, deck.Sets...)
	}
	codes := make([]string, 0, len(table.Cards))
	for _, c := range table.Cards {
		codes = append(codes, c.Code)
	}
	packstest.CheckSetCopies(t, cat, codes, setCodes)
	return table
}

// encounterPlaces returns, for every card of the given sets, the places its
// copies lie in when they all are in the encounter deck, as placesOf reports
// them.
func encounterPlaces(t *testing.T, cat *pack.Catalog, setCodes []string) map[string][]string {
	t.Helper()
	places := map[string][]string{}
	for _, setCode := range setCodes {
		set, ok := cat.Set(setCode)
		if !ok {
			t.Fatalf("no set %q", setCode)
		}
		for _, code := range set.Cards {
			card, _, err := cat.Card(code)
			if err != nil {
				t.Fatal(err)
			}
			places[card.Code] = slices.Repeat([]string{game.PileEncounter}, card.Quantity)
		}
	}
	return places
}

// startEmbeddedGame starts a game with the given lobby configuration and one
// empty deck of each hero (see startEmbeddedDecks).
func startEmbeddedGame(t *testing.T, cat *pack.Catalog, cfg game.LobbyConfig, heroes ...string) *game.Game {
	t.Helper()
	decks := make([]game.DeckChoice, 0, len(heroes))
	for _, hero := range heroes {
		decks = append(decks, game.DeckChoice{Name: "Deck", Hero: hero, HeroName: hero})
	}
	return startEmbeddedDecks(t, cat, cfg, decks...)
}

// startEmbeddedDecks starts a game with the given lobby configuration and
// decks, the first the host's, the others each another player's.
func startEmbeddedDecks(t *testing.T, cat *pack.Catalog, cfg game.LobbyConfig, decks ...game.DeckChoice) *game.Game {
	t.Helper()
	return startSeededDecks(t, cat, cfg, 1, decks...)
}

// startSeededDecks is startEmbeddedDecks with the given seed.
func startSeededDecks(
	t *testing.T, cat *pack.Catalog, cfg game.LobbyConfig, seed uint64, decks ...game.DeckChoice,
) *game.Game {
	t.Helper()
	g, err := game.NewGame("g1", "h", "Host", time.Unix(0, 0))
	if err != nil {
		t.Fatal(err)
	}
	tokens := []string{"h"}
	for i := 1; i < len(decks); i++ {
		token := fmt.Sprintf("p%d", i)
		if _, err := g.Join(token, fmt.Sprintf("Player %d", i)); err != nil {
			t.Fatal(err)
		}
		tokens = append(tokens, token)
	}
	if err := g.Configure("h", cfg, cat); err != nil {
		t.Fatal(err)
	}
	for i, deck := range decks {
		if err := g.SetDeck(tokens[i], 0, deck, cat); err != nil {
			t.Fatal(err)
		}
	}
	if err := g.Start("h", cat, seed, time.Unix(0, 0)); err != nil {
		t.Fatal(err)
	}
	return g
}

// placesOf returns where each copy of a card lies: the id of its pile, or
// "table".
func placesOf(table *game.Table, code string) []string {
	var places []string
	for _, c := range table.Cards {
		if c.Code != code {
			continue
		}
		if c.Zone == game.ZoneTable {
			places = append(places, "table")
		} else {
			places = append(places, c.Pile)
		}
	}
	return places
}

// loadPackFiles decodes every embedded pack file.
func loadPackFiles(t *testing.T) []pack.PackFile {
	t.Helper()
	catalog := packstest.Catalog(t)
	var files []pack.PackFile
	for _, ref := range catalog.Index().Packs {
		data, err := fs.ReadFile(packs.FS, "dist/"+ref.File)
		if err != nil {
			t.Fatal(err)
		}
		var file pack.PackFile
		if err := json.Unmarshal(data, &file); err != nil {
			t.Fatalf("decode %s: %v", ref.File, err)
		}
		files = append(files, file)
	}
	return files
}

func TestEmbeddedDataInvariants(t *testing.T) {
	catalog := packstest.Catalog(t)
	files := loadPackFiles(t)

	setCards := make(map[string][]string)
	for _, file := range files {
		for _, set := range file.Sets {
			setCards[set.Code] = set.Cards
		}
	}

	requireCard := func(t *testing.T, what, code string) {
		t.Helper()
		if _, _, err := catalog.Card(code); err != nil {
			t.Errorf("%s: %v", what, err)
		}
	}
	requireFace := func(t *testing.T, what string, ref pack.FaceRef) {
		t.Helper()
		card, _, err := catalog.Card(ref.Card)
		if err != nil {
			t.Errorf("%s: %v", what, err)
			return
		}
		if ref.Face < 0 || ref.Face >= len(card.Faces) {
			t.Errorf("%s: card %s has no face %d", what, ref.Card, ref.Face)
		}
	}

	t.Run("cards belong to their set", func(t *testing.T) {
		for _, file := range files {
			for _, card := range file.Cards {
				if card.Set != "" && !slices.Contains(setCards[card.Set], card.Code) {
					t.Errorf("card %s is not listed in its set %s", card.Code, card.Set)
				}
			}
		}
	})

	t.Run("set cards resolve", func(t *testing.T) {
		for set, codes := range setCards {
			for _, code := range codes {
				requireCard(t, "set "+set, code)
			}
		}
	})

	t.Run("heroes resolve", func(t *testing.T) {
		for _, file := range files {
			for _, hero := range file.Heroes {
				requireCard(t, "hero identity of "+hero.Set, hero.Identity)
				if hero.Obligation != "" {
					requireCard(t, "hero obligation of "+hero.Set, hero.Obligation)
				}
			}
		}
	})

	t.Run("scenarios resolve", func(t *testing.T) {
		for _, file := range files {
			for _, scenario := range file.Scenarios {
				what := "scenario " + scenario.ID
				for _, pile := range scenario.Piles {
					for _, code := range pile.Cards {
						requireCard(t, what, code)
					}
				}
				for _, code := range scenario.SetAside {
					requireCard(t, what, code)
				}
				for _, deck := range scenario.Decks {
					for _, code := range slices.Concat(deck.Cards, deck.ModularCards) {
						requireCard(t, what+" deck "+deck.Key, code)
					}
					for _, code := range deck.Sets {
						if _, found := setCards[code]; !found {
							t.Errorf("%s deck %s: unknown set %s", what, deck.Key, code)
						}
					}
				}
				for _, start := range scenario.Start {
					for _, ref := range start.Top {
						requireFace(t, what, ref)
					}
					for _, ref := range start.InPlay {
						requireFace(t, what, ref)
					}
					for _, code := range start.SetAside {
						requireCard(t, what, code)
					}
				}
			}
		}
	})

	// Players resolve the stage 1A "Setup:" text themselves, so every main
	// scheme stage starts on its first face, never already advanced to 1B.
	// A scenario has at least one main scheme stage (Tower Defense has one per
	// villain), unless it is played with a main scheme set, which brings it.
	t.Run("main schemes start on their first face", func(t *testing.T) {
		for _, file := range files {
			for _, scenario := range file.Scenarios {
				for difficulty, start := range scenario.Start {
					schemes := 0
					for _, top := range start.Top {
						card, _, err := catalog.Card(top.Card)
						if err != nil || len(card.Faces) == 0 {
							continue // reported by "scenarios resolve"
						}
						if card.Faces[0].Type != pack.FaceTypeMainScheme {
							continue
						}
						schemes++
						if top.Face != 0 {
							t.Errorf("scenario %s %s starts its main scheme %s on face %d, want face 0",
								scenario.ID, difficulty, top.Card, top.Face)
						}
					}
					hasSchemeSets := len(scenario.MainSchemes) > 0
					if hasSchemeSets && schemes > 0 {
						t.Errorf("scenario %s %s has a main scheme and main scheme sets", scenario.ID, difficulty)
					}
					if !hasSchemeSets && schemes == 0 {
						t.Errorf("scenario %s %s has no main scheme", scenario.ID, difficulty)
					}
				}
			}
		}
	})

	// The only cards placed in play are the cards a scenario's printed setup
	// puts in play: environments and side schemes (Criminal Enterprise, Ultron
	// Drones, Public Support, Day of Reckoning), the minions it reveals (Hela's
	// Garm), the allies it puts in play (Sabretooth's Robert Kelly, Master
	// Mold's Magneto), which players attach or hand to the first player by
	// hand, and the attachments it attaches to a stage, laid out with that
	// stage for the players to attach (Ronan's Universal Weapon, Tower
	// Defense's Focused Defense, Hela's captive Odin). Any other card stays in
	// the encounter deck for the players.
	t.Run("scenario in-play cards: environments, side schemes, minions, allies or stage attachments", func(t *testing.T) {
		for _, file := range files {
			for _, scenario := range file.Scenarios {
				for difficulty, start := range scenario.Start {
					for _, ref := range start.InPlay {
						card, _, err := catalog.Card(ref.Card)
						if err != nil || ref.Face < 0 || ref.Face >= len(card.Faces) {
							continue // reported by "scenarios resolve"
						}
						switch got := card.Faces[ref.Face].Type; {
						case got == "environment" || got == "side_scheme" || got == "minion" || got == "ally":
						case got == "attachment" && ref.With != "":
						default:
							t.Errorf("scenario %s %s starts %s face %d in play, a %s, want an environment, "+
								"a side scheme, a minion, an ally, or an attachment with a stage",
								scenario.ID, difficulty, ref.Card, ref.Face, got)
						}
					}
				}
			}
		}
	})

	t.Run("scenario main scheme sets are offered", func(t *testing.T) {
		for _, file := range files {
			for _, scenario := range file.Scenarios {
				for _, code := range scenario.MainSchemes {
					listed := slices.ContainsFunc(catalog.Index().Sets, func(ref pack.SetRef) bool {
						return ref.Code == code && ref.Kind == "main_scheme"
					})
					if !listed {
						t.Errorf("scenario %s names main scheme set %s, which the index does not offer", scenario.ID, code)
					}
				}
			}
		}
	})

	// An encounter set starts its cards in the villain's row, a hero set's
	// Setup in its player's row (Spectrum's energy forms): either way, only
	// its own cards, on a face they have.
	t.Run("set in-play cards resolve", func(t *testing.T) {
		for _, file := range files {
			for _, set := range file.Sets {
				refs := slices.Clone(set.Setup)
				for _, difficultyRefs := range set.InPlay {
					refs = append(refs, difficultyRefs...)
				}
				for _, ref := range refs {
					requireFace(t, "set "+set.Code, ref)
					if !slices.Contains(set.Cards, ref.Card) {
						t.Errorf("set %s starts card %s in play, which it does not list", set.Code, ref.Card)
					}
				}
			}
		}
	})

	t.Run("unlisted sets stay out of the index", func(t *testing.T) {
		for _, file := range files {
			for _, set := range file.Sets {
				listed := slices.ContainsFunc(catalog.Index().Sets, func(ref pack.SetRef) bool {
					return ref.Code == set.Code
				})
				if set.Unlisted && listed {
					t.Errorf("unlisted set %s is in the index", set.Code)
				}
			}
		}

		// Campaign mode is out of scope, so the sets only a campaign uses are
		// unlisted: their cards carry the campaign faction, or the rulebook
		// reserves them for the campaign (Age of Apocalypse cards 164–183).
		campaignOnly := []string{
			"mts_campaign",
			"shield_tech", "bad_publicity", "community_service", "snitches_get_stitches",
			"brawler", "commander", "defender", "peacekeeper", "mut_gen_campaign",
			"next_evol_campaign",
			"age_of_apocalypse", "aoa_mission", "aoa_basic_campaign", "aoa_campaign", "overseer",
		}
		for _, code := range campaignOnly {
			if set, ok := catalog.Set(code); !ok || !set.Unlisted {
				t.Errorf("set %s = %+v, want unlisted", code, set)
			}
		}
		// Genuine modular sets that look like campaign sets stay in the lobby:
		// Civil War's Defenders and MojoMania's Longshot.
		for _, code := range []string{"defenders", "longshot"} {
			if !slices.ContainsFunc(catalog.Index().Sets, func(ref pack.SetRef) bool { return ref.Code == code }) {
				t.Errorf("modular set %s is not in the index", code)
			}
		}
	})

	t.Run("set-aside cards resolve", func(t *testing.T) {
		for _, file := range files {
			for _, set := range file.Sets {
				for _, code := range set.SetAside {
					requireCard(t, "set-aside card of "+set.Code, code)
				}
			}
		}
	})

	t.Run("hero side decks are side-deck sets", func(t *testing.T) {
		sets := make(map[string]pack.Set)
		for _, file := range files {
			for _, set := range file.Sets {
				sets[set.Code] = set
			}
		}
		for _, file := range files {
			for _, hero := range file.Heroes {
				for _, code := range hero.SideDecks {
					if set := sets[code]; set.Side == nil || set.Kind != "hero_special" {
						t.Errorf("hero %s lists side deck %s, which is not a hero_special side-deck set", hero.Identity, code)
					}
				}
			}
		}
	})

	t.Run("ultron set lists its lettered cards", func(t *testing.T) {
		for _, code := range []string{"01144a", "01144b", "01144c"} {
			if !slices.Contains(setCards["ultron"], code) {
				t.Errorf("set ultron does not list %s", code)
			}
		}
	})
}

func TestEmbeddedHeroSetup(t *testing.T) {
	files := loadPackFiles(t)
	sets := make(map[string]pack.Set)
	heroes := make(map[string]pack.Hero)
	cards := make(map[string]pack.Card)
	backs := make(map[string]pack.Back)
	for _, file := range files {
		for _, set := range file.Sets {
			sets[set.Code] = set
		}
		for _, card := range file.Cards {
			cards[card.Code] = card
			backs[card.Code] = card.Back
		}
		for _, hero := range file.Heroes {
			heroes[hero.Identity] = hero
		}
	}

	t.Run("side decks", func(t *testing.T) {
		type sideDeck struct {
			set  string
			side pack.SideDeck
		}
		tests := []struct {
			identity string
			want     []sideDeck // in printed order
		}{
			{"09001", []sideDeck{
				{"doctor_strange_invocation_deck", pack.SideDeck{
					Label: "Invocation", TopFaceUp: true, Discard: pack.DiscardOwn, Back: pack.BackPlayer,
				}},
			}},
			{"36001", []sideDeck{{"storm_weather_deck", pack.SideDeck{
				Label: "Weather", Discard: pack.DiscardNone, Back: pack.BackPlayer,
			}}}},
			{"59001", []sideDeck{
				{"hercules_labor_deck", pack.SideDeck{Label: "Labor", Discard: pack.DiscardNone, Back: pack.BackPlayer}},
				{"hercules_gift_deck", pack.SideDeck{Label: "Gift", Discard: pack.DiscardNone, Back: pack.BackEncounter}},
			}},
			{"60001", []sideDeck{
				{"daredevil_sense_deck", pack.SideDeck{
					Label: "Sense", TopFaceUp: true, Discard: pack.DiscardBottom, Back: pack.BackPlayer,
				}},
			}},
			// Elektra's Ninja deck holds encounter cards.
			{"63001", []sideDeck{
				{"elektra_ninja_deck", pack.SideDeck{Label: "Ninja", Encounter: true, Back: pack.BackEncounter}},
			}},
		}
		for _, tt := range tests {
			var wantCodes []string
			for _, want := range tt.want {
				wantCodes = append(wantCodes, want.set)
				if got := sets[want.set].Side; got == nil || *got != want.side {
					t.Errorf("set %s side = %+v, want %+v", want.set, got, want.side)
				}
			}
			if got := heroes[tt.identity].SideDecks; !slices.Equal(got, wantCodes) {
				t.Errorf("hero %s side decks = %v, want %v", tt.identity, got, wantCodes)
			}
		}
	})

	t.Run("side deck backs", func(t *testing.T) {
		// Protect Humanity (59004) comes with an encounter back from the
		// sources: in a face-down Labor deck of player backs it would stand
		// out. Every card of a side deck shows the deck's shared back.
		for _, set := range sets {
			if set.Side == nil {
				continue
			}
			for _, code := range set.Cards {
				if backs[code] != set.Side.Back {
					t.Errorf("card %s of %s has back %q, want %q", code, set.Code, backs[code], set.Side.Back)
				}
			}
		}
	})

	t.Run("set-aside cards", func(t *testing.T) {
		tests := []struct {
			set  string
			want []string
		}{
			{"iceman", []string{"46002"}},
			{"valk", []string{"25002"}},
			{"rogue", []string{"38002"}},
			{"ironheart", []string{"29002", "29003"}},
		}
		for _, tt := range tests {
			if got := sets[tt.set].SetAside; !slices.Equal(got, tt.want) {
				t.Errorf("set %s set-aside cards = %v, want %v", tt.set, got, tt.want)
			}
		}
	})

	// The Linked player cards a deck card sets aside (see the setAside of
	// packs/curated/cards.json).
	t.Run("cards set aside by a deck card", func(t *testing.T) {
		tests := []struct {
			card string
			want []string
		}{
			{"43021", []string{"43034", "43035", "43036", "43037"}},
			{"49020", []string{"49033", "49034", "49035", "49036"}},
			{"51017", []string{"51036"}},
			{"53023", []string{"53034"}},
			{"63034", []string{"63035", "63036", "63037"}}, // Double-Cross
		}
		for _, tt := range tests {
			if got := cards[tt.card].SetAside; !slices.Equal(got, tt.want) {
				t.Errorf("card %s set-aside cards = %v, want %v", tt.card, got, tt.want)
			}
		}
	})

	// Only Spectrum's Setup puts fixed cards in play; Storm's starting
	// Weather card is the player's choice and stays manual.
	t.Run("setup cards", func(t *testing.T) {
		want := map[string][]pack.FaceRef{
			"spectrum": {{Card: "21002"}, {Card: "21003"}, {Card: "21004"}},
		}
		for _, code := range slices.Sorted(maps.Keys(sets)) {
			set := sets[code]
			if set.Kind != pack.SetKindHero {
				continue
			}
			if !slices.Equal(set.Setup, want[code]) {
				t.Errorf("hero set %s setup cards = %v, want %v", code, set.Setup, want[code])
			}
		}
	})
}

// TestDistHasNoNull guards the frontend, which types every list as a plain
// array: a nil Go slice would reach it as null.
func TestDistHasNoNull(t *testing.T) {
	err := fs.WalkDir(packs.FS, "dist", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(name, ".json") {
			return err
		}
		data, err := fs.ReadFile(packs.FS, name)
		if err != nil {
			return err
		}
		var doc any
		if err := json.Unmarshal(data, &doc); err != nil {
			return fmt.Errorf("decode %s: %w", name, err)
		}
		if path, found := findNull(doc, "$"); found {
			t.Errorf("%s: null at %s", name, path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// findNull returns the path of the first JSON null in doc.
func findNull(doc any, path string) (string, bool) {
	switch v := doc.(type) {
	case nil:
		return path, true
	case []any:
		for i, item := range v {
			if p, found := findNull(item, fmt.Sprintf("%s[%d]", path, i)); found {
				return p, true
			}
		}
	case map[string]any:
		for key, item := range v {
			if p, found := findNull(item, path+"."+key); found {
				return p, true
			}
		}
	}
	return "", false
}

// loadImageSources reads the committed packs/images/sources.json, keyed by face code.
func loadImageSources(t *testing.T) map[string]cdn.SourceFace {
	t.Helper()
	data, err := os.ReadFile("images/sources.json")
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		Faces []cdn.SourceFace `json:"faces"`
	}
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatalf("decode images/sources.json: %v", err)
	}
	sources := make(map[string]cdn.SourceFace, len(file.Faces))
	for _, face := range file.Faces {
		sources[face.Code] = face
	}
	return sources
}

// TestEmbeddedImagesOnCDN guards that every image the app shows comes from the image CDN.
func TestEmbeddedImagesOnCDN(t *testing.T) {
	manifest, err := cdn.LoadManifest("images/manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	catalog := packstest.Catalog(t)

	type offender struct{ where, url string }
	var offenders []offender
	check := func(where string, urls ...string) {
		for _, url := range urls {
			// An empty image means the entry has none, as for a scenario whose villain has no image.
			if url != "" && !strings.HasPrefix(url, manifest.Base) {
				offenders = append(offenders, offender{where, url})
			}
		}
	}
	checkLocalized := func(where string, localized map[string]pack.Localized) {
		for _, lang := range slices.Sorted(maps.Keys(localized)) {
			check(where+" "+lang, localized[lang].Images...)
		}
	}

	for _, file := range loadPackFiles(t) {
		for _, card := range file.Cards {
			for i, face := range card.Faces {
				where := fmt.Sprintf("card %s face %d", card.Code, i)
				check(where, face.Images...)
				checkLocalized(where, face.Localized)
			}
		}
	}
	index := catalog.Index()
	for _, ref := range index.Packs {
		checkLocalized("pack "+ref.Code, ref.Localized)
	}
	for _, ref := range index.Scenarios {
		check("scenario "+ref.ID, ref.Image)
		checkLocalized("scenario "+ref.ID, ref.Localized)
	}
	for _, ref := range index.Sets {
		checkLocalized("set "+ref.Code, ref.Localized)
	}

	const shown = 5
	for _, o := range offenders[:min(len(offenders), shown)] {
		t.Errorf("%s: image %s is not under %s", o.where, o.url, manifest.Base)
	}
	if len(offenders) > shown {
		t.Errorf("and %d more images off the CDN", len(offenders)-shown)
	}
}

// TestEmbeddedArchangelFrenchSize checks that Archangel, a landscape double-size face, has the standard size in French,
// whose only scan is a portrait card, while the two other faces of Angel's card have the same size in both languages.
func TestEmbeddedArchangelFrenchSize(t *testing.T) {
	card, _, err := packstest.Catalog(t).Card("42001")
	if err != nil {
		t.Fatal(err)
	}
	if len(card.Faces) != 3 {
		t.Fatalf("card 42001 has %d faces, want 3", len(card.Faces))
	}

	archangel := card.Faces[2]
	if archangel.Name != "Archangel" || archangel.Size != pack.SizeDoubleLand {
		t.Errorf("third face = %s of size %q, want Archangel of size %q",
			archangel.Name, archangel.Size, pack.SizeDoubleLand)
	}
	if len(archangel.Images) == 0 {
		t.Error("Archangel has no English image")
	}
	if got := archangel.Localized["fr"].Size; got != pack.SizeStd {
		t.Errorf("Archangel has French size %q, want %q", got, pack.SizeStd)
	}
	for _, face := range card.Faces {
		if len(face.Localized["fr"].Images) == 0 {
			t.Errorf("%s has no French image", face.Name)
		}
	}
	for _, face := range card.Faces[:2] {
		if got := face.Localized["fr"].Size; got != "" {
			t.Errorf("%s has French size %q, want none", face.Name, got)
		}
	}
}

// TestEmbeddedStartingCards checks that exactly the cards with the Starting
// keyword are marked Starting: the four Innate upgrades.
func TestEmbeddedStartingCards(t *testing.T) {
	var got []string
	for _, file := range loadPackFiles(t) {
		for _, card := range file.Cards {
			if card.Starting {
				got = append(got, card.Code)
			}
		}
	}
	slices.Sort(got)
	if want := []string{"60038", "61034", "61036", "61037"}; !slices.Equal(got, want) {
		t.Errorf("Starting cards = %v, want %v", got, want)
	}
}

// TestEmbeddedFrenchNamesMatchEnglish guards against a French name copied onto the wrong card, as when Public Support
// (60163a) took the name of Kingpin: the faces that share a French name share their English name too, spelling aside.
func TestEmbeddedFrenchNamesMatchEnglish(t *testing.T) {
	// French names that rightly name faces with different English names.
	shared := map[string]bool{
		// One translation for Lay Down the Law and Enforce the Law.
		"Faire Respecter la Loi": true,
		// One translation for Whatever It Takes and By Any Means.
		"Quoi qu'il en Coûte": true,
		// One translation for S.H.I.E.L.D. Trooper and S.H.I.E.L.D. Soldier.
		"Soldat du S.H.I.E.L.D.": true,
		// One translation for Viper and The Viper.
		"La Vipère": true,
		// The 2A side printed once for The Atrium, The Cafeteria, The Basketball Court and The Courtyard
		// (32126a-32129a), which marvelcdb names after their B side.
		"Le Manoir est Envahi": true,
		// The 2A side printed once for Taking Off, Bulking Up and Focusing In (40140a-40142a), which marvelcdb names
		// after their B side.
		"Sinistres Expérimentations": true,
	}

	type namedFace struct {
		english string
		where   string
	}
	firstByFrench := make(map[string]namedFace)
	for _, file := range loadPackFiles(t) {
		for _, card := range file.Cards {
			for i, face := range card.Faces {
				french := face.Localized["fr"].Name
				if french == "" || shared[french] {
					continue
				}
				where := fmt.Sprintf("card %s face %d", card.Code, i)
				first, seen := firstByFrench[french]
				if !seen {
					firstByFrench[french] = namedFace{english: face.Name, where: where}
					continue
				}
				if looseName(first.english) != looseName(face.Name) {
					t.Errorf("French name %q names %s (%s) and %s (%s)", french, first.where, first.english, where, face.Name)
				}
			}
		}
	}
}

// looseName keeps the lower-case letters and digits of name, so that spellings that differ only by case, spacing,
// hyphens, apostrophes or punctuation compare equal: "Yellowjacket" and "Yellow Jacket".
func looseName(name string) string {
	var folded strings.Builder
	for _, r := range strings.ToLower(name) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			folded.WriteRune(r)
		}
	}
	return folded.String()
}
