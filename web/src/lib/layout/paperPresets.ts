/** A paper size the editor offers with a label. */
export type PaperPreset = {
  label: string;
  widthMM: number;
  heightMM: number;
};

/**
 * Common paper sizes of photo printers in landscape, rounded to whole millimeters like the fields, then office sizes.
 */
export const PAPER_PRESETS: PaperPreset[] = [
  {
    label: '4 × 6″',
    widthMM: 152,
    heightMM: 102,
  },
  {
    label: '4 × 4″',
    widthMM: 102,
    heightMM: 102,
  },
  {
    label: '4½ × 8″',
    widthMM: 203,
    heightMM: 114,
  },
  {
    label: '4½ × 4½″',
    widthMM: 114,
    heightMM: 114,
  },
  {
    label: '5 × 7″',
    widthMM: 178,
    heightMM: 127,
  },
  {
    label: '6 × 8″',
    widthMM: 203,
    heightMM: 152,
  },
  {
    label: 'A6',
    widthMM: 105,
    heightMM: 148,
  },
  {
    label: 'A5',
    widthMM: 148,
    heightMM: 210,
  },
  {
    label: 'A4',
    widthMM: 210,
    heightMM: 297,
  },
];
