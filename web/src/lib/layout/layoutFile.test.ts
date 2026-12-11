import { describe, expect, it } from 'vitest';
import { faker } from '@faker-js/faker';

import { parseLayout } from '@/lib/layout/layoutFile';

describe('parseLayout', () => {
  /** Returns a layout file with one empty page and an empty master. */
  function layoutFile(): Record<string, unknown> {
    return {
      name: faker.lorem.word(),
      description: faker.lorem.sentence(),
      paper: {
        widthMM: faker.number.int({
          min: 50,
          max: 300,
        }),
        heightMM: faker.number.int({
          min: 50,
          max: 300,
        }),
        safeMarginMM: faker.number.int({
          min: 0,
          max: 10,
        }),
      },
      pages: [
        {
          elements: [],
        },
      ],
      master: {
        elements: [],
      },
    };
  }

  /** Returns the JSON of a layout file, changed by change. */
  function file(change: (layout: Record<string, unknown>) => void): string {
    const layout = layoutFile();
    change(layout);
    return JSON.stringify(layout);
  }

  it('reads a layout file', () => {
    const layout = layoutFile();

    const parsed = parseLayout(JSON.stringify(layout));

    expect(parsed).toEqual(layout);
  });

  it('fills a missing name, description, and safe margin', () => {
    const json = file((value) => {
      delete value.name;
      delete value.description;
      value.paper = {
        widthMM: faker.number.int({
          min: 50,
          max: 300,
        }),
        heightMM: faker.number.int({
          min: 50,
          max: 300,
        }),
      };
    });

    const layout = parseLayout(json);

    expect(layout?.name).toBe('');
    expect(layout?.description).toBeNull();
    expect(layout?.paper.safeMarginMM).toBe(0);
  });

  it.each([
    ['no JSON', () => faker.lorem.word()],
    [
      'a page without elements',
      () =>
        file((value) => {
          value.pages = [
            {
              slots: [],
            },
          ];
        }),
    ],
    ['no page', () => file((value) => (value.pages = []))],
    ['no master', () => file((value) => delete value.master)],
    [
      'a paper without size',
      () =>
        file((value) => {
          value.paper = {
            widthMM: 0,
            heightMM: faker.number.int({
              min: 50,
              max: 300,
            }),
          };
        }),
    ],
  ])('rejects a file with %s', (_name, json) => {
    const layout = parseLayout(json());

    expect(layout).toBeNull();
  });
});
