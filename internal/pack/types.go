// Package pack defines the JSON schema of the card-pack files generated from
// marvelcdb, mc4db and Cerebro and of the index that lists them, and the
// catalog that loads them.
package pack

import "slices"

// Size is the physical format of a card face.
type Size string

// Supported card sizes: standard or landscape, single or double-sided.
const (
	SizeStd        Size = "std"
	SizeLand       Size = "land"
	SizeDoubleStd  Size = "dstd"
	SizeDoubleLand Size = "dland"
)

// Valid reports whether s is one of the supported card sizes.
func (s Size) Valid() bool {
	switch s {
	case SizeStd, SizeLand, SizeDoubleStd, SizeDoubleLand:
		return true
	default:
		return false
	}
}

// Back is the kind of card back shared by a card's faces.
type Back string

// Supported card backs.
const (
	BackPlayer    Back = "player"
	BackEncounter Back = "encounter"
	BackVillain   Back = "villain"
)

// DiscardRule tells where the cards of a side deck or a scenario deck go when
// they are discarded.
type DiscardRule string

// Supported discard rules. The zero value sends the cards to their owner's
// discard pile: the player's for a side deck, the encounter discard pile for
// a scenario deck (Crossbones' Experimental Weapons).
const (
	// DiscardOwner is the default: the owner's discard pile.
	DiscardOwner DiscardRule = ""
	// DiscardOwn gives the deck a discard pile of its own (Invocation, Red
	// Skull's side schemes, each Wrecking Crew encounter deck).
	DiscardOwn DiscardRule = "own"
	// DiscardNone never discards the cards: one tucked under a card leaving
	// the table goes to the bottom of its deck (Weather, Labor, Gift).
	DiscardNone DiscardRule = "none"
	// DiscardBottom puts a discarded card at the bottom of its deck: the
	// cards discarded from the deck's top go under it, and so does a card
	// tucked under a card leaving the table (Sense, Spiral's Show deck). An
	// encounter deck cannot have it.
	DiscardBottom DiscardRule = "bottom"
)

// Valid reports whether r is one of the supported discard rules.
func (r DiscardRule) Valid() bool {
	switch r {
	case DiscardOwner, DiscardOwn, DiscardNone, DiscardBottom:
		return true
	default:
		return false
	}
}

// Difficulty selects the scenario setup variant.
type Difficulty string

// Supported difficulties.
const (
	Standard Difficulty = "standard"
	Expert   Difficulty = "expert"
)

// Threat is a threat amount, fixed or scaled by the number of players.
type Threat struct {
	Value     int  `json:"value"`
	PerPlayer bool `json:"perPlayer"`
}

// Face types the code reads (Face.Type): marvelcdb type_code values.
const (
	FaceTypeHero             = "hero"
	FaceTypeAlterEgo         = "alter_ego"
	FaceTypeVillain          = "villain"
	FaceTypeLeader           = "leader"
	FaceTypeMainScheme       = "main_scheme"
	FaceTypeSideScheme       = "side_scheme"
	FaceTypePlayerSideScheme = "player_side_scheme"
	FaceTypeObligation       = "obligation"
)

// IsSchemeFace reports whether a face of the given type is a scheme: a main
// scheme, a side scheme or a player side scheme.
func IsSchemeFace(faceType string) bool {
	switch faceType {
	case FaceTypeMainScheme, FaceTypeSideScheme, FaceTypePlayerSideScheme:
		return true
	default:
		return false
	}
}

// IsPlayerCardType reports whether cards of the given marvelcdb type go in a
// player's deck or play area: allies, events, resources, supports and
// upgrades.
func IsPlayerCardType(typeCode string) bool {
	switch typeCode {
	case "ally", "event", "resource", "support", "upgrade":
		return true
	default:
		return false
	}
}

// Face is one printed side of a card.
type Face struct {
	Name           string   `json:"name"`
	Subname        string   `json:"subname,omitempty"`
	Type           string   `json:"type"`            // marvelcdb type_code, or "rules" for a rules card
	Stage          string   `json:"stage,omitempty"` // "I", "1A"...
	Size           Size     `json:"size"`
	Images         []string `json:"images"` // tried in order
	HandSize       int      `json:"handSize,omitempty"`
	StartingThreat *Threat  `json:"startingThreat,omitempty"`
	// Localized holds the overrides of the face per language code, e.g. "fr".
	Localized map[string]Localized `json:"localized,omitempty"`
}

// Localized holds the overrides of a face or an index entry in one language;
// empty fields fall back to English. Index entries only use Name.
type Localized struct {
	Name    string `json:"name,omitempty"`
	Subname string `json:"subname,omitempty"`
	// Images are tried before the English images, or instead of them when Size
	// is set: the English images have another layout.
	Images []string `json:"images,omitempty"`
	// Size is the size of the face in this language, set when its scan has
	// another layout than the English card. Only the display uses it: the
	// server lays the table out with Face.Size, since all the players share one
	// geometry whatever their language.
	Size Size `json:"size,omitempty"`
}

// IsZero reports whether the override has nothing to override, so it would
// only add an empty entry to the JSON.
func (l Localized) IsZero() bool {
	return l.Name == "" && l.Subname == "" && len(l.Images) == 0 && l.Size == ""
}

// Card is a physical card with one or more faces.
type Card struct {
	Code     string   `json:"code"` // canonical base code, e.g. "01097"
	Faces    []Face   `json:"faces"`
	Set      string   `json:"set,omitempty"` // marvelcdb card_set_code
	Back     Back     `json:"back"`
	Quantity int      `json:"quantity"`
	Aliases  []string `json:"aliases,omitempty"`  // face codes and reprint codes resolving here
	SetAside []string `json:"setAside,omitempty"` // player card: cards a deck with it sets aside at setup
	// Starting marks a player card with the Starting keyword: setup puts it in
	// its seat's hand.
	Starting bool `json:"starting,omitempty"`
}

// FaceOfType returns the index of the first face of the card of the given
// type (a FaceType constant), and false, with index 0, when it has none.
func (c Card) FaceOfType(faceType string) (int, bool) {
	for i, face := range c.Faces {
		if face.Type == faceType {
			return i, true
		}
	}
	return 0, false
}

// HeroFace returns the hero face of an identity card, or its first face when
// no face is a hero face. The card must have a face.
func (c Card) HeroFace() Face {
	i, _ := c.FaceOfType(FaceTypeHero)
	return c.Faces[i]
}

// IsVillain reports whether the card is a villain the players face: its first
// face is a villain, or a leader, as Civil War's Iron Man is.
func (c Card) IsVillain() bool {
	if len(c.Faces) == 0 {
		return false
	}
	faceType := c.Faces[0].Type
	return faceType == FaceTypeVillain || faceType == FaceTypeLeader
}

// Set kinds the code reads (Set.Kind, SetRef.Kind): marvelcdb
// card_set_type_name_code values.
const (
	SetKindHero        = "hero"
	SetKindHeroSpecial = "hero_special"
	SetKindVillain     = "villain"
	SetKindLeader      = "leader"
	SetKindUnderling   = "underling"
	SetKindModular     = "modular"
	SetKindStandard    = "standard"
	SetKindExpert      = "expert"
	SetKindMainScheme  = "main_scheme"
	SetKindNemesis     = "nemesis"
)

// Set is a named group of cards (hero, villain, modular, standard, expert...).
type Set struct {
	Code  string   `json:"code"`
	Name  string   `json:"name"`
	Kind  string   `json:"kind"`
	Cards []string `json:"cards"`
	// InPlay lists, per difficulty, the cards of the set that start in play
	// instead of in the encounter deck (the "Setup." keyword, or the cards a
	// main scheme set's 1A Setup puts in play: Daily Bugle, Out Front, Master
	// Key).
	InPlay map[Difficulty][]FaceRef `json:"inPlay,omitempty"`
	// Setup lists the cards a hero set's identity Setup puts in play, which
	// start in their player's row right of the identity instead of in the
	// deck (Spectrum's energy forms). Unlike InPlay, it does not depend on the
	// difficulty.
	Setup []FaceRef `json:"setup,omitempty"`
	// Unlisted sets are left out of the lobby, e.g. the PvP standard set.
	Unlisted bool      `json:"unlisted,omitempty"`
	Side     *SideDeck `json:"side,omitempty"` // hero_special set used as a side deck
	// SetAside lists the cards the set puts aside at setup: a hero set's go
	// to its player's set-aside pile, an encounter set's (modular, standard,
	// expert or main scheme) to the scenario's set-aside pile, out of the
	// encounter deck, as Dreadpool's do for Crisis of Infinite Deadpools.
	SetAside []string `json:"setAside,omitempty"`
}

// SideDeck describes how a hero's extra deck (a "side deck" in the rules
// reference) is set up. Its cards are always shuffled at setup.
type SideDeck struct {
	Label     string      `json:"label"`               // "Invocation": "Invocation deck"
	TopFaceUp bool        `json:"topFaceUp,omitempty"` // top card faceup for everyone
	Discard   DiscardRule `json:"discard,omitempty"`   // where its cards are discarded
	// Back is the printed back every card of the deck shows, captioned with
	// the deck's label; curated data must give it.
	Back Back `json:"back,omitempty"`
	// Encounter makes the deck's cards encounter cards, owned by nobody, as
	// Elektra's Ninja deck holds; such a deck has the encounter back.
	Encounter bool `json:"encounter,omitempty"`
}

// Hero links a hero identity card to its set, obligation, nemesis and side
// decks.
type Hero struct {
	Identity   string   `json:"identity"`
	Set        string   `json:"set"`
	Obligation string   `json:"obligation,omitempty"`
	Nemesis    string   `json:"nemesis,omitempty"`
	SideDecks  []string `json:"sideDecks,omitempty"` // set codes, in the printed order of their cards
}

// FaceRef points at one face of a card.
type FaceRef struct {
	Card string `json:"card"`
	Face int    `json:"face"`
	// With is the key of the stage this in-play card is laid out after.
	With string `json:"with,omitempty"`
}

// Pile is a labelled stack of cards on the scenario table.
type Pile struct {
	Key   string   `json:"key"`
	Label string   `json:"label"`
	Cards []string `json:"cards"`
	// Deck is the key of the scenario deck laid out right before this stage.
	Deck string `json:"deck,omitempty"`
	// Shuffle makes setup shuffle the stage's cards after its first listed
	// card, which stays first, as Mansion Attack's 1A has its 2A rooms
	// shuffled under it.
	Shuffle bool `json:"shuffle,omitempty"`
}

// ScenarioDeck is a named deck a scenario owns, apart from the classic
// encounter deck.
type ScenarioDeck struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	// Sets and Cards fill the deck: every copy of the cards of Sets, then of
	// Cards, minus the cards the scenario places apart.
	Sets  []string `json:"sets,omitempty"`
	Cards []string `json:"cards,omitempty"`
	// ModularCards lists the cards the deck takes, after Cards, from the
	// modular sets the host picks: every copy of a listed card whose set is
	// picked, as the Show environments of Spiral's Show deck. They stay out of
	// the encounter deck and of their set's set-aside pile; a listed card whose
	// set is not picked is not in the game.
	ModularCards []string `json:"modularCards,omitempty"`
	// Drawn has setup take cards at random from another scenario deck, on top
	// of the cards above: Baron Zemo's hidden evidence. Nil for a deck that
	// draws none, as an ordered or an encounter deck.
	Drawn *DrawnCards `json:"drawn,omitempty"`
	// Ordered keeps the listed order instead of shuffling the deck at setup.
	Ordered bool `json:"ordered,omitempty"`
	// Discard tells where the deck's cards are discarded.
	Discard DiscardRule `json:"discard,omitempty"`
	// Encounter makes the deck an encounter deck: dealt from, boosts dealt
	// from, revealed, like the classic encounter deck.
	Encounter bool `json:"encounter,omitempty"`
	// Compact draws the deck and its own discard pile compact (80 x 112), for
	// a scenario that lays many decks out on the villain's row.
	Compact bool `json:"compact,omitempty"`
}

// DrawnCards are the cards a scenario deck draws at random from another one at
// setup, in secret: for each group of OneOf, one card of the group leaves the
// deck From for the deck that draws it, where it is at home from then on. The
// other cards of the groups stay in From.
type DrawnCards struct {
	From  string     `json:"from"`  // scenario deck key
	OneOf [][]string `json:"oneOf"` // groups of card codes, all among the Cards of From
}

// ScenarioArea is an out-of-play game area a scenario adds to the table, such
// as The Collection of Infiltrate the Museum: one shared, public pile of
// faceup cards, next to the victory display. Players move cards in and out of
// it by hand, player and encounter cards alike.
type ScenarioArea struct {
	Key   string `json:"key"`
	Label string `json:"label"` // "The Collection"
}

// Start describes the initial table layout of a scenario.
type Start struct {
	Top    map[string]FaceRef `json:"top"`
	InPlay []FaceRef          `json:"inPlay,omitempty"`
	// SetAside lists the cards set aside at this difficulty only, one card per
	// code listed, after the scenario's own set-aside cards: Kang's later
	// versions, Standard or Expert. A card another difficulty sets aside and
	// this one does not is out of the game at this difficulty.
	SetAside []string `json:"setAside,omitempty"`
	// Decks gives the start of the scenario decks at this difficulty, keyed by
	// scenario deck key; a deck without an entry starts as DeckStart's zero
	// value: its cards enter the table on face 0.
	Decks map[string]DeckStart `json:"decks,omitempty"`
}

// DeckStart is the start of a scenario deck at one difficulty: Mansion
// Attack's villains enter play on their side B in Expert.
type DeckStart struct {
	// Face is the face the cards of the deck enter the table on, through a
	// play or a reveal from the deck. Every card of the deck has it.
	Face int `json:"face,omitempty"`
}

// Scenario is a hand-curated scenario setup.
type Scenario struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Pack       string `json:"pack"`
	VillainSet string `json:"villainSet"`
	// Sets lists the encounter sets the scenario's rules add to the villain
	// set; they join the classic encounter deck as a modular set does.
	Sets []string `json:"sets,omitempty"`
	// SetsAside lists the encounter sets the scenario's rules bring besides
	// the villain set and set aside whole, their "Setup." cards included, each
	// in a pile of its own as ModularsAside does for a picked modular set:
	// Mister Sinister's Flight, Super Strength and Telepathy.
	SetsAside   []string             `json:"setsAside,omitempty"`
	Piles       []Pile               `json:"piles"`
	Start       map[Difficulty]Start `json:"start"`
	SetAside    []string             `json:"setAside,omitempty"`
	Recommended []string             `json:"recommended,omitempty"` // modular set codes
	Decks       []ScenarioDeck       `json:"decks,omitempty"`
	// SelfContained scenarios use only their own cards.
	SelfContained bool `json:"selfContained,omitempty"`
	// NoObligations keeps the heroes' obligations out of the encounter deck,
	// as Kang's setup removes them from the game; their nemesis sets are set
	// aside as usual.
	NoObligations bool `json:"noObligations,omitempty"`
	// ModularsAside sets each modular set the host picks aside in a pile of
	// its own instead of the encounter deck, as The Hood's setup sets seven
	// aside for the players to shuffle in one at a time.
	ModularsAside bool `json:"modularsAside,omitempty"`
	// ShuffleStages lists the keys of the stages whose places in the villain's
	// row setup shuffles among themselves, as the Four Horsemen's; the other
	// stages keep theirs. The deck of a stage and the cards in play with it
	// follow it.
	ShuffleStages []string `json:"shuffleStages,omitempty"`
	// Active is the key of the stage the active counter starts under; empty
	// when the scenario has no active counter. When ShuffleStages lists the
	// stage, Active stands for its place in Piles: the counter starts under the
	// stage that took that place.
	Active string `json:"active,omitempty"`
	// MainSchemes lists the main scheme sets the scenario is played with, one
	// of which the host picks; empty when the scenario has its own main scheme.
	MainSchemes []string `json:"mainSchemes,omitempty"`
	// Areas lists the scenario's own out-of-play game areas.
	Areas []ScenarioArea `json:"areas,omitempty"`
}

// AllSetAside returns the cards the scenario sets aside at any difficulty: its
// own, then those of each start, whose order is not defined.
func (s Scenario) AllSetAside() []string {
	codes := slices.Clone(s.SetAside)
	for _, start := range s.Start {
		codes = append(codes, start.SetAside...)
	}
	return codes
}

// MainSchemeStage is the key of the stage setup makes of the main scheme of
// the chosen main scheme set; a scenario with main schemes has no pile of its
// own under that key.
const MainSchemeStage = "scheme"

// PackFile is the content of one generated pack file.
//
//nolint:revive // pack.File would read as a file of the file system.
type PackFile struct {
	Code      string     `json:"code"`
	Name      string     `json:"name"`
	Position  int        `json:"position"`
	Cards     []Card     `json:"cards"`
	Sets      []Set      `json:"sets"`
	Heroes    []Hero     `json:"heroes,omitempty"`
	Scenarios []Scenario `json:"scenarios,omitempty"`
}

// PackRef is an index entry locating a pack file.
//
//nolint:revive // PackRef is also the name of this entry in the web app's types.
type PackRef struct {
	Code     string `json:"code"`
	Name     string `json:"name"`
	File     string `json:"file"`
	Position int    `json:"position"`
	// Localized holds the overrides of the entry per language code, e.g. "fr".
	Localized map[string]Localized `json:"localized,omitempty"`
}

// ScenarioRef is an index entry describing a scenario of the whole range.
type ScenarioRef struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Pack        string   `json:"pack"`
	Image       string   `json:"image"`
	Supported   bool     `json:"supported"`
	Recommended []string `json:"recommended"`
	// SelfContained scenarios use only their own cards.
	SelfContained bool `json:"selfContained,omitempty"`
	// MainSchemes lists the main scheme sets the scenario is played with.
	MainSchemes []string `json:"mainSchemes,omitempty"`
	// Sets lists the encounter sets that come with the scenario besides its
	// villain set, which the lobby does not offer as modular sets: the sets its
	// rules add to the villain set (Scenario.Sets), then those they set aside
	// whole (Scenario.SetsAside), then those with a card it sets aside
	// (Scenario.SetAside, then Start.SetAside), such as the Ship Command set of
	// Escape the Museum.
	Sets []string `json:"sets,omitempty"`
	// Localized holds the overrides of the entry per language code, e.g. "fr".
	Localized map[string]Localized `json:"localized,omitempty"`
}

// SetRef is an index entry describing a set the lobby can offer.
type SetRef struct {
	Code string `json:"code"`
	Name string `json:"name"`
	Pack string `json:"pack"`
	Kind string `json:"kind"`
	// Recommended lists the modular sets recommended with a main scheme set.
	Recommended []string `json:"recommended,omitempty"`
	// Localized holds the overrides of the entry per language code, e.g. "fr".
	Localized map[string]Localized `json:"localized,omitempty"`
}

// Index lists every pack, scenario and set available.
type Index struct {
	Version   int           `json:"version"` // 1
	Packs     []PackRef     `json:"packs"`
	Scenarios []ScenarioRef `json:"scenarios"` // the whole range, release order, Supported=false when not curated
	Sets      []SetRef      `json:"sets"`      // modular, standard, expert and main scheme sets the lobby can offer
}
