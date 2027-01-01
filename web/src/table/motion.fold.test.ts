// A double-size card turned over on the table opens like a book, and closes back (fold.ts tests the
// keyframes themselves): what plays on which side, when it turns over as any card instead, and what
// is left on the page.
import { creaseOf, foldFrames } from './fold';
import { cardBox } from './layout';
import { FLIP_PERSPECTIVE, motion } from './motion.svelte';
import type { Anim } from './animate';
import type { CardView, Size, TableView } from '../lib/types';
import { card } from './fixtures.testing';
import { box, fakeRect } from './motion.testing';

interface Played {
  element: HTMLElement;
  keyframes: Keyframe[];
  options: KeyframeAnimationOptions;
  cancelled: boolean;
  finish: () => void;
}

let played: Played[] = [];

/** A Web Animation that ends when a test finishes it, or is cancelled. */
function fakeAnimate(
  this: HTMLElement,
  keyframes: Keyframe[],
  options: KeyframeAnimationOptions,
): Animation {
  let finish = () => {};
  let abort = () => {};
  const finished = new Promise<void>((resolve, reject) => {
    finish = resolve;
    abort = () => reject(new DOMException('The animation was cancelled', 'AbortError'));
  });
  const animation: Played = { element: this, keyframes, options, cancelled: false, finish };
  played.push(animation);
  const cancel = () => {
    animation.cancelled = true;
    abort();
  };
  return { finished, cancel } as unknown as Animation;
}

let originals: {
  animate: typeof Element.prototype.animate;
  rect: typeof HTMLElement.prototype.getBoundingClientRect;
};

beforeEach(() => {
  played = [];
  originals = {
    animate: Element.prototype.animate,
    rect: HTMLElement.prototype.getBoundingClientRect,
  };
  Element.prototype.animate = fakeAnimate as unknown as typeof Element.prototype.animate;
  HTMLElement.prototype.getBoundingClientRect = fakeRect;
});

afterEach(() => {
  motion.stop();
  Element.prototype.animate = originals.animate;
  HTMLElement.prototype.getBoundingClientRect = originals.rect;
  document.body.replaceChildren();
});

/** Draws the card on a side of that size, as CardView does. */
function draw(element: HTMLElement, size: Size): void {
  const { w, h } = cardBox(size, {});
  element.style.width = `${w}px`;
  element.style.height = `${h}px`;
  const crease = creaseOf(size);
  if (crease) {
    element.dataset.crease = crease;
  } else {
    delete element.dataset.crease;
  }
}

/** Card a on the table, on a side of that size, with a shade, a picture and a status tab. */
function placeCard(size: Size): { app: HTMLElement; element: HTMLElement } {
  const app = document.createElement('div');
  app.className = 'app';
  const surface = box('surface', { left: 0, top: 0, width: 800, height: 800 });
  const element = box('card', { left: 40, top: 20, width: 0, height: 0 });
  element.dataset.id = 'a';
  element.style.zIndex = '7';
  for (const className of ['shade', 'picture', 'statuses']) {
    element.append(Object.assign(document.createElement('div'), { className }));
  }
  draw(element, size);
  surface.append(element);
  app.append(surface);
  document.body.append(app);
  return { app, element };
}

function table(cards: CardView[]): TableView {
  return { cards, piles: [], stages: [] } as unknown as TableView;
}

const FLIP: Anim = { kind: 'flip', id: 'a' };

/** Turns card a over from a side to the other; redraw changes what else the new view draws. */
async function turnOver(
  from: Size,
  to: Size,
  {
    anims = [FLIP],
    before = () => {},
    redraw = () => {},
  }: {
    anims?: Anim[];
    before?: (element: HTMLElement) => void;
    redraw?: (element: HTMLElement) => void;
  } = {},
) {
  const { app, element } = placeCard(from);
  before(element);
  const view = table([card('a')]);
  const playing = motion.animate(app, anims, { before: view, after: view }, 1);
  draw(element, to);
  redraw(element);
  await playing;
  return { app, element, style: element.style.cssText };
}

/** The copies of a side drawn on the table, in order. */
function copies(): HTMLElement[] {
  return [...document.querySelectorAll<HTMLElement>('.surface .card[aria-hidden="true"]')];
}

/** What plays on an element on that property. */
function playedOn(element: Element | null | undefined, property: string): Played[] {
  return played.filter(
    (animation) =>
      animation.element === element &&
      animation.keyframes.some((frame) => frame[property] !== undefined),
  );
}

/** What the sides of a card open at that size play, out of or back to a portrait card. */
function expectedFold(size: 'dland' | 'dstd') {
  return foldFrames(
    size === 'dland' ? 'vertical' : 'horizontal',
    cardBox(size, {}),
    cardBox('std', {}),
    FLIP_PERSPECTIVE,
  );
}

/** Expects the three sides to play the fold, each on its element. */
function expectFolds(
  size: 'dland' | 'dstd',
  direction: PlaybackDirection,
  sides: { base: HTMLElement; cover: HTMLElement; leaf: HTMLElement },
): void {
  const fold = expectedFold(size);
  const [base] = playedOn(sides.base, 'clipPath');
  const [cover] = playedOn(sides.cover, 'transform');
  const [leaf] = playedOn(sides.leaf, 'transform');
  expect(base?.keyframes).toEqual(fold.base);
  expect(cover?.keyframes).toEqual(fold.cover);
  expect(leaf?.keyframes).toEqual(fold.leaf);
  expect(sides.leaf.style.clipPath).toBe(fold.leafClip);
  expect(playedOn(sides.cover, 'transformOrigin')[0]?.keyframes).toEqual([
    { transformOrigin: fold.coverOrigin },
    { transformOrigin: fold.coverOrigin },
  ]);
  for (const animation of [base, cover, leaf]) {
    expect(animation?.options).toMatchObject({ duration: fold.duration, direction });
  }
}

describe.each(['dland', 'dstd'] as const)('a %s card turned over on the table', (size) => {
  const duration = size === 'dland' ? 480 : 660;

  it('opens, its old side the cover', async () => {
    const { element } = await turnOver('std', size);
    const [cover, leaf] = copies() as [HTMLElement, HTMLElement];
    expect(copies()).toHaveLength(2);
    expectFolds(size, 'normal', { base: element, cover, leaf });
    expect(cover.style.width).toBe('112px');
    expect(leaf.style.width).toBe(element.style.width);
  });

  it('closes back, the same way in reverse, its new side the cover', async () => {
    const { element } = await turnOver(size, 'std');
    const [base, leaf] = copies() as [HTMLElement, HTMLElement];
    expect(copies()).toHaveLength(2);
    expectFolds(size, 'reverse', { base, cover: element, leaf });
    // Under the closing card, which its copies follow on the page; the leaf swings over it.
    expect(base.style.zIndex).toBe('6');
    expect(leaf.style.zIndex).toBe('7');
  });

  it('is lifted as one over the whole motion', async () => {
    const { element } = await turnOver('std', size);
    for (const side of [element, ...copies()]) {
      const [lift] = playedOn(side, 'scale');
      expect(lift?.keyframes.map(({ scale }) => scale)).toEqual(['1', '1.06', '1']);
      expect(lift?.options.duration).toBe(duration);
      expect(playedOn(side.querySelector('.shade'), 'translate')).toHaveLength(1);
    }
  });

  it('is turning until it lies flat, and leaves nothing behind', async () => {
    const { element, style } = await turnOver('std', size);
    expect(motion.isTurning('a')).toBe(true);
    const [turn] = playedOn(element, 'clipPath');
    expect(turn?.options.duration).toBe(duration);

    turn?.finish();
    await vi.waitFor(() => expect(copies()).toEqual([]));
    expect(motion.isTurning('a')).toBe(false);
    expect(element.style.cssText).toBe(style);
  });

  it('is turning until it is closed, and leaves nothing behind', async () => {
    const { element, style } = await turnOver(size, 'std');
    expect(motion.isTurning('a')).toBe(true);
    const [turn] = playedOn(element, 'transform');
    expect(turn?.options.duration).toBe(duration);

    turn?.finish();
    await vi.waitFor(() => expect(copies()).toEqual([]));
    expect(motion.isTurning('a')).toBe(false);
    expect(element.style.cssText).toBe(style);
  });

  it.each([
    ['opening', 'std', size],
    ['closing', size, 'std'],
  ] as const)('stopped while %s, it leaves nothing behind', async (_, from, to) => {
    const { element, style } = await turnOver(from, to);
    motion.stop();
    expect(copies()).toEqual([]);
    expect(motion.isTurning('a')).toBe(false);
    expect(played.every(({ cancelled }) => cancelled)).toBe(true);
    expect(element.style.cssText).toBe(style);
  });
});

it('the copies are pictures only, and the card holds no last frame', async () => {
  const { element } = await turnOver('std', 'dland');
  for (const copy of copies()) {
    expect(copy.hasAttribute('data-id')).toBe(false);
    expect(copy.style.pointerEvents).toBe('none');
  }
  for (const { element: target, options } of played) {
    const held = element.contains(target) ? 'none' : 'forwards';
    expect(options.fill).toBe(held);
  }
});

it('the base takes its shadow and its tabs over from the cover', async () => {
  const { element } = await turnOver('std', 'dland');
  const fold = expectedFold('dland');
  const shades = playedOn(element.querySelector('.shade'), 'opacity');
  expect(shades.map(({ keyframes }) => keyframes)).toEqual([fold.baseShade]);
  const tabs = playedOn(element.querySelector('.statuses'), 'opacity');
  expect(tabs.map(({ keyframes }) => keyframes)).toEqual([fold.baseCounters]);
  expect(playedOn(element.querySelector('.picture'), 'opacity')).toEqual([]);
});

it('a change glows around both halves of the opening card', async () => {
  const { element } = await turnOver('std', 'dland', {
    anims: [FLIP, { kind: 'glow', id: 'a', color: 1 }],
  });
  const [cover, leaf] = copies();
  expect(playedOn(element, 'boxShadow')).toHaveLength(1);
  expect(playedOn(leaf, 'boxShadow')).toHaveLength(1);
  expect(playedOn(cover, 'boxShadow')).toEqual([]);
});

it('the arrows follow a closing card only', async () => {
  const closing = await turnOver('dland', 'std');
  expect(motion.moving).toBe(true);
  motion.stop();
  closing.app.remove();
  await turnOver('std', 'dland');
  expect(motion.moving).toBe(false);
});

describe('a card turned over as any card', () => {
  const edgeOn = `${FLIP_PERSPECTIVE} rotateY(90deg)`;
  const flat = `${FLIP_PERSPECTIVE} rotateY(0deg)`;

  /** Expects the card to turn about its vertical axis over 360 ms, its old side turning away. */
  function expectFlips(element: HTMLElement): void {
    const [turn] = playedOn(element, 'transform');
    expect(turn?.keyframes).toEqual([
      { transform: edgeOn, offset: 0 },
      { transform: edgeOn, offset: 0.5, easing: 'ease-out' },
      { transform: flat, offset: 1 },
    ]);
    expect(turn?.options.duration).toBe(360);
    // Held edge-on while its old side turns away, it is not drawn.
    const [hidden] = playedOn(element, 'opacity');
    expect(hidden?.keyframes).toEqual([{ opacity: 0 }, { opacity: 0 }]);
    expect(hidden?.options).toEqual({ duration: 180 });
    expect(copies()).toHaveLength(1);
    expect(played.some(({ keyframes }) => keyframes[0]?.clipPath !== undefined)).toBe(false);
  }

  it.each([
    ['neither side is double', 'std', 'std'],
    ['both sides are double', 'dland', 'dland'],
  ] as const)('%s', async (_, from, to) => {
    const { element } = await turnOver(from, to);
    expectFlips(element);
  });

  it('exhausted before', async () => {
    const { element } = await turnOver('std', 'dland', {
      before: (side) => side.classList.add('exhausted'),
      redraw: (side) => side.classList.remove('exhausted'),
    });
    expectFlips(element);
  });

  it('exhausted after', async () => {
    const { element } = await turnOver('dland', 'std', {
      redraw: (side) => side.classList.add('exhausted'),
    });
    expectFlips(element);
  });

  it('sliding meanwhile', async () => {
    const from = { zone: 'table', x: 40, y: 20 } as const;
    const { element } = await turnOver('std', 'dland', {
      anims: [{ kind: 'move', id: 'a', from, to: { ...from, x: 240 } }, FLIP],
      redraw: (side) => {
        side.style.left = '240px';
      },
    });
    expectFlips(element);
  });

  it('settling meanwhile', async () => {
    const { element } = await turnOver('std', 'dland', {
      anims: [{ kind: 'settle', id: 'a' }, FLIP],
    });
    expectFlips(element);
  });

  it('with no old side, only turning in', async () => {
    const { app, element } = placeCard('dland');
    element.remove();
    const playing = motion.animate(
      app,
      [FLIP],
      { before: table([]), after: table([card('a')]) },
      1,
    );
    app.querySelector('.surface')?.append(element);
    await playing;
    const [turn] = playedOn(element, 'transform');
    expect(turn?.keyframes).toEqual([{ transform: edgeOn }, { transform: flat }]);
    expect(turn?.options.duration).toBe(180);
    expect(playedOn(element, 'opacity')).toEqual([]);
    expect(copies()).toEqual([]);
  });
});
