import { describe, expect, it } from 'vitest';

import { fitAxis, resizeAxis } from '@/lib/editor/resize';

describe('resizeAxis', () => {
  it('moves the dragged edge and keeps the opposite one', () => {
    expect(resizeAxis([10, 30], 5, true, false, 5, 100)).toEqual([5, 30]);
    expect(resizeAxis([10, 30], 50, false, false, 5, 100)).toEqual([10, 50]);
  });

  it('keeps the minimum size and the content', () => {
    expect(resizeAxis([10, 30], 40, true, false, 5, 100)).toEqual([25, 30]);
    expect(resizeAxis([10, 30], 120, false, false, 5, 100)).toEqual([10, 100]);
  });

  it('resizes around the center within the content', () => {
    expect(resizeAxis([10, 30], 35, false, true, 5, 100)).toEqual([5, 35]);
    expect(resizeAxis([10, 30], 50, false, true, 5, 100)).toEqual([0, 40]);
  });
});

describe('fitAxis', () => {
  it('gives the box the size from the opposite edge or the center', () => {
    expect(fitAxis([10, 30], 40, false, false, 100)).toEqual([10, 50]);
    expect(fitAxis([10, 30], 40, true, false, 100)).toEqual([0, 30]);
    expect(fitAxis([10, 30], 10, false, true, 100)).toEqual([15, 25]);
  });
});
