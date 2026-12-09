import { afterEach, describe, expect, it } from 'vitest';

import { isInTopmostLayer } from '@/lib/ui/dialogLayers';

/** Appends an element with the given role to the body and returns it. */
function appendLayer(role: string): HTMLElement {
  const layer = document.createElement('div');
  layer.setAttribute('role', role);
  document.body.append(layer);
  return layer;
}

describe('isInTopmostLayer', () => {
  afterEach(() => {
    document.body.replaceChildren();
  });

  it('accepts the page while no dialog is open', () => {
    const field = document.createElement('input');
    document.body.append(field);

    expect(isInTopmostLayer(field)).toBe(true);
    expect(isInTopmostLayer(null)).toBe(true);
  });

  it('accepts an element in the dialog opened last', () => {
    appendLayer('dialog');
    const confirm = appendLayer('alertdialog');
    const button = document.createElement('button');
    confirm.append(button);

    expect(isInTopmostLayer(button)).toBe(true);
  });

  it('rejects the page and a dialog below another dialog', () => {
    const lower = appendLayer('dialog');
    const field = document.createElement('input');
    lower.append(field);
    appendLayer('dialog');

    expect(isInTopmostLayer(field)).toBe(false);
    expect(isInTopmostLayer(null)).toBe(false);
  });

  it('ignores a popover above a dialog', () => {
    const dialog = appendLayer('dialog');
    const field = document.createElement('input');
    dialog.append(field);
    const wrapper = document.createElement('div');
    wrapper.setAttribute('data-reka-popper-content-wrapper', '');
    const popover = document.createElement('div');
    popover.setAttribute('role', 'dialog');
    wrapper.append(popover);
    document.body.append(wrapper);

    expect(isInTopmostLayer(field)).toBe(true);
  });
});
