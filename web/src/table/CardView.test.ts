import { fireEvent, render, screen } from '@testing-library/svelte';
import CardView from './CardView.svelte';
import cardSource from './CardView.svelte?raw';
import { interaction } from './interaction.svelte';
import { cardBox } from './layout';
import { cardElement, face, tableCard } from './CardView.testing';
import type { Size } from '../lib/types';
import { cssRule, tokensCss, tokensRule } from '../styles/tokens.testing';

const HERO_BACK = 'https://img.intothefray.xyz/assets/back-player.avif';

/** The declarations of a top-level rule of CardView.svelte's style, by its exact selector. */
function rule(selector: string): string {
  return cssRule(cardSource, selector);
}

describe('CardView', () => {
  it("a face-down side card shows its back captioned with its deck's label", () => {
    render(CardView, {
      card: tableCard({ code: undefined, faceDown: true, home: 'side:p0:0' }),
      face: null,
      caption: 'Labor',
    });
    const back = screen.getByRole('img', { name: 'Labor card back' });
    expect(back.querySelector('img')?.getAttribute('src')).toBe(HERO_BACK);
    expect(back.querySelector('.caption')?.textContent).toBe('LABOR');
  });

  it('a face-down card shows its back, whatever face it is given', async () => {
    render(CardView, { card: tableCard({ faceDown: true }), face: face() });

    const back = await screen.findByRole('img', { name: 'Player card back' });
    expect(back.getAttribute('src')).toBe(HERO_BACK);
    expect(screen.queryByRole('img', { name: 'Spider-Man' })).toBeNull();
  });

  it('a hidden card without a code shows its back', async () => {
    render(CardView, { card: tableCard({ code: undefined, back: 'encounter' }), face: null });

    expect(await screen.findByRole('img', { name: 'Encounter card back' })).toBeTruthy();
  });

  it('draws the back when the theme has no images', () => {
    localStorage.setItem('itf-theme', 'minimal');
    render(CardView, { card: tableCard({ faceDown: true }), face: null });

    const back = screen.getByRole('img', { name: 'Player card back' });
    expect(back.tagName).toBe('DIV');
    expect(back.classList.contains('player')).toBe(true);
  });

  it('places the card with the size of the face it is given', () => {
    const scheme = face({ size: 'land', images: ['scheme.png'], name: 'Bomb Scare' });
    const { container } = render(CardView, { card: tableCard(), face: scheme });

    const img = screen.getByRole('img', { name: 'Bomb Scare' });
    expect(img.getAttribute('src')).toBe('scheme.png');
    expect(img.classList.contains('land')).toBe(true);
    const el = cardElement(container);
    expect(el.style.left).toBe('120px');
    expect(el.style.top).toBe('40px');
    expect(el.style.zIndex).toBe('7');
    const land = cardBox('land', {});
    expect(el.style.width).toBe(`${land.w}px`);
    expect(el.style.height).toBe(`${land.h}px`);
    expect(land.w).toBeGreaterThan(land.h);
    expect(el.dataset.id).toBe('c1');
  });

  it('tells how a card drawn at its double size folds, not its back nor a card on a pile', () => {
    const creaseOn = (card: Partial<Parameters<typeof tableCard>[0]>, size: Size) => {
      const { container, unmount } = render(CardView, {
        card: tableCard(card),
        face: face({ size }),
      });
      const { crease } = cardElement(container).dataset;
      unmount();
      return crease;
    };
    expect(creaseOn({}, 'dland')).toBe('vertical');
    expect(creaseOn({}, 'dstd')).toBe('horizontal');
    expect(creaseOn({}, 'std')).toBeUndefined();
    expect(creaseOn({}, 'land')).toBeUndefined();
    expect(creaseOn({ faceDown: true }, 'dland')).toBeUndefined();
    expect(creaseOn({ onPile: 'deck' }, 'dland')).toBeUndefined();
    expect(creaseOn({ onPile: 'deck' }, 'dstd')).toBeUndefined();
  });

  it('places a ghost on translate from its layer corner, so that following the pointer lays nothing out', () => {
    for (const landed of [false, true]) {
      const { container, unmount } = render(CardView, {
        card: tableCard(),
        face: face(),
        ghost: true,
        landed,
      });
      const el = cardElement(container);
      expect(el.style.translate).toBe('120px 40px');
      expect(el.style.left).toBe('');
      expect(el.style.top).toBe('');
      expect(el.style.zIndex).toBe('7');
      unmount();
    }
  });

  it('an unknown face is a std placeholder', () => {
    const { container } = render(CardView, { card: tableCard(), face: null });
    const el = cardElement(container);
    const portrait = cardBox('std', {});
    expect(el.style.width).toBe(`${portrait.w}px`);
    expect(el.style.height).toBe(`${portrait.h}px`);
    expect(screen.queryByRole('img')).toBeNull();
  });

  it('a face-down card is always portrait', () => {
    const { container } = render(CardView, {
      card: tableCard({ faceDown: true }),
      face: face({ size: 'dland' }),
    });
    const el = cardElement(container);
    const portrait = cardBox('std', {});
    expect(el.style.width).toBe(`${portrait.w}px`);
    expect(el.style.height).toBe(`${portrait.h}px`);
  });

  it('a landscape card on a pile keeps a portrait slot and turns its image', () => {
    const { container } = render(CardView, {
      card: tableCard({ onPile: 'enc' }),
      face: face({ size: 'land', name: 'Bomb Scare' }),
    });

    expect(screen.getByRole('img', { name: 'Bomb Scare' })).toBeTruthy();
    const el = cardElement(container);
    const portrait = cardBox('std', {});
    expect(el.style.width).toBe(`${portrait.w}px`);
    expect(el.style.height).toBe(`${portrait.h}px`);
    expect(container.querySelector('.land-in-portrait img')).toBeTruthy();
  });

  it('marks a landscape card, whose statuses lie along its top', () => {
    const land = render(CardView, { card: tableCard(), face: face({ size: 'land' }) });
    expect(cardElement(land.container).classList.contains('land')).toBe(true);
    land.unmount();

    const portrait = render(CardView, { card: tableCard(), face: face() });
    expect(cardElement(portrait.container).classList.contains('land')).toBe(false);
  });

  it('tilts an exhausted card', () => {
    const { container } = render(CardView, { card: tableCard({ exhausted: true }), face: face() });
    expect(cardElement(container).classList.contains('exhausted')).toBe(true);
  });

  it('tokens and statuses render with their values', () => {
    const card = tableCard({
      tokens: { dmg: 2, thr: 0, gen: 3 },
      status: { stunned: 1, confused: 0, tough: 2 },
    });
    const { container } = render(CardView, { card, face: face() });

    expect(container.querySelector('.tok.dmg')?.textContent).toBe('2');
    expect(container.querySelector('.tok.thr')).toBeNull();
    expect(container.querySelector('.tok.gen')?.textContent).toBe('3');
    expect(container.querySelector('.st.stunned')?.textContent).toBe('Stunned');
    expect(container.querySelector('.st.confused')).toBeNull();
    expect(container.querySelector('.st.tough')?.textContent).toBe('Tough ×2');
  });

  it('renders the tokens of a card revealed on a deck', () => {
    const card = tableCard({ onPile: 'deck:p0', tokens: { gen: 2 } });
    const { container } = render(CardView, { card, face: face() });

    expect(container.querySelector('.tok.gen')?.textContent).toBe('2');
  });

  it('shows the Retaliate value on its tab, even at 1', () => {
    const two = render(CardView, { card: tableCard({ status: { retaliate: 2 } }), face: face() });
    expect(two.container.querySelector('.st.retaliate')?.textContent).toBe('Retaliate 2');
    two.unmount();

    const one = render(CardView, { card: tableCard({ status: { retaliate: 1 } }), face: face() });
    expect(one.container.querySelector('.st.retaliate')?.textContent).toBe('Retaliate 1');
  });

  it('shows all five statuses in order', () => {
    const card = tableCard({
      status: { locked: 1, retaliate: 3, tough: 2, confused: 1, stunned: 1 },
    });
    const { container } = render(CardView, { card, face: face() });

    const tabs = [...container.querySelectorAll<HTMLElement>('.statuses .st')];
    expect(tabs.map((tab) => tab.textContent)).toEqual([
      'Stunned',
      'Confused',
      'Tough ×2',
      'Retaliate 3',
      'Locked',
    ]);
    expect(tabs.map((tab) => tab.dataset.counter)).toEqual([
      'status:stunned',
      'status:confused',
      'status:tough',
      'status:retaliate',
      'status:locked',
    ]);
  });

  it('shows the Locked status with a small lock', () => {
    const card = tableCard({ status: { locked: 1 } });
    const { container } = render(CardView, { card, face: face() });

    const tab = container.querySelector('.st.locked');
    expect(tab?.textContent).toBe('Locked');
    expect(tab?.querySelector('svg.lock')).not.toBeNull();
  });

  it('shows each modifier with its sign in badge order, a penalty in red', () => {
    const card = tableCard({ mods: { hp: -2, rec: 1, thw: 3, atk: -2, def: 1, sch: 1 } });
    const { container } = render(CardView, { card, face: face() });

    // ATK first in the DOM, drawn at the bottom of the column (counters.css).
    const badges = [...container.querySelectorAll<HTMLElement>('.mods .mod')];
    expect(badges.map((badge) => badge.textContent)).toEqual([
      '−2 ATK',
      '+1 SCH',
      '+3 THW',
      '+1 DEF',
      '+1 REC',
      '−2 HP',
    ]);
    // The token pill finds every modifier by its counter name.
    expect(badges.map((badge) => badge.dataset.counter)).toEqual([
      'modifier:atk',
      'modifier:sch',
      'modifier:thw',
      'modifier:def',
      'modifier:rec',
      'modifier:hp',
    ]);
    expect(badges.map((badge) => badge.classList.contains('neg'))).toEqual([
      true,
      false,
      false,
      false,
      false,
      true,
    ]);
  });

  it('shows no modifier row when there is none', () => {
    const { container } = render(CardView, {
      card: tableCard({ mods: { atk: 0 } }),
      face: face(),
    });
    expect(container.querySelector('.mods')).toBeNull();
  });

  /** The counter names of the tokens in each group of the card. */
  function tokenGroups(container: HTMLElement): Record<string, string[]> {
    const groups: Record<string, string[]> = {};
    for (const group of container.querySelectorAll<HTMLElement>('.tokens')) {
      const where = ['bottom-right', 'top-right'].find((c) => group.classList.contains(c));
      groups[where ?? '?'] = [...group.querySelectorAll<HTMLElement>('[data-counter]')].map(
        (tok) => tok.dataset.counter ?? '',
      );
    }
    return groups;
  }

  it.each([
    ['portrait', 'std'],
    ['landscape', 'land'],
  ] as const)(
    'piles damage, threat then counters up bottom right on a %s classic card',
    (_, size) => {
      const card = tableCard({ tokens: { dmg: 4, thr: 2, gen: 1 }, status: { stunned: 1 } });
      const { container } = render(CardView, { card, face: face({ type: 'ally', size }) });

      expect(tokenGroups(container)).toEqual({
        // In the order they pile up from the corner.
        'bottom-right': ['token:dmg', 'token:thr', 'token:gen'],
      });
      expect(container.querySelector('.tok.dmg')?.textContent).toBe('4');
      expect(cardElement(container).classList.contains('scheme')).toBe(false);
    },
  );

  it.each([
    ['a portrait side scheme', 'side_scheme', 'std'],
    ['a landscape main scheme', 'main_scheme', 'land'],
  ] as const)(
    'puts threat top right and piles the others up bottom right on %s',
    (_, type, size) => {
      const card = tableCard({ tokens: { dmg: 4, thr: 2, gen: 1 } });
      const { container } = render(CardView, { card, face: face({ type, size }) });

      expect(tokenGroups(container)).toEqual({
        // In the order they pile up from the corner.
        'bottom-right': ['token:dmg', 'token:gen'],
        'top-right': ['token:thr'],
      });
      // The token pill finds every token by its counter name.
      expect(container.querySelector('[data-counter="token:thr"]')?.textContent).toBe('2');
      expect(cardElement(container).classList.contains('scheme')).toBe(true);
    },
  );

  it('draws only the corners that hold a token on a scheme', () => {
    const card = tableCard({ tokens: { thr: 3 } });
    const { container } = render(CardView, { card, face: face({ type: 'main_scheme' }) });
    expect(tokenGroups(container)).toEqual({ 'top-right': ['token:thr'] });
  });

  it.each([
    ['a portrait side scheme', 'side_scheme', 'std'],
    ['a landscape main scheme', 'main_scheme', 'land'],
  ] as const)('puts acceleration beside the threat, top right, on %s', (_, type, size) => {
    const card = tableCard({ tokens: { dmg: 1, thr: 2, acc: 3 } });
    const { container } = render(CardView, { card, face: face({ type, size }) });

    expect(tokenGroups(container)).toEqual({
      'bottom-right': ['token:dmg'],
      // The threat first, which stays in the corner.
      'top-right': ['token:thr', 'token:acc'],
    });
    const acceleration = container.querySelector('.tok.acc');
    expect(acceleration?.textContent).toBe('3');
    // Its upward double chevron is drawn, not read.
    expect(acceleration?.querySelector('svg.chevrons')?.getAttribute('aria-hidden')).toBe('true');
  });

  it('puts acceleration beside the threat, on its row of the corner pile, on any other card', () => {
    const card = tableCard({ tokens: { dmg: 1, thr: 2, acc: 1, gen: 3 } });
    const { container } = render(CardView, { card, face: face({ type: 'villain' }) });

    expect(tokenGroups(container)).toEqual({
      'bottom-right': ['token:dmg', 'token:thr', 'token:acc', 'token:gen'],
    });
    const pile = container.querySelector('.tokens.bottom-right');
    const threat = container.querySelector('.tok.thr');
    const acceleration = container.querySelector('.tok.acc');
    expect(threat?.parentElement).toBe(acceleration?.parentElement);
    expect(threat?.parentElement).not.toBe(pile);
  });

  it.each([
    ['on a scheme', 'main_scheme', 'top-right'],
    ['on any other card', 'villain', 'bottom-right'],
  ] as const)('shows acceleration without threat %s, in the threat place', (_, type, where) => {
    const card = tableCard({ tokens: { acc: 2 } });
    const { container } = render(CardView, { card, face: face({ type }) });
    expect(tokenGroups(container)).toEqual({ [where]: ['token:acc'] });
    expect(container.querySelector('.tok.thr')).toBeNull();
  });

  it('a face-down scheme is not known to be one: its threat joins the corner pile', () => {
    const card = tableCard({ faceDown: true, tokens: { thr: 3 } });
    const { container } = render(CardView, { card, face: face({ type: 'side_scheme' }) });
    expect(tokenGroups(container)).toEqual({ 'bottom-right': ['token:thr'] });
  });

  it('shows no token or status row when there is none', () => {
    const { container } = render(CardView, {
      card: tableCard({ tokens: { dmg: 0 } }),
      face: face(),
    });
    expect(container.querySelector('.tokens')).toBeNull();
    expect(container.querySelector('.statuses')).toBeNull();
  });
});

// A press cancels the browser's focus move (interaction.press): the control
// clicked last would otherwise keep the focus, and Space or Enter activate it.
describe('a press on a card', () => {
  afterEach(() => {
    interaction.reset();
    document.body.replaceChildren();
  });

  /** A control of the page outside the table, focused as a click leaves it. */
  function focusedOutside(html: string): HTMLElement {
    const holder = document.createElement('div');
    holder.innerHTML = html;
    document.body.append(holder);
    const control = holder.firstElementChild as HTMLElement;
    control.focus();
    expect(document.activeElement).toBe(control);
    return control;
  }

  it('takes the focus away from a top bar button', async () => {
    const button = focusedOutside('<button>Fullscreen</button>');
    const { container } = render(CardView, { card: tableCard(), face: face() });

    await fireEvent.pointerDown(cardElement(container), { button: 0 });

    expect(interaction.held?.element).toEqual({ kind: 'card', id: 'c1' });
    expect(document.activeElement).not.toBe(button);
  });

  it('leaves the focus in a text field', async () => {
    const field = focusedOutside('<input />');
    const { container } = render(CardView, { card: tableCard(), face: face() });

    await fireEvent.pointerDown(cardElement(container), { button: 0 });

    expect(interaction.held?.element).toEqual({ kind: 'card', id: 'c1' });
    expect(document.activeElement).toBe(field);
  });
});

// Soft and light, the lifted shadow falls on the card below as a soft shadow, not a dark band.
describe('the shadow of a table card held up', () => {
  it('casts the lifted shadow from every drag ghost', () => {
    expect(rule('.card.ghost')).toContain('--shade-shadow: var(--lifted-card-shadow);');
  });

  it('casts the lifted shadow while a hold lifts it in place', () => {
    expect(tokensRule('.surface .card.armed')).toContain(
      '--shade-shadow: var(--lifted-card-shadow);',
    );
  });

  // Offset by LIFT_SHADE, the shade's box sticks out past the card's edge, where a box-shadow is
  // cut away: without a fill, a pale strip of the card below would show between card and shadow.
  it('fills the part of its shade that sticks out past the card with the shadow', () => {
    const lifted = /--lifted-card-shadow:\s*([^;]*);/.exec(tokensCss)?.[1];
    expect(lifted).toMatch(/^inset 0 0 0 /);
  });
});
