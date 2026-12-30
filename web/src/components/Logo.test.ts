import { render, screen } from '@testing-library/svelte';
import Logo from './Logo.svelte';

describe('Logo', () => {
  it.each(['horizontal', 'stacked'] as const)(
    'shows the mark and the wordmark when %s',
    (variant) => {
      render(Logo, { variant, size: 28 });

      const logo = screen.getByRole('img', { name: 'Into the Fray' });
      expect(logo.querySelector('svg')).not.toBeNull();
      expect(logo.textContent?.replace(/\s+/g, ' ').trim()).toBe('INTO THE FRAY');
    },
  );

  it('shows the mark alone, at its size', () => {
    render(Logo, { variant: 'mark', size: 40 });

    const logo = screen.getByRole('img', { name: 'Into the Fray' });
    expect(logo.textContent?.trim()).toBe('');
    expect(logo.querySelector('svg')?.getAttribute('width')).toBe('40');
  });

  it('takes its size in em of the inherited font size when it has none', () => {
    render(Logo, { variant: 'mark' });

    const logo = screen.getByRole('img', { name: 'Into the Fray' });
    expect(logo.style.fontSize).toBe('');
    expect(logo.querySelector('svg')?.getAttribute('width')).toBe('1em');
  });

  it('is one image: its parts are hidden from assistive technologies', () => {
    render(Logo, { variant: 'stacked', size: 120 });

    const logo = screen.getByRole('img', { name: 'Into the Fray' });
    expect(logo.querySelector('svg')?.getAttribute('aria-hidden')).toBe('true');
    expect(logo.querySelector('.words')?.getAttribute('aria-hidden')).toBe('true');
  });

  it.each([
    { variant: 'horizontal', sparks: 0 },
    { variant: 'stacked', sparks: 1 },
    { variant: 'mark', sparks: 1 },
  ] as const)('draws $sparks spark(s) when $variant', ({ variant, sparks }) => {
    const { container } = render(Logo, { variant });
    expect(container.querySelectorAll('.spark')).toHaveLength(sparks);
  });

  it('gives each logo its own clip paths', () => {
    render(Logo, { size: 28 });
    render(Logo, { size: 28 });

    const logos = screen.getAllByRole('img', { name: 'Into the Fray' });
    const ids = logos.flatMap((logo) =>
      [...logo.querySelectorAll('clipPath')].map((clip) => clip.id),
    );
    expect(ids).toHaveLength(4);
    expect(new Set(ids).size).toBe(4);
    // Each half is cut by a clip path of its own logo.
    for (const logo of logos) {
      for (const half of logo.querySelectorAll('rect')) {
        const id = half.getAttribute('clip-path')?.match(/^url\(#(.+)\)$/)?.[1];
        expect(logo.querySelector(`clipPath[id="${id}"]`)).not.toBeNull();
      }
    }
  });
});
