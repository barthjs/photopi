import { describe, expect, it } from 'vitest';

import { layoutText, type TextLayoutOptions } from '@/lib/editor/textLayout';
import cases from '@/lib/editor/textLayoutCases.json';

/** A case shared with a renderer in another language, whose tests read the same file. */
type SharedCase = {
  name: string;
  text: string;
  options: TextLayoutOptions;
  expected: {
    lines: string[];
    widths: number[];
    baselines: number[];
    fontSize: number;
    fits: boolean;
  };
};

/** The shared cases with the width every character has. */
type SharedCases = {
  charWidth: number;
  cases: SharedCase[];
};

const shared = cases as SharedCases;

describe('layoutText', () => {
  // Every character has the same width, so the expected lines can be counted by hand
  const measure = (text: string): number => Array.from(text).length * shared.charWidth;

  it.each(shared.cases)('$name', ({ text, options, expected }) => {
    const result = layoutText(text, options, measure);

    expect(result.lines.map((line) => line.text)).toEqual(expected.lines);
    result.lines.forEach((line, index) => {
      expect(line.width).toBeCloseTo(expected.widths[index]!, 9);
      expect(line.baseline).toBeCloseTo(expected.baselines[index]!, 9);
    });
    expect(result.fontSize).toBeCloseTo(expected.fontSize, 9);
    expect(result.fits).toBe(expected.fits);
  });
});
