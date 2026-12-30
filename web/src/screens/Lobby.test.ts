import { fireEvent, render, screen, within } from '@testing-library/svelte';
import { tick } from 'svelte';
import Lobby from './Lobby.svelte';
import { cutShort } from '../lib/overflowTip.testing';
import { loadIndex } from '../lib/catalog';
import { MENU_EDGE } from '../lib/dropdown';
import { GameSession } from '../lib/session.svelte';
import { PHONE, mockScreen } from '../lib/screen.testing';
import { FakeWebSocket } from '../lib/socket.testing';
import type {
  DeckView,
  Index,
  LobbyConfig,
  PlayerView,
  UnsupportedCard,
  View,
  YouView,
} from '../lib/types';

vi.mock('../lib/catalog', async (importOriginal) => ({
  ...(await importOriginal<typeof import('../lib/catalog')>()),
  loadIndex: vi.fn(),
}));

const index: Index = {
  version: 1,
  packs: [
    { code: 'core', name: 'Core Set', file: 'core.json', position: 1 },
    { code: 'next_evol', name: 'NeXt Evolution', file: 'next_evol.json', position: 40 },
  ],
  scenarios: [
    {
      id: 'rhino',
      name: 'Rhino',
      pack: 'core',
      image: 'rhino.jpg',
      supported: true,
      recommended: ['bomb_scare'],
    },
    {
      id: 'klaw',
      name: 'Klaw',
      pack: 'core',
      image: 'klaw.jpg',
      supported: true,
      recommended: ['masters_of_evil'],
    },
    {
      id: 'wrecking_crew',
      name: 'Wrecking Crew',
      pack: 'core',
      image: 'wrecking_crew.jpg',
      supported: true,
      recommended: [],
    },
    {
      id: 'self_contained',
      name: 'Self Contained',
      pack: 'core',
      image: '',
      supported: true,
      recommended: ['bomb_scare'],
      selfContained: true,
    },
    {
      id: 'marauders',
      name: 'Marauders',
      pack: 'next_evol',
      image: '',
      supported: false,
      recommended: [],
    },
  ],
  sets: [
    { code: 'standard', name: 'Standard', pack: 'core', kind: 'standard' },
    { code: 'expert', name: 'Expert', pack: 'core', kind: 'expert' },
    { code: 'bomb_scare', name: 'Bomb Scare', pack: 'core', kind: 'modular' },
    { code: 'masters_of_evil', name: 'Masters of Evil', pack: 'core', kind: 'modular' },
  ],
};

const noScenario: LobbyConfig = {
  scenario: '',
  difficulty: 'standard',
  standard: '',
  expert: '',
  modulars: [],
};

const noDeck: DeckView = { ready: false, handCount: 0 };
const spiderMan: DeckView = {
  ready: true,
  hero: '01001a',
  heroName: 'Spider-Man',
  deckName: 'Friendly neighbourhood',
  handCount: 0,
};
const captainMarvel: DeckView = {
  ready: true,
  hero: '01010a',
  heroName: 'Captain Marvel',
  deckName: 'Higher, further, faster',
  handCount: 0,
};

const alex: PlayerView = {
  name: 'Alex',
  color: 0,
  host: true,
  ready: false,
  online: true,
  decks: [noDeck],
};
const sam: PlayerView = {
  name: 'Sam',
  color: 1,
  host: false,
  ready: false,
  online: true,
  decks: [noDeck],
};
const jo: PlayerView = {
  name: 'Jo',
  color: 2,
  host: false,
  ready: true,
  online: true,
  decks: [spiderMan],
};

const asHost: YouView = { role: 'player', name: 'Alex', color: 0, host: true };
const asSam: YouView = { role: 'player', name: 'Sam', color: 1, host: false };

interface FakeSession {
  view: View;
  deckError: UnsupportedCard[] | null;
  deckLoadError: null;
  deckLoading: boolean;
  deckLoaded: number;
  lastError: null;
  lobby: ReturnType<typeof vi.fn>;
}

/** A lobby view of game g1, as the host sees it unless told otherwise, with no scenario by default. */
function lobbyView(
  players: PlayerView[],
  you: YouView = asHost,
  config: LobbyConfig = noScenario,
): View {
  return { id: 'g1', phase: 'lobby', you, players, spectators: 0, config, log: [] };
}

/** Renders the lobby on a live session, the way Game does, and returns a way to push views. */
function renderLive() {
  const session = new GameSession('g1', 'Alex', {
    WebSocket: FakeWebSocket as unknown as typeof WebSocket,
  });
  session.connect();
  FakeWebSocket.last.open();
  FakeWebSocket.last.receive({ type: 'welcome', token: 'tok', role: 'player' });
  FakeWebSocket.last.receive({ type: 'view', version: 1, view: lobbyView([alex, sam]) });
  const { rerender } = render(Lobby, { session, view: session.view! });
  return {
    session,
    async receive(message: object): Promise<void> {
      FakeWebSocket.last.receive(message);
      await rerender({ session, view: session.view! });
    },
    /** Loses the connection; the session then waits to reconnect. */
    async drop(): Promise<void> {
      FakeWebSocket.last.drop();
      await rerender({ session, view: session.view! });
    },
  };
}

/** The card of a player in the players area. */
function seatRow(playerName: string): HTMLElement {
  const row = screen.getByText(playerName, { selector: '.seat .nm b' }).closest('.seat');
  if (!(row instanceof HTMLElement)) throw new Error(`no row for ${playerName}`);
  return row;
}

/** Waits for the scenario index: the Scenario area then replaces its loading box. */
async function indexLoaded(): Promise<void> {
  await vi.waitFor(() => expect(screen.queryByText('Loading scenarios…')).toBeNull());
}

function renderLobby(fields: {
  you?: YouView;
  players?: PlayerView[];
  config?: LobbyConfig;
  deckError?: UnsupportedCard[];
}) {
  const view = lobbyView(fields.players ?? [alex, sam], fields.you, fields.config);
  const session: FakeSession = {
    view,
    deckError: fields.deckError ?? null,
    deckLoadError: null,
    deckLoading: false,
    deckLoaded: 0,
    lastError: null,
    lobby: vi.fn(),
  };
  render(Lobby, { session: session as unknown as GameSession, view });
  return session;
}

beforeEach(() => {
  vi.mocked(loadIndex).mockResolvedValue(index);
});

afterEach(() => {
  vi.mocked(loadIndex).mockReset();
});

describe('Lobby', () => {
  it('lets the host close the lobby, once confirmed', async () => {
    const session = renderLobby({});

    await fireEvent.click(screen.getByRole('button', { name: 'Close the lobby' }));
    expect(session.lobby).not.toHaveBeenCalled();

    const dialog = screen.getByRole('alertdialog', {
      name: 'Close the lobby?',
      description: 'This ends the game for everyone.',
    });
    await fireEvent.click(within(dialog).getByRole('button', { name: 'Close the lobby' }));
    expect(session.lobby).toHaveBeenCalledExactlyOnceWith('end');
  });

  it('offers a guest no way to close the lobby', () => {
    renderLobby({ you: asSam });

    expect(screen.queryByRole('button', { name: 'Close the lobby' })).toBeNull();
  });

  it('titles the screen with a caption and a heading, and nothing more', () => {
    renderLobby({});

    const caption = screen.getByText('Lobby');
    expect(caption.classList.contains('caption')).toBe(true);
    const heading = screen.getByRole('heading', { level: 1, name: 'ASSEMBLE YOUR TEAM' });
    expect(heading.parentElement).toBe(caption.parentElement);
    expect(heading.parentElement?.children).toHaveLength(2);
  });

  it('lays out the Players, Scenario and Start areas in that order, the start area last', async () => {
    renderLobby({});
    await indexLoaded();

    const main = screen.getByRole('main');
    const players = screen.getByRole('heading', { level: 2, name: 'Players' });
    const scenario = screen.getByRole('heading', { level: 2, name: 'Scenario' });
    const start = main.querySelector('.start');
    expect(start).toBe(main.lastElementChild);
    expect(
      players.compareDocumentPosition(scenario) & Node.DOCUMENT_POSITION_FOLLOWING,
    ).toBeTruthy();
    expect(
      scenario.compareDocumentPosition(start!) & Node.DOCUMENT_POSITION_FOLLOWING,
    ).toBeTruthy();
  });

  it('shows a loading box for the scenarios until their index arrives', async () => {
    vi.mocked(loadIndex).mockReturnValue(new Promise(() => {}));
    renderLobby({});

    expect(screen.getByRole('heading', { level: 2, name: 'Scenario' })).toBeTruthy();
    expect(screen.getByText('Loading scenarios…')).toBeTruthy();
  });

  it('says so when the scenarios cannot be loaded', async () => {
    vi.mocked(loadIndex).mockRejectedValue(new Error('offline'));
    renderLobby({});

    expect(
      await screen.findByText('The scenarios could not be loaded. Reload the page.'),
    ).toBeTruthy();
  });

  it('marks the chosen scenario as pressed', async () => {
    renderLobby({
      config: {
        scenario: 'rhino',
        difficulty: 'standard',
        standard: 'standard',
        expert: '',
        modulars: ['bomb_scare'],
      },
    });

    const rhino = await screen.findByRole('button', { name: /Rhino/ });
    expect(rhino.getAttribute('aria-pressed')).toBe('true');
    expect(screen.getByRole('button', { name: /Klaw/ }).getAttribute('aria-pressed')).toBe('false');
    expect(screen.getByText('Modular sets')).toBeTruthy();
    expect(screen.getByRole('button', { name: 'Remove Bomb Scare' })).toBeTruthy();
  });

  it('names no deck provider in its copy', async () => {
    renderLobby({});
    await indexLoaded();

    const deckLink = screen.getByRole('textbox', { name: 'Deck link' });
    expect(deckLink.getAttribute('placeholder')).toBe('Paste a deck link…');
    expect(document.body.innerHTML).not.toMatch(/marvelcdb/i);
  });

  it('unsupported scenarios are not clickable', async () => {
    const session = renderLobby({});

    const tile = await screen.findByRole('button', { name: /Marauders/ });
    // Disabled either way: aria-disabled keeps its tooltip.
    expect(tile.matches(':disabled, [aria-disabled="true"]')).toBe(true);
    await fireEvent.click(tile);
    expect(session.lobby).not.toHaveBeenCalled();
  });

  it('host choosing a scenario sends configure with its recommended modulars', async () => {
    const session = renderLobby({});

    await fireEvent.click(await screen.findByRole('button', { name: /Klaw/ }));

    expect(session.lobby).toHaveBeenCalledWith('configure', {
      config: {
        scenario: 'klaw',
        difficulty: 'standard',
        standard: 'standard',
        expert: '',
        modulars: ['masters_of_evil'],
      },
    });
  });

  it('keeps expert difficulty when the host chooses another scenario', async () => {
    const session = renderLobby({
      config: {
        scenario: 'rhino',
        difficulty: 'expert',
        standard: 'standard',
        expert: 'expert',
        modulars: [],
      },
    });

    await fireEvent.click(await screen.findByRole('button', { name: /Klaw/ }));

    expect(session.lobby).toHaveBeenCalledWith('configure', {
      config: {
        scenario: 'klaw',
        difficulty: 'expert',
        standard: 'standard',
        expert: 'expert',
        modulars: ['masters_of_evil'],
      },
    });
  });

  it('deckError renders count and lines', () => {
    renderLobby({
      deckError: [
        { code: '31001a', name: 'Hand Cannon', pack: 'Spider-Woman', qty: 2 },
        { code: '16001a', name: 'Nebula', pack: 'Nebula', qty: 1 },
      ],
    });

    const alert = screen.getByRole('alert');
    expect(alert.textContent).toContain("This deck can't be used yet: 3 cards aren't supported.");
    expect(within(alert).getAllByRole('listitem')).toHaveLength(2);
    expect(alert.textContent).toContain('Remove them from the deck, or pick another deck.');
  });

  it('start disabled with reason', () => {
    renderLobby({ players: [alex, sam, jo] });

    const start = screen.getByRole('button', { name: 'Set up the table' });
    expect((start as HTMLButtonElement).disabled).toBe(true);
    expect(screen.getByText("Waiting for your deck and Sam's deck.")).toBeTruthy();
  });

  it('start disabled until a modular set is chosen for a scenario that recommends one', async () => {
    const rhino: LobbyConfig = { ...noScenario, scenario: 'rhino', standard: 'standard' };
    renderLobby({ players: [{ ...alex, decks: [spiderMan] }], config: rhino });

    expect(await screen.findByText('Choose at least one modular set.')).toBeTruthy();
    const start = screen.getByRole('button', { name: 'Set up the table' });
    expect((start as HTMLButtonElement).disabled).toBe(true);
  });

  it('start enabled once a modular set is chosen', async () => {
    const rhino: LobbyConfig = {
      ...noScenario,
      scenario: 'rhino',
      standard: 'standard',
      modulars: ['bomb_scare'],
    };
    renderLobby({ players: [{ ...alex, decks: [spiderMan] }], config: rhino });

    await indexLoaded();
    expect(screen.getByText('Everyone is ready.')).toBeTruthy();
    const start = screen.getByRole('button', { name: 'Set up the table' });
    expect((start as HTMLButtonElement).disabled).toBe(false);
  });

  it('start enabled without a modular set for a scenario that recommends none', async () => {
    const wreckingCrew: LobbyConfig = {
      ...noScenario,
      scenario: 'wrecking_crew',
      standard: 'standard',
    };
    renderLobby({ players: [{ ...alex, decks: [spiderMan] }], config: wreckingCrew });

    await indexLoaded();
    expect(screen.getByText('Everyone is ready.')).toBeTruthy();
    const start = screen.getByRole('button', { name: 'Set up the table' });
    expect((start as HTMLButtonElement).disabled).toBe(false);
  });

  it('start not blocked by a missing modular set', async () => {
    const config: LobbyConfig = { ...noScenario, scenario: 'self_contained' };
    renderLobby({ players: [{ ...alex, decks: [spiderMan] }], config });

    await indexLoaded();
    expect(screen.queryByText('Choose at least one modular set.')).toBeNull();
    expect(screen.getByText('Everyone is ready.')).toBeTruthy();
    const start = screen.getByRole('button', { name: 'Set up the table' });
    expect((start as HTMLButtonElement).disabled).toBe(false);
  });

  describe('with a scenario played with main scheme sets', () => {
    const underlings: Index = {
      ...index,
      scenarios: [
        ...index.scenarios,
        {
          id: 'bullseye',
          name: 'Bullseye',
          pack: 'core',
          image: '',
          supported: true,
          recommended: [],
          mainSchemes: ['art_museum_heist'],
        },
      ],
      sets: [
        ...index.sets,
        {
          code: 'art_museum_heist',
          name: 'Art Museum Heist',
          pack: 'core',
          kind: 'main_scheme',
          recommended: ['bomb_scare'],
        },
      ],
    };
    const bullseye: LobbyConfig = { ...noScenario, scenario: 'bullseye', standard: 'standard' };

    beforeEach(() => {
      vi.mocked(loadIndex).mockResolvedValue(underlings);
    });

    it('start disabled until a main scheme set is chosen, even with a modular set', async () => {
      renderLobby({
        players: [{ ...alex, decks: [spiderMan] }],
        config: { ...bullseye, modulars: ['bomb_scare'] },
      });

      expect(await screen.findByText('Choose a main scheme set.')).toBeTruthy();
      const start = screen.getByRole('button', { name: 'Set up the table' });
      expect((start as HTMLButtonElement).disabled).toBe(true);
    });

    it('tells a guest the host has yet to choose a main scheme set', async () => {
      renderLobby({
        you: asSam,
        players: [
          { ...alex, decks: [spiderMan] },
          { ...sam, decks: [captainMarvel] },
        ],
        config: bullseye,
      });

      expect(await screen.findByText('Waiting for Alex to choose a main scheme set.')).toBeTruthy();
    });

    it('start disabled with a main scheme set but no modular set', async () => {
      renderLobby({
        players: [{ ...alex, decks: [spiderMan] }],
        config: { ...bullseye, modulars: ['art_museum_heist'] },
      });

      expect(await screen.findByText('Choose at least one modular set.')).toBeTruthy();
      const start = screen.getByRole('button', { name: 'Set up the table' });
      expect((start as HTMLButtonElement).disabled).toBe(true);
    });

    it('start enabled once a main scheme set and a modular set are chosen', async () => {
      renderLobby({
        players: [{ ...alex, decks: [spiderMan] }],
        config: { ...bullseye, modulars: ['art_museum_heist', 'bomb_scare'] },
      });

      await indexLoaded();
      expect(screen.getByText('Everyone is ready.')).toBeTruthy();
      const start = screen.getByRole('button', { name: 'Set up the table' });
      expect((start as HTMLButtonElement).disabled).toBe(false);
    });
  });

  it('guest sees no remove buttons except leave on own row', async () => {
    const session = renderLobby({ you: asSam, players: [alex, sam, jo] });

    expect(screen.queryAllByRole('button', { name: /off this seat/ })).toHaveLength(0);
    expect(screen.queryByRole('button', { name: 'Set up the table' })).toBeNull();
    await fireEvent.click(screen.getByRole('button', { name: 'Leave your seat' }));
    expect(session.lobby).toHaveBeenCalledWith('leave');
  });

  it('host takes another player off a seat by colour', async () => {
    const session = renderLobby({ players: [alex, sam] });

    expect(screen.queryByRole('button', { name: 'Leave your seat' })).toBeNull();
    await fireEvent.click(screen.getByRole('button', { name: 'Take Sam off this seat' }));
    expect(session.lobby).toHaveBeenCalledWith('removePlayer', { color: 1 });
  });

  it('a spectator can take a free seat', async () => {
    const session = renderLobby({ you: { role: 'spectator', name: 'Max', color: 0, host: false } });

    const seats = screen.getAllByRole('button', { name: 'Take this seat' });
    expect(seats).toHaveLength(2);
    expect(screen.queryByRole('textbox', { name: /^Deck/ })).toBeNull();
    const firstSeat = seats[0];
    if (!firstSeat) throw new Error('no free seat');
    await fireEvent.click(firstSeat);
    expect(session.lobby).toHaveBeenCalledWith('takeSeat');
  });

  it("shows the hero image of a player's identity, from the view", async () => {
    renderLobby({ players: [alex, { ...jo, decks: [{ ...spiderMan, heroImage: 'hero.jpg' }] }] });

    const image = await screen.findByRole('img', { name: 'Spider-Man' });
    expect(image.getAttribute('src')).toBe('hero.jpg');
    expect(within(seatRow('Jo')).getByText('Spider-Man').tagName).toBe('B');
    expect(within(seatRow('Jo')).getByText('Friendly neighbourhood')).toBeTruthy();
  });

  it("shows a seat's full hero and deck names in a tooltip when they are cut short", async () => {
    renderLobby({ players: [alex, { ...jo, decks: [spiderMan] }] });

    for (const name of ['Spider-Man', 'Friendly neighbourhood']) {
      const line = within(seatRow('Jo')).getByText(name);
      cutShort(line);
      await fireEvent.pointerOver(line);
      expect(line.dataset.tip).toBe(name);
    }
  });

  it('shows a placeholder for a player without a hero image', () => {
    renderLobby({ players: [alex, jo] });
    expect(screen.queryByRole('img', { name: 'Spider-Man' })).toBeNull();
  });

  it("shows the viewer's loaded deck by its hero image, in their own card", () => {
    const asJo: YouView = { role: 'player', name: 'Jo', color: 2, host: false };
    renderLobby({
      you: asJo,
      players: [alex, { ...jo, decks: [{ ...spiderMan, heroImage: 'hero.jpg' }] }],
    });

    const image = screen.getByRole('img', { name: 'Spider-Man' });
    expect(image.getAttribute('src')).toBe('hero.jpg');
    expect(image.closest('.hero')).not.toBeNull();
    expect(image.closest('.seat')).toBe(seatRow('Jo'));
    expect(within(seatRow('Jo')).getByRole('button', { name: 'Change deck' })).toBeTruthy();
  });

  it('loads a deck from its link', async () => {
    const session = renderLobby({});

    await fireEvent.input(screen.getByRole('textbox', { name: 'Deck link' }), {
      target: { value: ' https://marvelcdb.com/decklist/view/1 ' },
    });
    await fireEvent.click(screen.getByRole('button', { name: 'Load' }));

    expect(session.lobby).toHaveBeenCalledWith('setDeck', {
      url: 'https://marvelcdb.com/decklist/view/1',
      deck: 0,
    });
  });

  it('shows a failed deck load under the field, even after an unrelated view', async () => {
    const live = renderLive();
    live.session.lobby('setDeck', { url: 'https://example.com/nope' });
    await live.receive({
      type: 'error',
      code: 'deck',
      message: 'This is not a marvelcdb deck link.',
    });
    await live.receive({
      type: 'view',
      version: 2,
      view: lobbyView([alex, { ...sam, ready: true, decks: [captainMarvel] }]),
    });

    expect(within(seatRow('Alex')).getByRole('alert').textContent).toBe(
      'This is not a marvelcdb deck link.',
    );
    expect(screen.getAllByRole('alert')).toHaveLength(1);
  });

  it('shows any other error in the start area', async () => {
    const live = renderLive();
    await live.receive({
      type: 'error',
      code: 'forbidden',
      message: 'You are not allowed to do that.',
    });

    const alert = screen.getByRole('alert');
    expect(alert.textContent).toBe('You are not allowed to do that.');
    expect(alert.closest('.start')).not.toBeNull();
  });

  it('lists an unsupported card by its code when its name is unknown', () => {
    renderLobby({ deckError: [{ code: '99001a', name: '', pack: '', qty: 1 }] });

    const line = within(screen.getByRole('alert')).getByRole('listitem');
    expect(line.textContent?.trim()).toBe('1×99001a');
    expect(line.querySelector('.pk')).toBeNull();
    expect(screen.getByRole('alert').textContent).toContain("1 card isn't supported.");
  });

  it('keeps the modular menu open on a click inside it that misses an entry', async () => {
    renderLobby({
      config: {
        scenario: 'rhino',
        difficulty: 'standard',
        standard: 'standard',
        expert: '',
        modulars: [],
      },
    });

    await fireEvent.click(await screen.findByRole('button', { name: '+ Add a set' }));
    const menu = document.querySelector('.menu');
    if (!menu) throw new Error('menu did not open');
    await fireEvent.click(menu);
    expect(document.querySelector('.menu')).not.toBeNull();

    await fireEvent.click(document.body);
    expect(document.querySelector('.menu')).toBeNull();
  });
  it("holds the viewer's deck slots in their own card", () => {
    renderLobby({ players: [{ ...alex, decks: [spiderMan, noDeck] }, sam] });

    const row = seatRow('Alex');
    expect(within(row).getByText('Spider-Man')).toBeTruthy();
    expect(within(row).getByText('Friendly neighbourhood')).toBeTruthy();
    expect(within(row).getByRole('button', { name: 'Change deck 1' })).toBeTruthy();
    expect(within(row).getByRole('textbox', { name: 'Deck 2 link' })).toBeTruthy();
    expect(within(row).getByRole('button', { name: 'Add a deck' })).toBeTruthy();
    expect(within(seatRow('Sam')).queryByRole('textbox')).toBeNull();
  });

  it('shows no Ready or Waiting status beside the decks', () => {
    renderLobby({ players: [{ ...alex, decks: [spiderMan, noDeck] }, jo] });

    expect(screen.queryByText(/^(Ready|Waiting)$/)).toBeNull();
  });

  it('add a deck sends addDeck', async () => {
    const session = renderLobby({});

    await fireEvent.click(screen.getByRole('button', { name: 'Add a deck' }));

    expect(session.lobby).toHaveBeenCalledWith('addDeck');
  });

  it('focuses the deck link of the slot the viewer just added', async () => {
    const live = renderLive();

    await fireEvent.click(screen.getByRole('button', { name: 'Add a deck' }));
    await live.receive({
      type: 'view',
      version: 2,
      view: lobbyView([{ ...alex, decks: [noDeck, noDeck] }, sam]),
    });
    await tick();

    expect(document.activeElement).toBe(screen.getByRole('textbox', { name: 'Deck 2 link' }));
  });

  describe('on a touch screen', () => {
    afterEach(() => {
      vi.restoreAllMocks();
      vi.unstubAllGlobals();
    });

    it('leaves the deck link of the slot the viewer just added unfocused: the keyboard waits for a tap', async () => {
      mockScreen(PHONE);
      const live = renderLive();

      await fireEvent.click(screen.getByRole('button', { name: 'Add a deck' }));
      await live.receive({
        type: 'view',
        version: 2,
        view: lobbyView([{ ...alex, decks: [noDeck, noDeck] }, sam]),
      });
      await tick();

      expect(screen.getByRole('textbox', { name: 'Deck 2 link' })).toBeTruthy();
      expect(document.activeElement).toBe(document.body);
    });
  });

  it('moves no focus when the slots change without an Add a deck', async () => {
    const live = renderLive();

    await live.receive({
      type: 'view',
      version: 2,
      view: lobbyView([{ ...alex, decks: [noDeck, noDeck] }, sam]),
    });
    await tick();

    expect(document.activeElement).toBe(document.body);
  });

  it('moves no focus once the Add a deck failed', async () => {
    const live = renderLive();

    await fireEvent.click(screen.getByRole('button', { name: 'Add a deck' }));
    await live.receive({ type: 'error', code: 'lobby', message: 'No deck slot is left.' });
    await live.receive({
      type: 'view',
      version: 2,
      view: lobbyView([{ ...alex, decks: [noDeck, noDeck] }, sam]),
    });
    await tick();

    expect(document.activeElement).toBe(document.body);
  });

  it('load on slot 1 sends setDeck deck 1', async () => {
    const session = renderLobby({ players: [{ ...alex, decks: [spiderMan, noDeck] }, sam] });

    await fireEvent.input(screen.getByRole('textbox', { name: 'Deck 2 link' }), {
      target: { value: 'https://example.com/deck/2' },
    });
    await fireEvent.click(screen.getByRole('button', { name: 'Load deck 2' }));

    expect(session.lobby).toHaveBeenCalledWith('setDeck', {
      url: 'https://example.com/deck/2',
      deck: 1,
    });
  });

  it('addDeck hidden at 4 slots', () => {
    renderLobby({ players: [{ ...alex, decks: [spiderMan, noDeck] }, sam, jo] });

    expect(screen.queryByRole('button', { name: 'Add a deck' })).toBeNull();
    expect(screen.queryByText(/Free seat/)).toBeNull();
  });

  it('shows one free seat per slot left', () => {
    renderLobby({ players: [{ ...alex, decks: [spiderMan, noDeck] }, sam] });

    expect(screen.getAllByText(/Free seat/)).toHaveLength(1);
  });

  it('remove shown only with 2+ slots', () => {
    renderLobby({});
    expect(screen.queryByRole('button', { name: /^Remove deck/ })).toBeNull();
  });

  it('removes one of several decks by its slot', async () => {
    const session = renderLobby({ players: [{ ...alex, decks: [spiderMan, noDeck] }, sam] });

    expect(screen.getAllByRole('button', { name: /^Remove deck/ })).toHaveLength(2);
    await fireEvent.click(screen.getByRole('button', { name: 'Remove deck 2' }));

    expect(session.lobby).toHaveBeenCalledWith('removeDeck', { deck: 1 });
  });

  it('start names missing deck', () => {
    renderLobby({
      you: asSam,
      players: [
        { ...alex, decks: [spiderMan, noDeck] },
        { ...sam, ready: true, decks: [captainMarvel] },
      ],
    });

    expect(screen.getByText("Waiting for Alex's deck.")).toBeTruthy();
  });

  it('counts the missing decks of one player', () => {
    renderLobby({
      you: asSam,
      players: [
        { ...alex, decks: [noDeck, noDeck] },
        { ...sam, ready: true, decks: [captainMarvel] },
      ],
    });

    expect(screen.getByText("Waiting for Alex's 2 decks.")).toBeTruthy();
  });

  it('renders hero names as text', () => {
    const hostile = '<img src="x" onerror="alert(1)">';
    renderLobby({
      players: [
        alex,
        { ...jo, decks: [{ ...spiderMan, heroName: hostile, deckName: '<b>bold</b>' }] },
      ],
    });

    expect(screen.getByText(hostile)).toBeTruthy();
    expect(screen.getByText('<b>bold</b>')).toBeTruthy();
    expect(document.querySelector('img[src="x"]')).toBeNull();
    expect([...document.querySelectorAll('b')].some((b) => b.textContent === 'bold')).toBe(false);
  });

  it('shows a failed deck load under the slot that was loaded', async () => {
    const live = renderLive();
    await live.receive({
      type: 'view',
      version: 2,
      view: lobbyView([{ ...alex, decks: [spiderMan, noDeck] }, sam]),
    });
    await fireEvent.input(screen.getByRole('textbox', { name: 'Deck 2 link' }), {
      target: { value: 'https://example.com/nope' },
    });
    await fireEvent.click(screen.getByRole('button', { name: 'Load deck 2' }));
    await live.receive({ type: 'error', code: 'deck', message: 'This deck link is not valid.' });

    const alert = screen.getByRole('alert');
    expect(alert.textContent).toBe('This deck link is not valid.');
    expect(alert.closest('.slot')?.querySelector('input')?.id).toBe(
      screen.getByRole('textbox', { name: 'Deck 2 link' }).id,
    );
  });

  it('keeps no typed link in a slot once an earlier slot is removed', async () => {
    const live = renderLive();
    await live.receive({
      type: 'view',
      version: 2,
      view: lobbyView([{ ...alex, decks: [noDeck, noDeck, noDeck] }, sam]),
    });
    await fireEvent.input(screen.getByRole('textbox', { name: 'Deck 1 link' }), {
      target: { value: 'https://example.com/deck/1' },
    });

    await fireEvent.click(screen.getByRole('button', { name: 'Remove deck 1' }));
    await live.receive({
      type: 'view',
      version: 3,
      view: lobbyView([{ ...alex, decks: [noDeck, noDeck] }, sam]),
    });

    // Deck 1 is the former deck 2 now: the link typed for the removed deck is gone.
    expect(screen.getByRole<HTMLInputElement>('textbox', { name: 'Deck 1 link' }).value).toBe('');
  });

  it('keeps the other slots, with their typed links, as a slot between them is removed', async () => {
    const live = renderLive();
    await live.receive({
      type: 'view',
      version: 2,
      view: lobbyView([{ ...alex, decks: [noDeck, noDeck, noDeck] }, sam]),
    });
    const first = screen.getByRole('textbox', { name: 'Deck 1 link' });
    const third = screen.getByRole('textbox', { name: 'Deck 3 link' });
    await fireEvent.input(third, { target: { value: 'https://example.com/deck/3' } });

    await fireEvent.click(screen.getByRole('button', { name: 'Remove deck 2' }));
    await live.receive({
      type: 'view',
      version: 3,
      view: lobbyView([{ ...alex, decks: [noDeck, noDeck] }, sam]),
    });

    // The same nodes, so that neither replays its opening: the former deck 3 is deck 2 now.
    expect(screen.getByRole('textbox', { name: 'Deck 1 link' })).toBe(first);
    expect(screen.getByRole('textbox', { name: 'Deck 2 link' })).toBe(third);
    expect((third as HTMLInputElement).value).toBe('https://example.com/deck/3');
  });

  it('shows no failed deck load under another slot once a slot is removed', async () => {
    const live = renderLive();
    await live.receive({
      type: 'view',
      version: 2,
      view: lobbyView([{ ...alex, decks: [noDeck, noDeck, noDeck] }, sam]),
    });
    await fireEvent.input(screen.getByRole('textbox', { name: 'Deck 2 link' }), {
      target: { value: 'https://example.com/nope' },
    });
    await fireEvent.click(screen.getByRole('button', { name: 'Load deck 2' }));
    await live.receive({ type: 'error', code: 'deck', message: 'This deck link is not valid.' });
    expect(screen.getByRole('alert')).toBeTruthy();

    await fireEvent.click(screen.getByRole('button', { name: 'Remove deck 1' }));
    await live.receive({
      type: 'view',
      version: 3,
      view: lobbyView([{ ...alex, decks: [noDeck, noDeck] }, sam]),
    });

    // Slot 1 now holds the former deck 3, which never failed to load.
    expect(screen.queryByRole('alert')).toBeNull();
  });

  describe('deck loads', () => {
    /** Renders the lobby live with three empty slots of Alex's, then loads deck 2. */
    async function loadSecondOfThree() {
      const live = renderLive();
      await live.receive({
        type: 'view',
        version: 2,
        view: lobbyView([{ ...alex, decks: [noDeck, noDeck, noDeck] }, sam]),
      });
      // No slot was loaded yet: none shows a load.
      expect(document.querySelector('[aria-busy="true"]')).toBeNull();
      await fireEvent.input(screen.getByRole('textbox', { name: 'Deck 2 link' }), {
        target: { value: 'https://example.com/deck/2' },
      });
      await fireEvent.click(screen.getByRole('button', { name: 'Load deck 2' }));
      return live;
    }

    /** Renders the lobby live with Alex's Spider-Man deck, then changes it for another link. */
    async function changeSpiderMan() {
      const live = renderLive();
      await live.receive({
        type: 'view',
        version: 2,
        view: lobbyView([{ ...alex, decks: [spiderMan] }, sam]),
      });
      await fireEvent.click(screen.getByRole('button', { name: 'Change deck' }));
      await fireEvent.input(screen.getByRole('textbox', { name: 'Deck link' }), {
        target: { value: 'https://example.com/deck/1' },
      });
      await fireEvent.click(screen.getByRole('button', { name: 'Load' }));
      expect(screen.getByRole('button', { name: 'Load' }).querySelector('.spinner')).not.toBeNull();
      return live;
    }

    it('shows the load in flight on the slot being loaded only', async () => {
      await loadSecondOfThree();

      const busy = document.querySelectorAll('[aria-busy="true"]');
      expect(busy).toHaveLength(1);
      expect(busy[0]?.querySelector('input')?.id).toBe(
        screen.getByRole('textbox', { name: 'Deck 2 link' }).id,
      );
      expect(document.querySelectorAll('.spinner')).toHaveLength(1);
      expect(
        screen.getByRole('button', { name: 'Load deck 2' }).querySelector('.spinner'),
      ).not.toBeNull();
      // Each slot's status is visually hidden: only screen readers announce the load.
      expect(screen.getAllByRole('status').map((status) => status.textContent?.trim())).toEqual([
        '',
        'Loading the deck…',
        '',
      ]);
    });

    it('locks the other slots until the load ends', async () => {
      const live = await loadSecondOfThree();
      const lobby = vi.spyOn(live.session, 'lobby');
      await fireEvent.input(screen.getByRole('textbox', { name: 'Deck 1 link' }), {
        target: { value: 'https://example.com/deck/1' },
      });

      const others = ['Load deck 1', 'Load deck 3'].map((name) =>
        screen.getByRole('button', { name }),
      );
      await fireEvent.click(others[0]!);

      expect(others.map((button) => button.getAttribute('aria-disabled'))).toEqual([
        'true',
        'true',
      ]);
      expect(lobby).not.toHaveBeenCalled();

      await live.receive({ type: 'error', code: 'deck', message: 'This deck link is not valid.' });

      expect(
        screen.getByRole('button', { name: 'Load deck 1' }).getAttribute('aria-disabled'),
      ).toBe('false');
    });

    it('neither adds nor removes a slot until the load ends', async () => {
      const live = renderLive();
      await live.receive({
        type: 'view',
        version: 2,
        view: lobbyView([{ ...alex, decks: [noDeck, noDeck] }, sam]),
      });
      await fireEvent.input(screen.getByRole('textbox', { name: 'Deck 2 link' }), {
        target: { value: 'https://example.com/deck/2' },
      });
      await fireEvent.click(screen.getByRole('button', { name: 'Load deck 2' }));
      const lobby = vi.spyOn(live.session, 'lobby');
      const add = screen.getByRole('button', { name: 'Add a deck' });
      const remove = screen.getByRole('button', { name: 'Remove deck 1' });

      await fireEvent.click(add);
      await fireEvent.click(remove);

      expect(add.getAttribute('aria-disabled')).toBe('true');
      expect(remove.getAttribute('aria-disabled')).toBe('true');
      expect(lobby).not.toHaveBeenCalled();

      await live.receive({ type: 'error', code: 'deck', message: 'This deck link is not valid.' });
      await fireEvent.click(screen.getByRole('button', { name: 'Add a deck' }));

      expect(lobby).toHaveBeenCalledWith('addDeck');
    });

    it('closes a Change once the server confirms its load, even on the same deck', async () => {
      const live = await changeSpiderMan();

      // The same deck again: the view looks as before, but for its version.
      await live.receive({
        type: 'view',
        version: 3,
        view: lobbyView([{ ...alex, decks: [spiderMan] }, sam]),
      });
      await live.receive({ type: 'deckSet', version: 3 });

      expect(screen.queryByRole('textbox', { name: 'Deck link' })).toBeNull();
      expect(screen.getByRole('button', { name: 'Change deck' })).toBeTruthy();
    });

    it('keeps a Change open, with its link, when the connection drops during the load', async () => {
      const live = await changeSpiderMan();

      await live.drop();

      const field = screen.getByRole<HTMLInputElement>('textbox', { name: 'Deck link' });
      expect(field.value).toBe('https://example.com/deck/1');
      expect(field.readOnly).toBe(false);
      expect(screen.getByRole('button', { name: 'Load' })).toBeTruthy();
      live.session.close(); // No reconnection outlives the test.
    });

    it('keeps a Change open, with its link, when the load fails', async () => {
      const live = await changeSpiderMan();

      await live.receive({ type: 'error', code: 'deck', message: 'This deck link is not valid.' });

      const field = screen.getByRole<HTMLInputElement>('textbox', { name: 'Deck link' });
      expect(field.value).toBe('https://example.com/deck/1');
      expect(screen.getByRole('alert').textContent).toBe('This deck link is not valid.');
    });
  });
});

describe('Lobby Add a set menu under the status bar', () => {
  // jsdom lays nothing out: the button sits 230 px down a window 400 px tall, the menu is 200 px
  // tall, and the top bar has scrolled away. Above the button, the menu would end 26 px from the top.
  const BUTTON_TOP = 230;
  const STATUS_BAR = 32;

  beforeEach(() => {
    vi.stubGlobal('innerHeight', 400);
    vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockImplementation(function (
      this: HTMLElement,
    ) {
      if (this.classList.contains('menu')) {
        return new DOMRect(0, 0, 240, 200);
      }
      if (this.classList.contains('add-wrap') || this.classList.contains('add')) {
        return new DOMRect(100, BUTTON_TOP, 120, 30);
      }
      return new DOMRect();
    });
    vi.spyOn(HTMLElement.prototype, 'offsetHeight', 'get').mockImplementation(function (
      this: HTMLElement,
    ) {
      return this.classList.contains('menu') ? 200 : 0;
    });
    // The top bar pads its top by the top safe area (TopBar.svelte), which jsdom has no env() for.
    const computed = window.getComputedStyle.bind(window);
    vi.spyOn(window, 'getComputedStyle').mockImplementation((element, pseudo) =>
      element.tagName === 'HEADER'
        ? ({ paddingTop: `${STATUS_BAR}px` } as CSSStyleDeclaration)
        : computed(element, pseudo),
    );
  });

  afterEach(() => {
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
  });

  it('never opens into the status bar of a Home Screen app once the top bar is away', async () => {
    renderLobby({
      config: {
        scenario: 'rhino',
        difficulty: 'standard',
        standard: 'standard',
        expert: '',
        modulars: [],
      },
    });

    await fireEvent.click(await screen.findByRole('button', { name: '+ Add a set' }));

    await vi.waitFor(() => {
      const menu = document.querySelector<HTMLElement>('.menu.placed');
      expect(menu).not.toBeNull();
      // Cut to the room under the status bar, its menu edge off it.
      expect(BUTTON_TOP + Number.parseFloat(menu!.style.top)).toBe(STATUS_BAR + MENU_EDGE);
    });
  });
});
