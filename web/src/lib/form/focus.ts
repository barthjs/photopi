/** Matches the controls of a form that take a typed or chosen value. */
const FIELD_SELECTOR = [
  'input:not([type="hidden"], [type="checkbox"], [type="radio"], [type="file"])',
  'textarea',
  'select',
  '[role="combobox"]',
  '[contenteditable="true"]',
].join(', ');

/**
 * Focuses the first enabled field inside root and reports whether it did.
 * A field marked with data-autofocus, or the first field inside such an element, comes first.
 * It leaves the focus alone without a mouse, since a touch screen would open its keyboard over the form.
 */
export function focusFirstField(root: Element | null | undefined): boolean {
  if (!root || !window.matchMedia('(pointer: fine)').matches) return false;

  const preferred = root.querySelector('[data-autofocus]');
  const field = (preferred ? firstEditableField(preferred) : undefined) ?? firstEditableField(root);
  if (!field) return false;

  field.focus();
  return true;
}

/** Focuses the first field of a dialog that opens, in place of its first button. */
export function focusFieldOnOpen(event: Event): void {
  if (!(event.target instanceof Element)) return;
  if (focusFirstField(event.target)) event.preventDefault();
}

/** Returns the first enabled field of scope, scope itself included. */
function firstEditableField(scope: Element): HTMLElement | undefined {
  const candidates = [scope, ...Array.from(scope.querySelectorAll(FIELD_SELECTOR))];
  return candidates.find(
    (element): element is HTMLElement =>
      element instanceof HTMLElement && element.matches(FIELD_SELECTOR) && isEditable(element),
  );
}

/** Reports whether a field takes input. */
function isEditable(field: HTMLElement): boolean {
  return !field.matches(':disabled, [readonly], [aria-disabled="true"]');
}
