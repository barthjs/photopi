import { describe, expect, it } from 'vitest';

import { centerCrop } from '@/lib/image/crop';

describe('centerCrop', () => {
  it('cuts the sides off a wider image', () => {
    expect(
      centerCrop(
        {
          width: 1920,
          height: 1080,
        },
        4 / 3,
      ),
    ).toEqual({
      x: 240,
      y: 0,
      width: 1440,
      height: 1080,
    });
  });

  it('cuts the top and the bottom off a taller image', () => {
    expect(
      centerCrop(
        {
          width: 1280,
          height: 960,
        },
        16 / 9,
      ),
    ).toEqual({
      x: 0,
      y: 120,
      width: 1280,
      height: 720,
    });
  });

  it('keeps an image that has the ratio already', () => {
    expect(
      centerCrop(
        {
          width: 800,
          height: 480,
        },
        5 / 3,
      ),
    ).toEqual({
      x: 0,
      y: 0,
      width: 800,
      height: 480,
    });
  });
});
