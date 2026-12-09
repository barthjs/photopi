import { describe, expect, it } from 'vitest';

import { paperSize, parseRatio, roundMm, samePaperShape } from '@/lib/layout/layoutGeometry';

describe('roundMm', () => {
  it('rounds to whole millimeters', () => {
    const rounded = roundMm(12.6);

    expect(rounded).toBe(13);
  });
});

describe('paperSize', () => {
  it('returns the paper in millimeters', () => {
    const size = paperSize({
      widthMM: 100,
      heightMM: 150,
      safeMarginMM: 0,
    });

    expect(size).toEqual({
      width: 100,
      height: 150,
    });
  });
});

describe('parseRatio', () => {
  it.each([
    {
      name: 'reads a ratio with a colon',
      input: '4:3',
      expected: 4 / 3,
    },
    {
      name: 'reads a ratio with a slash',
      input: '16/9',
      expected: 16 / 9,
    },
    {
      name: 'reads a single number',
      input: '1.5',
      expected: 1.5,
    },
  ])('$name', ({ input, expected }) => {
    const ratio = parseRatio(input);

    expect(ratio).toBe(expected);
  });

  it.each([
    {
      name: 'rejects a ratio without width',
      input: '0:1',
    },
    {
      name: 'rejects text that is no ratio',
      input: 'wide',
    },
  ])('$name', ({ input }) => {
    const ratio = parseRatio(input);

    expect(ratio).toBeNull();
  });
});

describe('samePaperShape', () => {
  it.each([
    {
      name: 'matches a paper rounded to whole millimeters',
      a: {
        widthMM: 152,
        heightMM: 102,
      },
      b: {
        widthMM: 152.4,
        heightMM: 101.6,
      },
      expected: true,
    },
    {
      name: 'matches a paper in the other orientation',
      a: {
        widthMM: 152,
        heightMM: 102,
      },
      b: {
        widthMM: 101.6,
        heightMM: 152.4,
      },
      expected: true,
    },
    {
      name: 'tells a square from a rectangle',
      a: {
        widthMM: 102,
        heightMM: 102,
      },
      b: {
        widthMM: 101.6,
        heightMM: 152.4,
      },
      expected: false,
    },
  ])('$name', ({ a, b, expected }) => {
    const same = samePaperShape(a, b);

    expect(same).toBe(expected);
  });
});
