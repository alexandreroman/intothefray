import {
  boxGrid,
  boxRows,
  canShuffleIn,
  pileTitle,
  shownWhole,
  tileActions,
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
    expect(pileTitle(pileOf('deck:p1'), view)).toBe('Your Spider-Man deck');
  });

  it('shuffles the encounter cards of an own set-aside pile into the encounter deck', () => {
    const view = makeView();
    const encounterCard = card('e', { owner: -1, zone: 'pile', back: 'encounter' });
    view.table!.cards = [pileCard('a', 1), encounterCard];
    view.table!.piles = WITH_ENC;
    const withEncounterCard = { ...pileOf('aside:p1'), count: 2, cards: ['a', 'e'] };
    expect(canShuffleIn(withEncounterCard, [0, 1], view.table)).toBe(true);
    // The server shuffles in only the cards at home in the encounter deck: a player's card
    // alone leaves nothing to shuffle in.
    const playerCardOnly = { ...pileOf('aside:p1'), count: 1, cards: ['a'] };
    expect(canShuffleIn(playerCardOnly, [0, 1], view.table)).toBe(false);
    // Without an encounter deck on the table there is nothing to shuffle into.
    view.table!.piles = PILES;
    expect(canShuffleIn(withEncounterCard, [0, 1], view.table)).toBe(false);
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
    view.table!.cards = [card('e', { owner: -1, zone: 'pile', back: 'encounter' })];
    view.table!.piles = WITH_ENC;
    const samsAside = { ...pileOf('aside:p2'), count: 1, cards: ['e'] };
    expect(canShuffleIn(samsAside, [0, 1], view.table)).toBe(false);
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
    expect(canShuffleIn(beastyBoys, [0, 1], view.table)).toBe(true);
    expect(canShuffleIn(beastyBoys, [2], view.table)).toBe(true);
    // Once the set is in the encounter deck, its pile is empty: nothing left to shuffle in.
    expect(canShuffleIn({ ...beastyBoys, count: 0, cards: [] }, [0, 1], view.table)).toBe(false);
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

  it("shuffles a Ninja card home into the Ninja deck for Elektra's player only", () => {
    // Alex's Elektra (p0) has the Ninja deck, Sam (p2) none: a Ninja card discarded at home in it
    // lies on the encounter discard pile.
    const view = viewWithDiscards();
    view.table!.piles = [
      ...view.table!.piles,
      pile('side:p0:0', { kind: 'sideDeck', owner: 0, label: 'Ninja', back: 'encounter' }),
    ];
    const ninja = card('n', { owner: -1, zone: 'pile', home: 'side:p0:0', sideDeck: 'side:p0:0' });
    const alex = tileActions(ninja, discardOf('encd'), contextOf(view));
    expect(alex.map((tile) => tile.id)).toEqual(['play', 'shuffle']);
    expect(alex[1]?.run()).toEqual({ kind: 'toDeck', card: 'n', where: 'shuffle' });

    const sam: View = {
      ...view,
      you: { role: 'player', name: 'Sam', color: 1, host: false, areas: ['p2'] },
    };
    expect(tileActions(ninja, discardOf('encd'), contextOf(sam)).map((tile) => tile.id)).toEqual([
      'play',
    ]);
  });

  it("shuffles the viewer's set-aside card into the encounter deck (Double-Cross)", () => {
    const view = viewWithDiscards();
    const aside = pileOf('aside:p1');
    const tiles = tileActions(pileCard('backstab', 1), aside, contextOf(view));
    expect(tiles.map((tile) => [tile.id, tile.label])).toEqual([
      ['play', 'Play'],
      ['discard', 'Discard'],
      ['bottom', 'Put at the bottom of the deck'],
      ['shuffle', 'Shuffle into deck'],
      ['shuffleEncounter', 'Shuffle into encounter deck'],
    ]);
    expect(tiles[4]?.run()).toEqual({
      kind: 'toDeck',
      card: 'backstab',
      where: 'shuffle',
      pile: 'enc',
    });
  });

  it('offers no encounter deck without the classic one, nor for a card owned by nobody', () => {
    const noEncounter = viewWithDiscards(false);
    const ids = (c: CardView, view: View) =>
      tileActions(c, pileOf('aside:p1'), contextOf(view)).map((tile) => tile.id);
    expect(ids(pileCard('backstab', 1), noEncounter)).not.toContain('shuffleEncounter');
    expect(ids(pileCard('e', -1), viewWithDiscards())).not.toContain('shuffleEncounter');
  });

  it('puts a card under the encounter deck, though its home is another deck', () => {
    const view = viewWithDiscards();
    const enc = pile('enc', { kind: 'encounter' });
    const bottom = (c: CardView) =>
      tileActions(c, enc, contextOf(view))
        .find((tile) => tile.id === 'bottom')
        ?.run();
    // A Ninja card shuffled into the encounter deck keeps the Ninja deck for home.
    const ninja = card('n', {
      owner: -1,
      zone: 'pile',
      back: 'encounter',
      home: 'side:p1:0',
      sideDeck: 'side:p1:0',
    });
    expect(bottom(ninja)).toEqual({ kind: 'toDeck', card: 'n', where: 'bottom', pile: 'enc' });
    // An own player card (Double-Cross) names it as well; an encounter card is at home there.
    expect(bottom(pileCard('backstab', 1))).toEqual({
      kind: 'toDeck',
      card: 'backstab',
      where: 'bottom',
      pile: 'enc',
    });
    expect(bottom(card('e', { owner: -1, zone: 'pile', back: 'encounter' }))).toEqual({
      kind: 'toDeck',
      card: 'e',
      where: 'bottom',
    });
  });

  it("leaves another player's card in the encounter deck where it is", () => {
    const view = viewWithDiscards();
    const enc = pile('enc', { kind: 'encounter' });
    const tiles = tileActions(pileCard('s', 2), enc, contextOf(view));
    expect(tiles.map((tile) => tile.id)).not.toContain('bottom');
  });

  it("offers no encounter deck for another player's set-aside card", () => {
    // Sam's set-aside pile is his alone: no action at all.
    const view = viewWithDiscards();
    expect(tileActions(pileCard('s', 2), pileOf('aside:p2'), contextOf(view))).toEqual([]);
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

describe('shownWhole', () => {
  // The grid's client box, from (16, 100) to (1000, 600) on the screen.
  const VIEW = { left: 16, top: 100, right: 1000, bottom: 600 };

  /** A 180 × 252 px card whose corner lies at (left, top). */
  function card(left: number, top: number) {
    return { left, top, right: left + 180, bottom: top + 252 };
  }

  it('takes a card inside the grid, edges included', () => {
    expect(shownWhole(card(400, 200), VIEW)).toBe(true);
    expect(shownWhole(card(16, 100), VIEW)).toBe(true);
    expect(shownWhole(card(820, 348), VIEW)).toBe(true);
  });

  it('leaves out a card cut at the top or at the bottom', () => {
    expect(shownWhole(card(400, 90), VIEW)).toBe(false);
    expect(shownWhole(card(400, 360), VIEW)).toBe(false);
  });

  it('leaves out a card cut at a side', () => {
    expect(shownWhole(card(10, 200), VIEW)).toBe(false);
    expect(shownWhole(card(830, 200), VIEW)).toBe(false);
  });

  it('takes a card within a px of an edge, as a fractional scroll leaves it', () => {
    expect(shownWhole(card(400, 99), VIEW)).toBe(true);
    expect(shownWhole(card(400, 348.6), VIEW)).toBe(true);
    expect(shownWhole(card(400, 98.9), VIEW)).toBe(false);
    expect(shownWhole(card(400, 349.1), VIEW)).toBe(false);
  });
});
