// Wire types. They mirror the Go JSON: internal/pack/types.go,
// internal/game/{game,state,view,action}.go, internal/decks and
// internal/server/protocol.go. Fields the Go side marks omitempty are
// optional here.

// ---- Card packs (internal/pack) ----

export type Size = 'std' | 'land' | 'dstd' | 'dland';
export type Back = 'player' | 'encounter' | 'villain';
export type Difficulty = 'standard' | 'expert';

/** A card face. The pack JSON also carries handSize and startingThreat, which the client never reads. */
export interface PackFace {
  name: string;
  subname?: string;
  type: string;
  stage?: string;
  size: Size;
  images: string[];
  localized?: Record<string, PackLocalized>; // by language code, e.g. "fr"
}

/** The overrides of a face or an index entry in one language; absent fields fall back to English. */
export interface PackLocalized {
  name?: string;
  subname?: string;
  images?: string[]; // tried before the English images, or instead of them with a size
  size?: Size; // face only: set when the localized scan has another layout than the English card
}

export interface PackCard {
  code: string;
  faces: PackFace[];
  set?: string;
  back: Back;
  quantity: number;
  aliases?: string[];
  setAside?: string[]; // player card: cards a deck with it sets aside at setup
  starting?: boolean; // player card with the Starting keyword: setup puts it in its seat's hand
}

export interface PackRef {
  code: string;
  name: string;
  file: string;
  position: number;
  localized?: Record<string, PackLocalized>; // name only, by language code
}

export interface ScenarioRef {
  id: string;
  name: string;
  pack: string;
  image: string;
  supported: boolean;
  recommended: string[];
  selfContained?: boolean;
  mainSchemes?: string[]; // the main scheme sets it is played with, one chosen as a modular set
  /**
   * The encounter sets that come with the scenario besides its villain set, never offered as
   * modular sets: those its rules add to the villain set, then those they set aside whole, then
   * those it sets cards of aside.
   */
  sets?: string[];
  localized?: Record<string, PackLocalized>; // name only, by language code
}

export interface SetRef {
  code: string;
  name: string;
  pack: string;
  kind: string;
  recommended?: string[]; // modular sets added with it, for a main scheme set
  localized?: Record<string, PackLocalized>; // name only, by language code
}

export interface Index {
  version: number;
  packs: PackRef[];
  scenarios: ScenarioRef[];
  sets: SetRef[];
}

/** The cards of a started game, from GET /api/games/{id}/cards: one entry per distinct card. */
export interface CardPool {
  version: number;
  cards: PackCard[];
}

// ---- Game view (internal/game) ----

export type Phase = 'lobby' | 'playing' | 'ended';
export type Role = 'player' | 'spectator';
export type Zone = 'table' | 'hand' | 'pile' | 'stage';
export type PileKind =
  | 'deck'
  | 'discard'
  | 'encounter'
  | 'encounterDiscard'
  | 'victory'
  | 'aside'
  /** A hero's extra deck ("side deck"): `side:p<seat>:<i>`, private to its owner like a deck. */
  | 'sideDeck'
  /** The discard pile of a side deck, `sided:p<seat>:<i>`, paired by seat and index; only some have one. */
  | 'sideDiscard'
  /** A deck the scenario owns that is not an encounter deck, `sdeck:<key>`. */
  | 'scenarioDeck'
  /** The discard pile of a scenario deck, `sdisc:<key>`. */
  | 'scenarioDiscard'
  /**
   * An out-of-play area of the scenario's own, `area:<key>`: shared and public like the victory
   * display, named by its label ("The Collection").
   */
  | 'scenarioArea';

/**
 * A seat, "p0".."p3": one deck at the table, so a player holding several decks
 * has several seats. It says whose hand or whose view, never a place on the
 * table: the table is one surface.
 */
export type Area = `p${number}`;

export interface CardView {
  id: string;
  code?: string; // absent for a face-down table card
  face: number;
  faceDown?: boolean;
  back: Back;
  owner: number; // seat, -1 for no owner
  zone: Zone;
  x: number;
  y: number;
  z: number;
  /**
   * The card this one is tucked directly under, in its stack's chain: a main card (none) first,
   * each card holding at most one.
   */
  parent?: string;
  onPile?: string;
  exhausted?: boolean;
  tokens?: Record<string, number>;
  status?: Record<string, number>;
  /** Signed stat modifiers by stat ("atk", "thw", "def", "sch", "rec", "hp"): never 0. */
  mods?: Record<string, number>;
  stage?: string;
  identity?: boolean; // a player's hero or alter-ego card: it never leaves the table
  /**
   * The pile id of the side deck or scenario deck a card of one returns to,
   * sent whatever its face: everyone sees which deck a card came from. Absent
   * on a face-down table card at home in a scenario deck: it came out of the
   * encounter deck, and its home would tell what it is. Absent for every other
   * card, whose home the client infers.
   */
  home?: string;
  /**
   * The pile id of the side deck a card of one belongs to: that side deck is
   * the only one that takes the card. A face-down table card hides it, as it
   * hides its code, unless the card is at home in that side deck. Absent for
   * every other card.
   */
  sideDeck?: string;
}

export interface PileView {
  id: string;
  kind: PileKind;
  owner: number;
  x: number;
  y: number;
  count: number;
  cards?: string[]; // bottom to top, public piles only; a topFaceUp side deck lists its top card alone
  /**
   * The name of a side deck or a scenario deck and of its discard pile ("Invocation"), or of a
   * scenario area ("The Collection").
   */
  label?: string;
  /** A side deck whose top card everyone sees. */
  topFaceUp?: boolean;
  /**
   * A side deck of encounter cards, owned by nobody (Elektra's Ninja deck): its top card goes onto
   * the encounter deck.
   */
  encounter?: boolean;
  /** A compact scenario deck or discard pile, drawn smaller (80 x 112 instead of 112 x 157). */
  compact?: boolean;
  /**
   * The printed back the cards of a side deck share, drawn captioned with the deck's label; absent on
   * any other pile.
   */
  back?: Back;
  /**
   * The pile the cards of a side deck or a scenario deck are discarded to: its own discard pile,
   * or its owner's ("disc:p0", "encd"), or the deck itself when they go to its bottom; absent when
   * they are never discarded.
   */
  discard?: string;
  /**
   * The back of the top card of a player's deck, an encounter deck or a scenario deck, shown to
   * everyone: an encounter card on top of a player's deck shows its encounter back, a player's card
   * on top of the encounter deck its player back. Absent for any other pile, a side deck (see
   * `back`), an empty deck, and a deck with a card revealed on it.
   */
  topBack?: Back;
}

/** One deck slot of a player: a seat at the table once the game starts. */
export interface DeckView {
  area?: Area;
  hero?: string;
  heroName?: string;
  heroImage?: string; // the hero face image of the identity
  deckName?: string;
  ready: boolean;
  handCount: number;
}

export interface PlayerView {
  name: string;
  color: number;
  host: boolean;
  ready: boolean; // every deck slot holds a deck
  online: boolean; // has a connection open, in any tab
  decks: DeckView[];
}

/** Points at one face of a card: its canonical code and face index. */
export interface FaceRef {
  card: string;
  face: number;
  with?: string; // the key of the stage this in-play card is laid out after
}

/**
 * A piece of a history line: plain text, or the printed name of a card. A card
 * name refers to the face it names, so it can be shown in the viewer's
 * language; `text` is the English name.
 */
export interface LogPart {
  text: string;
  card?: boolean;
  ref?: FaceRef;
}

export interface LogView {
  who: string;
  color: number; // the colour of the player who wrote the line
  text: string;
  at: string; // RFC 3339
  undone?: boolean;
  cards?: string[];
  /** The text in parts, card names flagged; absent when the line names no card. */
  parts?: LogPart[];
}

export interface YouView {
  role?: Role; // absent for an unknown token
  name?: string;
  color: number;
  host: boolean;
  areas?: Area[]; // the viewer's own seats, in order
}

export interface Stage {
  key: string;
  label: string;
  current: string;
  cards: string[];
  villain?: boolean; // a villain's stage: decides what carries over on a stage change
  /** Its cards after the first lie in the random order setup drew, the order players advance in. */
  shuffled?: boolean;
}

export interface Arrow {
  from: string;
  to: string;
  seat: number;
}

/** A spot of the table in table units, or of the screen in px. */
export interface Point {
  x: number;
  y: number;
}

export interface PrivateView {
  pile: string;
  mode: 'top' | 'search';
  cards: string[]; // top first
}

/** A marker lying on the table: the first player token, or the active counter. */
export type MarkerName = 'firstPlayer' | 'active';

/** Every marker, in draw order. */
export const MARKERS: readonly MarkerName[] = ['firstPlayer', 'active'];

/**
 * Where a marker lies; undefined for a marker the table does not have: the first player token in a
 * one-hero game, the active counter when the scenario has none.
 */
export function markerPoint(
  table: Pick<TableView, MarkerName>,
  name: MarkerName,
): Point | undefined {
  return name === 'active' ? table.active : table.firstPlayer;
}

export interface TableView {
  cards: CardView[];
  piles: PileView[];
  hands?: Partial<Record<Area, string[]>>; // the hands of the viewer's own seats only
  stages: Stage[];
  /** The first player token, absent in a one-hero game: a single seat has no one to pass it to. */
  firstPlayer?: Point;
  /** The active counter, absent when the scenario has none. */
  active?: Point;
  arrows?: Arrow[];
  private?: PrivateView;
}

export interface LobbyConfig {
  scenario: string;
  difficulty: Difficulty | ''; // empty until the host picks a first scenario
  standard: string;
  expert: string;
  modulars: string[];
}

export interface View {
  id: string;
  phase: Phase;
  you: YouView;
  players: PlayerView[];
  spectators: number;
  config: LobbyConfig;
  table?: TableView;
  log: LogView[];
  canUndo?: boolean;
}

/**
 * The deck slots of a game across all its players, so the heroes at the table. Mirrors maxSeats in
 * internal/game/lobby.go.
 */
export const MAX_SEATS = 4;

/** The seats taken: a seat is one deck slot, so a player with two decks takes two. */
export function seatCount(view: View): number {
  return view.players.reduce((sum, player) => sum + player.decks.length, 0);
}

/** The host's name, or "the host" while no player holds the role. */
export function hostName(view: View): string {
  return view.players.find((player) => player.host)?.name ?? 'the host';
}

// ---- Actions ----

export type ActionKind =
  | 'move'
  | 'attach'
  | 'detach' // a tucked card taken off its stack, alone, to `x`, `y`
  | 'toHand'
  | 'toDeck'
  | 'discard'
  | 'toPile'
  | 'play'
  | 'exhaust'
  | 'readyAll' // ready every exhausted table card, whoever owns it
  | 'flip'
  | 'token'
  | 'status'
  | 'modifier' // add `delta`, signed, to the stat modifier `name` of a card
  | 'chooseStage'
  | 'draw'
  | 'reveal'
  | 'deal'
  | 'discardTop'
  | 'asideTop' // the top `n` cards of `pile`, a deck, set aside out of play
  | 'shuffle'
  | 'shuffleBack'
  | 'shuffleIn' // set-aside cards shuffled into their deck, or alone on top of it (`where: 'top'`)
  | 'reorderTop'
  | 'handOrder'
  | 'marker' // a table marker moved: `name`, `x`, `y`
  | 'arrowAdd'
  | 'arrowClear'
  | 'look' // open a private view of the top `n` cards of `pile`
  | 'search' // open a private view of the whole `pile`
  | 'closeView' // close the view; `where: 'shuffle'` also shuffles the pile
  | 'group' // several cards moved at once: `actions`, all of one kind
  | 'undo';

/**
 * An action as a client sends it. Which fields matter depends on `kind`.
 *
 * Left out on purpose, because the server fills them while resolving the
 * action: `renames` (new card ids), `seat` and `seats` (acting seats, for arrows),
 * `exhausted`, `faceDown` and `face` (outcome of an exhaust or a flip), and
 * `area` of a draw (the hand of the deck drawn from).
 */
export interface Action {
  kind: ActionKind;
  card?: string;
  target?: string; // card id (attach, arrow, play or deal under it) or pile id
  /**
   * For draw, a side deck, without it the credited seat's deck; for play, the deck whose top card
   * is played; for reveal, the viewer's deck or side deck, without it the encounter deck; for
   * toDeck, the deck the card goes into, one of its owner's or, for an encounter card, a player's
   * deck (Mysterio), without it the card's home deck.
   */
  pile?: string;
  /**
   * For toDeck, the deck whose top card goes, unknown to the client: the server takes that card
   * (Elektra's Ninja deck's top card onto the encounter deck), and no `card` is sent.
   */
  from?: string;
  area?: Area; // whose hand (handOrder), or who is dealt a card (deal)
  x?: number;
  y?: number;
  /** An explicit Play: the card lands face up, even out of a deck that hides its cards. A drag sends none. */
  faceUp?: boolean;
  n?: number;
  name?: string; // token, status or modifier name, or the marker moved (MarkerName)
  delta?: number;
  face?: number; // chosen stage face
  where?: 'top' | 'bottom' | 'shuffle';
  stage?: string;
  cards?: string[]; // new order, for reorderTop and handOrder
  actions?: Action[]; // one per card of a group: move, toHand, toDeck, discard or toPile
}

// ---- Live session (internal/server/protocol.go) ----

/** A spot of the table, in table units: where a cursor is, or what a ping points at. */
export type PresencePoint = Point;

/**
 * A drag in progress: the cards dragged, or a marker, and where
 * their corner is, in table units.
 */
export interface PresenceDrag {
  /** Empty for a marker, which carries no card. */
  cards: string[];
  /** The marker dragged (its MarkerName). */
  token?: MarkerName;
  x: number;
  y: number;
}

/** The fields a presence message relays; each is absent when it did not change. */
export interface PresenceFields {
  cursor?: PresencePoint | null; // null while the viewer is off the table: hand raised, dialog open
  preview?: string; // id of the card or pile being previewed, '' once cleared
  drag?: PresenceDrag | null; // null once the drag ended
  ping?: PresencePoint;
}

/** What is known of another viewer: the last value of each relayed field. */
export interface PresenceState extends PresenceFields {
  color: number;
  name: string;
  /** When their last message came, in ms since the epoch. */
  at: number;
  /** When their last ping came: a ping is an event, not a state. */
  pingAt?: number;
}

/** A card of an imported deck that the game cannot use. */
export interface UnsupportedCard {
  code: string;
  name: string;
  pack: string;
  qty: number;
}

export interface SessionError {
  id?: number; // id of the action this error answers, when it answers one
  code: string;
  message: string;
}
