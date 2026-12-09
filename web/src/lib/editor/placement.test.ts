import { describe, expect, it } from 'vitest';

import { gridCells, rowCells } from '@/lib/editor/placement';

const AREA = {
  minX: 0,
  minY: 0,
  maxX: 100,
  maxY: 100,
};

describe('gridCells', () => {
  it('lays out cells close to square, row by row', () => {
    const cells = gridCells(4, AREA, 10);

    expect(cells).toEqual([
      {
        minX: 0,
        minY: 0,
        maxX: 45,
        maxY: 45,
      },
      {
        minX: 55,
        minY: 0,
        maxX: 100,
        maxY: 45,
      },
      {
        minX: 0,
        minY: 55,
        maxX: 45,
        maxY: 100,
      },
      {
        minX: 55,
        minY: 55,
        maxX: 100,
        maxY: 100,
      },
    ]);
  });

  it('fills a wide area with full rows instead of leaving cells empty', () => {
    const cells = gridCells(
      4,
      {
        minX: 0,
        minY: 0,
        maxX: 150,
        maxY: 100,
      },
      0,
    );

    expect(cells.map((cell) => cell.maxX - cell.minX)).toEqual([75, 75, 75, 75]);
  });

  it('places a single cell over the whole area and none for no count', () => {
    expect(gridCells(1, AREA, 10)).toEqual([AREA]);
    expect(gridCells(0, AREA, 10)).toEqual([]);
  });
});

describe('rowCells', () => {
  it('stacks cells of the full width below each other', () => {
    const cells = rowCells(2, AREA, 10);

    expect(cells).toEqual([
      {
        minX: 0,
        minY: 0,
        maxX: 100,
        maxY: 45,
      },
      {
        minX: 0,
        minY: 55,
        maxX: 100,
        maxY: 100,
      },
    ]);
  });
});
