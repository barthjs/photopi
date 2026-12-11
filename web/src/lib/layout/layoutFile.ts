import type { LayoutDetailResponse } from '@/api/types/layout';

/**
 * Reads a layout from the JSON of a downloaded layout file, or returns null for a file that holds none.
 * It checks only the shape the editor needs to open it, the server checks every rule when the layout is saved.
 */
export function parseLayout(json: string): LayoutDetailResponse | null {
  let value: unknown;
  try {
    value = JSON.parse(json);
  } catch {
    return null;
  }

  if (!isRecord(value) || !isRecord(value.paper) || !isRecord(value.master)) return null;
  if (!isPositive(value.paper.widthMM) || !isPositive(value.paper.heightMM)) return null;
  if (!Array.isArray(value.pages) || value.pages.length === 0) return null;
  if (!value.pages.every((page: unknown) => isRecord(page) && Array.isArray(page.elements))) {
    return null;
  }
  if (!Array.isArray(value.master.elements)) return null;

  // The shape is checked as far as the editor reads it, the server rejects whatever else is wrong on save.
  // eslint-disable-next-line @typescript-eslint/no-unsafe-type-assertion -- the elements stay as the file holds them.
  const pages = value.pages as LayoutDetailResponse['pages'];
  // eslint-disable-next-line @typescript-eslint/no-unsafe-type-assertion -- the elements stay as the file holds them
  const masterElements = value.master.elements as LayoutDetailResponse['master']['elements'];
  return {
    name: typeof value.name === 'string' ? value.name : '',
    description: typeof value.description === 'string' ? value.description : null,
    paper: {
      widthMM: value.paper.widthMM,
      heightMM: value.paper.heightMM,
      safeMarginMM: typeof value.paper.safeMarginMM === 'number' ? value.paper.safeMarginMM : 0,
    },
    pages,
    master: {
      elements: masterElements,
    },
  };
}

/** Reports whether a value is a number above zero. */
function isPositive(value: unknown): value is number {
  return typeof value === 'number' && value > 0;
}

/** Reports whether a value is a plain object. */
function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}
