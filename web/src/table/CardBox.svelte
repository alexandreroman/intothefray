<!--
  The card box: Search, Look at top, Browse and the stage choice share one
  fixed-size box, three rows of 5:7 tiles on a window tall enough for them,
  two otherwise (boxRows), with the rest scrolling, a name filter and a
  footer. Its tiles are as wide as the raised hand's cards, at most
  180 px (`tileWidth`, boxGrid), in as many columns as the window holds, and
  the box is as wide as those columns. Under a mouse or a pen, the hovered
  tile's card zooms about its middle as the hand's hovered card pops, so that
  it reads: a copy drawn over the box, out of the grid that would clip it,
  while the tile at rest keeps the pointer; a finger zooms nothing. A tile
  the grid cuts takes no hover, and a scroll or a wheel over the grid puts
  the box back at rest until the pointer moves. A click, a tap or a right
  click on a pile tile opens its context menu at the pointer, over the box;
  in Look at top, tiles are reordered by dragging, with a live preview. The
  stage choice and the out-of-play piles list their cards by card number, the
  other piles top first. The box follows the view: cards that leave the pile
  leave the box.
  In dock mode (a phone) the box fills the screen: a one-line header, as many
  columns of tiles as fit, and the footer buttons side by side, three of them
  on two lines on a narrow one; no tile zooms.
-->
<script lang="ts">
  import { tick, untrack } from 'svelte';
  import { MediaQuery } from 'svelte/reactivity';
  import type { TransitionConfig } from 'svelte/transition';
  import Dialog from '../components/Dialog.svelte';
  import { byId } from '../lib/byId';
  import { overflowTip } from '../lib/overflowTip';
  import { releaseFocus } from '../lib/releaseFocus';
  import { TOUCH_MODE_QUERY } from '../lib/screen';
  import { scrollFade } from '../lib/scrollFade';
  import { matchesQuery } from '../lib/textFilter';
  import type {
    Action,
    CardView,
    PackFace,
    PileView,
    Point,
    SessionError,
    Size,
    View,
  } from '../lib/types';
  import {
    boxGrid,
    boxRows,
    canShuffleIn,
    CARD_RATIO,
    compareCardNumbers,
    pileTitle,
    shownWhole,
    stageFaceName,
    tileActions,
    type ScreenBox,
    type ShownBox,
    type TileAction,
  } from './boxes';
  import { isDeck, type ActionItem, type SetNames } from './actions';
  import CardFace from './CardFace.svelte';
  import ContextMenu from './ContextMenu.svelte';
  import { tileEntries, type ContextHeader } from './contextItems';
  import { dockMode } from './dockMode';
  import { modularAsideSet } from './seats';
  import { motionMs } from '../lib/motion';
  import { DRAG_THRESHOLD } from './drag';
  import { interaction, LANDING_MS } from './interaction.svelte';
  import { HOVER_POP_SCALE, isLandscape, isOutOfPlay } from './layout';
  import { ownerLook, ownSeats } from './seats';
  import './countPill.css';

  let {
    box,
    view,
    setNames,
    facesOf,
    englishName,
    sizeOf,
    readOnly,
    selected,
    act,
    lastError,
    onclose,
    tileWidth,
  }: {
    box: ShownBox;
    view: View;
    /** The encounter sets' names in the viewer's language: a modular set set aside whole goes by its set's. */
    setNames?: SetNames;
    /** Every face of a card, from the catalog; none while it loads. */
    facesOf: (card: CardView) => PackFace[];
    /** The English name of a card's face, which the filter matches too; undefined while unknown. */
    englishName: (card: CardView, face: number) => string | undefined;
    sizeOf: (card: CardView) => Size;
    /** A spectator's box: it shows the cards and offers nothing. */
    readOnly: boolean;
    /** The viewer's selected deck: a card of a pile that is not theirs is played to its row. */
    selected: number | null;
    act: (action: Action) => number | null;
    /** The server's last error: one answering the reorder sent drops its order. */
    lastError: SessionError | null;
    /** Closes the box; `shuffle` asks to shuffle the searched deck. */
    onclose: (shuffle: boolean) => void;
    /**
     * The tiles' width, in px: the raised hand's card, which boxGrid caps at 180 px. Unused in
     * dock mode, where the hand is no fan: the tiles then fill the screen's width.
     */
    tileWidth: number;
  } = $props();

  // A dragged tile within EDGE_SCROLL px of the grid's top or bottom scrolls it by SCROLL_STEP px a move.
  const EDGE_SCROLL = 40;
  const SCROLL_STEP = 12;
  const SLIDE_MS = 180;

  const dock = dockMode();

  interface Tile {
    /** The card id for a pile, "<card id>:<face>" for the stage choice. */
    key: string;
    card: CardView;
    face: number;
    name: string;
    /** The face's English name, else its shown one. */
    englishName: string;
    images: string[];
    landscape: boolean;
    /** "#3" (place in the pile, for a pile listed top first) or "On the table". */
    badge?: string;
    /** The stage face on the table. */
    shown: boolean;
  }

  const cardsById = $derived(byId(view.table?.cards ?? []));

  // Cards put at the bottom of their deck from this box leave it, though they stay in the pile.
  let sentDown = $state<string[]>([]);

  const pileCards = $derived(
    box.kind === 'pile' ? box.cards.filter((id) => !sentDown.includes(id)) : [],
  );

  function tilesOf(shown: ShownBox): Tile[] {
    if (shown.kind === 'stage') {
      const stage = shown.stage;
      const cards = stage.cards.flatMap((id) => cardsById.get(id) ?? []);
      // A stage's order tells nothing, so its tiles go by card number, but for a shuffled stage (Mansion Attack's
      // rooms): there, the order setup drew is the one players advance in. Each card's faces follow it, A before B.
      if (!stage.shuffled) {
        cards.sort(compareCardNumbers);
      }
      return cards.flatMap((card) =>
        facesOf(card).map((face, index) => {
          const onTable = card.id === stage.current && card.face === index;
          const name = stageFaceName(face, index);
          return {
            key: `${card.id}:${index}`,
            card,
            face: index,
            name,
            englishName: englishName(card, index) ?? name,
            images: face.images,
            landscape: isLandscape(face.size),
            badge: onTable ? 'On the table' : undefined,
            shown: onTable,
          };
        }),
      );
    }
    // The order of an out-of-play pile tells nothing: its tiles go by card number, with no place.
    const byNumber = isOutOfPlay(shown.pile);
    const pileTiles = pileCards.flatMap((id, index) => {
      const card = cardsById.get(id);
      if (!card) {
        return [];
      }
      const face = facesOf(card)[card.face];
      const name = face?.name ?? '';
      return [
        {
          key: id,
          card,
          face: card.face,
          name,
          englishName: englishName(card, card.face) ?? name,
          images: face?.images ?? [],
          landscape: face ? isLandscape(face.size) : false,
          badge: byNumber ? undefined : `#${index + 1}`,
          shown: false,
        },
      ];
    });
    return byNumber ? pileTiles.sort((a, b) => compareCardNumbers(a.card, b.card)) : pileTiles;
  }

  const tiles = $derived(tilesOf(box));

  let query = $state('');
  const matching = $derived(tiles.filter((t) => matchesQuery(query, [t.name, t.englishName])));

  const touchMode = new MediaQuery(TOUCH_MODE_QUERY);
  // A tablet: touch mode outside dock mode, as the table's `.app.tablet` class has it (Table.svelte).
  const tablet = $derived(touchMode.current && !dock.current);

  /**
   * In touch mode the box opens with the focus on itself, not in its filter: a focused text field would pop the
   * on-screen keyboard up over the cards. Focused before the dialog moves the focus in, which then leaves it there.
   * Only on open: a later switch of mode does not move the focus.
   */
  function keepKeyboardDown(filter: HTMLInputElement): void {
    if (untrack(() => touchMode.current)) {
      filter.closest<HTMLElement>('[role="dialog"]')?.focus({ focusVisible: false });
    }
  }

  // ---- The title ----

  // "Top N" keeps the number looked at, as cards leave.
  const lookedAt = untrack(() => (box.kind === 'pile' ? box.cards.length : 0));

  const title = $derived.by((): { main: string; aside?: string } => {
    if (box.kind === 'stage') {
      return { main: `${box.stage.label}:`, aside: 'choose the card to show' };
    }
    const label = pileTitle(box.pile, view, setNames);
    switch (box.mode) {
      case 'top':
        return { main: `Top ${lookedAt} of ${label}` };
      case 'search':
        return { main: `Search ${label}` };
      case 'browse':
        return { main: label };
    }
  });

  // The box's cards, shown in a pile's capsule after the title: a stage's cards, not their faces.
  const cardCount = $derived(box.kind === 'stage' ? box.stage.cards.length : pileCards.length);
  const cardCountWords = $derived(`${cardCount} ${cardCount === 1 ? 'card' : 'cards'}`);

  const titleText = $derived(title.aside ? `${title.main} ${title.aside}` : title.main);
  const fullTitle = $derived(`${titleText}, ${cardCountWords}`);

  // ---- Tile actions ----

  function actionsOf(tile: Tile): TileAction[] {
    if (readOnly || box.kind !== 'pile' || selected === null) {
      return [];
    }
    return tileActions(tile.card, box.pile, { view, selected, sizeOf });
  }

  function runAction(action: TileAction, tile: Tile): void {
    const sent = act(action.run());
    if (action.id === 'bottom' && sent !== null) {
      sentDown = [...sentDown, tile.card.id];
    }
  }

  function choose(tile: Tile): void {
    if (readOnly || tile.shown || box.kind !== 'stage') {
      return;
    }
    act({ kind: 'chooseStage', stage: box.stage.key, card: tile.card.id, face: tile.face });
    onclose(false);
  }

  // ---- Hover, the zoomed tile and the tile menu ----

  // The tile under the pointer, ringed as on the table.
  let hovered = $state<string | null>(null);

  /**
   * The tile a mouse or a pen hovers, its card drawn larger over it so that it reads: its key, the
   * box of its card on the screen at rest, and a number of its own, larger for every zoom, which
   * tells a card zooming in from the one it replaces.
   */
  interface Zoom {
    id: number;
    key: string;
    rect: DOMRect;
  }

  let zoom = $state.raw<Zoom | null>(null);
  let zoomCount = 0;

  // How long a zoomed card takes to pop or shrink back, in ms: .tile-zoom's transition.
  const ZOOM_MS = 180;

  // A zoomed card let go by a scroll of the grid goes at once: its shrink would play where its tile
  // no longer lies. Read by shrinkOut as the card goes.
  let dropZoomAtOnce = false;

  /**
   * A tile whose card the grid cuts takes no hover, neither ring nor zoom (shownWhole). A finger
   * hovers nothing: only a mouse or a pen zooms a tile, outside dock mode. The stage face on the
   * table zooms too, to be read, though it takes no ring: it cannot be chosen.
   */
  function enterTile(tile: Tile, event: PointerEvent): void {
    if (!isRealHover(event) || drag?.lifted || !grid) {
      return;
    }
    // Read first: the card's box and the part of the grid that shows.
    const rect = imageOf(tile.key)?.getBoundingClientRect();
    if (!rect || !shownWhole(rect, clientBox(grid))) {
      return;
    }
    if (event.pointerType !== 'touch' && !dock.current) {
      zoomCount += 1;
      zoom = { id: zoomCount, key: tile.key, rect };
      dropZoomAtOnce = false;
    }
    if (box.kind === 'stage' && tile.shown) {
      return;
    }
    hovered = tile.key;
  }

  /**
   * A pointer moving over a tile it has not hovered: the browser fires no enter on a tile the
   * pointer never left, such as one it rested on as the grid scrolled (restAfterScroll), or one cut
   * by the grid then scrolled into full view. Nothing changes over the tile already hovered.
   */
  function moveOverTile(tile: Tile, event: PointerEvent): void {
    if (hovered === tile.key || zoom?.key === tile.key) {
      return;
    }
    enterTile(tile, event);
  }

  function leaveTile(tile: Tile): void {
    if (hovered === tile.key) {
      hovered = null;
    }
    if (zoom?.key === tile.key) {
      zoom = null;
    }
  }

  // The zoomed card with its tile, as a list of one or none: a keyed each plays a card's
  // shrink as it goes, and drops it at once when the box closes.
  const zoomedCards = $derived.by(() => {
    const current = zoom;
    const tile = current ? shownTiles.find((t) => t.key === current.key) : undefined;
    return current && tile ? [{ ...current, tile }] : [];
  });

  // Once the grid is drawn again, the zoomed card is placed again over its tile: other players'
  // actions draw the tiles again without moving them, a filter or a reorder moves them. It is let go
  // once its tile no longer shows.
  $effect(() => {
    void shownTiles;
    untrack(() => {
      const current = zoom;
      if (current === null) {
        return;
      }
      const rect = imageOf(current.key)?.getBoundingClientRect();
      zoom = rect ? { ...current, rect } : null;
    });
  });

  /**
   * A zoomed card going shrinks back to its tile's size (`.leaving`), under the card zooming in its
   * place whatever their order in the page, and stays as long as its shrink plays; one let go by a
   * scroll goes at once (restAfterScroll).
   */
  function shrinkOut(node: Element): TransitionConfig {
    if (dropZoomAtOnce) {
      return { duration: 0 };
    }
    node.classList.add('leaving');
    return { duration: motionMs(ZOOM_MS) };
  }

  /**
   * A scroll of the grid, or a wheel over it (`at`, the pointer's place), puts the box back at
   * rest at once: no ring and no zoomed card, which goes without its shrink. Then the browser
   * reports the tile scrolled under the resting pointer as entered, at that very place: no tile is
   * hovered until the pointer moves (isRealHover, moveOverTile).
   */
  function restAfterScroll(at: { x: number; y: number }): void {
    pointer = { ...at };
    drawnAt = { ...at };
    dropZoomAtOnce = true;
    hovered = null;
    zoom = null;
  }

  /**
   * Any wheel over the grid rests it, even one at its end that scrolls nothing. Passive, so that
   * the scroll never waits for it: Svelte's own wheel handlers are not.
   */
  function restOnWheel(element: HTMLElement): () => void {
    const onWheel = (event: WheelEvent) => restAfterScroll({ x: event.clientX, y: event.clientY });
    element.addEventListener('wheel', onWheel, { passive: true });
    return () => element.removeEventListener('wheel', onWheel);
  }

  /** The part of the grid that shows, on the screen: its box less its border and scrollbar gutter. */
  function clientBox(element: HTMLElement): ScreenBox {
    const r = element.getBoundingClientRect();
    const left = r.left + element.clientLeft;
    const top = r.top + element.clientTop;
    return { left, top, right: left + element.clientWidth, bottom: top + element.clientHeight };
  }

  /** The tile whose context menu is open, and the point of the screen it opened at. */
  let tileMenu = $state.raw<{ key: string; at: Point } | null>(null);
  // The tile whose menu was open as the current press began: the press closes it (ContextMenu),
  // and the click it ends must not open it again.
  let menuAtPress: string | null = null;

  // Found again in every redraw: the menu goes with its card, or with its last action.
  const menuTile = $derived.by(() => {
    const open = tileMenu;
    const tile = open ? tiles.find((t) => t.key === open.key) : undefined;
    return tile && actionsOf(tile).length > 0 ? tile : null;
  });

  $effect(() => {
    if (tileMenu && !menuTile) {
      tileMenu = null;
    }
  });

  /** Before the open menu sees the press, in the capture phase of the window. */
  function onWindowPointerDown(): void {
    menuAtPress = tileMenu?.key ?? null;
  }

  /**
   * A click or a tap on a pile tile opens its menu at the pointer, unless it
   * ends a long touch press (iOS fires that click), or its press closed that
   * tile's menu; a tile without actions (a spectator's) opens nothing. The
   * click that ends a reorder never gets here (interaction.swallowNextClick).
   */
  function clickTile(tile: Tile, event: MouseEvent): void {
    if (menuAtPress === tile.key || interaction.isLongTouchClick(event)) {
      return;
    }
    openTileMenu(tile, { x: event.clientX, y: event.clientY });
  }

  /**
   * A right click opens the menu too, and never the browser's own. On touch, a
   * tap opens it: the contextmenu event a long touch fires (Android) opens nothing.
   */
  function rightClickTile(tile: Tile, event: MouseEvent): void {
    event.preventDefault();
    if (interaction.isTouchContextMenu(event)) {
      return;
    }
    openTileMenu(tile, { x: event.clientX, y: event.clientY });
  }

  function openTileMenu(tile: Tile, at: Point): void {
    if (actionsOf(tile).length > 0) {
      tileMenu = { key: tile.key, at };
    }
  }

  /**
   * The header of a tile's menu, in the pile owner's colour: the pile as the
   * box title names it, and the tile's place when it shows, over the card's
   * name ("Your deck · #3" over "Backflip").
   */
  function tileHeader(tile: Tile, pile: PileView): ContextHeader {
    const label = pileTitle(pile, view, setNames);
    const eyebrow = tile.badge ? `${label} · ${tile.badge}` : label;
    return {
      eyebrow,
      name: tile.name,
      color: ownerLook(view, pile.owner).color,
      label: `${tile.name}, ${eyebrow}`,
    };
  }

  /** A chosen entry runs its tile's action, once the menu is closed. */
  function runTileItem(item: ActionItem, tile: Tile): void {
    tileMenu = null;
    const action = actionsOf(tile).find((candidate) => candidate.id === item.id);
    if (action) {
      runAction(action, tile);
    }
  }

  let grid = $state<HTMLElement>();

  function imageOf(key: string): HTMLElement | null {
    return grid?.querySelector<HTMLElement>(`.tile[data-id="${key}"] .img`) ?? null;
  }

  // ---- The fixed size ----

  let windowWidth = $state(window.innerWidth);
  let windowHeight = $state(window.innerHeight);

  // The room the grid keeps for a classic scrollbar (scrollbar-gutter), in px; 0 with overlay
  // scrollbars, and in jsdom.
  let gutter = $state(0);

  /** The grid's tiles, the raised hand's card at most 180 px wide, in the columns that fit; none in dock mode. */
  const fitted = $derived(dock.current ? null : boxGrid(tileWidth, windowWidth, gutter));

  /**
   * The gutter is kept whether the grid scrolls or not; measured again as the window resizes: a
   * page zoom changes a classic scrollbar's width.
   */
  function measureGutter(element: HTMLElement): void {
    void windowWidth;
    gutter = element.offsetWidth - element.clientWidth;
  }

  /**
   * Three rows of 5:7 tiles on a window tall enough for them, else two
   * (boxRows), from the fitted tiles' width and the window's height only
   * (never from what the grid shows), so that every box opens at the same
   * size; the rest scrolls. On a short window the dialog's column, 88vh at
   * most, shrinks the two rows' scrolling grid to the room its header and
   * footer leave. In dock mode the box fills the screen, and the grid all the
   * room left in it.
   */
  let gridHeight = $state<number | null>(null);

  // Reruns as `fitted` changes, on every change of the window's width or of dock mode, and as the
  // window's height or touch mode changes.
  function sizeGrid(element: HTMLElement): void {
    if (fitted === null) {
      gridHeight = null;
      return;
    }
    // Read first: the window's height and touch mode are tracked even when the grid is not laid out yet.
    const rows = boxRows(fitted.tile, windowHeight, tablet);
    const style = getComputedStyle(element);
    const gap = parseFloat(style.columnGap);
    const padX = parseFloat(style.paddingLeft) + parseFloat(style.paddingRight);
    const padY = parseFloat(style.paddingTop) + parseFloat(style.paddingBottom);
    // Not laid out (tests): the stylesheet's height stays.
    if (element.clientWidth - padX <= 0) {
      return;
    }
    gridHeight = rows * fitted.tile * CARD_RATIO + (rows - 1) * gap + padY;
  }

  // ---- Reordering the top cards ----

  const movable = $derived(
    !readOnly && box.kind === 'pile' && box.mode === 'top' && isDeck(box.pile),
  );

  interface TileDrag {
    /** The pointer that drags: the others neither move the tile nor let go of it. */
    pointerId: number;
    key: string;
    start: { x: number; y: number };
    lifted: boolean;
    /** The tiles' keys in their new order, the dragged one in its slot. */
    order: string[];
    /** The key of the tile the dragged one goes before, null for the end. */
    before: string | null;
    ghost: { x: number; y: number; width: number; height: number; dx: number; dy: number };
    tile: Tile;
  }

  let drag = $state<TileDrag | null>(null);

  /**
   * The order sent to the server, shown until its new view arrives (for the
   * cards it was sent from), or the server refuses the action of that id.
   */
  let pending = $state.raw<{ order: string[]; from: readonly string[]; action: number } | null>(
    null,
  );
  // An answer that never comes: the box shows the server's order again.
  let pendingTimer: ReturnType<typeof setTimeout> | undefined;

  const pendingShown = $derived(
    pending !== null &&
      box.kind === 'pile' &&
      pending.from === box.cards &&
      lastError?.id !== pending.action,
  );

  const shownTiles = $derived.by((): Tile[] => {
    if (drag?.lifted) {
      const byKey = new Map(matching.map((t) => [t.key, t]));
      return drag.order.flatMap((key) => byKey.get(key) ?? []);
    }
    if (pending && pendingShown) {
      const order = pending.order;
      return [...matching].sort((a, b) => order.indexOf(a.key) - order.indexOf(b.key));
    }
    return matching;
  });

  // When other players' actions move the tiles, or the grid scrolls
  // (restAfterScroll), the browser reports the tile that lands under a
  // pointer at rest as entered, at the very spot the pointer rests: that is
  // not the viewer hovering it, and its ring would mark a card they did not
  // point at.
  let pointer = { x: NaN, y: NaN };
  let drawnAt = { x: NaN, y: NaN };

  $effect.pre(() => {
    void shownTiles;
    drawnAt = { ...pointer };
  });

  function isRealHover(event: PointerEvent): boolean {
    return !(event.clientX === drawnAt.x && event.clientY === drawnAt.y);
  }

  function press(tile: Tile, event: PointerEvent): void {
    if (!movable || drag || event.button !== 0) {
      return;
    }
    event.preventDefault();
    releaseFocus(event.currentTarget);
    drag = {
      pointerId: event.pointerId,
      key: tile.key,
      start: { x: event.clientX, y: event.clientY },
      lifted: false,
      order: shownTiles.map((t) => t.key),
      before: null,
      ghost: { x: 0, y: 0, width: 0, height: 0, dx: 0, dy: 0 },
      tile,
    };
  }

  async function onPointerMove(event: PointerEvent): Promise<void> {
    pointer = { x: event.clientX, y: event.clientY };
    if (!drag || event.pointerId !== drag.pointerId) {
      return;
    }
    if (!drag.lifted) {
      const distance = Math.hypot(event.clientX - drag.start.x, event.clientY - drag.start.y);
      if (distance < DRAG_THRESHOLD) {
        return;
      }
      const r = imageOf(drag.key)?.getBoundingClientRect();
      if (!r) {
        return;
      }
      drag.lifted = true;
      drag.before = drag.order[drag.order.indexOf(drag.key) + 1] ?? null;
      drag.ghost = {
        x: r.left,
        y: r.top,
        width: r.width,
        height: r.height,
        dx: drag.start.x - r.left,
        dy: drag.start.y - r.top,
      };
      hovered = null;
      zoom = null;
    }
    drag.ghost.x = event.clientX - drag.ghost.dx;
    drag.ghost.y = event.clientY - drag.ghost.dy;

    const before = slotBefore(drag.key, event.clientX, event.clientY);
    if (before !== undefined && before !== drag.before) {
      drag.before = before;
      await moveSlot(drag, before);
    }
    scrollNearEdges(event.clientY);
  }

  /**
   * The tile the dragged one would go before (null: after the last), from the
   * nearest tile on the pointer's row, or the nearest of all when no row is
   * under it; undefined when there is no other tile.
   */
  function slotBefore(key: string, x: number, y: number): string | null | undefined {
    const others = drag?.order.filter((k) => k !== key) ?? [];
    const placed = others.flatMap((k) => {
      const r = imageOf(k)?.getBoundingClientRect();
      return r ? [{ key: k, r }] : [];
    });
    const row = placed.filter((o) => y >= o.r.top - 10 && y <= o.r.bottom + 60);
    const pool = row.length > 0 ? row : placed;
    let best: { key: string; r: DOMRect; d: number } | null = null;
    for (const o of pool) {
      const centreX = o.r.left + o.r.width / 2;
      const centreY = o.r.top + o.r.height / 2;
      const d = Math.abs(x - centreX) + (row.length > 0 ? 0 : Math.abs(y - centreY));
      if (best === null || d < best.d) {
        best = { ...o, d };
      }
    }
    if (best === null) {
      return undefined;
    }
    const after = x > best.r.left + best.r.width / 2;
    if (!after) {
      return best.key;
    }
    return others[others.indexOf(best.key) + 1] ?? null;
  }

  /** Puts the dragged tile's slot before that tile, the others sliding aside (FLIP). */
  async function moveSlot(current: TileDrag, before: string | null): Promise<void> {
    const elements = [...(grid?.querySelectorAll<HTMLElement>('.tile') ?? [])];
    const first = new Map(elements.map((element) => [element, element.getBoundingClientRect()]));

    const order = current.order.filter((k) => k !== current.key);
    const at = before === null ? order.length : order.indexOf(before);
    order.splice(at, 0, current.key);
    current.order = order;
    await tick();

    for (const element of elements) {
      const a = first.get(element);
      if (!a || element.dataset.id === current.key || !element.isConnected) {
        continue;
      }
      const b = element.getBoundingClientRect();
      if (a.left !== b.left || a.top !== b.top) {
        // jsdom has no Web Animations.
        element.animate?.(
          [
            { transform: `translate(${a.left - b.left}px, ${a.top - b.top}px)` },
            { transform: 'none' },
          ],
          { duration: SLIDE_MS, easing: 'ease-out' },
        );
      }
    }
  }

  function scrollNearEdges(y: number): void {
    if (!grid) {
      return;
    }
    const r = grid.getBoundingClientRect();
    if (y > r.bottom - EDGE_SCROLL) {
      grid.scrollTop += SCROLL_STEP;
    } else if (y < r.top + EDGE_SCROLL) {
      grid.scrollTop -= SCROLL_STEP;
    }
  }

  function onPointerUp(event: PointerEvent): void {
    if (!drag || event.pointerId !== drag.pointerId) {
      return;
    }
    const done = drag;
    drag = null;
    if (!done.lifted) {
      return;
    }
    // The click this release fires, on the tile let go over, is the end of the reorder.
    interaction.swallowNextClick();
    if (box.kind !== 'pile') {
      return;
    }
    // What the box shows is the new order of those cards; the others keep their
    // places. A card that left the pile during the drag is no longer in it.
    const all = pileCards;
    const shown = done.order.filter((id) => all.includes(id));
    const before = all.filter((id) => shown.includes(id));
    if (before.join() === shown.join()) {
      return;
    }
    let next = 0;
    const order = all.map((id) => (shown.includes(id) ? (shown[next++] ?? id) : id));
    const sent = act({ kind: 'reorderTop', pile: box.pile.id, cards: order });
    if (sent === null) {
      return;
    }
    pending = { order, from: box.cards, action: sent };
    clearTimeout(pendingTimer);
    pendingTimer = setTimeout(() => (pending = null), LANDING_MS);
  }

  // ---- Footer ----

  const shuffleChoice = $derived(
    !readOnly && box.kind === 'pile' && box.mode === 'search' && isDeck(box.pile),
  );

  // A set-aside pile is reached from its box only: it is not drawn on the table.
  const shuffleInPile = $derived(
    !readOnly && box.kind === 'pile' && canShuffleIn(box.pile, ownSeats(view), view.table)
      ? box.pile
      : null,
  );

  // A modular set set aside whole may also go on top of the encounter deck (Mojo's Wheel of Genres).
  const shuffleOnTopOffered = $derived(
    shuffleInPile !== null && modularAsideSet(shuffleInPile.id) !== null,
  );

  // The long labels of both shuffles and Close stand on one line in a box of this width, in px.
  const LONG_LABELS_WIDTH = 700;
  const shortLabels = $derived(
    fitted === null || (shuffleOnTopOffered && fitted.width < LONG_LABELS_WIDTH),
  );

  function shuffleIn(action: Action): void {
    if (act(action) !== null) {
      onclose(false);
    }
  }

  /** A pointer the browser takes back ends its own reorder, and the zoom. */
  function cancelPointer(event: PointerEvent): void {
    if (event.pointerId === drag?.pointerId) {
      drag = null;
    }
    zoom = null;
  }

  $effect(() => () => clearTimeout(pendingTimer));
</script>

<svelte:window
  bind:innerWidth={windowWidth}
  bind:innerHeight={windowHeight}
  onpointerdowncapture={onWindowPointerDown}
  onpointermove={onPointerMove}
  onpointerup={onPointerUp}
  onpointercancel={cancelPointer}
  onresize={() => (zoom = null)}
/>

<!-- As wide as its columns of tiles, which the window and 1200 px at most hold; the screen in dock mode. -->
<Dialog
  title={fullTitle}
  wide
  fill={dock.current}
  width={fitted ? `min(${fitted.width}px, 100%)` : undefined}
  oncancel={() => onclose(false)}
>
  {#snippet heading(id: string)}
    <div class="mhead" class:dock={dock.current}>
      <!-- The box is named by its title and its count in words: the capsule is not read. Named
           from shown elements, browsers would read a space before the comma. -->
      <span {id} hidden>{fullTitle}</span>
      <span class="title">
        <b use:overflowTip
          >{title.main}
          {#if title.aside}<span class="aside">{title.aside}</span>{/if}</b
        >
        <span class="count count-pill" aria-hidden="true">{cardCount}</span>
      </span>
      <input
        class="filter"
        type="text"
        placeholder="Filter by name…"
        aria-label="Filter by name"
        autocomplete="off"
        spellcheck="false"
        bind:value={query}
        {@attach keepKeyboardDown}
      />
    </div>
  {/snippet}

  <ul
    class="mgrid"
    class:dock={dock.current}
    class:fixed={fitted !== null}
    aria-label="Cards"
    bind:this={grid}
    class:dragging={drag?.lifted}
    style:height={gridHeight === null ? undefined : `${gridHeight}px`}
    style:--tile={fitted ? `${fitted.tile}px` : undefined}
    style:--columns={fitted?.columns}
    {@attach measureGutter}
    {@attach sizeGrid}
    {@attach scrollFade}
    {@attach restOnWheel}
    onscroll={() => restAfterScroll(pointer)}
  >
    {#each shownTiles as tile (tile.key)}
      <li
        class="tile"
        class:pick={box.kind === 'stage'}
        class:shown={tile.shown}
        class:hovered={hovered === tile.key || tileMenu?.key === tile.key}
        class:lifting={drag?.lifted && drag.key === tile.key}
        data-id={tile.key}
        data-tip={box.kind === 'stage' ? tile.name : undefined}
        aria-label={tile.name}
        onpointerenter={(event) => enterTile(tile, event)}
        onpointermove={(event) => moveOverTile(tile, event)}
        onpointerleave={() => leaveTile(tile)}
      >
        {#if box.kind === 'stage'}
          <button
            type="button"
            class="img"
            aria-label={tile.name}
            disabled={readOnly || tile.shown}
            onclick={() => choose(tile)}
          >
            {@render art(tile)}
          </button>
        {:else}
          <!-- A pointer target: the tile's name is its list item's. -->
          <div
            class="img"
            class:movable
            class:menu={actionsOf(tile).length > 0}
            role="presentation"
            onpointerdown={(event) => press(tile, event)}
            onclick={(event) => clickTile(tile, event)}
            oncontextmenu={(event) => rightClickTile(tile, event)}
          >
            {@render art(tile)}
          </div>
        {/if}
      </li>
    {:else}
      <li class="mempty" role="status">
        {#if tiles.length > 0}
          <svg viewBox="0 0 24 24" aria-hidden="true">
            <circle cx="10.5" cy="10.5" r="6.5" />
            <path d="M20 20l-4.6-4.6" />
            <path d="M8 8.5l5 4M13 8.5l-5 4" />
          </svg>
          No card matches.
        {:else}
          <svg viewBox="0 0 24 24" aria-hidden="true">
            <rect x="5" y="4" width="14" height="17" rx="2" stroke-dasharray="3 2.4" />
          </svg>
          Nothing left here.
        {/if}
      </li>
    {/each}
  </ul>

  <!-- Without room for them, the long labels shorten; each button keeps its full name. -->
  <div class="mfoot" class:dock={dock.current} class:three={shuffleOnTopOffered}>
    {#if shuffleChoice}
      <button
        type="button"
        aria-label={dock.current ? 'Close without shuffling' : undefined}
        onclick={() => onclose(false)}
        >{dock.current ? "Don't shuffle" : 'Close without shuffling'}</button
      >
      <button type="button" class="btn-primary compact" onclick={() => onclose(true)}
        >Shuffle & close</button
      >
    {:else}
      {#if shuffleInPile}
        {@const pile = shuffleInPile}
        <button
          type="button"
          aria-label={shortLabels ? 'Shuffle into the encounter deck' : undefined}
          onclick={() => shuffleIn({ kind: 'shuffleIn', pile: pile.id })}
          >{shortLabels ? 'Shuffle in' : 'Shuffle into the encounter deck'}</button
        >
        {#if shuffleOnTopOffered}
          <button
            type="button"
            aria-label={shortLabels ? 'Shuffle on top of the encounter deck' : undefined}
            onclick={() => shuffleIn({ kind: 'shuffleIn', pile: pile.id, where: 'top' })}
            >{shortLabels ? 'Shuffle on top' : 'Shuffle on top of the encounter deck'}</button
          >
        {/if}
      {/if}
      <!-- Close is the box's main action; the shuffles stay secondary. -->
      <button type="button" class="btn-primary compact" onclick={() => onclose(false)}>Close</button
      >
    {/if}
  </div>

  <!-- Inside the dialog, so that it shows over it; created afresh for each opening, as on the table. -->
  {#if tileMenu && menuTile && box.kind === 'pile' && grid}
    {@const tile = menuTile}
    {#key tileMenu}
      <ContextMenu
        header={tileHeader(tile, box.pile)}
        entries={tileEntries(actionsOf(tile))}
        at={tileMenu.at}
        bounds={grid}
        onrun={(item) => runTileItem(item, tile)}
        onclose={() => (tileMenu = null)}
      />
    {/key}
  {/if}

  <!-- Out of the grid, which would clip it. Decorative: its tile, at rest under it, is the card. -->
  {#each zoomedCards as zoomed (zoomed.id)}
    <div
      class="tile-zoom"
      class:hovered={hovered === zoomed.key || tileMenu?.key === zoomed.key}
      class:shown={zoomed.tile.shown}
      aria-hidden="true"
      style:translate="{zoomed.rect.left}px {zoomed.rect.top}px"
      style:width="{zoomed.rect.width}px"
      style:height="{zoomed.rect.height}px"
      style:--zoom-scale={HOVER_POP_SCALE}
      out:shrinkOut
    >
      <span class="shade"></span>
      <div class="img">
        {@render art(zoomed.tile)}
      </div>
    </div>
  {/each}

  {#if drag?.lifted}
    <div
      class="tile-ghost"
      style:translate="{drag.ghost.x}px {drag.ghost.y}px"
      style:width="{drag.ghost.width}px"
      style:height="{drag.ghost.height}px"
    >
      <span class="face" class:land={drag.tile.landscape}>
        <span class="shade"></span>
        <CardFace images={drag.tile.images} name={drag.tile.name} landscape={drag.tile.landscape} />
      </span>
    </div>
  {/if}
</Dialog>

{#snippet art(tile: Tile)}
  <span class="face" class:land={tile.landscape}>
    <CardFace images={tile.images} name={tile.name} landscape={tile.landscape} />
  </span>
  {#if tile.badge}
    <span class="pos">{tile.badge}</span>
  {/if}
{/snippet}

<style>
  .mhead {
    display: flex;
    align-items: baseline;
    gap: 10px;
    flex-wrap: wrap;
    padding: 14px 16px;
    border-bottom: 1px solid var(--line);
  }

  .mhead b {
    font-stretch: 85%;
    font-weight: 800;
    font-size: 18px;
  }

  /* The title, then the count, centred on the title's line: a long title is cut, never the count. */
  .mhead .title {
    display: flex;
    align-items: center;
    gap: 8px;
    min-width: 0;
  }

  /* The box's card count, in a pile's capsule (countPill.css), its digits lined up as they change. */
  .mhead .count {
    flex: none;
    font-size: 13px;
    font-variant-numeric: tabular-nums;
  }

  .mhead .aside {
    color: var(--faint);
    font-weight: 600;
  }

  /* More specific than the app's input[type='text'], which spans the whole width. */
  .mhead .filter {
    margin-left: auto;
    width: 220px;
    padding: 7px 12px;
    background: var(--bg);
    border: 1px solid var(--line-strong);
    border-radius: 10px;
    color: var(--text);
    font: inherit;
  }

  .mgrid {
    position: relative;
    display: grid;
    align-content: start;
    gap: 14px;
    margin: 0;
    padding: 14px 16px;
    overflow-y: auto;
    list-style: none;
  }

  /*
    Outside dock mode, the tiles are the raised hand's cards, at most 180 px (--tile), in the
    columns that fit (--columns, boxGrid): the box is as wide as they are. The scrollbar's room is
    kept, so that a classic one showing never drops a column; a gutter of a fraction of a px (a page
    zoom), which its measure rounds, never scrolls the grid across.
  */
  .mgrid.fixed {
    grid-template-columns: repeat(var(--columns), var(--tile));
    scrollbar-gutter: stable;
    overflow-x: hidden;
  }

  /* An empty box shows its message in the middle. */
  .mgrid:has(> .mempty) {
    align-content: center;
  }

  .tile {
    display: flex;
    flex-direction: column;
    gap: 6px;
  }

  .img {
    position: relative;
    display: grid;
    place-items: center;
    aspect-ratio: 5 / 7;
    padding: 0;
    overflow: hidden;
    background: var(--bg);
    border: none;
    border-radius: 9px;
    color: inherit;
    font: inherit;
  }

  /* A tile with a menu to open; one to reorder grabs, which comes after. */
  .img.menu {
    cursor: pointer;
  }

  .img.movable {
    cursor: grab;
    touch-action: none;
  }

  /* On a phone (dock mode), two fingers on it pinch-zoom the page; one still reorders. */
  :global(html.dock-screen) .img.movable {
    touch-action: pinch-zoom;
  }

  .tile.pick:not(.shown) .img {
    cursor: pointer;
  }

  .tile.pick .img:disabled {
    cursor: default;
    opacity: 1;
  }

  /* While a tile is moved, the pointer holds it, over any tile. After the rules above. */
  .mgrid.dragging,
  .mgrid.dragging :global(*) {
    cursor: grabbing;
  }

  /* The card itself, contained in the 5:7 tile: a landscape card lies across it. */
  .face {
    position: relative;
    display: block;
    width: 100%;
    aspect-ratio: 5 / 7;
  }

  .face.land {
    aspect-ratio: 7 / 5;
  }

  /* The rings: the stage face on the table, and the hovered tile, as on the table; its zoomed card's too. */
  .img::before {
    content: '';
    position: absolute;
    inset: 1.2%;
    border-radius: 7px;
    pointer-events: none;
    z-index: 2;
    transition: box-shadow 0.12s;
  }

  .tile.pick.shown .img::before,
  .tile-zoom.shown .img::before {
    box-shadow: 0 0 0 2px var(--sel);
  }

  /* Under the pointer, or pressed (a tap's feedback), a tile is ringed; a disabled stage takes no press. */
  .tile.hovered .img::before,
  .tile-zoom.hovered .img::before,
  .tile:not(.lifting) .img:active:not(:disabled)::before {
    box-shadow:
      0 0 0 2px #ffffffb0,
      0 0 22px 6px #ffffff38;
  }

  .tile.lifting .img {
    outline: 2px dashed #49c6ff88;
    outline-offset: -2px;
    background: #49c6ff14;
  }

  .tile.lifting .img > :global(*) {
    visibility: hidden;
  }

  .pos {
    position: absolute;
    top: 4px;
    right: 4px;
    z-index: 3;
    padding: 1px 7px;
    background: #07090fcc;
    border: 1px solid var(--line-strong);
    border-radius: 999px;
    font-size: 11px;
    font-weight: 700;
  }

  .mempty {
    grid-column: 1 / -1;
    align-self: center;
    justify-self: center;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 10px;
    color: var(--muted);
    font-size: 14px;
    text-align: center;
  }

  .mempty svg {
    width: 40px;
    height: 40px;
    color: var(--line-strong);
    fill: none;
    stroke: currentColor;
    stroke-width: 1.8;
    stroke-linecap: round;
    stroke-linejoin: round;
  }

  .mfoot {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: flex-end;
    gap: 16px;
    padding: 12px 16px;
    border-top: 1px solid var(--line);
  }

  /* The secondary buttons stand as tall as the main one (.btn-primary.compact). */
  .mfoot button:not(.btn-primary) {
    height: 40px;
    padding: 0 20px;
  }

  /*
    A tablet: a finger needs 44 px targets, the footer's buttons, the main one with them, and the
    filter. Dock mode (a phone) has its own sizes below.
  */
  :global(.app.tablet) .mfoot button {
    height: 44px;
  }

  :global(.app.tablet) .mhead .filter {
    height: 44px;
  }

  /*
    Dock mode: the box fills the screen (Dialog.svelte). The header holds one
    line, the title cut short before the filter; the grid takes the room left,
    with as many columns of 104 px tiles at least as fit; the footer buttons
    share its width evenly, side by side, Close on the right: a lone Close
    takes the whole width rather than standing alone in half of it.
  */
  .mhead.dock {
    flex-wrap: nowrap;
    align-items: center;
    gap: 8px;
    padding: 8px 12px;
  }

  .mhead.dock b {
    flex: 0 1 auto;
    min-width: 0;
    overflow: hidden;
    font-size: 16px;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  /* 16 px text: iOS zooms the page into a smaller field it focuses. */
  .mhead.dock .filter {
    flex: 1 1 0;
    min-width: 110px;
    width: auto;
    height: 38px;
    padding: 0 10px;
    font-size: 16px;
  }

  .mgrid.dock {
    --min-tile: 104px;
    grid-template-columns: repeat(auto-fill, minmax(var(--min-tile), 1fr));
    flex: 1;
    min-height: 0;
    gap: 8px;
    padding: 8px 12px;
  }

  .mfoot.dock {
    flex-wrap: nowrap;
    gap: 8px;
    padding: 8px 12px;
  }

  .mfoot.dock button {
    flex: 1 1 0;
    min-width: 0;
    height: 44px;
    padding: 0 12px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  /*
    A third of a narrow screen is too little for "Shuffle on top": the two shuffles share a line,
    Close takes the whole width under them. Not lib/buttonGrid.ts, which would measure the main
    button's slanted panel, a little wider than its box, as a label cut short.
  */
  @media (max-width: 400px) {
    .mfoot.dock.three {
      flex-wrap: wrap;
    }

    .mfoot.dock.three button {
      flex-basis: calc(50% - 4px);
    }

    .mfoot.dock.three button:last-child {
      flex-basis: 100%;
    }
  }

  /*
    The dragged card, the tile's size, its card contained as in the tile. It follows the pointer on
    translate, from the window's corner: a pointer move lays nothing out again. It casts a held
    card's shadow (.shade, tokens.css) from its card's own box, under its face.
  */
  .tile-ghost {
    --shade-shadow: var(--held-card-shadow);
    position: fixed;
    left: 0;
    top: 0;
    z-index: 6;
    display: grid;
    place-items: center;
    pointer-events: none;
    rotate: -3deg;
    scale: 1.04;
  }

  .tile-ghost .face.land .shade {
    border-radius: var(--card-radius-land);
  }

  /*
    The hovered tile's card, zoomed so that it reads, as the hand's hovered card pops: about its
    middle, to --zoom-scale (HOVER_POP_SCALE), on the same timing, from its tile's size
    (@starting-style). A copy over the tile at rest, out of the grid, which would clip it; the
    pointer goes through it to that tile. It casts a held card's shadow (.shade, tokens.css) with
    the tile's corners. A card going shrinks back to its tile's size and lets its shadow and its
    ring fade, under the card zooming in its place whatever their order in the page (.leaving, set
    by shrinkOut). Over the grid, the header and the footer, under the reorder ghost and the tile
    menu.
  */
  .tile-zoom {
    --shade-shadow: var(--held-card-shadow);
    position: fixed;
    left: 0;
    top: 0;
    z-index: 4;
    pointer-events: none;
    scale: var(--zoom-scale);
    transition: scale 0.18s cubic-bezier(0.2, 0.8, 0.2, 1);
  }

  .tile-zoom > .shade {
    border-radius: 9px;
    transition: opacity 0.18s;
  }

  /* Its ring, hover or stage face, still changes as its tile's does (.img::before). */
  .tile-zoom .img::before {
    transition:
      box-shadow 0.12s,
      opacity 0.18s;
  }

  @starting-style {
    .tile-zoom {
      scale: 1;
    }

    .tile-zoom > .shade {
      opacity: 0;
    }
  }

  .tile-zoom:global(.leaving) {
    z-index: 3;
    scale: 1;
  }

  /*
    A card going keeps the classes it had (Svelte freezes it as it goes): its ring fades by its
    opacity, the hover's and the stage face's alike.
  */
  .tile-zoom:global(.leaving) > .shade,
  .tile-zoom:global(.leaving) .img::before {
    opacity: 0;
  }

  @media (prefers-reduced-motion: reduce) {
    .tile-zoom,
    .tile-zoom > .shade,
    .tile-zoom .img::before {
      transition: none;
    }
  }
</style>
