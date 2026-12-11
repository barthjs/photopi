import { describe, expect, it } from 'vitest';
import { faker } from '@faker-js/faker';

import { sharedData } from '@/lib/editor/shared';
import { applyTextChange, fillPlaceholders, type EditorText } from '@/lib/editor/texts';

/** Returns a text with faker values. */
function fakeText(): EditorText {
  return {
    template: faker.lorem.sentence(),
    font: faker.lorem.word(),
    fontSizePt: faker.number.int({
      min: 6,
      max: 200,
    }),
    fitToBox: faker.datatype.boolean(),
    color: faker.color.rgb(),
    alignX: 'left',
    alignY: 'top',
    lineHeight: 1.2,
    background: {
      enabled: false,
      color: faker.color.rgb(),
      opacity: 0.5,
    },
  };
}

describe('applyTextChange', () => {
  it('writes the changed fields and those of the background to every shared text', () => {
    const texts = [fakeText(), fakeText()];
    const color = faker.color.rgb();

    applyTextChange(sharedData(texts), {
      alignX: 'center',
      background: {
        color,
      },
    });

    expect(texts.map((text) => text.alignX)).toEqual(['center', 'center']);
    expect(texts.map((text) => text.background.color)).toEqual([color, color]);
    expect(texts.map((text) => text.background.opacity)).toEqual([0.5, 0.5]);
  });
});

describe('fillPlaceholders', () => {
  it('replaces every occurrence of each placeholder by its sample', () => {
    const [name, date] = [faker.lorem.word(), faker.date.recent().toISOString()];

    const filled = fillPlaceholders('{{a}} {{b}} {{a}}', [
      {
        token: '{{a}}',
        label: faker.lorem.word(),
        sample: name,
      },
      {
        token: '{{b}}',
        label: faker.lorem.word(),
        sample: date,
      },
    ]);

    expect(filled).toBe(`${name} ${date} ${name}`);
  });
});
