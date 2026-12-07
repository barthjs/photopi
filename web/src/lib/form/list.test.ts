import { describe, expect, it } from 'vitest';

import { joinList, splitList } from '@/lib/form/list';

describe('splitList', () => {
  it('returns the trimmed values without empty ones', () => {
    const values = splitList(' 10.0.0.0/8, ,192.168.1.1 ');

    expect(values).toEqual(['10.0.0.0/8', '192.168.1.1']);
  });
});

describe('joinList', () => {
  it('joins the values with commas', () => {
    const value = joinList(['10.0.0.0/8', '192.168.1.1']);

    expect(value).toBe('10.0.0.0/8,192.168.1.1');
  });
});
