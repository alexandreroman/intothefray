import {
  boxGrid,
  boxRows,
  canShuffleIn,
  pileTitle,
  tileActions,
  zoomRoom,
  zoomShift,
  type TileContext,
} from './boxes';
import type { CardView, PileView, View } from '../lib/types';
import { card, pile, playingView, seated } from './fixtures.testing';
import { cssRule, tokensRule } from '../styles/tokens.testing';
import boxSource from './CardBox.svelte?raw';
import dialogSource from '../components/Dialog.svelte?raw';

/** A card of that seat's, in one of the piles. */
function pileCard(id: string, owner: number): CardView {
  return card(id, { owner, zone: 'pile' });
}

const PILES: PileView[] = [
  pile('deck:p0', { owner: 0 }),
  pile('deck:p1', { owner: 1, y: 330 }),
  pile('aside:p1', { kind: 'aside', owner: 1 }),
  pile('deck:p2', { owner: 2, y: 660 }),
  pile('aside:p2', { kind: 'aside', owner: 2 }),
];

const WITH_ENC: PileView[] = [...PILES, pile('enc', { kind: 'encounter' })];

/** Alex plays p0 and p1 (Spider-Man); Sam sits at p2. */
function makeView(): View {
  return playingView({
    you: { role: 'player', name: 'Alex', color: 0, host: true, areas: ['p0', 'p1'] },
    players: [
      seated(
        'Alex',
        0,
        [
          { area: 'p0', heroName: 'Iron Man' },
          { area: 'p1', heroName: 'Spider-Man' },
        ],
        true,
      ),
      seated('Sam', 1, [{ area: 'p2' }]),
    ],
    table: { piles: PILES, firstPlayer: { x: 0, y: 0 } },
  });
}

function contextOf(view: View): TileContext {
  return { view, selected: 0, sizeOf: () => 'std' };
}

function pileOf(id: string): PileView {
  const found = PILES.find((p) => p.id === id);
  if (!found) {
    throw new Error(`no pile ${id}`);
  }
  return found;
}

describe('a player with two decks', () => {
  it('own pile box for second seat', () => {
    const view = makeView();
    const tiles = tileActions(pileCard('c', 1), pileOf('deck:p1'), contextOf(view));
    expect(tiles.map((tile) => tile.id)).toEqual(['draw', 'play', 'discard', 'bottom']);
    // Played to the row of its own deck, not the selected one's, face up though its deck hides it.
    // 40 past p1's deck at 0–112, in its row.
    expect(tiles[1]?.run()).toEqual({ kind: 'play', card: 'c', x: 160, y: 330, faceUp: true });

    const aside = tileActions(pileCard('a', 1), pileOf('aside:p1'), contextOf(view));
    expect(aside.map((tile) => tile.id)).toEqual(['play', 'discard', 'bottom', 'shuffle']);
    expect(canShuffleIn(pileOf('aside:p1'), [0, 1], WITH_ENC)).toBe(true);
    // Without an encounter deck on the table there is nothing to shuffle into.
    expect(canShuffleIn(pileOf('aside:p1'), [0, 1], PILES)).toBe(false);
    expect(pileTitle(pileOf('deck:p1'), view)).toBe('Your Spider-Man deck');
  });

  it('plays an own card of a shared pile to the row of its own deck', () => {
    const view = makeView();
    const won = pileCard('v', 1);
    view.table!.cards = [won];
    const victory = pile('vic', { kind: 'victory', cards: ['v'] });
    const tiles = tileActions(won, victory, contextOf(view));
    const play = tiles.find((tile) => tile.id === 'play');
    // Seat 1's row, though seat 0 is selected.
    expect(play?.run()).toEqual({ kind: 'play', card: 'v', x: 160, y: 330, faceUp: true });
  });

  it("keeps another player's deck and set-aside cards out", () => {
    const view = makeView();
    expect(tileActions(pileCard('s', 2), pileOf('deck:p2'), contextOf(view))).toEqual([]);
    expect(tileActions(pileCard('s', 2), pileOf('aside:p2'), contextOf(view))).toEqual([]);
    expect(canShuffleIn(pileOf('aside:p2'), [0, 1], WITH_ENC)).toBe(false);
    expect(pileTitle(pileOf('deck:p2'), view)).toBe("Sam's deck");
  });
});

describe('a scenario area box', () => {
  const area = pile('area:collection', {
    kind: 'scenarioArea',
    label: 'The Collection',
    cards: ['mine', 'sams', 'enemy'],
  });

  /** The two-deck table with The Collection, the discard piles and the encounter piles. */
  function viewWithArea(): View {
    const view = makeView();
    view.table!.cards = [
      pileCard('mine', 1),
      pileCard('sams', 2),
      card('enemy', { owner: -1, zone: 'pile', back: 'encounter' }),
    ];
    view.table!.piles = [
      ...WITH_ENC,
      pile('disc:p1', { kind: 'discard', owner: 1 }),
      pile('disc:p2', { kind: 'discard', owner: 2 }),
      pile('encd', { kind: 'encounterDiscard' }),
      area,
    ];
    return view;
  }

  it("acts as the victory display does: Discard sends a card to its owner's discard pile", () => {
    const view = viewWithArea();
    const own = tileActions(view.table!.cards[0]!, area, contextOf(view));
    expect(own.map((tile) => tile.id)).toEqual(['play', 'discard', 'bottom', 'shuffle']);
    expect(own.find((tile) => tile.id === 'discard')?.run()).toEqual({
      kind: 'discard',
      card: 'mine',
    });
    // Sam's card is shared too: played or discarded, not put into Sam's deck.
    const sams = tileActions(view.table!.cards[1]!, area, contextOf(view));
    expect(sams.map((tile) => tile.id)).toEqual(['play', 'discard']);
    const enemy = tileActions(view.table!.cards[2]!, area, contextOf(view));
    expect(enemy.map((tile) => tile.id)).toEqual(['play', 'discard', 'bottom', 'shuffle']);
    expect(pileTitle(area, view)).toBe('The Collection');
  });
});

describe("a modular set's set-aside box (The Hood)", () => {
  const beastyBoys = pile('saside:beasty_boys', {
    kind: 'aside',
    label: 'Beasty Boys',
    count: 2,
    cards: ['thug', 'boss'],
  });

  function viewWithSet(): View {
    const view = makeView();
    view.table!.cards = [
      card('thug', { owner: -1, zone: 'pile', back: 'encounter' }),
      card('boss', { owner: -1, zone: 'pile', back: 'encounter' }),
    ];
    view.table!.piles = [...WITH_ENC, beastyBoys];
    return view;
  }

  it("is named after its set, in the viewer's language when the index has it", () => {
    const view = viewWithSet();
    expect(pileTitle(beastyBoys, view)).toBe('Set-aside Beasty Boys cards');
    const french = new Map([['beasty_boys', 'Les Gros Bras']]);
    expect(pileTitle(beastyBoys, view, french)).toBe('Set-aside Les Gros Bras cards');
    // Another set's name leaves it to the server's label; the scenario's own pile keeps its name.
    expect(pileTitle(beastyBoys, view, new Map([['other', 'Other']]))).toBe(
      'Set-aside Beasty Boys cards',
    );
    expect(pileTitle(pile('saside', { kind: 'aside' }), view, french)).toBe('Set-aside cards');
  });

  it('shuffles the whole set into the encounter deck, for any player', () => {
    const view = viewWithSet();
    expect(canShuffleIn(beastyBoys, [0, 1], view.table!.piles)).toBe(true);
    expect(canShuffleIn(beastyBoys, [2], view.table!.piles)).toBe(true);
    // Once the set is in the encounter deck, its pile is empty: nothing left to shuffle in.
    expect(canShuffleIn({ ...beastyBoys, count: 0, cards: [] }, [0, 1], WITH_ENC)).toBe(false);
    const tiles = tileActions(view.table!.cards[0]!, beastyBoys, contextOf(view));
    expect(tiles.map((tile) => tile.id)).toEqual(['play', 'bottom', 'shuffle']);
  });
});

describe('a discard pile box', () => {
  const DISCARDS: PileView[] = [
    pile('disc:p1', { kind: 'discard', owner: 1 }),
    pile('disc:p2', { kind: 'discard', owner: 2 }),
    pile('encd', { kind: 'encounterDiscard' }),
  ];

  /** The two-deck table with its discard piles, and the encounter deck unless left out. */
  function viewWithDiscards(withEncounterDeck = true): View {
    const view = makeView();
    const encounter = withEncounterDeck ? [pile('enc', { kind: 'encounter' })] : [];
    view.table!.piles = [...PILES, ...DISCARDS, ...encounter];
    return view;
  }

  function discardOf(id: string): PileView {
    const found = DISCARDS.find((p) => p.id === id);
    if (!found) {
      throw new Error(`no pile ${id}`);
    }
    return found;
  }

  it('shuffles an own card into its own deck from the second seat', () => {
    const view = viewWithDiscards();
    const tiles = tileActions(pileCard('d', 1), discardOf('disc:p1'), contextOf(view));
    expect(tiles.map((tile) => tile.id)).toEqual(['draw', 'play', 'shuffle']);
    expect(tiles[2]?.run()).toEqual({ kind: 'toDeck', card: 'd', where: 'shuffle' });
  });

  it('takes a card of an own discard pile to the hand, not draws it', () => {
    const view = viewWithDiscards();
    const tiles = tileActions(pileCard('d', 1), discardOf('disc:p1'), contextOf(view));
    expect(tiles[0]).toMatchObject({ id: 'draw', label: 'Take to hand' });
    expect(tiles[0]?.run()).toEqual({ kind: 'toHand', card: 'd' });
    // A deck's card is drawn.
    const deck = tileActions(pileCard('c', 1), pileOf('deck:p1'), contextOf(view));
    expect(deck[0]).toMatchObject({ id: 'draw', label: 'Draw' });
  });

  it("does not shuffle another player's card", () => {
    const view = viewWithDiscards();
    const tiles = tileActions(pileCard('s', 2), discardOf('disc:p2'), contextOf(view));
    expect(tiles.map((tile) => tile.id)).toEqual(['play']);
  });

  it('shuffles an encounter card into the encounter deck', () => {
    const view = viewWithDiscards();
    const tiles = tileActions(pileCard('e', -1), discardOf('encd'), contextOf(view));
    expect(tiles.map((tile) => tile.id)).toEqual(['play', 'shuffle']);
    expect(tiles[1]?.run()).toEqual({ kind: 'toDeck', card: 'e', where: 'shuffle' });
  });

  it('takes an encounter card of an own deck or discard pile to the hand', () => {
    // Mysterio: an encounter card put into the viewer's deck, or onto their discard pile.
    const view = viewWithDiscards();
    const deck = tileActions(pileCard('e', -1), pileOf('deck:p1'), contextOf(view));
    expect(deck.map((tile) => tile.id)).toEqual(['draw', 'play', 'discard', 'bottom']);
    expect(deck[0]?.run()).toEqual({ kind: 'toHand', card: 'e' });
    // Under the deck it lies in, which is not its home.
    expect(deck[3]?.run()).toEqual({
      kind: 'toDeck',
      card: 'e',
      where: 'bottom',
      pile: 'deck:p1',
    });
    const discard = tileActions(pileCard('e', -1), discardOf('disc:p1'), contextOf(view));
    expect(discard.map((tile) => tile.id)).toEqual(['draw', 'play', 'shuffle']);
    expect(discard[0]).toMatchObject({ label: 'Take to hand' });
  });

  it('does not shuffle without a home deck', () => {
    const view = viewWithDiscards(false);
    const tiles = tileActions(pileCard('e', -1), discardOf('encd'), contextOf(view));
    expect(tiles.map((tile) => tile.id)).toEqual(['play']);
  });
});

describe('side decks', () => {
  // Alex's Iron Man (p0) has an Invocation deck with its discard pile and a Weather deck without
  // one; Sam (p2) has an Invocation deck and its discard pile.
  const SIDE_PILES: PileView[] = [
    pile('side:p0:0', {
      kind: 'sideDeck',
      owner: 0,
      label: 'Invocation',
      topFaceUp: true,
      discard: 'sided:p0:0',
    }),
    pile('sided:p0:0', { kind: 'sideDiscard', owner: 0, label: 'Invocation' }),
    pile('side:p0:1', { kind: 'sideDeck', owner: 0, label: 'Weather' }),
    // Daredevil's Sense deck takes its discarded cards under it.
    pile('side:p0:2', { kind: 'sideDeck', owner: 0, label: 'Sense', discard: 'side:p0:2' }),
    pile('side:p2:0', { kind: 'sideDeck', owner: 2, label: 'Invocation', discard: 'sided:p2:0' }),
    pile('sided:p2:0', { kind: 'sideDiscard', owner: 2, label: 'Invocation' }),
  ];

  function viewWithSideDecks(): View {
    const view = makeView();
    view.table!.piles = [...PILES, ...SIDE_PILES];
    return view;
  }

  function sideOf(id: string): PileView {
    const found = SIDE_PILES.find((p) => p.id === id);
    if (!found) {
      throw new Error(`no pile ${id}`);
    }
    return found;
  }

  function sideCard(id: string, owner: number, home: string): CardView {
    return { ...pileCard(id, owner), home };
  }

  it('names the side decks and their discard piles after their label', () => {
    const view = viewWithSideDecks();
    expect(pileTitle(sideOf('side:p0:0'), view)).toBe('Your Iron Man Invocation deck');
    expect(pileTitle(sideOf('side:p2:0'), view)).toBe("Sam's Invocation deck");
    expect(pileTitle(sideOf('sided:p0:0'), view)).toBe('Your Iron Man Invocation discard');
    expect(pileTitle(sideOf('sided:p2:0'), view)).toBe("Sam's Invocation discard");
  });

  it('draws, plays, discards and puts under its side deck a card of an own side deck', () => {
    const view = viewWithSideDecks();
    const invocation = sideCard('i', 0, 'side:p0:0');
    const tiles = tileActions(invocation, sideOf('side:p0:0'), contextOf(view));
    expect(tiles.map((tile) => tile.id)).toEqual(['draw', 'play', 'discard', 'bottom']);
    expect(tiles[3]?.run()).toEqual({ kind: 'toDeck', card: 'i', where: 'bottom' });
  });

  it('does not discard a card of a side deck without a discard pile', () => {
    const view = viewWithSideDecks();
    const weather = sideCard('s', 0, 'side:p0:1');
    const tiles = tileActions(weather, sideOf('side:p0:1'), contextOf(view));
    expect(tiles.map((tile) => tile.id)).toEqual(['draw', 'play', 'bottom']);
  });

  it('puts a Sense card under its deck by Put at the bottom, with no Discard to the same place', () => {
    const view = viewWithSideDecks();
    const sense = sideCard('s', 0, 'side:p0:2');
    const tiles = tileActions(sense, sideOf('side:p0:2'), contextOf(view));
    expect(tiles.map((tile) => tile.id)).toEqual(['draw', 'play', 'bottom']);
    // Out of play, it is discarded under its deck.
    const victory = pile('vic', { kind: 'victory', owner: -1 });
    const outOfPlay = tileActions(sense, victory, contextOf(view));
    expect(outOfPlay.find((tile) => tile.id === 'discard')?.run()).toEqual({
      kind: 'discard',
      card: 's',
    });
  });

  it('shuffles a side discard card back into its side deck', () => {
    const view = viewWithSideDecks();
    const used = sideCard('u', 0, 'side:p0:0');
    const tiles = tileActions(used, sideOf('sided:p0:0'), contextOf(view));
    expect(tiles.map((tile) => tile.id)).toEqual(['draw', 'play', 'shuffle']);
    expect(tiles[2]?.run()).toEqual({ kind: 'toDeck', card: 'u', where: 'shuffle' });
  });

  it('takes a side discard card to the hand, and draws a side deck card', () => {
    const view = viewWithSideDecks();
    const used = sideCard('u', 0, 'side:p0:0');
    const discarded = tileActions(used, sideOf('sided:p0:0'), contextOf(view));
    expect(discarded[0]).toMatchObject({ id: 'draw', label: 'Take to hand' });
    const invocation = sideCard('i', 0, 'side:p0:0');
    const deck = tileActions(invocation, sideOf('side:p0:0'), contextOf(view));
    expect(deck[0]).toMatchObject({ id: 'draw', label: 'Draw' });
  });

  it("keeps another player's side deck out", () => {
    const view = viewWithSideDecks();
    const theirs = sideCard('t', 2, 'side:p2:0');
    expect(tileActions(theirs, sideOf('side:p2:0'), contextOf(view))).toEqual([]);
  });
});

describe('boxGrid', () => {
  // A box's width past its columns: the grid's 16 px padding on each side and the box's 1 px border.
  const FRAME = 2 * 16 + 2 * 1;

  it('fits as many tiles of the raised card as the box has room for', () => {
    // A small window's raised card, under 180 px: 3 × 150 and two 14 px gaps in the 494 px inside.
    expect(boxGrid(150, 560, 0)).toEqual({
      columns: 3,
      tile: 150,
      width: 3 * 150 + 2 * 14 + FRAME,
    });
  });

  it('keeps its tiles at 180 px at most on a large screen', () => {
    // 1200 px at most: 6 × 180 and five 14 px gaps fill 1150 px of the 1166 px inside.
    expect(boxGrid(286, 1440, 0)).toEqual({
      columns: 6,
      tile: 180,
      width: 6 * 180 + 5 * 14 + FRAME,
    });
  });

  it('keeps six columns in the widest box with a scrollbar gutter of 16 px at most', () => {
    // 1166 px inside, less the gutter: six 180 px tiles and their gaps take 1150 px.
    expect(boxGrid(180, 1440, 16).columns).toBe(6);
    expect(boxGrid(180, 1440, 17).columns).toBe(5);
  });

  it('never grows past 1200 px', () => {
    expect(boxGrid(286, 1920, 0)).toEqual(boxGrid(286, 1440, 0));
  });

  it('keeps the backdrop padding off a smaller window', () => {
    // 1000 px less the backdrop's 16 px on each side: 934 px inside, room for 4 × 180 and three
    // 14 px gaps (762 px), short of five (956 px).
    expect(boxGrid(227, 1000, 0)).toEqual({
      columns: 4,
      tile: 180,
      width: 4 * 180 + 3 * 14 + FRAME,
    });
    // A tablet's raised card, 233 px wide, at 1180 px: 1114 px inside, five columns (956 px), short
    // of six (1150 px). Upright, 226 px at 820 px: 754 px inside, three columns (568 px).
    expect(boxGrid(233, 1180, 0)).toEqual({
      columns: 5,
      tile: 180,
      width: 5 * 180 + 4 * 14 + FRAME,
    });
    expect(boxGrid(226, 820, 0)).toEqual({
      columns: 3,
      tile: 180,
      width: 3 * 180 + 2 * 14 + FRAME,
    });
  });

  it('counts the scrollbar gutter, which the box widens by', () => {
    // 964 px inside, room for 5 × 180 and four 14 px gaps (956 px).
    expect(boxGrid(180, 1030, 0).columns).toBe(5);
    // 15 px less room inside: one column fewer.
    expect(boxGrid(180, 1030, 15)).toEqual({
      columns: 4,
      tile: 180,
      width: 4 * 180 + 3 * 14 + FRAME + 15,
    });
  });

  it('shrinks one tile to the room of a very narrow window', () => {
    // 200 px less the backdrop's padding, less the grid's padding and the border: 134 px.
    expect(boxGrid(184, 200, 0)).toEqual({ columns: 1, tile: 134, width: 168 });
    expect(boxGrid(184, 200, 10)).toEqual({ columns: 1, tile: 124, width: 168 });
  });

  it('mirrors the sizes of the stylesheets it computes with', () => {
    // BACKDROP_PADDING and BOX_BORDER (Dialog.svelte), GRID_PADDING_X and GRID_GAP (CardBox.svelte).
    expect(cssRule(dialogSource, '.backdrop')).toContain('padding: 16px;');
    expect(cssRule(dialogSource, '.box')).toContain('border: 1px solid');
    const grid = cssRule(boxSource, '.mgrid');
    expect(grid).toContain('gap: 14px;');
    expect(grid).toContain('padding: 14px 16px;');
  });

  it('never gives a tile a negative width', () => {
    expect(boxGrid(185, 20, 0)).toEqual({ columns: 1, tile: 0, width: FRAME });
  });
});

describe('boxRows', () => {
  // A box three rows of 180 px tiles high: its 1 px borders, its header (14 px padding, 1 px border
  // and a 35.6 px filter), three 252 px rows with their two 14 px gaps and 14 px padding, and its
  // footer (12 px padding, 1 px border and 40 px buttons): 943.6 px, 88 % of a 1072.3 px window.
  it('opens three rows from a window whose column holds them', () => {
    expect(boxRows(180, 1073, false)).toBe(3);
    expect(boxRows(180, 1440, false)).toBe(3);
  });

  it('opens two rows on a window just short of three', () => {
    expect(boxRows(180, 1072, false)).toBe(2);
    // A tablet on its side, a laptop.
    expect(boxRows(180, 820, false)).toBe(2);
    expect(boxRows(180, 768, false)).toBe(2);
  });

  it('follows the tiles: smaller ones take three rows on a shorter window', () => {
    // Three rows of 196 px: a 775.6 px box, 88 % of a 881.4 px window.
    expect(boxRows(140, 881, false)).toBe(2);
    expect(boxRows(140, 882, false)).toBe(3);
  });

  it("counts a tablet's 44 px filter and footer buttons", () => {
    // 12.4 px taller than on a desktop: a 956 px box, 88 % of a 1086.4 px window.
    expect(boxRows(180, 1073, true)).toBe(2);
    expect(boxRows(180, 1086, true)).toBe(2);
    expect(boxRows(180, 1087, true)).toBe(3);
    // A tablet on its side and upright (1180 × 820, 820 × 1180).
    expect(boxRows(180, 820, true)).toBe(2);
    expect(boxRows(180, 1180, true)).toBe(3);
  });

  it('never opens fewer than two rows', () => {
    expect(boxRows(180, 300, false)).toBe(2);
    expect(boxRows(180, 0, false)).toBe(2);
    expect(boxRows(180, 0, true)).toBe(2);
  });

  it('mirrors the sizes of the stylesheets it computes with', () => {
    // COLUMN_MAX_SHARE and BACKDROP_PADDING (Dialog.svelte).
    expect(cssRule(dialogSource, '.box.wide')).toContain(
      'max-height: min(88vh, calc(var(--visible-height, 100vh) - 32px));',
    );
    // HEAD_FRAME and FILTER_HEIGHT (CardBox.svelte), on the page's 14px/1.4 text (tokens.css).
    const head = cssRule(boxSource, '.mhead');
    expect(head).toContain('padding: 14px 16px;');
    expect(head).toContain('border-bottom: 1px solid');
    const filter = cssRule(boxSource, '.mhead .filter');
    expect(filter).toContain('padding: 7px 12px;');
    expect(filter).toContain('border: 1px solid');
    expect(filter).toContain('font: inherit;');
    expect(tokensRule('body')).toContain('font: 14px/1.4 var(--font);');
    // FOOT_FRAME and FOOT_BUTTON_HEIGHT (CardBox.svelte), around the main button's height (tokens.css).
    const foot = cssRule(boxSource, '.mfoot');
    expect(foot).toContain('padding: 12px 16px;');
    expect(foot).toContain('border-top: 1px solid');
    expect(cssRule(boxSource, '.mfoot button:not(.btn-primary)')).toContain('height: 40px;');
    expect(tokensRule('.btn-primary.compact')).toContain('height: 40px;');
    // TABLET_TARGET (CardBox.svelte): the tablet's filter and footer buttons.
    expect(cssRule(boxSource, ':global(.app.tablet) .mhead .filter')).toContain('height: 44px;');
    expect(cssRule(boxSource, ':global(.app.tablet) .mfoot button')).toContain('height: 44px;');
  });
});

describe('the zoomed tile', () => {
  // Six columns of 180 px tiles three rows high, in the widest box: a 1182 px wide grid inside the
  // box's border, 812 px high, whose tiles start at 16 + 194 n across and 14 + 266 n down.
  const GRID = { clientWidth: 1182, clientHeight: 812, scrollTop: 0 };
  const NO_FADE = { top: false, bottom: false };
  const SCALE = 1.3;

  function tileAt(column: number, row: number) {
    return { left: 16 + 194 * column, top: 14 + 266 * row, width: 180, height: 252 };
  }

  it('keeps within the part of the grid that shows, 6 px off its edges', () => {
    expect(zoomRoom(GRID, NO_FADE)).toEqual({ left: 6, top: 6, right: 1176, bottom: 806 });
  });

  it('keeps off the faded edges of a scrolled grid', () => {
    const scrolled = { ...GRID, scrollTop: 100 };
    expect(zoomRoom(scrolled, { top: true, bottom: true })).toEqual({
      left: 6,
      top: 100 + 32 + 6,
      right: 1176,
      bottom: 100 + 812 - 32 - 6,
    });
    expect(zoomRoom(scrolled, { top: false, bottom: true }).top).toBe(106);
    expect(zoomRoom(scrolled, { top: true, bottom: false }).bottom).toBe(906);
  });

  it('mirrors the depth of the faded edges of the stylesheet', () => {
    // SCROLL_FADE (tokens.css).
    expect(tokensRule("[data-scroll-fade~='top']")).toContain('--scroll-fade-top: 32px;');
    expect(tokensRule("[data-scroll-fade~='bottom']")).toContain('--scroll-fade-bottom: 32px;');
  });

  it('zooms a tile in the middle where it is', () => {
    expect(zoomShift(tileAt(2, 1), SCALE, zoomRoom(GRID, NO_FADE))).toEqual({ x: 0, y: 0 });
  });

  it('moves a tile at an edge in just as far as it takes', () => {
    const room = zoomRoom(GRID, NO_FADE);
    // Zoomed, a tile reaches 27 px past its sides and 37.8 px past its top and bottom.
    expect(zoomShift(tileAt(0, 1), SCALE, room)).toEqual({ x: 6 - (16 - 27), y: 0 });
    expect(zoomShift(tileAt(5, 1), SCALE, room)).toEqual({ x: 1176 - (986 + 180 + 27), y: 0 });
    const top = zoomShift(tileAt(2, 0), SCALE, room);
    expect(top.x).toBe(0);
    expect(top.y).toBeCloseTo(6 - (14 - 37.8));
    const bottom = zoomShift(tileAt(2, 2), SCALE, room);
    expect(bottom.y).toBeCloseTo(806 - (546 + 252 + 37.8));
    // A corner tile moves on both axes.
    const corner = zoomShift(tileAt(5, 2), SCALE, room);
    expect(corner.x).toBeCloseTo(-17);
    expect(corner.y).toBeCloseTo(-29.8);
  });

  it('brings a tile partly scrolled out of view back into it, off the faded edge', () => {
    // Scrolled 100 px down: the first row's tiles show from 86 px down their 252.
    const room = zoomRoom({ ...GRID, scrollTop: 100 }, { top: true, bottom: true });
    const shift = zoomShift(tileAt(1, 0), SCALE, room);
    expect(shift.x).toBe(0);
    expect(shift.y).toBeCloseTo(138 - (14 - 37.8));
  });

  it('centres a tile on a room smaller than it is zoomed', () => {
    // A short window's grid: 300 px high, a room of 288 px for a 327.6 px high zoomed tile.
    const room = zoomRoom({ ...GRID, clientHeight: 300 }, NO_FADE);
    // The room's middle lies 150 px down, the first row's tiles' 140 px down.
    expect(zoomShift(tileAt(2, 0), SCALE, room)).toEqual({ x: 0, y: 10 });
  });
});
