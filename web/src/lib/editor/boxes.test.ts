import { describe, expect, it } from 'vitest';

import {
  boxBounds,
  boxElements,
  boxesBounds,
  elementBounds,
  elementFrame,
  fitElement,
  isTurned,
  moveElement,
  roundBox,
  type BoxElement,
} from '@/lib/editor/boxes';

type Item = BoxElement & {
  children?: Item[];
};

const childrenOf = (element: Item): Item[] | undefined => element.children;

const content = {
  width: 100,
  height: 200,
};

/** Returns an item with a box of the given fractions. */
function item(id: string, x: number, y: number, w: number, h: number): Item {
  return {
    id,
    x,
    y,
    w,
    h,
  };
}

/** Returns a group of items, which has no box of its own. */
function group(id: string, items: Item[]): Item {
  return {
    ...item(id, 0, 0, 0, 0),
    children: items,
  };
}

describe('boxBounds', () => {
  it('places the box on the content in its units', () => {
    const bounds = boxBounds(item('a', 0.25, 0.5, 0.5, 0.25), content);

    expect(bounds).toEqual({
      minX: 25,
      maxX: 75,
      minY: 100,
      maxY: 150,
    });
  });
});

describe('elementBounds', () => {
  it('returns the box of an element or the bounds of the children of a group', () => {
    const single = item('a', 0.1, 0.1, 0.1, 0.1);
    const grouped = group('g', [single, item('b', 0.5, 0.6, 0.2, 0.2)]);

    expect(elementBounds(single, childrenOf, content)).toEqual({
      minX: 10,
      maxX: 20,
      minY: 20,
      maxY: 40,
    });
    expect(elementBounds(grouped, childrenOf, content)).toEqual({
      minX: 10,
      maxX: 70,
      minY: 20,
      maxY: 160,
    });
  });

  it('spans the corners of a turned box', () => {
    const turned = {
      ...item('a', 0.1, 0.1, 0.2, 0.05),
      rotationDeg: 90,
    };

    expect(elementBounds(turned, childrenOf, content)).toMatchObject({
      minX: expect.closeTo(15),
      maxX: expect.closeTo(25),
      minY: expect.closeTo(15),
      maxY: expect.closeTo(35),
    });
  });
});

describe('elementFrame', () => {
  it('marks a turned box as it lies and a group by the bounds of its children', () => {
    const turned = {
      ...item('a', 0.1, 0.1, 0.2, 0.05),
      rotationDeg: 30,
    };
    const grouped = group('g', [turned]);

    expect(elementFrame(turned, childrenOf, content)).toEqual({
      bounds: boxBounds(turned, content),
      rotationDeg: 30,
    });
    expect(elementFrame(grouped, childrenOf, content)).toEqual({
      bounds: elementBounds(turned, childrenOf, content),
      rotationDeg: 0,
    });
  });
});

describe('isTurned', () => {
  it('reports a rotation that is no full turn', () => {
    expect(
      isTurned({
        ...item('a', 0, 0, 0.1, 0.1),
        rotationDeg: 45,
      }),
    ).toBe(true);
    expect(
      isTurned({
        ...item('a', 0, 0, 0.1, 0.1),
        rotationDeg: 360,
      }),
    ).toBe(false);
    expect(isTurned(item('a', 0, 0, 0.1, 0.1))).toBe(false);
  });
});

describe('boxElements', () => {
  it('returns the items with a box in a group and its nested groups', () => {
    const inner = group('inner', [item('b', 0, 0, 0.1, 0.1)]);
    const outer = group('outer', [item('a', 0, 0, 0.1, 0.1), inner]);

    const boxes = boxElements(outer, childrenOf);

    expect(boxes.map((box) => box.id)).toEqual(['a', 'b']);
  });
});

describe('boxesBounds', () => {
  it('spans the boxes of the elements, or returns null without one', () => {
    const items = [item('a', 0, 0, 0.1, 0.1), group('g', [item('b', 0.5, 0.5, 0.1, 0.1)])];

    expect(boxesBounds(items, childrenOf, content)).toEqual({
      minX: 0,
      maxX: 60,
      minY: 0,
      maxY: 120,
    });
    expect(boxesBounds([], childrenOf, content)).toBeNull();
  });
});

describe('moveElement', () => {
  it('moves the boxes of a group by a distance in units of the content', () => {
    const grouped = group('g', [item('a', 0.1, 0.1, 0.1, 0.1)]);

    moveElement(grouped, childrenOf, 10, 20, content);

    expect(grouped.children![0]).toMatchObject({
      x: 0.2,
      y: 0.2,
    });
  });
});

describe('fitElement', () => {
  it('scales the boxes of a group into new bounds and keeps them on the content', () => {
    const grouped = group('g', [item('a', 0, 0, 0.5, 0.5), item('b', 0.5, 0.5, 0.5, 0.5)]);

    fitElement(
      grouped,
      childrenOf,
      {
        minX: 0,
        maxX: 100,
        minY: 0,
        maxY: 200,
      },
      {
        minX: 0,
        maxX: 50,
        minY: 0,
        maxY: 100,
      },
      content,
      0.05,
    );

    expect(grouped.children![1]).toMatchObject({
      x: 0.25,
      y: 0.25,
      w: 0.25,
      h: 0.25,
    });
  });
});

describe('roundBox', () => {
  it('rounds position and size to whole units of the content', () => {
    const box = item('a', 0.1004, 0.2004, 0.3004, 0.4004);

    roundBox(box, content, 0.05);

    expect(box.x).toBeCloseTo(0.1);
    expect(box.y).toBeCloseTo(0.2);
    expect(box.w).toBeCloseTo(0.3);
    expect(box.h).toBeCloseTo(0.4);
  });

  it('keeps the box on the content', () => {
    const box = item('a', 0.9, 0, 0.2, 0.5);

    roundBox(box, content, 0.05);

    expect(box.x + box.w).toBeLessThanOrEqual(1);
  });
});
