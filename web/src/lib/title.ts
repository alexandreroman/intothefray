import { APP_NAME, TITLES, type PageName } from './pages';

/**
 * The browser tab title of a page. A set instance name follows the app name in parentheses: it
 * tells instances apart, such as one per branch; a blank one leaves the title as is. The game page
 * is named after its game's title ("Rhino · Into the Fray") once it is known.
 */
export function appTitle(
  page: PageName,
  instance: string | undefined,
  game?: string | null,
): string {
  const name = (instance ?? '').trim();
  const appName = name === '' ? APP_NAME : `${APP_NAME} (${name})`;
  if (page === 'game' && game) {
    return `${game} · ${appName}`;
  }
  return TITLES[page].replaceAll(APP_NAME, appName);
}
