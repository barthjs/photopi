/**
 * Numbers elements of one kind from 1 without gaps, apart from their stacking order.
 * The functions only reach the number through an accessor, so they serve every kind of element.
 */

/** Reads and writes the number of an element of a sequence. */
export type Sequence<T> = {
  get: (element: T) => number;
  set: (element: T, number: number) => void;
};

/** Returns the number the next element of a sequence gets, one above the highest of members. */
export function nextNumber<T>(members: readonly T[], sequence: Sequence<T>): number {
  return Math.max(0, ...members.map((member) => sequence.get(member))) + 1;
}

/** Numbers members from 1 without gaps, in place, keeping their order by number. */
export function renumber<T>(members: readonly T[], sequence: Sequence<T>): void {
  [...members]
    .sort((a, b) => sequence.get(a) - sequence.get(b))
    .forEach((member, index) => sequence.set(member, index + 1));
}

/**
 * Gives an element another number and the member that had the number the old one,
 * so the numbers stay without gaps. A number outside the members is left alone and false returned.
 */
export function changeNumber<T>(
  members: readonly T[],
  sequence: Sequence<T>,
  element: T,
  number: number,
): boolean {
  if (!Number.isInteger(number) || number < 1 || number > members.length) return false;

  const other = members.find((member) => sequence.get(member) === number);
  if (other !== undefined) sequence.set(other, sequence.get(element));
  sequence.set(element, number);
  return true;
}

/** Turns the order of members around, in place, so the last number becomes the first. */
export function reverseNumbers<T>(members: readonly T[], sequence: Sequence<T>): void {
  renumber(members, sequence);
  for (const member of members) {
    sequence.set(member, members.length + 1 - sequence.get(member));
  }
}
