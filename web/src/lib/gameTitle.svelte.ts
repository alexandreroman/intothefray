// The title of the game the table shows, which the tab title takes (App.svelte): the table sets it
// while it shows, and clears it when it goes.

/** "Norman Osborn / Risky Business"; null while no table shows or its title is unknown. */
export const gameTitle = $state<{ current: string | null }>({ current: null });
