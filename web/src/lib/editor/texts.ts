/**
 * Describes the texts and images an editor places in boxes, and fills the placeholders of a text.
 * A project brings its own placeholders, so the fields and the canvas show what its texts can hold.
 */

import type { Shared } from '@/lib/editor/shared';

/** The millimeters of a typographic point, the unit of a font size. */
export const MM_PER_PT = 0.3528;

export type EditorTextAlignX = 'left' | 'center' | 'right';

export type EditorTextAlignY = 'top' | 'middle' | 'bottom';

/** The fill behind a text, so it stays legible on any content. */
export type EditorTextBackground = {
  enabled: boolean;
  color: string;
  // From 0 for transparent to 1 for opaque
  opacity: number;
};

/** A text with placeholders in its box, in a font of the font list. */
export type EditorText = {
  template: string;
  font: string;
  fontSizePt: number;
  // Shrinks the font until the text fits its box
  fitToBox: boolean;
  color: string;
  alignX: EditorTextAlignX;
  alignY: EditorTextAlignY;
  // The distance of two baselines as a multiple of the font size
  lineHeight: number;
  background: EditorTextBackground;
};

/** A change of some fields of a text, and of some fields of its background. */
export type EditorTextChange = Partial<Omit<EditorText, 'background'>> & {
  background?: Partial<EditorTextBackground>;
};

/** Writes a change of the fields of a text to it, a nested change of its background field by field. */
export function applyTextChange(
  text: EditorText | Shared<EditorText>,
  change: EditorTextChange,
): void {
  const { background, ...fields } = change;
  Object.assign(text, fields);
  if (background) Object.assign(text.background, background);
}

/** How an image fills its box: whole with empty space, or cropped from its center. */
export type EditorImageFit = 'contain' | 'cover';

/** An image of the image list in its box. */
export type EditorImage = {
  asset: string;
  fit: EditorImageFit;
  // From 0 for transparent to 1 for opaque
  opacity: number;
};

/** A placeholder a text can hold, with the label of its button and the value the editor shows for it. */
export type TextPlaceholder = {
  token: string;
  label: string;
  sample: string;
};

/** Fills the placeholders of a template with their sample values. */
export function fillPlaceholders(
  template: string,
  placeholders: readonly TextPlaceholder[],
): string {
  return placeholders.reduce(
    (text, placeholder) => text.replaceAll(placeholder.token, placeholder.sample),
    template,
  );
}
