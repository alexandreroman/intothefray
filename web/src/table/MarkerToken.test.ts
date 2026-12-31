import markerSource from './MarkerToken.svelte?raw';

describe('MarkerToken', () => {
  it('grows and glides aside at once under reduced motion', () => {
    expect(markerSource).toMatch(
      /@media \(prefers-reduced-motion: reduce\) \{\s*\.marker \{\s*transition: none;\s*\}\s*\}/,
    );
  });
});
