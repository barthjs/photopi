import { describe, expect, it } from 'vitest';
import { faker } from '@faker-js/faker';

import { sharedData } from '@/lib/editor/shared';

type Data = {
  size: number;
  label: string;
  tags: string[];
  background: {
    color: string;
  };
};

const label = faker.lorem.word();
const tag = faker.lorem.word();

/** Returns data with the given size and color and the same label and tags. */
function data(size: number, color: string): Data {
  return {
    size,
    label,
    tags: [tag],
    background: {
      color,
    },
  };
}

describe('sharedData', () => {
  it('reads shared values and leaves different ones undefined, also in nested objects', () => {
    const color = faker.color.rgb();
    const view = sharedData([data(10, color), data(12, color)]);

    expect(view.size).toBeUndefined();
    expect(view.label).toBe(label);
    expect(view.tags).toEqual([tag]);
    expect(view.background.color).toBe(color);
  });

  it('writes a value to every target, an object as its own copy', () => {
    const targets = [data(10, faker.color.rgb()), data(12, faker.color.rgb())];
    const view = sharedData(targets);
    const tags = [faker.lorem.word()];
    const color = faker.color.rgb();

    view.size = 14;
    view.background.color = color;
    view.tags = tags;

    expect(targets.map((target) => target.size)).toEqual([14, 14]);
    expect(targets.map((target) => target.background.color)).toEqual([color, color]);
    expect(targets[0]!.tags).toEqual(tags);
    expect(targets[0]!.tags).not.toBe(targets[1]!.tags);
  });
});
