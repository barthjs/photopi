/**
 * Resizes a box along one axis of an editor while a corner is dragged, with the minimum size and the content it stays within.
 * A box resizes from the opposite edge, or with fromCenter around its center like Alt does.
 */

/**
 * Returns the new start and end of a box along one axis when one edge moves to a position,
 * keeping its minimum size and the box within the length of the content.
 */
export function resizeAxis(
  [start, end]: [number, number],
  edge: number,
  movesStart: boolean,
  fromCenter: boolean,
  minimum: number,
  length: number,
): [number, number] {
  if (fromCenter) {
    const center = (start + end) / 2;
    const half = Math.max(minimum / 2, movesStart ? center - edge : edge - center);
    const reach = Math.min(half, center, length - center);
    return [center - reach, center + reach];
  }
  if (movesStart) return [Math.min(Math.max(edge, 0), end - minimum), end];
  return [start, Math.min(Math.max(edge, start + minimum), length)];
}

/**
 * Returns the start and end of a box along one axis at the size a ratio asks for.
 * The edge opposite the dragged corner stays, or the center with fromCenter, and the box stays within the content.
 */
export function fitAxis(
  [start, end]: [number, number],
  size: number,
  movesStart: boolean,
  fromCenter: boolean,
  length: number,
): [number, number] {
  if (fromCenter) {
    const center = (start + end) / 2;
    const half = Math.min(size / 2, center, length - center);
    return [center - half, center + half];
  }
  if (movesStart) return [Math.max(0, end - size), end];
  return [start, Math.min(length, start + size)];
}
