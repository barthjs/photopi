import { ref } from 'vue';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { faker } from '@faker-js/faker';

import { usePasteUpload } from '@/composables/ui/usePasteUpload';
import { withSetup } from '@/test/withSetup';

/** Returns an image file with a random name. */
function image(): File {
  return new File([faker.lorem.word()], `${faker.lorem.word()}.png`, {
    type: 'image/png',
  });
}

/** Pastes the files into the window and returns the event. */
function paste(files: File[]): Event {
  const event = new Event('paste', {
    cancelable: true,
  });
  Object.defineProperty(event, 'clipboardData', {
    value: {
      files,
    },
  });
  window.dispatchEvent(event);
  return event;
}

/** Appends an element to the parent and returns it. */
function append(parent: HTMLElement): HTMLElement {
  const element = document.createElement('div');
  parent.append(element);
  return element;
}

describe('usePasteUpload', () => {
  const unmounts: (() => void)[] = [];

  /** Mounts an area on the element and returns its callback. */
  function mountArea(element: HTMLElement, accept = '', enabled = true) {
    const onFile = vi.fn<(file: File) => void>();
    const { unmount } = withSetup(() => {
      usePasteUpload(ref(element), onFile, accept, enabled);
    });
    unmounts.push(unmount);
    return onFile;
  }

  afterEach(() => {
    for (const unmount of unmounts.splice(0)) unmount();
    document.body.replaceChildren();
  });

  it('takes a pasted file and ends the paste', () => {
    const onFile = mountArea(append(document.body), 'image/*');
    const file = image();

    const event = paste([file]);

    expect(onFile).toHaveBeenCalledExactlyOnceWith(file);
    expect(event.defaultPrevented).toBe(true);
  });

  it('hands the file to the innermost area', () => {
    const page = append(document.body);
    const field = append(page);
    const onField = mountArea(field);
    const onPage = mountArea(page);

    paste([image()]);

    expect(onField).toHaveBeenCalledOnce();
    expect(onPage).not.toHaveBeenCalled();
  });

  it('leaves a paste without an accepted file to the browser', () => {
    const onFile = mountArea(append(document.body), '.json');

    const event = paste([image()]);

    expect(onFile).not.toHaveBeenCalled();
    expect(event.defaultPrevented).toBe(false);
  });

  it('rejects a paste while the area is disabled', () => {
    const onFile = mountArea(append(document.body), '', false);

    paste([image()]);

    expect(onFile).not.toHaveBeenCalled();
  });

  it('rejects a paste while the area is hidden', () => {
    const hidden = append(document.body);
    hidden.style.display = 'none';
    const onFile = mountArea(hidden);

    paste([image()]);

    expect(onFile).not.toHaveBeenCalled();
  });

  it('rejects a paste below an open dialog', () => {
    const onFile = mountArea(append(document.body));
    append(document.body).setAttribute('role', 'dialog');

    paste([image()]);

    expect(onFile).not.toHaveBeenCalled();
  });

  it('leaves a paste alone once every area unmounted', () => {
    const onFile = mountArea(append(document.body));
    for (const unmount of unmounts.splice(0)) unmount();

    const event = paste([image()]);

    expect(onFile).not.toHaveBeenCalled();
    expect(event.defaultPrevented).toBe(false);
  });
});
