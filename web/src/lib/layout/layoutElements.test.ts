import { describe, expect, it } from 'vitest';
import { faker } from '@faker-js/faker';

import type { LayoutElementRequest } from '@/api/types/layout';
import {
  elementLabel,
  gridSlots,
  newGroupElement,
  newSlotElement,
  setPhotoIndex,
} from '@/lib/layout/layoutElements';

const translate = (key: string, params?: Record<string, unknown>): string =>
  params ? `${key}:${JSON.stringify(params)}` : key;

describe('elementLabel', () => {
  it('prefers the name of an element', () => {
    const name = faker.lorem.word();

    const label = elementLabel(
      {
        ...newSlotElement(1),
        name,
      },
      translate,
    );

    expect(label).toBe(name);
  });

  it('names an element by the number of its photo or its kind', () => {
    expect(elementLabel(newSlotElement(3), translate)).toBe('pages.editor.slotLabel:{"n":3}');
    expect(elementLabel(newGroupElement([]), translate)).toBe('pages.editor.kind.group');
  });
});

describe('setPhotoIndex', () => {
  /** Returns a layout with a page of the slots. */
  function layoutOf(...slots: LayoutElementRequest[]) {
    return {
      pages: [
        {
          elements: slots,
        },
      ],
    };
  }

  it('leaves the numbers alone for a number outside the slots', () => {
    const first = newSlotElement(1);
    const second = newSlotElement(2);

    setPhotoIndex(layoutOf(first, second), first, 3);

    expect([first.slot?.photoIndex, second.slot?.photoIndex]).toEqual([1, 2]);
  });
});

describe('gridSlots', () => {
  it('numbers the slots of a grid within the margin of the paper', () => {
    const slots = gridSlots(2, {
      widthMM: 110,
      heightMM: 50,
      safeMarginMM: 0,
    });

    expect(slots.map((slot) => slot.slot?.photoIndex)).toEqual([1, 2]);
    expect(slots[0]!.x).toBeCloseTo(5 / 110);
    expect(slots[1]!.x + slots[1]!.w).toBeCloseTo(105 / 110);
  });
});
