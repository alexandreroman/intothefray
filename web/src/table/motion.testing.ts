// Test helpers for the motions of the table: jsdom lays nothing out, so each element is placed by its
// style, which fakeRect reads back.

/** An element of the page, placed by its style (see fakeRect). */
export function box(
  className: string,
  at: { left: number; top: number; width: number; height: number },
): HTMLElement {
  const element = document.createElement('div');
  element.className = className;
  element.style.left = `${at.left}px`;
  element.style.top = `${at.top}px`;
  element.style.width = `${at.width}px`;
  element.style.height = `${at.height}px`;
  return element;
}

/** Stands in for getBoundingClientRect: the box an element's style gives it, 0 for a side it does not set. */
export function fakeRect(this: HTMLElement): DOMRect {
  const left = Number.parseFloat(this.style.left) || 0;
  const top = Number.parseFloat(this.style.top) || 0;
  const width = Number.parseFloat(this.style.width) || 0;
  const height = Number.parseFloat(this.style.height) || 0;
  return { left, top, width, height, right: left + width, bottom: top + height } as DOMRect;
}
