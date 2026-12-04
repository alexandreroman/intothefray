/**
 * The parts of a game's title: the villain in play, then the scenario unless it has the villain's
 * name ("Norman Osborn", "Risky Business"; "Rhino"); the scenario alone without a villain.
 */
export function titleParts(scenario: string, villain: string | undefined): string[] {
  const name = villain?.trim() ?? '';
  if (name === '') {
    return [scenario];
  }
  if (sameName(name, scenario)) {
    return [name];
  }
  return [name, scenario];
}

/** Whether two names are the same, case and surrounding spaces aside. */
function sameName(a: string, b: string): boolean {
  return a.trim().toLocaleLowerCase() === b.trim().toLocaleLowerCase();
}
