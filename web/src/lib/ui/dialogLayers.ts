// Reka UI wraps floating content like popovers in this element.
// Such content can carry the role dialog as well, but it is no layer of its own.
const POPPER_WRAPPER = '[data-reka-popper-content-wrapper]';

const DIALOG_SELECTOR = '[role="dialog"], [role="alertdialog"]';

/**
 * Reports whether an element lies in the topmost layer of the page, which is the dialog opened last,
 * or the page itself while no dialog is open. Without an element it reports whether the page is the topmost layer.
 */
export function isInTopmostLayer(element: HTMLElement | null): boolean {
  const dialogs = Array.from(document.querySelectorAll<HTMLElement>(DIALOG_SELECTOR)).filter(
    (dialog) => dialog.closest(POPPER_WRAPPER) === null,
  );
  // Dialogs portal to the end of the body in the order they open, so the last one is on top
  const topmost = dialogs.at(-1);
  if (!topmost) return true;
  return element !== null && topmost.contains(element);
}
