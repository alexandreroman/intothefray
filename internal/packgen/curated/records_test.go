package curated

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestLoadRecords(t *testing.T) {
	loaded, err := Load(filepath.Join("testdata", "records-ok"))
	if err != nil {
		t.Fatal(err)
	}

	// The files load in name order, another.json first, and no default is
	// applied: the build gives a card without quantity or faction its default.
	want := []RecordPack{
		{
			Source: "Transcribed from other test scans",
			Pack:   RecordPackInfo{Code: "another", Name: "Another", Position: 70},
			Image:  "https://example.test/{face}.webp",
			Sets:   map[string]RecordSet{"expert_x": {Name: "Expert X", Type: "expert"}},
			Cards: []RecordCard{
				{Code: "70001", Set: "expert_x", Type: "treachery", Faces: []RecordFace{{Name: "Hard Times"}}},
			},
		},
		{
			Source: "Transcribed from test scans",
			Pack:   RecordPackInfo{Code: "shadowland", Name: "Shadowland", Position: 66},
			Image:  "https://example.test/scans.zip#{face}.png",
			Sets: map[string]RecordSet{
				"sitn":        {Name: "Shadows in the Night", Type: "villain"},
				"ninja_swarm": {Name: "Ninja Swarm", Type: "modular"},
			},
			Cards: []RecordCard{
				{
					Code: "65001", Set: "sitn", Type: "main_scheme",
					Faces: []RecordFace{
						{Name: "A Barricade of Blades", Stage: "1A"},
						{Name: "A Barricade of Blades", Stage: "1B"},
					},
				},
				{
					Code: "65005", Set: "sitn", Type: "minion", Quantity: 2,
					Faces: []RecordFace{{Name: "Black Tarantula", Subname: "Carlos LaMuerto"}},
				},
				{
					Code: "65070", Set: "ninja_swarm", Type: "treachery", Faction: "encounter",
					Faces: []RecordFace{{Name: "Ninja Ambush"}, {Name: "Ninja Ambush", Type: "side_scheme"}},
				},
			},
		},
	}
	if !reflect.DeepEqual(loaded.Records, want) {
		t.Errorf("got records %+v, want %+v", loaded.Records, want)
	}
}

func TestLoadWithoutRecords(t *testing.T) {
	loaded, err := Load("testdata")
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Records != nil {
		t.Errorf("got records %+v, want none", loaded.Records)
	}
}

func TestLoadRecordsRejectsDuplicateCardAcrossFiles(t *testing.T) {
	_, err := Load(filepath.Join("testdata", "records-dup-code"))
	if err == nil || !strings.Contains(err.Error(), `card "65005" is defined in`) ||
		!strings.Contains(err.Error(), "a.json") || !strings.Contains(err.Error(), "b.json") {
		t.Fatalf(`got error %v, want one naming a.json, b.json and card "65005"`, err)
	}
}

// validRecords is a record file that loads; each case of TestLoadRecordsRejects
// breaks it with one replacement.
const validRecords = `{"source":"test","pack":{"code":"p","name":"P","position":1},` +
	`"image":"https://x/{face}.png","sets":{"s":{"name":"S","type":"villain"}},` +
	`"cards":[{"code":"65001","set":"s","type":"minion","quantity":1,"faces":[{"name":"N"}]}]}`

func TestLoadRecordsRejects(t *testing.T) {
	tests := []struct {
		name     string
		old, new string
		// second, when set, is the content of a second record file, b.json.
		second string
		want   string
	}{
		{"unknown field", `"source"`, `"sources"`, "", `unknown field "sources"`},
		{"empty pack code", `"code":"p"`, `"code":""`, "", "pack has no code"},
		{"empty pack name", `"name":"P"`, `"name":""`, "", `pack "p" has no name`},
		{"position below 1", `"position":1`, `"position":0`, "", `pack "p": position 0 is below 1`},
		{"http image", `https://x/`, `http://x/`, "", "not an absolute https URL"},
		{"relative image", `https://x/`, `/x/`, "", "not an absolute https URL"},
		{"image without face code", `https://x/{face}.png`, `https://x/a.png`, "", "{face}"},
		// The build relies on the face code coming after the host.
		{"face code in the host", `https://x/{face}.png`, `https://{face}.x/a.png`, "", "not an absolute https URL"},
		{"set without name", `"name":"S"`, `"name":""`, "", `set "s" has no name`},
		{"unknown set type", `"type":"villain"`, `"type":"villian"`, "", `set "s": unknown type "villian"`},
		{"code of 4 digits", `"code":"65001"`, `"code":"6501"`, "", `card "6501": the code is not 5 digits`},
		{"code with a letter", `"code":"65001"`, `"code":"65001a"`, "", `card "65001a": the code is not 5 digits`},
		{"unknown set", `"set":"s"`, `"set":"nope"`, "", `card "65001": unknown set "nope"`},
		{"empty type", `"type":"minion"`, `"type":""`, "", `card "65001" has no type`},
		{"unknown type", `"type":"minion"`, `"type":"minon"`, "", `card "65001": unknown type "minon"`},
		{
			"unknown face type",
			`{"name":"N"}`,
			`{"name":"N","type":"enviroment"}`,
			"",
			`card "65001": face 1: unknown type "enviroment"`,
		},
		{
			"unknown faction",
			`"quantity":1`,
			`"quantity":1,"faction":"encouter"`,
			"",
			`card "65001": unknown faction "encouter"`,
		},
		{"negative quantity", `"quantity":1`, `"quantity":-1`, "", `card "65001": negative quantity -1`},
		{"no face", `"faces":[{"name":"N"}]`, `"faces":[]`, "", `card "65001" has no face`},
		{"face without name", `{"name":"N"}`, `{"name":""}`, "", `card "65001": face 1 has no name`},
		{
			"same card twice in a file",
			`"cards":[`,
			`"cards":[{"code":"65001","set":"s","type":"minion","faces":[{"name":"M"}]},`,
			"",
			`card "65001" is defined twice`,
		},
		{
			"same pack code in two files",
			`"code":"65001"`,
			`"code":"65001"`,
			strings.Replace(validRecords, `"code":"65001"`, `"code":"65002"`, 1),
			`pack "p" is defined in`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !strings.Contains(validRecords, tt.old) {
				t.Fatalf("validRecords has no %s to replace", tt.old)
			}
			dir := t.TempDir()
			records := filepath.Join(dir, "records")
			if err := os.Mkdir(records, 0o750); err != nil {
				t.Fatal(err)
			}
			files := map[string]string{"a.json": strings.Replace(validRecords, tt.old, tt.new, 1)}
			if tt.second != "" {
				files["b.json"] = tt.second
			}
			for name, content := range files {
				if err := os.WriteFile(filepath.Join(records, name), []byte(content), 0o600); err != nil {
					t.Fatal(err)
				}
			}

			_, err := Load(dir)
			if err == nil || !strings.Contains(err.Error(), "a.json") || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("got error %v, want one naming a.json and %s", err, tt.want)
			}
		})
	}
}

func TestLoadRecordsAcceptsValidFile(t *testing.T) {
	tests := []struct {
		name    string
		content string
	}{
		{"the file the rejection cases break", validRecords},
		{"without image", strings.Replace(validRecords, `"image":"https://x/{face}.png",`, "", 1)},
		{"rules card", strings.Replace(validRecords, `"type":"minion"`, `"type":"rules"`, 1)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			records := filepath.Join(dir, "records")
			if err := os.Mkdir(records, 0o750); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(records, "a.json"), []byte(tt.content), 0o600); err != nil {
				t.Fatal(err)
			}
			if _, err := Load(dir); err != nil {
				t.Fatalf("got error %v, want none", err)
			}
		})
	}
}
