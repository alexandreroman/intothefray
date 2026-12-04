import { setPref } from './prefs';
import { saveTheme, storedTheme } from './theme';

describe('stored theme', () => {
  it('is official when none is stored', () => {
    expect(storedTheme()).toBe('official');
  });

  it('reads back a saved theme', () => {
    saveTheme('space');
    expect(storedTheme()).toBe('space');
  });

  // A player's storage may hold the key of a retired theme.
  it('falls back to official for an unknown theme', () => {
    setPref('itf-theme', 'felt');
    expect(storedTheme()).toBe('official');
  });
});
