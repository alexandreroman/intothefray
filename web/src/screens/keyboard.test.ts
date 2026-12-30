// The on-screen keyboard of a phone or a tablet. jsdom applies no stylesheet, so the rules
// themselves are checked.
import { cssRule, tokensCss } from '../styles/tokens.testing';
import dialogSource from '../components/Dialog.svelte?raw';

describe('dialogs and the on-screen keyboard', () => {
  it('lays the backdrop over the part of the window the user sees, above the keyboard', () => {
    const backdrop = cssRule(dialogSource, '.backdrop');

    expect(backdrop).toContain('top: var(--visible-top, 0px);');
    expect(backdrop).toContain('height: var(--visible-height, 100%);');
    expect(backdrop).not.toContain('inset: 0;');
  });

  it('keeps a wide box within the part of the window the user sees', () => {
    expect(cssRule(dialogSource, '.box.wide')).toContain(
      'max-height: min(88vh, calc(var(--visible-height, 100vh) - 32px));',
    );
  });
});

describe('text fields on a touch screen', () => {
  it('are at least 16 px, so that iOS does not zoom into them', () => {
    expect(tokensCss).toMatch(
      new RegExp(
        String.raw`@media \(any-pointer: coarse\) \{\s*input\[type='text'\],\s*textarea,\s*select \{` +
          String.raw`\s*font-size: 16px !important;\s*\}\s*\}`,
      ),
    );
  });
});
