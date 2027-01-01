// The geometry of a double-size card opening: where its keyframes draw each side, seen from above.
import { creaseOf, foldBetween, foldFrames, type Crease, type Fold } from './fold';
import { box } from './motion.testing';

type Vector = [x: number, y: number, z: number];

const PERSPECTIVE = 'perspective(700px)';
const STD = { w: 112, h: 157 };
const LAND = { w: 157, h: 112 };
const DLAND = { w: 224, h: 157 };
const DSTD = { w: 157, h: 224 };

function radians(degrees: number): number {
  return (degrees * Math.PI) / 180;
}

/** Applies one CSS transform function to a point. */
function applied(name: string, args: number[], [x, y, z]: Vector): Vector {
  const [first = 0, second = 0] = args;
  const cos = Math.cos(radians(first));
  const sin = Math.sin(radians(first));
  switch (name) {
    case 'perspective': {
      const nearer = first / (first - z);
      return [x * nearer, y * nearer, z];
    }
    case 'translate':
      return [x + first, y + second, z];
    case 'rotate':
      return [x * cos - y * sin, x * sin + y * cos, z];
    case 'rotateX':
      return [x, y * cos - z * sin, y * sin + z * cos];
    case 'rotateY':
      return [x * cos + z * sin, y, -x * sin + z * cos];
    default:
      throw new Error(`Unexpected transform function: ${name}`);
  }
}

/** Where a transform about an origin draws a point of a side's box. */
function drawnAt(
  transform: string,
  origin: { x: number; y: number },
  x: number,
  y: number,
): Vector {
  const functions = [...transform.matchAll(/(\w+)\(([^)]*)\)/g)].map(([, name, args]) => ({
    name: name ?? '',
    args: (args ?? '').split(',').map(Number.parseFloat),
  }));
  // The last function of the list applies first.
  const [px, py, pz] = functions.reduceRight<Vector>(
    (point, { name, args }) => applied(name, args, point),
    [x - origin.x, y - origin.y, 0],
  );
  return [px + origin.x, py + origin.y, pz];
}

/** The box a side shows in, and how near the viewer it comes, at one of its keyframes. */
function shown(
  frame: Keyframe | undefined,
  side: { w: number; h: number },
  origin: { x: number; y: number },
): { left: number; top: number; right: number; bottom: number; near: number } {
  const corners = [
    [0, 0],
    [side.w, 0],
    [0, side.h],
    [side.w, side.h],
  ].map(([x = 0, y = 0]) => drawnAt(String(frame?.transform), origin, x, y));
  const of = (axis: 0 | 1 | 2) => corners.map((corner) => corner[axis]);
  // Free of the rounding of the sines.
  const round = (value: number) => Math.round(value * 1000) / 1000 + 0;
  return {
    left: round(Math.min(...of(0))),
    top: round(Math.min(...of(1))),
    right: round(Math.max(...of(0))),
    bottom: round(Math.max(...of(1))),
    near: round(Math.max(...of(2))),
  };
}

/** The middle of the crease, which both the open card and the cover turn about. */
function creaseMiddle(fold: Fold): { x: number; y: number } {
  const [x = 0, y = 0] = fold.coverOrigin.split(' ').map(Number.parseFloat);
  return { x, y };
}

function flatBox(left: number, top: number, side: { w: number; h: number }) {
  return { left, top, right: left + side.w, bottom: top + side.h, near: 0 };
}

const CASES: {
  name: string;
  crease: Crease;
  open: { w: number; h: number };
  cover: { w: number; h: number };
  half: { w: number; h: number };
  quarter: boolean;
}[] = [
  { name: 'dland', crease: 'vertical', open: DLAND, cover: STD, half: STD, quarter: false },
  { name: 'dstd', crease: 'horizontal', open: DSTD, cover: STD, half: LAND, quarter: true },
  {
    name: 'dstd out of a landscape card',
    crease: 'horizontal',
    open: DSTD,
    cover: LAND,
    half: LAND,
    quarter: false,
  },
  {
    name: 'dstd at the scale of dock mode',
    crease: 'horizontal',
    open: { w: 94.2, h: 134.4 },
    cover: { w: 67.2, h: 94.2 },
    half: { w: 94.2, h: 67.2 },
    quarter: true,
  },
];

describe.each(CASES)('a card opening: $name', ({ crease, open, cover, half, quarter }) => {
  const fold = foldFrames(crease, open, cover, PERSPECTIVE);
  const origin = creaseMiddle(fold);

  it('turns about the middle of the open card', () => {
    expect(origin).toEqual({ x: open.w / 2, y: open.h / 2 });
  });

  it('starts with the cover on the box of the old card', () => {
    expect(shown(fold.cover[0], cover, origin)).toEqual(flatBox(0, 0, cover));
  });

  it('swings the cover from flat over the first half up to edge-on, toward the viewer', () => {
    const [flat, edgeOn, held] = quarter ? fold.cover.slice(1) : fold.cover;
    expect(shown(flat, cover, origin)).toEqual(flatBox(0, 0, half));
    const seen = shown(edgeOn, cover, origin);
    expect(crease === 'vertical' ? seen.right - seen.left : seen.bottom - seen.top).toBe(0);
    expect(seen.near).toBeCloseTo(crease === 'vertical' ? half.w : half.h);
    expect(held?.transform).toBe(edgeOn?.transform);
  });

  it('lands the leaf flat on its half, from edge-on, toward the viewer', () => {
    const [edgeOn, , leaves, flat] = fold.leaf;
    const seen = shown(edgeOn, open, origin);
    expect(crease === 'vertical' ? seen.right - seen.left : seen.bottom - seen.top).toBe(0);
    // Its own half, past the crease, stands up toward the viewer.
    const edge = drawnAt(String(edgeOn?.transform), origin, open.w, open.h);
    expect(edge[2]).toBeCloseTo(crease === 'vertical' ? half.w : half.h);
    expect(leaves?.transform).toBe(edgeOn?.transform);
    expect(shown(flat, open, origin)).toEqual(flatBox(0, 0, open));
  });

  it('hands over from the cover to the leaf when both are edge-on, half way through the swing', () => {
    const edgeOnAt = (fold.duration - 240) / fold.duration;
    expect(fold.duration).toBe(quarter ? 660 : 480);
    expect(fold.cover.at(-2)?.offset).toBeCloseTo(edgeOnAt);
    expect(fold.leaf[1]?.offset).toBeCloseTo(edgeOnAt);
  });
});

describe.each(CASES)('the sides seen as a card opens: $name', ({ crease, open, cover }) => {
  const fold = foldFrames(crease, open, cover, PERSPECTIVE);
  const edgeOnAt = (fold.duration - 240) / fold.duration;

  /** Whether a side is drawn at each of its keyframes, before and after the cover hands over to the leaf. */
  function seen(frames: Keyframe[]): { before: unknown[]; after: unknown[] } {
    const switchAt = frames.findIndex(({ opacity }) => opacity !== frames[0]?.opacity);
    // A hard switch: two keyframes at the same offset, either way the motion plays.
    expect(frames[switchAt - 1]?.offset).toBeCloseTo(edgeOnAt);
    expect(frames[switchAt]?.offset).toBe(frames[switchAt - 1]?.offset);
    const opacities = frames.map(({ opacity }) => opacity);
    return { before: opacities.slice(0, switchAt), after: opacities.slice(switchAt) };
  }

  it('draws the cover until it is edge-on only', () => {
    const { before, after } = seen(fold.cover);
    expect(new Set(before)).toEqual(new Set([1]));
    expect(new Set(after)).toEqual(new Set([0]));
  });

  it('draws the leaf from edge-on only', () => {
    const { before, after } = seen(fold.leaf);
    expect(new Set(before)).toEqual(new Set([0]));
    expect(new Set(after)).toEqual(new Set([1]));
  });
});

describe('the halves of an open card', () => {
  it('are cut along a vertical crease, with room around the other edges', () => {
    const fold = foldFrames('vertical', DLAND, STD, PERSPECTIVE);
    expect(fold.leafClip).toBe('inset(-80px -80px -80px 50%)');
    expect(fold.base).toEqual([
      { clipPath: 'inset(-80px 50% -80px -80px)', offset: 0 },
      { clipPath: 'inset(-80px 50% -80px -80px)', offset: 1 },
    ]);
  });

  it('are cut along a horizontal crease, the first one out of sight until the cover lies over it', () => {
    const fold = foldFrames('horizontal', DSTD, STD, PERSPECTIVE);
    expect(fold.leafClip).toBe('inset(50% -80px -80px -80px)');
    const swingsAt = 180 / 660;
    expect(fold.base).toEqual([
      { clipPath: 'inset(0px 0px 100% 0px)', offset: 0 },
      { clipPath: 'inset(0px 0px 100% 0px)', offset: swingsAt },
      { clipPath: 'inset(-80px -80px 50% -80px)', offset: swingsAt },
      { clipPath: 'inset(-80px -80px 50% -80px)', offset: 1 },
    ]);
  });
});

describe('creaseOf', () => {
  it('folds the double sizes only', () => {
    expect(creaseOf('dland')).toBe('vertical');
    expect(creaseOf('dstd')).toBe('horizontal');
    expect(creaseOf('std')).toBeUndefined();
    expect(creaseOf('land')).toBeUndefined();
  });
});

describe('foldBetween', () => {
  function side(size: { w: number; h: number }, crease?: Crease, left = 40): HTMLElement {
    const element = box('card', { left, top: 20, width: size.w, height: size.h });
    if (crease) {
      element.dataset.crease = crease;
    }
    return element;
  }

  it('opens into a double side, and closes out of it', () => {
    const fold = foldFrames('vertical', DLAND, STD, PERSPECTIVE);
    const [std, dland] = [side(STD), side(DLAND, 'vertical')];
    expect(foldBetween(std, dland, PERSPECTIVE)).toEqual({ opens: true, fold });
    expect(foldBetween(dland, std, PERSPECTIVE)).toEqual({ opens: false, fold });
  });

  it('does not fold when both sides are double, or neither is', () => {
    expect(foldBetween(side(STD), side(STD), PERSPECTIVE)).toBeNull();
    const [dland, dstd] = [side(DLAND, 'vertical'), side(DSTD, 'horizontal')];
    expect(foldBetween(dland, dstd, PERSPECTIVE)).toBeNull();
  });

  it('does not tell a double side by its size', () => {
    expect(foldBetween(side(STD), side(DLAND), PERSPECTIVE)).toBeNull();
  });

  it('does not fold a card exhausted before or after', () => {
    const exhausted = side(STD);
    exhausted.classList.add('exhausted');
    expect(foldBetween(exhausted, side(DLAND, 'vertical'), PERSPECTIVE)).toBeNull();
    expect(foldBetween(side(DLAND, 'vertical'), exhausted, PERSPECTIVE)).toBeNull();
  });

  it('does not fold a card drawn elsewhere on its other side', () => {
    expect(foldBetween(side(STD), side(DLAND, 'vertical', 60), PERSPECTIVE)).toBeNull();
  });
});
