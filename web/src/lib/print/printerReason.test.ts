import { describe, expect, it } from 'vitest';

import { printerReasonKey } from '@/lib/print/printerReason';

describe('printerReasonKey', () => {
  it.each([
    {
      name: 'drops the severity of a reason',
      reason: 'media-empty-error',
      expected: 'mediaEmpty',
    },
    {
      name: 'keeps a reason without severity',
      reason: 'hold-new-jobs',
      expected: 'holdNewJobs',
    },
  ])('$name', ({ reason, expected }) => {
    const key = printerReasonKey(reason);

    expect(key).toBe(expected);
  });
});
