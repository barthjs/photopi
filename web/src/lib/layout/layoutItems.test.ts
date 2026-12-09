import { describe, expect, it } from 'vitest';
import { faker } from '@faker-js/faker';

import type { LayoutResponse } from '@/api/types/layout';
import { layoutMenuItems } from '@/lib/layout/layoutItems';

describe('layoutMenuItems', () => {
  it('keeps a description and leaves out a missing one', () => {
    const layout: LayoutResponse = {
      name: faker.lorem.word(),
      description: faker.lorem.sentence(),
      paperWidthMM: 50,
      paperHeightMM: 152,
      slots: 3,
      pages: 1,
      inUse: false,
    };

    const otherName = faker.lorem.words(2);

    const items = layoutMenuItems([
      layout,
      {
        ...layout,
        name: otherName,
        description: null,
      },
    ]);

    expect(items).toEqual([
      layout,
      {
        name: otherName,
        paperWidthMM: 50,
        paperHeightMM: 152,
        slots: 3,
        pages: 1,
        inUse: false,
      },
    ]);
  });
});
