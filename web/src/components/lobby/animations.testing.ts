// Test helpers for the animations of the lobby's boxes. jsdom has no Web Animations: a mock stands in.

/** Stands in for Element.animate: each animation finishes on the next task. */
export const animate = vi.fn(() => {
  const animation = { onfinish: null as (() => void) | null, cancel: () => {}, effect: null };
  setTimeout(() => animation.onfinish?.());
  return animation as unknown as Animation;
});

/** Plays every animation of the calling describe's tests through the animate mock. */
export function mockAnimations(): void {
  const originalAnimate = Element.prototype.animate;

  beforeEach(() => {
    Element.prototype.animate = animate;
  });

  afterEach(() => {
    Element.prototype.animate = originalAnimate;
    animate.mockClear();
  });
}

/** The elements that played an animation of the given length, in the order they started. */
export function animated(duration: number): Element[] {
  return animate.mock.calls.flatMap((call: unknown[], i) => {
    const options = call[1] as KeyframeAnimationOptions | undefined;
    return options?.duration === duration ? [animate.mock.contexts[i] as Element] : [];
  });
}

/** Lets every pending intro start, so that one that did not shows as such. */
export async function settle(): Promise<void> {
  await new Promise((resolve) => setTimeout(resolve));
}
