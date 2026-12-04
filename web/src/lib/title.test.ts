import { appTitle } from './title';

describe('appTitle', () => {
  it('is the page title without an instance', () => {
    expect(appTitle('home', undefined)).toBe(
      'Into the Fray · Play Marvel Champions in your browser',
    );
    expect(appTitle('about', undefined)).toBe('About · Into the Fray');
    expect(appTitle('options', undefined)).toBe('Options · Into the Fray');
    expect(appTitle('game', undefined)).toBe('Game · Into the Fray');
  });

  it('is the page title for an empty or blank instance', () => {
    expect(appTitle('about', '')).toBe('About · Into the Fray');
    expect(appTitle('about', '  \t ')).toBe('About · Into the Fray');
  });

  it('shows a set instance in parentheses after the app name, trimmed', () => {
    expect(appTitle('home', '  action-bar-ux-review \n')).toBe(
      'Into the Fray (action-bar-ux-review) · Play Marvel Champions in your browser',
    );
    expect(appTitle('game', 'seo')).toBe('Game · Into the Fray (seo)');
  });

  it('names a game after its title, with or without an instance', () => {
    expect(appTitle('game', undefined, 'Rhino')).toBe('Rhino · Into the Fray');
    expect(appTitle('game', 'seo', 'Norman Osborn / Risky Business')).toBe(
      'Norman Osborn / Risky Business · Into the Fray (seo)',
    );
  });

  it('is the game page title while the game has no title', () => {
    expect(appTitle('game', undefined, null)).toBe('Game · Into the Fray');
    expect(appTitle('game', 'seo', '')).toBe('Game · Into the Fray (seo)');
  });

  it('ignores a game title on any other page', () => {
    expect(appTitle('about', undefined, 'Rhino')).toBe('About · Into the Fray');
  });
});
