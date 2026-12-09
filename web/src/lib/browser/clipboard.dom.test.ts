import { afterEach, describe, expect, it, vi } from 'vitest';
import { faker } from '@faker-js/faker';

import { copyText, pastedFile } from '@/lib/browser/clipboard';

/** Replaces the Clipboard API with one that writes or fails. */
function stubClipboard(writes: boolean) {
  const writeText = vi.fn<(text: string) => Promise<void>>(async () =>
    writes ? Promise.resolve() : Promise.reject(new Error('not allowed')),
  );
  vi.stubGlobal('navigator', {
    clipboard: {
      writeText,
    },
  });
  return writeText;
}

/** Replaces the copy command of the document with one that returns the result. */
function stubCommand(result: boolean) {
  const execCommand = vi.fn<(command: string) => boolean>(() => result);
  Object.defineProperty(document, 'execCommand', {
    value: execCommand,
    configurable: true,
  });
  return execCommand;
}

describe('copyText', () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it('copies through the Clipboard API', async () => {
    const writeText = stubClipboard(true);
    const execCommand = stubCommand(true);
    const text = faker.lorem.sentence();

    const copied = await copyText(text);

    expect(copied).toBe(true);
    expect(writeText).toHaveBeenCalledWith(text);
    expect(execCommand).not.toHaveBeenCalled();
  });

  it('falls back to the copy command when the Clipboard API fails', async () => {
    stubClipboard(false);
    const execCommand = stubCommand(true);

    const copied = await copyText(faker.lorem.sentence());

    expect(copied).toBe(true);
    expect(execCommand).toHaveBeenCalledWith('copy');
  });

  it('reports a copy command that copies nothing', async () => {
    stubClipboard(false);
    stubCommand(false);

    const copied = await copyText(faker.lorem.sentence());

    expect(copied).toBe(false);
  });

  it('removes the hidden text field again', async () => {
    stubClipboard(false);
    stubCommand(true);

    await copyText(faker.lorem.sentence());

    expect(document.querySelector('textarea')).toBeNull();
  });
});

describe('pastedFile', () => {
  it('returns the first file that accept allows', () => {
    const text = new File([faker.lorem.word()], `${faker.lorem.word()}.txt`, {
      type: 'text/plain',
    });
    const image = new File([faker.lorem.word()], `${faker.lorem.word()}.png`, {
      type: 'image/png',
    });

    const file = pastedFile(
      {
        files: [text, image],
      },
      'image/*',
    );

    expect(file).toBe(image);
  });

  it.each([
    {
      name: 'an extension',
      accept: '.JSON',
    },
    {
      name: 'a type',
      accept: 'image/png, application/json',
    },
    {
      name: 'no restriction',
      accept: '',
    },
  ])('accepts a file by $name', ({ accept }) => {
    const data = new File(['{}'], `${faker.lorem.word()}.json`, {
      type: 'application/json',
    });

    const file = pastedFile(
      {
        files: [data],
      },
      accept,
    );

    expect(file).toBe(data);
  });

  it('returns nothing without a file that accept allows', () => {
    const text = new File([faker.lorem.word()], `${faker.lorem.word()}.txt`, {
      type: 'text/plain',
    });

    const file = pastedFile(
      {
        files: [text],
      },
      'image/*',
    );

    expect(file).toBeUndefined();
  });
});
