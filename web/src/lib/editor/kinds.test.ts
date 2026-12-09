import { describe, expect, it } from 'vitest';

import {
  allowsTransform,
  canAddElement,
  canRemoveElement,
  type ElementKind,
} from '@/lib/editor/kinds';

const free: ElementKind = {
  shape: 'box',
  transforms: ['resize', 'rotate'],
  groupable: true,
  icon: 'i-lucide-square',
};

const limited: ElementKind = {
  ...free,
  count: {
    min: 1,
    max: 3,
    per: 'document',
  },
};

describe('allowsTransform', () => {
  it('offers only the changes of the kind', () => {
    expect(allowsTransform(free, 'rotate')).toBe(true);
    expect(allowsTransform(free, 'distort')).toBe(false);
  });
});

describe('canAddElement', () => {
  it('adds elements up to the maximum and without one any number', () => {
    expect(canAddElement(limited, 2)).toBe(true);
    expect(canAddElement(limited, 3)).toBe(false);
    expect(canAddElement(free, 1000)).toBe(true);
  });

  it('adds several elements only when all of them fit', () => {
    expect(canAddElement(limited, 1, 2)).toBe(true);
    expect(canAddElement(limited, 2, 2)).toBe(false);
  });
});

describe('canRemoveElement', () => {
  it('removes elements down to the minimum and without one all of them', () => {
    expect(canRemoveElement(limited, 2)).toBe(true);
    expect(canRemoveElement(limited, 1)).toBe(false);
    expect(canRemoveElement(free, 1)).toBe(true);
  });
});
