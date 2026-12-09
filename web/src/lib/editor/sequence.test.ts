import { describe, expect, it } from 'vitest';

import {
  changeNumber,
  nextNumber,
  renumber,
  reverseNumbers,
  type Sequence,
} from '@/lib/editor/sequence';

type Member = {
  n: number;
};

const sequence: Sequence<Member> = {
  get: (member) => member.n,
  set: (member, number) => {
    member.n = number;
  },
};

/** Returns members with the given numbers. */
function members(...values: number[]): Member[] {
  return values.map((n) => ({
    n,
  }));
}

/** Returns the numbers of members in their order. */
function numbers(list: Member[]): number[] {
  return list.map((member) => member.n);
}

describe('nextNumber', () => {
  it('returns one above the highest number, or 1 without members', () => {
    expect(nextNumber(members(2, 5, 1), sequence)).toBe(6);
    expect(nextNumber([], sequence)).toBe(1);
  });
});

describe('renumber', () => {
  it('closes the gaps and keeps the order by number', () => {
    const list = members(4, 1, 7);

    renumber(list, sequence);

    expect(numbers(list)).toEqual([2, 1, 3]);
  });
});

describe('changeNumber', () => {
  it('swaps the number with the member that had it', () => {
    const list = members(1, 2, 3);

    const changed = changeNumber(list, sequence, list[0]!, 3);

    expect(changed).toBe(true);
    expect(numbers(list)).toEqual([3, 2, 1]);
  });

  it('leaves the numbers alone for a number outside the members', () => {
    const list = members(1, 2);

    const changed = changeNumber(list, sequence, list[0]!, 3);

    expect(changed).toBe(false);
    expect(numbers(list)).toEqual([1, 2]);
  });
});

describe('reverseNumbers', () => {
  it('turns the order around and closes gaps', () => {
    const list = members(1, 5, 2);

    reverseNumbers(list, sequence);

    expect(numbers(list)).toEqual([3, 1, 2]);
  });
});
