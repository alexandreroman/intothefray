import {
  discardPileOf,
  actionsFor,
  counterName,
  keyLabel,
  MAX_COUNT,
  withSign,
  type ActionItem,
  type TableElement,
} from './actions';
import { knownCard } from '../lib/catalog';
import type { Action, CardView, PackFace, PileView, View, YouView } from '../lib/types';
import {
  card,
  infoFrom,
  pile,
  playingView,
  seated,
  VILLAIN_STAGE,
  spectatorYou,
} from './fixtures.testing';

vi.mock('../lib/catalog', async (importOriginal) => ({
  ...(await importOriginal<typeof import('../lib/catalog')>()),
  knownCard: vi.fn(),
}));

// The catalog of the fixture: code -> faces.
const FACES: Record<string, Partial<PackFace>[]> = {
  '01001': [{ name: 'Spider-Man' }],
  '01002': [{ name: 'Peter Parker' }, { name: 'Spider-Man' }],
  '01094': [{ name: 'Rhino', type: 'villain', stage: 'I' }],
  '01095': [{ name: 'Rhino', type: 'villain', stage: 'II' }],
  '01096': [{ name: 'Rhino', type: 'villain', stage: 'III' }],
  '01097': [
    { name: 'The Break-In!', type: 'main_scheme', size: 'land' },
    { name: 'The Break-In!', type: 'main_scheme', size: 'land' },
  ],
  '01100': [{ name: 'Hard to Keep Down', localized: { fr: { name: 'Coriace' } } }],
  '01107': [{ name: "Breakin' & Takin'", type: 'side_scheme', size: 'land' }],
  '01113': [{ name: 'Black Cat', type: 'ally' }],
  '01117': [{ name: 'Web-Shooter', type: 'upgrade' }],
  '01118': [{ name: 'Spider-Man', type: 'hero' }],
  // A leader, a villain the players face, as Civil War's Iron Man is.
  '99002': [{ name: 'Iron Man', type: 'leader' }],
  // A villain whose stages are the faces of one card.
  '99001': [
    { name: 'Spiral', type: 'villain', stage: 'I' },
    { name: 'Spiral', type: 'villain', stage: 'II' },
    { name: 'Spiral', type: 'villain', stage: 'III' },
  ],
};

const infoOf = infoFrom(FACES);

/** Rhino with two players, Alex (p0) and Sam (p1), and every pile of a real table. */
function makeView(extra: { cards?: CardView[]; piles?: PileView[] } = {}): View {
  const cards = extra.cards ?? [
    card('mine'),
    card('two', { code: '01002' }),
    card('down', { code: undefined, faceDown: true }),
    card('theirs', { owner: 1 }),
    card('enemy', { code: '01100', owner: -1, back: 'encounter' }),
    card('v', { code: '01094', owner: -1, back: 'villain', stage: 'villain' }),
    card('s', { code: '01097', owner: -1, back: 'encounter', stage: 'main' }),
    card('h', { zone: 'hand' }),
    // The cards of the public piles, which the server lists with the table's.
    card('x', { zone: 'pile' }),
    card('y', { zone: 'pile' }),
    card('w', { zone: 'pile', owner: 1 }),
    card('t', { code: '01100', zone: 'pile', owner: -1, back: 'encounter' }),
  ];
  const piles = extra.piles ?? [
    pile('deck:p0', { owner: 0, count: 30 }),
    pile('disc:p0', { kind: 'discard', owner: 0, count: 2, cards: ['x', 'y'] }),
    pile('aside:p0', { kind: 'aside', owner: 0, count: 1, cards: ['z'] }),
    pile('deck:p1', { owner: 1, count: 30 }),
    pile('disc:p1', { kind: 'discard', owner: 1, count: 1, cards: ['w'] }),
    pile('aside:p1', { kind: 'aside', owner: 1, count: 1, cards: ['u'] }),
    pile('enc', { kind: 'encounter', count: 20 }),
    pile('encd', { kind: 'encounterDiscard', count: 1, cards: ['t'] }),
    pile('vic', { kind: 'victory', count: 1, cards: ['q'] }),
    pile('saside', { kind: 'aside', count: 3, cards: ['r', 'o', 'p'] }),
  ];
  return playingView({
    players: [
      seated('Alex', 0, [{ area: 'p0', handCount: 1 }], true),
      seated('Sam', 1, [{ area: 'p1' }]),
    ],
    table: {
      cards,
      piles,
      hands: { p0: ['h'] },
      stages: [VILLAIN_STAGE, { key: 'main', label: 'Main scheme', current: 's', cards: ['s'] }],
    },
  });
}

/** Rhino on the given stage card, each of his three stages a single-faced card. */
function villainStages(current: string): View {
  const view = makeView({
    cards: [
      card('v1', { code: '01094', owner: -1, back: 'villain', stage: 'villain' }),
      card('v2', { code: '01095', owner: -1, back: 'villain', stage: 'villain' }),
      card('v3', { code: '01096', owner: -1, back: 'villain', stage: 'villain' }),
    ],
  });
  const table = view.table!;
  for (const c of table.cards) {
    c.zone = c.id === current ? 'table' : 'stage';
  }
  table.stages = [{ key: 'villain', label: 'Villain', current, cards: ['v1', 'v2', 'v3'] }];
  return view;
}

/** Kim, watching the game. */
const KIM: YouView = spectatorYou();

/** The items of el, for the viewer of the view, or for `you` when given. */
function itemsFor(el: TableElement, view = makeView(), you?: YouView): ActionItem[] {
  const result = actionsFor(el, you ? { ...view, you } : view, 'en');
  if (!Array.isArray(result)) {
    throw new Error(`expected items, got the text "${result.text}"`);
  }
  return result;
}

/** The item ids, one list per group, in menu order. */
function groups(items: ActionItem[]): string[][] {
  const out: string[][] = [];
  let last: number | null = null;
  for (const item of items) {
    if (item.group !== last) {
      out.push([]);
      last = item.group;
    }
    out[out.length - 1]?.push(item.id);
  }
  return out;
}

function item(items: ActionItem[], id: string): ActionItem {
  const found = items.find((it) => it.id === id);
  if (!found) {
    throw new Error(`no item ${id} in ${items.map((it) => it.id).join(', ')}`);
  }
  return found;
}

function menuOf(items: ActionItem[], id: string): ActionItem[] {
  return item(items, id).menu ?? [];
}

/** What running the item gives, which must be an action. */
function actionOf(it: ActionItem): Action {
  const result = it.run?.();
  if (!result || 'ask' in result || 'local' in result) {
    throw new Error(`${it.id} does not send an action`);
  }
  return result;
}

beforeEach(() => {
  vi.mocked(knownCard).mockImplementation(infoOf);
});

describe('actionsFor', () => {
  it('card in play groups and order', () => {
    const items = itemsFor({ kind: 'card', id: 'mine' });

    expect(groups(items)).toEqual([
      ['exhaust', 'flip'],
      ['tokens', 'statuses', 'modifiers'],
      ['discard', 'moveTo'],
    ]);
    const exhaust = item(items, 'exhaust');
    expect(exhaust).toMatchObject({ label: 'Exhaust', key: 'E' });
    // Only a disabled item says why.
    expect(items.some((it) => it.reason !== undefined)).toBe(false);
    expect(actionOf(exhaust)).toEqual({ kind: 'exhaust', card: 'mine' });
    // The arrow starts with its key (A), a Shift + drag or the context menu's own last item.
    expect(items.map((i) => i.id)).not.toContain('arrow');
    const discard = item(items, 'discard');
    expect(discard).toMatchObject({
      label: 'Discard',
      key: 'X',
      altKeys: ['Backspace'],
    });
    expect(actionOf(discard)).toEqual({ kind: 'discard', card: 'mine' });

    // A submenu for the tokens, another for the statuses.
    expect(item(items, 'tokens').label).toBe('Add a token');
    const tokens = menuOf(items, 'tokens');
    expect(tokens.map((it) => [it.id, it.label, it.key])).toEqual([
      ['dmg', 'Damage', 'D'],
      ['thr', 'Threat', 'T'],
      ['gen', 'Counter', 'N'],
      // Acceleration has no key: the menu and the token pill reach it.
      ['acc', 'Acceleration', undefined],
    ]);
    expect(item(items, 'statuses').label).toBe('Add a status');
    const statuses = menuOf(items, 'statuses');
    expect(statuses.map((it) => [it.id, it.label, it.key])).toEqual([
      ['stunned', 'Stunned', 'S'],
      ['confused', 'Confused', 'C'],
      ['tough', 'Tough', 'G'],
      ['retaliate', 'Retaliate', 'R'],
      ['locked', 'Locked', 'L'],
    ]);
    expect(actionOf(item(tokens, 'thr'))).toEqual({
      kind: 'token',
      card: 'mine',
      name: 'thr',
      delta: 1,
    });
    expect(actionOf(item(tokens, 'acc'))).toEqual({
      kind: 'token',
      card: 'mine',
      name: 'acc',
      delta: 1,
    });
    expect(actionOf(item(statuses, 'tough'))).toEqual({
      kind: 'status',
      card: 'mine',
      name: 'tough',
      delta: 1,
    });

    const move = menuOf(items, 'moveTo');
    expect(item(items, 'moveTo').label).toBe('Move to');
    expect(move.map((it) => it.id)).toEqual([
      'hand',
      'deckTop',
      'deckBottom',
      'deckShuffle',
      'sep',
      'victory',
      'aside',
    ]);
    expect(move.map((it) => it.label)).toEqual([
      'Hand',
      'Top of deck',
      'Bottom of deck',
      'Shuffle into deck',
      '-',
      'Victory display',
      'Set aside',
    ]);
    expect(item(move, 'hand').key).toBe('H');
    expect(item(move, 'deckBottom').key).toBe('B');
    expect(actionOf(item(move, 'hand'))).toEqual({ kind: 'toHand', card: 'mine' });
    expect(actionOf(item(move, 'deckTop'))).toEqual({ kind: 'toDeck', card: 'mine', where: 'top' });
    expect(actionOf(item(move, 'deckBottom'))).toEqual({
      kind: 'toDeck',
      card: 'mine',
      where: 'bottom',
    });
    expect(actionOf(item(move, 'deckShuffle'))).toEqual({
      kind: 'toDeck',
      card: 'mine',
      where: 'shuffle',
    });
    expect(actionOf(item(move, 'victory'))).toEqual({
      kind: 'toPile',
      card: 'mine',
      target: 'vic',
    });
    expect(actionOf(item(move, 'aside'))).toEqual({
      kind: 'toPile',
      card: 'mine',
      target: 'aside:p0',
    });
  });

  it('leaves the menu open on a token, status or modifier entry only, to add the same again', () => {
    const items = itemsFor({ kind: 'card', id: 'mine' });
    const counterMenus = ['tokens', 'statuses', 'modifiers'];

    for (const id of counterMenus) {
      const entries = menuOf(items, id).filter((it) => it.id !== 'sep');
      expect(entries.length).toBeGreaterThan(0);
      expect(entries.every((it) => it.staysOpen)).toBe(true);
    }
    expect(menuOf(items, 'modifiers').find((it) => it.id === 'sep')?.staysOpen).toBeUndefined();
    // Neither the submenu rows themselves nor any other entry, in a submenu or not.
    expect(items.some((it) => it.staysOpen)).toBe(false);
    const otherSubmenus = items.filter((it) => it.menu && !counterMenus.includes(it.id));
    expect(otherSubmenus.map((it) => it.id)).toContain('moveTo');
    expect(otherSubmenus.flatMap((it) => it.menu ?? []).some((it) => it.staysOpen)).toBe(false);
  });

  it('the modifier submenu gives +1 then, past a separator, −1 to each stat, without keys', () => {
    const items = itemsFor({ kind: 'card', id: 'mine' });

    expect(item(items, 'modifiers').label).toBe('Add a modifier');
    const modifiers = menuOf(items, 'modifiers');
    expect(modifiers.map((it) => it.label)).toEqual([
      '+1 ATK',
      '+1 THW',
      '+1 DEF',
      '+1 SCH',
      '+1 REC',
      '+1 HP',
      '-',
      '−1 ATK',
      '−1 THW',
      '−1 DEF',
      '−1 SCH',
      '−1 REC',
      '−1 HP',
    ]);
    expect(modifiers.some((it) => it.key !== undefined)).toBe(false);
    expect(actionOf(item(modifiers, 'def+1'))).toEqual({
      kind: 'modifier',
      card: 'mine',
      name: 'def',
      delta: 1,
    });
    expect(actionOf(item(modifiers, 'atk-1'))).toEqual({
      kind: 'modifier',
      card: 'mine',
      name: 'atk',
      delta: -1,
    });
    expect(actionOf(item(modifiers, 'hp-1'))).toEqual({
      kind: 'modifier',
      card: 'mine',
      name: 'hp',
      delta: -1,
    });
  });

  it('greys the modifier step past the ±99 the server clamps a modifier to', () => {
    const disabled = (mods: Record<string, number>) => {
      const view = makeView({ cards: [card('mine', { mods })] });
      const modifiers = menuOf(itemsFor({ kind: 'card', id: 'mine' }, view), 'modifiers');
      return modifiers.filter((it) => it.disabled).map((it) => ({ id: it.id, reason: it.reason }));
    };

    expect(disabled({ atk: MAX_COUNT - 1, def: -(MAX_COUNT - 1) })).toEqual([]);
    expect(disabled({ atk: MAX_COUNT })).toEqual([
      { id: 'atk+1', reason: 'The ATK modifier is already +99' },
    ]);
    expect(disabled({ atk: -MAX_COUNT })).toEqual([
      { id: 'atk-1', reason: 'The ATK modifier is already \u221299' },
    ]);
  });

  it('an exhausted card shows ready and the counter submenus give the counts', () => {
    const view = makeView({
      cards: [
        card('mine', {
          exhausted: true,
          tokens: { dmg: 2, acc: 3 },
          status: { stunned: 1, retaliate: 2 },
        }),
      ],
    });
    const items = itemsFor({ kind: 'card', id: 'mine' }, view);

    expect(item(items, 'exhaust')).toMatchObject({ label: 'Ready', key: 'E' });
    expect(menuOf(items, 'tokens').map((it) => it.label)).toEqual([
      'Damage (2)',
      'Threat',
      'Counter',
      'Acceleration (3)',
    ]);
    expect(menuOf(items, 'statuses').map((it) => it.label)).toEqual([
      'Stunned (1)',
      'Confused',
      'Tough',
      'Retaliate (2)',
      'Locked',
    ]);
  });

  it('an exhausted locked card cannot be readied; a ready one can still be exhausted', () => {
    const lockedCard = (exhausted: boolean) =>
      makeView({ cards: [card('mine', { exhausted, status: { locked: 1 } })] });

    expect(item(itemsFor({ kind: 'card', id: 'mine' }, lockedCard(true)), 'exhaust')).toMatchObject(
      {
        label: 'Ready',
        reason: 'Locked: this card does not ready',
        disabled: true,
      },
    );
    const exhaust = item(itemsFor({ kind: 'card', id: 'mine' }, lockedCard(false)), 'exhaust');
    expect(exhaust).toMatchObject({ label: 'Exhaust', disabled: false });
    expect(exhaust.reason).toBeUndefined();
  });

  it('a card with several faces shows flip', () => {
    const items = itemsFor({ kind: 'card', id: 'two' });

    expect(groups(items)).toEqual([
      ['exhaust', 'flip'],
      ['tokens', 'statuses', 'modifiers'],
      ['discard', 'moveTo'],
    ]);
    const flip = item(items, 'flip');
    expect(flip).toMatchObject({ label: 'Flip', key: 'F' });
    expect(actionOf(flip)).toEqual({ kind: 'flip', card: 'two' });
  });

  it('a face-up single-faced card shows flip: an encounter card, an own or another player card', () => {
    // Any player may flip a card in play, whoever owns it, as the server allows.
    for (const id of ['enemy', 'mine', 'theirs']) {
      const items = itemsFor({ kind: 'card', id });

      expect(groups(items)[0]).toEqual(['exhaust', 'flip']);
      expect(item(items, 'flip')).toMatchObject({ label: 'Flip', key: 'F' });
      expect(actionOf(item(items, 'flip'))).toEqual({ kind: 'flip', card: id });
    }
  });

  it('a single-faced identity card has no flip, a double-faced one has', () => {
    const view = makeView({
      cards: [card('mine', { identity: true }), card('two', { code: '01002', identity: true })],
    });

    expect(groups(itemsFor({ kind: 'card', id: 'mine' }, view))[0]).toEqual(['exhaust']);
    expect(groups(itemsFor({ kind: 'card', id: 'two' }, view))[0]).toEqual(['exhaust', 'flip']);
  });

  describe('a card revealed on a deck', () => {
    const revealedView = () =>
      makeView({
        cards: [
          card('mine-rev', { onPile: 'deck:p0' }),
          card('sams-rev', { owner: 1, onPile: 'deck:p1' }),
          card('enc-rev', { code: '01100', owner: -1, back: 'encounter', onPile: 'enc' }),
        ],
      });

    it("is drawn by its deck's owner, takes tokens, and is neither exhausted nor given statuses or modifiers", () => {
      const items = itemsFor({ kind: 'card', id: 'mine-rev' }, revealedView());

      expect(groups(items)).toEqual([['draw', 'flip'], ['tokens'], ['discard', 'moveTo']]);
      const draw = item(items, 'draw');
      expect(draw).toMatchObject({ label: 'Draw', key: 'W', default: true });
      expect(actionOf(draw)).toEqual({ kind: 'draw', n: 1, pile: 'deck:p0' });
    });

    it("goes to the hand from the viewer's deck when it is an encounter card", () => {
      // Mysterio: an encounter card revealed on the viewer's deck goes to their hand.
      const view = revealedView();
      view.table!.cards.push(
        card('trick', { code: '01100', owner: -1, back: 'encounter', onPile: 'deck:p0' }),
      );

      const move = menuOf(itemsFor({ kind: 'card', id: 'trick' }, view), 'moveTo');
      expect(actionOf(item(move, 'hand'))).toEqual({ kind: 'toHand', card: 'trick' });
      // One revealed on the encounter deck goes to no hand.
      const ids = menuOf(itemsFor({ kind: 'card', id: 'enc-rev' }, view), 'moveTo').map(
        (it) => it.id,
      );
      expect(ids).not.toContain('hand');
    });

    it("has no Draw on another player's deck, nor on the encounter deck", () => {
      for (const id of ['sams-rev', 'enc-rev']) {
        expect(groups(itemsFor({ kind: 'card', id }, revealedView())), id).toEqual([
          ['flip'],
          ['tokens'],
          ['discard', 'moveTo'],
        ]);
      }
    });

    it('puts a token on it', () => {
      const tokens = item(itemsFor({ kind: 'card', id: 'mine-rev' }, revealedView()), 'tokens');
      const counter = tokens.menu?.find((i) => i.id === 'gen');

      expect(counter && actionOf(counter)).toEqual({
        kind: 'token',
        card: 'mine-rev',
        name: 'gen',
        delta: 1,
      });
    });

    it('is drawn from a side deck it lies on', () => {
      const view = makeView({
        cards: [card('labor-rev', { home: 'side:p0:2', onPile: 'side:p0:2' })],
        piles: [
          pile('deck:p0', { owner: 0, count: 30 }),
          pile('side:p0:2', { kind: 'sideDeck', owner: 0, count: 4, label: 'Labor' }),
        ],
      });

      expect(actionOf(item(itemsFor({ kind: 'card', id: 'labor-rev' }, view), 'draw'))).toEqual({
        kind: 'draw',
        n: 1,
        pile: 'side:p0:2',
      });
    });
  });

  it('a face-down player card shows flip, Exhaust staying its default as on any card', () => {
    // Played from its deck, the card lies face down: the view has no code for it.
    const view = makeView({ cards: [card('played', { code: undefined, faceDown: true })] });
    const items = itemsFor({ kind: 'card', id: 'played' }, view);

    expect(groups(items)[0]).toEqual(['exhaust', 'flip']);
    expect(item(items, 'exhaust').default).toBe(true);
    expect(item(items, 'flip').default).toBeUndefined();
    expect(actionOf(item(items, 'flip'))).toEqual({ kind: 'flip', card: 'played' });
  });

  it('stage top card shows Flip, then its card choice', () => {
    const items = itemsFor({ kind: 'card', id: 's' });

    expect(groups(items)).toEqual([
      ['flip', 'stage'],
      ['tokens', 'statuses', 'modifiers'],
      ['discard', 'moveTo'],
    ]);
    expect(item(items, 'flip')).toMatchObject({ label: 'Flip', key: 'F' });
    const stage = item(items, 'stage');
    expect(stage).toMatchObject({ label: 'Change card…', key: 'V' });
    expect(stage.run?.()).toEqual({ local: 'stageBox' });
    expect(item(itemsFor({ kind: 'card', id: 'v' }), 'stage').label).toBe('Change card…');
  });

  it('Flip shows the next face of a main scheme, back to the first after the last', () => {
    const onA = itemsFor({ kind: 'card', id: 's' });
    expect(actionOf(item(onA, 'flip'))).toEqual({
      kind: 'chooseStage',
      stage: 'main',
      card: 's',
      face: 1,
    });

    const view = makeView();
    const scheme = view.table!.cards.find((c) => c.id === 's')!;
    scheme.face = 1;
    const onB = itemsFor({ kind: 'card', id: 's' }, view);
    expect(actionOf(item(onB, 'flip'))).toEqual({
      kind: 'chooseStage',
      stage: 'main',
      card: 's',
      face: 0,
    });
  });

  it('Flip shows the next face of a multi-faced villain, back to the first after the last', () => {
    const villain = (face: number) =>
      makeView({
        cards: [card('v', { code: '99001', face, owner: -1, back: 'villain', stage: 'villain' })],
      });

    const onI = itemsFor({ kind: 'card', id: 'v' }, villain(0));
    expect(actionOf(item(onI, 'flip'))).toEqual({
      kind: 'chooseStage',
      stage: 'villain',
      card: 'v',
      face: 1,
    });
    const onIII = itemsFor({ kind: 'card', id: 'v' }, villain(2));
    expect(actionOf(item(onIII, 'flip'))).toEqual({
      kind: 'chooseStage',
      stage: 'villain',
      card: 'v',
      face: 0,
    });
  });

  it('a single-faced villain stage card has no Flip, only its card choice, even with a next stage', () => {
    for (const id of ['v1', 'v2', 'v3']) {
      expect(groups(itemsFor({ kind: 'card', id }, villainStages(id)))[0]).toEqual(['stage']);
    }
    expect(groups(itemsFor({ kind: 'card', id: 'v' }))[0]).toEqual(['stage']);
  });

  it('a stage card the catalog does not know yet has no Flip', () => {
    vi.mocked(knownCard).mockReturnValue(null);

    expect(groups(itemsFor({ kind: 'card', id: 's' }))[0]).toEqual(['exhaust', 'stage']);
    const villain = makeView({
      cards: [card('v', { code: '99001', owner: -1, back: 'villain', stage: 'villain' })],
    });
    expect(groups(itemsFor({ kind: 'card', id: 'v' }, villain))[0]).toEqual(['exhaust', 'stage']);
  });

  describe('Detach, on a touch screen', () => {
    const touch = { sizeOf: () => 'std' as const };
    /**
     * Alex's stack in his row at y 360: host (300–412), up tucked under it (310–422), next under up
     * (320–432); a loose card beside it when `beside` gives its x.
     */
    const stackView = (beside?: number) =>
      makeView({
        cards: [
          card('host', { x: 300, y: 360, z: 3 }),
          card('up', { code: '01117', parent: 'host', x: 310, y: 380, z: 2 }),
          card('next', { parent: 'up', x: 320, y: 400, z: 1 }),
          card('mine', { x: 0, y: 0 }),
          ...(beside === undefined ? [] : [card('beside', { x: beside, y: 360 })]),
        ],
      });
    const touchItemsFor = (id: string, view = stackView(), you?: YouView) => {
      const result = actionsFor(
        { kind: 'card', id },
        you ? { ...view, you } : view,
        'en',
        undefined,
        touch,
      );
      if (!Array.isArray(result)) {
        throw new Error(`expected items, got the text "${result.text}"`);
      }
      return result;
    };

    it('follows Exhaust and Flip on a tucked card, without a key', () => {
      const items = touchItemsFor('up');

      expect(groups(items)[0]).toEqual(['exhaust', 'flip', 'detach']);
      const detach = item(items, 'detach');
      expect(detach).toMatchObject({ label: 'Detach' });
      expect(detach.key).toBeUndefined();
      expect(detach.default).toBeUndefined();
    });

    it('sends the card past its stack, 40 clear of it, in its row', () => {
      // The stack, the detached card left out, reaches 432: 40 past it, on the grid, is 480.
      expect(actionOf(item(touchItemsFor('up'), 'detach'))).toEqual({
        kind: 'detach',
        card: 'up',
        x: 480,
        y: 360,
      });
    });

    it('lands in the first hole wide enough past the stack', () => {
      // A card at 700 leaves 480–592 with 40 free on each side.
      expect(actionOf(item(touchItemsFor('up', stackView(700)), 'detach'))).toMatchObject({
        x: 480,
      });
      // A card at 520 does not: the card goes 40 past it (632), at 680.
      expect(actionOf(item(touchItemsFor('up', stackView(520)), 'detach'))).toMatchObject({
        x: 680,
      });
    });

    it('is not offered by the mouse menu and keys, which drag the card off', () => {
      expect(itemsFor({ kind: 'card', id: 'up' }, stackView()).map((i) => i.id)).not.toContain(
        'detach',
      );
    });

    it('is not offered on a main card, nor on a card alone', () => {
      for (const id of ['host', 'mine']) {
        expect(
          touchItemsFor(id).map((i) => i.id),
          id,
        ).not.toContain('detach');
      }
    });

    it('is not offered to a spectator', () => {
      expect(touchItemsFor('up', stackView(), KIM)).toEqual([]);
    });
  });

  describe('Exhaust on a villain or a scheme', () => {
    /** One card of the encounter on the table, outside any stage. */
    const encounterCard = (code: string, extra: Partial<CardView> = {}) =>
      makeView({ cards: [card('e', { code, owner: -1, back: 'encounter', ...extra })] });

    it('the villain and the main scheme get none, Flip or Change card… their default', () => {
      const villain = itemsFor({ kind: 'card', id: 'v' });
      expect(villain.map((it) => it.id)).not.toContain('exhaust');
      expect(item(villain, 'stage').default).toBe(true);

      const scheme = itemsFor({ kind: 'card', id: 's' });
      expect(scheme.map((it) => it.id)).not.toContain('exhaust');
      expect(item(scheme, 'flip').default).toBe(true);
      expect(scheme.filter((it) => it.default)).toHaveLength(1);
    });

    it('a side scheme gets none, Flip its default', () => {
      const items = itemsFor({ kind: 'card', id: 'e' }, encounterCard('01107'));

      expect(groups(items)[0]).toEqual(['flip']);
      expect(item(items, 'flip').default).toBe(true);
    });

    it('a leader gets none, as a villain, but Ready once exhausted', () => {
      const leader = itemsFor({ kind: 'card', id: 'e' }, encounterCard('99002'));
      expect(leader.map((it) => it.id)).not.toContain('exhaust');

      const exhausted = itemsFor(
        { kind: 'card', id: 'e' },
        encounterCard('99002', { exhausted: true }),
      );
      expect(item(exhausted, 'exhaust')).toMatchObject({ label: 'Ready', default: true });
    });

    it('an exhausted villain or scheme still offers Ready, its default', () => {
      for (const code of ['01094', '01097', '01107']) {
        const items = itemsFor({ kind: 'card', id: 'e' }, encounterCard(code, { exhausted: true }));

        expect(item(items, 'exhaust')).toMatchObject({ label: 'Ready', key: 'E', default: true });
        expect(items.filter((it) => it.default)).toHaveLength(1);
      }
    });

    it('an ally, an upgrade and a hero keep Exhaust, their default', () => {
      for (const code of ['01113', '01117', '01118']) {
        const view = makeView({ cards: [card('mine', { code })] });
        const items = itemsFor({ kind: 'card', id: 'mine' }, view);

        expect(item(items, 'exhaust')).toMatchObject({ label: 'Exhaust', default: true });
        expect(items.filter((it) => it.default)).toHaveLength(1);
      }
    });
  });

  it('a stage top card cannot leave the table', () => {
    const items = itemsFor({ kind: 'card', id: 'v' });
    const reason = 'The villain card stays on the table: choose another card to show';

    expect(item(items, 'discard')).toMatchObject({ disabled: true, reason });
    expect(item(items, 'moveTo')).toMatchObject({ disabled: true, reason });
  });

  it('a stage top card goes only to the victory display while its stage has another card', () => {
    const items = itemsFor({ kind: 'card', id: 'v2' }, villainStages('v2'));
    const reason = 'The villain card leaves the table only for the victory display';

    expect(item(items, 'discard')).toMatchObject({ disabled: true, reason });
    expect(item(items, 'moveTo').disabled).toBeFalsy();
    const move = menuOf(items, 'moveTo');
    expect(move.map((it) => it.id)).toEqual(['victory']);
    expect(actionOf(item(move, 'victory'))).toEqual({ kind: 'toPile', card: 'v2', target: 'vic' });
  });

  it("a stage's last card cannot go to the victory display", () => {
    const view = villainStages('v1');
    view.table!.stages[0]!.cards = ['v1'];
    const items = itemsFor({ kind: 'card', id: 'v1' }, view);
    const reason = 'The villain card stays on the table: choose another card to show';

    expect(item(items, 'moveTo')).toMatchObject({ disabled: true, reason });
  });

  it('a card holding a stage top card stays on the table, even when the stage has another card', () => {
    const view = villainStages('v1');
    const table = view.table!;
    table.cards = [...table.cards, card('mine')];
    table.cards.find((c) => c.id === 'v1')!.parent = 'mine';
    const items = itemsFor({ kind: 'card', id: 'mine' }, view);

    expect(item(items, 'moveTo').disabled).toBe(true);
  });

  it('an identity card cannot leave the table', () => {
    const view = makeView({ cards: [card('mine', { identity: true })] });
    const items = itemsFor({ kind: 'card', id: 'mine' }, view);
    const reason = 'The identity card stays on the table';

    expect(item(items, 'discard')).toMatchObject({ disabled: true, reason });
    expect(item(items, 'moveTo')).toMatchObject({ disabled: true, reason });
    // It is still played on the table.
    expect(item(items, 'exhaust').disabled).toBeFalsy();
  });

  it('a card holding an identity card cannot leave the table, a card tucked under one can', () => {
    const view = makeView({
      cards: [
        card('host'),
        card('mine', { identity: true, parent: 'host' }),
        card('tucked', { parent: 'mine' }),
      ],
    });
    const host = itemsFor({ kind: 'card', id: 'host' }, view);
    const tucked = itemsFor({ kind: 'card', id: 'tucked' }, view);

    expect(item(host, 'discard')).toMatchObject({
      disabled: true,
      reason: 'The identity card stays on the table',
    });
    expect(item(host, 'moveTo').disabled).toBe(true);
    expect(item(tucked, 'discard').reason).toBeUndefined();
    expect(item(tucked, 'discard').disabled).toBeFalsy();
    expect(item(tucked, 'moveTo').disabled).toBeFalsy();
  });

  it('a card holding a stage top card cannot leave the table either', () => {
    const view = makeView({
      cards: [
        card('mine'),
        card('v', { code: '01094', owner: -1, stage: 'villain', parent: 'mine' }),
      ],
    });
    const items = itemsFor({ kind: 'card', id: 'mine' }, view);

    expect(item(items, 'discard').disabled).toBe(true);
    expect(item(items, 'moveTo').disabled).toBe(true);
  });

  it('face-down card shows flip', () => {
    const items = itemsFor({ kind: 'card', id: 'down' });

    expect(groups(items)).toEqual([
      ['exhaust', 'flip'],
      ['tokens', 'statuses', 'modifiers'],
      ['discard', 'moveTo'],
    ]);
    expect(actionOf(item(items, 'flip'))).toEqual({ kind: 'flip', card: 'down' });
  });

  it("offers each scenario area before the victory display, by the area's label", () => {
    const view = makeView({
      piles: [
        ...makeView().table!.piles,
        pile('area:collection', {
          kind: 'scenarioArea',
          count: 0,
          cards: [],
          label: 'The Collection',
        }),
      ],
    });
    // Any card goes there, the viewer's, another player's and an encounter card alike.
    for (const id of ['mine', 'theirs', 'enemy']) {
      const move = menuOf(itemsFor({ kind: 'card', id }, view), 'moveTo');
      const outOfPlay = move.slice(move.findIndex((it) => it.id === 'area:collection'));
      expect(outOfPlay.map((it) => [it.id, it.label])).toEqual([
        ['area:collection', 'The Collection'],
        ['victory', 'Victory display'],
        ['aside', 'Set aside'],
      ]);
      expect(actionOf(item(move, 'area:collection'))).toEqual({
        kind: 'toPile',
        card: id,
        target: 'area:collection',
      });
    }
  });

  it("another player's card cannot go to a hand or a deck", () => {
    const move = menuOf(itemsFor({ kind: 'card', id: 'theirs' }), 'moveTo');

    expect(move.map((it) => it.id)).toEqual(['victory', 'aside']);
    expect(actionOf(item(move, 'aside'))).toEqual({
      kind: 'toPile',
      card: 'theirs',
      target: 'saside',
    });
  });

  it('an encounter card goes back into the encounter deck', () => {
    const move = menuOf(itemsFor({ kind: 'card', id: 'enemy' }), 'moveTo');

    expect(move.map((it) => [it.id, it.label])).toEqual([
      ['deckTop', 'Top of deck'],
      ['deckBottom', 'Bottom of deck'],
      ['deckShuffle', 'Shuffle into encounter deck'],
      ['sep', '-'],
      ['deckTop:deck:p0', 'Top of your deck'],
      ['deckBottom:deck:p0', 'Bottom of your deck'],
      ['deckShuffle:deck:p0', 'Shuffle into your deck'],
      ['disc:p0', 'Your discard pile'],
      ['sep', '-'],
      ['victory', 'Victory display'],
      ['aside', 'Set aside'],
    ]);
    expect(actionOf(item(move, 'aside'))).toEqual({
      kind: 'toPile',
      card: 'enemy',
      target: 'saside',
    });
  });

  it("an encounter card goes into the viewer's deck or onto their discard pile", () => {
    const move = menuOf(itemsFor({ kind: 'card', id: 'enemy' }), 'moveTo');

    expect(actionOf(item(move, 'deckTop:deck:p0'))).toEqual({
      kind: 'toDeck',
      card: 'enemy',
      where: 'top',
      pile: 'deck:p0',
    });
    expect(actionOf(item(move, 'deckBottom:deck:p0'))).toEqual({
      kind: 'toDeck',
      card: 'enemy',
      where: 'bottom',
      pile: 'deck:p0',
    });
    expect(actionOf(item(move, 'deckShuffle:deck:p0'))).toEqual({
      kind: 'toDeck',
      card: 'enemy',
      where: 'shuffle',
      pile: 'deck:p0',
    });
    expect(actionOf(item(move, 'disc:p0'))).toEqual({
      kind: 'toPile',
      card: 'enemy',
      target: 'disc:p0',
    });
    // Sam's deck and discard pile are his alone.
    const ids = move.map((it) => it.id);
    expect(ids).not.toContain('deckTop:deck:p1');
    expect(ids).not.toContain('disc:p1');
  });

  it("a player card never goes to another player's deck or discard pile", () => {
    const ids = menuOf(itemsFor({ kind: 'card', id: 'mine' }), 'moveTo').map((it) => it.id);

    expect(ids).toEqual([
      'hand',
      'deckTop',
      'deckBottom',
      'deckShuffle',
      'sep',
      'victory',
      'aside',
    ]);
  });

  it('own deck items', () => {
    const items = itemsFor({ kind: 'pile', id: 'deck:p0' });

    // The out-of-play piles open from the owner frame's chips, not from a menu.
    expect(groups(items)).toEqual([
      ['draw1', 'drawN', 'reveal'],
      ['lookTop', 'search'],
      ['discard1', 'discardTop', 'asideTop'],
      ['shuffle'],
    ]);
    expect(items.some((it) => it.reason !== undefined)).toBe(false);
    const draw = item(items, 'draw1');
    expect(draw).toMatchObject({ label: 'Draw 1', key: 'W' });
    expect(draw.shift).toBeUndefined();
    expect(actionOf(draw)).toEqual({ kind: 'draw', n: 1 });

    // Draw X is a button of its own, taken with Shift + W.
    const drawNItem = item(items, 'drawN');
    expect(drawNItem).toMatchObject({
      label: 'Draw X',
      key: 'W',
      shift: true,
    });
    const drawN = drawNItem.run?.();
    if (!drawN || !('ask' in drawN)) {
      throw new Error('Draw X must ask how many cards');
    }
    expect(drawN.ask).toMatchObject({
      title: 'Draw cards',
      question: 'How many cards do you draw?',
      pile: 'deck:p0',
      max: 30,
      ok: 'Draw',
    });
    expect(drawN.ask.make(3)).toEqual({ kind: 'draw', n: 3 });

    expect(item(items, 'lookTop')).toMatchObject({ label: 'Top X', key: 'L' });
    const lookTop = item(items, 'lookTop').run?.();
    if (!lookTop || !('ask' in lookTop)) {
      throw new Error('Top X must ask how many cards');
    }
    expect(lookTop.ask).toMatchObject({
      title: 'Look at the top cards',
      question: 'How many cards from the top of your deck?',
      pile: 'deck:p0',
      max: 30,
      ok: 'Look',
    });
    expect(lookTop.ask.make(4)).toEqual({ kind: 'look', pile: 'deck:p0', n: 4 });
    expect(item(items, 'search')).toMatchObject({ label: 'Search', key: 'K' });
    expect(actionOf(item(items, 'search'))).toEqual({ kind: 'search', pile: 'deck:p0' });

    // The rarer actions, in a group of their own: Discard 1 takes X, Discard X Shift + X.
    const discardOne = item(items, 'discard1');
    expect(discardOne).toMatchObject({ label: 'Discard 1', key: 'X', altKeys: ['Backspace'] });
    expect(discardOne.shift).toBeUndefined();
    expect(actionOf(discardOne)).toEqual({ kind: 'discardTop', pile: 'deck:p0', n: 1 });
    expect(item(items, 'discardTop')).toMatchObject({ label: 'Discard X', key: 'X', shift: true });
    expect(item(items, 'shuffle')).toMatchObject({ label: 'Shuffle', key: 'U' });
    const discardTop = item(items, 'discardTop').run?.();
    if (!discardTop || !('ask' in discardTop)) {
      throw new Error('Discard X must ask how many cards');
    }
    expect(discardTop.ask).toMatchObject({
      title: 'Discard from the top',
      question: 'How many cards from the top of your deck go to the discard pile?',
      pile: 'deck:p0',
      max: 30,
      ok: 'Discard',
    });
    expect(discardTop.ask.make(2)).toEqual({ kind: 'discardTop', pile: 'deck:p0', n: 2 });

    // Set aside X, Discard X's twin, has no key.
    const asideTopItem = item(items, 'asideTop');
    expect(asideTopItem).toMatchObject({ label: 'Set aside X' });
    expect(asideTopItem.key).toBeUndefined();
    const asideTop = asideTopItem.run?.();
    if (!asideTop || !('ask' in asideTop)) {
      throw new Error('Set aside X must ask how many cards');
    }
    expect(asideTop.ask).toMatchObject({
      title: 'Set aside from the top',
      question: 'How many cards from the top of your deck are set aside?',
      pile: 'deck:p0',
      max: 30,
      ok: 'Set aside',
    });
    expect(asideTop.ask.make(15)).toEqual({ kind: 'asideTop', pile: 'deck:p0', n: 15 });
    expect(actionOf(item(items, 'shuffle'))).toEqual({ kind: 'shuffle', pile: 'deck:p0' });
  });

  it("reveals the own deck's top card, Draw 1 staying its default action", () => {
    const items = itemsFor({ kind: 'pile', id: 'deck:p0' });

    const reveal = item(items, 'reveal');
    expect(reveal).toMatchObject({ label: 'Reveal', key: 'R' });
    expect(reveal.default).toBeUndefined();
    expect(reveal.disabled).toBeFalsy();
    expect(actionOf(reveal)).toEqual({ kind: 'reveal', pile: 'deck:p0' });
    expect(items.filter((it) => it.default).map((it) => it.id)).toEqual(['draw1']);
  });

  it('own deck reveal disabled while a card is revealed on it', () => {
    const view = makeView({
      cards: [card('r', { onPile: 'deck:p0' })],
      piles: [pile('deck:p0', { owner: 0, count: 30 })],
    });
    const reveal = item(itemsFor({ kind: 'pile', id: 'deck:p0' }, view), 'reveal');

    expect(reveal.disabled).toBe(true);
    expect(reveal.reason).toBe('Spider-Man is already revealed on this deck: move it first');
  });

  it('counts the card revealed on a deck as its top card', () => {
    for (const id of ['deck:p0', 'enc']) {
      const view = makeView({
        cards: [card('r', { owner: id === 'enc' ? -1 : 0, onPile: id })],
        piles: [
          pile('deck:p0', { owner: 0, count: 30 }),
          pile('enc', { kind: 'encounter', count: 30 }),
        ],
      });
      const items = itemsFor({ kind: 'pile', id }, view);
      const asks = ['drawN', 'lookTop', 'discardTop', 'asideTop'].filter((it) =>
        items.some((i) => i.id === it),
      );
      for (const ask of asks) {
        const run = item(items, ask).run?.();
        expect(run && 'ask' in run && run.ask.max, `${id} ${ask}`).toBe(31);
      }
    }
  });

  it('keeps the actions of an empty deck with a card revealed on it', () => {
    const view = makeView({
      cards: [card('r', { onPile: 'deck:p0' })],
      piles: [pile('deck:p0', { owner: 0, count: 0 })],
    });
    const items = itemsFor({ kind: 'pile', id: 'deck:p0' }, view);

    const draw = item(items, 'draw1');
    expect(draw.disabled).toBeFalsy();
    expect(actionOf(draw)).toEqual({ kind: 'draw', n: 1 });
    const drawN = item(items, 'drawN').run?.();
    expect(drawN && 'ask' in drawN && drawN.ask.max).toBe(1);
  });

  it('a count is never asked beyond what the server accepts', () => {
    const view = makeView({ piles: [pile('deck:p0', { owner: 0, count: 120 })] });
    const lookTop = item(itemsFor({ kind: 'pile', id: 'deck:p0' }, view), 'lookTop').run?.();

    expect(lookTop && 'ask' in lookTop && lookTop.ask.max).toBe(99);
  });

  it('encounter deck items', () => {
    const items = itemsFor({ kind: 'pile', id: 'enc' });

    expect(groups(items)).toEqual([
      ['reveal'],
      ['lookTop', 'search'],
      ['discard1', 'discardTop', 'asideTop'],
      ['shuffle'],
    ]);
    const reveal = item(items, 'reveal');
    expect(reveal).toMatchObject({ label: 'Reveal', key: 'R', default: true });
    expect(reveal.reason).toBeUndefined();
    expect(reveal.disabled).toBeFalsy();
    expect(actionOf(reveal)).toEqual({ kind: 'reveal' });
    const lookTop = item(items, 'lookTop').run?.();
    expect(lookTop && 'ask' in lookTop && lookTop.ask.question).toBe(
      'How many cards from the top of the encounter deck?',
    );
    expect(actionOf(item(items, 'search'))).toEqual({ kind: 'search', pile: 'enc' });
    expect(actionOf(item(items, 'discard1'))).toEqual({ kind: 'discardTop', pile: 'enc', n: 1 });
    const discardTop = item(items, 'discardTop').run?.();
    expect(discardTop && 'ask' in discardTop && discardTop.ask.question).toBe(
      'How many cards from the top of the encounter deck go to the discard pile?',
    );
    const asideTop = item(items, 'asideTop').run?.();
    if (!asideTop || !('ask' in asideTop)) {
      throw new Error('Set aside X must ask how many cards');
    }
    expect(asideTop.ask.question).toBe(
      'How many cards from the top of the encounter deck are set aside?',
    );
    expect(asideTop.ask.make(3)).toEqual({ kind: 'asideTop', pile: 'enc', n: 3 });
    expect(actionOf(item(items, 'shuffle'))).toEqual({ kind: 'shuffle', pile: 'enc' });
  });

  it('encounter reveal disabled while revealed', () => {
    const view = makeView({
      cards: [card('r', { code: '01100', owner: -1, onPile: 'enc' })],
      piles: [pile('enc', { kind: 'encounter', count: 20 })],
    });
    const reveal = item(itemsFor({ kind: 'pile', id: 'enc' }, view), 'reveal');

    expect(reveal.disabled).toBe(true);
    expect(reveal.reason).toBe('Hard to Keep Down is already revealed on this deck: move it first');
  });

  it('names the revealed card in the viewer language', () => {
    const view = makeView({
      cards: [card('r', { code: '01100', owner: -1, onPile: 'enc' })],
      piles: [pile('enc', { kind: 'encounter', count: 20 })],
    });
    const items = actionsFor({ kind: 'pile', id: 'enc' }, view, 'fr');
    if (!Array.isArray(items)) {
      throw new Error(`expected items, got the text "${items.text}"`);
    }

    expect(item(items, 'reveal').reason).toBe(
      'Coriace is already revealed on this deck: move it first',
    );
  });

  it('own discard pile items: Take top card to hand by default, Search, Shuffle into deck', () => {
    const items = itemsFor({ kind: 'pile', id: 'disc:p0' });

    expect(groups(items)).toEqual([['takeTop'], ['search'], ['shuffleBack']]);
    const takeTop = item(items, 'takeTop');
    expect(takeTop).toMatchObject({ label: 'Take top card to hand', key: 'H', default: true });
    expect(takeTop.disabled).toBeFalsy();
    // The pile lists its cards bottom to top: y is its top card.
    expect(actionOf(takeTop)).toEqual({ kind: 'toHand', card: 'y' });
    const search = item(items, 'search');
    expect(search).toMatchObject({ label: 'Search', key: 'K' });
    expect(search.default).toBeUndefined();
    expect(actionOf(search)).toEqual({ kind: 'search', pile: 'disc:p0' });
    const back = item(items, 'shuffleBack');
    expect(back.label).toBe('Shuffle into deck');
    expect(actionOf(back)).toEqual({ kind: 'shuffleBack', pile: 'disc:p0' });
  });

  it('the encounter discard pile is searched by default and shuffled back, its top card taken nowhere', () => {
    const items = itemsFor({ kind: 'pile', id: 'encd' });

    expect(groups(items)).toEqual([['search'], ['shuffleBack']]);
    expect(item(items, 'search').default).toBe(true);
  });

  it("another player's discard pile can only be searched", () => {
    const items = itemsFor({ kind: 'pile', id: 'disc:p1' });

    expect(groups(items)).toEqual([['search']]);
    expect(item(items, 'search').default).toBe(true);
  });

  it('the top card of an own discard pile goes to the hand when it is an encounter card', () => {
    // Mysterio: an encounter card in a player's discard pile goes to that player's hand.
    const view = makeView({
      cards: [card('enemy', { code: '01100', zone: 'pile', owner: -1, back: 'encounter' })],
      piles: [pile('disc:p0', { kind: 'discard', owner: 0, count: 1, cards: ['enemy'] })],
    });

    const takeTop = item(itemsFor({ kind: 'pile', id: 'disc:p0' }, view), 'takeTop');
    expect(takeTop.disabled).toBeUndefined();
    expect(actionOf(takeTop)).toEqual({ kind: 'toHand', card: 'enemy' });
  });

  it("the top card of an own discard pile goes to no hand when it is another player's", () => {
    const view = makeView({
      cards: [card('sams', { zone: 'pile', owner: 1 })],
      piles: [pile('disc:p0', { kind: 'discard', owner: 0, count: 1, cards: ['sams'] })],
    });

    expect(item(itemsFor({ kind: 'pile', id: 'disc:p0' }, view), 'takeTop')).toMatchObject({
      disabled: true,
      reason: 'This card belongs to another player',
    });
  });

  it('an own discard pile whose top card the view lacks offers no Take top card to hand', () => {
    const unknown = makeView({
      cards: [],
      piles: [pile('disc:p0', { kind: 'discard', owner: 0, count: 1, cards: ['gone'] })],
    });
    const unlisted = makeView({
      cards: [card('y', { zone: 'pile' })],
      piles: [pile('disc:p0', { kind: 'discard', owner: 0, count: 1 })],
    });

    for (const view of [unknown, unlisted]) {
      expect(groups(itemsFor({ kind: 'pile', id: 'disc:p0' }, view))).toEqual([
        ['search'],
        ['shuffleBack'],
      ]);
    }
  });

  it('out-of-play piles have no actions: they are not drawn on the table', () => {
    for (const id of ['vic', 'saside', 'aside:p0', 'aside:p1']) {
      expect(itemsFor({ kind: 'pile', id })).toEqual([]);
      expect(itemsFor({ kind: 'pile', id }, makeView(), KIM)).toEqual([]);
    }
  });

  it("other player's deck shows the belongs text, set-aside cards or not", () => {
    // The full table has Sam's set-aside cards: they do not open from his deck.
    expect(actionsFor({ kind: 'pile', id: 'deck:p1' }, makeView(), 'en')).toEqual({
      text: 'Belongs to Sam: only they can use it.',
    });
    const view = makeView({ piles: [pile('deck:p1', { owner: 1, count: 30 })] });
    expect(actionsFor({ kind: 'pile', id: 'deck:p1' }, view, 'en')).toEqual({
      text: 'Belongs to Sam: only they can use it.',
    });
  });

  it('an empty pile has no actions', () => {
    const view = makeView({
      piles: [pile('disc:p0', { kind: 'discard', owner: 0, count: 0 })],
    });

    expect(actionsFor({ kind: 'pile', id: 'disc:p0' }, view, 'en')).toEqual([]);
  });

  it('an empty deck or discard pile has no actions, even with out-of-play piles', () => {
    const view = makeView({
      piles: [
        pile('deck:p0', { owner: 0, count: 0 }),
        pile('disc:p0', { kind: 'discard', owner: 0, count: 0 }),
        pile('aside:p0', { kind: 'aside', owner: 0, count: 1, cards: ['z'] }),
        pile('enc', { kind: 'encounter', count: 0 }),
        pile('vic', { kind: 'victory', count: 1, cards: ['q'] }),
      ],
    });

    for (const id of ['deck:p0', 'disc:p0', 'enc']) {
      expect(actionsFor({ kind: 'pile', id }, view, 'en'), id).toEqual([]);
    }
    view.you = KIM;
    expect(itemsFor({ kind: 'pile', id: 'enc' }, view)).toEqual([]);
  });

  it('spectator only browses public piles', () => {
    const view = makeView();
    view.you = KIM;

    expect(actionsFor({ kind: 'card', id: 'mine' }, view, 'en')).toEqual([]);
    // Decks list no cards: nothing to browse.
    const ids = (id: string) => itemsFor({ kind: 'pile', id }, view).map((it) => it.id);
    expect(ids('deck:p0')).toEqual([]);
    expect(ids('enc')).toEqual([]);
    expect(ids('disc:p0')).toEqual(['browse']);
    expect(ids('encd')).toEqual(['browse']);
    for (const id of ['disc:p0', 'encd']) {
      const items = itemsFor({ kind: 'pile', id }, view);
      expect(items[0]?.run?.()).toEqual({ local: 'browseBox', pile: id });
      // Spectators have no game keys: the menu shows none.
      expect(items[0]?.key).toBeUndefined();
    }
  });

  it('spectator gets no stage action on the villain and the main scheme', () => {
    const view = makeView();
    view.you = KIM;

    expect(actionsFor({ kind: 'card', id: 'v' }, view, 'en')).toEqual([]);
    // Not even Flip, which a player gets on the two-faced main scheme.
    expect(actionsFor({ kind: 'card', id: 's' }, view, 'en')).toEqual([]);
  });

  it('hand card gets no actions', () => {
    expect(actionsFor({ kind: 'hand', id: 'h' }, makeView(), 'en')).toEqual([]);
  });

  it('an element that is gone gets no actions', () => {
    expect(actionsFor({ kind: 'card', id: 'gone' }, makeView(), 'en')).toEqual([]);
    expect(actionsFor({ kind: 'pile', id: 'gone' }, makeView(), 'en')).toEqual([]);
  });
});

describe('a player with two decks', () => {
  const TWO_DECKS: YouView = {
    role: 'player',
    name: 'Alex',
    color: 0,
    host: true,
    areas: ['p0', 'p1'],
  };

  /** Alex plays p0 and p1 (Spider-Man), Sam p2. */
  function twoDeckView(piles?: PileView[]): View {
    const view = makeView({
      cards: [card('second', { owner: 1 }), card('sams', { owner: 2 })],
      piles: piles ?? [
        pile('deck:p1', { owner: 1, count: 30 }),
        pile('aside:p1', { kind: 'aside', owner: 1, count: 1, cards: ['z'] }),
        pile('deck:p2', { owner: 2, count: 30 }),
      ],
    });
    view.you.areas = ['p0', 'p1'];
    view.players = [
      {
        name: 'Alex',
        color: 0,
        host: true,
        ready: true,
        online: true,
        decks: [
          { area: 'p0', heroName: 'Iron Man', ready: true, handCount: 0 },
          { area: 'p1', heroName: 'Spider-Man', ready: true, handCount: 0 },
        ],
      },
      {
        name: 'Sam',
        color: 1,
        host: false,
        ready: true,
        online: true,
        decks: [{ area: 'p2', ready: true, handCount: 0 }],
      },
    ];
    return view;
  }

  it('own deck actions for second seat', () => {
    const view = twoDeckView();
    const deck = itemsFor({ kind: 'pile', id: 'deck:p1' }, view, TWO_DECKS);
    expect(groups(deck)).toEqual([
      ['draw1', 'drawN', 'reveal'],
      ['lookTop', 'search'],
      ['discard1', 'discardTop', 'asideTop'],
      ['shuffle'],
    ]);

    const move = menuOf(itemsFor({ kind: 'card', id: 'second' }, view, TWO_DECKS), 'moveTo');
    expect(move.map((it) => it.id)).toEqual([
      'hand',
      'deckTop',
      'deckBottom',
      'deckShuffle',
      'sep',
      'aside',
    ]);
    expect(actionOf(item(move, 'aside'))).toEqual({
      kind: 'toPile',
      card: 'second',
      target: 'aside:p1',
    });
  });

  it("names each of the viewer's decks after its hero for an encounter card", () => {
    const view = twoDeckView([
      pile('deck:p0', { owner: 0, count: 30 }),
      pile('disc:p0', { kind: 'discard', owner: 0, count: 0, cards: [] }),
      pile('deck:p1', { owner: 1, count: 30 }),
      pile('disc:p1', { kind: 'discard', owner: 1, count: 0, cards: [] }),
      pile('deck:p2', { owner: 2, count: 30 }),
      pile('disc:p2', { kind: 'discard', owner: 2, count: 0, cards: [] }),
    ]);
    view.table!.cards.push(card('enemy', { code: '01100', owner: -1, back: 'encounter' }));

    const move = menuOf(itemsFor({ kind: 'card', id: 'enemy' }, view, TWO_DECKS), 'moveTo');
    expect(move.map((it) => it.label)).toEqual([
      'Top of your Iron Man deck',
      'Bottom of your Iron Man deck',
      'Shuffle into your Iron Man deck',
      'Your Iron Man discard pile',
      'Top of your Spider-Man deck',
      'Bottom of your Spider-Man deck',
      'Shuffle into your Spider-Man deck',
      'Your Spider-Man discard pile',
    ]);
  });

  it("takes the top card of the second seat's discard pile to the hand", () => {
    const view = twoDeckView([
      pile('deck:p1', { owner: 1, count: 30 }),
      pile('disc:p1', { kind: 'discard', owner: 1, count: 1, cards: ['used'] }),
    ]);
    view.table!.cards.push(card('used', { zone: 'pile', owner: 1 }));

    const items = itemsFor({ kind: 'pile', id: 'disc:p1' }, view, TWO_DECKS);
    expect(groups(items)).toEqual([['takeTop'], ['search'], ['shuffleBack']]);
    // The server picks the hand by the card's owner: the action names the card alone.
    expect(actionOf(item(items, 'takeTop'))).toEqual({ kind: 'toHand', card: 'used' });
  });

  it("other player's deck belongs", () => {
    const view = twoDeckView([pile('deck:p2', { owner: 2, count: 30 })]);
    expect(actionsFor({ kind: 'pile', id: 'deck:p2' }, { ...view, you: TWO_DECKS }, 'en')).toEqual({
      text: 'Belongs to Sam: only they can use it.',
    });
    const move = menuOf(itemsFor({ kind: 'card', id: 'sams' }, view, TWO_DECKS), 'moveTo');
    expect(move.map((it) => it.id)).toEqual([]);
  });
});

describe('side decks', () => {
  // Alex (p0) has an Invocation deck with its discard pile and a Weather deck without one; Sam (p1)
  // has an Invocation deck.
  const sidePiles = [
    pile('deck:p0', { owner: 0, count: 30 }),
    pile('disc:p0', { kind: 'discard', owner: 0, count: 0, cards: [] }),
    pile('aside:p0', { kind: 'aside', owner: 0, count: 1, cards: ['z'] }),
    pile('side:p0:0', {
      kind: 'sideDeck',
      owner: 0,
      count: 4,
      label: 'Invocation',
      topFaceUp: true,
      cards: ['inv-top'],
      discard: 'sided:p0:0',
    }),
    pile('sided:p0:0', {
      kind: 'sideDiscard',
      owner: 0,
      count: 1,
      label: 'Invocation',
      cards: ['u'],
    }),
    pile('side:p0:1', { kind: 'sideDeck', owner: 0, count: 5, label: 'Weather', topFaceUp: true }),
    pile('side:p1:0', {
      kind: 'sideDeck',
      owner: 1,
      count: 5,
      label: 'Invocation',
      discard: 'sided:p1:0',
    }),
    pile('sided:p1:0', {
      kind: 'sideDiscard',
      owner: 1,
      count: 1,
      label: 'Invocation',
      cards: ['w'],
    }),
    pile('vic', { kind: 'victory', count: 0, cards: [] }),
  ];
  const sideCards = [
    card('inv', { home: 'side:p0:0' }),
    card('weather', { home: 'side:p0:1' }),
    card('inv-top', { zone: 'pile', home: 'side:p0:0' }),
    // The cards of the side discard piles, which the server lists with the table's.
    card('u', { zone: 'pile', home: 'side:p0:0' }),
    card('w', { zone: 'pile', owner: 1, home: 'side:p1:0' }),
  ];
  const view = () => makeView({ cards: sideCards, piles: sidePiles });
  const pileItems = (id: string) => itemsFor({ kind: 'pile', id }, view());

  it('own side deck items: Draw 1 and X from it, Top X, Search, Discard 1 and X with a discard pile, Shuffle', () => {
    const items = pileItems('side:p0:0');
    // No out-of-play buttons: those are on the deck and the discard pile.
    expect(groups(items)).toEqual([
      ['draw1', 'drawN'],
      ['lookTop', 'search'],
      ['discard1', 'discardTop'],
      ['shuffle'],
    ]);
    expect(actionOf(item(items, 'draw1'))).toEqual({ kind: 'draw', n: 1, pile: 'side:p0:0' });
    const drawN = item(items, 'drawN').run?.();
    expect(drawN && 'ask' in drawN && drawN.ask.make(2)).toEqual({
      kind: 'draw',
      n: 2,
      pile: 'side:p0:0',
    });

    const lookTop = item(items, 'lookTop').run?.();
    expect(lookTop && 'ask' in lookTop && lookTop.ask.question).toBe(
      'How many cards from the top of your Invocation deck?',
    );
    expect(actionOf(item(items, 'search'))).toEqual({
      kind: 'search',
      pile: 'side:p0:0',
    });

    expect(actionOf(item(items, 'discard1'))).toEqual({
      kind: 'discardTop',
      pile: 'side:p0:0',
      n: 1,
    });
    const discardTop = item(items, 'discardTop').run?.();
    expect(discardTop && 'ask' in discardTop && discardTop.ask.make(1)).toEqual({
      kind: 'discardTop',
      pile: 'side:p0:0',
      n: 1,
    });
    expect(actionOf(item(items, 'shuffle'))).toEqual({ kind: 'shuffle', pile: 'side:p0:0' });
  });

  it('a side deck hiding its top card reveals it, right after Draw X', () => {
    const labor = pile('side:p0:2', { kind: 'sideDeck', owner: 0, count: 5, label: 'Labor' });
    const items = itemsFor(
      { kind: 'pile', id: 'side:p0:2' },
      makeView({ cards: sideCards, piles: [...sidePiles, labor] }),
    );

    expect(groups(items)).toEqual([
      ['draw1', 'drawN', 'reveal'],
      ['lookTop', 'search'],
      ['shuffle'],
    ]);
    expect(item(items, 'reveal').default).toBeUndefined();
    expect(actionOf(item(items, 'reveal'))).toEqual({ kind: 'reveal', pile: 'side:p0:2' });
  });

  it('a side deck without a discard pile has neither Discard 1 nor Discard X', () => {
    expect(groups(pileItems('side:p0:1'))).toEqual([
      ['draw1', 'drawN'],
      ['lookTop', 'search'],
      ['shuffle'],
    ]);
  });

  it("another player's side deck belongs to them", () => {
    expect(actionsFor({ kind: 'pile', id: 'side:p1:0' }, view(), 'en')).toEqual({
      text: 'Belongs to Sam: only they can use it.',
    });
  });

  it('an own side discard pile takes its top card to the hand by default, as a discard pile does', () => {
    const items = pileItems('sided:p0:0');
    expect(groups(items)).toEqual([['takeTop'], ['search'], ['shuffleBack']]);
    const takeTop = item(items, 'takeTop');
    expect(takeTop).toMatchObject({ label: 'Take top card to hand', key: 'H', default: true });
    expect(actionOf(takeTop)).toEqual({ kind: 'toHand', card: 'u' });
    expect(item(items, 'search').default).toBeUndefined();
  });

  it('a side discard pile is searched by anyone, shuffled back by its owner', () => {
    expect(actionOf(item(pileItems('sided:p0:0'), 'shuffleBack'))).toEqual({
      kind: 'shuffleBack',
      pile: 'sided:p0:0',
    });
    const theirs = pileItems('sided:p1:0');
    expect(groups(theirs)).toEqual([['search']]);
    expect(item(theirs, 'search').default).toBe(true);
  });

  it('a spectator browses a side discard pile, never the top card a side deck shows', () => {
    const watching = view();
    watching.you = KIM;
    const ids = (id: string) => itemsFor({ kind: 'pile', id }, watching).map((it) => it.id);
    expect(ids('side:p0:0')).toEqual([]);
    expect(ids('sided:p0:0')).toEqual(['browse']);
  });

  it('a side card goes back to its side deck, named after it', () => {
    const items = itemsFor({ kind: 'card', id: 'inv' }, view());
    const moveTo = menuOf(items, 'moveTo');
    expect(moveTo.map((it) => [it.id, it.label])).toEqual([
      ['hand', 'Hand'],
      ['deckTop', 'Top of Invocation deck'],
      ['deckBottom', 'Bottom of Invocation deck'],
      ['deckShuffle', 'Shuffle into Invocation deck'],
      ['sep', '-'],
      ['victory', 'Victory display'],
      ['aside', 'Set aside'],
    ]);
    // The server follows the card's home: the action names no pile.
    expect(actionOf(item(moveTo, 'deckBottom'))).toEqual({
      kind: 'toDeck',
      card: 'inv',
      where: 'bottom',
    });
    expect(actionOf(item(items, 'discard'))).toEqual({ kind: 'discard', card: 'inv' });
  });

  it('a card of a side deck without a discard pile cannot be discarded', () => {
    const items = itemsFor({ kind: 'card', id: 'weather' }, view());
    expect(items.map((it) => it.id)).not.toContain('discard');
    expect(item(items, 'moveTo').menu?.map((it) => it.label)).toContain('Bottom of Weather deck');
  });
});

describe('a side deck discarding to its bottom', () => {
  // Alex (p0) plays Daredevil, whose Sense deck takes its discarded cards under it, and has a
  // Weather deck, whose cards are never discarded.
  const piles = [
    pile('deck:p0', { owner: 0, count: 30 }),
    pile('disc:p0', { kind: 'discard', owner: 0, count: 0, cards: [] }),
    pile('aside:p0', { kind: 'aside', owner: 0, count: 0, cards: [] }),
    pile('side:p0:0', {
      kind: 'sideDeck',
      owner: 0,
      count: 4,
      label: 'Sense',
      topFaceUp: true,
      cards: ['top'],
      discard: 'side:p0:0',
    }),
    pile('side:p0:1', { kind: 'sideDeck', owner: 0, count: 5, label: 'Weather' }),
  ];
  const cards = [
    card('mine'),
    card('sense', { home: 'side:p0:0', sideDeck: 'side:p0:0' }),
    card('weather', { home: 'side:p0:1', sideDeck: 'side:p0:1' }),
    card('top', { zone: 'pile', home: 'side:p0:0', sideDeck: 'side:p0:0' }),
    // A Sense card put into the player's deck, then drawn: its home is that deck.
    card('visitor', { sideDeck: 'side:p0:0' }),
  ];
  const view = () => makeView({ cards, piles });

  it('offers Discard 1 and Discard X on the Sense deck, which put its top cards under it', () => {
    const items = itemsFor({ kind: 'pile', id: 'side:p0:0' }, view());
    expect(groups(items)).toEqual([
      ['draw1', 'drawN'],
      ['lookTop', 'search'],
      ['discard1', 'discardTop'],
      ['shuffle'],
    ]);
    expect(actionOf(item(items, 'discard1'))).toEqual({
      kind: 'discardTop',
      pile: 'side:p0:0',
      n: 1,
    });
    const discardTop = item(items, 'discardTop').run?.();
    expect(discardTop && 'ask' in discardTop && discardTop.ask.make(2)).toEqual({
      kind: 'discardTop',
      pile: 'side:p0:0',
      n: 2,
    });
  });

  it('offers neither Discard 1 nor Discard X on the Weather deck', () => {
    const ids = itemsFor({ kind: 'pile', id: 'side:p0:1' }, view()).map((it) => it.id);
    expect(ids).not.toContain('discard1');
    expect(ids).not.toContain('discardTop');
  });

  it('discards a Sense card, never a Weather card', () => {
    const sense = itemsFor({ kind: 'card', id: 'sense' }, view());
    expect(item(sense, 'discard')).toMatchObject({ key: 'X', altKeys: ['Backspace'] });
    expect(actionOf(item(sense, 'discard'))).toEqual({ kind: 'discard', card: 'sense' });
    expect(discardPileOf(card('sense', { home: 'side:p0:0' }), piles)).toBe('side:p0:0');

    const weather = itemsFor({ kind: 'card', id: 'weather' }, view());
    expect(weather.map((it) => it.id)).not.toContain('discard');
  });

  it('offers a side deck to its own cards only in Move to', () => {
    const labels = (id: string) =>
      menuOf(itemsFor({ kind: 'card', id }, view()), 'moveTo').map((it) => it.label);
    for (const id of ['mine', 'visitor']) {
      expect(labels(id)).toContain('Top of deck');
      expect(
        labels(id).filter((label) => label.includes('Sense') || label.includes('Weather')),
      ).toEqual([]);
    }
    expect(labels('sense')).toContain('Bottom of Sense deck');
    expect(labels('sense')).not.toContain('Bottom of Weather deck');
  });
});

describe("Elektra's Ninja deck, a side deck of encounter cards", () => {
  // Alex (p0) plays Elektra: her face-down Ninja deck holds encounter cards, owned by nobody,
  // discarded to the encounter discard pile.
  const ninjaDeck = pile('side:p0:0', {
    kind: 'sideDeck',
    owner: 0,
    count: 5,
    label: 'Ninja',
    back: 'encounter',
    discard: 'encd',
  });
  const ninja = (id: string, extra: Partial<CardView> = {}) =>
    card(id, { code: '01100', owner: -1, back: 'encounter', sideDeck: 'side:p0:0', ...extra });
  const cards = [
    // Shuffled into the encounter deck, then revealed: its home is the encounter deck.
    ninja('stray'),
    // Played out of the Ninja deck, its home.
    ninja('ninja', { home: 'side:p0:0' }),
    // Revealed on the Ninja deck.
    ninja('revealed', { home: 'side:p0:0', onPile: 'side:p0:0' }),
  ];
  const view = () => makeView({ cards, piles: [...makeView().table!.piles, ninjaDeck] });
  const moveTo = (id: string, v = view(), you?: YouView) =>
    menuOf(itemsFor({ kind: 'card', id }, v, you), 'moveTo');

  it('sends a Ninja card at home in the encounter deck back into the Ninja deck', () => {
    const move = moveTo('stray');
    expect(move.map((it) => [it.id, it.label])).toEqual([
      ['deckTop', 'Top of deck'],
      ['deckBottom', 'Bottom of deck'],
      ['deckShuffle', 'Shuffle into encounter deck'],
      ['sep', '-'],
      ['deckTop:side:p0:0', 'Top of Ninja deck'],
      ['deckBottom:side:p0:0', 'Bottom of Ninja deck'],
      ['deckShuffle:side:p0:0', 'Shuffle into Ninja deck'],
      ['deckTop:deck:p0', 'Top of your deck'],
      ['deckBottom:deck:p0', 'Bottom of your deck'],
      ['deckShuffle:deck:p0', 'Shuffle into your deck'],
      ['disc:p0', 'Your discard pile'],
      ['sep', '-'],
      ['victory', 'Victory display'],
      ['aside', 'Set aside'],
    ]);
    expect(actionOf(item(move, 'deckShuffle:side:p0:0'))).toEqual({
      kind: 'toDeck',
      card: 'stray',
      where: 'shuffle',
      pile: 'side:p0:0',
    });
  });

  it("keeps the Ninja deck to Elektra's player", () => {
    const sam: YouView = { role: 'player', name: 'Sam', color: 1, host: false, areas: ['p1'] };
    const stray = moveTo('stray', view(), sam).map((it) => it.id);
    expect(stray.filter((id) => id.includes('side:p0:0'))).toEqual([]);
    expect(stray).toContain('deckShuffle');
    // At home in the Ninja deck, it goes into the encounter deck only.
    const ninja = moveTo('ninja', view(), sam).map((it) => it.label);
    expect(ninja.filter((label) => label.includes('Ninja'))).toEqual([]);
    expect(ninja).toContain('Shuffle into encounter deck');
  });

  it('sends a Ninja card at home in the Ninja deck into the encounter deck, and discards it there', () => {
    const move = moveTo('ninja');
    expect(move.map((it) => it.label).slice(0, 7)).toEqual([
      'Top of Ninja deck',
      'Bottom of Ninja deck',
      'Shuffle into Ninja deck',
      '-',
      'Top of encounter deck',
      'Bottom of encounter deck',
      'Shuffle into encounter deck',
    ]);
    expect(actionOf(item(move, 'deckShuffle:enc'))).toEqual({
      kind: 'toDeck',
      card: 'ninja',
      where: 'shuffle',
      pile: 'enc',
    });
    expect(discardPileOf(card('n', { owner: -1, home: 'side:p0:0' }), view().table!.piles)).toBe(
      'encd',
    );
  });

  it("takes a Ninja card revealed on the Ninja deck to Elektra's hand", () => {
    expect(item(moveTo('revealed'), 'hand')).toMatchObject({ label: 'Hand', key: 'H' });
  });
});

describe('a player card and the encounter deck (Double-Cross)', () => {
  it("leaves the encounter deck out of a player card's Move to: a drag or the set-aside box puts it there", () => {
    const ids = menuOf(itemsFor({ kind: 'card', id: 'mine' }), 'moveTo').map((it) => it.id);
    expect(ids.filter((it) => it.includes(':enc'))).toEqual([]);
  });
});

describe('a selected group', () => {
  // Alex's three cards, listed out of their drawing order (z), an encounter
  // card, Sam's card, Alex's identity, two cards of Alex's Weather deck and one
  // tucked under c1.
  const groupCards = [
    card('c2', { z: 2 }),
    card('c3', { z: 3 }),
    card('c1', { z: 1 }),
    card('e1', { code: '01100', owner: -1, back: 'encounter', z: 4 }),
    card('t1', { owner: 1, z: 5 }),
    card('me', { identity: true, z: 6 }),
    card('s1', { home: 'side:p0:1', z: 7 }),
    card('s2', { home: 'side:p0:1', z: 8 }),
    card('under', { parent: 'c1', z: 9 }),
  ];
  const groupView = () =>
    makeView({
      cards: groupCards,
      piles: [
        ...makeView().table!.piles,
        pile('side:p0:1', { kind: 'sideDeck', owner: 0, count: 5, label: 'Weather' }),
      ],
    });

  function groupItems(el: string, group: string[]): ActionItem[] {
    const result = actionsFor({ kind: 'card', id: el }, groupView(), 'en', new Set(group));
    if (!Array.isArray(result)) {
      throw new Error(`expected items, got the text "${result.text}"`);
    }
    return result;
  }

  const moveIds = (items: ActionItem[]) => menuOf(items, 'moveTo').map((it) => it.id);

  it('Discard reads the number of cards and discards every unit, in unit order', () => {
    const discard = item(groupItems('c1', ['c1', 'c2', 'c3']), 'discard');
    expect(discard).toMatchObject({ label: 'Discard 3 cards', key: 'X', altKeys: ['Backspace'] });
    expect(actionOf(discard)).toEqual({
      kind: 'group',
      actions: [
        { kind: 'discard', card: 'c1' },
        { kind: 'discard', card: 'c2' },
        { kind: 'discard', card: 'c3' },
      ],
    });
  });

  it('an encounter card leaves Hand out; the decks need every unit own or encounter', () => {
    expect(moveIds(groupItems('c1', ['c1', 'e1']))).toEqual([
      'deckTop',
      'deckBottom',
      'sep',
      'victory',
      'aside',
    ]);
    // Sam's card goes to no deck of the viewer's, nor to their hand.
    expect(moveIds(groupItems('c1', ['c1', 't1']))).toEqual(['victory', 'aside']);
  });

  it("a group of encounter cards goes on or under the viewer's deck, or onto their discard pile", () => {
    const view = groupView();
    view.table!.cards.push(card('e2', { code: '01100', owner: -1, back: 'encounter', z: 10 }));
    const result = actionsFor({ kind: 'card', id: 'e1' }, view, 'en', new Set(['e1', 'e2']));
    if (!Array.isArray(result)) {
      throw new Error(`expected items, got the text "${result.text}"`);
    }
    const move = menuOf(result, 'moveTo');

    // Only a single card shuffles into a deck.
    expect(move.map((it) => it.id)).toEqual([
      'deckTop',
      'deckBottom',
      'sep',
      'deckTop:deck:p0',
      'deckBottom:deck:p0',
      'disc:p0',
      'sep',
      'victory',
      'aside',
    ]);
    expect(actionOf(item(move, 'disc:p0'))).toEqual({
      kind: 'group',
      actions: [
        { kind: 'toPile', card: 'e1', target: 'disc:p0' },
        { kind: 'toPile', card: 'e2', target: 'disc:p0' },
      ],
    });
  });

  it('a card outside the group, or a group of one unit, gets its own items', () => {
    for (const [el, group] of [
      ['c1', ['c2', 'c3']],
      ['c1', ['c1']],
      // The tucked card comes along with its host: one unit.
      ['c1', ['c1', 'under']],
    ] as const) {
      const items = groupItems(el, [...group]);
      const discard = item(items, 'discard');
      expect(discard.label).toBe('Discard');
      expect(actionOf(discard)).toEqual({ kind: 'discard', card: 'c1' });
      expect(moveIds(items)).toContain('deckShuffle');
    }
  });

  it('a unit that stays on the table disables Discard and Move to', () => {
    const items = groupItems('c1', ['c1', 'me']);
    const reason = 'The identity card stays on the table';
    expect(item(items, 'discard')).toMatchObject({ disabled: true, reason });
    expect(item(items, 'moveTo')).toMatchObject({ disabled: true, reason });
  });

  it('a stage top card in a group disables Discard and Move to: it goes to the victory display alone', () => {
    const view = villainStages('v1');
    const table = view.table!;
    table.cards = [...table.cards, card('c1')];
    const result = actionsFor({ kind: 'card', id: 'v1' }, view, 'en', new Set(['v1', 'c1']));
    if (!Array.isArray(result)) {
      throw new Error(`expected items, got the text "${result.text}"`);
    }
    expect(item(result, 'moveTo')).toMatchObject({
      disabled: true,
      reason: 'The villain card stays on the table: choose another card to show',
    });
  });

  it('more units than the server takes in one group disable Discard and Move to', () => {
    const many = Array.from({ length: 100 }, (_, i) => card(`m${i}`, { z: i }));
    const view = makeView({ cards: many });
    const ids = many.map((unit) => unit.id);
    const result = actionsFor({ kind: 'card', id: 'm0' }, view, 'en', new Set(ids));
    if (!Array.isArray(result)) {
      throw new Error(`expected items, got the text "${result.text}"`);
    }
    const reason = 'A group moves 99 cards at most';
    expect(item(result, 'discard')).toMatchObject({ disabled: true, reason });
    expect(item(result, 'moveTo')).toMatchObject({ disabled: true, reason });
  });

  it('offers no shuffle into a deck', () => {
    expect(moveIds(groupItems('c1', ['c1', 'c2']))).toEqual([
      'hand',
      'deckTop',
      'deckBottom',
      'sep',
      'victory',
      'aside',
    ]);
  });

  it('every other item still acts on the one card', () => {
    const items = groupItems('c2', ['c1', 'c2']);
    expect(actionOf(item(items, 'exhaust'))).toEqual({ kind: 'exhaust', card: 'c2' });
    expect(actionOf(item(menuOf(items, 'tokens'), 'dmg'))).toEqual({
      kind: 'token',
      card: 'c2',
      name: 'dmg',
      delta: 1,
    });
  });

  it('Hand takes every unit into the hand', () => {
    const hand = item(menuOf(groupItems('c1', ['c1', 'c2']), 'moveTo'), 'hand');
    expect(hand).toMatchObject({ label: 'Hand', key: 'H' });
    expect(actionOf(hand)).toEqual({
      kind: 'group',
      actions: [
        { kind: 'toHand', card: 'c1' },
        { kind: 'toHand', card: 'c2' },
      ],
    });
  });

  it('group Top of deck sends toDeck where top for every unit', () => {
    const top = item(menuOf(groupItems('c1', ['c1', 'c2']), 'moveTo'), 'deckTop');
    expect(top.label).toBe('Top of deck');
    expect(actionOf(top)).toEqual({
      kind: 'group',
      actions: [
        { kind: 'toDeck', card: 'c1', where: 'top' },
        { kind: 'toDeck', card: 'c2', where: 'top' },
      ],
    });
  });

  it('group Bottom of deck uses the B key', () => {
    const bottom = item(menuOf(groupItems('c1', ['c1', 'c2']), 'moveTo'), 'deckBottom');
    expect(bottom).toMatchObject({ label: 'Bottom of deck', key: 'B' });
    expect(actionOf(bottom)).toEqual({
      kind: 'group',
      actions: [
        { kind: 'toDeck', card: 'c1', where: 'bottom' },
        { kind: 'toDeck', card: 'c2', where: 'bottom' },
      ],
    });
  });

  it('one shared side deck names it, mixed homes read decks', () => {
    const weather = groupItems('s1', ['s1', 's2']);
    // The Weather deck has no discard pile: no Discard either.
    expect(weather.map((it) => it.id)).not.toContain('discard');
    const weatherLabels = menuOf(weather, 'moveTo').map((it) => it.label);
    expect(weatherLabels).toContain('Top of Weather deck');
    expect(weatherLabels).toContain('Bottom of Weather deck');

    const mixed = menuOf(groupItems('c1', ['c1', 's1']), 'moveTo').map((it) => it.label);
    expect(mixed).toContain('Top of decks');
    expect(mixed).toContain('Bottom of decks');
  });

  it("group Set aside sends toPile per unit to its owner's aside pile", () => {
    const aside = item(menuOf(groupItems('c1', ['c1', 't1']), 'moveTo'), 'aside');
    expect(actionOf(aside)).toEqual({
      kind: 'group',
      actions: [
        { kind: 'toPile', card: 'c1', target: 'aside:p0' },
        { kind: 'toPile', card: 't1', target: 'saside' },
      ],
    });
  });

  it('a scenario area, listed before the victory display, sends toPile to it per unit', () => {
    const view = groupView();
    view.table!.piles.push(
      pile('area:collection', {
        kind: 'scenarioArea',
        count: 0,
        cards: [],
        label: 'The Collection',
      }),
    );
    const result = actionsFor({ kind: 'card', id: 'c1' }, view, 'en', new Set(['c1', 'e1', 't1']));
    if (!Array.isArray(result)) {
      throw new Error(`expected items, got the text "${result.text}"`);
    }
    const move = menuOf(result, 'moveTo');
    expect(move.map((it) => it.id)).toEqual(['area:collection', 'victory', 'aside']);
    const area = item(move, 'area:collection');
    expect(area.label).toBe('The Collection');
    expect(actionOf(area)).toEqual({
      kind: 'group',
      actions: [
        { kind: 'toPile', card: 'c1', target: 'area:collection' },
        { kind: 'toPile', card: 'e1', target: 'area:collection' },
        { kind: 'toPile', card: 't1', target: 'area:collection' },
      ],
    });
  });

  it('Victory display sends toPile vic per unit', () => {
    const victory = item(menuOf(groupItems('c1', ['c1', 'e1']), 'moveTo'), 'victory');
    expect(actionOf(victory)).toEqual({
      kind: 'group',
      actions: [
        { kind: 'toPile', card: 'c1', target: 'vic' },
        { kind: 'toPile', card: 'e1', target: 'vic' },
      ],
    });
  });
});

describe('keyLabel', () => {
  it('shows the main key, a Shift key after ⇧, and nothing without a key', () => {
    expect(keyLabel({ key: 'E' })).toBe('E');
    // Discard runs on Backspace too, yet shows its main key only.
    expect(keyLabel(item(itemsFor({ kind: 'card', id: 'mine' }), 'discard'))).toBe('X');
    expect(keyLabel({ key: 'W', shift: true })).toBe('⇧W');
    expect(keyLabel({})).toBeUndefined();
  });
});

describe('counterName', () => {
  it('names a token or status in lower case, a modifier by its stat', () => {
    expect(counterName('token', 'dmg')).toBe('damage');
    expect(counterName('token', 'acc')).toBe('acceleration');
    expect(counterName('status', 'stunned')).toBe('stunned');
    expect(counterName('modifier', 'def')).toBe('DEF modifier');
  });
});

describe('withSign', () => {
  it('writes a modifier with its sign, a real minus sign when negative', () => {
    expect(withSign(2)).toBe('+2');
    expect(withSign(-1)).toBe('−1');
  });
});

describe('the discard pile of an encounter card', () => {
  const scenarioPiles = [
    pile('enc:w', { kind: 'encounter', discard: 'encd:w' }),
    pile('encd:w', { kind: 'encounterDiscard' }),
  ];

  it('is the discard pile its home scenario deck names', () => {
    expect(discardPileOf(card('a', { owner: -1, home: 'enc:w' }), scenarioPiles)).toBe('encd:w');
  });

  it('is none when its home scenario deck names none', () => {
    expect(discardPileOf(card('a', { owner: -1, home: 'enc:w' }), [pile('enc:w', {})])).toBeNull();
    // A discard pile named by id alone is not the deck's.
    expect(
      discardPileOf(card('a', { owner: -1, home: 'enc:w' }), [
        pile('enc:w', { kind: 'encounter' }),
        pile('encd:w', { kind: 'encounterDiscard' }),
      ]),
    ).toBeNull();
  });

  it('is the encounter discard pile for a weapon of a deck without a discard pile of its own', () => {
    const piles = [
      pile('sdeck:weapons', { kind: 'scenarioDeck', discard: 'encd' }),
      pile('encd', { kind: 'encounterDiscard' }),
    ];
    expect(discardPileOf(card('a', { owner: -1, home: 'sdeck:weapons' }), piles)).toBe('encd');
  });

  it("is its owner's discard pile for a card of a side deck naming it", () => {
    const piles = [
      pile('side:p0:0', { kind: 'sideDeck', owner: 0, discard: 'disc:p0' }),
      pile('disc:p0', { kind: 'discard', owner: 0 }),
    ];
    expect(discardPileOf(card('a', { owner: 0, home: 'side:p0:0' }), piles)).toBe('disc:p0');
  });

  it('is none for a card without a home on a table without an encounter discard pile', () => {
    expect(discardPileOf(card('a', { owner: -1 }), scenarioPiles)).toBeNull();
    expect(
      discardPileOf(card('a', { owner: -1 }), [pile('encd', { kind: 'encounterDiscard' })]),
    ).toBe('encd');
  });
});

describe('Set aside X', () => {
  const ids = (id: string, view = makeView()) =>
    itemsFor({ kind: 'pile', id }, view).map((it) => it.id);

  it('comes right after Discard X on the own deck and the encounter deck', () => {
    for (const id of ['deck:p0', 'enc']) {
      const deck = ids(id);
      expect(deck.indexOf('asideTop'), id).toBe(deck.indexOf('discardTop') + 1);
    }
  });

  it("is not offered on another player's deck", () => {
    const result = actionsFor({ kind: 'pile', id: 'deck:p1' }, makeView(), 'en');
    expect(Array.isArray(result)).toBe(false);
  });

  it('is not offered on a side deck, a scenario deck or a scenario encounter deck', () => {
    const view = makeView();
    view.table!.piles.push(
      pile('side:p0:0', { kind: 'sideDeck', owner: 0, count: 5, label: 'Invocation' }),
      pile('sided:p0:0', { kind: 'sideDiscard', owner: 0, count: 0, label: 'Invocation' }),
      pile('sdeck:x', { kind: 'scenarioDeck', count: 2, label: 'Experimental Weapons' }),
      pile('enc:w', { kind: 'encounter', count: 3, label: 'Wrecker' }),
      pile('encd:w', { kind: 'encounterDiscard', count: 0, label: 'Wrecker' }),
    );
    for (const id of ['side:p0:0', 'sdeck:x', 'enc:w']) {
      expect(ids(id, view), id).not.toContain('asideTop');
    }
  });

  it("sets aside from the deck of the player's other seat", () => {
    const view = makeView();
    view.you = { role: 'player', name: 'Alex', color: 0, host: true, areas: ['p0', 'p1'] };
    const asideTop = item(itemsFor({ kind: 'pile', id: 'deck:p1' }, view), 'asideTop').run?.();
    expect(asideTop && 'ask' in asideTop && asideTop.ask.make(2)).toEqual({
      kind: 'asideTop',
      pile: 'deck:p1',
      n: 2,
    });
  });
});
