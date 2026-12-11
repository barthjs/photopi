import { describe, expect, it } from 'vitest';
import { faker } from '@faker-js/faker';

import type { LayoutElementRequest } from '@/api/types/layout';
import {
  elementLabel,
  gridSlots,
  holdsSlot,
  layoutPlaceholders,
  newGroupElement,
  newImageElement,
  newSlotElement,
  newTextElement,
  setPhotoIndex,
} from '@/lib/layout/layoutElements';

const translate = (key: string, params?: Record<string, unknown>): string =>
  params ? `${key}:${JSON.stringify(params)}` : key;

describe('layoutPlaceholders', () => {
  it('labels the placeholders and shows the time, the page, and the pages in the format of the print', () => {
    const now = faker.date.recent();
    const pad = (value: number) => String(value).padStart(2, '0');

    const eventName = faker.lorem.words(2);

    const placeholders = layoutPlaceholders(
      {
        eventName,
        now,
        page: 2,
        pages: 3,
      },
      translate,
    );

    expect(placeholders).toEqual([
      {
        token: '{{eventName}}',
        label: 'pages.editor.placeholders.eventName',
        sample: eventName,
      },
      {
        token: '{{date}}',
        label: 'pages.editor.placeholders.date',
        sample: `${pad(now.getDate())}.${pad(now.getMonth() + 1)}.${now.getFullYear()}`,
      },
      {
        token: '{{time}}',
        label: 'pages.editor.placeholders.time',
        sample: `${pad(now.getHours())}:${pad(now.getMinutes())}`,
      },
      {
        token: '{{page}}',
        label: 'pages.editor.placeholders.page',
        sample: '2',
      },
      {
        token: '{{pages}}',
        label: 'pages.editor.placeholders.pages',
        sample: '3',
      },
    ]);
  });

  it('shows the label of the event name without one', () => {
    const placeholders = layoutPlaceholders(
      {
        eventName: '',
        now: faker.date.recent(),
        page: 1,
        pages: 1,
      },
      translate,
    );

    expect(placeholders[0]?.sample).toBe('pages.editor.placeholders.eventName');
  });
});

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

  it('names an element by the number of its photo, the start of its text, its image, or its kind', () => {
    const text = newTextElement(faker.lorem.word());
    text.text!.template = `  ${faker.lorem.words(20)}`;
    const empty = newTextElement(faker.lorem.word());
    empty.text!.template = '';
    const asset = faker.system.fileName();

    expect(elementLabel(newSlotElement(3), translate)).toBe('pages.editor.slotLabel:{"n":3}');
    expect(elementLabel(text, translate)).toBe(text.text!.template.trim().slice(0, 30));
    expect(elementLabel(empty, translate)).toBe('pages.editor.kind.text');
    expect(elementLabel(text, translate, (template) => template.toUpperCase())).toBe(
      text.text!.template.trim().slice(0, 30).toUpperCase(),
    );
    expect(elementLabel(newImageElement(asset, 1, 1), translate)).toBe(asset);
    expect(elementLabel(newGroupElement([]), translate)).toBe('pages.editor.kind.group');
  });
});

describe('holdsSlot', () => {
  it('finds a slot in the element or its groups', () => {
    expect(
      holdsSlot(newGroupElement([newTextElement(faker.lorem.word()), newSlotElement(1)])),
    ).toBe(true);
    expect(holdsSlot(newGroupElement([newTextElement(faker.lorem.word())]))).toBe(false);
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

describe('newImageElement', () => {
  it('centers an image a third of the page wide in the shape of its asset', () => {
    const image = newImageElement(faker.system.fileName(), 2, 0.5);

    expect(image.w).toBeCloseTo(1 / 3);
    expect(image.h).toBeCloseTo(1 / 12);
    expect(image.x).toBeCloseTo(1 / 3);
    expect(image.y).toBeCloseTo(11 / 24);
  });
});
