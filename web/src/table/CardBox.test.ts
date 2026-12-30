import { createEvent, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { tick } from 'svelte';
import Table from './Table.svelte';
import CardBox from './CardBox.svelte';
import boxSource from './CardBox.svelte?raw';
import { DOCK_MODE_KEY } from './dockMode';
import { compareCardNumbers, pileTitle, tileActions, type TileAction } from './boxes';
import { DRAG_THRESHOLD } from './drag';
import { interaction, LONG_PRESS_MS } from './interaction.svelte';
import { HOVER_POP_SCALE } from './layout';
import { knownCard, loadGameCards } from '../lib/catalog';
import type { Lang } from '../lib/lang';
import { mockScreen, PHONE } from '../lib/screen.testing';
import type { CardView as TableCard, PackFace, PileView, PrivateView, View } from '../lib/types';
import {
  card,
  fakeSession,
  infoFrom,
  pile,
  placed,
  playingView,
  spectatorYou,
} from './fixtures.testing';
import { cssRule } from '../styles/tokens.testing';

// The card language, as each test chooses: the table reads it once, as it opens.
const cardLang = vi.hoisted(() => ({ current: 'en' as Lang }));

vi.mock('../lib/lang', async (importOriginal) => ({
  ...(await importOriginal<typeof import('../lib/lang')>()),
  storedLang: () => cardLang.current,
}));

vi.mock('../lib/catalog', async (importOriginal) => ({
  ...(await importOriginal<typeof import('../lib/catalog')>()),
  knownCard: vi.fn(),
  loadGameCards: vi.fn(),
}));

// The catalog of the fixture: code -> faces.
const FACES: Record<string, Partial<PackFace>[]> = {
  '01001': [{ name: 'Spider-Man' }],
  '01020': [{ name: 'Web-Shooter', localized: { fr: { name: 'Lance-Toile' } } }],
  '01021': [{ name: 'Swinging Web Kick', localized: { fr: { name: 'Écraser au vol' } } }],
  '01022': [{ name: 'Backflip', localized: { fr: { name: 'Salto arrière' } } }],
  '01094': [{ name: 'Rhino', stage: 'I', type: 'villain' }],
  '01095': [{ name: 'Rhino', stage: 'II', type: 'villain' }],
  '01097': [
    { name: 'The Break-In!', stage: '1A', type: 'main_scheme', size: 'land' },
    { name: 'The Break-In!', stage: '1B', type: 'main_scheme', size: 'land' },
  ],
  '01098': [
    { name: 'Crime Wave', stage: '2A', type: 'main_scheme', size: 'land' },
    { name: 'Crime Wave', stage: '2B', type: 'main_scheme', size: 'land' },
  ],
  '01100': [{ name: 'Hard to Keep Down' }],
};

const infoOf = infoFrom(FACES);

/** Three cards of Alex's deck, top first: Web-Shooter, Swinging Web Kick, Backflip. */
const DECK_TOP = ['c1', 'c2', 'c3'];

function inDeck(id: string, code: string): TableCard {
  return card(id, { code, zone: 'pile' });
}

/** Rhino with Alex (p0, the viewer) and Sam (p1). */
function makeView(extra: { private?: PrivateView; cards?: TableCard[] } = {}): View {
  const cards = extra.cards ?? [
    card('mine'),
    card('v', { code: '01094', owner: -1, back: 'villain', x: 10 }),
    card('v2', { code: '01095', owner: -1, back: 'villain', zone: 'stage' }),
    card('s', { code: '01097', owner: -1, back: 'encounter', x: 130 }),
    inDeck('c1', '01020'),
    inDeck('c2', '01021'),
    inDeck('c3', '01022'),
    card('q1', { code: '01100', owner: -1, back: 'encounter', zone: 'pile' }),
  ];
  return playingView({
    table: {
      cards,
      piles: [
        pile('deck:p0', { owner: 0, x: 600 }),
        pile('enc', { kind: 'encounter', x: 500, count: 20 }),
        pile('encd', { kind: 'encounterDiscard', x: 500, y: 200, count: 0, cards: [] }),
        pile('vic', { kind: 'victory', x: 700, count: 1, cards: ['q1'] }),
      ],
      hands: { p0: [] },
      stages: [
        { key: 'villain', label: 'Villain', current: 'v', cards: ['v', 'v2'] },
        { key: 'main', label: 'Main scheme', current: 's', cards: ['s'] },
      ],
      private: extra.private,
    },
  });
}

function asSpectator(view: View): View {
  return { ...view, you: spectatorYou() };
}

async function renderTable(view = makeView()) {
  const session = fakeSession();
  const result = render(Table, { session, view });
  // The catalog loads asynchronously: wait for the faces to show.
  await screen.findByRole('img', { name: 'Rhino' });
  return {
    session,
    rerender: (next: View) => result.rerender({ session, view: next }),
    /** The server refuses the action of that id; the view stays as it is. */
    refuse: async (id: number, current: View) => {
      session.lastError = { id, code: 'invalid', message: 'refused' };
      await result.rerender({ session: { ...session }, view: current });
    },
    unmount: () => result.unmount(),
  };
}

/** The chip opening an out-of-play pile, on its owner's frame (-1: the villain's). */
function chip(owner: number, name: string): HTMLElement {
  const chips = document.querySelector<HTMLElement>(`.surface .chips[data-owner="${owner}"]`);
  if (!chips) {
    throw new Error(`no chips on the frame of ${owner}`);
  }
  return within(chips).getByRole('button', { name });
}

function box(): HTMLElement {
  return screen.getByRole('dialog');
}

function tile(id: string): HTMLElement {
  const found = box().querySelector<HTMLElement>(`.tile[data-id="${id}"]`);
  if (!found) {
    throw new Error(`no tile ${id}`);
  }
  return found;
}

/** Clicks the face of a stage tile. */
async function pick(key: string) {
  await fireEvent.click(within(tile(key)).getByRole('button'));
}

/** The place badges of the tiles, in their order. */
function tileBadges(): string[] {
  return [...box().querySelectorAll('.pos')].map((badge) => badge.textContent ?? '');
}

/**
 * Three cards out of the deck, bottom to top as a public pile lists them: Swinging Web Kick,
 * Hard to Keep Down, Web-Shooter. Top first, they are not in card number order.
 */
const LOOSE = ['k', 'h', 'w'];

function withLooseCards(view: View): View {
  view.table!.cards.push(
    card('k', { code: '01021', zone: 'pile' }),
    card('h', { code: '01100', owner: -1, back: 'encounter', zone: 'pile' }),
    card('w', { code: '01020', zone: 'pile' }),
  );
  return view;
}

/** The names of the tiles, in their order. */
function tileNames(): string[] {
  return within(box())
    .queryAllByRole('listitem')
    .map((item) => item.getAttribute('aria-label') ?? '');
}

/** The context menu open, over the box or on the table. */
function contextMenu(): HTMLElement | null {
  return document.querySelector<HTMLElement>('.table-menu.context');
}

/** Clicks a tile's card as a mouse does, at that point of the screen. */
async function clickTile(id: string, x = 120, y = 160): Promise<void> {
  const image = tile(id).querySelector<HTMLElement>('.img') as HTMLElement;
  await fireEvent.pointerDown(image, { clientX: x, clientY: y, button: 0 });
  await fireEvent.pointerUp(image, { clientX: x, clientY: y, button: 0 });
  await fireEvent.click(image, { clientX: x, clientY: y });
}

/** Clicks a card or pile of the table, as a mouse does. */
async function clickPlaced(id: string): Promise<void> {
  await fireEvent.pointerDown(placed(id), { button: 0 });
  await fireEvent.pointerUp(placed(id), { button: 0 });
  await fireEvent.click(placed(id));
}

/** The labels of the open menu's items, without their keys. */
function menuLabels(): string[] {
  const menu = contextMenu();
  if (!menu) {
    throw new Error('no menu');
  }
  return within(menu)
    .getAllByRole('menuitem')
    .map((item) => item.querySelector('span')?.textContent ?? '');
}

function menuItem(label: string): HTMLElement {
  const found = within(contextMenu()!)
    .getAllByRole('menuitem')
    .find((item) => item.querySelector('span')?.textContent === label);
  if (!found) {
    throw new Error(`no item ${label}`);
  }
  return found;
}

const SEARCH: PrivateView = { pile: 'deck:p0', mode: 'search', cards: DECK_TOP };
const LOOK: PrivateView = { pile: 'deck:p0', mode: 'top', cards: DECK_TOP };

/**
 * Lays the tiles out on one row, 150 apart: the n-th tile of the grid spans 150 n to 150 n + 132,
 * from 100 to 285 px down. The grid shows `shown` of the screen, which holds them all by default.
 */
function layOutTiles(shown = new DOMRect(0, 0, 1000, 400)): void {
  vi.spyOn(Element.prototype, 'getBoundingClientRect').mockImplementation(function (this: Element) {
    const tileOf = this.closest('.tile');
    if (tileOf && this.classList.contains('img')) {
      const index = [...document.querySelectorAll('.mgrid .tile')].indexOf(tileOf);
      return new DOMRect(index * 150, 100, 132, 185);
    }
    if (this.classList.contains('mgrid')) {
      return shown;
    }
    return new DOMRect(0, 0, 0, 0);
  });
  const isGrid = (element: HTMLElement) => element.classList.contains('mgrid');
  vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockImplementation(function (
    this: HTMLElement,
  ) {
    return isGrid(this) ? shown.width : 0;
  });
  vi.spyOn(HTMLElement.prototype, 'clientHeight', 'get').mockImplementation(function (
    this: HTMLElement,
  ) {
    return isGrid(this) ? shown.height : 0;
  });
}

beforeEach(() => {
  vi.mocked(loadGameCards).mockResolvedValue();
  vi.mocked(knownCard).mockImplementation(infoOf);
});

afterEach(() => {
  vi.useRealTimers();
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
  vi.mocked(loadGameCards).mockReset();
  vi.mocked(knownCard).mockReset();
  interaction.reset();
});

describe('CardBox', () => {
  it('search box lists private cards top first with count title', async () => {
    await renderTable(makeView({ private: SEARCH }));

    const dialog = box();
    // The count is read in words; shown, it is a pile's capsule after the title.
    expect(screen.getByRole('dialog', { name: 'Search Your deck, 3 cards' })).toBe(dialog);
    expect(dialog.querySelector('.mhead b')?.textContent?.trim()).toBe('Search Your deck');
    const count = dialog.querySelector('.mhead .title .count');
    expect(count?.classList.contains('count-pill')).toBe(true);
    expect(count?.textContent).toBe('3');
    expect(count?.getAttribute('aria-hidden')).toBe('true');
    expect(dialog.querySelector('.mhead')?.textContent).not.toContain('(3 cards)');
    expect(tileNames()).toEqual(['Web-Shooter', 'Swinging Web Kick', 'Backflip']);
    expect(tile('c1').textContent).toContain('#1');
    expect(tile('c3').textContent).toContain('#3');

    // The filter goes by name; nothing left shows the message.
    const filter = within(dialog).getByRole('textbox', { name: 'Filter by name' });
    await fireEvent.input(filter, { target: { value: 'web' } });
    expect(tileNames()).toEqual(['Web-Shooter', 'Swinging Web Kick']);
    await fireEvent.input(filter, { target: { value: 'zzz' } });
    expect(tileNames()).toEqual([]);
    expect(within(dialog).getByText('No card matches.')).toBeTruthy();

    expect(within(dialog).getByRole('button', { name: 'Close without shuffling' })).toBeTruthy();
    expect(within(dialog).getByRole('button', { name: 'Shuffle & close' })).toBeTruthy();
  });

  describe('in French', () => {
    afterEach(() => {
      cardLang.current = 'en';
    });

    async function filterBy(query: string): Promise<void> {
      cardLang.current = 'fr';
      await renderTable(makeView({ private: SEARCH }));
      const filter = within(box()).getByRole('textbox', { name: 'Filter by name' });
      await fireEvent.input(filter, { target: { value: query } });
    }

    it('finds a card whatever the case and accents of its shown name', async () => {
      await filterBy('ECRASER');
      expect(tileNames()).toEqual(['Écraser au vol']);
    });

    it('finds a card by its English name', async () => {
      await filterBy('backflip');
      expect(tileNames()).toEqual(['Salto arrière']);
    });
  });

  it('its filter field offers no autocomplete, spell check or saved searches', async () => {
    await renderTable(makeView({ private: SEARCH }));

    const filter = within(box()).getByRole('textbox', { name: 'Filter by name' });
    expect(filter.getAttribute('autocomplete')).toBe('off');
    expect(filter.getAttribute('spellcheck')).toBe('false');
    expect(filter.hasAttribute('autosave')).toBe(false);
  });

  it('shows its cards as large as the raised hand fan, at most 180 px, which a box keeps hidden', async () => {
    await renderTable(makeView({ private: SEARCH }));

    // jsdom's 1024 px window, less the backdrop's 16 px padding on each side: 992 px for the box,
    // 958 inside its grid's padding and its border, room for five 180 px tiles (the raised card,
    // the 185 px base card while the table is not laid out, capped at 180 px) and their 14 px gaps.
    // Never past the backdrop either, should the window's width count a scrollbar of the page.
    expect(box().style.width).toBe(`min(${5 * 180 + 4 * 14 + 2 * 16 + 2}px, 100%)`);
    const grid = box().querySelector<HTMLElement>('.mgrid')!;
    expect(grid.classList).toContain('fixed');
    expect(grid.style.getPropertyValue('--tile')).toBe('180px');
    expect(grid.style.getPropertyValue('--columns')).toBe('5');
    // Fixed columns, which a classic scrollbar showing never drops one of.
    const fixed = boxRule('.mgrid.fixed');
    expect(fixed).toMatch(/grid-template-columns: repeat\(var\(--columns\), var\(--tile\)\);/);
    expect(fixed).toMatch(/scrollbar-gutter: stable;/);
    // A gutter of a fraction of a px, rounded off when measured, never scrolls the grid across.
    expect(fixed).toMatch(/overflow-x: hidden;/);
    expect(boxRule('.mgrid')).toMatch(/overflow-y: auto;/);
  });

  it('fills a phone with tiles in dock mode, sized by the screen and not by the hand', async () => {
    mockScreen(PHONE);
    await renderTable(makeView({ private: SEARCH }));

    const dialog = box();
    expect(dialog.classList).toContain('fill');
    expect(dialog.style.width).toBe('');
    const grid = dialog.querySelector<HTMLElement>('.mgrid')!;
    expect(grid.classList).toContain('dock');
    expect(grid.classList).not.toContain('fixed');
    expect(grid.style.getPropertyValue('--tile')).toBe('');
    // Columns of 104 px at least, stretched to fill the row.
    const docked = boxRule('.mgrid.dock');
    expect(docked).toMatch(
      /grid-template-columns: repeat\(auto-fill, minmax\(var\(--min-tile\), 1fr\)\);/,
    );
    expect(docked).toContain('--min-tile: 104px;');
    expect(docked).toContain('gap: 8px;');
    expect(docked).toContain('padding: 8px 12px;');
  });

  it("names the deck's hero in the title of a player with two decks", async () => {
    const view = makeView({ private: SEARCH });
    view.you = { ...view.you, areas: ['p0', 'p1'] };
    view.players = [
      {
        ...view.players[0]!,
        decks: [
          { area: 'p0', heroName: 'Spider-Man', ready: true, handCount: 0 },
          { area: 'p1', heroName: 'Ant-Man', ready: true, handCount: 0 },
        ],
      },
    ];
    await renderTable(view);

    expect(screen.getByRole('dialog', { name: 'Search Your Spider-Man deck, 3 cards' })).toBe(
      box(),
    );
  });

  it('look box titles the top count and closes with Close', async () => {
    const { session } = await renderTable(makeView({ private: LOOK }));

    expect(screen.getByRole('dialog', { name: 'Top 3 of Your deck, 3 cards' })).toBeTruthy();
    expect(box().querySelector('.mhead .count-pill')?.textContent).toBe('3');
    const close = within(box()).getByRole('button', { name: 'Close' });
    expect(close.classList.contains('btn-primary')).toBe(true);
    await fireEvent.click(close);
    expect(session.act).toHaveBeenCalledExactlyOnceWith({ kind: 'closeView' }, 0);
    expect(screen.queryByRole('dialog')).toBeNull();
  });

  it('moves the lifted card on translate and casts its shadow from a shade, never a filter', async () => {
    await renderTable(makeView({ private: LOOK }));
    layOutTiles();

    const image = tile('c1').querySelector<HTMLElement>('.img') as HTMLElement;
    await fireEvent.pointerDown(image, { clientX: 60, clientY: 150, button: 0 });
    await fireEvent.pointerMove(window, { clientX: 400, clientY: 150, buttons: 1 });

    // Grabbed 60 px right of and 50 px under the card's corner, at (0, 100).
    const ghost = document.querySelector<HTMLElement>('.tile-ghost')!;
    expect(ghost.style.translate).toBe('340px 100px');
    expect(ghost.style.left).toBe('');
    expect(ghost.style.top).toBe('');
    // The shade wraps the card's art, contained in the tile, not the tile's box.
    expect(ghost.querySelector('.face > .shade')).not.toBeNull();
    const rule = boxRule('.tile-ghost');
    expect(rule).not.toMatch(/filter/);
    expect(rule).toContain('--shade-shadow: var(--held-card-shadow);');
  });

  it('look box reorder sends reorderTop', async () => {
    const { session } = await renderTable(makeView({ private: LOOK }));
    layOutTiles();

    const image = tile('c1').querySelector<HTMLElement>('.img') as HTMLElement;
    await fireEvent.pointerDown(image, { clientX: 60, clientY: 150, button: 0 });
    await fireEvent.pointerMove(window, { clientX: 400, clientY: 150, buttons: 1 });

    // A live preview: the card follows the pointer, its slot already where it would go.
    expect(document.querySelector('.tile-ghost')).not.toBeNull();
    expect(tileNames()).toEqual(['Swinging Web Kick', 'Backflip', 'Web-Shooter']);
    expect(tile('c1').classList.contains('lifting')).toBe(true);

    await fireEvent.pointerUp(window, { clientX: 400, clientY: 150 });
    expect(session.act).toHaveBeenCalledExactlyOnceWith(
      {
        kind: 'reorderTop',
        pile: 'deck:p0',
        cards: ['c2', 'c3', 'c1'],
      },
      0,
    );
    expect(document.querySelector('.tile-ghost')).toBeNull();
    // The new order stays while the server answers.
    expect(tileNames()).toEqual(['Swinging Web Kick', 'Backflip', 'Web-Shooter']);
  });

  /** Drags Web-Shooter, the top card, to the end of the look box. */
  async function reorderWebShooterLast(): Promise<void> {
    const image = tile('c1').querySelector<HTMLElement>('.img') as HTMLElement;
    await fireEvent.pointerDown(image, { clientX: 60, clientY: 150, button: 0 });
    await fireEvent.pointerMove(window, { clientX: 400, clientY: 150, buttons: 1 });
    await fireEvent.pointerUp(window, { clientX: 400, clientY: 150 });
  }

  it('shows the old order at once when a reorder is not sent', async () => {
    const { session } = await renderTable(makeView({ private: LOOK }));
    session.act.mockReturnValue(null as never);
    layOutTiles();

    await reorderWebShooterLast();

    expect(session.act).toHaveBeenCalledOnce();
    expect(tileNames()).toEqual(['Web-Shooter', 'Swinging Web Kick', 'Backflip']);
  });

  it('shows the server order at once when the server refuses a reorder', async () => {
    const view = makeView({ private: LOOK });
    const { session, refuse } = await renderTable(view);
    session.act.mockReturnValue(7 as never);
    layOutTiles();

    await reorderWebShooterLast();
    expect(tileNames()).toEqual(['Swinging Web Kick', 'Backflip', 'Web-Shooter']);

    // An error answering another action changes nothing.
    await refuse(6, view);
    expect(tileNames()).toEqual(['Swinging Web Kick', 'Backflip', 'Web-Shooter']);

    await refuse(7, view);
    expect(tileNames()).toEqual(['Web-Shooter', 'Swinging Web Kick', 'Backflip']);
  });

  it('a reorder follows its own pointer only', async () => {
    const { session } = await renderTable(makeView({ private: LOOK }));
    layOutTiles();
    const imageOf = (id: string) => tile(id).querySelector<HTMLElement>('.img') as HTMLElement;
    const finger = { pointerId: 1, pointerType: 'touch', button: 0 };
    const other = { pointerId: 2, pointerType: 'touch', button: 0 };
    await fireEvent.pointerDown(imageOf('c1'), { ...finger, clientX: 60, clientY: 150 });
    await fireEvent.pointerMove(window, { ...finger, clientX: 400, clientY: 150 });
    const ghost = document.querySelector<HTMLElement>('.tile-ghost')!;
    const heldAt = ghost.getAttribute('style');

    // A second finger neither takes the drag over, nor moves it, nor ends it.
    await fireEvent.pointerDown(imageOf('c2'), { ...other, clientX: 60, clientY: 150 });
    await fireEvent.pointerMove(window, { ...other, clientX: 10, clientY: 150 });
    expect(document.querySelector('.tile-ghost')?.getAttribute('style')).toBe(heldAt);
    expect(tileNames()).toEqual(['Swinging Web Kick', 'Backflip', 'Web-Shooter']);
    await fireEvent.pointerUp(window, { ...other, clientX: 10, clientY: 150 });
    await fireEvent.pointerCancel(window, other);
    expect(document.querySelector('.tile-ghost')).not.toBeNull();
    expect(session.act).not.toHaveBeenCalled();

    await fireEvent.pointerUp(window, { ...finger, clientX: 400, clientY: 150 });
    expect(session.act).toHaveBeenCalledExactlyOnceWith(
      { kind: 'reorderTop', pile: 'deck:p0', cards: ['c2', 'c3', 'c1'] },
      0,
    );
    expect(document.querySelector('.tile-ghost')).toBeNull();
  });

  it('a reorder ends unsent when the browser takes its pointer back', async () => {
    const { session } = await renderTable(makeView({ private: LOOK }));
    layOutTiles();
    const image = tile('c1').querySelector<HTMLElement>('.img') as HTMLElement;
    const finger = { pointerId: 1, pointerType: 'touch', button: 0 };
    await fireEvent.pointerDown(image, { ...finger, clientX: 60, clientY: 150 });
    await fireEvent.pointerMove(window, { ...finger, clientX: 400, clientY: 150 });

    await fireEvent.pointerCancel(window, finger);
    expect(document.querySelector('.tile-ghost')).toBeNull();
    expect(session.act).not.toHaveBeenCalled();
  });

  it('a reorder starts past the table drag threshold', async () => {
    await renderTable(makeView({ private: LOOK }));
    layOutTiles();

    const image = tile('c1').querySelector<HTMLElement>('.img') as HTMLElement;
    await fireEvent.pointerDown(image, { clientX: 60, clientY: 150, button: 0 });
    await fireEvent.pointerMove(window, {
      clientX: 60 + DRAG_THRESHOLD - 1,
      clientY: 150,
      buttons: 1,
    });
    expect(document.querySelector('.tile-ghost')).toBeNull();

    // As on the table, DRAG_THRESHOLD pixels make a drag.
    await fireEvent.pointerMove(window, { clientX: 60 + DRAG_THRESHOLD, clientY: 150, buttons: 1 });
    expect(document.querySelector('.tile-ghost')).not.toBeNull();
    await fireEvent.pointerUp(window, { clientX: 60 + DRAG_THRESHOLD, clientY: 150 });
  });

  it('a card that leaves during a reorder is not sent', async () => {
    const { session, rerender } = await renderTable(makeView({ private: LOOK }));
    layOutTiles();

    const image = tile('c1').querySelector<HTMLElement>('.img') as HTMLElement;
    await fireEvent.pointerDown(image, { clientX: 60, clientY: 150, button: 0 });
    await fireEvent.pointerMove(window, { clientX: 400, clientY: 150, buttons: 1 });
    // Another player takes Backflip meanwhile.
    await rerender(makeView({ private: { ...LOOK, cards: ['c1', 'c2'] } }));
    await fireEvent.pointerUp(window, { clientX: 400, clientY: 150 });

    expect(session.act).toHaveBeenCalledExactlyOnceWith(
      {
        kind: 'reorderTop',
        pile: 'deck:p0',
        cards: ['c2', 'c1'],
      },
      0,
    );
  });

  it('search tiles cannot be reordered', async () => {
    const { session } = await renderTable(makeView({ private: SEARCH }));
    layOutTiles();

    const image = tile('c1').querySelector<HTMLElement>('.img') as HTMLElement;
    await fireEvent.pointerDown(image, { clientX: 60, clientY: 150, button: 0 });
    await fireEvent.pointerMove(window, { clientX: 400, clientY: 150, buttons: 1 });
    await fireEvent.pointerUp(window, { clientX: 400, clientY: 150 });

    expect(document.querySelector('.tile-ghost')).toBeNull();
    expect(session.act).not.toHaveBeenCalled();
  });

  it('shuffle & close sends closeView shuffle', async () => {
    const { session, rerender } = await renderTable(makeView({ private: SEARCH }));

    await fireEvent.click(within(box()).getByRole('button', { name: 'Shuffle & close' }));
    expect(session.act).toHaveBeenCalledExactlyOnceWith({ kind: 'closeView', where: 'shuffle' }, 0);
    expect(screen.queryByRole('dialog')).toBeNull();

    // The server closes the view; a new search opens a new box.
    await rerender(makeView());
    await rerender(makeView({ private: SEARCH }));
    session.act.mockClear();
    expect(box()).toBeTruthy();
    await fireEvent.click(within(box()).getByRole('button', { name: 'Close without shuffling' }));
    expect(session.act).toHaveBeenCalledExactlyOnceWith({ kind: 'closeView' }, 0);
  });

  it('keeps the box open when the socket is down and a close is not sent', async () => {
    const { session } = await renderTable(makeView({ private: SEARCH }));
    session.act.mockReturnValue(null as never);

    await fireEvent.click(within(box()).getByRole('button', { name: 'Shuffle & close' }));

    expect(session.act).toHaveBeenCalledExactlyOnceWith({ kind: 'closeView', where: 'shuffle' }, 0);
    expect(box()).toBeTruthy();
  });

  it('keeps a tile when its action is not sent', async () => {
    const { session } = await renderTable(makeView({ private: SEARCH }));
    session.act.mockReturnValue(null as never);
    await clickTile('c1');

    await fireEvent.click(menuItem('Put at the bottom of the deck'));

    expect(session.act).toHaveBeenCalledOnce();
    expect(tile('c1')).toBeTruthy();
  });

  it('escape closes a search like Close', async () => {
    const { session } = await renderTable(makeView({ private: SEARCH }));

    await fireEvent.keyDown(window, { key: 'Escape' });
    expect(session.act).toHaveBeenCalledExactlyOnceWith({ kind: 'closeView' }, 0);
    expect(screen.queryByRole('dialog')).toBeNull();
  });

  it('stage box marks the face on the table and sends chooseStage', async () => {
    const { session } = await renderTable();
    await clickPlaced('v');
    await fireEvent.click(menuItem('Change card…'));

    // The count is the stage's cards, not their faces.
    expect(
      screen.getByRole('dialog', { name: 'Villain: choose the card to show, 2 cards' }),
    ).toBeTruthy();
    expect(box().querySelector('.mhead .count-pill')?.textContent).toBe('2');
    // Opening a box lets go of the table: its menu goes.
    expect(contextMenu()).toBeNull();
    expect(interaction.hovered).toBeNull();
    expect(tileNames()).toEqual(['Rhino (stage I)', 'Rhino (stage II)']);
    const shown = tile('v:0');
    expect(shown.classList.contains('shown')).toBe(true);
    expect(shown.textContent).toContain('On the table');
    expect(tile('v2:0').textContent).not.toContain('On the table');

    // The face on the table is not a choice.
    await pick('v:0');
    expect(session.act).not.toHaveBeenCalled();

    await pick('v2:0');
    expect(session.act).toHaveBeenCalledExactlyOnceWith(
      {
        kind: 'chooseStage',
        stage: 'villain',
        card: 'v2',
        face: 0,
      },
      0,
    );
    expect(screen.queryByRole('dialog')).toBeNull();
  });

  it('stage box lists every face of the main scheme', async () => {
    const { session } = await renderTable();
    await clickPlaced('s');
    await fireEvent.click(menuItem('Change card…'));

    expect(tileNames()).toEqual(['The Break-In! (1A)', 'The Break-In! (1B)']);
    // Close is the box's one action, so its main one.
    const close = within(box()).getByRole('button', { name: 'Close' });
    expect(close.classList.contains('btn-primary')).toBe(true);
    await pick('s:1');
    expect(session.act).toHaveBeenCalledExactlyOnceWith(
      {
        kind: 'chooseStage',
        stage: 'main',
        card: 's',
        face: 1,
      },
      0,
    );
  });

  it('box updates when a card leaves', async () => {
    const { rerender } = await renderTable(makeView({ private: SEARCH }));
    await clickTile('c2');
    expect(contextMenu()).not.toBeNull();

    // Another action takes the card away: its tile and its menu go.
    const cards = makeView().table?.cards ?? [];
    const drawn = cards.map((c) => (c.id === 'c2' ? { ...c, zone: 'hand' as const } : c));
    await rerender(makeView({ cards: drawn, private: { ...SEARCH, cards: ['c1', 'c3'] } }));
    expect(tileNames()).toEqual(['Web-Shooter', 'Backflip']);
    expect(screen.getByRole('dialog', { name: 'Search Your deck, 2 cards' })).toBeTruthy();
    expect(box().querySelector('.mhead .count-pill')?.textContent).toBe('2');
    expect(contextMenu()).toBeNull();

    await rerender(makeView({ private: { ...SEARCH, cards: [] } }));
    expect(within(box()).getByText('Nothing left here.')).toBeTruthy();
  });

  it('rings the hovered tile, not one sliding under a resting pointer', async () => {
    const { rerender } = await renderTable(makeView({ private: SEARCH }));
    await fireEvent.pointerMove(window, { clientX: 100, clientY: 100 });
    await fireEvent.pointerEnter(tile('c2'), { clientX: 100, clientY: 100 });
    expect(tile('c2').classList).toContain('hovered');
    await fireEvent.pointerLeave(tile('c2'));
    expect(tile('c2').classList).not.toContain('hovered');
    await fireEvent.pointerEnter(tile('c2'), { clientX: 100, clientY: 100 });

    // Another player draws it: the next card takes its place under the pointer.
    await rerender(makeView({ private: { ...SEARCH, cards: ['c1', 'c3'] } }));
    await fireEvent.pointerEnter(tile('c3'), { clientX: 100, clientY: 100 });
    expect(tile('c3').classList).not.toContain('hovered');

    // A real move hovers it.
    await fireEvent.pointerMove(window, { clientX: 101, clientY: 100 });
    await fireEvent.pointerEnter(tile('c3'), { clientX: 101, clientY: 100 });
    expect(tile('c3').classList).toContain('hovered');
  });

  describe('zooming the hovered tile', () => {
    /** The zoomed cards drawn over the box, the newest last. */
    function zooms(): HTMLElement[] {
      return [...box().querySelectorAll<HTMLElement>('.tile-zoom')];
    }

    /** Svelte's transitions play on Web Animations, which jsdom lacks: these never end. */
    function holdTransitions(): void {
      const never = { onfinish: null, cancel: () => {}, effect: null, currentTime: 0 };
      Object.defineProperty(Element.prototype, 'animate', {
        configurable: true,
        value: () => ({ ...never }),
      });
      onTestFinished(() => {
        delete (Element.prototype as Partial<Element>).animate;
      });
    }

    it('draws the card a mouse hovers over its tile, until the pointer leaves', async () => {
      await renderTable(makeView({ private: SEARCH }));
      layOutTiles();

      await fireEvent.pointerEnter(tile('c2'), {
        clientX: 200,
        clientY: 150,
        pointerType: 'mouse',
      });
      // One copy, at the tile's card's box, to be scaled about its middle.
      const [zoomed] = zooms();
      expect(zooms()).toHaveLength(1);
      expect(zoomed!.style.translate).toBe('150px 100px');
      expect(zoomed!.style.width).toBe('132px');
      expect(zoomed!.style.height).toBe('185px');
      expect(zoomed!.style.getPropertyValue('--zoom-scale')).toBe(`${HOVER_POP_SCALE}`);
      expect(zoomed!.querySelector('img')?.getAttribute('alt')).toBe('Swinging Web Kick');
      // Ringed as its tile, which keeps the pointer: the copy is not read either.
      expect(zoomed!.classList).toContain('hovered');
      expect(zoomed!.getAttribute('aria-hidden')).toBe('true');
      expect(zoomed!.firstElementChild?.classList).toContain('shade');

      await fireEvent.pointerLeave(tile('c2'));
      expect(zooms()).toHaveLength(0);
    });

    it('zooms under a pen, never under a finger', async () => {
      await renderTable(makeView({ private: SEARCH }));
      layOutTiles();

      await fireEvent.pointerEnter(tile('c1'), { clientX: 50, clientY: 150, pointerType: 'pen' });
      expect(zooms()).toHaveLength(1);
      await fireEvent.pointerLeave(tile('c1'));

      await fireEvent.pointerEnter(tile('c3'), {
        clientX: 350,
        clientY: 150,
        pointerType: 'touch',
      });
      expect(zooms()).toHaveLength(0);
    });

    it('lets the zoomed card go as the grid scrolls', async () => {
      await renderTable(makeView({ private: SEARCH }));
      layOutTiles();

      await fireEvent.pointerEnter(tile('c2'), {
        clientX: 200,
        clientY: 150,
        pointerType: 'mouse',
      });
      expect(zooms()).toHaveLength(1);
      await fireEvent.scroll(box().querySelector('.mgrid')!);
      expect(zooms()).toHaveLength(0);
      expect(tile('c2').classList).not.toContain('hovered');
    });

    it('places the zoomed card again as the view changes, and lets it go once it leaves', async () => {
      const { rerender } = await renderTable(makeView({ private: SEARCH }));
      layOutTiles();
      await fireEvent.pointerEnter(tile('c2'), {
        clientX: 200,
        clientY: 150,
        pointerType: 'mouse',
      });

      // Another player draws the first card: the zoomed one takes its place, and stays zoomed.
      await rerender(makeView({ private: { ...SEARCH, cards: ['c2', 'c3'] } }));
      expect(zooms()).toHaveLength(1);
      expect(zooms()[0]!.style.translate).toBe('0px 100px');

      await rerender(makeView({ private: { ...SEARCH, cards: ['c3'] } }));
      expect(zooms()).toHaveLength(0);
    });

    it('draws the newly zoomed card over the one shrinking back, whatever their order', async () => {
      holdTransitions();
      await renderTable(makeView({ private: SEARCH }));
      layOutTiles();

      // From the last tile to the one before it: the card going comes after in the grid.
      await fireEvent.pointerEnter(tile('c3'), {
        clientX: 350,
        clientY: 150,
        pointerType: 'mouse',
      });
      await fireEvent.pointerLeave(tile('c3'));
      await fireEvent.pointerEnter(tile('c2'), {
        clientX: 200,
        clientY: 150,
        pointerType: 'mouse',
      });

      const coming = zooms().find((zoomed) => !zoomed.classList.contains('leaving'));
      const going = zooms().find((zoomed) => zoomed.classList.contains('leaving'));
      expect(coming?.querySelector('img')?.getAttribute('alt')).toBe('Swinging Web Kick');
      expect(going?.querySelector('img')?.getAttribute('alt')).toBe('Backflip');
      // The card going lies under the one coming, and shrinks back to its tile's size.
      const zIndex = (rule: string) => Number(/z-index: (\d+);/.exec(rule)?.[1]);
      expect(zIndex(boxRule('.tile-zoom:global(.leaving)'))).toBeLessThan(
        zIndex(boxRule('.tile-zoom')),
      );
      expect(boxRule('.tile-zoom:global(.leaving)')).toContain('scale: 1;');
    });

    it('rests the box at once on a wheel over the grid, until the pointer moves', async () => {
      holdTransitions();
      await renderTable(makeView({ private: SEARCH }));
      layOutTiles();
      const grid = box().querySelector<HTMLElement>('.mgrid')!;

      await fireEvent.pointerEnter(tile('c2'), {
        clientX: 200,
        clientY: 150,
        pointerType: 'mouse',
      });
      expect(zooms()).toHaveLength(1);
      await fireEvent.wheel(grid, { clientX: 200, clientY: 150, deltaY: 120 });
      // No ring, and no zoomed card left shrinking where its tile no longer lies.
      expect(tile('c2').classList).not.toContain('hovered');
      expect(zooms()).toHaveLength(0);

      // The browser's own hover update after the scroll, at the pointer's resting place.
      await fireEvent.pointerEnter(tile('c2'), {
        clientX: 200,
        clientY: 150,
        pointerType: 'mouse',
      });
      expect(tile('c2').classList).not.toContain('hovered');
      expect(zooms()).toHaveLength(0);

      // A real move over the tile, which the pointer never left: no enter, the move hovers it.
      await fireEvent.pointerMove(tile('c2'), { clientX: 203, clientY: 150, pointerType: 'mouse' });
      expect(tile('c2').classList).toContain('hovered');
      expect(zooms()).toHaveLength(1);
    });

    it('rests the box at once as the grid scrolls, ignoring an enter where the pointer rests', async () => {
      holdTransitions();
      await renderTable(makeView({ private: SEARCH }));
      layOutTiles();

      await fireEvent.pointerMove(window, { clientX: 200, clientY: 150 });
      await fireEvent.pointerEnter(tile('c2'), {
        clientX: 200,
        clientY: 150,
        pointerType: 'mouse',
      });
      expect(zooms()).toHaveLength(1);
      await fireEvent.scroll(box().querySelector('.mgrid')!);
      expect(tile('c2').classList).not.toContain('hovered');
      expect(zooms()).toHaveLength(0);

      await fireEvent.pointerEnter(tile('c3'), {
        clientX: 200,
        clientY: 150,
        pointerType: 'mouse',
      });
      expect(tile('c3').classList).not.toContain('hovered');
      expect(zooms()).toHaveLength(0);
    });

    it('shrinks a card back as the pointer leaves its tile', async () => {
      holdTransitions();
      await renderTable(makeView({ private: SEARCH }));
      layOutTiles();

      await fireEvent.pointerEnter(tile('c2'), {
        clientX: 200,
        clientY: 150,
        pointerType: 'mouse',
      });
      await fireEvent.pointerLeave(tile('c2'));
      expect(zooms()).toHaveLength(1);
      expect(zooms()[0]!.classList).toContain('leaving');
    });

    it('takes no hover on a tile the grid cuts, until it shows in full', async () => {
      await renderTable(makeView({ private: SEARCH }));
      // The grid shows from 120 px down: the cards, from 100 px down, are cut at their top.
      layOutTiles(new DOMRect(0, 120, 1000, 400));

      await fireEvent.pointerEnter(tile('c2'), {
        clientX: 200,
        clientY: 150,
        pointerType: 'mouse',
      });
      expect(tile('c2').classList).not.toContain('hovered');
      expect(zooms()).toHaveLength(0);
      // Cut, it still opens its menu.
      await clickTile('c2', 200, 150);
      expect(contextMenu()).not.toBeNull();
      await fireEvent.keyDown(contextMenu()!, { key: 'Escape' });
      expect(contextMenu()).toBeNull();

      // Scrolled into full view under the resting pointer: the next move hovers it.
      layOutTiles(new DOMRect(0, 90, 1000, 400));
      await fireEvent.pointerMove(tile('c2'), { clientX: 201, clientY: 150, pointerType: 'mouse' });
      expect(tile('c2').classList).toContain('hovered');
      expect(zooms()).toHaveLength(1);
    });

    it('fades the ring of a card going as it shrinks back, at once under reduced motion', () => {
      // Its classes stay as they were: the ring, hover or stage face, fades by its opacity.
      const leaving = boxRule(
        '.tile-zoom:global(.leaving) > .shade,\n  .tile-zoom:global(.leaving) .img::before',
      );
      expect(leaving).toContain('opacity: 0;');
      // Over the shrink's 0.18 s, the ring's own changes kept as on the tile.
      const ring = boxRule('.tile-zoom .img::before');
      expect(ring).toMatch(/transition:\s*box-shadow 0\.12s,\s*opacity 0\.18s;/);
      expect(ring).not.toMatch(/filter/);
      // The zoomed card's reduced-motion rule closes the style block.
      const reduced = boxSource.slice(
        boxSource.lastIndexOf('@media (prefers-reduced-motion: reduce)'),
      );
      expect(reduced).toMatch(/\.tile-zoom \.img::before \{\s*transition: none;/);
    });

    it('pops on scale alone, takes no pointer and casts its shadow from a shade', () => {
      const rule = boxRule('.tile-zoom');
      expect(rule).toContain('pointer-events: none;');
      expect(rule).toContain('scale: var(--zoom-scale);');
      // The hand's pop timing, from the tile's size.
      expect(rule).toContain('transition: scale 0.18s cubic-bezier(0.2, 0.8, 0.2, 1);');
      expect(boxSource).toMatch(/@starting-style \{\n {4}\.tile-zoom \{\n {6}scale: 1;/);
      expect(rule).toContain('--shade-shadow: var(--held-card-shadow);');
      // Over the grid, under the reorder ghost (z-index 6).
      expect(rule).toContain('z-index: 4;');
      expect(boxRule('.tile-ghost')).toContain('z-index: 6;');
      for (const zoomRule of [rule, boxRule('.tile-zoom:global(.leaving)')]) {
        expect(zoomRule).not.toMatch(/filter/);
      }
    });
  });

  it('rings a pressed tile as a hovered one, but a disabled stage or a tile being moved', () => {
    // A tap's feedback, with no hover on a touch screen: the hover's ring, a shadow (no filter on a card).
    // The hovered tile's zoomed card is ringed as its tile.
    const ring =
      /\n {2}\.tile\.hovered \.img::before,\n {2}\.tile-zoom\.hovered \.img::before,\n {2}([^{]*) \{([^}]*)\}/.exec(
        boxSource,
      );
    expect(ring?.[1]).toBe('.tile:not(.lifting) .img:active:not(:disabled)::before');
    expect(ring?.[2]).toContain('box-shadow:');
  });

  it("opens a tile's menu at the pointer on a click, headed with its pile and place", async () => {
    await renderTable(makeView({ private: SEARCH }));
    await clickTile('c3', 140, 210);

    const menu = screen.getByRole('menu', { name: 'Backflip, Your deck · #3' });
    expect(menu).toBe(contextMenu());
    // Inside the box's dialog, so that it shows over it.
    expect(box().contains(menu)).toBe(true);
    expect(menu.style.left).toBe('140px');
    expect(menu.style.top).toBe('210px');
    // The pile as the box title names it and the place, in the owner's colour, over the card's name.
    const title = menu.querySelector<HTMLElement>('.title')!;
    expect(title.querySelector('.eyebrow')?.textContent).toBe('Your deck · #3');
    expect(title.querySelector('.name')?.textContent).toBe('Backflip');
    expect(title.style.getPropertyValue('--owner')).toBe('var(--p1)');
    // What takes the card, then what sends it away; Play is the default.
    expect(menuLabels()).toEqual(['Draw', 'Play', 'Discard', 'Put at the bottom of the deck']);
    expect(menu.querySelectorAll('.msep')).toHaveLength(1);
    expect(menuItem('Play').classList).toContain('default');
    expect(menuItem('Draw').classList).not.toContain('default');
    // The tile stays ringed while its menu is open.
    expect(tile('c3').classList).toContain('hovered');
  });

  it("heads an out-of-play tile's menu with its pile only, in the villain's colour", async () => {
    await renderTable();
    await fireEvent.click(chip(-1, 'Victory display (1)'));
    await clickTile('q1');

    const title = contextMenu()!.querySelector<HTMLElement>('.title')!;
    expect(title.querySelector('.eyebrow')?.textContent).toBe('Victory display');
    expect(title.querySelector('.name')?.textContent).toBe('Hard to Keep Down');
    expect(title.style.getPropertyValue('--owner')).toBe('var(--villain)');
  });

  it("opens a tile's menu on a right click too, never the browser's", async () => {
    await renderTable(makeView({ private: SEARCH }));
    const image = tile('c1').querySelector<HTMLElement>('.img') as HTMLElement;

    await fireEvent.pointerDown(image, { button: 2 });
    const event = createEvent.contextMenu(image, { clientX: 50, clientY: 60 });
    await fireEvent(image, event);
    expect(event.defaultPrevented).toBe(true);
    expect(screen.getByRole('menu', { name: 'Web-Shooter, Your deck · #1' })).toBeTruthy();
  });

  it('opens nothing, nor the native menu, on the contextmenu a long touch fires on a tile', async () => {
    await renderTable(makeView({ private: SEARCH }));
    const image = tile('c1').querySelector<HTMLElement>('.img') as HTMLElement;

    // The press that began it was a touch.
    await fireEvent.pointerDown(image, {
      button: 0,
      clientX: 50,
      clientY: 60,
      pointerType: 'touch',
    });
    const afterTouch = createEvent.contextMenu(image, { clientX: 50, clientY: 60 });
    await fireEvent(image, afterTouch);
    await fireEvent.pointerUp(image, { button: 0, clientX: 50, clientY: 60, pointerType: 'touch' });
    expect(afterTouch.defaultPrevented).toBe(true);
    expect(contextMenu()).toBeNull();

    // The event says it itself, as Chrome's does.
    await fireEvent.pointerDown(image, { button: 2, clientX: 50, clientY: 60 });
    const touch = new PointerEvent('contextmenu', {
      bubbles: true,
      cancelable: true,
      clientX: 50,
      clientY: 60,
      pointerType: 'touch',
    });
    await fireEvent(image, touch);
    expect(touch.defaultPrevented).toBe(true);
    expect(contextMenu()).toBeNull();

    // A mouse right click still opens it.
    await fireEvent.pointerDown(image, {
      button: 2,
      clientX: 50,
      clientY: 60,
      pointerType: 'mouse',
    });
    const rightClick = createEvent.contextMenu(image, { clientX: 50, clientY: 60 });
    await fireEvent(image, rightClick);
    expect(rightClick.defaultPrevented).toBe(true);
    expect(screen.getByRole('menu', { name: 'Web-Shooter, Your deck · #1' })).toBe(contextMenu());
  });

  it('opens nothing on the click iOS fires after a long touch press on a tile; a short tap opens it', async () => {
    await renderTable(makeView({ private: SEARCH }));
    const image = tile('c1').querySelector<HTMLElement>('.img') as HTMLElement;
    // A press held that long, in ms: the events' time stamps (jsdom's Date.now) say how long.
    const touchFor = async (ms: number): Promise<void> => {
      const now = vi.spyOn(Date, 'now').mockReturnValue(10_000);
      const touch = { button: 0, clientX: 50, clientY: 60, pointerType: 'touch' };
      await fireEvent.pointerDown(image, touch);
      now.mockReturnValue(10_000 + ms);
      await fireEvent.pointerUp(image, touch);
      await fireEvent.click(image, { clientX: 50, clientY: 60 });
      now.mockRestore();
    };

    await touchFor(LONG_PRESS_MS + 100);
    expect(contextMenu()).toBeNull();

    await touchFor(200);
    expect(screen.getByRole('menu', { name: 'Web-Shooter, Your deck · #1' })).toBe(contextMenu());
  });

  it('a second click on the tile closes its menu; a click on another tile opens that one', async () => {
    await renderTable(makeView({ private: SEARCH }));
    await clickTile('c1');
    expect(contextMenu()).not.toBeNull();

    await clickTile('c1');
    expect(contextMenu()).toBeNull();

    await clickTile('c1');
    await clickTile('c2');
    expect(screen.getByRole('menu', { name: 'Swinging Web Kick, Your deck · #2' })).toBe(
      contextMenu(),
    );
  });

  it('plays a card to the first free slot from its menu, then closes it', async () => {
    const { session } = await renderTable(makeView({ private: SEARCH }));
    await clickTile('c1');

    await fireEvent.click(menuItem('Play'));
    expect(session.act).toHaveBeenCalledExactlyOnceWith(
      {
        kind: 'play',
        card: 'c1',
        // The first free slot of Alex's row from its deck (keys.ts): the deck at 600 ends at 712, and
        // the first player token at 860 ends at 944, 40 before 990 once taken up to the grid.
        x: 990,
        y: 0,
        // Played explicitly, the deck's card lands face up.
        faceUp: true,
      },
      0,
    );
    expect(contextMenu()).toBeNull();
    // The box stays open.
    expect(box()).toBeTruthy();
  });

  it('draws, discards or puts a card at the bottom of the deck from its menu', async () => {
    const { session, rerender } = await renderTable(makeView({ private: SEARCH }));

    await clickTile('c1');
    await fireEvent.click(menuItem('Draw'));
    expect(session.act).toHaveBeenLastCalledWith({ kind: 'toHand', card: 'c1' }, 0);

    await clickTile('c2');
    await fireEvent.click(menuItem('Discard'));
    expect(session.act).toHaveBeenLastCalledWith({ kind: 'discard', card: 'c2' }, 0);

    await clickTile('c3');
    await fireEvent.click(menuItem('Put at the bottom of the deck'));
    expect(session.act).toHaveBeenLastCalledWith(
      { kind: 'toDeck', card: 'c3', where: 'bottom' },
      0,
    );
    // Its tile stays until the server answers, which may refuse the action. The server gives the
    // card a new id under the deck, which the box does not list.
    expect(tileNames()).toContain('Backflip');
    await rerender(makeView({ private: { ...SEARCH, cards: ['c1', 'c2'] } }));
    expect(tileNames()).toEqual(['Web-Shooter', 'Swinging Web Kick']);
  });

  it('shuffles an out-of-play card into its deck from its menu', async () => {
    const { session } = await renderTable();
    await fireEvent.click(chip(-1, 'Victory display (1)'));
    await clickTile('q1');

    expect(menuLabels()).toEqual([
      'Play',
      'Discard',
      'Put at the bottom of the deck',
      'Shuffle into deck',
    ]);
    await fireEvent.click(menuItem('Shuffle into deck'));
    expect(session.act).toHaveBeenCalledExactlyOnceWith(
      { kind: 'toDeck', card: 'q1', where: 'shuffle' },
      0,
    );
  });

  it('closes the tile menu with Escape first, then the box', async () => {
    const { session } = await renderTable(makeView({ private: SEARCH }));
    await clickTile('c1');
    const menu = contextMenu()!;
    expect(document.activeElement).toBe(menu);

    await fireEvent.keyDown(menu, { key: 'Escape' });
    expect(contextMenu()).toBeNull();
    expect(box()).toBeTruthy();
    expect(session.act).not.toHaveBeenCalled();

    await fireEvent.keyDown(window, { key: 'Escape' });
    expect(screen.queryByRole('dialog')).toBeNull();
    expect(session.act).toHaveBeenCalledExactlyOnceWith({ kind: 'closeView' }, 0);
  });

  it('takes the focus into the tile menu only once it shows: a hidden menu cannot have it', async () => {
    // Browsers refuse the focus to an element under visibility: hidden, as the menu is until placed.
    const focusedWhilePlaced: boolean[] = [];
    const focus = HTMLElement.prototype.focus;
    vi.spyOn(HTMLElement.prototype, 'focus').mockImplementation(function (
      this: HTMLElement,
      options?: FocusOptions,
    ) {
      if (this.classList.contains('table-menu')) {
        focusedWhilePlaced.push(this.classList.contains('placed'));
      }
      focus.call(this, options);
    });
    await renderTable(makeView({ private: SEARCH }));
    await clickTile('c1');

    await waitFor(() => expect(document.activeElement).toBe(contextMenu()));
    expect(focusedWhilePlaced).toEqual([true]);
  });

  it('closes the tile menu with Escape first wherever the focus is, then the box', async () => {
    const { session } = await renderTable(makeView({ private: SEARCH }));
    await clickTile('c1');
    // The focus left in the box itself, as a press on a tile leaves it there.
    box().focus();

    // A real key: dispatched on the focused element, bubbling up to the window.
    const escape = () =>
      document.activeElement!.dispatchEvent(
        new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true }),
      );
    escape();
    await tick();
    expect(contextMenu()).toBeNull();
    expect(box()).toBeTruthy();
    expect(tileNames()).toHaveLength(3);
    expect(session.act).not.toHaveBeenCalled();

    escape();
    await tick();
    expect(screen.queryByRole('dialog')).toBeNull();
    expect(session.act).toHaveBeenCalledExactlyOnceWith({ kind: 'closeView' }, 0);
  });

  it('opens no menu with the click that ends a reorder of the top cards', async () => {
    const { session } = await renderTable(makeView({ private: LOOK }));
    layOutTiles();

    // Web-Shooter is dragged to the end, then back over its own slot, and let go there.
    const image = tile('c1').querySelector<HTMLElement>('.img') as HTMLElement;
    await fireEvent.pointerDown(image, { clientX: 60, clientY: 150, button: 0 });
    await fireEvent.pointerMove(window, { clientX: 400, clientY: 150, buttons: 1 });
    await fireEvent.pointerUp(window, { clientX: 400, clientY: 150 });
    await fireEvent.click(tile('c1').querySelector<HTMLElement>('.img') as HTMLElement);
    expect(session.act).toHaveBeenCalledOnce();
    expect(contextMenu()).toBeNull();

    // A plain click on a tile of the box opens its menu.
    await clickTile('c2', 160, 150);
    expect(contextMenu()).not.toBeNull();
  });

  it("shuffles the scenario's set-aside cards into the encounter deck from their box", async () => {
    const view = makeView();
    view.table!.piles.push(
      pile('saside', { kind: 'aside', count: 1, cards: ['q1'] }),
      pile('aside:p1', { kind: 'aside', owner: 1, count: 1, cards: ['q1'] }),
    );
    const { session } = await renderTable(view);
    await fireEvent.click(chip(-1, 'Set-aside cards (1)'));

    // Close stays the main button of an out-of-play pile box; the shuffle in is a secondary one.
    const close = within(box()).getByRole('button', { name: 'Close' });
    expect(close.classList.contains('btn-primary')).toBe(true);
    const shuffleIn = within(box()).getByRole('button', {
      name: 'Shuffle into the encounter deck',
    });
    expect(shuffleIn.classList.contains('btn-primary')).toBe(false);
    await fireEvent.click(shuffleIn);
    expect(session.act).toHaveBeenCalledExactlyOnceWith({ kind: 'shuffleIn', pile: 'saside' }, 0);
    expect(screen.queryByRole('dialog')).toBeNull();
  });

  /** The view with a modular set set aside whole (The Hood, Mojo). */
  function withModularSet(): View {
    const view = makeView();
    view.table!.piles.push(
      pile('saside:beasty_boys', {
        kind: 'aside',
        label: 'Beasty Boys',
        count: 1,
        cards: ['q1'],
      }),
    );
    return view;
  }

  it('shuffles a set-aside modular set on top of the encounter deck from its box', async () => {
    const { session } = await renderTable(withModularSet());
    await fireEvent.click(chip(-1, 'Set-aside Beasty Boys cards (1)'));

    expect(
      within(box()).getByRole('button', { name: 'Shuffle into the encounter deck' }),
    ).toBeTruthy();
    const onTop = within(box()).getByRole('button', {
      name: 'Shuffle on top of the encounter deck',
    });
    expect(onTop.classList.contains('btn-primary')).toBe(false);
    await fireEvent.click(onTop);
    expect(session.act).toHaveBeenCalledExactlyOnceWith(
      { kind: 'shuffleIn', pile: 'saside:beasty_boys', where: 'top' },
      0,
    );
    expect(screen.queryByRole('dialog')).toBeNull();
  });

  it("offers the shuffle on top for a modular set's pile only, and not to a spectator", async () => {
    const view = withModularSet();
    view.table!.piles.push(
      pile('saside', { kind: 'aside', count: 1, cards: ['q1'] }),
      pile('aside:p0', { kind: 'aside', owner: 0, count: 1, cards: ['q1'] }),
    );
    const player = await renderTable(view);
    for (const owner of [-1, 0]) {
      await fireEvent.click(chip(owner, 'Set-aside cards (1)'));
      expect(within(box()).getByRole('button', { name: /^Shuffle into/ })).toBeTruthy();
      expect(within(box()).queryByRole('button', { name: /^Shuffle on top/ })).toBeNull();
      await fireEvent.click(within(box()).getByRole('button', { name: 'Close' }));
    }
    player.unmount();

    await renderTable(asSpectator(view));
    await fireEvent.click(chip(-1, 'Set-aside Beasty Boys cards (1)'));
    expect(within(box()).queryByRole('button', { name: /^Shuffle/ })).toBeNull();
  });

  it("offers no shuffle in for another player's set-aside cards, nor to a spectator", async () => {
    const view = makeView();
    view.table!.piles.push(
      pile('deck:p1', { owner: 1, x: 800 }),
      pile('aside:p1', { kind: 'aside', owner: 1, count: 1, cards: ['q1'] }),
      pile('saside', { kind: 'aside', count: 1, cards: ['q1'] }),
    );
    const player = await renderTable(view);
    await fireEvent.click(chip(1, 'Set-aside cards (1)'));
    expect(within(box()).queryByRole('button', { name: /^Shuffle into/ })).toBeNull();
    player.unmount();

    await renderTable(asSpectator(view));
    await fireEvent.click(chip(-1, 'Set-aside cards (1)'));
    expect(within(box()).queryByRole('button', { name: /^Shuffle into/ })).toBeNull();
  });

  it('browse lists a public pile without the server', async () => {
    const { session } = await renderTable();
    // The victory display is not drawn on the table: a chip on the villain's frame opens it.
    expect(document.querySelector('.surface [data-id="vic"]')).toBeNull();
    await fireEvent.click(chip(-1, 'Victory display (1)'));

    expect(screen.getByRole('dialog', { name: 'Victory display, 1 card' })).toBeTruthy();
    expect(box().querySelector('.mhead .count-pill')?.textContent).toBe('1');
    expect(tileNames()).toEqual(['Hard to Keep Down']);
    // Close is the main button of an out-of-play pile box.
    const close = within(box()).getByRole('button', { name: 'Close' });
    expect(close.classList.contains('btn-primary')).toBe(true);
    await fireEvent.click(close);
    expect(session.act).not.toHaveBeenCalled();
    expect(screen.queryByRole('dialog')).toBeNull();
  });

  it('gives the focus back to a clicked chip without a focus ring', async () => {
    await renderTable();
    const victory = chip(-1, 'Victory display (1)');
    const focus = vi.spyOn(victory, 'focus');

    // A mouse press focuses the button it clicks; jsdom does not.
    await fireEvent.pointerDown(victory);
    victory.focus();
    await fireEvent.click(victory, { detail: 1 });
    expect(document.activeElement).not.toBe(victory);
    await fireEvent.click(within(box()).getByRole('button', { name: 'Close' }));

    expect(document.activeElement).toBe(victory);
    expect(focus).toHaveBeenLastCalledWith({ focusVisible: false });
  });

  it('gives the focus back to a chip pressed from the keyboard, ring and all', async () => {
    await renderTable();
    const victory = chip(-1, 'Victory display (1)');
    victory.focus();
    const focus = vi.spyOn(victory, 'focus');

    // Enter on a button clicks it.
    await fireEvent.keyDown(victory, { key: 'Enter' });
    await fireEvent.click(victory, { detail: 0 });
    expect(document.activeElement).not.toBe(victory);
    await fireEvent.keyDown(window, { key: 'Escape' });

    expect(screen.queryByRole('dialog')).toBeNull();
    expect(document.activeElement).toBe(victory);
    expect(focus).toHaveBeenLastCalledWith();
  });

  it('out-of-play piles list their cards by card number, with no place badge', async () => {
    const view = withLooseCards(makeView());
    view.table!.piles = view.table!.piles.map((p) =>
      p.id === 'vic' ? { ...p, count: 3, cards: LOOSE } : p,
    );
    view.table!.piles.push(pile('saside', { kind: 'aside', count: 3, cards: LOOSE }));
    await renderTable(view);

    for (const name of ['Victory display (3)', 'Set-aside cards (3)']) {
      await fireEvent.click(chip(-1, name));
      expect(tileNames()).toEqual(['Web-Shooter', 'Swinging Web Kick', 'Hard to Keep Down']);
      expect(tileBadges()).toEqual([]);
      await fireEvent.click(within(box()).getByRole('button', { name: 'Close' }));
    }
  });

  it('a browsed discard pile lists its cards top first, with their place', async () => {
    const view = withLooseCards(makeView());
    view.table!.piles.push(
      pile('disc:p0', { kind: 'discard', owner: 0, x: 650, count: 3, cards: LOOSE }),
    );
    // Players search a discard pile through the server; spectators browse it.
    await renderTable(asSpectator(view));

    await clickPlaced('disc:p0');
    await fireEvent.click(menuItem('Browse…'));
    expect(tileNames()).toEqual(['Web-Shooter', 'Hard to Keep Down', 'Swinging Web Kick']);
    expect(tileBadges()).toEqual(['#1', '#2', '#3']);
    const close = within(box()).getByRole('button', { name: 'Close' });
    expect(close.classList.contains('btn-primary')).toBe(true);
  });

  it('stage box lists its cards by card number, each face A before B', async () => {
    const view = makeView();
    view.table!.cards.push(
      card('s2', { code: '01098', owner: -1, back: 'encounter', zone: 'stage' }),
    );
    view.table!.stages = [
      { key: 'villain', label: 'Villain', current: 'v', cards: ['v2', 'v'] },
      { key: 'main', label: 'Main scheme', current: 's', cards: ['s2', 's'] },
    ];
    await renderTable(view);

    await clickPlaced('v');
    await fireEvent.click(menuItem('Change card…'));
    expect(tileNames()).toEqual(['Rhino (stage I)', 'Rhino (stage II)']);
    await fireEvent.click(within(box()).getByRole('button', { name: 'Close' }));

    await clickPlaced('s');
    await fireEvent.click(menuItem('Change card…'));
    expect(tileNames()).toEqual([
      'The Break-In! (1A)',
      'The Break-In! (1B)',
      'Crime Wave (2A)',
      'Crime Wave (2B)',
    ]);
  });

  it('shuffled stage box keeps the order setup drew, each face A before B', async () => {
    const view = makeView();
    view.table!.cards.push(
      card('s2', { code: '01098', owner: -1, back: 'encounter', zone: 'stage' }),
    );
    view.table!.stages = [
      { key: 'villain', label: 'Villain', current: 'v', cards: ['v', 'v2'] },
      { key: 'main', label: 'Main scheme', current: 's', cards: ['s2', 's'], shuffled: true },
    ];
    await renderTable(view);

    await clickPlaced('s');
    await fireEvent.click(menuItem('Change card…'));
    // Out of card number order, to tell the stage's order from the sort.
    expect(tileNames()).toEqual([
      'Crime Wave (2A)',
      'Crime Wave (2B)',
      'The Break-In! (1A)',
      'The Break-In! (1B)',
    ]);
  });

  it('an empty encounter deck has no menu: its frame still opens the victory display', async () => {
    const view = makeView();
    view.table!.piles = view.table!.piles.map((p) => (p.id === 'enc' ? { ...p, count: 0 } : p));
    await renderTable(view);

    await clickPlaced('enc');
    expect(contextMenu()).toBeNull();
    await fireEvent.click(chip(-1, 'Victory display (1)'));
    expect(screen.getByRole('dialog', { name: 'Victory display, 1 card' })).toBeTruthy();
  });

  it('spectator cannot open look', async () => {
    const { session } = await renderTable(asSpectator(makeView()));

    await fireEvent.pointerEnter(placed('deck:p0'));
    await clickPlaced('deck:p0');
    expect(contextMenu()).toBeNull();
    await fireEvent.keyDown(window, { key: 'l' });
    await fireEvent.keyDown(window, { key: 'k' });
    expect(screen.queryByRole('dialog')).toBeNull();

    // The encounter deck has no menu; the villain's frame opens the victory display, read-only:
    // no tile actions.
    await clickPlaced('enc');
    expect(contextMenu()).toBeNull();
    await fireEvent.click(chip(-1, 'Victory display (1)'));
    await clickTile('q1');
    expect(contextMenu()).toBeNull();
    await fireEvent.click(within(box()).getByRole('button', { name: 'Close' }));
    expect(session.act).not.toHaveBeenCalled();
  });

  it('spectator gets no stage button on the villain nor the main scheme', async () => {
    await renderTable(asSpectator(makeView()));

    await clickPlaced('v');
    expect(contextMenu()).toBeNull();
    await clickPlaced('s');
    expect(contextMenu()).toBeNull();
    expect(screen.queryByRole('dialog')).toBeNull();
  });
});

/** The declarations of a rule of the box's stylesheet. */
function boxRule(selector: string): string {
  return cssRule(boxSource, selector);
}

describe('CardBox in dock mode', () => {
  /** The box of a pile of the fixture's view, on its own, in dock mode or not. */
  function renderBox(pileId: string, mode: 'search' | 'browse', dock: boolean, view = makeView()) {
    const shown = view.table!.piles.find((candidate) => candidate.id === pileId)!;
    const faces = (code: string | undefined) => (code ? (infoOf(code)?.card.faces ?? []) : []);
    render(CardBox, {
      props: {
        box: { kind: 'pile', pile: shown, mode, cards: shown.cards ?? DECK_TOP },
        view,
        facesOf: (shownCard: TableCard) => faces(shownCard.code),
        englishName: () => undefined,
        sizeOf: () => 'std',
        readOnly: false,
        selected: 0,
        act: () => 1,
        lastError: null,
        onclose: () => {},
        tileWidth: 185,
      },
      context: new Map([[DOCK_MODE_KEY, { current: dock }]]),
    });
    return box();
  }

  it('fills the screen, within its safe areas', () => {
    const dialog = renderBox('deck:p0', 'search', true, makeView({ private: SEARCH }));

    expect(dialog.classList).toContain('fill');
    // No width of its own: the screen's.
    expect(dialog.style.width).toBe('');
  });

  it('keeps its size of a box outside dock mode', () => {
    const dialog = renderBox('deck:p0', 'search', false, makeView({ private: SEARCH }));

    expect(dialog.classList).not.toContain('fill');
    // Five columns of the 185 px card, capped at 180 px, in jsdom's 1024 px window.
    expect(dialog.style.width).toBe('min(990px, 100%)');
  });

  it("widens by the grid's scrollbar gutter, measured again as the window resizes", async () => {
    let gutter = 15;
    vi.spyOn(HTMLElement.prototype, 'offsetWidth', 'get').mockImplementation(function (
      this: HTMLElement,
    ) {
      // jsdom's clientWidth is 0: the grid's offsetWidth is its gutter.
      return this.classList.contains('mgrid') ? gutter : 0;
    });
    const dialog = renderBox('deck:p0', 'search', false, makeView({ private: SEARCH }));
    await tick();
    // 15 px less room inside the grid, 943 px: four columns of 180 px, short of five (956 px).
    const fourColumns = 4 * 180 + 3 * 14 + 2 * 16 + 2;
    expect(dialog.style.width).toBe(`min(${fourColumns + 15}px, 100%)`);

    // A page zoom changes both the window's width in CSS px and the scrollbar's.
    gutter = 16;
    vi.stubGlobal('innerWidth', 1000);
    window.dispatchEvent(new Event('resize'));
    await tick();
    expect(dialog.style.width).toBe(`min(${fourColumns + 16}px, 100%)`);
  });

  /** Lays the grid out as the stylesheet says: it has room for its tiles inside its padding. */
  function layOutGrid() {
    vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockImplementation(function (
      this: HTMLElement,
    ) {
      return this.classList.contains('mgrid') ? 800 : 0;
    });
    const laidOut: Record<string | symbol, string> = {
      columnGap: '14px',
      paddingTop: '14px',
      paddingBottom: '14px',
      paddingLeft: '16px',
      paddingRight: '16px',
    };
    const getComputedStyle = window.getComputedStyle.bind(window);
    vi.spyOn(window, 'getComputedStyle').mockImplementation((element, pseudo) => {
      const style = getComputedStyle(element, pseudo);
      if (!element.classList.contains('mgrid')) {
        return style;
      }
      return new Proxy(style, {
        get(target, name) {
          const value: unknown = laidOut[name] ?? Reflect.get(target, name, target);
          return typeof value === 'function' ? value.bind(target) : value;
        },
      });
    });
  }

  // Five 180 px columns in jsdom's 1024 px window: rows of 5:7 tiles, their gaps and padding.
  const TWO_ROWS = `${2 * 180 * 1.4 + 14 + 2 * 14}px`;
  const THREE_ROWS = `${3 * 180 * 1.4 + 2 * 14 + 2 * 14}px`;

  it('opens its grid two rows high on a short window, which the box shrinks to the room left', async () => {
    vi.stubGlobal('innerHeight', 300);
    layOutGrid();
    const dialog = renderBox('deck:p0', 'search', false, makeView({ private: SEARCH }));
    await tick();

    const grid = dialog.querySelector<HTMLElement>('.mgrid')!;
    expect(grid.style.height).toBe(TWO_ROWS);
    // The box's column, 88vh at most, shrinks the scrolling grid to the room its header and footer leave.
    expect(boxRule('.mgrid')).toMatch(/overflow-y: auto;/);
  });

  it('opens its grid three rows high on a window tall enough for them', async () => {
    vi.stubGlobal('innerHeight', 1100);
    layOutGrid();
    const dialog = renderBox('deck:p0', 'search', false, makeView({ private: SEARCH }));
    await tick();

    // Whatever the box holds: the search shows three cards, less than one row.
    const grid = dialog.querySelector<HTMLElement>('.mgrid')!;
    expect(grid.style.height).toBe(THREE_ROWS);
  });

  it("drops to two rows as the window's height alone shrinks", async () => {
    vi.stubGlobal('innerHeight', 1100);
    layOutGrid();
    const dialog = renderBox('deck:p0', 'search', false, makeView({ private: SEARCH }));
    await tick();
    const grid = dialog.querySelector<HTMLElement>('.mgrid')!;
    expect(grid.style.height).toBe(THREE_ROWS);

    vi.stubGlobal('innerHeight', 900);
    window.dispatchEvent(new Event('resize'));
    await tick();
    expect(grid.style.height).toBe(TWO_ROWS);
  });

  it('heads the box with one line: the title cut short, then the filter', () => {
    const dialog = renderBox('deck:p0', 'search', true, makeView({ private: SEARCH }));

    expect(dialog.querySelector('.mhead')?.classList).toContain('dock');
    const head = boxRule('.mhead.dock');
    expect(head).toContain('flex-wrap: nowrap;');
    const title = boxRule('.mhead.dock b');
    expect(title).toContain('text-overflow: ellipsis;');
    expect(title).toContain('white-space: nowrap;');
    // The title is cut, never the count after it, centred on the title's line.
    const titled = boxRule('.mhead .title');
    expect(titled).toContain('align-items: center;');
    expect(titled).toContain('min-width: 0;');
    expect(boxRule('.mhead .count')).toContain('flex: none;');
    const filter = boxRule('.mhead.dock .filter');
    expect(filter).toContain('flex: 1 1 0;');
    expect(filter).toContain('height: 38px;');
  });

  it('fills the box with as many 104 px columns as fit', () => {
    const dialog = renderBox('deck:p0', 'search', true, makeView({ private: SEARCH }));

    expect(dialog.querySelector('.mgrid')?.classList).toContain('dock');
    const grid = boxRule('.mgrid.dock');
    expect(grid).toContain('--min-tile: 104px;');
    expect(grid).toContain('flex: 1;');
  });

  it('lines its footer buttons up on one row, Close on the right, short labels keeping their names', () => {
    const dialog = renderBox('deck:p0', 'search', true, makeView({ private: SEARCH }));

    const keep = within(dialog).getByRole('button', { name: 'Close without shuffling' });
    expect(keep.textContent?.trim()).toBe("Don't shuffle");
    const shuffle = within(dialog).getByRole('button', { name: 'Shuffle & close' });
    expect(shuffle.classList).toContain('btn-primary');
    // Close, the way out, is the last one: on the right.
    const buttons = [...dialog.querySelectorAll('.mfoot button')];
    expect(buttons.at(-1)).toBe(shuffle);
    expect(dialog.querySelector('.mfoot')?.classList).toContain('dock');
    expect(boxRule('.mfoot.dock')).toContain('flex-wrap: nowrap;');
    expect(boxRule('.mfoot.dock button')).toContain('height: 44px;');
  });

  it('shortens the shuffle in of a set-aside box, Close staying the main button', () => {
    const view = makeView();
    view.table!.piles.push(pile('saside', { kind: 'aside', count: 1, cards: ['q1'] }));
    const dialog = renderBox('saside', 'browse', true, view);

    const shuffleIn = within(dialog).getByRole('button', {
      name: 'Shuffle into the encounter deck',
    });
    expect(shuffleIn.textContent?.trim()).toBe('Shuffle in');
    const close = within(dialog).getByRole('button', { name: 'Close' });
    expect(close.classList).toContain('btn-primary');
    expect([...dialog.querySelectorAll('.mfoot button')].at(-1)).toBe(close);
  });

  it('lays out both shuffles of a modular set and Close, on two lines on a narrow screen', () => {
    const view = makeView();
    view.table!.piles.push(pile('saside:beasty_boys', { kind: 'aside', count: 1, cards: ['q1'] }));
    const dialog = renderBox('saside:beasty_boys', 'browse', true, view);

    const onTop = within(dialog).getByRole('button', {
      name: 'Shuffle on top of the encounter deck',
    });
    expect(onTop.textContent?.trim()).toBe('Shuffle on top');
    const buttons = [...dialog.querySelectorAll('.mfoot button')];
    expect(buttons.map((button) => button.textContent?.trim())).toEqual([
      'Shuffle in',
      'Shuffle on top',
      'Close',
    ]);
    // On a narrow screen, Close goes under the two shuffles, never alone beside a gap.
    expect(dialog.querySelector('.mfoot')?.classList).toContain('three');
    expect(cssRule(boxSource, '.mfoot.dock.three', 4)).toContain('flex-wrap: wrap;');
    expect(cssRule(boxSource, '.mfoot.dock.three button', 4)).toContain(
      'flex-basis: calc(50% - 4px);',
    );
    expect(cssRule(boxSource, '.mfoot.dock.three button:last-child', 4)).toContain(
      'flex-basis: 100%;',
    );
  });

  it('shares the footer out evenly: a lone Close the whole width, two buttons half each', () => {
    const dialog = renderBox('deck:p0', 'browse', true, makeView({ private: SEARCH }));

    expect(within(dialog).getAllByRole('button', { name: 'Close' })).toHaveLength(1);
    const button = boxRule('.mfoot.dock button');
    expect(button).toContain('flex: 1 1 0;');
    expect(button).toContain('white-space: nowrap;');
    expect(button).toContain('text-overflow: ellipsis;');
    expect(button).toContain('overflow: hidden;');
  });
});

describe('tileActions', () => {
  function actionsOf(id: string, pileId: string, view = makeView()): TileAction[] {
    const table = view.table;
    const found = table?.cards.find((c) => c.id === id);
    const from = table?.piles.find((p) => p.id === pileId);
    if (!found || !from) {
      throw new Error(`no ${id} in ${pileId}`);
    }
    return tileActions(found, from, { view, selected: 0, sizeOf: () => 'std' });
  }

  it('an out-of-play encounter card goes back to the encounter deck', () => {
    const actions = actionsOf('q1', 'vic');
    expect(actions.map((a) => a.id)).toEqual(['play', 'discard', 'bottom', 'shuffle']);
    expect(actions.find((a) => a.id === 'bottom')?.run()).toEqual({
      kind: 'toDeck',
      card: 'q1',
      where: 'bottom',
    });
    expect(actions.find((a) => a.id === 'shuffle')?.run()).toEqual({
      kind: 'toDeck',
      card: 'q1',
      where: 'shuffle',
    });
  });

  it('a card of the own deck can be drawn', () => {
    const actions = actionsOf('c1', 'deck:p0');
    expect(actions.map((a) => a.id)).toEqual(['draw', 'play', 'discard', 'bottom']);
    expect(actions[0]?.run()).toEqual({ kind: 'toHand', card: 'c1' });
    expect(actions.find((a) => a.id === 'discard')?.run()).toEqual({ kind: 'discard', card: 'c1' });
  });

  it('a discard pile offers Draw to its owner only', () => {
    const view = makeView();
    view.table?.piles.push(
      pile('disc:p0', { kind: 'discard', owner: 0, count: 1, cards: ['c1'] }),
      pile('disc:p1', { kind: 'discard', owner: 1, count: 1, cards: ['c1'] }),
    );
    expect(actionsOf('c1', 'disc:p0', view).map((a) => a.id)).toEqual(['draw', 'play', 'shuffle']);
    // The viewer's own card still shuffles into the viewer's deck.
    expect(actionsOf('c1', 'disc:p1', view).map((a) => a.id)).toEqual(['play', 'shuffle']);
  });

  it("another player's set-aside cards cannot be touched", () => {
    const view = makeView();
    view.table?.piles.push(pile('aside:p1', { kind: 'aside', owner: 1, count: 1, cards: ['c1'] }));
    expect(actionsOf('c1', 'aside:p1', view)).toEqual([]);
  });
});

describe('compareCardNumbers', () => {
  it('orders by code, then by id, with the cards without a code last', () => {
    const cards = [
      card('faceDown', { code: undefined }),
      card('b', { code: '01043b' }),
      card('later', { code: '01100' }),
      card('a2', { code: '01043a' }),
      card('a1', { code: '01043a' }),
      card('first', { code: '01020' }),
    ];
    expect(cards.sort(compareCardNumbers).map((c) => c.id)).toEqual([
      'first',
      'a1',
      'a2',
      'b',
      'later',
      'faceDown',
    ]);
  });
});

describe('pileTitle', () => {
  it('names piles from the viewer side', () => {
    const view = makeView();
    const label = (p: PileView) => pileTitle(p, view);
    expect(label(pile('deck:p0', { owner: 0 }))).toBe('Your deck');
    expect(label(pile('disc:p1', { kind: 'discard', owner: 1 }))).toBe("Sam's discard");
    expect(label(pile('aside:p0', { kind: 'aside', owner: 0 }))).toBe('Your set-aside cards');
    expect(label(pile('saside', { kind: 'aside' }))).toBe('Set-aside cards');
    expect(label(pile('enc', { kind: 'encounter' }))).toBe('Encounter deck');
    expect(label(pile('encd', { kind: 'encounterDiscard' }))).toBe('Encounter discard');
    expect(label(pile('vic', { kind: 'victory' }))).toBe('Victory display');
  });
});
