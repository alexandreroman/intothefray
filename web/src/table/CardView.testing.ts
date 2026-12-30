// Test helpers of CardView, in and out of dock mode: the card it draws, its face and its element.

import type { CardView as TableCard, PackFace } from '../lib/types';
import { card } from './fixtures.testing';

/** Seat 0's Spider-Man on the table, away from its origin. */
export function tableCard(extra: Partial<TableCard> = {}): TableCard {
  return card('c1', { code: '01001a', x: 120, y: 40, z: 7, ...extra });
}

/** The face of a standard hero card. */
export function face(extra: Partial<PackFace> = {}): PackFace {
  return { name: 'Spider-Man', type: 'hero', size: 'std', images: ['spidey.png'], ...extra };
}

/** The element of the card drawn. */
export function cardElement(container: HTMLElement): HTMLElement {
  const el = container.querySelector<HTMLElement>('.card');
  if (!el) {
    throw new Error('no .card element');
  }
  return el;
}
