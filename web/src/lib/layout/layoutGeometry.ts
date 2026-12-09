import type { LayoutPaperRequest } from '@/api/types/layout';
import type { Size } from '@/lib/editor/geometry';

/** Rounds to whole millimeters, the finest precision that matters on a printed page. */
export function roundMm(value: number): number {
  return Math.round(value);
}

/** Returns the size of the paper in millimeters, the content units of the layout editor. */
export function paperSize(paper: LayoutPaperRequest): Size {
  return {
    width: paper.widthMM,
    height: paper.heightMM,
  };
}

/** Reads a width to height ratio written with a colon, a slash, or as a number, or returns null. */
export function parseRatio(input: string): number | null {
  const [rawWidth, rawHeight] = input.trim().split(/[:/]/);
  const width = Number(rawWidth);
  const height = rawHeight === undefined ? 1 : Number(rawHeight);
  if (!Number.isFinite(width) || !Number.isFinite(height) || width <= 0 || height <= 0) {
    return null;
  }
  return width / height;
}

/** The relative difference of two aspect ratios that still counts as the same shape, the rounding to whole mm. */
const SAME_SHAPE_TOLERANCE = 0.02;

/**
 * Reports whether two papers have the same shape in either orientation,
 * since the print system turns a page that lies the other way.
 */
export function samePaperShape(
  a: Pick<LayoutPaperRequest, 'widthMM' | 'heightMM'>,
  b: Pick<LayoutPaperRequest, 'widthMM' | 'heightMM'>,
): boolean {
  const ratioA = Math.max(a.widthMM, a.heightMM) / Math.min(a.widthMM, a.heightMM);
  const ratioB = Math.max(b.widthMM, b.heightMM) / Math.min(b.widthMM, b.heightMM);
  return Math.abs(ratioA - ratioB) / ratioB <= SAME_SHAPE_TOLERANCE;
}
