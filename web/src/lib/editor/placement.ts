/**
 * Places a number of new elements in an area, for the elements a new document starts with.
 * The functions only know bounds in content units, the editor maps them onto its elements.
 */
import type { Bounds } from '@/lib/editor/geometry';

/**
 * Returns count cells of one size in rows and columns that fill area with gap between them, row by row.
 * The number of columns weighs cells close to square against cells the grid leaves empty.
 */
export function gridCells(count: number, area: Bounds, gap: number): Bounds[] {
  if (count <= 0) return [];

  const width = area.maxX - area.minX;
  const height = area.maxY - area.minY;
  let best = 1;
  let bestScore = Infinity;
  for (let columns = 1; columns <= count; columns++) {
    const rows = Math.ceil(count / columns);
    const cellWidth = (width - gap * (columns - 1)) / columns;
    const cellHeight = (height - gap * (rows - 1)) / rows;
    if (cellWidth <= 0 || cellHeight <= 0) continue;
    // A ratio of 1 scores 0, a cell twice as wide as high scores the same as one twice as high as wide,
    // and every empty cell adds its share of the count, so four cells take two rows of two and not three and one.
    const score = Math.abs(Math.log(cellWidth / cellHeight)) + (rows * columns - count) / count;
    if (score < bestScore) {
      best = columns;
      bestScore = score;
    }
  }

  return stackCells(count, area, gap, best);
}

/** Returns count cells of one size below each other that fill area with gap between them, from the top. */
export function rowCells(count: number, area: Bounds, gap: number): Bounds[] {
  return stackCells(count, area, gap, 1);
}

/** Returns count cells in columns that fill area with gap between them, row by row. */
function stackCells(count: number, area: Bounds, gap: number, columns: number): Bounds[] {
  if (count <= 0) return [];

  const rows = Math.ceil(count / columns);
  const cellWidth = (area.maxX - area.minX - gap * (columns - 1)) / columns;
  const cellHeight = (area.maxY - area.minY - gap * (rows - 1)) / rows;
  return Array.from({ length: count }, (_, index) => {
    const minX = area.minX + (index % columns) * (cellWidth + gap);
    const minY = area.minY + Math.floor(index / columns) * (cellHeight + gap);
    return {
      minX,
      minY,
      maxX: minX + cellWidth,
      maxY: minY + cellHeight,
    };
  });
}
