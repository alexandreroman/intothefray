let openDialogs = $state(0);

/**
 * Whether one of the app's dialogs is open. While one is, the table is
 * frozen: its keys, hover, presses and drags do nothing, and the dialog has
 * the keyboard. The page does not scroll either (see lockPageScroll).
 */
export const modal = {
  get open(): boolean {
    return openDialogs > 0;
  },
};

/** Counts a dialog as open until the returned function is called. */
export function openModal(): () => void {
  openDialogs++;
  if (openDialogs === 1) {
    lockPageScroll();
  }
  let closed = false;
  return () => {
    if (!closed) {
      closed = true;
      openDialogs--;
      if (openDialogs === 0) {
        unlockPageScroll();
      }
    }
  };
}

/**
 * Stops the page behind the dialogs from scrolling: wheel, touch, keys and
 * scrollbar drags (.scroll-locked in tokens.css). The page keeps its scroll
 * offset, so nothing jumps and no scroll event fires (the compact top bar's
 * auto-hide listens to them). The lists of a dialog scroll on their own.
 */
function lockPageScroll(): void {
  const page = document.documentElement;
  // A classic scrollbar (not an overlay one) takes room from the page: hidden
  // with the overflow, it would let the content widen under the dialog. Its
  // room is kept instead, and only for such a scrollbar: kept on a page without
  // one, it would narrow the content.
  const scrollbarWidth = window.innerWidth - page.clientWidth;
  if (scrollbarWidth > 0) {
    page.classList.add('scroll-locked-gutter');
  }
  page.classList.add('scroll-locked');
}

function unlockPageScroll(): void {
  document.documentElement.classList.remove('scroll-locked', 'scroll-locked-gutter');
}

// Whether the last press was the pointer's (mouse, pen, touch) rather than a
// key's. Listened to on the window, before anything else handles the press,
// from the start: whoever opened a dialog is known as it opens.
let pointerPressedLast = false;

window.addEventListener(
  'pointerdown',
  () => {
    pointerPressedLast = true;
  },
  { capture: true },
);

window.addEventListener(
  'keydown',
  () => {
    pointerPressedLast = false;
  },
  { capture: true },
);

/** Whether the last press was the pointer's rather than a key's: a click opening a dialog, as it opens. */
export function lastPressByPointer(): boolean {
  return pointerPressedLast;
}

/**
 * Moves the focus to `element` in answer to a press, as a menu moves it to a
 * submenu or back to its row. The focus ring shows only when a key made the
 * press: under a finger, a mouse or a pen, the focus moves quietly, where a
 * plain focus call leaves the ring to the browser (Safari draws it on a tap).
 * Does nothing without an element.
 */
export function focusAfterPress(
  element: HTMLElement | null | undefined,
  options: FocusOptions = {},
): void {
  element?.focus({ ...options, focusVisible: !lastPressByPointer() });
}

/**
 * Focuses `element` as a dialog or a menu closes, usually the one that had the
 * focus before it opened. Opened by the pointer, it hands the focus over
 * without a focus ring: browsers would draw one once a text field inside has
 * had the focus. Opened from the keyboard, the ring shows where the focus
 * lands, as the browser decides. Does nothing without an element.
 */
export function returnFocus(
  element: HTMLElement | null | undefined,
  openedByPointer: boolean,
  options?: FocusOptions,
): void {
  if (openedByPointer) {
    element?.focus({ ...options, focusVisible: false });
  } else if (options) {
    element?.focus(options);
  } else {
    element?.focus();
  }
}

/**
 * The element a dialog's content wants focused as it opens, as an attachment
 * (`{@attach focusOnOpen}`). It takes the focus without a focus ring, whatever
 * opened the dialog: the ring shows once the keyboard moves within the box.
 * Attachments run before the dialog moves the focus in, which then leaves it
 * there.
 */
export function focusOnOpen(element: HTMLElement): void {
  element.focus({ focusVisible: false });
}

/** The elements inside `root` that Tab reaches, in document order. */
export function focusables(root: HTMLElement | undefined): HTMLElement[] {
  const selector = 'button:not(:disabled), input:not(:disabled), select, textarea, [tabindex]';
  return [...(root?.querySelectorAll<HTMLElement>(selector) ?? [])].filter(
    (element) => element.tabIndex >= 0,
  );
}

/** Tab and Shift + Tab cycle through the elements of `root` only: a dialog's box, a sheet's panel. */
export function trapTab(event: KeyboardEvent, root: HTMLElement | undefined): void {
  const all = focusables(root);
  const first = all[0];
  const last = all.at(-1);
  if (!first || !last) {
    event.preventDefault();
    return;
  }
  // The root itself has the focus after a click on its text: Tab would leave from there.
  if (!all.some((element) => element === document.activeElement)) {
    event.preventDefault();
    focusByTab(event.shiftKey ? last : first);
  } else if (event.shiftKey && document.activeElement === first) {
    event.preventDefault();
    focusByTab(last);
  } else if (!event.shiftKey && document.activeElement === last) {
    event.preventDefault();
    focusByTab(first);
  }
}

/**
 * Focuses `element` as Tab would, with its focus ring: the dialog may have focused it quietly as it
 * opened. Tab in a box with a single control wraps onto the control that has the focus already, which
 * a focus call would leave as it is, still without its ring: it loses the focus first, to take it again.
 */
function focusByTab(element: HTMLElement): void {
  if (element === document.activeElement) {
    element.blur();
  }
  element.focus({ focusVisible: true });
}
