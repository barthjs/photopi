import { describe, expect, it } from 'vitest';

import { newElementId } from '@/lib/editor/elements';

describe('newElementId', () => {
  it('returns a new ID of 16 hex characters each time', () => {
    const first = newElementId();

    expect(first).toMatch(/^[0-9a-f]{16}$/);
    expect(newElementId()).not.toBe(first);
  });
});
